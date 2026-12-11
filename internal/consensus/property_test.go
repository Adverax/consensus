package consensus

import (
	"math"
	mrand "math/rand"
	"math/rand/v2"
	"reflect"
	"slices"
	"testing"
	"testing/quick"

	"github.com/adverax/consensus/internal/types"
)

// genInput draws an input for a core at height hh (0 before the first
// StartHeight). It draws rounds 0..5, heights hh-1..hh+1, validators with an
// index outside the set, unknown kinds and steps, and proposals of the right
// and the wrong proposer.
func genInput(r *rand.Rand, vs types.ValidatorSet, m *Machine) Input {
	hh := int(m.Height())
	hi := hh
	if hh == 0 || r.IntN(6) == 0 {
		hi = max(hh+r.IntN(3)-1, 0)
	}
	h := types.Height(hi)
	round := m.round // the current round most of the time, so that quorums occur
	if r.IntN(5) < 2 {
		round = types.Round(r.IntN(3))
	}
	if r.IntN(10) == 0 {
		round = types.Round(r.IntN(6))
	}
	tag := byte(0) // two blocks, one of them most of the time
	if r.IntN(4) == 0 {
		tag = byte(1 + r.IntN(2))
	}
	switch k := r.IntN(20); {
	case k == 0:
		return StartHeight{H: types.Height(hh + r.IntN(3))}
	case k <= 4:
		from := types.ValidatorIndex(r.IntN(5))
		if h >= 1 && r.IntN(6) != 0 {
			from = Proposer(vs, h, round)
		}
		b := blockAt(h, tag)
		p := types.Proposal{Height: h, Round: round, ValidRound: types.NoRound, Value: b.Hash(), Validator: from}
		if round > 0 && r.IntN(3) == 0 {
			p.ValidRound = types.Round(r.IntN(int(round)))
		}
		if r.IntN(10) == 0 {
			p.Value = types.Hash{1}
		}
		return ProposalIn{Proposal: types.SignedProposal{Proposal: p}, Block: b}
	case k == 5:
		rr := round
		if r.IntN(2) == 0 {
			rr = m.round // often a timeout that matches
		}
		return TimeoutIn{H: h, R: rr, Step: Step(r.IntN(5))}
	}
	val := valOf(blockAt(h, tag))
	if r.IntN(6) == 0 {
		val = nilV
	}
	kind := types.KindPrevote + types.Kind(r.IntN(2))
	if r.IntN(20) == 0 {
		kind = types.Kind(r.IntN(5))
	}
	return VoteIn{Vote: types.SignedVote{Vote: types.Vote{Kind: kind, Height: h, Round: round, Value: val, Validator: types.ValidatorIndex(r.IntN(5))}}}
}

// sameState compares the state that an observer can see.
func sameState(a, b *Machine) bool {
	return reflect.DeepEqual(a.snapshot(), b.snapshot()) && a.Height() == b.Height() && reflect.DeepEqual(a.KnownVotes(), b.KnownVotes())
}

// AC-12 (a): C1 inv. 1, 4, 5, 6, 10, 11 and C-02 under random input sequences.
func TestInv1_AC12a_Property(t *testing.T) {
	const seed = 20261211
	t.Logf("testing/quick seed %d, 1000 sequences", seed)
	vs := validators(4)
	var decisions, rounds int
	prop := func(s uint64) bool {
		r := rand.New(rand.NewPCG(s, 11))
		self := types.ValidatorIndex(r.IntN(4))
		mk := func() *Machine {
			m, _ := New(cfg3, vs, self, &recPorts{}, nil)
			return m
		}
		a, b, d := mk(), mk(), mk() // a and b: same sequence; d: each input two times
		for i := 0; i < 80; i++ {
			in := Input(StartHeight{H: 1})
			if i > 0 {
				in = genInput(r, vs, a)
			}
			x, y := a.Handle(in), b.Handle(in)
			if !reflect.DeepEqual(x, y) || !sameState(a, b) {
				t.Logf("seed %d step %d input %+v: %+v vs %+v", s, i, in, x, y)
				return false
			}
			d1, d2 := d.Handle(in), d.Handle(in)
			if !reflect.DeepEqual(d1, x) || len(d2) != 0 || !sameState(a, d) {
				t.Logf("seed %d step %d input %+v: one copy %+v, two copies %+v then %+v", s, i, in, x, d1, d2)
				return false
			}
			snap := a.snapshot()
			for _, act := range x {
				switch act := act.(type) {
				case SendVote:
					if !reflect.DeepEqual(act.Snap, snap) {
						t.Logf("seed %d step %d: Snap is not the state after the call", s, i)
						return false
					}
				case SendProposal:
					if !reflect.DeepEqual(act.Snap, snap) {
						t.Logf("seed %d step %d: Snap is not the state after the call", s, i)
						return false
					}
				case Decide:
					decisions++
					if len(act.Commit.Sigs) < vs.Quorum() || act.Commit.BlockHash != act.Block.Hash() || act.Commit.Height != act.H || act.Commit.Round != act.R {
						t.Logf("bad Decide %+v", act)
						return false
					}
					if !slices.IsSortedFunc(act.Commit.Sigs, func(p, q types.CommitSig) int { return int(p.Validator) - int(q.Validator) }) {
						t.Logf("commit not in validator order %+v", act.Commit)
						return false
					}
				}
			}
			kv := a.KnownVotes()
			for j, v := range kv {
				if v.Vote.Round > a.round || v.Vote.Height != a.Height() || (j > 0 && !voteOrdered(kv[j-1].Vote, v.Vote)) {
					t.Logf("seed %d step %d: KnownVotes order or range", s, i)
					return false
				}
			}
			rounds = max(rounds, int(a.round))
		}
		return true
	}
	if err := quick.Check(prop, &quick.Config{MaxCount: 1000, Rand: mrand.New(mrand.NewSource(seed))}); err != nil {
		t.Fatal(err)
	}
	t.Logf("decisions %d, highest round %d", decisions, rounds)
	if decisions == 0 {
		t.Error("no sequence reached a decision: the generator is too weak")
	}
}

// voteOrdered is the C1 r17 order of KnownVotes: (round, kind, validator) does not decrease; two votes with the
// same key are two stored votes of one validator, so their values differ (the store order is not checked here).
func voteOrdered(a, b types.Vote) bool {
	if a.Round != b.Round {
		return a.Round < b.Round
	}
	if a.Kind != b.Kind {
		return a.Kind < b.Kind
	}
	if a.Validator != b.Validator {
		return a.Validator < b.Validator
	}
	return a.Value != b.Value
}

// AC-12 (b), C1 r17 inv. 4: a conflicting vote of a validator in (round, kind) is stored only with f+1 = 2 other
// validators that have a stored vote for its value (T-05). n = 4, core 3. Old form (C1 r16): only the first vote
// counted and the second vote of validator 0 gave no action (design-note section 7, item 1).
func TestInv4_AC12b_FirstVoteCountsOnly(t *testing.T) {
	x, y := valOf(bv), valOf(bw)
	for _, kind := range []types.Kind{types.KindPrevote, types.KindPrecommit} {
		c := newCore(t, 3)
		c.prop(0, types.NoRound, bv)
		c.vote(kind, 0, 0, y) // validator 0 votes for w first
		c.vote(kind, 0, 1, x) // 1 other validator votes for v
		before := c.m.snapshot()
		mustNone(t, "conflicting vote of validator 0 with 1 other supporter (f)", c.vote(kind, 0, 0, x))
		if !reflect.DeepEqual(before, c.m.snapshot()) {
			t.Errorf("kind %d: the state changed", kind)
		}
		if kv := c.m.KnownVotes(); len(kv) != 2 {
			t.Errorf("kind %d: %d votes known, want 2 (the refused vote is not kept)", kind, len(kv))
		}
		c.vote(kind, 0, 2, x) // 2 other validators have a stored vote for v (f+1)
		before = c.m.snapshot()
		acts := c.vote(kind, 0, 0, x) // now stored; 3 different validators for v
		if kind == types.KindPrevote {
			c.wantVotes("prevote x of validator 0 with support 2", acts, precom(0, x))
			c.wantLocks("lock v", 0, &bv, 0, &bv)
		} else {
			d := decidesOf(acts)
			if len(d) != 1 {
				t.Fatalf("precommit v of validator 0 with support 2: want Decide, got %+v", acts)
			}
			checkCommit(t, d[0], 0, bv, []types.ValidatorIndex{0, 1, 2})
		}
		if kind == types.KindPrevote && reflect.DeepEqual(before, c.m.snapshot()) {
			t.Errorf("kind %d: the stored conflicting vote did not change the state", kind)
		}
		if kv := c.m.KnownVotes(); len(kv) != 4 {
			t.Errorf("kind %d: %d votes known, want 4 (3 first votes, 1 conflicting vote)", kind, len(kv))
		}
		if kind == types.KindPrevote {
			// The nil vote has no supporter: refused, no state change.
			before = c.m.snapshot()
			mustNone(t, "nil vote of validator 0 (no supporter)", c.vote(kind, 0, 0, nilV))
			if !reflect.DeepEqual(before, c.m.snapshot()) || len(c.m.KnownVotes()) != 4 {
				t.Errorf("kind %d: the nil vote changed the state", kind)
			}
		}
	}
}

// AC-12 (c): invalid inputs give no action, no panic and no state change.
func TestInv4_AC12c_InvalidInputs(t *testing.T) {
	c := newCore(t, 3)
	c.prevote(0, 0, valOf(bv)) // some stored state
	raw := func(kind types.Kind, h types.Height, r types.Round, from types.ValidatorIndex) Input {
		return VoteIn{Vote: types.SignedVote{Vote: types.Vote{Kind: kind, Height: h, Round: r, Value: valOf(bv), Validator: from}}}
	}
	rawProp := func(h types.Height, r types.Round, from types.ValidatorIndex, vr types.Round) Input {
		p := types.Proposal{Height: h, Round: r, ValidRound: vr, Value: bv.Hash(), Validator: from}
		return ProposalIn{Proposal: types.SignedProposal{Proposal: p}, Block: bv}
	}
	for name, in := range map[string]Input{
		"round -1":                     raw(types.KindPrevote, 1, -1, 0),
		"round -1 precommit":           raw(types.KindPrecommit, 1, -1, 0),
		"validator 4":                  raw(types.KindPrevote, 1, 0, 4),
		"validator 65535":              raw(types.KindPrecommit, 1, 0, math.MaxUint16),
		"kind 0":                       raw(0, 1, 0, 0),
		"kind proposal":                raw(types.KindProposal, 1, 0, 0),
		"kind 4":                       raw(4, 1, 0, 0),
		"height 0":                     raw(types.KindPrevote, 0, 0, 0),
		"height 2":                     raw(types.KindPrevote, 2, 0, 0),
		"proposal round -1":            rawProp(1, -1, 0, -1),
		"proposal of a non-proposer":   rawProp(1, 0, 1, -1),
		"proposal valid round = round": rawProp(1, 1, 1, 1),
		"proposal valid round -2":      rawProp(1, 1, 1, -2),
		"proposal height 2":            rawProp(2, 0, 1, -1),
		"timeout step 0":               TimeoutIn{H: 1, R: 0, Step: 0},
		"timeout step 9":               TimeoutIn{H: 1, R: 0, Step: 9},
		"timeout height 2":             TimeoutIn{H: 2, R: 0, Step: StepPropose},
		"StartHeight(1)":               StartHeight{H: 1},
		"StartHeight(3)":               StartHeight{H: 3},
		"StartHeight(0)":               StartHeight{H: 0},
	} {
		before, votes := c.m.snapshot(), len(c.m.votes)
		mustNone(t, name, c.m.Handle(in))
		if !reflect.DeepEqual(before, c.m.snapshot()) || len(c.m.votes) != votes || len(c.m.proposals) != 0 {
			t.Errorf("%s: the state changed", name)
		}
	}
	mustNone(t, "nil input", c.m.Handle(nil))
	// A vote of round MaxRound is stored, with no action and no panic.
	votes := len(c.m.votes)
	mustNone(t, "vote of round MaxRound", c.m.Handle(raw(types.KindPrevote, 1, types.MaxRound, 0)))
	if len(c.m.votes) != votes+1 {
		t.Error("the vote of round MaxRound was not stored")
	}
	if kv := c.m.KnownVotes(); len(kv) != 1 || kv[0].Vote.Round != 0 {
		t.Errorf("a future-round vote is in KnownVotes: %+v", kv)
	}
}

// AC-12 (d): all sends of one call carry the same Snap, equal to the state after the call (C1 inv. 5).
func TestInv5_AC12d_SendsShareSnap(t *testing.T) {
	multi := func(name string, acts []Action, c *tc) {
		t.Helper()
		sends := sendsOf(acts)
		if len(sends) < 2 {
			t.Fatalf("%s: want more than one send, got %+v", name, acts)
		}
		snap := c.m.snapshot()
		for _, s := range sends {
			var got Snapshot
			switch s := s.(type) {
			case SendVote:
				got = s.Snap
			case SendProposal:
				got = s.Snap
			}
			if !reflect.DeepEqual(got, snap) {
				t.Errorf("%s: Snap %+v, state after the call %+v", name, got, snap)
			}
		}
	}
	c := newCore(t, 3)
	for _, from := range []int{0, 1, 2} {
		c.prevote(0, from, valOf(bv))
	}
	multi("prevote and precommit", c.prop(0, types.NoRound, bv), c)

	c = newCore(t, 3)
	for _, from := range []int{0, 1, 2} {
		c.prevote(0, from, nilV)
	}
	multi("timeoutPropose with 2f+1 nil prevotes", c.timeout(0, StepPropose), c)
}

// AC-12 (e): KnownVotes has the votes of rounds 0..current round, own and nil votes
// included, no future-round vote, in the order round, kind, validator.
func TestInv12_AC12e_KnownVotes(t *testing.T) {
	c := newCore(t, 3)
	c.precommit(0, 3, nilV) // own nil precommit fed back, in no sorted order
	c.prevote(0, 3, nilV)
	c.precommit(0, 0, nilV)
	c.prevote(0, 0, valOf(bv))
	c.toRound(1)
	c.prevote(1, 3, nilV)
	c.prevote(1, 1, nilV)
	c.prevote(1, 0, nilV) // 2f+1 nil prevotes at step propose
	c.wantVotes("timeoutPropose", c.timeout(1, StepPropose), pre(1, nilV), precom(1, nilV))
	c.precommit(1, 3, nilV)
	c.prevote(3, 2, valOf(bv)) // a future round: stored, not returned
	type k struct {
		kind types.Kind
		r    types.Round
		from types.ValidatorIndex
	}
	want := []k{
		{types.KindPrevote, 0, 0}, {types.KindPrevote, 0, 3}, {types.KindPrecommit, 0, 0}, {types.KindPrecommit, 0, 3},
		{types.KindPrevote, 1, 0}, {types.KindPrevote, 1, 1}, {types.KindPrevote, 1, 3}, {types.KindPrecommit, 1, 3},
	}
	var got []k
	for _, v := range c.m.KnownVotes() {
		got = append(got, k{v.Vote.Kind, v.Vote.Round, v.Vote.Validator})
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("KnownVotes %+v, want %+v", got, want)
	}
	for _, v := range c.m.KnownVotes() {
		if v.Vote.Kind == types.KindPrevote && v.Vote.Round == 0 && v.Vote.Validator == 0 && v.Vote.Value != valOf(bv) {
			t.Error("value of a vote changed")
		}
		if v.Vote.Validator == 3 && v.Vote.Value != nilV {
			t.Error("a nil vote is not kept as nil")
		}
	}
}
