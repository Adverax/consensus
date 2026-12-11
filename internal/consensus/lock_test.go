package consensus

import (
	"testing"

	"github.com/adverax/consensus/internal/types"
)

// AC-06: lines 36-43, lock and valid value.
func TestL36to43_AC06_LockRule(t *testing.T) {
	v := valOf(bv)
	t.Run("a_at_step_prevote", func(t *testing.T) {
		c := newCore(t, 3)
		c.wantVotes("proposal", c.prop(0, types.NoRound, bv), pre(0, v))
		mustNone(t, "prevote 0", c.prevote(0, 0, v))
		mustNone(t, "prevote 1", c.prevote(0, 1, v))
		c.wantVotes("prevote 2", c.prevote(0, 2, v), precom(0, v)) // once, with the new lock in Snap
		c.wantState("after", StepPrecommit, 0)
		c.wantLocks("after", 0, blkp(bv), 0, blkp(bv))
		mustNone(t, "4th prevote", c.prevote(0, 3, v))
	})
	t.Run("b_at_step_precommit", func(t *testing.T) {
		c := newCore(t, 3)
		c.prop(0, types.NoRound, bv)
		c.wantVotes("timeoutPrevote", c.timeout(0, StepPrevote), precom(0, nilV)) // line 61
		mustNone(t, "prevote 0", c.prevote(0, 0, v))
		mustNone(t, "prevote 1", c.prevote(0, 1, v))
		c.wantVotes("prevote 2", c.prevote(0, 2, v)) // no precommit
		c.wantState("after", StepPrecommit, 0)
		c.wantLocks("after", types.NoRound, nil, 0, blkp(bv)) // only the valid value
	})
	t.Run("c_at_step_propose", func(t *testing.T) {
		// The prevotes come first: the rule does not fire at step propose.
		c := newCore(t, 3)
		for _, from := range []int{0, 1, 2} {
			mustNone(t, "prevote", c.prevote(0, from, v))
		}
		c.wantState("before the proposal", StepPropose, 0)
		c.wantNoLocks("before the proposal")
		// The proposal gives the own prevote, then the rule fires as in (a).
		c.wantVotes("proposal", c.prop(0, types.NoRound, bv), pre(0, v), precom(0, v))
		c.wantState("after", StepPrecommit, 0)
		c.wantLocks("after", 0, blkp(bv), 0, blkp(bv))

		// The step changes by the timeout first: the rule fires at step prevote.
		c = newCore(t, 3)
		for _, from := range []int{0, 1, 2} {
			mustNone(t, "prevote", c.prevote(0, from, v))
		}
		c.wantVotes("timeoutPropose", c.timeout(0, StepPropose), pre(0, nilV))
		c.wantNoLocks("no proposal yet")
		c.wantVotes("proposal", c.prop(0, types.NoRound, bv), precom(0, v))
		c.wantLocks("after", 0, blkp(bv), 0, blkp(bv))
	})
	t.Run("d_a_later_round", func(t *testing.T) {
		// As (a) for round 1 with w: the lock and the valid value move.
		c := newCore(t, 3)
		c.lockIn(0, bv)
		c.toRound(1)
		c.wantVotes("proposal", c.prop(1, types.NoRound, bw), pre(1, nilV)) // locked on v
		c.prevote(1, 0, valOf(bw))
		c.prevote(1, 1, valOf(bw))
		c.wantVotes("prevote 2", c.prevote(1, 2, valOf(bw)), precom(1, valOf(bw)))
		c.wantLocks("after", 1, blkp(bw), 1, blkp(bw))

		// As (b) for round 1: only the valid value moves.
		c = newCore(t, 3)
		c.lockIn(0, bv)
		c.toRound(1)
		c.prop(1, types.NoRound, bw)
		c.wantVotes("timeoutPrevote", c.timeout(1, StepPrevote), precom(1, nilV))
		c.prevote(1, 0, valOf(bw))
		c.prevote(1, 1, valOf(bw))
		c.wantVotes("prevote 2", c.prevote(1, 2, valOf(bw)))
		c.wantLocks("after", 0, blkp(bv), 1, blkp(bw))
	})
	t.Run("e_invalid_proposal", func(t *testing.T) {
		c := newCore(t, 3)
		c.p.markBad(bv)
		c.wantVotes("proposal", c.prop(0, types.NoRound, bv), pre(0, nilV))
		for _, from := range []int{0, 1, 2} {
			c.wantVotes("prevote", c.prevote(0, from, v))
		}
		c.wantNoLocks("after")
	})
}

// AC-07: lines 44-46, nil precommit.
func TestL44to46_AC07_NilPrecommit(t *testing.T) {
	feedNil := func(c *tc, upTo int) []Action {
		var acts []Action
		for from := 0; from < upTo; from++ {
			acts = c.prevote(0, from, nilV)
		}
		return acts
	}
	t.Run("a_at_step_prevote", func(t *testing.T) {
		c := newCore(t, 3)
		c.timeout(0, StepPropose)
		mustNone(t, "2 nil prevotes", feedNil(c, 2))
		c.wantVotes("3rd nil prevote", c.prevote(0, 2, nilV), precom(0, nilV))
		c.wantState("after", StepPrecommit, 0)
		c.wantNoLocks("after")
	})
	t.Run("b_at_step_propose", func(t *testing.T) {
		c := newCore(t, 3)
		mustNone(t, "3 nil prevotes at step propose", feedNil(c, 3))
		c.wantState("before", StepPropose, 0)
		c.wantVotes("timeoutPropose", c.timeout(0, StepPropose), pre(0, nilV), precom(0, nilV))
		c.wantState("after", StepPrecommit, 0)
	})
	t.Run("c_at_step_precommit", func(t *testing.T) {
		c := newCore(t, 3)
		c.timeout(0, StepPropose)
		c.timeout(0, StepPrevote)
		c.wantState("before", StepPrecommit, 0)
		mustNone(t, "3 nil prevotes", feedNil(c, 3))
	})
	t.Run("d_2f_nil_and_one_value", func(t *testing.T) {
		c := newCore(t, 3)
		c.timeout(0, StepPropose)
		mustNone(t, "2 nil prevotes", feedNil(c, 2))
		c.wantVotes("prevote id(v)", c.prevote(0, 2, valOf(bv)))
		c.wantState("after", StepPrevote, 0)
	})
}

// AC-08: lines 49-54, decide in any round.
func TestL49to54_AC08_Decide(t *testing.T) {
	v := valOf(bv)
	want := []types.ValidatorIndex{0, 1, 2}
	oneDecide := func(t *testing.T, what string, acts []Action) Decide {
		t.Helper()
		ds := decidesOf(acts)
		if len(ds) != 1 {
			t.Fatalf("%s: want one Decide, got %+v", what, acts)
		}
		if _, last := acts[len(acts)-1].(Decide); !last {
			t.Fatalf("%s: the Decide is not the last action: %+v", what, acts)
		}
		return ds[0]
	}
	t.Run("a_lower_round", func(t *testing.T) {
		c := newCore(t, 3)
		c.prop(0, types.NoRound, bv)
		c.precommit(0, 0, v)
		c.precommit(0, 1, v)
		c.toRound(1)
		acts := c.precommit(0, 2, v)
		if len(sendsOf(acts)) != 1 {
			t.Fatalf("got %+v", acts)
		}
		checkCommit(t, oneDecide(t, "lower", acts), 0, bv, want)
	})
	t.Run("a_current_round", func(t *testing.T) {
		c := newCore(t, 3)
		c.lockIn(0, bv) // step precommit
		mustNone(t, "precommit 0", c.precommit(0, 0, v))
		mustNone(t, "precommit 1", c.precommit(0, 1, v))
		acts := c.precommit(0, 2, v)
		if len(sendsOf(acts)) != 1 {
			t.Fatalf("got %+v", acts)
		}
		checkCommit(t, oneDecide(t, "current", acts), 0, bv, want)
	})
	t.Run("a_higher_round", func(t *testing.T) {
		c := newCore(t, 3)
		c.precommit(2, 0, v)
		c.precommit(2, 1, v) // the skip to round 2
		c.wantState("skip", StepPropose, 2)
		c.wantVotes("proposal", c.prop(2, types.NoRound, bv), pre(2, v))
		acts := c.precommit(2, 2, v)
		if len(sendsOf(acts)) != 1 {
			t.Fatalf("got %+v", acts)
		}
		checkCommit(t, oneDecide(t, "higher", acts), 2, bv, want)

		// The proposal and 2f precommits first; the round skip and the decision in one call.
		c = newCore(t, 3)
		c.m.Handle(signedProposal(t, 1, 2, 2, types.NoRound, bv))
		c.precommit(2, 2, v) // validator 2 only (proposal and precommit): no skip
		c.wantState("no skip", StepPropose, 0)
		acts = c.precommit(2, 0, v) // the second validator: the skip, then the prevote of line 22
		c.wantVotes("skip", acts, pre(2, v))
		c.wantState("skip", StepPrevote, 2)
		acts = c.precommit(2, 1, v)
		checkCommit(t, oneDecide(t, "after skip", acts), 2, bv, want)
	})
	t.Run("b_precommits_before_the_proposal", func(t *testing.T) {
		c := newCore(t, 3)
		for _, from := range []int{0, 1, 2} {
			c.precommit(0, from, v)
		}
		acts := c.prop(0, types.NoRound, bv)
		// Rule order: the decision is checked before the prevote of line 22.
		if len(sendsOf(acts)) != 1 {
			t.Fatalf("got %+v", acts)
		}
		checkCommit(t, oneDecide(t, "proposal last", acts), 0, bv, want)
	})
	t.Run("c_invalid_proposal", func(t *testing.T) {
		c := newCore(t, 3)
		c.p.markBad(bv)
		for _, from := range []int{0, 1, 2} {
			c.precommit(0, from, v)
		}
		acts := c.prop(0, types.NoRound, bv)
		if len(decidesOf(acts)) != 0 {
			t.Fatalf("decided on an invalid proposal: %+v", acts)
		}
	})
	t.Run("d_after_the_decision", func(t *testing.T) {
		c := newCore(t, 3)
		for _, from := range []int{0, 1, 2} {
			c.precommit(0, from, v)
		}
		oneDecide(t, "decide", c.prop(0, types.NoRound, bv))
		mustNone(t, "prevote", c.prevote(0, 3, v))
		mustNone(t, "precommit", c.precommit(0, 3, v))
		mustNone(t, "proposal of round 1", c.prop(1, types.NoRound, bw))
		for _, s := range []Step{StepPropose, StepPrevote, StepPrecommit} {
			mustNone(t, "timeout", c.timeout(0, s))
		}
		mustNone(t, "StartHeight(1)", c.m.Handle(StartHeight{H: 1}))
		if acts := c.m.Handle(StartHeight{H: 2}); len(acts) != 1 || c.m.Height() != 2 {
			t.Fatalf("StartHeight(2): %+v", acts)
		}
	})
}
