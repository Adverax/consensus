package runner

import (
	"flag"
	"math/rand/v2"
	"reflect"
	"testing"
	"time"

	"github.com/adverax/consensus/internal/sim"
)

// AC-06 (R-03): the seeds of a fault run give the same results in parallel as
// one by one. The configuration is the one of the AC-06 test in package sim.
func TestAC06_ParallelFaultRuns(t *testing.T) {
	ms := time.Millisecond
	cfg := sim.Config{Scenario: sim.ScenarioHappy, TargetHeight: 10, Faults: sim.Faults{
		Delay: sim.Delay{Min: ms, Max: 300 * ms}, HasGST: true, GST: 3 * time.Second, Delta: 20 * ms,
		PreLoss: 0.05, PostLoss: 0.05, TimeLimit: 10 * time.Second,
		Partitions: []sim.Partition{{Groups: [][]int{{0, 1}, {2, 3}}, Start: 500 * ms, End: time.Second}},
		Crashes: []sim.Crash{
			{Node: 2, At: 300 * ms, Type: sim.CrashProcess, RestartAt: 600 * ms},
			{Node: 3, At: 400 * ms, Type: sim.CrashPower, RestartAt: 800 * ms},
		},
	}}
	const first, count = 100, 12
	parallel := Run(first, count, cfg)
	for i, r := range parallel {
		c := cfg
		c.Seed = first + uint64(i)
		var crashes, restarts int // the observer is per run: this run is on one goroutine
		c.Observer = func(o sim.Observation) {
			crashes += b2i(o.Kind == sim.ObsCrash)
			restarts += b2i(o.Kind == sim.ObsRestart)
		}
		if single := sim.Run(c); !reflect.DeepEqual(single, r) {
			t.Errorf("seed %d: parallel %+v, single %+v", c.Seed, r, single)
		}
		if crashes != 2 || restarts != 2 {
			t.Errorf("seed %d: %d crash and %d restart records, want 2 and 2", c.Seed, crashes, restarts)
		}
		if r.Failure == "usage" || r.Failure == "internal" {
			t.Errorf("seed %d: %s: %s", r.Seed, r.Failure, r.Detail)
		}
	}
}

// AC-01 (e) of task byzantine-nodes: Run with a named scenario and 5 seeds gives 5
// results whose scenario is that name and whose NonHonest is the one of the
// scenario (b = seed mod 4 for S-F1..S-F4; for S-F6, c = seed mod 4 and
// b = (c + 1 + (seed / 4) mod 3) mod 4), and each result equals the run of that seed alone.
func TestAC01e_NamedScenarios(t *testing.T) {
	cases := []struct {
		name string
		b    func(seed uint64) int
	}{
		{sim.ScenarioSF2, func(seed uint64) int { return int(seed % 4) }},
		{sim.ScenarioSF6, func(seed uint64) int { return (int(seed%4) + 1 + int(seed/4%3)) % 4 }},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			const first, count = 1, 5
			results := Run(first, count, sim.Config{Scenario: c.name, TargetHeight: 10})
			if len(results) != count {
				t.Fatalf("%d results", len(results))
			}
			for i, r := range results {
				seed := uint64(first + i)
				if r.Seed != seed || r.Scenario != c.name || r.Failure != "" {
					t.Errorf("seed %d: result seed %d scenario %q failure %q (%s)", seed, r.Seed, r.Scenario, r.Failure, r.Detail)
				}
				if len(r.NonHonest) != 1 || r.NonHonest[0] != c.b(seed) {
					t.Errorf("seed %d: NonHonest %v, want [%d]", seed, r.NonHonest, c.b(seed))
				}
				if single := sim.Run(sim.Config{Seed: seed, Scenario: c.name, TargetHeight: 10}); !reflect.DeepEqual(single, r) {
					t.Errorf("seed %d: parallel and single runs differ", seed)
				}
			}
		})
	}
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

var base = flag.Uint64("base", 0, "base seed of the quick-mode test (0: random); repeat a run with the printed value")

const quickSeeds = 100

// Quick mode (NFR-04): 100 random seeds, each to height 10, under `go test -race`.
func TestQuickMode(t *testing.T) {
	first := *base
	if first == 0 {
		first = rand.Uint64N(1 << 40)
	}
	t.Logf("quick mode base seed %d (repeat: go test ./internal/sim/runner -run TestQuickMode -base %d)", first, first)
	results := Run(first, quickSeeds, sim.Config{Scenario: sim.ScenarioMix, TargetHeight: 10})
	events, checked := 0, 0
	for i, r := range results {
		if r.Seed != first+uint64(i) {
			t.Fatalf("result %d has seed %d: not in seed order", i, r.Seed)
		}
		if r.Failure != "" {
			t.Errorf("FAIL seed=%d scenario=%s invariant=%s: %s\n  repeat: go run -buildvcs=true ./cmd/sim -seed %d -scenario %s", r.Seed, r.Scenario, r.Failure, r.Detail, r.Seed, sim.ScenarioMix)
		}
		if r.Checks.Bound.Status == sim.BoundChecked {
			checked++
		}
		events += r.Events
	}
	t.Logf("mean events per seed: %d; time bound status checked: %d of %d seeds", events/quickSeeds, checked, quickSeeds)
	// AC-04 (b), R-04 (A-06): at least 15 % of the seeds have the status checked.
	if checked*100 < 15*quickSeeds {
		t.Errorf("%d of %d seeds have the status checked, want 15 %% or more", checked, quickSeeds)
	}
}

// AC-02 (b): one runner call over the seeds 118..139 (the six named scenarios
// and two seeds of each other category; the seeds of the test AC-02 (a) of package sim)
// gives for each seed the result of the single run.
func TestMR_AC02b_RunnerEqualsSingleRuns(t *testing.T) {
	const first, count = 118, 22
	results := Run(first, count, sim.Config{Scenario: sim.ScenarioMix, TargetHeight: 10})
	cats := map[string]int{}
	for i, r := range results {
		seed := uint64(first + i)
		single := sim.Run(sim.Config{Seed: seed, Scenario: sim.ScenarioMix, TargetHeight: 10})
		if !reflect.DeepEqual(single, r) {
			t.Errorf("seed %d: parallel and single runs differ", seed)
		}
		if r.Failure != "" || r.Mix == nil {
			t.Errorf("seed %d: %q (%s), mix %+v", seed, r.Failure, r.Detail, r.Mix)
			continue
		}
		cats[r.Mix.Category]++
	}
	if len(cats) != len(sim.Categories) {
		t.Errorf("categories %v, want all %d", cats, len(sim.Categories))
	}
}
