package sim

// Tests of task retransmission (F-22): AC-05 and AC-06, eventual delivery after
// GST and after a partition heal, with the non-vacuity runs (retransmission off).

import (
	"fmt"
	"testing"
	"time"

	"github.com/adverax/consensus/internal/types"
)

// retransmitRun runs one seed and gives the result, the sim and the time of the
// first commit (-1: none).
func retransmitRun(seed uint64, target types.Height, f Faults, off bool) (*sim, Result, time.Duration) {
	var clock lastAt
	first := time.Duration(-1)
	cfg := Config{Seed: seed, Scenario: ScenarioHappy, TargetHeight: target, Faults: f, noRetransmit: off,
		Observer: clock.observe}
	s, res := runSim(cfg, func(kind byte, _ int, _ []byte) {
		if kind == recDecide && first < 0 {
			first = clock.at
		}
	})
	return s, res, first
}

// checkRetransmit runs the scenario of AC-05 or AC-06 for each fixed seed: (a)
// with retransmission, twice (equal digests and event counts), (b) with it off.
func checkRetransmit(t *testing.T, target types.Height, f Faults, notBefore time.Duration) {
	t.Helper()
	for _, seed := range fixedSeeds {
		s, res, first := retransmitRun(seed, target, f, false)
		if res.Failure != "" {
			t.Errorf("seed %d: with retransmission: %s: %s", seed, res.Failure, res.Detail)
			continue
		}
		for i, h := range res.Heights {
			if h < target {
				t.Errorf("seed %d: node %d at height %d, want %d", seed, i, h, target)
			}
		}
		if first < notBefore {
			t.Errorf("seed %d: a node commits at %v, before %v", seed, first, notBefore)
		}
		agree(t, s)
		_, again, _ := retransmitRun(seed, target, f, false)
		if again.Digest != res.Digest || again.Events != res.Events {
			t.Errorf("seed %d: two runs differ (events %d and %d)", seed, res.Events, again.Events)
		}
		s, off, _ := retransmitRun(seed, target, f, true)
		logLiveness(t, fmt.Sprintf("%s seed %d retransmission off", t.Name(), seed), off)
		if off.Failure != InvLiveness {
			t.Errorf("seed %d: with retransmission off: result %q, want liveness (non-vacuity)", seed, off.Failure)
		}
		if s != nil {
			agree(t, s)
		}
	}
}

// AC-05 (R-05, R-07, R-09): each message before GST is lost; after GST the
// retransmission carries the votes, and all nodes reach height 5.
func TestRT_AC05_EventualDeliveryAfterGST(t *testing.T) {
	f := Faults{HasGST: true, GST: 3 * time.Second, Delta: 20 * ms, PreLoss: 1, PostLoss: 0, TimeLimit: 30 * time.Second}
	checkRetransmit(t, 5, f, f.GST)
}

// AC-06 (R-05, R-07; S-F5): a 2 + 2 partition until 5 s, then the heal.
func TestRT_AC06_ProgressAfterPartitionHeal(t *testing.T) {
	f := Faults{HasGST: true, GST: 5 * time.Second, Delta: 20 * ms, TimeLimit: 30 * time.Second,
		Partitions: []Partition{{Groups: halves, Start: 0, End: 5 * time.Second}}}
	checkRetransmit(t, 3, f, f.GST)
}
