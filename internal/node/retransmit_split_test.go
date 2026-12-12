package node

// AC-07 of task retransmission (R-08, RISK-24, RAT-80): the vote-conflicts
// schedule at node level. Three real honest nodes 1, 2, 3 (real core, ingress,
// kv-app, memory stores, retransmission) run on a deterministic test network
// with test timers in virtual time. Validator 0 is Byzantine; it is
// proposer(1, 0), and the test signs its frames.

import (
	"bytes"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/adverax/consensus/internal/app"
	"github.com/adverax/consensus/internal/chain"
	"github.com/adverax/consensus/internal/consensus"
	"github.com/adverax/consensus/internal/types"
	"github.com/adverax/consensus/internal/wal"
)

type vtEvent struct {
	at    time.Duration
	seq   uint64
	node  int
	frame []byte // a delivery, if timer is nil
	timer TimerEvent
}

// vtCluster is the deterministic test network and the virtual clock of the nodes 1..3.
type vtCluster struct {
	t       *testing.T
	now     time.Duration
	seq     uint64
	evs     []vtEvent
	nodes   [4]*Node
	wals    [4]*wal.Mem
	stores  [4]*chain.MemStore
	sent    [4][][]byte
	holding bool      // the frames of the honest nodes to node 1 are held
	held    []vtEvent // in the order of their sending

	w                 types.Block
	ownPrevoteWChecks int // node 1 broadcasts its own prevote id(w): the number of checks
	ownPrevoteWBad    int // ... and of them, KnownVotes() lacks one of the two prevotes of validator 0
}

type vtNet struct {
	c    *vtCluster
	self int
}

const vtLatency = time.Millisecond

func (n vtNet) Send(to types.ValidatorIndex, f []byte) { n.c.enqueue(int(to), f) }
func (n vtNet) Reply(ConnID, []byte)                   {}
func (n vtNet) Broadcast(f []byte) {
	c := n.c
	c.sent[n.self] = append(c.sent[n.self], f)
	if n.self == 1 {
		c.checkOwnPrevoteW(f)
	}
	for to := 1; to <= 3; to++ { // validator 0 receives nothing: it is the test
		if to != n.self {
			c.enqueue(to, f)
		}
	}
}

type vtTimers struct {
	c    *vtCluster
	self int
}

func (t vtTimers) After(d time.Duration, ev TimerEvent) {
	t.c.push(vtEvent{at: t.c.now + d, node: t.self, timer: ev})
}

func (c *vtCluster) push(e vtEvent) {
	c.seq++
	e.seq = c.seq
	c.evs = append(c.evs, e)
}

// enqueue is a send of an honest node: a frame to node 1 is held while holding is set.
func (c *vtCluster) enqueue(to int, f []byte) {
	e := vtEvent{at: c.now + vtLatency, node: to, frame: f}
	if to == 1 && c.holding {
		c.held = append(c.held, e)
		return
	}
	c.push(e)
}

// inject is a frame of the Byzantine validator 0 to the nodes in to.
func (c *vtCluster) inject(f []byte, to ...int) {
	for _, i := range to {
		c.push(vtEvent{at: c.now + vtLatency, node: i, frame: f})
	}
}

// release ends the hold; the held frames come first, in the order of sending.
func (c *vtCluster) release() {
	c.holding = false
	for _, e := range c.held {
		e.at = c.now + vtLatency
		c.push(e)
	}
	c.held = nil
}

// run processes the events with a time up to until, in order of (time, sequence),
// and stops early if stop() is true after an event.
func (c *vtCluster) run(until time.Duration, stop func() bool) {
	for {
		best := -1
		for i, e := range c.evs {
			if e.at <= until && (best < 0 || e.at < c.evs[best].at || (e.at == c.evs[best].at && e.seq < c.evs[best].seq)) {
				best = i
			}
		}
		if best < 0 {
			c.now = until
			return
		}
		e := c.evs[best]
		c.evs = append(c.evs[:best], c.evs[best+1:]...)
		c.now = e.at
		var err error
		if e.timer != nil {
			err = c.nodes[e.node].OnTimer(e.timer)
		} else {
			err = c.nodes[e.node].OnMessage(Unknown, 1, e.frame)
		}
		if err != nil {
			c.t.Fatalf("node %d: %v", e.node, err)
		}
		if stop != nil && stop() {
			return
		}
	}
}

// settle lets the frames that are in flight arrive (a few ms, far below any timer).
func (c *vtCluster) settle() { c.run(c.now+20*time.Millisecond, nil) }

func (c *vtCluster) checkOwnPrevoteW(f []byte) {
	typ, body, err := types.DecodeFrame(f)
	if err != nil || typ != types.FrameVote {
		return
	}
	m, err := types.DecodeVote(body)
	if err != nil || m.Vote.Vote.Validator != 1 || m.Vote.Vote.Kind != types.KindPrevote || m.Vote.Vote.Value != types.ValueOf(c.w.Hash()) {
		return
	}
	var seenV, seenW bool
	for _, sv := range c.nodes[1].core.KnownVotes() {
		if v := sv.Vote; v.Validator == 0 && v.Round == 0 && v.Kind == types.KindPrevote {
			seenW = seenW || v.Value == types.ValueOf(c.w.Hash())
			seenV = seenV || v.Value != types.ValueOf(c.w.Hash())
		}
	}
	c.ownPrevoteWChecks++
	if !seenV || !seenW {
		c.ownPrevoteWBad++
	}
}

func newVTCluster(t *testing.T, w types.Block) *vtCluster {
	t.Helper()
	c := &vtCluster{t: t, holding: true, w: w}
	vs := validators(4)
	gen, err := types.GenesisHash(chainID, vs)
	if err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= 3; i++ {
		c.wals[i], c.stores[i] = wal.NewMem(), chain.NewMemStore(gen)
		c.nodes[i] = New(Config{ChainID: chainID, Self: types.ValidatorIndex(i), Validators: vs, BufferRounds: BufferRounds,
			RetransmitPeriod: 500 * time.Millisecond, // A-01
			Consensus: consensus.Config{ // the sim values
				ProposeBase: time.Second, ProposeDelta: 500 * time.Millisecond,
				PrevoteBase: time.Second, PrevoteDelta: 500 * time.Millisecond,
				PrecommitBase: time.Second, PrecommitDelta: 500 * time.Millisecond,
			}},
			Deps{Net: vtNet{c, i}, Timers: vtTimers{c, i}, Clock: fixedClock{}, WAL: c.wals[i], Store: &wal.MemBlocks{MemStore: c.stores[i]}, App: app.NewKV(),
				Signer: signer{key(i)}, Log: slog.New(slog.NewTextHandler(io.Discard, nil))})
	}
	return c
}

// firstPrevoteOf0 is the value of the first stored prevote of validator 0, round 0, at a node.
func firstPrevoteOf0(n *Node) (types.Value, bool) {
	for _, sv := range n.core.KnownVotes() { // store order inside one (round, kind, validator)
		if v := sv.Vote; v.Validator == 0 && v.Round == 0 && v.Kind == types.KindPrevote {
			return v.Value, true
		}
	}
	return types.Value{}, false
}

func TestRT_AC07_Risk24SplitDecidesAtNodeLevel(t *testing.T) {
	gen, err := types.GenesisHash(chainID, validators(4))
	if err != nil {
		t.Fatal(err)
	}
	txs, state := kvTxs(nil, "split", "w") // a transaction that no honest pool holds
	w := kvBlockOn(t, gen, types.Commit{}, 1, txs, state)
	v := types.Hash{0xEE} // any hash that is not hash(w)
	if v == w.Hash() {
		t.Fatal("fixture: v = hash(w)")
	}
	idV, idW := types.ValueOf(v), types.ValueOf(w.Hash())
	c := newVTCluster(t, w)
	for i := 1; i <= 3; i++ {
		if err := c.nodes[i].Start(); err != nil {
			t.Fatal(err)
		}
	}

	// (1) the prevote id(v) of round 0 to the nodes 1, 2, 3.
	c.inject(vote(t, 0, types.KindPrevote, 1, 0, idV), 1, 2, 3)
	c.settle()
	for i := 1; i <= 3; i++ {
		if got, ok := firstPrevoteOf0(c.nodes[i]); !ok || got != idV {
			t.Fatalf("setup (1): the first stored prevote of validator 0 at node %d is %+v (found %v), want id(v)", i, got, ok)
		}
	}
	// (2) the proposal w of round 0 to the nodes 2 and 3 only.
	c.inject(proposalFrame(t, 0, types.Proposal{Height: 1, Round: 0, ValidRound: types.NoRound, Value: w.Hash(), Validator: 0}, w), 2, 3)
	// (3) the frames between the nodes 2 and 3 arrive; the frames to node 1 are held.
	c.settle()
	if len(c.held) == 0 {
		t.Fatal("setup (3): no frame to node 1 was held")
	}
	// (4) the prevote id(w) of round 0 to the nodes 2 and 3; nil precommits of round 0 to all.
	c.inject(vote(t, 0, types.KindPrevote, 1, 0, idW), 2, 3)
	c.inject(vote(t, 0, types.KindPrecommit, 1, 0, types.Value{}), 1, 2, 3)
	c.settle()
	for i := 2; i <= 3; i++ {
		pc, err := (types.Vote{Kind: types.KindPrecommit, Height: 1, Round: 0, Value: idW, Validator: types.ValidatorIndex(i)}).SignBytes(chainID)
		if err != nil {
			t.Fatal(err)
		}
		var found bool
		for _, in := range c.wals[i].Intents(1) {
			if bytes.Equal(in.SignBytes, pc) {
				found = true
				if in.Snap.LockedRound != 0 || in.Snap.LockedBlock == nil || in.Snap.LockedBlock.Hash() != w.Hash() {
					t.Errorf("setup (4): the precommit intent of node %d has LockedRound %d, LockedBlock %v", i, in.Snap.LockedRound, in.Snap.LockedBlock != nil)
				}
			}
		}
		if !found {
			t.Fatalf("setup (4): node %d persisted no precommit of w", i)
		}
	}
	// (5) validator 0 is silent; the held frames arrive first, then all frames of honest nodes.
	c.release()
	decided := func() bool {
		for i := 1; i <= 3; i++ {
			if c.nodes[i].Height() < 1 {
				return false
			}
		}
		return true
	}
	c.run(3*time.Minute, decided) // round 8 ends before 90 s of virtual time
	if !decided() {
		t.Fatalf("no decision at all three honest nodes in %v of virtual time", c.now)
	}

	// Setup check: node 1's proposal of round 1 is not w.
	var u int
	for _, f := range c.sent[1] {
		if typ, body, _ := types.DecodeFrame(f); typ == types.FrameProposal {
			if m, err := types.DecodeProposal(body); err == nil && m.Proposal.Proposal.Round == 1 {
				u++
				if m.Proposal.Proposal.Value == idW.Hash {
					t.Error("setup: node 1 proposed w in round 1")
				}
			}
		}
	}
	if u == 0 {
		t.Error("setup: node 1 did not propose in round 1")
	}
	// The result: the same block w, in a round r, 2 <= r <= 8.
	for i := 1; i <= 3; i++ {
		b, cm, ok := c.stores[i].Load(1)
		if !ok || b.Hash() != w.Hash() {
			t.Errorf("node %d committed %x (found %v), want w", i, b.Hash(), ok)
		}
		if cm.Round < 2 || cm.Round > 8 {
			t.Errorf("node %d decided in round %d, want 2 <= r <= 8", i, cm.Round)
		}
	}
	if c.ownPrevoteWChecks == 0 {
		t.Error("node 1 never broadcast its own prevote id(w)")
	}
	if c.ownPrevoteWBad != 0 {
		t.Errorf("node 1 broadcast its prevote id(w) %d times without both prevotes of validator 0 in KnownVotes()", c.ownPrevoteWBad)
	}
}
