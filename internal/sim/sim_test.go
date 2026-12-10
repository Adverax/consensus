package sim

import (
	"crypto/sha256"
	"encoding/binary"
	"testing"
	"time"

	"github.com/adverax/consensus/internal/consensus"
	"github.com/adverax/consensus/internal/node"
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

// digestOf runs f on a fresh recorder and returns its digest (C8 records).
func digestOf(f func(s *sim)) [32]byte {
	s := &sim{digest: sha256.New()}
	f(s)
	var d [32]byte
	s.digest.Sum(d[:0])
	return d
}

// WS-R1-02: each core action changes the digest through its own fields.
func TestDigestRecordsActions(t *testing.T) {
	var bh types.Hash
	blk := func(h types.Height) types.Block { return types.Block{Header: types.Header{Height: h, PrevHash: bh}} }
	decide := func(at time.Duration, b types.Block, c types.Commit) [32]byte {
		return digestOf(func(s *sim) { s.now = at; s.recordDecide(1, b, c) })
	}
	base := decide(time.Second, blk(3), types.Commit{Height: 3, Round: 0})
	for name, d := range map[string][32]byte{
		"round":  decide(time.Second, blk(3), types.Commit{Height: 3, Round: 1}),
		"time":   decide(2*time.Second, blk(3), types.Commit{Height: 3, Round: 0}),
		"height": decide(time.Second, blk(4), types.Commit{Height: 4, Round: 0}),
		"hash":   decide(time.Second, types.Block{Header: types.Header{Height: 3, StateHash: types.Hash{1}}}, types.Commit{Height: 3, Round: 0}),
	} {
		if d == base {
			t.Errorf("decide: a change of %s does not change the digest", name)
		}
	}

	sched := func(step consensus.Step, delay time.Duration, r types.Round, h types.Height) [32]byte {
		return digestOf(func(s *sim) {
			s.recordSchedule(0, delay, node.ConsensusTimeout{In: consensus.TimeoutIn{H: h, R: r, Step: step}})
		})
	}
	sb := sched(consensus.StepPrevote, time.Second, 0, 1)
	for name, d := range map[string][32]byte{
		"step":   sched(consensus.StepPrecommit, time.Second, 0, 1),
		"delay":  sched(consensus.StepPrevote, 2*time.Second, 0, 1),
		"round":  sched(consensus.StepPrevote, time.Second, 1, 1),
		"height": sched(consensus.StepPrevote, time.Second, 0, 2),
	} {
		if d == sb {
			t.Errorf("schedule: a change of %s does not change the digest", name)
		}
	}

	pf, _ := types.EncodeFrame(types.FrameProposal, []byte{1})
	vf, _ := types.EncodeFrame(types.FrameVote, []byte{1})
	if digestOf(func(s *sim) { s.recordSend(0, pf) }) == digestOf(func(s *sim) { s.recordSend(0, vf) }) {
		t.Error("a proposal send and a vote send give one record")
	}
	if digestOf(func(s *sim) { s.recordTimerFire(0, node.ConsensusTimeout{In: consensus.TimeoutIn{H: 1, Step: 1}}) }) ==
		digestOf(func(s *sim) { s.recordTimerFire(0, node.ConsensusTimeout{In: consensus.TimeoutIn{H: 1, Step: 2}}) }) {
		t.Error("timer fires of two steps give one record")
	}
}

// WS-R2-02: one Run records, for each node, a Decide record for each committed
// height, both proposal and vote sends, and the consensus timeouts.
func TestRunRecordsActions(t *testing.T) {
	var counts [0x100]int
	decided := map[int]map[uint64]bool{}
	r := run(Config{Seed: 42, Scenario: ScenarioHappy, TargetHeight: target}, func(kind byte, n int, data []byte) {
		counts[kind]++
		if kind == recDecide {
			if decided[n] == nil {
				decided[n] = map[uint64]bool{}
			}
			decided[n][binary.BigEndian.Uint64(data)] = true
		}
	})
	if r.Failure != "" {
		t.Fatalf("%s: %s", r.Failure, r.Detail)
	}
	for i, h := range r.Heights {
		for k := types.Height(1); k <= h; k++ {
			if !decided[i][uint64(k)] {
				t.Errorf("node %d: no Decide record for height %d", i, k)
			}
		}
	}
	for name, kind := range map[string]byte{"proposal send": recSendPropose, "vote send": recSendVote, "ScheduleTimeout": recSchedule, "deliver": recDeliver, "final": recFinal} {
		if counts[kind] == 0 {
			t.Errorf("no %s records", name)
		}
	}
	t.Logf("records: propose %d vote %d other %d schedule %d fire %d decide %d", counts[recSendPropose], counts[recSendVote], counts[recSendOther], counts[recSchedule], counts[recTimerFire], counts[recDecide])
}
