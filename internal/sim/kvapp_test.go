package sim

// Sim tests of task kv-app: AC-10 (b) and AC-12.

import (
	"crypto/sha256"
	"testing"
	"time"

	"github.com/adverax/consensus/internal/types"
)

// emptyStateHash is the A-02 hash of the empty state, written by hand.
func emptyStateHash() types.Hash {
	return types.Hash(sha256.Sum256(append([]byte("consensus.kvs.v1"), 0, 0, 0, 0)))
}

// AC-10 (b) (R-06, R-09, S-05): in the runs of seed 42 and seeds 1..20 of the
// full set, no block has a transaction, so each stored block has the
// empty-state hash, and the application of each node ends in that state.
func TestKV_AC10b_EmptyStateHashInHappyRuns(t *testing.T) {
	want := emptyStateHash()
	seeds := []uint64{42}
	for s := uint64(1); s <= 20; s++ {
		seeds = append(seeds, s)
	}
	blocks := 0
	for _, seed := range seeds {
		s, res := runSim(Config{Seed: seed, Scenario: ScenarioHappy, TargetHeight: 10}, nil)
		if res.Failure != "" {
			t.Fatalf("seed %d: %s: %s", seed, res.Failure, res.Detail)
		}
		for i := range s.stores {
			top, _ := s.stores[i].Height()
			for h := types.Height(1); h <= top; h++ {
				b, _, _ := s.stores[i].Load(h)
				if b.Header.StateHash != want || len(b.Txs) != 0 {
					t.Fatalf("seed %d node %d height %d: StateHash %x with %d transactions, want %x with none", seed, i, h, b.Header.StateHash, len(b.Txs), want)
				}
				blocks++
			}
			if got := s.apps[i].StateHash(); got != want {
				t.Fatalf("seed %d node %d: StateHash() %x at the end, want %x", seed, i, got, want)
			}
		}
	}
	if blocks < 21*4*10 {
		t.Fatalf("vacuous: %d stored blocks", blocks)
	}
}

// kvRestartFaults: every message takes 10 ms, so a height takes 30 ms (the
// proposal arrives 10 ms after the commit of the height before). Node 2 has
// committed k heights at 30k ms. The crash and the restart times depend on the
// seed: k = 3..5 heights, the crash 1..8 ms after the commit of height k, and
// the restart 1 ms or more later, but before the proposal of height k+1 arrives
// (at 30k+10 ms). The skeleton has no block sync, so a node that loses a
// message of its height cannot catch up; these timings lose none.
func kvRestartFaults(seed uint64) Faults {
	k := time.Duration(3 + seed%3)
	crash := 1 + seed*5%8 // 1..8 ms after the commit
	down := 1 + seed*3%(9-crash)
	at := 30*k*ms + time.Duration(crash)*ms
	return Faults{
		Delay: Delay{Min: 10 * ms, Max: 10 * ms}, TimeLimit: 10 * time.Second,
		Crashes: []Crash{{Node: 2, At: at, Type: CrashProcess, RestartAt: at + time.Duration(down)*ms}},
	}
}

// AC-12 (R-07, R-09, S-06): regression check of crash and restart. A node
// that restarts after it committed 3 heights or more gets a new application,
// the replay rebuilds it, and the node commits later heights that agree with
// the other nodes. Blocks are empty in this task, so this does not show a
// missing replay (AC-11 b does).
func TestKV_AC12_RestartAfterCommits(t *testing.T) {
	restarted := 0
	for seed := uint64(1); seed <= 20; seed++ {
		decides := map[int]int{}
		before := -1
		s, res := runSim(Config{Seed: seed, Scenario: ScenarioHappy, TargetHeight: 10, Faults: kvRestartFaults(seed)}, func(kind byte, node int, _ []byte) {
			switch {
			case kind == recDecide:
				decides[node]++
			case kind == recRestart && node == 2:
				before = decides[2]
			}
		})
		if res.Failure != "" {
			t.Fatalf("seed %d: %s: %s", seed, res.Failure, res.Detail)
		}
		if before < 3 {
			t.Errorf("seed %d: node 2 restarted after %d commits, want 3 or more", seed, before)
			continue
		}
		restarted++
		if decides[2] <= before {
			t.Errorf("seed %d: node 2 committed nothing after the restart (%d before, %d in all)", seed, before, decides[2])
		}
		agree(t, s)
		if got := s.apps[2].StateHash(); got != emptyStateHash() {
			t.Errorf("seed %d: node 2 state %x after the restart", seed, got)
		}
	}
	if restarted < 20 {
		t.Errorf("%d seeds with a restart after 3 commits, want 20", restarted)
	}
}
