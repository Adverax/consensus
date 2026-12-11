package consensus

import (
	"testing"
	"time"

	"github.com/adverax/consensus/internal/types"
)

// AC-03: lines 22-27, proposal with validRound = -1.
func TestL22to27_AC03_PrevoteRule(t *testing.T) {
	t.Run("a_valid_no_lock", func(t *testing.T) {
		c := newCore(t, 3)
		c.wantVotes("proposal", c.prop(0, types.NoRound, bv), pre(0, valOf(bv))) // lines 24, 27
		c.wantState("after", StepPrevote, 0)
		c.wantNoLocks("after")
		mustNone(t, "e: the same proposal again", c.prop(0, types.NoRound, bv))
		c.wantNoLocks("after e")
	})
	t.Run("b_valid_locked_on_the_same_block", func(t *testing.T) {
		c := newCore(t, 3)
		c.lockIn(0, bv)
		c.toRound(1)
		c.wantVotes("proposal", c.prop(1, types.NoRound, bv), pre(1, valOf(bv)))
		c.wantState("after", StepPrevote, 1)
		c.wantLocks("after", 0, blkp(bv), 0, blkp(bv))
	})
	t.Run("c_valid_locked_on_another_block", func(t *testing.T) {
		c := newCore(t, 3)
		c.lockIn(0, bw)
		c.toRound(1)
		c.wantVotes("proposal", c.prop(1, types.NoRound, bv), pre(1, nilV)) // line 26
		c.wantState("after", StepPrevote, 1)
		c.wantLocks("after", 0, blkp(bw), 0, blkp(bw))
		mustNone(t, "f: a second, different proposal of the same round", c.prop(1, types.NoRound, bx))
		c.wantState("after f", StepPrevote, 1)
		c.wantLocks("after f", 0, blkp(bw), 0, blkp(bw))
	})
	t.Run("d_invalid_no_lock", func(t *testing.T) {
		c := newCore(t, 3)
		c.p.markBad(bv)
		c.wantVotes("proposal", c.prop(0, types.NoRound, bv), pre(0, nilV)) // line 26
		c.wantState("after", StepPrevote, 0)
		c.wantNoLocks("after")
	})
}

// AC-04: lines 28-33, proposal with a valid round.
func TestL28to33_AC04_PrevoteRuleWithValidRound(t *testing.T) {
	// early gives 2f+1 = 3 prevotes of round r for b from validators 0, 1, 2.
	early := func(c *tc, r types.Round, b types.Block) {
		t.Helper()
		for _, from := range []int{0, 1, 2} {
			mustNone(t, "prevote", c.prevote(r, from, valOf(b)))
		}
	}
	t.Run("a_no_lock", func(t *testing.T) {
		c := newCore(t, 3)
		c.toRound(1)
		early(c, 0, bv)
		c.wantVotes("proposal", c.prop(1, 0, bv), pre(1, valOf(bv)))
		c.wantState("after", StepPrevote, 1)
		c.wantNoLocks("after")
	})
	t.Run("b_locked_on_v_at_a_round_above_vr", func(t *testing.T) {
		c := newCore(t, 3)
		early(c, 0, bv)
		c.toRound(1)
		c.lockIn(1, bv)
		c.toRound(2)
		c.wantVotes("proposal", c.prop(2, 0, bv), pre(2, valOf(bv)))
		c.wantLocks("after", 1, blkp(bv), 1, blkp(bv))
	})
	t.Run("c_locked_on_w_at_a_round_below_vr", func(t *testing.T) {
		c := newCore(t, 3)
		c.lockIn(0, bw)
		c.toRound(2)
		early(c, 1, bv)
		c.wantVotes("proposal", c.prop(2, 1, bv), pre(2, valOf(bv))) // lockedRound 0 <= vr 1
		c.wantState("after", StepPrevote, 2)
		c.wantLocks("after", 0, blkp(bw), 0, blkp(bw))
	})
	t.Run("d_locked_on_w_at_a_round_above_vr", func(t *testing.T) {
		c := newCore(t, 3)
		early(c, 0, bv)
		c.toRound(1)
		c.lockIn(1, bw)
		c.toRound(2)
		c.wantVotes("proposal", c.prop(2, 0, bv), pre(2, nilV)) // line 32: lockedRound 1 > vr 0
		c.wantState("after", StepPrevote, 2)
		c.wantLocks("after", 1, blkp(bw), 1, blkp(bw))
	})
	t.Run("e_invalid", func(t *testing.T) {
		c := newCore(t, 3)
		c.p.markBad(bv)
		c.toRound(1)
		early(c, 0, bv)
		c.wantVotes("proposal", c.prop(1, 0, bv), pre(1, nilV))
		c.wantState("after", StepPrevote, 1)
		c.wantNoLocks("after")
	})
	t.Run("f_only_2f_prevotes", func(t *testing.T) {
		c := newCore(t, 3)
		c.toRound(1)
		mustNone(t, "prevote", c.prevote(0, 0, valOf(bv)))
		mustNone(t, "prevote", c.prevote(0, 1, valOf(bv)))
		mustNone(t, "proposal", c.prop(1, 0, bv))
		c.wantState("after", StepPropose, 1)
	})
	t.Run("g_prevotes_after_the_proposal", func(t *testing.T) {
		c := newCore(t, 3)
		c.toRound(1)
		mustNone(t, "proposal", c.prop(1, 0, bv))
		mustNone(t, "prevote 0", c.prevote(0, 0, valOf(bv)))
		mustNone(t, "prevote 1", c.prevote(0, 1, valOf(bv)))
		c.wantVotes("prevote 2", c.prevote(0, 2, valOf(bv)), pre(1, valOf(bv))) // with the input that completes 2f+1
		c.wantState("after", StepPrevote, 1)
	})
	t.Run("h_proposal_at_step_prevote", func(t *testing.T) {
		c := newCore(t, 3)
		c.toRound(1)
		c.wantVotes("timeoutPropose", c.timeout(1, StepPropose), pre(1, nilV))
		early(c, 0, bv)
		c.wantVotes("proposal", c.prop(1, 0, bv))
		c.wantState("after", StepPrevote, 1)
	})
	t.Run("i_2f1_prevotes_in_vr_not_all_for_v", func(t *testing.T) {
		c := newCore(t, 3)
		c.toRound(1)
		mustNone(t, "prevote for v", c.prevote(0, 0, valOf(bv)))
		mustNone(t, "prevote for w", c.prevote(0, 1, valOf(bw)))
		mustNone(t, "prevote for nil", c.prevote(0, 2, nilV))
		mustNone(t, "proposal", c.prop(1, 0, bv)) // 2f+1 prevotes in vr, but only one for id(v)
		c.wantState("after", StepPropose, 1)
		c.wantNoLocks("after")
	})
	t.Run("j_2f1_prevotes_in_vr_all_for_w", func(t *testing.T) {
		c := newCore(t, 3)
		c.toRound(1)
		early(c, 0, bw)
		mustNone(t, "proposal", c.prop(1, 0, bv)) // 2f+1 prevotes in vr, all for id(w) != id(v)
		c.wantState("after", StepPropose, 1)
		c.wantNoLocks("after")
	})
}

// AC-05: lines 34-35 and 47-48, "for the first time".
func TestL34to35_AC05_PrevoteTimeout(t *testing.T) {
	want := ScheduleTimeout{H: 1, R: 0, Step: StepPrevote, Delay: 200 * time.Millisecond}
	t.Run("a_at_step_prevote", func(t *testing.T) {
		c := newCore(t, 3)
		c.timeout(0, StepPropose)
		acts := c.feedMixed(types.KindPrevote, 0)
		if len(acts) != 1 || acts[0] != want {
			t.Fatalf("got %+v", acts)
		}
		mustNone(t, "4th prevote", c.prevote(0, 3, nilV))
	})
	t.Run("b_at_step_propose", func(t *testing.T) {
		c := newCore(t, 3)
		mustNone(t, "2f+1 prevotes at step propose", c.feedMixed(types.KindPrevote, 0))
		acts := c.timeout(0, StepPropose) // the step changes to prevote
		if ts := timersOf(acts); len(ts) != 1 || ts[0] != want {
			t.Fatalf("got %+v", acts)
		}
		c.wantVotes("timeoutPropose", acts, pre(0, nilV))
		mustNone(t, "4th prevote", c.prevote(0, 3, nilV))
	})
	t.Run("d_lower_round", func(t *testing.T) {
		c := newCore(t, 3)
		c.toRound(1)
		mustNone(t, "prevotes of round 0", c.feedMixed(types.KindPrevote, 0))
		mustNone(t, "precommits of round 0", c.feedMixed(types.KindPrecommit, 0))
	})
}

func TestL47to48_AC05_PrecommitTimeout(t *testing.T) {
	want := ScheduleTimeout{H: 1, R: 0, Step: StepPrecommit, Delay: 300 * time.Millisecond}
	for _, step := range []Step{StepPropose, StepPrevote, StepPrecommit} {
		c := newCore(t, 3)
		if step >= StepPrevote {
			c.timeout(0, StepPropose)
		}
		if step >= StepPrecommit {
			c.timeout(0, StepPrevote)
		}
		acts := c.feedMixed(types.KindPrecommit, 0)
		if len(acts) != 1 || acts[0] != want {
			t.Fatalf("step %d: got %+v", step, acts)
		}
		mustNone(t, "4th precommit", c.precommit(0, 3, nilV))
		c.wantState("after", step, 0)
	}
}
