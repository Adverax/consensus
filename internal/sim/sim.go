// Package sim runs n = 4 honest validators on one goroutine with a virtual
// clock and a seeded event queue (contract C8, ADR-0002). Message delays are
// random but seeded, so one seed and one fault configuration give one run and
// one event digest.
//
// Fault configuration. Config.Faults (type Faults) sets, all from the seed:
// the pre-GST delay range (Delay), an optional GST with Delta (HasGST, GST,
// Delta), the loss rate before and after GST (PreLoss, PostLoss), partitions
// with half-open intervals [Start, End) (Partitions), a crash and restart
// schedule with the crash type PC or PL (Crashes, CrashProcess, CrashPower)
// and a virtual-time limit (TimeLimit). The zero value is no fault. A
// configuration with no defined meaning (a partition active at or after GST,
// groups that overlap or do not cover all nodes, GST without Delta >= 1 ms,
// and so on) is refused before the run: Result.Failure is "usage".
//
// Network model. A message to one receiver is delivered at most one time, at
// least 1 ms after its send. It is lost if its send time or its drawn delivery
// time is in an active partition between the two nodes, or in the crash window
// of the receiver, or by the loss rate. After GST the delay is in [1 ms, Delta]
// and a message arrives not later than max(send, GST) + Delta. The model
// (type network) has no queue and no node, so a unit test drives it with
// synthetic sends.
//
// Observer. Config.Observer is a test hook. It gets an Observation for each
// send, delivery, loss (with the reason and the drawn delivery time), timer
// schedule and fire, crash and restart. It must not change the run. It is
// called on the goroutine of the run and belongs to one run: it is not safe
// for concurrent use, so parallel seeds (package runner) need one observer for
// each seed, or a lock in a shared one. A send
// before a crash whose drawn delivery time is in the crash window is a loss that
// the observer sees at that delivery time (with the send time in At), so the
// records before the crash are the records of the run without the crash.
//
// Restart seam. A crash and a restart are queue events, ordered before the
// other events of the same virtual time. A crash discards the timers of the
// node instance; a restart builds a new node with node.New on the same block
// store and WAL, and calls Node.Start. The digest has a record for each crash
// (time, node, type) and each restart (time, node). A crash at time 0 comes
// after the Start actions of all nodes.
//
// Disk model (files disk.go, contract C11). type Disk is the sim disk: an
// implementation of wal.Disk with a test API that is not part of C11. It is
// deterministic for a seed, and map order never affects a result. The test API:
//   - NewDisk(seed), Mkdir (durable empty directory, test setup), Clone.
//   - ProcessCrash (PC): keep the current state, invalidate all handles.
//   - PowerLoss (PL): files return to synced content with a torn part of the
//     bytes written since the last Sync; each directory returns to its synced
//     entries plus a subset of its unsynced operations in some order (A-06).
//     PowerLossPlan pins the choices (Torn, Dirs); Arrangements enumerates the
//     directory choices.
//   - Inject: a one-shot fault (type Fault) on any port operation (A-07), also
//     the fsync-error mode SyncLost for a file Sync (R-06). A fault with a
//     number N and an Op selects the call only if both match.
//   - FlipBit, Cut, Delete: corruption injection (not port operations).
//   - Log: the log of port calls. Boundaries and CrashStates: enumeration of
//     each operation boundary of a procedure for both crash types (R-07).
package sim

import (
	"container/heap"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"hash"
	"log/slog"
	"math/rand/v2"
	"slices"
	"time"

	"github.com/adverax/consensus/internal/app"
	"github.com/adverax/consensus/internal/chain"
	"github.com/adverax/consensus/internal/consensus"
	"github.com/adverax/consensus/internal/node"
	"github.com/adverax/consensus/internal/types"
	"github.com/adverax/consensus/internal/wal"
)

// ScenarioHappy is the only scenario of the skeleton: 4 honest validators, no faults.
const ScenarioHappy = "happy"

const (
	nodes     = 4
	chainID   = "sim"
	maxEvents = 200000 // a run that needs more events has lost liveness
)

// Invariant names reported in Result.Failure.
const (
	InvAgreement = "agreement"
	InvLiveness  = "liveness"
	InvNodeAlive = "node-alive"
)

// Config selects a run.
type Config struct {
	Seed         uint64
	Scenario     string
	TargetHeight types.Height // each node must commit this height
	Faults       Faults       // the zero value is no fault
	Observer     func(Observation)
	// Workload is an optional list of client transactions (task mempool, A-05),
	// for tests. Without it, a run and its digest are the same as before.
	Workload []ClientTx

	// onNew is a hook for in-package tests: it gets the sim before the first
	// event, so an Observer or a record callback can read the applications.
	onNew func(*sim)

	// noRetransmit is a test option (retransmission A-03): the sim does not
	// deliver a node.RetransmitTick to the node, so retransmission is off. It is
	// not part of the product: the node, the runtime and cmd/* have no such switch.
	noRetransmit bool
}

// ClientTx is one client transaction of a workload: the sim calls SubmitTx of
// validator Node at the first event after which the Height() of that validator
// is Height or more (Height 0: after Start). Each submission adds one digest
// record (kind recSubmit: the time, the node and the transaction hash).
type ClientTx struct {
	Node   int
	Height types.Height
	Tx     []byte
}

// Result is the outcome of one run.
type Result struct {
	Seed     uint64
	Scenario string
	Digest   [sha256.Size]byte
	Events   int            // events processed
	Heights  []types.Height // committed height of each node
	Failure  string         // name of the violated invariant, or ""
	Detail   string
}

type eventKind byte

const (
	evDeliver eventKind = iota + 1
	evTimer
	evCrash
	evRestart
)

// Record kinds of the event digest (C8). Inputs and timer fires, then one kind
// per core action, then the final chain.
const (
	recDeliver     byte = byte(evDeliver)
	recTimerFire   byte = byte(evTimer)
	recSendPropose byte = 0x11 // SendProposal: the signed frame
	recSendVote    byte = 0x12 // SendVote: the signed frame
	recSendOther   byte = 0x13 // any other frame type sent by the node
	recSchedule    byte = 0x20 // ScheduleTimeout: H, R, Step, Delay
	recDecide      byte = 0x30 // Decide: H, R, block hash, commit encoding
	recCrash       byte = 0x40 // crash: the crash type
	recRestart     byte = 0x41 // restart
	recSubmit      byte = 0x50 // workload submission: the transaction hash
	recFinal       byte = 0xFF
)

type event struct {
	at    time.Duration
	seq   uint64
	kind  eventKind
	node  int
	from  int // sender of a delivery
	frame []byte
	timer node.TimerEvent
	inst  uint64 // node instance that scheduled the timer
	crash CrashType
	// doomed: the delivery is in a crash window of the receiver, so it is a loss; sent is the send time.
	doomed bool
	sent   time.Duration
}

type queue []event

// Crash and restart events come before the other events of the same time.
func (e event) first() bool { return e.kind == evCrash || e.kind == evRestart }

func (q queue) Len() int { return len(q) }
func (q queue) Less(i, j int) bool {
	if q[i].at != q[j].at {
		return q[i].at < q[j].at
	}
	if q[i].first() != q[j].first() {
		return q[i].first()
	}
	return q[i].seq < q[j].seq
}
func (q queue) Swap(i, j int) { q[i], q[j] = q[j], q[i] }
func (q *queue) Push(x any)   { *q = append(*q, x.(event)) }
func (q *queue) Pop() any {
	old := *q
	e := old[len(old)-1]
	*q = old[:len(old)-1]
	return e
}

type sim struct {
	net    *network
	now    time.Duration // virtual time
	seq    uint64
	q      queue
	digest hash.Hash
	nodes  [nodes]*node.Node
	stores [nodes]*chain.MemStore
	apps   [nodes]*app.KV // the application of each node instance (a restart builds a new one)
	wals   [nodes]*wal.Mem
	inst   [nodes]uint64 // node instance; a crash starts a new one
	vs     types.ValidatorSet
	keys   [nodes]ed25519.PrivateKey
	events int
	work   []ClientTx // the workload submissions that did not occur yet, in list order
	obs    func(Observation)
	// onRecord is a test hook: it sees each digest record before it is hashed.
	onRecord func(kind byte, node int, data []byte)
	// onIntent is a test hook: it sees each intent (with its Snap) when a node persists it.
	// It is nil by default and only an in-package test sets it (runSimHook). It changes
	// no event, no digest and no output.
	onIntent func(node int, in wal.Intent)
	// noRetransmit: see Config.noRetransmit.
	noRetransmit bool
}

// hookWAL gives each persisted intent to the test hook, then persists it.
type hookWAL struct {
	*wal.Mem
	self int
	hook func(node int, in wal.Intent)
}

func (w hookWAL) Persist(in wal.Intent) error {
	w.hook(w.self, in)
	return w.Mem.Persist(in)
}

// walOf is the WAL of node i, wrapped only when the test hook is set.
func (s *sim) walOf(i int) node.WAL {
	if s.onIntent == nil {
		return s.wals[i]
	}
	return hookWAL{Mem: s.wals[i], self: i, hook: s.onIntent}
}

// Run executes one seed to the target height, or to the first failure.
func Run(cfg Config) Result { return run(cfg, nil) }

// run is Run with an optional observer of the digest records (tests only).
func run(cfg Config, onRecord func(kind byte, node int, data []byte)) Result {
	_, res := runSim(cfg, onRecord)
	return res
}

// observe gives an observation to the test hook.
func (s *sim) observe(o Observation) {
	if s.obs != nil {
		s.obs(o)
	}
}

// build makes a node instance on the stores of node i (a restart uses the same stores).
func (s *sim) build(i int) *node.Node {
	s.apps[i] = app.NewKV()
	return node.New(
		node.Config{ChainID: chainID, Self: types.ValidatorIndex(i), Validators: s.vs, BufferRounds: node.BufferRounds, Consensus: consensus.Config{
			ProposeBase: time.Second, ProposeDelta: 500 * time.Millisecond,
			PrevoteBase: time.Second, PrevoteDelta: 500 * time.Millisecond,
			PrecommitBase: time.Second, PrecommitDelta: 500 * time.Millisecond,
		}},
		node.Deps{Net: &simNet{s: s, self: i}, Timers: &simTimers{s: s, self: i, inst: s.inst[i]}, Clock: s, WAL: s.walOf(i),
			Store: &recStore{MemBlocks: &wal.MemBlocks{MemStore: s.stores[i]}, s: s, self: i}, App: s.apps[i], Signer: signer{s.keys[i]}, Log: slog.New(slog.DiscardHandler)})
}

// runSim is run that also gives the sim (tests only).
func runSim(cfg Config, onRecord func(kind byte, node int, data []byte)) (*sim, Result) {
	return runSimHook(cfg, onRecord, nil)
}

// runSimHook is runSim with an optional observer of the persisted intents (tests only).
func runSimHook(cfg Config, onRecord func(kind byte, node int, data []byte), onIntent func(node int, in wal.Intent)) (*sim, Result) {
	res := Result{Seed: cfg.Seed, Scenario: cfg.Scenario}
	if cfg.Scenario != ScenarioHappy {
		res.Failure, res.Detail = "usage", "unknown scenario "+cfg.Scenario
		return nil, res
	}
	if err := cfg.Faults.validate(nodes); err != nil {
		res.Failure, res.Detail = "usage", "faults: "+err.Error()
		return nil, res
	}
	rng := rand.New(rand.NewPCG(cfg.Seed, 0x636f6e73656e7375))
	s := &sim{net: newNetwork(cfg.Faults, nodes, rng), digest: sha256.New(), onRecord: onRecord, obs: cfg.Observer, onIntent: onIntent,
		work: slices.Clone(cfg.Workload), noRetransmit: cfg.noRetransmit}
	if cfg.onNew != nil {
		cfg.onNew(s)
	}
	for _, w := range s.work {
		if w.Node < 0 || w.Node >= nodes {
			res.Failure, res.Detail = "usage", fmt.Sprintf("workload: node %d", w.Node)
			return nil, res
		}
	}
	var keys [nodes]ed25519.PrivateKey
	s.vs, keys = validators(cfg.Seed)
	s.keys = keys
	gen, err := types.GenesisHash(chainID, s.vs)
	if err != nil {
		res.Failure, res.Detail = "internal", err.Error()
		return nil, res
	}
	for i := range s.nodes {
		s.stores[i] = chain.NewMemStore(gen)
		s.wals[i] = wal.NewMem()
		s.nodes[i] = s.build(i)
	}

	fail := func(inv, detail string) (*sim, Result) {
		res.Failure, res.Detail = inv, detail
		return s, s.finish(res)
	}
	for i, n := range s.nodes {
		if err := n.Start(); err != nil {
			return fail(InvNodeAlive, fmt.Sprintf("node %d: %v", i, err))
		}
	}
	for _, c := range cfg.Faults.Crashes {
		s.schedule(c.At, event{kind: evCrash, node: c.Node, crash: c.Type})
		if c.RestartAt != 0 {
			s.schedule(c.RestartAt, event{kind: evRestart, node: c.Node})
		}
	}
	if err := s.submitDue(); err != nil {
		return fail("usage", err.Error())
	}
	limit := cfg.Faults.TimeLimit
	for !s.reached(cfg.TargetHeight) {
		if len(s.q) == 0 || s.events >= maxEvents || (limit > 0 && s.q[0].at >= limit) {
			return fail(InvLiveness, fmt.Sprintf("heights %v after %d events", s.heights(), s.events))
		}
		e := heap.Pop(&s.q).(event)
		s.now, s.events = e.at, s.events+1
		var err error
		switch e.kind {
		case evDeliver:
			if e.doomed {
				if s.obs != nil {
					s.obs(Observation{Kind: ObsLoss, At: e.sent, Node: e.node, From: e.from, Frame: [32]byte(sum(e.frame)), Reason: LossCrash, DeliverAt: e.at})
				}
				continue
			}
			fh := sum(e.frame)
			s.observe(Observation{Kind: ObsDeliver, At: s.now, Node: e.node, From: e.from, Frame: [32]byte(fh)})
			s.record(recDeliver, e.node, fh)
			err = s.nodes[e.node].OnMessage(node.Unknown, 0, e.frame)
		case evTimer:
			if e.inst != s.inst[e.node] { // the instance that scheduled it has crashed
				continue
			}
			if _, tick := e.timer.(node.RetransmitTick); tick && s.noRetransmit {
				continue // test option: retransmission off
			}
			s.observe(Observation{Kind: ObsFire, At: s.now, Node: e.node, Timer: e.timer})
			s.recordTimerFire(e.node, e.timer)
			err = s.nodes[e.node].OnTimer(e.timer)
		case evCrash:
			s.observe(Observation{Kind: ObsCrash, At: s.now, Node: e.node, Crash: e.crash})
			s.record(recCrash, e.node, []byte{byte(e.crash)})
			s.inst[e.node]++
		case evRestart:
			s.observe(Observation{Kind: ObsRestart, At: s.now, Node: e.node})
			s.record(recRestart, e.node, nil)
			s.nodes[e.node] = s.build(e.node)
			err = s.nodes[e.node].Start()
		}
		if err != nil {
			return fail(InvNodeAlive, fmt.Sprintf("node %d: %v", e.node, err))
		}
		if err := s.submitDue(); err != nil {
			return fail("usage", err.Error())
		}
	}
	// Agreement by block hash (the full invariants belong to a later task).
	for h := types.Height(1); h <= cfg.TargetHeight; h++ {
		first := s.blockHash(0, h)
		for i := 1; i < nodes; i++ {
			if s.blockHash(i, h) != first {
				return fail(InvAgreement, fmt.Sprintf("height %d: node 0 and node %d differ", h, i))
			}
		}
	}
	return s, s.finish(res)
}

// submitDue submits the workload transactions whose trigger height is reached,
// in list order. A SubmitTx error is a fault of the workload (a test bug) or a
// stopped node, and ends the run.
func (s *sim) submitDue() error {
	kept := s.work[:0]
	for _, w := range s.work {
		if s.nodes[w.Node].Height() < w.Height {
			kept = append(kept, w)
			continue
		}
		h, err := s.nodes[w.Node].SubmitTx(w.Tx)
		if err != nil {
			return fmt.Errorf("workload: SubmitTx at node %d: %w", w.Node, err)
		}
		s.record(recSubmit, w.Node, h[:])
	}
	s.work = kept
	return nil
}

func sum(b []byte) []byte { h := sha256.Sum256(b); return h[:] }

func (s *sim) reached(target types.Height) bool {
	for _, n := range s.nodes {
		if n.Height() < target {
			return false
		}
	}
	return true
}

func (s *sim) heights() []types.Height {
	hs := make([]types.Height, nodes)
	for i, n := range s.nodes {
		hs[i] = n.Height()
	}
	return hs
}

func (s *sim) blockHash(node int, h types.Height) types.Hash {
	b, _, _ := s.stores[node].Load(h)
	return b.Hash()
}

// finish adds the final chain of each node to the digest and fills the result.
func (s *sim) finish(res Result) Result {
	for i := range s.nodes {
		h, _ := s.stores[i].Height()
		for k := types.Height(1); k <= h; k++ {
			bh := s.blockHash(i, k)
			s.record(recFinal, i, bh[:])
		}
	}
	res.Events, res.Heights = s.events, s.heights()
	s.digest.Sum(res.Digest[:0])
	return res
}

// record adds one record to the event digest: kind, virtual time, node, content hash.
func (s *sim) record(kind byte, node int, data []byte) {
	if s.onRecord != nil {
		s.onRecord(kind, node, data)
	}
	var b [10]byte
	b[0], b[1] = kind, byte(node)
	binary.BigEndian.PutUint64(b[2:], uint64(s.now))
	s.digest.Write(b[:])
	s.digest.Write(data)
}

func (s *sim) recordSend(node int, frame []byte) {
	kind := recSendOther
	if t, _, err := types.DecodeFrame(frame); err == nil {
		switch t {
		case types.FrameProposal:
			kind = recSendPropose
		case types.FrameVote:
			kind = recSendVote
		}
	}
	s.record(kind, node, sum(frame))
}

func (s *sim) recordTimerFire(node int, ev node.TimerEvent) {
	s.record(recTimerFire, node, timerBytes(ev, 0))
}

func (s *sim) recordSchedule(node int, d time.Duration, ev node.TimerEvent) {
	s.record(recSchedule, node, timerBytes(ev, d))
}

// timerBytes is H, R, Step and the delay of a consensus timeout.
func timerBytes(ev node.TimerEvent, d time.Duration) []byte {
	ct, ok := ev.(node.ConsensusTimeout)
	if !ok {
		return binary.BigEndian.AppendUint64([]byte{0}, uint64(d))
	}
	b := binary.BigEndian.AppendUint64([]byte{1}, uint64(ct.In.H))
	b = binary.BigEndian.AppendUint32(b, uint32(ct.In.R))
	b = append(b, byte(ct.In.Step))
	return binary.BigEndian.AppendUint64(b, uint64(d))
}

func (s *sim) recordDecide(node int, b types.Block, c types.Commit) {
	enc, _ := c.Encode()
	bh := b.Hash()
	d := binary.BigEndian.AppendUint64(nil, uint64(b.Header.Height))
	d = binary.BigEndian.AppendUint32(d, uint32(c.Round))
	d = append(d, bh[:]...)
	s.record(recDecide, node, append(d, enc...))
}

func (s *sim) schedule(after time.Duration, e event) {
	s.seq++
	e.at, e.seq = s.now+after, s.seq
	heap.Push(&s.q, e)
}

// Now is the virtual time, for logs only.
func (s *sim) Now() time.Time { return time.Unix(0, 0).Add(s.now) }

type simNet struct {
	s    *sim
	self int
}

// Send records one send action and queues the delivery.
func (n *simNet) Send(to types.ValidatorIndex, frame []byte) {
	n.s.recordSend(n.self, frame)
	n.s.deliver(n.self, to, frame)
}

// Broadcast records one send action (the core action is one broadcast) and
// queues a delivery to each other node.
func (n *simNet) Broadcast(frame []byte) {
	n.s.recordSend(n.self, frame)
	for i := 0; i < nodes; i++ {
		if i != n.self {
			n.s.deliver(n.self, types.ValidatorIndex(i), frame)
		}
	}
}

// deliver asks the network model for the fate of one send and queues the delivery.
func (s *sim) deliver(from int, to types.ValidatorIndex, frame []byte) {
	r := s.net.route(s.now, from, int(to))
	if s.obs != nil { // the frame hash is for the observer only
		h := [32]byte(sum(frame))
		s.obs(Observation{Kind: ObsSend, At: s.now, Node: int(to), From: from, Frame: h, DeliverAt: r.at})
		if r.lost && !r.late {
			s.obs(Observation{Kind: ObsLoss, At: s.now, Node: int(to), From: from, Frame: h, Reason: r.reason, DeliverAt: r.at})
		}
	}
	if r.lost && !r.late {
		return
	}
	// A send before a crash with the delivery in the crash window is lost at the
	// delivery time, so that the run before the crash is the same (R-04).
	s.schedule(r.at-s.now, event{kind: evDeliver, node: int(to), from: from, frame: frame, doomed: r.late, sent: s.now})
}

// Reply has no caller in the skeleton (BlockResponse is a later task).
func (n *simNet) Reply(node.ConnID, []byte) {}

type simTimers struct {
	s    *sim
	self int
	inst uint64 // the node instance that owns the timers
}

func (t *simTimers) After(d time.Duration, ev node.TimerEvent) {
	t.s.observe(Observation{Kind: ObsSchedule, At: t.s.now, Node: t.self, DeliverAt: t.s.now + d, Timer: ev})
	t.s.recordSchedule(t.self, d, ev)
	t.s.schedule(d, event{kind: evTimer, node: t.self, timer: ev, inst: t.inst})
}

// recStore records the Decide action of the core: the node appends the block
// and the commit at the moment of the decision.
type recStore struct {
	*wal.MemBlocks
	s    *sim
	self int
}

func (r *recStore) Append(b types.Block, c types.Commit) error {
	r.s.recordDecide(r.self, b, c)
	return r.MemBlocks.Append(b, c)
}

type signer struct{ key ed25519.PrivateKey }

func (s signer) Sign(sb []byte) types.Signature { return types.Sign(s.key, sb) }

// validators derives the synthetic keys of a seed: seed_i = SHA-256("sim-key" | seed | i).
func validators(seed uint64) (types.ValidatorSet, [nodes]ed25519.PrivateKey) {
	var keys [nodes]ed25519.PrivateKey
	vs := types.ValidatorSet{Keys: make([]types.PublicKey, nodes)}
	for i := range keys {
		in := binary.BigEndian.AppendUint64([]byte("sim-key"), seed)
		in = append(in, byte(i))
		keys[i] = ed25519.NewKeyFromSeed(sum(in))
		copy(vs.Keys[i][:], keys[i].Public().(ed25519.PublicKey))
	}
	return vs, keys
}
