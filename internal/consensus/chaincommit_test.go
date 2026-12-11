package consensus

// AC-06 of task chain-commit (R-03): the commit of each Decide that the core
// returns is accepted by VerifyCommit (C10), has Commit.round = Decide.R, and
// holds only precommits of round R for hash(Block) that the core received.
// All votes carry real signatures.

import (
	"testing"

	chn "github.com/adverax/consensus/internal/chain"
	"github.com/adverax/consensus/internal/types"
)

// feeder records the signature of each precommit that it gives to the core.
type feeder struct {
	c    *tc
	sent map[voteKey]types.Signature
}

func newFeeder(c *tc) *feeder { return &feeder{c: c, sent: map[voteKey]types.Signature{}} }

func (f *feeder) precommit(r types.Round, from int, val types.Value) []Action {
	f.c.t.Helper()
	in := voteIn(f.c.t, types.KindPrecommit, 1, r, from, val)
	f.sent[voteKey{r, types.KindPrecommit, types.ValidatorIndex(from)}] = in.Vote.Sig
	return f.c.m.Handle(in)
}

func (f *feeder) check(what string, acts []Action, r types.Round, b types.Block, wantEntries int) {
	f.c.t.Helper()
	ds := decidesOf(acts)
	if len(ds) != 1 {
		f.c.t.Fatalf("%s: want one Decide, got %+v", what, acts)
	}
	d := ds[0]
	if d.H != 1 || d.R != r || d.Commit.Round != r {
		f.c.t.Fatalf("%s: Decide H %d R %d, commit round %d, want round %d", what, d.H, d.R, d.Commit.Round, r)
	}
	if !chn.VerifyCommit(validators(4), chain, d.H, d.Block.Hash(), d.Commit) {
		f.c.t.Fatalf("%s: VerifyCommit refuses the commit %+v", what, d.Commit)
	}
	if d.Block.Hash() != b.Hash() || len(d.Commit.Sigs) != wantEntries {
		f.c.t.Fatalf("%s: block %x, %d entries, want block %x, %d entries", what, d.Block.Hash(), len(d.Commit.Sigs), b.Hash(), wantEntries)
	}
	for _, e := range d.Commit.Sigs {
		sig, ok := f.sent[voteKey{r, types.KindPrecommit, e.Validator}]
		if !ok || sig != e.Sig {
			f.c.t.Fatalf("%s: entry of validator %d is not a precommit of round %d that the core received", what, e.Validator, r)
		}
	}
}

func TestCC_AC06_DecideCommitPassesVerifyCommit(t *testing.T) {
	v := valOf(bv)
	t.Run("a_lower_round", func(t *testing.T) {
		c := newCore(t, 3)
		f := newFeeder(c)
		c.prop(0, types.NoRound, bv)
		f.precommit(0, 0, v)
		f.precommit(0, 1, v)
		c.toRound(1)
		if c.m.round <= 0 {
			t.Fatalf("round %d, want a round above 0", c.m.round)
		}
		// The same validators sent other votes in other rounds.
		f.precommit(1, 0, nilV)
		f.precommit(2, 1, valOf(bw))
		f.precommit(3, 2, nilV)
		f.check("lower", f.precommit(0, 2, v), 0, bv, 3)
	})
	t.Run("a_current_round", func(t *testing.T) {
		c := newCore(t, 3)
		f := newFeeder(c)
		c.lockIn(0, bv)
		f.precommit(1, 0, nilV)
		f.precommit(2, 1, valOf(bw))
		f.precommit(3, 2, nilV)
		f.precommit(0, 0, v)
		f.precommit(0, 1, v)
		if c.m.round != 0 {
			t.Fatalf("round %d, want 0", c.m.round)
		}
		f.check("current", f.precommit(0, 2, v), 0, bv, 3)
	})
	t.Run("a_higher_round", func(t *testing.T) {
		c := newCore(t, 3)
		f := newFeeder(c)
		f.precommit(2, 0, v)
		f.precommit(2, 1, v) // the skip to round 2
		c.wantState("skip", StepPropose, 2)
		c.prop(2, types.NoRound, bv)
		// The same validators sent other votes in other rounds.
		f.precommit(0, 0, nilV)
		f.precommit(0, 1, valOf(bw))
		f.precommit(1, 2, valOf(bx))
		f.precommit(1, 0, nilV)
		f.check("higher", f.precommit(2, 2, v), 2, bv, 3)
	})
	t.Run("b_precommits_before_the_proposal", func(t *testing.T) {
		c := newCore(t, 3)
		f := newFeeder(c)
		f.precommit(1, 0, nilV)
		f.precommit(2, 1, valOf(bw))
		f.precommit(3, 2, nilV)
		for _, from := range []int{0, 1, 2} {
			f.precommit(0, from, v)
		}
		f.check("proposal last", c.prop(0, types.NoRound, bv), 0, bv, 3)
	})
	t.Run("b_fourth_precommit_before_the_proposal", func(t *testing.T) {
		c := newCore(t, 3)
		f := newFeeder(c)
		f.precommit(1, 0, nilV)
		for _, from := range []int{0, 1, 2, 3} {
			f.precommit(0, from, v)
		}
		f.check("four precommits", c.prop(0, types.NoRound, bv), 0, bv, 4)
	})
	t.Run("b_higher_round_proposal_last", func(t *testing.T) {
		c := newCore(t, 3)
		f := newFeeder(c)
		for _, from := range []int{0, 1, 2} {
			f.precommit(2, from, v)
		}
		f.precommit(0, 3, nilV)
		f.check("round 2", c.m.Handle(signedProposal(t, 1, 2, proposerOf(2), types.NoRound, bv)), 2, bv, 3)
	})
}
