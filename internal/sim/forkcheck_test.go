package sim

import (
	"fmt"
	"testing"
)

// TestRT_C05_TwoRestartForkCheck is the fork check of task retransmission C-05
// (RISK-29). The sim checks Agreement only when all nodes reach the target, so a
// run that ends with liveness is not checked for a fork. This test runs the
// allFaults() configuration (nodes 2 and 3 crash and restart) on fixedSeeds and
// on seeds 100..111, and after each run with any result it checks the stores
// with the prefix check of agree: each height that two nodes commit has one
// block hash. It logs the result of each seed.
func TestRT_C05_TwoRestartForkCheck(t *testing.T) {
	seeds := append([]uint64(nil), fixedSeeds...)
	for s := uint64(100); s <= 111; s++ {
		seeds = append(seeds, s)
	}
	for _, seed := range seeds {
		s, res := runSim(Config{Seed: seed, Scenario: ScenarioHappy, TargetHeight: 10, Faults: allFaults()}, nil)
		if s == nil {
			t.Fatalf("seed %d: no run: %s: %s", seed, res.Failure, res.Detail)
		}
		// A subtest gives a per-seed flag: its failure state is local to the seed,
		// and it still fails the parent test (RT-R1-06).
		forked := false
		t.Run(fmt.Sprintf("seed%d", seed), func(st *testing.T) {
			agree(st, s)
			forked = st.Failed()
		})
		t.Logf("C05 seed=%d failure=%q heights=%v events=%d fork=%v", seed, res.Failure, res.Heights, res.Events, forked)
	}
}
