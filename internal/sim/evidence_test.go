package sim

// AC-10 of task evidence: no honest node makes Evidence in a simulation run (no
// false detection), also not before and after a restart; and the observer that
// counts it is not vacuous. The oracle is that no honest node equivocates
// (wal-signguard R-07).

import (
	"fmt"
	"testing"

	"github.com/adverax/consensus/internal/node"
	"github.com/adverax/consensus/internal/types"
	"github.com/adverax/consensus/internal/wal"
)

// evObserver counts the Evidence that each node instance of a run made: it keeps
// every instance that a build made, so an instance that a crash replaced still
// counts (the Evidence is in memory only).
type evObserver struct{ insts []*node.Node }

func (o *evObserver) hook(cfg *Config) {
	cfg.onNew = func(s *sim) {
		s.onBuild = func(_ int, n *node.Node, _ *wal.FileWAL, _ *wal.FileBlocks) { o.insts = append(o.insts, n) }
	}
}

// count is the number of Evidence of all instances.
func (o *evObserver) count() int {
	n := 0
	for _, in := range o.insts {
		n += in.EvidenceCount()
	}
	return n
}

// AC-10: the happy path, the loss and partition configurations and allFaults()
// (crash and restart), each on fixedSeeds, give no Evidence.
func TestEV_AC10_NoFalseDetectionInRuns(t *testing.T) {
	cfgs := append(wsCrashFree(), wsCfg{"allfaults", 10, allFaults()})
	for _, c := range cfgs {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			for _, seed := range fixedSeeds {
				o := &evObserver{}
				cfg := Config{Seed: seed, Scenario: ScenarioHappy, TargetHeight: c.target, Faults: c.f}
				o.hook(&cfg)
				res := Run(cfg)
				logLiveness(t, fmt.Sprintf("%s %s seed %d", t.Name(), c.name, seed), res)
				// A lost run (liveness, as in the other fault tests) is not a false detection.
				if res.Failure != "" && res.Failure != InvLiveness {
					t.Fatalf("seed %d: run failed: %s %s", seed, res.Failure, res.Detail)
				}
				if len(o.insts) < nodes {
					t.Fatalf("seed %d: the observer saw %d node instances", seed, len(o.insts))
				}
				if n := o.count(); n != 0 {
					t.Errorf("%s seed %d: %d Evidence, want 0", c.name, seed, n)
				}
			}
		})
	}
}

// The observer sees a restart: allFaults() has two restarts, so the observer has
// more than 4 instances, and the crashed instances are in the count.
func TestEV_AC10_ObserverKeepsCrashedInstances(t *testing.T) {
	o := &evObserver{}
	cfg := Config{Seed: 1, Scenario: ScenarioHappy, TargetHeight: 10, Faults: allFaults()}
	o.hook(&cfg)
	res := Run(cfg)
	logLiveness(t, t.Name(), res)
	if res.Failure != "" && res.Failure != InvLiveness {
		t.Fatal(res.Failure, res.Detail)
	}
	if len(o.insts) != nodes+2 {
		t.Fatalf("%d instances, want %d (4 nodes and 2 restarts)", len(o.insts), nodes+2)
	}
}

// AC-10 non-vacuity: the same observer counts the Evidence of an equivocation
// that the test injects into a node of a finished run (two prevotes of validator
// 1, signed with its key, for the open height of node 0).
func TestEV_AC10_ObserverCountsAnInjectedEquivocation(t *testing.T) {
	o := &evObserver{}
	cfg := Config{Seed: 7, Scenario: ScenarioHappy, TargetHeight: 3}
	o.hook(&cfg)
	s, res := runSim(cfg, nil)
	if res.Failure != "" {
		t.Fatal(res.Failure, res.Detail)
	}
	if o.count() != 0 {
		t.Fatalf("%d Evidence before the injection", o.count())
	}
	n := s.nodes[0]
	h := n.Height() + 1
	for _, tag := range []string{"x", "y"} {
		sv, err := types.SignVote(s.keys[1], chainID, types.Vote{Kind: types.KindPrevote, Height: h, Round: 5,
			Value: types.ValueOf(types.HashBytes([]byte(tag))), Validator: 1})
		if err != nil {
			t.Fatal(err)
		}
		body, err := types.VoteMsg{ChainID: chainID, Vote: sv}.Encode()
		if err != nil {
			t.Fatal(err)
		}
		f, err := types.EncodeFrame(types.FrameVote, body)
		if err != nil {
			t.Fatal(err)
		}
		if err := n.OnMessage(node.Unknown, 1, f); err != nil {
			t.Fatal(fmt.Sprint("OnMessage: ", err))
		}
	}
	if o.count() != 1 {
		t.Fatalf("the observer counts %d Evidence, want 1", o.count())
	}
}
