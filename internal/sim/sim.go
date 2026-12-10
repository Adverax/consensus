// Package sim runs n = 4 honest validators on one goroutine with a virtual
// clock and a seeded event queue (contract C8, ADR-0002). It injects no faults
// in the walking skeleton; message delays are random but seeded, so one seed
// gives one run and one event digest.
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
}

// Result is the outcome of one run.
type Result struct {
	Seed     uint64
	Scenario string
	Digest   [sha256.Size]byte
	Events   int            // events processed
	Discards uint64         // messages of height h+2 or more that the nodes discarded (sync trigger (a))
	Heights  []types.Height // committed height of each node
	Failure  string         // name of the violated invariant, or ""
	Detail   string
}

type eventKind byte

const (
	evDeliver eventKind = iota + 1
	evTimer
)

type event struct {
	at    time.Duration
	seq   uint64
	kind  eventKind
	node  int
	frame []byte
	timer node.TimerEvent
}

type queue []event

func (q queue) Len() int { return len(q) }
func (q queue) Less(i, j int) bool {
	return q[i].at < q[j].at || (q[i].at == q[j].at && q[i].seq < q[j].seq)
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
	rng    *rand.Rand
	now    time.Duration // virtual time
	seq    uint64
	q      queue
	digest hash.Hash
	nodes  [nodes]*node.Node
	stores [nodes]*chain.MemStore
	events int
}

// Run executes one seed to the target height, or to the first failure.
func Run(cfg Config) Result {
	res := Result{Seed: cfg.Seed, Scenario: cfg.Scenario}
	if cfg.Scenario != ScenarioHappy {
		res.Failure, res.Detail = "usage", "unknown scenario "+cfg.Scenario
		return res
	}
	s := &sim{rng: rand.New(rand.NewPCG(cfg.Seed, 0x636f6e73656e7375)), digest: sha256.New()}
	vs, keys := validators(cfg.Seed)
	gen, err := types.GenesisHash(chainID, vs)
	if err != nil {
		res.Failure, res.Detail = "internal", err.Error()
		return res
	}
	for i := range s.nodes {
		s.stores[i] = chain.NewMemStore(gen)
		s.nodes[i] = node.New(
			node.Config{ChainID: chainID, Self: types.ValidatorIndex(i), Validators: vs, BufferRounds: 4, Consensus: consensus.Config{
				ProposeBase: time.Second, ProposeDelta: 500 * time.Millisecond,
				PrevoteBase: time.Second, PrevoteDelta: 500 * time.Millisecond,
				PrecommitBase: time.Second, PrecommitDelta: 500 * time.Millisecond,
			}},
			node.Deps{Net: &simNet{s: s, self: i}, Timers: &simTimers{s: s, self: i}, Clock: s, WAL: wal.NewMem(),
				Store: s.stores[i], App: app.Stub{}, Signer: signer{keys[i]}, Log: slog.New(slog.DiscardHandler)})
	}

	fail := func(inv, detail string) Result {
		res.Failure, res.Detail = inv, detail
		return s.finish(res)
	}
	for i, n := range s.nodes {
		if err := n.Start(); err != nil {
			return fail(InvNodeAlive, fmt.Sprintf("node %d: %v", i, err))
		}
	}
	for !s.reached(cfg.TargetHeight) {
		if len(s.q) == 0 || s.events >= maxEvents {
			return fail(InvLiveness, fmt.Sprintf("heights %v after %d events", s.heights(), s.events))
		}
		e := heap.Pop(&s.q).(event)
		s.now, s.events = e.at, s.events+1
		var err error
		switch e.kind {
		case evDeliver:
			s.record(byte(e.kind), e.node, sum(e.frame))
			err = s.nodes[e.node].OnMessage(node.Unknown, 0, e.frame)
		case evTimer:
			s.record(byte(e.kind), e.node, nil)
			err = s.nodes[e.node].OnTimer(e.timer)
		}
		if err != nil {
			return fail(InvNodeAlive, fmt.Sprintf("node %d: %v", e.node, err))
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
	return s.finish(res)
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
			s.record(0xFF, i, bh[:])
		}
	}
	res.Events, res.Heights = s.events, s.heights()
	for _, n := range s.nodes {
		res.Discards += n.SyncDiscards()
	}
	s.digest.Sum(res.Digest[:0])
	return res
}

// record adds one record to the event digest: kind, virtual time, node, content hash.
func (s *sim) record(kind byte, node int, data []byte) {
	var b [10]byte
	b[0], b[1] = kind, byte(node)
	binary.BigEndian.PutUint64(b[2:], uint64(s.now))
	s.digest.Write(b[:])
	s.digest.Write(data)
}

func (s *sim) schedule(after time.Duration, e event) {
	s.seq++
	e.at, e.seq = s.now+after, s.seq
	heap.Push(&s.q, e)
}

// delay is the message latency: 1 ms to 20 ms, from the seeded generator.
func (s *sim) delay() time.Duration {
	return time.Millisecond + time.Duration(s.rng.Int64N(int64(19*time.Millisecond)))
}

// Now is the virtual time, for logs only.
func (s *sim) Now() time.Time { return time.Unix(0, 0).Add(s.now) }

type simNet struct {
	s    *sim
	self int
}

func (n *simNet) Send(to types.ValidatorIndex, frame []byte) {
	n.s.record(0x10, n.self, sum(frame))
	n.s.schedule(n.s.delay(), event{kind: evDeliver, node: int(to), frame: frame})
}

func (n *simNet) Broadcast(frame []byte) {
	for i := 0; i < nodes; i++ {
		if i != n.self {
			n.Send(types.ValidatorIndex(i), frame)
		}
	}
}

// Reply has no caller in the skeleton (BlockResponse is a later task).
func (n *simNet) Reply(node.ConnID, []byte) {}

type simTimers struct {
	s    *sim
	self int
}

func (t *simTimers) After(d time.Duration, ev node.TimerEvent) {
	t.s.record(0x20, t.self, binary.BigEndian.AppendUint64(nil, uint64(d)))
	t.s.schedule(d, event{kind: evTimer, node: t.self, timer: ev})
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
