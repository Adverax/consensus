package sim

import (
	"crypto/ed25519"
	"encoding/binary"
	"fmt"
	"reflect"
	"testing"
	"time"

	"github.com/adverax/consensus/internal/consensus"
	"github.com/adverax/consensus/internal/types"
)

// runLog collects what the consensus-core sim tests need from one run: the
// first send time of each frame (by frame hash) and the commit round of each
// node at each height.
type runLog struct {
	sent     map[[32]byte]time.Duration
	commits  map[int]map[types.Height]uint32
	crashes  int
	restarts int
}

func newRunLog() *runLog {
	return &runLog{sent: map[[32]byte]time.Duration{}, commits: map[int]map[types.Height]uint32{}}
}

func (l *runLog) observe(o Observation) {
	switch o.Kind {
	case ObsSend:
		if _, ok := l.sent[o.Frame]; !ok {
			l.sent[o.Frame] = o.At
		}
	case ObsCrash:
		l.crashes++
	case ObsRestart:
		l.restarts++
	}
}

// record reads the Decide records: height (8 bytes), round (4 bytes), block hash, commit.
func (l *runLog) record(kind byte, n int, data []byte) {
	if kind != recDecide {
		return
	}
	if l.commits[n] == nil {
		l.commits[n] = map[types.Height]uint32{}
	}
	l.commits[n][types.Height(be64(data))] = binary.BigEndian.Uint32(data[8:12])
}

// commitRound is the lowest round in which a node committed height h.
func (l *runLog) commitRound(h types.Height) (uint32, bool) {
	var best uint32
	var found bool
	for _, byHeight := range l.commits {
		if r, ok := byHeight[h]; ok && (!found || r < best) {
			best, found = r, true
		}
	}
	return best, found
}

// voteHash is the hash of the frame that node n sends for the vote. The
// signature is deterministic, so a test can tell which vote a send carries.
func voteHash(t *testing.T, keys [nodes]ed25519.PrivateKey, n int, kind types.Kind, h types.Height, r int, val types.Value) [32]byte {
	t.Helper()
	sv, err := types.SignVote(keys[n], chainID, types.Vote{Kind: kind, Height: h, Round: types.Round(r), Value: val, Validator: types.ValidatorIndex(n)})
	if err != nil {
		t.Fatal(err)
	}
	body, err := types.VoteMsg{ChainID: chainID, Vote: sv}.Encode()
	if err != nil {
		t.Fatal(err)
	}
	frame, err := types.EncodeFrame(types.FrameVote, body)
	if err != nil {
		t.Fatal(err)
	}
	return [32]byte(sum(frame))
}

// maxScanRound is the highest round that the tests look for in sends.
const maxScanRound = 15

func TestAC13_OneSilentValidatorKeepsProgress(t *testing.T) {
	seeds := []uint64{1, 2, 3, 4, 5, 6, 7, 42, 1000, 1 << 40}
	f := Faults{TimeLimit: 10 * time.Second, Crashes: []Crash{{Node: 3, At: 0, Type: CrashProcess}}}
	for _, seed := range seeds {
		l := newRunLog()
		s, res := runSim(Config{Seed: seed, Scenario: ScenarioHappy, TargetHeight: 10, Faults: f, Observer: l.observe}, l.record)
		logLiveness(t, fmt.Sprintf("%s seed %d", t.Name(), seed), res)
		if res.Failure != InvLiveness {
			t.Fatalf("seed %d: result %q (%s), want liveness at the time limit", seed, res.Failure, res.Detail)
		}
		if l.crashes != 1 || l.restarts != 0 {
			t.Fatalf("seed %d: %d crash and %d restart records", seed, l.crashes, l.restarts)
		}
		for i := 0; i < 3; i++ {
			if top, _ := s.stores[i].Height(); top < 10 {
				t.Errorf("seed %d: node %d has height %d, want at least 10", seed, i, top)
			}
		}
		var rounds []uint32
		for h := types.Height(1); h <= 10; h++ {
			if consensus.Proposer(s.vs, h, 0) != 3 {
				continue
			}
			for i := 0; i < 3; i++ {
				r, ok := l.commits[i][h]
				if !ok {
					t.Errorf("seed %d: node %d did not commit height %d", seed, i, h)
				} else if r < 1 {
					t.Errorf("seed %d: node %d commits height %d (proposer 3) in round %d, want at least 1", seed, i, h, r)
				}
			}
			r, _ := l.commitRound(h)
			rounds = append(rounds, r)
		}
		if len(rounds) == 0 {
			t.Errorf("seed %d: node 3 is proposer of no height in 1..10", seed)
		}
		if top, _ := s.stores[3].Height(); top != 0 {
			t.Errorf("seed %d: the crashed node 3 has height %d", seed, top)
		}
		agree(t, s)
		t.Logf("seed %d: commit rounds at the heights of proposer 3: %v", seed, rounds)
	}
}

// faultsAC15a is the configuration of AC-15 (a): delays longer than the
// timeouts before GST = 5 s, then delta = 20 ms; node 2 crashes and restarts.
func faultsAC15a() Faults {
	return Faults{
		Delay: Delay{Min: ms, Max: 1500 * ms}, HasGST: true, GST: 5 * time.Second, Delta: 20 * ms,
		TimeLimit: 20 * time.Second,
		Crashes:   []Crash{{Node: 2, At: 2 * time.Second, Type: CrashProcess, RestartAt: 4 * time.Second}},
	}
}

func TestAC15a_AgreementWithDelaysCrashAndRestart(t *testing.T) {
	seeds := []uint64{1, 2, 3, 4, 5, 6, 7, 42, 1000, 1 << 40}
	var lateHeights, nilPrecommits, lockedOffRound int
	for _, seed := range seeds {
		cfg := Config{Seed: seed, Scenario: ScenarioHappy, TargetHeight: 10, Faults: faultsAC15a()}
		var first Result
		var l *runLog
		var s *sim
		for i := 0; i < 2; i++ { // (c): two runs of each seed
			rl := newRunLog()
			c := cfg
			c.Observer = rl.observe
			si, res := runSim(c, rl.record)
			logLiveness(t, fmt.Sprintf("%s seed %d run %d", t.Name(), seed, i), res)
			if res.Failure != "" && res.Failure != InvLiveness {
				t.Fatalf("seed %d: %s: %s", seed, res.Failure, res.Detail)
			}
			if rl.crashes != 1 || rl.restarts != 1 {
				t.Fatalf("seed %d: %d crash and %d restart records, want 1 and 1 inside the run", seed, rl.crashes, rl.restarts)
			}
			if i == 0 {
				first, l, s = res, rl, si
			} else if !reflect.DeepEqual(first, res) {
				t.Errorf("seed %d: two runs differ: %+v vs %+v", seed, first, res)
			}
		}
		committed := false
		for _, byHeight := range l.commits {
			committed = committed || len(byHeight) > 0
		}
		if !committed {
			t.Errorf("seed %d: no node commits any height", seed)
		}
		agree(t, s)

		_, keys := validators(seed)
		for h := types.Height(1); h <= 10; h++ {
			cr, ok := l.commitRound(h)
			if ok && cr >= 1 {
				lateHeights++
			}
			var bh types.Hash
			for i := range s.stores {
				if top, _ := s.stores[i].Height(); top >= h {
					bh = s.blockHash(i, h)
					break
				}
			}
			for r := 0; r <= maxScanRound; r++ {
				for n := 0; n < nodes; n++ {
					if _, sent := l.sent[voteHash(t, keys, n, types.KindPrecommit, h, r, types.Value{})]; sent {
						nilPrecommits++
					}
					// A precommit for the committed block in a round other than the commit round is a lock
					// that was set in a round that did not commit (lower bound: blocks that never commit are not seen).
					if ok && uint32(r) != cr && bh != (types.Hash{}) {
						if _, sent := l.sent[voteHash(t, keys, n, types.KindPrecommit, h, r, types.ValueOf(bh))]; sent {
							lockedOffRound++
						}
					}
				}
			}
		}
	}
	if lateHeights == 0 {
		t.Error("vacuous: no height is committed in round 1 or higher")
	}
	if nilPrecommits == 0 {
		t.Error("vacuous: no nil precommit is sent")
	}
	t.Logf("over %d seeds: %d heights committed in round >= 1; %d distinct nil-precommit frames (one per validator, height and round, rounds 0..%d; each frame is counted once, not once per receiver); "+
		"at least %d locks on the committed block set in a round other than the commit round (lower bound: counts distinct precommit frames for the committed block only; a lock on a block that never commits is not seen) (RISK-09 diagnostic)",
		len(seeds), lateHeights, nilPrecommits, maxScanRound, lockedOffRound)
}

func TestAC15b_PartitionGivesNoCommitAndNilPrevotes(t *testing.T) {
	seeds := []uint64{1, 2, 3, 4, 5, 6, 7, 42, 1000, 1 << 40}
	f := Faults{HasGST: true, GST: 5 * time.Second, Delta: 20 * ms, TimeLimit: 5 * time.Second,
		Partitions: []Partition{{Groups: halves, Start: 0, End: 5 * time.Second}}}
	for _, seed := range seeds {
		l := newRunLog()
		s, res := runSim(Config{Seed: seed, Scenario: ScenarioHappy, TargetHeight: 3, Faults: f, Observer: l.observe}, l.record)
		logLiveness(t, fmt.Sprintf("%s seed %d", t.Name(), seed), res)
		if res.Failure != InvLiveness {
			t.Fatalf("seed %d: result %q (%s), want liveness", seed, res.Failure, res.Detail)
		}
		if len(l.commits) != 0 {
			t.Errorf("seed %d: a node commits during the partition: %v", seed, l.commits)
		}
		for i := range s.stores {
			if top, _ := s.stores[i].Height(); top != 0 {
				t.Errorf("seed %d: node %d has block store height %d", seed, i, top)
			}
		}
		_, keys := validators(seed)
		for _, n := range []int{2, 3} {
			at, ok := l.sent[voteHash(t, keys, n, types.KindPrevote, 1, 0, types.Value{})]
			if !ok {
				t.Errorf("seed %d: node %d sends no nil prevote of height 1 round 0", seed, n)
			} else if at < time.Second {
				t.Errorf("seed %d: node %d sends its nil prevote at %v, before timeoutPropose (1 s)", seed, n, at)
			}
		}
		agree(t, s)
	}
}
