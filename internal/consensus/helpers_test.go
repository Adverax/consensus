package consensus

import (
	"reflect"
	"testing"
	"time"

	"github.com/adverax/consensus/internal/types"
)

// Helpers of the Algorithm 1 rule tests (consensus-core). A "core unit" is one
// Machine of n = 4 (f = 1, quorum 3), height 1, driven with Handle only: no
// network and no timers (PC-06).

// cfg3 has a different base and delta for each step.
var cfg3 = Config{
	ProposeBase: 100 * time.Millisecond, ProposeDelta: 10 * time.Millisecond,
	PrevoteBase: 200 * time.Millisecond, PrevoteDelta: 20 * time.Millisecond,
	PrecommitBase: 300 * time.Millisecond, PrecommitDelta: 30 * time.Millisecond,
}

var (
	bv   = blockAt(1, 1) // block "v"
	bw   = blockAt(1, 2) // block "w"
	bx   = blockAt(1, 3)
	nilV = types.Value{}
)

func valOf(b types.Block) types.Value { return types.ValueOf(b.Hash()) }

func blkp(b types.Block) *types.Block { return &b }

// recPorts records the calls; Valid is false for the blocks in bad.
type recPorts struct {
	getValue, valid int
	bad             map[types.Hash]bool
}

func (p *recPorts) GetValue(h types.Height) types.Block { p.getValue++; return blockAt(h, 0) }

func (p *recPorts) Valid(b types.Block) bool { p.valid++; return !p.bad[b.Hash()] }

func (p *recPorts) markBad(b types.Block) {
	if p.bad == nil {
		p.bad = map[types.Hash]bool{}
	}
	p.bad[b.Hash()] = true
}

// tc is a core unit for height 1.
type tc struct {
	t     *testing.T
	m     *Machine
	p     *recPorts
	self  int
	start []Action
}

func newCoreCfg(t *testing.T, c Config, self int) *tc {
	t.Helper()
	p := &recPorts{}
	m, acts := New(c, validators(4), types.ValidatorIndex(self), p, nil)
	if len(acts) != 0 || m.Height() != 0 {
		t.Fatalf("New(nil): %v, height %d", acts, m.Height())
	}
	x := &tc{t: t, m: m, p: p, self: self}
	x.start = m.Handle(StartHeight{H: 1})
	return x
}

func newCore(t *testing.T, self int) *tc { t.Helper(); return newCoreCfg(t, cfg3, self) }

func proposerOf(r types.Round) int { return int(Proposer(validators(4), 1, r)) }

func signedProposal(t *testing.T, h types.Height, r types.Round, from int, vr types.Round, b types.Block) ProposalIn {
	t.Helper()
	sp, err := types.SignProposal(key(from), chain, types.Proposal{Height: h, Round: r, ValidRound: vr, Value: b.Hash(), Validator: types.ValidatorIndex(from)})
	if err != nil {
		t.Fatal(err)
	}
	return ProposalIn{Proposal: sp, Block: b}
}

// prop gives the proposal of proposer(1, r) with the valid round vr.
func (c *tc) prop(r, vr types.Round, b types.Block) []Action {
	c.t.Helper()
	return c.m.Handle(signedProposal(c.t, 1, r, proposerOf(r), vr, b))
}

func (c *tc) vote(kind types.Kind, r types.Round, from int, val types.Value) []Action {
	c.t.Helper()
	return c.m.Handle(voteIn(c.t, kind, 1, r, from, val))
}

func (c *tc) prevote(r types.Round, from int, val types.Value) []Action {
	c.t.Helper()
	return c.vote(types.KindPrevote, r, from, val)
}

func (c *tc) precommit(r types.Round, from int, val types.Value) []Action {
	c.t.Helper()
	return c.vote(types.KindPrecommit, r, from, val)
}

func (c *tc) timeout(r types.Round, s Step) []Action {
	return c.m.Handle(TimeoutIn{H: 1, R: r, Step: s})
}

// toRound gives timeoutPrecommit until the core is in round r (line 65-67).
func (c *tc) toRound(r types.Round) {
	c.t.Helper()
	for c.m.round < r {
		if acts := c.timeout(c.m.round, StepPrecommit); len(acts) == 0 {
			c.t.Fatalf("no round change at round %d", c.m.round)
		}
	}
}

// voters returns the validators that give 2f+1 = 3 votes: self first, then the lowest others.
func (c *tc) voters() []int {
	out := []int{c.self}
	for i := 0; len(out) < 3; i++ {
		if i != c.self {
			out = append(out, i)
		}
	}
	return out
}

// lockIn drives the core, at step propose of round r with a valid proposal of
// block b, to the lock on b at round r (lines 22-27, 36-43).
func (c *tc) lockIn(r types.Round, b types.Block) {
	c.t.Helper()
	c.prop(r, types.NoRound, b)
	for _, from := range c.voters() {
		c.prevote(r, from, valOf(b))
	}
	if c.m.lockedRound != r || c.m.lockedBlock == nil || c.m.lockedBlock.Hash() != b.Hash() {
		c.t.Fatalf("lockIn(%d): lock is %d", r, c.m.lockedRound)
	}
}

// feedMixed gives the votes of validators 0, 1, 2 for v, w and nil. The first
// two calls give no action; it returns the actions of the third.
func (c *tc) feedMixed(kind types.Kind, r types.Round) []Action {
	c.t.Helper()
	for i, val := range []types.Value{valOf(bv), valOf(bw), nilV} {
		acts := c.vote(kind, r, i, val)
		if i < 2 && len(acts) != 0 {
			c.t.Fatalf("mixed vote %d: want no action, got %+v", i, acts)
		}
		if i == 2 {
			return acts
		}
	}
	return nil
}

func sendsOf(acts []Action) []Action {
	var out []Action
	for _, a := range acts {
		switch a.(type) {
		case SendProposal, SendVote, Decide:
			out = append(out, a)
		}
	}
	return out
}

func timersOf(acts []Action) []ScheduleTimeout {
	var out []ScheduleTimeout
	for _, a := range acts {
		if s, ok := a.(ScheduleTimeout); ok {
			out = append(out, s)
		}
	}
	return out
}

func decidesOf(acts []Action) []Decide {
	var out []Decide
	for _, a := range acts {
		if d, ok := a.(Decide); ok {
			out = append(out, d)
		}
	}
	return out
}

// wv is an expected own vote.
type wv struct {
	kind types.Kind
	r    types.Round
	val  types.Value
}

func pre(r types.Round, val types.Value) wv    { return wv{types.KindPrevote, r, val} }
func precom(r types.Round, val types.Value) wv { return wv{types.KindPrecommit, r, val} }

// wantVotes checks that the sends are exactly the own votes in want, in order,
// and that each carries the snapshot after the call (C1 inv. 5).
func (c *tc) wantVotes(what string, acts []Action, want ...wv) {
	c.t.Helper()
	got := sendsOf(acts)
	if len(got) != len(want) {
		c.t.Fatalf("%s: want %d sends %+v, got %+v", what, len(want), want, got)
	}
	snap := c.m.snapshot()
	for i, g := range got {
		s, ok := g.(SendVote)
		if !ok || s.Vote.Kind != want[i].kind || s.Vote.Round != want[i].r || s.Vote.Value != want[i].val ||
			s.Vote.Height != 1 || int(s.Vote.Validator) != c.self {
			c.t.Fatalf("%s: send %d: want %+v, got %+v", what, i, want[i], g)
		}
		if !reflect.DeepEqual(s.Snap, snap) {
			c.t.Fatalf("%s: send %d: Snap %+v is not the state after the call %+v", what, i, s.Snap, snap)
		}
	}
}

func (c *tc) wantState(what string, step Step, r types.Round) {
	c.t.Helper()
	if c.m.step != step || c.m.round != r {
		c.t.Fatalf("%s: step %d round %d, want step %d round %d", what, c.m.step, c.m.round, step, r)
	}
}

// wantLocks checks the lock and the valid value; a nil block means "none".
func (c *tc) wantLocks(what string, lr types.Round, lb *types.Block, vr types.Round, vb *types.Block) {
	c.t.Helper()
	same := func(a, b *types.Block) bool { return (a == nil) == (b == nil) && (a == nil || a.Hash() == b.Hash()) }
	if c.m.lockedRound != lr || !same(c.m.lockedBlock, lb) || c.m.validRound != vr || !same(c.m.validBlock, vb) {
		c.t.Fatalf("%s: lock (%d, %v) valid (%d, %v), want lock (%d, %v) valid (%d, %v)",
			what, c.m.lockedRound, c.m.lockedBlock != nil, c.m.validRound, c.m.validBlock != nil, lr, lb != nil, vr, vb != nil)
	}
}

func (c *tc) wantNoLocks(what string) {
	c.t.Helper()
	c.wantLocks(what, types.NoRound, nil, types.NoRound, nil)
}

// checkCommit checks a Decide: the block, the round and the precommits (ascending validators, valid signatures).
func checkCommit(t *testing.T, d Decide, r types.Round, b types.Block, voters []types.ValidatorIndex) {
	t.Helper()
	if d.H != 1 || d.R != r || d.Block.Hash() != b.Hash() || d.Commit.Height != 1 || d.Commit.Round != r ||
		d.Commit.BlockHash != b.Hash() || len(d.Commit.Sigs) != len(voters) {
		t.Fatalf("decide %+v, want round %d voters %v", d, r, voters)
	}
	for i, s := range d.Commit.Sigs {
		sb, err := types.Vote{Kind: types.KindPrecommit, Height: 1, Round: r, Value: valOf(b), Validator: s.Validator}.SignBytes(chain)
		if err != nil {
			t.Fatal(err)
		}
		if s.Validator != voters[i] || !types.VerifySig(validators(4).Keys[s.Validator], sb, s.Sig) {
			t.Fatalf("commit entry %d: %+v", i, s)
		}
	}
}
