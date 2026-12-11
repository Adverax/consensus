package sim

import (
	"testing"

	"github.com/adverax/consensus/internal/types"
)

// RISK-21 / goal §Verification: a liveness failure of seed 1328081 must come from the h+2 discard (SyncDiscards).
func TestRisk21Seed1328081LivenessFromSyncDiscard(t *testing.T) {
	s, r := runSim(Config{Seed: 1328081, Scenario: ScenarioHappy, TargetHeight: target}, nil)
	if s == nil {
		t.Fatalf("%s: %s", r.Failure, r.Detail)
	}
	var top types.Height
	for _, h := range r.Heights {
		top = max(top, h)
	}
	for i, n := range s.nodes {
		t.Logf("node %d: height %d, SyncDiscards %d", i, r.Heights[i], n.SyncDiscards())
	}
	t.Logf("failure %q, %d events", r.Failure, r.Events)
	switch r.Failure {
	case "":
		return // block-sync (a later task) removes the cause
	case InvLiveness:
		for i, n := range s.nodes {
			if r.Heights[i] < top && n.SyncDiscards() == 0 {
				t.Errorf("node %d is behind (height %d < %d) with no sync discard: the cause is not RISK-21", i, r.Heights[i], top)
			}
		}
	default:
		t.Fatalf("%s: %s", r.Failure, r.Detail)
	}
}
