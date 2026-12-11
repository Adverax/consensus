package sim

import (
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
//   - 60 fixed seeds (below), target height 3, time limit 40 s of virtual time;
//   - delay before GST in [1 ms, 1.5 s], loss rate 0.03 before GST, no loss after GST;
//   - GST = 12 s, delta = 20 ms;
//   - partitions before GST, each ends before the next starts: 2-2 {0,1}|{2,3} in
//     [1 s, 3 s); 1-3 {0}|{1,2,3} in [4 s, 6 s); 2-2 {0,2}|{1,3} in [7 s, 9 s); 1-3
//     {3}|{0,1,2} in [10 s, 11.5 s).
//
// Pass: each height that two nodes commit has the same block hash in them, no node
// error; a run can end with liveness (no retransmission, RISK-21: a cut partition
// leaves a node at a step with no timer, so most runs stop at the first partition
// and few heights commit; the Agreement check then covers few heights). Non-vacuity:
// the votes with a lock at round r at a height that no node commits in round r.

var lpSimSeeds = []uint64{
	1, 2, 3, 4, 5, 6, 7, 8, 9, 10,
	11, 12, 13, 14, 15, 16, 17, 18, 19, 20,
	21, 22, 23, 24, 25, 26, 27, 28, 29, 30,
	31, 32, 33, 34, 35, 36, 37, 38, 39, 40,
	41, 42, 43, 44, 45, 46, 47, 48, 49, 50,
	1000, 4242, 31337, 99991, 1 << 20, 1 << 40, 7777, 8888, 123456, 987654,
}

func lpSimFaults() Faults {
	return Faults{
		Delay: Delay{Min: ms, Max: 1500 * ms}, HasGST: true, GST: 12 * time.Second, Delta: 20 * ms,
		PreLoss:   0.03,
		TimeLimit: 40 * time.Second,
		Partitions: []Partition{
			{Groups: [][]int{{0, 1}, {2, 3}}, Start: 1 * time.Second, End: 3 * time.Second},
			{Groups: [][]int{{0}, {1, 2, 3}}, Start: 4 * time.Second, End: 6 * time.Second},
			{Groups: [][]int{{0, 2}, {1, 3}}, Start: 7 * time.Second, End: 9 * time.Second},
			{Groups: [][]int{{3}, {0, 1, 2}}, Start: 10 * time.Second, End: 11*time.Second + 500*ms},
		},
	}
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
	s, res := runSimHook(Config{Seed: seed, Scenario: ScenarioHappy, TargetHeight: 3, Faults: lpSimFaults(), Observer: r.log.observe}, r.log.record, r.intent)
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
	var offRound, offRoundLocks, changes, liveness, decided, nonvacuousSeeds int
	for _, seed := range lpSimSeeds {
		s, res, r := lpSimOne(seed)
		if s == nil || (res.Failure != "" && res.Failure != InvLiveness) {
			t.Fatalf("seed %d: result %q (%s); repeat: go test -run TestLP_AC05 ./internal/sim", seed, res.Failure, res.Detail)
		}
		if res.Failure == InvLiveness {
			liveness++
		}
		agree(t, s) // each height that two nodes commit has the same block hash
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
	}
	if offRound == 0 {
		t.Error("vacuous: no vote has a lock at a round that no node commits at that height")
	}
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
	_, c := runSim(Config{Seed: seed, Scenario: ScenarioHappy, TargetHeight: 3, Faults: lpSimFaults()}, nil)
	if a.Digest != c.Digest || a.Events != c.Events {
		t.Errorf("seed %d: the hook changes the digest or the event count", seed)
	}
}
