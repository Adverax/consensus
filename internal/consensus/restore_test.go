package consensus

import (
	"fmt"
	"strings"
	"testing"

	"github.com/adverax/consensus/internal/types"
)

func restoreCore(t *testing.T, self int, s *Snapshot) (*Machine, []Action, *recPorts) {
	t.Helper()
	p := &recPorts{}
	m, acts := New(cfg3, validators(4), types.ValidatorIndex(self), p, s)
	return m, acts, p
}

// AC-11 (a), (b): New(restored) and the matching timeout (C1 inv. 7, 8, 13; A-01).
func TestInv7and8_AC11_RestoreSchedulesOneTimeout(t *testing.T) {
	const h, r = types.Height(3), types.Round(2)
	b3 := blockAt(3, 7)
	locks := []struct {
		name           string
		lr, vr         types.Round
		lock, validVal *types.Block
	}{
		{"no lock, no valid value", types.NoRound, types.NoRound, nil, nil},
		{"valid value only", types.NoRound, 1, nil, &b3},
		{"lock and valid value", 1, 1, &b3, &b3},
		{"lock below the valid value", 0, 1, &b3, &b3},
	}
	for _, step := range []Step{StepPropose, StepPrevote, StepPrecommit} {
		for _, k := range locks {
			t.Run(fmt.Sprintf("step%d/%s", step, k.name), func(t *testing.T) {
				snap := Snapshot{H: h, R: r, Step: step, LockedRound: k.lr, LockedBlock: k.lock, ValidRound: k.vr, ValidBlock: k.validVal}
				m, acts, p := restoreCore(t, 3, &snap)
				want := ScheduleTimeout{H: h, R: r, Step: step, Delay: cfg3.timeout(step, r)}
				if len(acts) != 1 || acts[0] != want {
					t.Fatalf("New: %+v, want %+v", acts, want)
				}
				if m.Height() != h || p.getValue != 0 || p.valid != 0 {
					t.Fatalf("height %d, GetValue %d, Valid %d", m.Height(), p.getValue, p.valid)
				}
				// (b) the matching timeout.
				out := m.Handle(TimeoutIn{H: h, R: r, Step: step})
				switch step {
				case StepPropose:
					sv, ok := out[0].(SendVote)
					if len(out) != 1 || !ok || sv.Vote.Kind != types.KindPrevote || sv.Vote.Value != nilV || sv.Snap.Step != StepPrevote {
						t.Fatalf("timeoutPropose: %+v", out)
					}
				case StepPrevote:
					sv, ok := out[0].(SendVote)
					if len(out) != 1 || !ok || sv.Vote.Kind != types.KindPrecommit || sv.Vote.Value != nilV || sv.Snap.Step != StepPrecommit {
						t.Fatalf("timeoutPrevote: %+v", out)
					}
				case StepPrecommit:
					// Validator 3 is not proposer(3, 3): StartRound(r+1) schedules timeoutPropose.
					if want := (ScheduleTimeout{H: h, R: r + 1, Step: StepPropose, Delay: cfg3.timeout(StepPropose, r+1)}); len(out) != 1 || out[0] != want || m.round != r+1 || m.step != StepPropose {
						t.Fatalf("timeoutPrecommit: %+v", out)
					}
				}
				if m.lockedRound != k.lr || m.validRound != k.vr {
					t.Errorf("lock %d valid %d changed", m.lockedRound, m.validRound)
				}
				if p.getValue != 0 {
					t.Errorf("GetValue called %d times", p.getValue)
				}
			})
		}
	}
}

// AC-11 (c): the restored lock is used.
func TestL22to27_AC11_RestoredLockGivesNilPrevote(t *testing.T) {
	snap := Snapshot{H: 1, R: 1, Step: StepPropose, LockedRound: 0, LockedBlock: blkp(bv), ValidRound: 0, ValidBlock: blkp(bv)}
	m, _, _ := restoreCore(t, 3, &snap)
	acts := m.Handle(signedProposal(t, 1, 1, 1, types.NoRound, bw)) // proposer(1, 1) = 1
	sv, ok := acts[0].(SendVote)
	if len(acts) != 1 || !ok || sv.Vote.Kind != types.KindPrevote || sv.Vote.Value != nilV || sv.Snap.LockedRound != 0 || sv.Snap.Step != StepPrevote {
		t.Fatalf("got %+v", acts)
	}
}

// AC-11 (c): restore with the lock round equal to the valid round of a proposal (lockedRound = vr, w != v), line 29.
func TestL28to33_AC04c_RestoredLockAtValidRound(t *testing.T) {
	snap := Snapshot{H: 1, R: 2, Step: StepPropose, LockedRound: 1, LockedBlock: blkp(bw), ValidRound: 1, ValidBlock: blkp(bw)}
	m, _, _ := restoreCore(t, 3, &snap)
	for _, from := range []int{0, 1, 2} {
		mustNone(t, "prevote", m.Handle(voteIn(t, types.KindPrevote, 1, 1, from, valOf(bv))))
	}
	acts := m.Handle(signedProposal(t, 1, 2, 2, 1, bv)) // lockedRound 1 = vr 1: the paper prevotes id(v)
	sv, ok := acts[0].(SendVote)
	if len(acts) != 1 || !ok || sv.Vote.Value != valOf(bv) {
		t.Fatalf("got %+v", acts)
	}
}

// AC-11 (d).
func TestInv7_AC11_NewNil(t *testing.T) {
	m, acts, _ := restoreCore(t, 0, nil)
	if len(acts) != 0 || m.Height() != 0 {
		t.Fatalf("New(nil): %+v, height %d", acts, m.Height())
	}
}

// AC-11 (e): a snapshot that breaks a rule of A-01 makes New panic with the rule.
func TestInv7_AC11_BrokenSnapshotPanics(t *testing.T) {
	good := func() Snapshot {
		return Snapshot{H: 3, R: 2, Step: StepPrevote, LockedRound: 1, LockedBlock: blkp(blockAt(3, 7)), ValidRound: 1, ValidBlock: blkp(blockAt(3, 7))}
	}
	if _, acts, _ := restoreCore(t, 0, ptrSnap(good())); len(acts) != 1 {
		t.Fatalf("the good snapshot: %+v", acts)
	}
	for _, k := range []struct {
		rule string
		mod  func(s *Snapshot)
	}{
		{"H must be at least 1", func(s *Snapshot) { s.H = 0 }},
		{"R must be in 0..MaxRound", func(s *Snapshot) { s.R = -1 }},
		{"Step must be propose, prevote or precommit", func(s *Snapshot) { s.Step = 0 }},
		{"Step must be propose, prevote or precommit", func(s *Snapshot) { s.Step = 4 }},
		{"LockedRound is -1 if and only if LockedBlock is nil", func(s *Snapshot) { s.LockedBlock = nil }},
		{"LockedRound is -1 if and only if LockedBlock is nil", func(s *Snapshot) { s.LockedRound, s.ValidRound, s.ValidBlock = -1, -1, nil }},
		{"LockedRound is -1 if and only if LockedBlock is nil", func(s *Snapshot) { s.LockedRound = -2 }},
		{"ValidRound is -1 if and only if ValidBlock is nil", func(s *Snapshot) { s.ValidBlock = nil }},
		{"ValidRound is -1 if and only if ValidBlock is nil", func(s *Snapshot) { s.LockedRound, s.LockedBlock, s.ValidRound = -1, nil, -1 }},
		{"LockedRound and ValidRound must not be above R", func(s *Snapshot) { s.LockedRound, s.ValidRound = 3, 3 }},
		{"LockedRound and ValidRound must not be above R", func(s *Snapshot) { s.ValidRound = 3 }},
		{"ValidRound must be at least LockedRound", func(s *Snapshot) { s.LockedRound, s.ValidRound = 2, 1 }},
		{"LockedBlock must have height H", func(s *Snapshot) { s.LockedBlock = blkp(blockAt(4, 7)) }},
		{"ValidBlock must have height H", func(s *Snapshot) { s.ValidBlock = blkp(blockAt(4, 7)) }},
	} {
		s := good()
		k.mod(&s)
		func() {
			defer func() {
				msg := fmt.Sprint(recover())
				if !strings.Contains(msg, k.rule) {
					t.Errorf("snapshot %+v: panic %q, want the rule %q", s, msg, k.rule)
				}
			}()
			restoreCore(t, 0, &s)
		}()
	}
}

// wal-signguard A-03: the exported check gives the rule text that New panics
// with, and returns nothing else (no panic) for a snapshot from untrusted input.
func TestInv7_A03_CheckSnapshotGivesTheRuleWithoutPanic(t *testing.T) {
	good := Snapshot{H: 3, R: 2, Step: StepPrevote, LockedRound: 1, LockedBlock: blkp(blockAt(3, 7)), ValidRound: 1, ValidBlock: blkp(blockAt(3, 7))}
	if rule := CheckSnapshot(&good); rule != "" {
		t.Fatalf("the good snapshot: %q", rule)
	}
	bad := good
	bad.LockedBlock = nil
	if rule := CheckSnapshot(&bad); !strings.Contains(rule, "LockedRound is -1 if and only if LockedBlock is nil") {
		t.Errorf("rule %q", rule)
	}
	bad = good
	bad.LockedBlock = blkp(blockAt(4, 7))
	if rule := CheckSnapshot(&bad); !strings.Contains(rule, "LockedBlock must have height H") {
		t.Errorf("rule %q", rule)
	}
}

func ptrSnap(s Snapshot) *Snapshot { return &s }
