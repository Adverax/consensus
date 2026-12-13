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
// node instance. Each node has one sim disk (below) with the files of its WAL
// and its block store (wal.FileWAL, wal.FileBlocks): a crash of type PC is a
// process crash of that disk, and a crash of type PL is a power loss (one
// seeded plan for the run). A restart builds a new WAL, a new block store and a
// new node on the same disk, and calls Node.Start (restart steps 1-6 of C2).
// Between a crash and the restart, and for a node that is down at the end, the
// checks of the sim use the last height and hashes that the node reported, with
// no disk read. A store read error of a check fails the run with node-alive.
// The digest has a record for each crash
// (time, node, type) and each restart (time, node). A crash at time 0 comes
// after the Start actions of all nodes.
//
// Connections and Reply (task block-sync, A-08). A Send or Broadcast frame
// arrives with from = node.Unknown and a conn that holds the sender, the receiver
// and the instance of each (mkConn). Reply(conn, frame) delivers only a
// BlockResponse, to the sender of conn, with from = the replier, through the same
// network model; it is not delivered if either instance changed at the delivery
// time (Observation: ObsLoss with LossClosed). A Reply is one send action in the
// digest, and its delivery is one delivered input. A sync commit writes a record
// recSync (height, peer) just before its recDecide record.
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
	// NonHonest lists the validators that are not honest (task invariants R-07, for
	// Byzantine actors). The oracles check only the others, and the run stops when
	// each honest validator reaches TargetHeight. More than f entries, a duplicate or
	// an index outside 0..n-1 is refused before the run (usage). The zero value is
	// all validators honest.
	NonHonest []int

	// onNew is a hook for in-package tests: it gets the sim before the first
	// event, so an Observer or a record callback can read the applications.
	onNew func(*sim)

	// noRetransmit is a test option (retransmission A-03): the sim does not
	// deliver a node.RetransmitTick to the node, so retransmission is off. It is
	// not part of the product: the node, the runtime and cmd/* have no such switch.
	noRetransmit bool

	// byz is a test option (task byzantine-nodes): an actor on the Network of one
	// node. The named scenarios set it themselves; a test of a run that is not a
	// named scenario sets it together with NonHonest. A caller value does not
	// combine with a named scenario.
	byz *byzSpec

	// mix is set by the scenario mix (mix.go) for the run of its configuration: the
	// stop rules of the category, the workload check and the far-future votes.
	mix *mixPlan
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
	Failure  string         // name of the violated invariant (the first in the order of invOrder), or ""
	Detail   string
	Checks   Checks // what the oracles checked (A-08); empty for usage and internal
	// NonHonest is the honest set of the run (Config.NonHonest; a named scenario sets it).
	NonHonest []int
	// Counts are the counts of a named scenario or of a run with an actor (task
	// byzantine-nodes A-05); nil for the other runs.
	Counts *ScenarioCounts
	// Mix is the category and the main configuration of a run of the scenario mix
	// (task mass-runner A-04); nil for each other scenario.
	Mix *MixInfo
}

type eventKind byte

const (
	evDeliver eventKind = iota + 1
	evTimer
	evCrash
	evRestart
	evCall // a test callback (Config-less seam: sim.at)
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
	recDecide      byte = 0x30 // commit (both sources): H, R, block hash, commit encoding
	recSync        byte = 0x31 // sync commit (R-08): H (8 bytes), peer (1 byte); just before its recDecide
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
	// sinst is the instance of the sender at the send time (a Send or Broadcast delivery).
	sinst uint64
	// reply: the delivery of a Reply. from is the replier, node the requester, and
	// conn the connection of the request (checked at the delivery time).
	reply bool
	conn  node.ConnID
	// injected: the frame comes from the test seam inject, not from a node.
	injected bool
	call     func() // evCall
}

// Connection identity (R-07, A-08). A ConnID of the sim holds the sender and
// the receiver of the request and the instance of each, so that a test and the
// delivery check read it with no table. A restart of either node changes the
// instance, so the connection is closed.
const connFlag node.ConnID = 1 << 63

func mkConn(sender, receiver int, sinst, rinst uint64) node.ConnID {
	return connFlag | node.ConnID(sender)<<48 | node.ConnID(receiver)<<40 | node.ConnID(sinst&0xfffff)<<20 | node.ConnID(rinst&0xfffff)
}

// connParts reads a ConnID of the sim; ok is false for any other value.
func connParts(c node.ConnID) (sender, receiver int, sinst, rinst uint64, ok bool) {
	if c&connFlag == 0 {
		return 0, 0, 0, 0, false
	}
	return int(c >> 48 & 0xff), int(c >> 40 & 0xff), uint64(c >> 20 & 0xfffff), uint64(c & 0xfffff), true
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
	stores [nodes]*wal.FileBlocks // the block store object of the current instance of each node
	apps   [nodes]*app.KV         // the application of each node instance (a restart builds a new one)
	wals   [nodes]*wal.FileWAL    // the WAL object of the current instance of each node
	inst   [nodes]uint64          // node instance; a crash starts a new one

	// disks: one sim disk for each node (R-06, A-04). The WAL and the block
	// store of each node instance are files on it; a crash applies to it.
	disks [nodes]*Disk
	gen   types.Hash    // the genesis hash (block 0)
	plan  PowerLossPlan // the plan of each power loss of the run
	// down: the node has crashed and has not restarted. The sim's own checks use
	// rep for it, with no disk read (R-06).
	down [nodes]bool
	rep  [nodes]reported
	// fatal is the first store read error of a sim check; it fails the run with node-alive.
	fatal error
	// Test hooks (in-package tests only; nil by default; they change no event, digest or output).
	onBuild   func(node int, n *node.Node, w *wal.FileWAL, st *wal.FileBlocks) // each node instance
	onRestart func(node int, d *Disk)                                          // at a restart, before the new instance is built
	onFrame   func(node int, frame []byte)                                     // each frame that a node sends
	// filter drops a frame that the network model delivers (true: drop), at the send
	// time; reply tells a Reply. onDeliver sees each frame before the node does (sender
	// is the sim sender; from and conn are what the node gets). newLog gives the log
	// handler of node i. They are test seams; inject and at schedule test events.
	filter    func(from, to int, frame []byte, reply bool) bool
	onDeliver func(to, sender int, from node.Peer, conn node.ConnID, frame []byte)
	newLog    func(node int) slog.Handler
	// armed[i]: the frame in delivery to node i is a BlockResponse from armedPeer[i];
	// the first Append during that delivery is a sync commit (R-08).
	armed     [nodes]bool
	armedPeer [nodes]int
	vs        types.ValidatorSet
	keys      [nodes]ed25519.PrivateKey
	events    int
	work      []ClientTx // the workload submissions that did not occur yet, in list order
	obs       func(Observation)
	// onRecord is a test hook: it sees each digest record before it is hashed.
	onRecord func(kind byte, node int, data []byte)
	// onIntent is a test hook: it sees each intent (with its Snap) when a node persists it.
	// It is nil by default and only an in-package test sets it (runSimHook). It changes
	// no event, no digest and no output.
	onIntent func(node int, in wal.Intent)
	// noRetransmit: see Config.noRetransmit.
	noRetransmit bool

	// The oracles (oracle.go): the honest set, the records that they read, the
	// fault configuration and the test options. tweak changes the oracle input
	// before the check (an input seam of the tests; nil by default).
	honest [nodes]bool
	col    collector
	faults Faults
	tweak  func(*oracleInput)

	// Named scenarios and actors (scenario.go). scn is nil for a run with neither.
	// scnTweak changes the input of the expected-result check, and mutate changes
	// a frame at its send (input seams of the tests; nil by default).
	seed     uint64
	scn      *scenarioState
	scnTweak func(*scnInput)
	mutate   func(from, to int, frame []byte) []byte

	// The scenario mix (mix.go, workload.go): its plan (nil for each other run), the
	// workload submissions that happened, the input seam of the workload check, and
	// the counts of that check.
	mix     *mixPlan
	subs    []submission
	wlTweak func(*wlInput)
	wlStats wlStats
}

// reported is the last state that a node told the sim: its committed height
// and the block hashes. The sim's checks use it for a node that is down, so
// they read no disk for it (R-06).
type reported struct {
	h      types.Height
	hashes map[types.Height]types.Hash
}

// hookWAL gives each persisted intent to the test hook, then persists it.
type hookWAL struct {
	node.WAL
	self int
	hook func(node int, in wal.Intent)
}

func (w hookWAL) Persist(in wal.Intent) error {
	w.hook(w.self, in)
	return w.WAL.Persist(in)
}

// walOf is the WAL of node i, wrapped only when the test hook is set.
func (s *sim) walOf(i int) node.WAL {
	if s.onIntent == nil {
		return s.wals[i]
	}
	return hookWAL{WAL: s.wals[i], self: i, hook: s.onIntent}
}

// diskSeed is the seed of the disk of node i: it comes from the run seed and
// the index, with no draw from the run random source (A-04).
func diskSeed(seed uint64, i int) uint64 {
	in := binary.BigEndian.AppendUint64([]byte("sim-disk"), seed)
	in = append(in, byte(i))
	return binary.BigEndian.Uint64(sum(in))
}

// powerPlan is the one plan of each power loss of a run: the seed picks the
// torn form; the directory choices come from the seed of each disk (A-04).
func powerPlan(seed uint64) PowerLossPlan {
	in := binary.BigEndian.AppendUint64([]byte("sim-plan"), seed)
	v := binary.BigEndian.Uint64(sum(in))
	return PowerLossPlan{Torn: Torn{Form: TornForm(1 + v%3), K: int(v >> 8 % 64)}}
}

// height is the committed height of node i for a sim check. A node that is up
// gives it from its block store; a store error fails the run (node-alive),
// never a zero. A node that is down gives its last reported height.
func (s *sim) height(i int) types.Height {
	if s.down[i] {
		return s.rep[i].h
	}
	h := s.nodes[i].Height()
	if err := s.nodes[i].Err(); err != nil && s.fatal == nil {
		s.fatal = fmt.Errorf("node %d: %w", i, err)
	}
	return h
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

// build makes a node instance on the disk of node i. It makes a new WAL, a new
// block store and a new node: no memory state of an earlier instance stays
// (R-06). It reads nothing from the disk; Start does.
func (s *sim) build(i int) *node.Node {
	s.apps[i] = app.NewKV()
	s.wals[i] = wal.NewFileWAL(s.disks[i])
	s.stores[i] = wal.NewFileBlocks(s.disks[i], s.gen)
	n := s.newNode(i)
	if s.scn != nil {
		s.scn.insts = append(s.scn.insts, instRec{node: i, n: n})
	}
	if s.onBuild != nil {
		s.onBuild(i, n, s.wals[i], s.stores[i])
	}
	return n
}

func (s *sim) newNode(i int) *node.Node {
	var net node.Network = &simNet{s: s, self: i}
	if s.scn != nil {
		net = s.scn.network(s, i, net, s.apps[i])
	}
	return node.New(
		node.Config{ChainID: chainID, Self: types.ValidatorIndex(i), Validators: s.vs, BufferRounds: node.BufferRounds,
			// P, the sync delay and the sync request timeout of the liveness bound (A-05): the node gets them from the sim, not from its defaults.
			RetransmitPeriod: retransmitP, SyncDelay: syncDelay, SyncRequestTimeout: syncReqTimeout,
			Consensus: consensus.Config{
				ProposeBase: toBase, ProposeDelta: toDelta,
				PrevoteBase: toBase, PrevoteDelta: toDelta,
				PrecommitBase: toBase, PrecommitDelta: toDelta,
			}},
		node.Deps{Net: net, Timers: &simTimers{s: s, self: i, inst: s.inst[i]}, Clock: s, WAL: s.walOf(i),
			Store: &recStore{FileBlocks: s.stores[i], s: s, self: i}, App: s.apps[i], Signer: signer{s.keys[i]}, Log: s.logger(i)})
}

// logger is the log of node i: discarded, or the handler of the test seam.
func (s *sim) logger(i int) *slog.Logger {
	var h slog.Handler = slog.DiscardHandler
	if s.newLog != nil {
		h = s.newLog(i)
	}
	if s.scn != nil { // the counts read the events, then pass them on
		h = &scnLog{inner: h, st: s.scn, node: i}
	}
	return slog.New(h)
}

// runSim is run that also gives the sim (tests only).
func runSim(cfg Config, onRecord func(kind byte, node int, data []byte)) (*sim, Result) {
	return runSimHook(cfg, onRecord, nil)
}

// runSimHook is runSim with an optional observer of the persisted intents (tests only).
func runSimHook(cfg Config, onRecord func(kind byte, node int, data []byte), onIntent func(node int, in wal.Intent)) (*sim, Result) {
	if cfg.Scenario == ScenarioMix {
		return runMix(cfg, onRecord, onIntent)
	}
	res := Result{Seed: cfg.Seed, Scenario: cfg.Scenario}
	var plan scenarioPlan
	named := false
	if cfg.Scenario != ScenarioHappy {
		if plan, named = planOf(cfg.Scenario, cfg.Seed); !named {
			res.Failure, res.Detail = "usage", "unknown scenario "+cfg.Scenario
			return nil, res
		}
		// A named scenario sets Faults and NonHonest (and the actor) itself: a caller
		// value that is not zero is refused before the first event.
		if !cfg.Faults.isZero() || len(cfg.NonHonest) != 0 || cfg.byz != nil {
			res.Failure, res.Detail = "usage", "scenario "+cfg.Scenario+" sets Faults and NonHonest: the caller value must be zero"
			return nil, res
		}
		cfg.Faults, cfg.NonHonest, cfg.byz = plan.faults, plan.nonHonest, plan.byz
		cfg.TargetHeight = max(cfg.TargetHeight, plan.target)
	}
	res.NonHonest = slices.Clone(cfg.NonHonest)
	if err := cfg.Faults.validate(nodes); err != nil {
		res.Failure, res.Detail = "usage", "faults: "+err.Error()
		return nil, res
	}
	honest := [nodes]bool{true, true, true, true}
	for i, v := range cfg.NonHonest {
		if v < 0 || v >= nodes || !honest[v] || i >= (nodes-1)/3 {
			res.Failure, res.Detail = "usage", fmt.Sprintf("non-honest validators %v: at most %d, each once, in 0..%d", cfg.NonHonest, (nodes-1)/3, nodes-1)
			return nil, res
		}
		honest[v] = false
	}
	rng := rand.New(rand.NewPCG(cfg.Seed, 0x636f6e73656e7375))
	s := &sim{net: newNetwork(cfg.Faults, nodes, rng), digest: sha256.New(), onRecord: onRecord, obs: cfg.Observer, onIntent: onIntent,
		work: slices.Clone(cfg.Workload), noRetransmit: cfg.noRetransmit, honest: honest, faults: cfg.Faults, seed: cfg.Seed, mix: cfg.mix}
	if named || cfg.byz != nil {
		if !named {
			plan = scenarioPlan{b: -1, c: -1}
			if cfg.byz != nil {
				plan.b = cfg.byz.node
			}
			plan.faults = cfg.Faults
		}
		s.scn = newScenarioState(cfg.Scenario, plan, cfg.byz)
	}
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
	s.gen, s.plan = gen, powerPlan(cfg.Seed)
	for i := range s.nodes {
		s.disks[i] = NewDisk(diskSeed(cfg.Seed, i))
		for _, d := range []string{"wal", "blocks"} { // test-only Mkdir: durable empty directories
			if err := s.disks[i].Mkdir(d); err != nil {
				res.Failure, res.Detail = "internal", err.Error()
				return nil, res
			}
		}
		s.rep[i].hashes = map[types.Height]types.Hash{}
		s.nodes[i] = s.build(i)
	}

	// fail ends the run. The oracles check the records of the run also after liveness
	// or node-alive (R-01), but not after a workload error (a test defect).
	fail := func(inv, detail string) (*sim, Result) {
		res.Failure, res.Detail = inv, detail
		res = s.finish(res)
		if inv == "usage" {
			return s, res
		}
		return s, s.verdict(res)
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
	if s.mix != nil && s.mix.farFuture {
		s.scheduleFarFuture()
	}
	limit := cfg.Faults.TimeLimit
	for {
		done := s.reached(cfg.TargetHeight)
		if s.fatal != nil {
			return fail(InvNodeAlive, s.fatal.Error())
		}
		if done && s.mix != nil { // the stop rule of the mix category (mix.go)
			done = s.mixDone()
		}
		if done {
			break
		}
		if len(s.q) == 0 || s.events >= maxEvents || (limit > 0 && s.q[0].at >= limit) {
			if s.workloadLate(cfg.TargetHeight) { // the verdict names the missing transaction
				break
			}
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
			from, conn := node.Unknown, mkConn(e.from, e.node, e.sinst, s.inst[e.node])
			if e.reply {
				// The connection check is at the delivery time: neither instance changed.
				rq, rp, rqi, rpi, ok := connParts(e.conn)
				if !ok || rq != e.node || rp != e.from || s.inst[rq] != rqi || s.inst[rp] != rpi {
					s.observe(Observation{Kind: ObsLoss, At: e.sent, Node: e.node, From: e.from, Frame: [32]byte(sum(e.frame)), Reason: LossClosed, DeliverAt: e.at})
					continue
				}
				from, conn = node.Peer(e.from), e.conn
				s.armed[e.node], s.armedPeer[e.node] = true, e.from
			}
			fh := sum(e.frame)
			if e.injected { // a frame that a node sent was collected at its send
				s.col.frame(e.node, s.now, false, fh, e.frame)
			}
			s.observe(Observation{Kind: ObsDeliver, At: s.now, Node: e.node, From: e.from, Frame: [32]byte(fh)})
			s.record(recDeliver, e.node, fh)
			if s.onDeliver != nil {
				s.onDeliver(e.node, e.from, from, conn, e.frame)
			}
			if s.scn != nil {
				s.scn.onDeliver(s, e.node, e.from, e.frame)
			}
			err = s.nodes[e.node].OnMessage(from, conn, e.frame)
			s.armed[e.node] = false
		case evCall:
			e.call()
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
			s.down[e.node] = true
			if e.crash == CrashPower {
				s.disks[e.node].PowerLoss(s.plan)
			} else {
				s.disks[e.node].ProcessCrash()
			}
		case evRestart:
			s.observe(Observation{Kind: ObsRestart, At: s.now, Node: e.node})
			s.record(recRestart, e.node, nil)
			if s.onRestart != nil {
				s.onRestart(e.node, s.disks[e.node])
			}
			s.down[e.node] = false
			if s.scn != nil {
				s.scn.onRestart(e.node, s.now)
			}
			s.nodes[e.node] = s.build(e.node)
			err = s.nodes[e.node].Start()
			if s.scn != nil && err == nil {
				s.scn.onStarted(s, e.node)
			}
		}
		if err != nil {
			return fail(InvNodeAlive, fmt.Sprintf("node %d: %v", e.node, err))
		}
		if err := s.submitDue(); err != nil {
			return fail("usage", err.Error())
		}
	}
	return s, s.verdict(s.finish(res))
}

// submitDue submits the workload transactions whose trigger height is reached,
// in list order. A SubmitTx error is a fault of the workload (a test bug) or a
// stopped node, and ends the run.
func (s *sim) submitDue() error {
	kept := s.work[:0]
	for _, w := range s.work {
		if s.height(w.Node) < w.Height {
			kept = append(kept, w)
			continue
		}
		h, err := s.nodes[w.Node].SubmitTx(w.Tx)
		if err != nil {
			return fmt.Errorf("workload: SubmitTx at node %d: %w", w.Node, err)
		}
		s.record(recSubmit, w.Node, h[:])
		s.subs = append(s.subs, submission{node: w.Node, at: s.now, hash: h})
	}
	s.work = kept
	return nil
}

func sum(b []byte) []byte { h := sha256.Sum256(b); return h[:] }

func (s *sim) reached(target types.Height) bool {
	ok := true
	for i := range s.nodes { // no early return: each node reports its height to the sim
		if s.height(i) < target && s.honest[i] { // a node that is not honest does not hold the run
			ok = false
		}
	}
	return ok
}

func (s *sim) heights() []types.Height {
	hs := make([]types.Height, nodes)
	for i := range s.nodes {
		hs[i] = s.height(i)
	}
	return hs
}

// hashOf is the hash of block h of node i for a sim check. A node that is up
// gives it from its block store, and a read error is an error, never a zero
// hash (R-06). A node that is down gives the hash that it reported.
func (s *sim) hashOf(i int, h types.Height) (types.Hash, error) {
	if s.down[i] {
		bh, ok := s.rep[i].hashes[h]
		if !ok {
			return types.Hash{}, fmt.Errorf("node %d: no reported hash of height %d", i, h)
		}
		return bh, nil
	}
	b, _, err := s.stores[i].Load(h)
	if err != nil {
		return types.Hash{}, fmt.Errorf("node %d: block store: %w", i, err)
	}
	return b.Hash(), nil
}

// finish adds the final chain of each node to the digest and fills the result.
// A store read error of a node that is up fails the run with node-alive, when
// no other failure is set.
func (s *sim) finish(res Result) Result {
	fatal := func(err error) {
		if res.Failure == "" {
			res.Failure, res.Detail = InvNodeAlive, err.Error()
		}
	}
	for i := range s.nodes {
		var h types.Height
		if s.down[i] {
			h = s.rep[i].h
		} else {
			var err error
			if h, err = s.stores[i].Height(); err != nil {
				fatal(fmt.Errorf("node %d: block store: %w", i, err))
				continue
			}
		}
		for k := types.Height(1); k <= h; k++ {
			bh, err := s.hashOf(i, k)
			if err != nil {
				fatal(err)
				break
			}
			s.record(recFinal, i, bh[:])
		}
	}
	res.Events, res.Heights = s.events, s.heights()
	if s.fatal != nil {
		fatal(s.fatal)
	}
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
	if s.onFrame != nil {
		s.onFrame(node, frame)
	}
	kind := recSendOther
	if t, _, err := types.DecodeFrame(frame); err == nil {
		switch t {
		case types.FrameProposal:
			kind = recSendPropose
		case types.FrameVote:
			kind = recSendVote
		}
	}
	fh := sum(frame)
	s.record(kind, node, fh)
	s.col.frame(node, s.now, true, fh, frame)
	if s.scn != nil {
		s.scn.onSend(node, frame)
	}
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
	if s.scn != nil {
		s.scn.onCopy(s, from, int(to), frame)
	}
	// A send before a crash with the delivery in the crash window is lost at the
	// delivery time, so that the run before the crash is the same (R-04).
	if s.filter != nil && s.filter(from, int(to), frame, false) || s.scn != nil && s.scn.drop(int(to), frame) {
		return
	}
	if s.mutate != nil {
		frame = s.mutate(from, int(to), frame)
	}
	s.schedule(r.at-s.now, event{kind: evDeliver, node: int(to), from: from, frame: frame, doomed: r.late, sent: s.now, sinst: s.inst[from]})
}

// Reply records one send action, then queues the delivery of a BlockResponse
// frame to the sender of the connection, with from = the replier, through the
// network model (R-07). A frame of another type, or a connection that is not a
// connection of this node as receiver, is not delivered. It does not block and
// has no queue limit; the connection check is at the delivery time.
func (n *simNet) Reply(conn node.ConnID, frame []byte) {
	s := n.s
	s.recordSend(n.self, frame)
	rq, rp, _, _, ok := connParts(conn)
	if t, _, err := types.DecodeFrame(frame); !ok || rp != n.self || err != nil || t != types.FrameBlockResponse {
		return
	}
	r := s.net.route(s.now, n.self, rq)
	if s.obs != nil {
		h := [32]byte(sum(frame))
		s.obs(Observation{Kind: ObsSend, At: s.now, Node: rq, From: n.self, Frame: h, DeliverAt: r.at})
		if r.lost && !r.late {
			s.obs(Observation{Kind: ObsLoss, At: s.now, Node: rq, From: n.self, Frame: h, Reason: r.reason, DeliverAt: r.at})
		}
	}
	if (r.lost && !r.late) || (s.filter != nil && s.filter(n.self, rq, frame, true)) {
		return
	}
	s.schedule(r.at-s.now, event{kind: evDeliver, node: rq, from: n.self, frame: frame, doomed: r.late, sent: s.now, reply: true, conn: conn})
}

// inject queues a frame for node to, delivered after the given time with no
// network model (test seam). reply: it arrives as a Reply of node from.
func (s *sim) inject(after time.Duration, to, from int, frame []byte, reply bool) {
	s.schedule(after, event{kind: evDeliver, node: to, from: from, frame: frame, sent: s.now, sinst: s.inst[from], reply: reply, injected: true,
		conn: mkConn(to, from, s.inst[to], s.inst[from])})
}

// at queues a test callback at the virtual time now+after.
func (s *sim) at(after time.Duration, f func()) { s.schedule(after, event{kind: evCall, call: f}) }

type simTimers struct {
	s    *sim
	self int
	inst uint64 // the node instance that owns the timers
}

func (t *simTimers) After(d time.Duration, ev node.TimerEvent) {
	t.s.observe(Observation{Kind: ObsSchedule, At: t.s.now, Node: t.self, DeliverAt: t.s.now + d, Timer: ev})
	t.s.recordSchedule(t.self, d, ev)
	if ct, ok := ev.(node.ConsensusTimeout); ok {
		t.s.col.round(t.self, t.s.now, ct.In.H, ct.In.R)
	}
	t.s.schedule(d, event{kind: evTimer, node: t.self, timer: ev, inst: t.inst})
}

// recStore records the Decide action of the core: the node appends the block
// and the commit at the moment of the decision.
type recStore struct {
	*wal.FileBlocks
	s    *sim
	self int
}

// Append records the Decide, then stores the block. A block that is stored is a
// height that the node reported: the sim keeps its hash for the checks of a
// node that is down.
func (r *recStore) Append(b types.Block, c types.Commit) error {
	syncCommit, peer := r.s.armed[r.self], -1
	if syncCommit {
		peer = r.s.armedPeer[r.self] // the first Append in the delivery of a BlockResponse is its sync commit (R-08)
		r.s.armed[r.self] = false
		d := binary.BigEndian.AppendUint64(nil, uint64(b.Header.Height))
		r.s.record(recSync, r.self, append(d, byte(r.s.armedPeer[r.self])))
	}
	r.s.recordDecide(r.self, b, c)
	r.s.col.commits = append(r.s.col.commits, commitRec{node: r.self, at: r.s.now, sync: syncCommit, peer: peer, b: b, c: c})
	if err := r.FileBlocks.Append(b, c); err != nil {
		return err
	}
	rep := &r.s.rep[r.self]
	rep.h = b.Header.Height
	rep.hashes[rep.h] = b.Hash()
	return nil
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
