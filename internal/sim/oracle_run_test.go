package sim

// Tests of task invariants (F-13) on runs of the sim: the counts, the golden
// configurations, equivocation with injected frames, the liveness oracle and its
// time bound, the honest set and the carried check of block-sync.

import (
	"crypto/ed25519"
	"flag"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/adverax/consensus/internal/node"
	"github.com/adverax/consensus/internal/types"
)

// requireTwice runs a config two times and requires equal results (NFR-03).
func requireTwice(t *testing.T, cfg Config) (*sim, Result) {
	t.Helper()
	s, a := runSim(cfg, nil)
	_, b := runSim(cfg, nil)
	if a.Digest != b.Digest || a.Events != b.Events || a.Failure != b.Failure || a.Checks.Bound.Status != b.Checks.Bound.Status {
		t.Errorf("two runs differ: %q %d events and %q %d events", a.Failure, a.Events, b.Failure, b.Events)
	}
	return s, a
}

func wantRun(t *testing.T, res Result, name string, parts ...string) {
	t.Helper()
	if res.Failure != name {
		t.Fatalf("failure %q (%s), want %q", res.Failure, res.Detail, name)
	}
	for _, p := range parts {
		if !strings.Contains(res.Detail, p) {
			t.Errorf("detail %q does not name %q", res.Detail, p)
		}
	}
}

func reachedTarget(t *testing.T, res Result, target types.Height, nodes ...int) {
	t.Helper()
	for _, i := range nodes {
		if res.Heights[i] < target {
			t.Errorf("node %d at height %d, want %d", i, res.Heights[i], target)
		}
	}
}

// AC-01 (c): the counts of a happy run show that each oracle ran.
func TestINV_AC01_Counts(t *testing.T) {
	for _, seed := range fixedSeeds {
		t.Run(fmt.Sprint(seed), func(t *testing.T) {
			t.Parallel()
			_, res := requireTwice(t, Config{Seed: seed, Scenario: ScenarioHappy, TargetHeight: 10})
			wantRun(t, res, "")
			for i, c := range res.Checks.Nodes {
				if c.Commits < 10 || c.Integrity < 10 || c.Executed < 10 {
					t.Errorf("seed %d node %d: counts %+v, want 10 or more each", seed, i, c)
				}
			}
			if res.Checks.Messages == 0 || res.Checks.Bound.Status == "" {
				t.Errorf("seed %d: messages %d, bound status %q", seed, res.Checks.Messages, res.Checks.Bound.Status)
			}
		})
	}
}

// goldenCfgs are the 50 golden rows (testdata/ws_base_digests.txt).
func goldenCfgs() []wsCfg { return wsCrashFree() }

// AC-02 (f), AC-05 (g), AC-06 (a): each golden row passes all oracles (the
// configurations run with retransmission, so the same messages are sent many
// times). The log is the table of the evidence: status and reason, T0, R0, B0, B1,
// end - T0 and the largest gap divided by its bound.
func TestINV_AC06a_GoldenRows(t *testing.T) {
	t.Parallel()
	cfgs := goldenCfgs()
	rows := make([][]string, len(cfgs))
	t.Run("rows", func(t *testing.T) { // the subtests run at the same time; the group ends before the table is read
		for i, c := range cfgs {
			t.Run(c.name, func(t *testing.T) {
				t.Parallel()
				for _, seed := range fixedSeeds {
					res := Run(Config{Seed: seed, Scenario: ScenarioHappy, TargetHeight: c.target, Faults: c.f})
					if res.Failure != "" {
						t.Errorf("%s seed %d: %s: %s", c.name, seed, res.Failure, res.Detail)
					}
					b := res.Checks.Bound
					if res.Checks.Messages == 0 {
						t.Errorf("%s seed %d: no signed message checked", c.name, seed)
					}
					rows[i] = append(rows[i], fmt.Sprintf("ROW %-18s seed=%-13d status=%q T0=%v R0=%d B0=%v B1=%v end-T0=%v ratio=%.4f checked=%v",
						c.name, seed, b.Status, b.T0, b.R0, b.B0, b.B1, b.Span, b.Ratio, b.Checked))
				}
			})
		}
	})
	var all []string
	for _, r := range rows {
		all = append(all, r...)
	}
	if len(all) != 50 {
		t.Errorf("%d rows, want 50", len(all))
	}
	t.Log("\n" + strings.Join(all, "\n"))
}

// AC-04 (a): a happy run with a client workload of valid transactions passes, and
// the Validity oracle executes a block that has transactions.
func TestINV_AC04_WorkloadRun(t *testing.T) {
	t.Parallel()
	faults, work, _ := mpSetup(3)
	_, res := requireTwice(t, Config{Seed: 3, Scenario: ScenarioHappy, TargetHeight: mpTarget, Faults: faults, Workload: work})
	wantRun(t, res, "")
	for i, c := range res.Checks.Nodes {
		if c.NonEmpty < 1 || c.Executed < int(mpTarget) {
			t.Errorf("node %d: counts %+v, want an executed block with transactions", i, c)
		}
	}
}

// ---- AC-05: equivocation with injected frames

func conflictValue(v types.Value) types.Value {
	if v.Present {
		return types.Value{}
	}
	return types.ValueOf(types.HashBytes([]byte("conflict")))
}

// proposalBlock is a block that a proposal frame of height h can carry (the frame
// decodes; the nodes drop the proposal if it is of no use to them).
func proposalBlock(h types.Height) types.Block {
	return types.Block{Header: types.Header{ChainID: chainID, Height: h}, LastCommit: types.Commit{Height: h - 1}}
}

func proposalFrame(t *testing.T, key ed25519.PrivateKey, blk types.Block, p types.Proposal) []byte {
	t.Helper()
	p.Value = blk.Hash()
	sp, err := types.SignProposal(key, chainID, p)
	if err != nil {
		t.Fatal(err)
	}
	return frameOf(t, types.FrameProposal, types.ProposalMsg{ChainID: chainID, Proposal: sp, Block: blk})
}

const ac05Seed, ac05Target = 7, 6

// conflictOnPrevote injects, after node 2 sends its prevote of (2, 0), a second
// prevote of (2, 0) for another value, signed with the key of validator 2.
func conflictOnPrevote(t *testing.T, injected *bool) func(*sim) {
	_, keys := validators(ac05Seed)
	return func(s *sim) {
		s.onFrame = func(n int, f []byte) {
			if v, ok := decodeVote(f); ok && n == 2 && !*injected && v.Kind == types.KindPrevote && v.Height == 2 && v.Round == 0 && v.Validator == 2 {
				*injected = true
				s.inject(ms, 0, 2, voteFrame(t, keys[2], types.Vote{Kind: types.KindPrevote, Height: 2, Round: 0, Value: conflictValue(v.Value), Validator: 2}), false)
			}
		}
	}
}

// AC-05 (a) and (e): a second prevote of validator 2 for (2, 0): equivocation; the
// same run with validator 2 not honest: pass.
func TestINV_AC05_ConflictingPrevote(t *testing.T) {
	t.Parallel()
	for _, nonHonest := range [][]int{nil, {2}} {
		injected := false
		cfg := Config{Seed: ac05Seed, Scenario: ScenarioHappy, TargetHeight: ac05Target, NonHonest: nonHonest, onNew: conflictOnPrevote(t, &injected)}
		_, res := runSim(cfg, nil)
		if !injected {
			t.Fatal("vacuous: node 2 sent no prevote of (2, 0)")
		}
		if nonHonest == nil {
			wantRun(t, res, InvEquivocation, "validator 2", "prevote", "height 2", "round 0")
		} else {
			wantRun(t, res, "")
		}
		reachedTarget(t, res, ac05Target, 0, 1, 3)
	}
}

// AC-05 (b): two proposals of (2, 1) of validator 2, the proposer of that round,
// with the same value and the valid rounds -1 and 0 (C3: valid round below round).
func TestINV_AC05_ConflictingProposals(t *testing.T) {
	t.Parallel()
	_, keys := validators(ac05Seed)
	blk := proposalBlock(2)
	cfg := Config{Seed: ac05Seed, Scenario: ScenarioHappy, TargetHeight: ac05Target, onNew: func(s *sim) {
		for i, vr := range []types.Round{types.NoRound, 0} {
			s.inject(time.Duration(i+1)*ms, 0, 2, proposalFrame(t, keys[2], blk, types.Proposal{Height: 2, Round: 1, ValidRound: vr, Validator: 2}), false)
		}
	}}
	_, res := runSim(cfg, nil)
	wantRun(t, res, InvEquivocation, "validator 2", "proposal", "height 2", "round 1", "valid round")
}

// AC-05 (c): the conflicting vote comes after a crash and a restart of node 2, and
// conflicts with a prevote of the first instance.
func TestINV_AC05_ConflictAcrossARestart(t *testing.T) {
	t.Parallel()
	_, keys := validators(ac05Seed)
	var first *types.Vote
	cfg := Config{Seed: ac05Seed, Scenario: ScenarioHappy, TargetHeight: 20, Faults: Faults{TimeLimit: 20 * time.Second,
		Crashes: []Crash{{Node: 2, At: 100 * ms, Type: CrashProcess, RestartAt: 200 * ms}}}}
	cfg.onNew = func(s *sim) {
		s.onFrame = func(n int, f []byte) {
			if v, ok := decodeVote(f); ok && n == 2 && first == nil && s.inst[2] == 0 && v.Kind == types.KindPrevote && v.Height == 1 && v.Round == 0 && v.Validator == 2 {
				first = &v
			}
		}
		s.onRestart = func(i int, _ *Disk) {
			if i == 2 && first != nil {
				s.at(ms, func() {
					s.inject(0, 0, 2, voteFrame(t, keys[2], types.Vote{Kind: types.KindPrevote, Height: 1, Round: 0, Value: conflictValue(first.Value), Validator: 2}), false)
				})
			}
		}
	}
	_, res := runSim(cfg, nil)
	if first == nil {
		t.Fatal("vacuous: node 2 sent no prevote of (1, 0) before the crash")
	}
	wantRun(t, res, InvEquivocation, "validator 2", "prevote", "height 1", "round 0")
}

// AC-05 (d): a conflicting prevote with the index of validator 2 and an invalid
// signature, and frames that do not decode: no equivocation, no panic, the run passes.
func TestINV_AC05_InvalidFramesGiveNoViolation(t *testing.T) {
	t.Parallel()
	_, keys := validators(ac05Seed)
	cfg := Config{Seed: ac05Seed, Scenario: ScenarioHappy, TargetHeight: ac05Target}
	cfg.onNew = func(s *sim) {
		s.onFrame = func(n int, f []byte) {
			if v, ok := decodeVote(f); ok && n == 2 && v.Kind == types.KindPrevote && v.Height == 2 && v.Round == 0 && v.Validator == 2 {
				// Signed with the key of validator 1, so the signature does not fit validator 2.
				s.inject(ms, 0, 2, voteFrame(t, keys[1], types.Vote{Kind: types.KindPrevote, Height: 2, Round: 0, Value: conflictValue(v.Value), Validator: 2}), false)
				vf := voteFrame(t, keys[2], types.Vote{Kind: types.KindPrevote, Height: 2, Round: 0, Value: conflictValue(v.Value), Validator: 2})
				s.inject(2*ms, 0, 2, vf[:len(vf)-3], false) // a vote frame that is cut short
				s.inject(3*ms, 0, 2, []byte{0xff, 0, 1, 2, 3}, false)
			}
		}
	}
	_, res := requireTwice(t, cfg)
	wantRun(t, res, "")
	reachedTarget(t, res, ac05Target, 0, 1, 2, 3)
}

// ---- AC-06: the liveness oracle

// AC-06 (b): non-vacuity. Loss before GST and 10 % loss after GST, retransmission
// off: liveness for each of 10 seeds; with retransmission on, the run passes. (The
// two other configurations of (b) are TestRT_AC05 and TestRT_AC06 of retransmit_test.go.)
// Calibrated values: PreLoss 1, GST 3 s, PostLoss 0.1, target 5 (A-07).
func TestINV_AC06b_NonVacuityWithLossAfterGST(t *testing.T) {
	t.Parallel()
	f := Faults{HasGST: true, GST: 3 * time.Second, Delta: 20 * ms, PreLoss: 1, PostLoss: 0.1, TimeLimit: 30 * time.Second}
	for _, seed := range fixedSeeds {
		_, on, _ := retransmitRun(seed, 5, f, false)
		if on.Failure != "" {
			t.Errorf("seed %d: with retransmission: %s: %s", seed, on.Failure, on.Detail)
		}
		if on.Checks.Bound.Status != BoundNALoss {
			t.Errorf("seed %d: bound status %q, want %q", seed, on.Checks.Bound.Status, BoundNALoss)
		}
		_, off, _ := retransmitRun(seed, 5, f, true)
		if off.Failure != InvLiveness {
			t.Errorf("seed %d: with retransmission off: %q, want liveness", seed, off.Failure)
		}
	}
}

// boundRun is a fault-free happy run in which, after node 3 commits height 2, each
// frame to node 3 is dropped for the given time (a run seam).
func boundRun(t *testing.T, seed uint64, window time.Duration, extra func(*sim)) (*sim, Result) {
	t.Helper()
	var s0 *sim
	start := time.Duration(-1)
	cfg := Config{Seed: seed, Scenario: ScenarioHappy, TargetHeight: 10}
	cfg.onNew = func(s *sim) {
		s0 = s
		s.filter = func(_, to int, _ []byte, _ bool) bool {
			return to == 3 && start >= 0 && s.now >= start && s.now < start+window
		}
		if extra != nil {
			extra(s)
		}
	}
	s, res := runSim(cfg, func(kind byte, n int, data []byte) {
		if kind == recDecide && n == 3 && be64(data) == 2 && start < 0 {
			start = s0.now
		}
	})
	if start < 0 {
		t.Fatal("vacuous: node 3 did not commit height 2")
	}
	return s, res
}

var fullRatio = flag.Bool("inv.fullratio", false, "run TestINV_FullModeRatio (1000 seeds of full mode)")

// TestINV_FullModeRatio measures the largest gap / bound ratio of the 1000 `happy`
// seeds of full mode (base 1, target 10, no faults; RISK-37). It runs only with
// `go test -run TestINV_FullModeRatio ./internal/sim/ -args -inv.fullratio -test.v`.
func TestINV_FullModeRatio(t *testing.T) {
	if !*fullRatio {
		t.Skip("measurement: set -inv.fullratio")
	}
	status, worst, at := map[string]int{}, 0.0, uint64(0)
	for seed := uint64(1); seed <= 1000; seed++ {
		res := Run(Config{Seed: seed, Scenario: ScenarioHappy, TargetHeight: 10})
		wantRun(t, res, "")
		status[res.Checks.Bound.Status]++
		if r := res.Checks.Bound.Ratio; r > worst {
			worst, at = r, seed
		}
	}
	t.Logf("FULLRATIO seeds=1000 largest gap/bound=%.5f (seed %d) status counts=%v", worst, at, status)
}

// logLiveness records, for a run that ends with liveness, which part of R-06 failed:
// (a) the target is not reached (the detail of the run stop: "heights ... after N
// events"), or (b) the time bound (the detail of the oracle: "... exceeds the
// bound"). It is a log line, not an assertion (task invariants, RISK-37).
func logLiveness(t *testing.T, label string, res Result) {
	t.Helper()
	if res.Failure != InvLiveness {
		return
	}
	part := "(b) time bound"
	if strings.HasPrefix(res.Detail, "heights ") {
		part = "(a) target not reached"
	}
	t.Logf("LIVENESS %s: part %s: %s", label, part, res.Detail)
}

// AC-06 (c) and (d): the time bound. A drop window of 2 B1 fails the run with node
// 3, the gap and B1 in the detail, though node 3 catches up and the run reaches
// the target; a window of 0.25 B1 passes.
func TestINV_AC06_TimeBound(t *testing.T) {
	t.Parallel()
	_, b1 := bounds(defaultDelay.Max, 1, 0)
	for _, seed := range fixedSeeds[:3] {
		_, res := boundRun(t, seed, 2*b1, nil)
		wantRun(t, res, InvLiveness, "node 3", "gap", b1.String())
		reachedTarget(t, res, 10, 0, 1, 2, 3)
		if res.Checks.Bound.Status != BoundChecked || res.Checks.Bound.Ratio <= 1 {
			t.Errorf("seed %d: bound %+v, want checked with a ratio above 1", seed, res.Checks.Bound)
		}
		_, res = boundRun(t, seed, b1/4, nil)
		wantRun(t, res, "")
		reachedTarget(t, res, 10, 0, 1, 2, 3)
		if res.Checks.Bound.Ratio < 0.2 || res.Checks.Bound.Ratio > 1 {
			t.Errorf("seed %d: ratio %.3f with a window of 0.25 B1", seed, res.Checks.Bound.Ratio)
		}
	}
}

// AC-08 (c): the injection of AC-05 (a) in the run of AC-06 (c): equivocation is
// before liveness.
func TestINV_AC08_EquivocationBeforeLiveness(t *testing.T) {
	t.Parallel()
	_, b1 := bounds(defaultDelay.Max, 1, 0)
	injected := false
	// The run of boundRun uses seed 7 = ac05Seed, so the injected frame is signed with the right key.
	_, res := boundRun(t, ac05Seed, 2*b1, conflictOnPrevote(t, &injected))
	if !injected {
		t.Fatal("vacuous: no injection")
	}
	wantRun(t, res, InvEquivocation, "validator 2")
}

// AC-06 (e): GST at 8 s, no loss after GST, long delays and partitions before GST
// that give rounds above 0. Calibrated: lpSimFaults with no loss and delays up to 3 s.
func TestINV_AC06e_RoundsAboveZeroAtT0(t *testing.T) {
	t.Parallel()
	f := lpSimFaults()
	f.PreLoss, f.Delay.Max = 0, 3000*ms
	const target = 20
	high := 0
	var rows []string
	for _, seed := range fixedSeeds {
		s, res := runSim(Config{Seed: seed, Scenario: ScenarioHappy, TargetHeight: target, Faults: f}, nil)
		wantRun(t, res, "")
		b := res.Checks.Bound
		if b.T0 != 8*time.Second {
			t.Errorf("seed %d: T0 %v", seed, b.T0)
		}
		for n := 0; n < nodes; n++ { // the target is at least 3 heights above the heights at T0
			var top types.Height
			for _, r := range s.col.commits {
				if r.node == n && r.at <= b.T0 {
					top = max(top, r.b.Header.Height)
				}
			}
			if top+3 > target {
				t.Errorf("seed %d node %d: height %d at T0, target %d", seed, n, top, target)
			}
		}
		if b.R0 >= 1 {
			high++
		}
		rows = append(rows, fmt.Sprintf("seed=%d R0=%d B0=%v status=%q", seed, b.R0, b.B0, b.Status))
	}
	if high == 0 {
		t.Error("R0 is 0 for each seed: the faults do not give a round above 0 at T0")
	}
	t.Logf("%d of 10 seeds with R0 >= 1\n%s", high, strings.Join(rows, "\n"))
}

// AC-06 (f): a crash at 9 s and a restart at 10 s of node 1 move T0 to 10 s, though
// GST is 2 s. The target is reached only after 10 s.
func TestINV_AC06f_RestartMovesT0(t *testing.T) {
	t.Parallel()
	f := Faults{HasGST: true, GST: 2 * time.Second, Delta: 20 * ms, TimeLimit: 60 * time.Second,
		// The second crash is after the end of the run: it moves neither T0 nor the checked set (INV-R1-10).
		Crashes: []Crash{{Node: 1, At: 9 * time.Second, Type: CrashProcess, RestartAt: 10 * time.Second},
			{Node: 2, At: 50 * time.Second, Type: CrashProcess}}}
	s, res := runSim(Config{Seed: 1, Scenario: ScenarioHappy, TargetHeight: 400, Faults: f}, nil)
	wantRun(t, res, "")
	b := res.Checks.Bound
	if b.T0 != 10*time.Second || s.now <= b.T0 || s.now >= 50*time.Second {
		t.Errorf("T0 %v, end %v: want T0 = 10 s and a run that ends after it and before 50 s", b.T0, s.now)
	}
	if !slices.Equal(b.Checked, []int{0, 1, 2, 3}) {
		t.Errorf("checked set %v, want [0 1 2 3]", b.Checked)
	}
	t.Logf("end %v, status %q, ratio %.4f", s.now, b.Status, b.Ratio)
}

// AC-06 (g): the status short. A run of 10 heights ends within B0 of T0; a synthetic
// input with fewer than 3 heights after T0 and a run much longer than B0.
func TestINV_AC06g_ShortRuns(t *testing.T) {
	t.Parallel()
	_, res := runSim(Config{Seed: 1, Scenario: ScenarioHappy, TargetHeight: 10}, nil)
	wantRun(t, res, "")
	if b := res.Checks.Bound; b.Status != BoundShort || b.Span > b.B0 {
		t.Errorf("bound %+v, want short with a span within B0", b)
	}
	s := newSynth(3, chainSpec{n: 2})
	in := s.input()
	for i := range in.commits {
		in.commits[i].at *= 1000 // 10 s and 20 s
	}
	in.end = 40 * time.Second
	v := wantVerdict(t, in, "")
	if b := v.checks.Bound; b.Status != BoundShort || b.Span <= b.B0 {
		t.Errorf("bound %+v, want short with 2 heights and a span above B0", b)
	}
}

// AC-06 (h): a node that is down from time 0 to the end. With the zero honest set
// the run fails liveness (part (a)); with node 3 not honest it passes; with a second
// node down (more than f) it fails liveness and the bound is not applicable.
func TestINV_AC06h_NodeDownFromStart(t *testing.T) {
	t.Parallel()
	down := func(ns ...int) Faults {
		f := Faults{TimeLimit: 10 * time.Second}
		for _, n := range ns {
			f.Crashes = append(f.Crashes, Crash{Node: n, At: 0, Type: CrashProcess})
		}
		return f
	}
	_, res := requireTwice(t, Config{Seed: 4, Scenario: ScenarioHappy, TargetHeight: 10, Faults: down(3)})
	wantRun(t, res, InvLiveness, "heights")
	if !slices.Equal(res.Checks.Bound.Checked, []int{0, 1, 2}) {
		t.Errorf("checked set %v, want [0 1 2]", res.Checks.Bound.Checked)
	}
	_, res = requireTwice(t, Config{Seed: 4, Scenario: ScenarioHappy, TargetHeight: 10, Faults: down(3), NonHonest: []int{3}})
	wantRun(t, res, "")
	reachedTarget(t, res, 10, 0, 1, 2)
	if !slices.Equal(res.Checks.Bound.Checked, []int{0, 1, 2}) || res.Checks.Nodes[3].Commits != 0 {
		t.Errorf("checked set %v, commits of node 3 %d", res.Checks.Bound.Checked, res.Checks.Nodes[3].Commits)
	}
	_, res = runSim(Config{Seed: 4, Scenario: ScenarioHappy, TargetHeight: 10, Faults: down(2, 3), NonHonest: []int{3}}, nil)
	wantRun(t, res, InvLiveness)
	if res.Checks.Bound.Status != BoundNAFaulty {
		t.Errorf("status %q, want %q", res.Checks.Bound.Status, BoundNAFaulty)
	}
}

// ---- AC-07: the honest set

func TestINV_AC07_HonestSet(t *testing.T) {
	t.Parallel()
	for _, bad := range [][]int{{2, 3}, {1, 1}, {4}, {-1}} {
		calls, records := 0, 0
		res := run(Config{Seed: 1, Scenario: ScenarioHappy, TargetHeight: 5, NonHonest: bad, Observer: func(Observation) { calls++ }},
			func(byte, int, []byte) { records++ })
		if res.Failure != "usage" || res.Events != 0 || calls != 0 || records != 0 {
			t.Errorf("%v: failure %q, %d events, %d observations, %d records", bad, res.Failure, res.Events, calls, records)
		}
	}
	for _, seed := range fixedSeeds {
		t.Run(fmt.Sprint(seed), func(t *testing.T) {
			t.Parallel()
			_, res := requireTwice(t, Config{Seed: seed, Scenario: ScenarioHappy, TargetHeight: 10, NonHonest: []int{3}})
			wantRun(t, res, "")
			if c := res.Checks.Nodes[3]; c != (NodeChecks{}) {
				t.Errorf("seed %d: counts of node 3 %+v, want none", seed, c)
			}
			if res.Checks.Nodes[0].Commits < 10 {
				t.Errorf("seed %d: node 0 counts %+v", seed, res.Checks.Nodes[0])
			}
		})
	}
}

// ---- AC-08 (a), AC-09

// AC-08 (a): on a run that ends by liveness (retransmission off, loss), an
// Agreement fault of the input gives agreement, not liveness.
func TestINV_AC08_AgreementBeforeLiveness(t *testing.T) {
	t.Parallel()
	f := Faults{HasGST: true, GST: 3 * time.Second, Delta: 20 * ms, PreLoss: 1, PostLoss: 0.1, TimeLimit: 30 * time.Second}
	const seed = 3
	a, b := newSynth(seed, chainSpec{n: 1}), newSynth(seed, chainSpec{n: 1, edit: altBlock(1)})
	cfg := Config{Seed: seed, Scenario: ScenarioHappy, TargetHeight: 5, Faults: f, noRetransmit: true}
	_, res := runSim(cfg, nil)
	wantRun(t, res, InvLiveness) // without the fault
	cfg.onNew = func(s *sim) {
		s.tweak = func(in *oracleInput) {
			in.commits = append(in.commits, commitRec{node: 0, b: a.blocks[0], c: a.commits[0]}, commitRec{node: 1, b: b.blocks[0], c: b.commits[0]})
		}
	}
	_, res = runSim(cfg, nil)
	wantRun(t, res, InvAgreement, "height 1")
}

// AC-03 (xiii): a stored commit of a node that is up reads as a fault of (i), while
// its commit record was correct (run seam and input seam).
func TestINV_AC03_StoredCommitOfARun(t *testing.T) {
	t.Parallel()
	cfg := Config{Seed: 5, Scenario: ScenarioHappy, TargetHeight: 3}
	cfg.onNew = func(s *sim) {
		s.tweak = func(in *oracleInput) {
			c := cloneCommit(in.stored[0].commits[1])
			c.Sigs = c.Sigs[:2]
			in.stored[0].commits = slices.Clone(in.stored[0].commits)
			in.stored[0].commits[1] = c
		}
	}
	_, res := runSim(cfg, nil)
	wantRun(t, res, InvIntegrity, "node 0", "height 2", "stored block")
}

// AC-09 (a): seed 1328081 happy (RISK-21) passes all oracles.
func TestINV_AC09a_Seed1328081(t *testing.T) {
	t.Parallel()
	_, res := requireTwice(t, Config{Seed: 1328081, Scenario: ScenarioHappy, TargetHeight: 10})
	wantRun(t, res, "")
	reachedTarget(t, res, 10, 0, 1, 2, 3)
}

// AC-09 (b): a lost decision that sync catches up: the sync commit is checked by
// Agreement and Integrity (block-sync AC-14 (a)).
func TestINV_AC09b_SyncCommitIsChecked(t *testing.T) {
	t.Parallel()
	c := runTwice(t, func() *syncCase {
		return &syncCase{seed: 11, target: target, faults: Faults{TimeLimit: 10 * time.Second},
			setup: func(c *syncCase, s *sim) { s.filter = dropPrecommits(3, 2) }}
	})
	c.wantPass(t)
	if n := c.res.Checks.Nodes[3]; n.SyncCommits < 1 || n.SyncIntegr != n.SyncCommits || n.Integrity < n.Commits || n.Commits < 10 {
		t.Errorf("node 3 counts %+v, want a sync commit among the commits that Agreement and Integrity check", n)
	}
}

// AC-06 (i): the R2-03 stall of block-sync AC-14 (d) as a liveness scenario. Node 3
// (silent) is not honest, so the run passes when nodes 0, 1 and 2 reach the target,
// and the time bound applies to them. TestAC14d keeps its result (liveness).
func TestINV_AC06i_R203StallWithNode3NotHonest(t *testing.T) {
	t.Parallel()
	const seed = 31
	_, keys := validators(seed)
	frames := nilVotes(t, keys[3], 3)
	var dropped, injected int
	c := runTwice(t, func() *syncCase {
		dropping, done := false, false
		dropped, injected = 0, 0
		c := &syncCase{seed: seed, target: target, nonHonest: []int{3}, faults: Faults{TimeLimit: 30 * time.Second, Crashes: silent3}}
		c.onLog = func(l logEv) {
			switch {
			case l.node == 2 && l.event == "sync_started" && !done:
				dropping = true
			case l.node == 2 && l.event == "sync_ended" && dropping:
				dropping, done = false, true
			}
		}
		c.setup = func(c *syncCase, s *sim) {
			drop := dropPrecommits(2, 2)
			s.filter = func(from, to int, f []byte, reply bool) bool {
				if _, ok := decodeReq(f); ok && from == 2 && dropping {
					dropped++
					return true
				}
				return drop(from, to, f, reply)
			}
		}
		c.obs = func(o Observation) {
			if sd, ok := o.Timer.(node.SyncDelay); ok && o.Kind == ObsSchedule && o.Node == 2 && sd.H == 2 && injected == 0 {
				injected = 1
				c.s.at(ms, func() {
					for _, f := range frames {
						c.s.inject(0, 2, 3, f, false)
					}
				})
			}
		}
		return c
	})
	if c.res.Failure != "" {
		t.Fatalf("result %q (%s), want none", c.res.Failure, c.res.Detail)
	}
	reachedTarget(t, c.res, target, 0, 1, 2)
	agree(t, c.s)
	c.checkSrc(t)
	if dropped != 2 || injected != 1 {
		t.Errorf("%d requests dropped (want 2), injected %d times (want 1): the stall did not happen", dropped, injected)
	}
	b := c.res.Checks.Bound
	if !slices.Equal(b.Checked, []int{0, 1, 2}) || (b.Status != BoundChecked && b.Status != BoundShort) {
		t.Errorf("bound %+v, want the time bound on nodes 0, 1 and 2", b)
	}
	t.Logf("status %q, largest gap / bound %.4f", b.Status, b.Ratio)
}
