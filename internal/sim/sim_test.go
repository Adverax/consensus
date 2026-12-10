package sim

import (
	"testing"

	"github.com/adverax/consensus/internal/types"
)

const target types.Height = 10

func TestSmokeSeed42(t *testing.T) {
	r := Run(Config{Seed: 42, Scenario: ScenarioHappy, TargetHeight: target})
	if r.Failure != "" {
		t.Fatalf("%s: %s", r.Failure, r.Detail)
	}
	for i, h := range r.Heights {
		if h < target {
			t.Errorf("node %d at height %d", i, h)
		}
	}
	t.Logf("seed 42: %d events, digest %x", r.Events, r.Digest)
}

// NFR-03: one seed gives one run, also with Go's randomized map order.
func TestDeterminismPair(t *testing.T) {
	for _, seed := range []uint64{42, 7, 1 << 40} {
		a := Run(Config{Seed: seed, Scenario: ScenarioHappy, TargetHeight: target})
		b := Run(Config{Seed: seed, Scenario: ScenarioHappy, TargetHeight: target})
		if a.Failure != "" || a.Digest != b.Digest || a.Events != b.Events {
			t.Errorf("seed %d: %+v vs %+v", seed, a, b)
		}
	}
	if a, b := Run(Config{Seed: 1, Scenario: ScenarioHappy, TargetHeight: target}), Run(Config{Seed: 2, Scenario: ScenarioHappy, TargetHeight: target}); a.Digest == b.Digest {
		t.Error("different seeds give the same digest")
	}
}

func TestUnknownScenario(t *testing.T) {
	if r := Run(Config{Seed: 1, Scenario: "nope", TargetHeight: 1}); r.Failure == "" {
		t.Error("unknown scenario accepted")
	}
}
