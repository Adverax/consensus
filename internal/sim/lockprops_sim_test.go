package sim

import (
	"flag"
	"fmt"
	"reflect"
	"testing"
	"time"

	"github.com/adverax/consensus/internal/types"
	"github.com/adverax/consensus/internal/wal"
)

// AC-05 of lock-properties: sim fault runs with partitions that change before
// GST, loss before GST and delays longer than the timeouts. No crash, no
// Byzantine node, n = 4.
//
// Parameters (A-04, recorded here):
//   - 60 fixed seeds (below), target height 6, time limit 40 s of virtual time;
//   - delay before GST in [1 ms, 1.5 s], loss rate 0.005 before GST, no loss after GST;
//   - GST = 8 s, delta = 20 ms;
//   - partitions before GST, each ends before the next starts and each is short, so
//     that a run does not stall at the first one (review LP-R1-01): 1-3 {0}|{1,2,3}
//     in [1 s, 1.5 s) (the group of 3 keeps a quorum); 2-2 {0,1}|{2,3} in
//     [3 s, 3.5 s); 1-3 {3}|{0,1,2} in [5 s, 5.5 s).
//
// Pass: each height that two nodes commit has the same block hash in them, no node
// error; a run can end with liveness (no retransmission, RISK-21: a node that
// misses messages can stay behind; the group of 3 goes on, so the nodes commit many
// heights). The test logs the number of runs whose last virtual time reaches each
// partition start and GST, the commits and the liveness ends, and fails if no run
// reaches GST or if no run reaches one partition start. Non-vacuity: the votes with
// a lock at round r at a height that no node commits in round r.
//
// Each seed is a subtest; a failure prints the seed and a repeat command. The flag
// -lp.simseed=N runs only seed N and skips the set-level assertions.

var lpSimSeeds = []uint64{
	1, 2, 3, 4, 5, 6, 7, 8, 9, 10,
	11, 12, 13, 14, 15, 16, 17, 18, 19, 20,
	21, 22, 23, 24, 25, 26, 27, 28, 29, 30,
	31, 32, 33, 34, 35, 36, 37, 38, 39, 40,
	41, 42, 43, 44, 45, 46, 47, 48, 49, 50,
	1000, 4242, 31337, 99991, 1 << 20, 1 << 40, 7777, 8888, 123456, 987654,
}

const lpSimTarget = 6

var lpSimSeed = flag.Uint64("lp.simseed", 0, "run only the AC-05 sim run with this seed; 0 runs all seeds")

// lpSimRepeat is the command that repeats one seed of the AC-05 test.
func lpSimRepeat(seed uint64) string {
	return fmt.Sprintf("go test ./internal/sim -run 'TestLP_AC05_SimPartitionsKeepAgreement$' -lp.simseed=%d -v", seed)
}

// lpAgreeErrors lists each height that two nodes commit with different block hashes
// (the check of agree in faults_test.go, with a result instead of a test failure).
func lpAgreeErrors(s *sim) []string {
	var out []string
	for h := types.Height(1); ; h++ {
		var first types.Hash
		var have bool
		for i := range s.stores {
			if top, _ := s.stores[i].Height(); top < h {
				continue
			}
			if !have {
				first, have = s.blockHash(i, h), true
			} else if s.blockHash(i, h) != first {
				out = append(out, fmt.Sprintf("height %d: two nodes commit different blocks", h))
			}
		}
		if !have {
			return out
		}
	}
}

func lpSimFaults() Faults {
	return Faults{
		Delay: Delay{Min: ms, Max: 1500 * ms}, HasGST: true, GST: 8 * time.Second, Delta: 20 * ms,
		PreLoss:   0.005,
		TimeLimit: 40 * time.Second,
		Partitions: []Partition{
			{Groups: [][]int{{0}, {1, 2, 3}}, Start: 1 * time.Second, End: 1500 * ms},
			{Groups: [][]int{{0, 1}, {2, 3}}, Start: 3 * time.Second, End: 3500 * ms},
			{Groups: [][]int{{3}, {0, 1, 2}}, Start: 5 * time.Second, End: 5500 * ms},
		},
	}
}

func partStarts(f Faults) []time.Duration {
	var out []time.Duration
	for _, p := range f.Partitions {
		out = append(out, p.Start)
	}
	return out
}

// lpLockVote is a vote that a node signs with a lock in its snapshot.
type lpLockVote struct {
	node int
	h    types.Height
	lr   types.Round
}

type lpSimRun struct {
	log     *runLog
	locks   []lpLockVote
	last    map[[2]int]lpLastLock // (node, height) -> the last lock seen
	changes int                   // lock changes to a different block within one height
	intents int
}

type lpLastLock struct {
	lr   types.Round
	hash types.Hash
}

func (r *lpSimRun) intent(node int, in wal.Intent) {
	r.intents++
	if in.ProposalBlock != nil || in.Snap.LockedRound < 0 || in.Snap.LockedBlock == nil {
		return // a proposal, or no lock
	}
	r.locks = append(r.locks, lpLockVote{node, in.H, in.Snap.LockedRound})
	key := [2]int{node, int(in.H)}
	hash := in.Snap.LockedBlock.Hash()
	if old, ok := r.last[key]; ok && in.Snap.LockedRound > old.lr && hash != old.hash {
		r.changes++
	}
	if old, ok := r.last[key]; !ok || in.Snap.LockedRound >= old.lr {
		r.last[key] = lpLastLock{in.Snap.LockedRound, hash}
	}
}

// lpSimOne runs one seed with the intent hook.
func lpSimOne(seed uint64) (*sim, Result, *lpSimRun) {
	r := &lpSimRun{log: newRunLog(), last: map[[2]int]lpLastLock{}}
	s, res := runSimHook(Config{Seed: seed, Scenario: ScenarioHappy, TargetHeight: lpSimTarget, Faults: lpSimFaults(), Observer: r.log.observe}, r.log.record, r.intent)
	return s, res, r
}

// noCommitIn reports that no node commits height h in round r.
func (r *lpSimRun) noCommitIn(h types.Height, round types.Round) bool {
	for _, byHeight := range r.log.commits {
		if cr, ok := byHeight[h]; ok && types.Round(cr) == round {
			return false
		}
	}
	return true
}

func TestLP_AC05_SimPartitionsKeepAgreement(t *testing.T) {
	if len(lpSimSeeds) < 50 {
		t.Fatalf("%d seeds, want at least 50", len(lpSimSeeds))
	}
	start := time.Now()
	var offRound, offRoundLocks, changes, liveness, decided, nonvacuousSeeds, reachGST int
	faults := lpSimFaults()
	reachPart := make([]int, len(faults.Partitions))
	maxHeight := 0
	seeds := lpSimSeeds
	single := *lpSimSeed != 0
	if single {
		seeds = []uint64{*lpSimSeed}
	}
	for _, seed := range seeds {
		t.Run(fmt.Sprintf("seed=%d", seed), func(t *testing.T) {
			s, res, r := lpSimOne(seed)
			logLiveness(t, t.Name(), res)
			if s == nil || (res.Failure != "" && res.Failure != InvLiveness) {
				t.Fatalf("seed %d: result %q (%s); repeat: %s", seed, res.Failure, res.Detail, lpSimRepeat(seed))
			}
			if res.Failure == InvLiveness {
				liveness++
			}
			// The last virtual time of the run (the time of the last event that the run processed).
			for i, p := range faults.Partitions {
				if s.now >= p.Start {
					reachPart[i]++
				}
			}
			if s.now >= faults.GST {
				reachGST++
			}
			for _, h := range res.Heights {
				if int(h) > maxHeight {
					maxHeight = int(h)
				}
			}
			// each height that two nodes commit has the same block hash
			for _, e := range lpAgreeErrors(s) {
				t.Errorf("seed %d: Agreement: %s; repeat: %s", seed, e, lpSimRepeat(seed))
			}
			for _, byHeight := range r.log.commits {
				decided += len(byHeight)
			}
			seedOff := 0
			distinct := map[lpLockVote]bool{}
			for _, lv := range r.locks {
				if r.noCommitIn(lv.h, lv.lr) {
					offRound++
					seedOff++
					distinct[lv] = true
				}
			}
			offRoundLocks += len(distinct)
			if seedOff > 0 {
				nonvacuousSeeds++
			}
			changes += r.changes
			if single {
				t.Logf("seed %d: last virtual time %v, %d commits, result %q; repeat: %s", seed, s.now, decided, res.Failure, lpSimRepeat(seed))
			}
		})
	}
	if single {
		t.Logf("-lp.simseed=%d: one seed; the set-level assertions (non-vacuity count, reach of GST and of the partition starts) need many seeds and are skipped", *lpSimSeed)
		return
	}
	if offRound == 0 {
		t.Error("vacuous: no vote has a lock at a round that no node commits at that height")
	}
	if reachGST == 0 {
		t.Error("no run reaches GST")
	}
	for i, n := range reachPart {
		if n == 0 {
			t.Errorf("no run reaches the start of partition %d (%v)", i, faults.Partitions[i].Start)
		}
	}
	t.Logf("runs whose last virtual time reaches the start of each partition %v (starts %v) and GST %v: %d (of %d); highest height of a node at the end of a run %d",
		reachPart, partStarts(faults), faults.GST, reachGST, len(lpSimSeeds), maxHeight)
	t.Logf("%d seeds, %v: %d commits, %d runs ended with liveness; "+
		"votes with a lock at a round that no node commits: %d (distinct node/height/round locks %d, in %d seeds); "+
		"lock changes to a different block within one height (diagnostic): %d",
		len(lpSimSeeds), time.Since(start).Round(time.Millisecond), decided, liveness, offRound, offRoundLocks, nonvacuousSeeds, changes)
}

// One seed runs two times: same digest and result. A run without the hook gives the same digest (the hook changes nothing).
func TestLP_AC05_RepeatedSeedAndHookDigest(t *testing.T) {
	const seed = 7
	_, a, _ := lpSimOne(seed)
	_, b, _ := lpSimOne(seed)
	if !reflect.DeepEqual(a, b) {
		t.Errorf("two runs of seed %d differ: %+v vs %+v", seed, a, b)
	}
	_, c := runSim(Config{Seed: seed, Scenario: ScenarioHappy, TargetHeight: lpSimTarget, Faults: lpSimFaults()}, nil)
	if a.Digest != c.Digest || a.Events != c.Events {
		t.Errorf("seed %d: the hook changes the digest or the event count", seed)
	}
}
