package runner

import (
	"flag"
	"math/rand/v2"
	"testing"

	"github.com/adverax/consensus/internal/sim"
)

var base = flag.Uint64("base", 0, "base seed of the quick-mode test (0: random); repeat a run with the printed value")

const quickSeeds = 100

// Quick mode (NFR-04): 100 random seeds, each to height 10, under `go test -race`.
func TestQuickMode(t *testing.T) {
	first := *base
	if first == 0 {
		first = rand.Uint64N(1 << 40)
	}
	t.Logf("quick mode base seed %d (repeat: go test ./internal/sim/runner -run TestQuickMode -base %d)", first, first)
	results := Run(first, quickSeeds, sim.Config{Scenario: sim.ScenarioHappy, TargetHeight: 10})
	events := 0
	for i, r := range results {
		if r.Seed != first+uint64(i) {
			t.Fatalf("result %d has seed %d: not in seed order", i, r.Seed)
		}
		if r.Failure != "" {
			t.Errorf("FAIL seed=%d scenario=%s invariant=%s: %s", r.Seed, r.Scenario, r.Failure, r.Detail)
		}
		events += r.Events
	}
	t.Logf("mean events per seed: %d", events/quickSeeds)
}
