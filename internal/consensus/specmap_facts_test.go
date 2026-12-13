package consensus

import (
	"testing"

	"github.com/adverax/consensus/internal/types"
)

// Tests of the specification map (docs/spec-map.md, "Differences from
// Algorithm 1"): code facts and deviations that no other test shows directly.

// C1 inv. 8: a proposer that is restored at step propose gets timeoutPropose
// (Algorithm 1 lines 14-21 give the proposer a proposal and no timeout), and the
// core sends no proposal for the restored round.
func TestSM_RestoredProposerSchedulesTimeoutPropose(t *testing.T) {
	snap := Snapshot{H: 1, R: 0, Step: StepPropose, LockedRound: types.NoRound, ValidRound: types.NoRound}
	if Proposer(validators(4), 1, 0) != 0 {
		t.Fatal("validator 0 must be proposer(1, 0)")
	}
	m, acts, p := restoreCore(t, 0, &snap)
	want := ScheduleTimeout{H: 1, R: 0, Step: StepPropose, Delay: cfg3.timeout(StepPropose, 0)}
	if len(acts) != 1 || acts[0] != want {
		t.Fatalf("New: %+v, want %+v", acts, want)
	}
	out := m.Handle(TimeoutIn{H: 1, R: 0, Step: StepPropose})
	sv, ok := out[0].(SendVote)
	if len(out) != 1 || !ok || sv.Vote.Kind != types.KindPrevote || sv.Vote.Value != nilV {
		t.Fatalf("timeoutPropose of the restored proposer: %+v", out)
	}
	if p.getValue != 0 {
		t.Errorf("GetValue called %d times", p.getValue)
	}
}

// C1 inv. 8, 13 and the snapshot of C1 (no "for the first time" flags): after a
// restore the conditions of lines 34, 36 and 47 start again in the restored round.
func TestSM_RestoreStartsFirstTimeConditionsAgain(t *testing.T) {
	mixed := []types.Value{valOf(bv), valOf(bw), nilV}
	feed := func(t *testing.T, m *Machine, kind types.Kind) []Action {
		t.Helper()
		var out []Action
		for i, val := range mixed {
			out = m.Handle(voteIn(t, kind, 1, 0, i, val))
			if i < 2 && len(out) != 0 {
				t.Fatalf("vote %d: want no action, got %+v", i, out)
			}
		}
		return out
	}
	t.Run("line 34 at step prevote", func(t *testing.T) {
		snap := Snapshot{H: 1, R: 0, Step: StepPrevote, LockedRound: types.NoRound, ValidRound: types.NoRound}
		m, acts, _ := restoreCore(t, 3, &snap)
		if len(acts) != 1 {
			t.Fatalf("New: %+v", acts)
		}
		want := ScheduleTimeout{H: 1, R: 0, Step: StepPrevote, Delay: cfg3.timeout(StepPrevote, 0)}
		if out := feed(t, m, types.KindPrevote); len(out) != 1 || out[0] != want {
			t.Fatalf("2f+1 prevotes after the restore: %+v, want %+v", out, want)
		}
	})
	t.Run("line 47 at step precommit", func(t *testing.T) {
		snap := Snapshot{H: 1, R: 0, Step: StepPrecommit, LockedRound: types.NoRound, ValidRound: types.NoRound}
		m, acts, _ := restoreCore(t, 3, &snap)
		if len(acts) != 1 {
			t.Fatalf("New: %+v", acts)
		}
		want := ScheduleTimeout{H: 1, R: 0, Step: StepPrecommit, Delay: cfg3.timeout(StepPrecommit, 0)}
		if out := feed(t, m, types.KindPrecommit); len(out) != 1 || out[0] != want {
			t.Fatalf("2f+1 precommits after the restore: %+v, want %+v", out, want)
		}
	})
	t.Run("line 36 at step precommit", func(t *testing.T) {
		snap := Snapshot{H: 1, R: 0, Step: StepPrecommit, LockedRound: 0, LockedBlock: blkp(bv), ValidRound: 0, ValidBlock: blkp(bv)}
		m, _, _ := restoreCore(t, 3, &snap)
		if m.lockRuleRun {
			t.Fatal("the line 36 flag is set after the restore")
		}
		mustNone(t, "proposal", m.Handle(signedProposal(t, 1, 0, 0, types.NoRound, bv)))
		for _, from := range []int{0, 1, 2} {
			mustNone(t, "prevote", m.Handle(voteIn(t, types.KindPrevote, 1, 0, from, valOf(bv))))
		}
		if !m.lockRuleRun || m.lockedRound != 0 || m.validRound != 0 {
			t.Errorf("line 36 after the restore: run %v, lock %d, valid %d", m.lockRuleRun, m.lockedRound, m.validRound)
		}
	})
}

// Valid is computed one time for each proposal and kept (the core does not call
// it again for lines 22-33, 36 and 49 of the same proposal).
func TestSM_ValidIsCalledOnceForEachProposal(t *testing.T) {
	c := newCore(t, 1)
	c.wantVotes("proposal", c.prop(0, types.NoRound, bv), pre(0, valOf(bv)))
	for _, from := range c.voters() {
		c.prevote(0, from, valOf(bv))
	}
	var decided []Decide
	for _, from := range c.voters() {
		decided = append(decided, decidesOf(c.precommit(0, from, valOf(bv)))...)
	}
	if len(decided) != 1 {
		t.Fatalf("decisions: %+v", decided)
	}
	if c.p.valid != 1 {
		t.Errorf("Valid called %d times for one proposal, want 1", c.p.valid)
	}
}

// One proposal for each round: the second, different proposal of proposer(H, R)
// is not kept, so 2f+1 prevotes or precommits for its block fire neither line 36
// nor line 49.
func TestSM_SecondProposalOfRoundCannotFireLines36And49(t *testing.T) {
	c := newCore(t, 1)
	c.wantVotes("first proposal", c.prop(0, types.NoRound, bv), pre(0, valOf(bv)))
	mustNone(t, "second proposal", c.prop(0, types.NoRound, bw))
	for _, from := range []int{0, 2, 3} {
		if s := sendsOf(c.prevote(0, from, valOf(bw))); len(s) != 0 {
			t.Fatalf("prevote of %d for the second block: %+v", from, s)
		}
	}
	c.wantNoLocks("2f+1 prevotes for the second block")
	for _, from := range []int{0, 2, 3} {
		if s := sendsOf(c.precommit(0, from, valOf(bw))); len(s) != 0 {
			t.Fatalf("precommit of %d for the second block: %+v", from, s)
		}
	}
	if c.m.proposals[0].hash != bv.Hash() {
		t.Errorf("the kept proposal of round 0 is not the first one")
	}
}
