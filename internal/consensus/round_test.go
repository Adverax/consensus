package consensus

import (
	"math"
	"math/big"
	"testing"
	"time"

	"github.com/adverax/consensus/internal/types"
)

// AC-01 (a): proposer(h, r) = (h-1+r) mod n without overflow.
func TestL11to21_AC01a_ProposerRotation(t *testing.T) {
	for _, n := range []int{4, 7} {
		vs := validators(n)
		check := func(h types.Height, r types.Round) {
			t.Helper()
			want := new(big.Int).SetUint64(uint64(h))
			want.Sub(want, big.NewInt(1)).Add(want, big.NewInt(int64(r))).Mod(want, big.NewInt(int64(n)))
			if got := Proposer(vs, h, r); int64(got) != want.Int64() {
				t.Errorf("n=%d h=%d r=%d: got %d, want %d", n, h, r, got, want)
			}
		}
		for h := types.Height(1); h <= 20; h++ {
			for r := types.Round(0); r <= 20; r++ {
				check(h, r)
			}
		}
		check(math.MaxUint64, types.MaxRound) // the sum wraps in uint64 if it is not made modulo n
		check(math.MaxUint64, 0)
		check(1, types.MaxRound)
	}
}

// AC-01 (b): StartRound(r) by a round skip caused by votes only (lines 11-21).
func TestL11to21_AC01b_StartRoundBySkip(t *testing.T) {
	skipVotes := func(c *tc, r types.Round) []Action {
		t.Helper()
		var others []int
		for i := 0; i < 4 && len(others) < 2; i++ {
			if i != c.self {
				others = append(others, i)
			}
		}
		if acts := c.prevote(r, others[0], nilV); len(acts) != 0 {
			t.Fatalf("one validator: %+v", acts)
		}
		return c.prevote(r, others[1], nilV)
	}
	wantProposal := func(t *testing.T, c *tc, acts []Action, b types.Block, vr types.Round) {
		t.Helper()
		sp, ok := acts[0].(SendProposal)
		if len(acts) != 1 || !ok || sp.Proposal != (types.Proposal{Height: 1, Round: 1, ValidRound: vr, Value: b.Hash(), Validator: types.ValidatorIndex(c.self)}) ||
			sp.Block.Hash() != b.Hash() || sp.Snap.R != 1 || sp.Snap.Step != StepPropose {
			t.Fatalf("want one proposal of round 1 with valid round %d, got %+v", vr, acts)
		}
	}
	wantTimeout := ScheduleTimeout{H: 1, R: 1, Step: StepPropose, Delay: 110 * time.Millisecond}

	t.Run("non-proposer, no valid value", func(t *testing.T) {
		c := newCore(t, 3)
		acts := skipVotes(c, 1)
		if len(acts) != 1 || acts[0] != wantTimeout {
			t.Fatalf("got %+v", acts)
		}
		c.wantState("after skip", StepPropose, 1)
	})
	t.Run("proposer, no valid value", func(t *testing.T) {
		c := newCore(t, 1)
		acts := skipVotes(c, 1)
		wantProposal(t, c, acts, blockAt(1, 0), types.NoRound)
		if c.p.getValue != 1 {
			t.Errorf("GetValue calls %d, want 1", c.p.getValue)
		}
	})
	t.Run("proposer, valid value of round 0", func(t *testing.T) {
		c := newCore(t, 1)
		c.lockIn(0, bv)
		acts := skipVotes(c, 1)
		wantProposal(t, c, acts, bv, 0)
		if c.p.getValue != 0 {
			t.Errorf("GetValue was called %d times", c.p.getValue)
		}
	})
	t.Run("non-proposer, valid value of round 0", func(t *testing.T) {
		c := newCore(t, 3)
		c.lockIn(0, bv)
		acts := skipVotes(c, 1)
		if len(acts) != 1 || acts[0] != wantTimeout {
			t.Fatalf("got %+v", acts)
		}
	})
}

// AC-02: timeout(step, r) = base + r*delta for each step; the overflow case (A-04).
func TestInv9_AC02_TimeoutOfEachStepAndRound(t *testing.T) {
	c := newCore(t, 3)
	at := func(base, delta time.Duration, r types.Round) time.Duration { return base + time.Duration(r)*delta }
	var last [4]time.Duration
	for r := types.Round(0); r <= 5; r++ {
		var acts []Action
		if r == 0 {
			acts = c.start
		} else {
			acts = c.timeout(r-1, StepPrecommit)
		}
		if proposerOf(r) != 3 { // validator 3 is this core: it proposes in round 3 and schedules no timeoutPropose
			want := ScheduleTimeout{H: 1, R: r, Step: StepPropose, Delay: at(100*time.Millisecond, 10*time.Millisecond, r)}
			if len(acts) != 1 || acts[0] != want {
				t.Fatalf("round %d propose: got %+v, want %+v", r, acts, want)
			}
			if r > 0 && want.Delay <= last[StepPropose] {
				t.Fatalf("propose delay does not increase")
			}
			last[StepPropose] = want.Delay
		}
		c.timeout(r, StepPropose) // nil prevote, step prevote
		acts = c.feedMixed(types.KindPrevote, r)
		want := ScheduleTimeout{H: 1, R: r, Step: StepPrevote, Delay: at(200*time.Millisecond, 20*time.Millisecond, r)}
		if len(acts) != 1 || acts[0] != want {
			t.Fatalf("round %d prevote: got %+v, want %+v", r, acts, want)
		}
		if r > 0 && want.Delay <= last[StepPrevote] {
			t.Fatalf("prevote delay does not increase")
		}
		last[StepPrevote] = want.Delay
		acts = c.feedMixed(types.KindPrecommit, r)
		want = ScheduleTimeout{H: 1, R: r, Step: StepPrecommit, Delay: at(300*time.Millisecond, 30*time.Millisecond, r)}
		if len(acts) != 1 || acts[0] != want {
			t.Fatalf("round %d precommit: got %+v, want %+v", r, acts, want)
		}
		if r > 0 && want.Delay <= last[StepPrecommit] {
			t.Fatalf("precommit delay does not increase")
		}
		last[StepPrecommit] = want.Delay
	}
}

func TestInv9_AC02_TimeoutOverflowSaturates(t *testing.T) {
	const maxD = time.Duration(math.MaxInt64)
	ovf := Config{
		ProposeBase: time.Second, ProposeDelta: 10 * time.Second,
		PrevoteBase: maxD, PrevoteDelta: 1,
		PrecommitBase: 5, PrecommitDelta: maxD,
	}
	for _, k := range []struct {
		step Step
		r    types.Round
		want time.Duration
	}{
		{StepPropose, 3, 31 * time.Second},
		{StepPropose, types.MaxRound, maxD}, // MaxRound * 10 s does not fit
		{StepPrevote, 0, maxD},
		{StepPrevote, 1, maxD},
		{StepPrecommit, 0, 5},
		{StepPrecommit, 1, maxD},
		{StepPrecommit, types.MaxRound, maxD},
	} {
		if got := ovf.timeout(k.step, k.r); got != k.want || got < 0 {
			t.Errorf("timeout(%d, %d) = %v, want %v", k.step, k.r, got, k.want)
		}
	}
	// Through the core: a skip to MaxRound schedules the largest delay.
	c := newCoreCfg(t, ovf, 0) // validator 0 is not proposer(1, MaxRound) = 3
	c.prevote(types.MaxRound, 1, nilV)
	acts := c.prevote(types.MaxRound, 2, nilV)
	want := ScheduleTimeout{H: 1, R: types.MaxRound, Step: StepPropose, Delay: maxD}
	if len(acts) != 1 || acts[0] != want {
		t.Fatalf("got %+v, want %+v", acts, want)
	}
}

// AC-09: the timeout handlers change the state (lines 57-67).
func TestL57to67_AC09_TimeoutHandlers(t *testing.T) {
	// reach puts a new core of validator self at the step of round 0.
	reach := func(t *testing.T, self int, step Step) *tc {
		c := newCore(t, self)
		if step >= StepPrevote {
			c.timeout(0, StepPropose)
		}
		if step >= StepPrecommit {
			c.timeout(0, StepPrevote)
		}
		c.wantState("reach", step, 0)
		return c
	}
	t.Run("a_propose_timeout_at_propose", func(t *testing.T) { // lines 57-60
		c := reach(t, 3, StepPropose)
		c.wantVotes("timeoutPropose", c.timeout(0, StepPropose), pre(0, nilV))
		c.wantState("after", StepPrevote, 0)
		mustNone(t, "g: the same timeout again", c.timeout(0, StepPropose))
	})
	t.Run("b_propose_timeout_at_other_steps", func(t *testing.T) {
		for _, step := range []Step{StepPrevote, StepPrecommit} {
			c := reach(t, 3, step)
			mustNone(t, "timeoutPropose", c.timeout(0, StepPropose))
			c.wantState("after", step, 0)
		}
	})
	t.Run("c_prevote_timeout_at_prevote", func(t *testing.T) { // lines 61-64
		c := reach(t, 3, StepPrevote)
		c.wantVotes("timeoutPrevote", c.timeout(0, StepPrevote), precom(0, nilV))
		c.wantState("after", StepPrecommit, 0)
		c.wantNoLocks("after")
		mustNone(t, "g: the same timeout again", c.timeout(0, StepPrevote))
	})
	t.Run("d_prevote_timeout_at_other_steps", func(t *testing.T) {
		for _, step := range []Step{StepPropose, StepPrecommit} {
			c := reach(t, 3, step)
			mustNone(t, "timeoutPrevote", c.timeout(0, StepPrevote))
			c.wantState("after", step, 0)
		}
	})
	t.Run("e_precommit_timeout_at_each_step", func(t *testing.T) { // lines 65-67
		for _, step := range []Step{StepPropose, StepPrevote, StepPrecommit} {
			c := reach(t, 3, step)
			acts := c.timeout(0, StepPrecommit)
			if len(acts) != 1 || acts[0] != (ScheduleTimeout{H: 1, R: 1, Step: StepPropose, Delay: 110 * time.Millisecond}) {
				t.Fatalf("step %d: got %+v", step, acts)
			}
			c.wantState("after", StepPropose, 1)
			mustNone(t, "g: the same timeout again", c.timeout(0, StepPrecommit))

			p := reach(t, 1, step) // validator 1 is proposer(1, 1)
			acts = p.timeout(0, StepPrecommit)
			sp, ok := acts[0].(SendProposal)
			if len(acts) != 1 || !ok || sp.Proposal.Round != 1 || sp.Proposal.ValidRound != types.NoRound || sp.Snap.R != 1 || sp.Snap.Step != StepPropose {
				t.Fatalf("proposer, step %d: got %+v", step, acts)
			}
		}
	})
	t.Run("f_timeouts_that_do_not_match", func(t *testing.T) {
		c := newCore(t, 3)
		c.toRound(1)
		for _, in := range []TimeoutIn{
			{H: 1, R: 0, Step: StepPropose}, {H: 1, R: 2, Step: StepPropose},
			{H: 1, R: 0, Step: StepPrevote}, {H: 1, R: 2, Step: StepPrevote},
			{H: 1, R: 0, Step: StepPrecommit}, {H: 1, R: 2, Step: StepPrecommit},
			{H: 0, R: 1, Step: StepPropose}, {H: 2, R: 1, Step: StepPropose},
			{H: 0, R: 1, Step: StepPrecommit}, {H: 2, R: 1, Step: StepPrecommit},
			{H: 1, R: 1, Step: 0}, {H: 1, R: 1, Step: 4}, {H: 1, R: 1, Step: 255},
		} {
			mustNone(t, "timeout", c.m.Handle(in))
			c.wantState("after", StepPropose, 1)
		}
	})
	t.Run("h_precommit_timeout_at_MaxRound", func(t *testing.T) { // A-04
		c := newCore(t, 0)
		c.prevote(types.MaxRound, 1, nilV)
		c.prevote(types.MaxRound, 2, nilV)
		c.wantState("skip", StepPropose, types.MaxRound)
		mustNone(t, "timeoutPrecommit at MaxRound", c.timeout(types.MaxRound, StepPrecommit))
		c.wantState("after", StepPropose, types.MaxRound)
		// The other handlers still work at MaxRound.
		c.wantVotes("timeoutPropose", c.timeout(types.MaxRound, StepPropose), pre(types.MaxRound, nilV))
	})
}

// AC-10: round skip, lines 55-56 (A-05).
func TestL55to56_AC10_RoundSkip(t *testing.T) {
	t.Run("a_f+1_validators_of_a_higher_round", func(t *testing.T) {
		wantSkip := ScheduleTimeout{H: 1, R: 2, Step: StepPropose, Delay: 120 * time.Millisecond}
		c := newCore(t, 3)
		mustNone(t, "prevote", c.prevote(2, 0, nilV))
		acts := c.precommit(2, 1, nilV) // prevote + precommit
		if len(acts) != 1 || acts[0] != wantSkip {
			t.Fatalf("prevote + precommit: %+v", acts)
		}
		c.wantState("skip", StepPropose, 2)

		c = newCore(t, 3) // proposal + prevote: the rules of round 2 fire on the stored messages in the same call
		mustNone(t, "proposal of round 2", c.m.Handle(signedProposal(t, 1, 2, 2, types.NoRound, bv)))
		acts = c.prevote(2, 0, valOf(bv))
		if len(acts) != 2 || acts[0] != wantSkip {
			t.Fatalf("proposal + prevote: %+v", acts)
		}
		c.wantVotes("proposal + prevote", acts, pre(2, valOf(bv)))
		c.wantState("skip", StepPrevote, 2)

		c = newCore(t, 3) // two precommits
		mustNone(t, "precommit", c.precommit(2, 0, valOf(bv)))
		acts = c.precommit(2, 1, valOf(bw))
		if len(acts) != 1 || acts[0] != wantSkip {
			t.Fatalf("two precommits: %+v", acts)
		}
	})
	t.Run("b_one_validator_only", func(t *testing.T) {
		c := newCore(t, 3)
		mustNone(t, "proposal", c.m.Handle(signedProposal(t, 1, 2, 2, types.NoRound, bv))) // validator 2 is proposer(1, 2)
		mustNone(t, "prevote of the proposer", c.prevote(2, 2, valOf(bv)))
		mustNone(t, "precommit of the proposer", c.precommit(2, 2, valOf(bv)))
		c.wantState("after", StepPropose, 0)
	})
	t.Run("c_lower_round", func(t *testing.T) {
		c := newCore(t, 3)
		c.toRound(2)
		mustNone(t, "prevote of round 1", c.prevote(1, 0, nilV))
		mustNone(t, "prevote of round 1", c.prevote(1, 1, nilV))
		mustNone(t, "precommit of round 0", c.precommit(0, 0, nilV))
		mustNone(t, "precommit of round 0", c.precommit(0, 1, nilV))
		c.wantState("after", StepPropose, 2)
	})
	t.Run("d_proposal_stored_before_the_skip", func(t *testing.T) {
		c := newCore(t, 3)
		mustNone(t, "proposal of round 1", c.m.Handle(signedProposal(t, 1, 1, 1, types.NoRound, bv))) // stored
		acts := c.prevote(1, 0, valOf(bv))                                                            // the second validator
		if len(acts) != 2 || acts[0] != (ScheduleTimeout{H: 1, R: 1, Step: StepPropose, Delay: 110 * time.Millisecond}) {
			t.Fatalf("skip: %+v", acts)
		}
		c.wantVotes("skip", acts, pre(1, valOf(bv))) // the prevote of line 22 and no precommit
		c.wantNoLocks("skip")
		mustNone(t, "own prevote fed back (2 validators)", c.prevote(1, 3, valOf(bv)))
		acts = c.prevote(1, 2, valOf(bv)) // 2f+1 = 3 different validators
		c.wantVotes("lock", acts, precom(1, valOf(bv)))
		c.wantLocks("lock", 1, blkp(bv), 1, blkp(bv))
		c.wantState("lock", StepPrecommit, 1)
	})
	t.Run("e_proposal_from_a_non_proposer", func(t *testing.T) {
		c := newCore(t, 3)
		mustNone(t, "proposal of validator 2 in round 1", c.m.Handle(signedProposal(t, 1, 1, 2, types.NoRound, bv))) // proposer(1, 1) = 1
		mustNone(t, "prevote of validator 0", c.prevote(1, 0, valOf(bv)))
		c.wantState("after", StepPropose, 0)
	})
	t.Run("f_MaxRound", func(t *testing.T) {
		c := newCore(t, 0)
		mustNone(t, "vote 1", c.prevote(types.MaxRound, 1, valOf(bv)))
		acts := c.precommit(types.MaxRound, 2, valOf(bv))
		if len(acts) != 1 {
			t.Fatalf("got %+v", acts)
		}
		c.wantState("skip", StepPropose, types.MaxRound)
		if kv := c.m.KnownVotes(); len(kv) != 2 || kv[0].Vote.Round != types.MaxRound {
			t.Errorf("the votes of round MaxRound were not stored: %+v", kv)
		}
	})
}
