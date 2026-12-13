package sim

// Tests of task mass-runner for the scenario mix: AC-01 (f), AC-02 (a), AC-03,
// AC-04 (the stop rule), AC-06. The AC-05 tests are in workload_test.go.

import (
	"fmt"
	"math/rand/v2"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/adverax/consensus/internal/app"
	"github.com/adverax/consensus/internal/byzantine"
	"github.com/adverax/consensus/internal/node"
	"github.com/adverax/consensus/internal/types"
)

// mixFirst and mixCount are the seeds of the AC-02 runs: consecutive, so that the
// runner test can run the same range in one call. 118..139 has the six named
// scenarios (118, 119, 128, 129, 138, 139) and two seeds of each other category.
// The delay and loss-partition seeds of this range have a Delta of 179 ms or more,
// so that the runs are not the heaviest ones (A-06).
const mixFirst, mixCount = 118, 22

// ---- AC-03: the configuration (no run)

// AC-03 (a): the categories of 100 consecutive seeds have the counts of the A-02
// table, and each named scenario occurs.
func TestMR_AC03a_CategoryShares(t *testing.T) {
	random := rand.Uint64N(1 << 40)
	t.Logf("random base %d", random)
	want := map[string]int{CatFaultFree: 10, CatDelay: 10, CatLossPartition: 10, CatPostLoss: 10, CatCrash: 10, CatWorkload: 10, CatByzantine: 20, CatNamed: 20}
	for _, base := range []uint64{1, 1001, random} {
		got, named := map[string]int{}, map[string]int{}
		for seed := base; seed < base+100; seed++ {
			p := mixOf(seed)
			got[p.category]++
			if p.category == CatNamed {
				named[p.scenario]++
			}
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("base %d: categories %v, want %v", base, got, want)
		}
		for _, name := range Scenarios {
			if named[name] < 1 {
				t.Errorf("base %d: no seed of %s", base, name)
			}
		}
	}
}

// AC-03 (b): each configuration of the seeds 1..1000 obeys C-06 and the values of its A-02 row.
func TestMR_AC03b_ConfigurationsObeyC06AndA02(t *testing.T) {
	crashTypes := map[CrashType]bool{} // the crash types of the category crash
	sec := time.Second
	partitioned := map[string][2]int{} // category -> seeds without and with a partition
	for seed := uint64(1); seed <= 1000; seed++ {
		p := mixOf(seed)
		if c := partitioned[p.category]; p.category == CatPostLoss || p.category == CatByzantine {
			c[min(len(p.faults.Partitions), 1)]++
			partitioned[p.category] = c
		}
		f, nonHonest, named6 := p.faults, p.nonHonest, false
		if p.category == CatNamed { // the named scenario sets the configuration
			pl, ok := planOf(p.scenario, p.scenarioSeed)
			if !ok {
				t.Fatalf("seed %d: unknown scenario %q", seed, p.scenario)
			}
			f, nonHonest, named6 = pl.faults, pl.nonHonest, p.scenario == ScenarioSF6
			if f.TimeLimit != scnTimeLimit {
				t.Errorf("seed %d: named time limit %v, want %v", seed, f.TimeLimit, scnTimeLimit)
			}
		}
		fail := func(format string, args ...any) {
			t.Errorf("seed %d (%s): %s", seed, p.category, fmt.Sprintf(format, args...))
		}
		// C-06
		if err := f.validate(nodes); err != nil {
			fail("invalid faults: %v", err)
		}
		if len(nonHonest) > 1 {
			fail("%d non-honest validators", len(nonHonest))
		}
		if len(nonHonest) > 0 && len(f.Crashes) > 0 && !named6 {
			fail("a Byzantine validator together with a crash")
		}
		for _, pt := range f.Partitions {
			if f.HasGST && pt.End > f.GST {
				fail("partition ends at %v, after GST %v", pt.End, f.GST)
			}
		}
		for _, c := range f.Crashes {
			if c.RestartAt <= c.At {
				fail("crash of node %d at %v has no restart", c.Node, c.At)
			}
			crashTypes[c.Type] = p.category == CatCrash || crashTypes[c.Type]
		}
		if f.PostLoss > 0.1 || f.PreLoss > 0.5 {
			fail("loss rates %v and %v", f.PreLoss, f.PostLoss)
		}
		// the A-02 row
		if p.category != CatFaultFree && p.category != CatNamed {
			if f.Delta < mixDeltaMin || f.Delta > mixDeltaMax || f.Delay.Min < time.Millisecond {
				fail("delta %v or delay %v", f.Delta, f.Delay)
			}
		}
		t0 := f.GST
		for _, c := range f.Crashes {
			t0 = max(t0, c.RestartAt)
		}
		switch p.category {
		case CatFaultFree:
			if !f.isZero() || len(nonHonest) != 0 || len(p.workload) != 0 {
				fail("not the zero configuration")
			}
		case CatDelay, CatLossPartition:
			if f.GST < sec || f.GST > 5*sec || f.PostLoss != 0 || len(f.Crashes) != 0 || p.stop != stopBound || f.TimeLimit < boundLimit(f.GST, f.Delta) || f.TimeLimit < f.GST+120*sec {
				fail("faults %+v", f)
			}
			if p.category == CatDelay && (f.PreLoss != 0 || len(f.Partitions) != 0 || f.Delay.Max < 100*time.Millisecond || f.Delay.Max > 2*sec) {
				fail("faults %+v", f)
			}
			if p.category == CatLossPartition {
				pt := f.Partitions
				if f.PreLoss <= 0 || len(pt) != 1 || pt[0].End != f.GST || pt[0].Start < 0 || pt[0].Start >= f.GST || len(pt[0].Groups) != 2 || len(pt[0].Groups[0])+len(pt[0].Groups[1]) != nodes {
					fail("faults %+v", f)
				}
			}
		case CatPostLoss:
			if f.GST < sec || f.GST > 5*sec || f.PostLoss <= 0 || len(f.Partitions) > 1 || len(f.Crashes) != 0 || f.TimeLimit < f.GST+120*sec {
				fail("faults %+v", f)
			}
		case CatCrash:
			if f.GST > 8*sec || f.PreLoss > 0.2 || f.PostLoss != 0 || len(f.Partitions) != 0 || len(f.Crashes) < 1 || len(f.Crashes) > 2 || f.TimeLimit < t0+120*sec || p.stop != stopHeights {
				fail("faults %+v", f)
			}
			for _, c := range f.Crashes {
				if c.At > 6*sec || c.RestartAt > 8*sec {
					fail("crash %+v", c)
				}
			}
		case CatWorkload:
			if f.GST < sec || f.GST > 5*sec || f.PreLoss <= 0 || f.PreLoss > 0.3 || f.PostLoss > 0.1 || len(f.Partitions) != 1 || f.Partitions[0].End != f.GST || len(f.Crashes) != 1 || f.TimeLimit < t0+120*sec ||
				f.Crashes[0].At > 6*sec || f.Crashes[0].RestartAt > 8*sec || len(p.workload) != 20 || p.stop != stopWorkload {
				fail("faults %+v", f)
			}
			seen := map[string]bool{}
			for _, w := range p.workload {
				if _, err := app.DecodeTx(w.Tx); err != nil || seen[string(w.Tx)] || w.Node < 0 || w.Node >= nodes || w.Height > 8 {
					fail("workload entry %+v", w)
				}
				seen[string(w.Tx)] = true
			}
		case CatByzantine:
			if len(nonHonest) != 1 || p.byz == nil || p.byz.node != nonHonest[0] || len(f.Crashes) != 0 || f.Delay.Max > 300*time.Millisecond || f.PreLoss > 0.3 || f.PostLoss > 0.1 || len(f.Partitions) > 1 || f.TimeLimit < f.GST+120*sec {
				fail("faults %+v", f)
			}
		case CatNamed:
		default:
			fail("unknown category")
		}
	}
	if !crashTypes[CrashProcess] || !crashTypes[CrashPower] {
		t.Errorf("crash types in the category crash: %v, want PC and PL", crashTypes)
	}
	// A partition in about half of the seeds of post-loss and byzantine (A-02).
	for cat, c := range partitioned {
		if n := c[0] + c[1]; c[0] < n*3/10 || c[1] < n*3/10 {
			t.Errorf("%s: %d seeds without and %d with a partition, want both near half", cat, c[0], c[1])
		}
	}
	if len(partitioned) != 2 {
		t.Errorf("partition counts of %v, want post-loss and byzantine", partitioned)
	}
}

// MR-R1-01: the time limit of delay and loss-partition is the larger of T0 + 120 s
// and T0 + B0(R0 upper bound) + 30 s; T0 is GST (no crash). The numbers are
// computed by hand from the oracle constants: n = 4, f = 1, retransmit P 0.5 s,
// sync delay 1 s, request timeout 0.5 s, timeout 1 s + 0.5 s per round.
// B0 = d + y + sum, d = delta + 0.5 s, y = d + 5 s + 2 delta; the sum has rd + 3 rounds
// from R0 (R0 bound = GST in seconds), each 3 t(r) + 3 d, t(r) = 1 s + 0.5 s r, rd the
// first round with t >= 2 d.
func TestMR_R01_BoundLimitLiterals(t *testing.T) {
	for _, c := range []struct {
		name       string
		gst, delta time.Duration
		want       time.Duration
	}{
		// d 0.52, y 5.56, rd 1, rounds 1..4: 27 + 6.24 = 33.24, B0 39.32; 1 + 39.32 + 30 = 70.32 s < 121 s.
		{"floor, delta 20 ms, GST 1 s", 1000 * ms, 20 * ms, 121000 * ms},
		// d 0.8, y 6.4, rd 2, rounds 5..9: 67.5 + 12 = 79.5, B0 86.7; 5 + 86.7 + 30 = 121.7 s < 125 s.
		{"floor, delta 300 ms, GST 5 s", 5000 * ms, 300 * ms, 125000 * ms},
		// Out of the mix range: the bound term is the larger one.
		// d 0.52, rd 1, rounds 10..13: 81 + 6.24 = 87.24, B0 93.32; 10 + 93.32 + 30 = 133.32 s > 130 s.
		{"bound, delta 20 ms, GST 10 s", 10000 * ms, 20 * ms, 133320 * ms},
		// d 0.8, rd 2, rounds 10..14: 105 + 12 = 117, B0 124.2; 10 + 124.2 + 30 = 164.2 s > 130 s.
		{"bound, delta 300 ms, GST 10 s", 10000 * ms, 300 * ms, 164200 * ms},
	} {
		if got := boundLimit(c.gst, c.delta); got != c.want {
			t.Errorf("%s: boundLimit %v, want %v", c.name, got, c.want)
		}
	}
	// The plan of each seed has it (the first seeds of both categories give the literals' shape).
	for seed := uint64(1); seed <= 1000; seed++ {
		if p := mixOf(seed); p.category == CatDelay || p.category == CatLossPartition {
			if want := boundLimit(p.faults.GST, p.faults.Delta); p.faults.TimeLimit != want || want < p.faults.GST+120*time.Second {
				t.Fatalf("seed %d: limit %v, want %v (and not below GST + 120 s)", seed, p.faults.TimeLimit, want)
			}
		}
	}
}

// AC-03 (c): over the seeds 1..1000, the variants of R-03 occur.
func TestMR_AC03c_VariantsOccur(t *testing.T) {
	bs := map[string]map[int]bool{}  // scenario -> b
	f6 := map[string]map[int]bool{}  // "c", "kind", "type", "offset" -> value
	byz := map[int]map[string]bool{} // b -> behavior
	for seed := uint64(1); seed <= 1000; seed++ {
		p := mixOf(seed)
		switch p.category {
		case CatNamed:
			pl, _ := planOf(p.scenario, p.scenarioSeed)
			if bs[p.scenario] == nil {
				bs[p.scenario] = map[int]bool{}
			}
			bs[p.scenario][pl.b] = true
			if p.scenario == ScenarioSF6 {
				for k, v := range map[string]int{"c": pl.c, "kind": int(pl.byz.cfg.SyncKind), "type": int(pl.faults.Crashes[0].Type), "offset": (pl.b - pl.c + nodes) % nodes} {
					if f6[k] == nil {
						f6[k] = map[int]bool{}
					}
					f6[k][v] = true
				}
			}
		case CatByzantine:
			b := p.nonHonest[0]
			if byz[b] == nil {
				byz[b] = map[string]bool{}
			}
			byz[b][p.behavior] = true
		}
	}
	for _, name := range []string{ScenarioSF1, ScenarioSF2, ScenarioSF3, ScenarioSF4} {
		if len(bs[name]) != nodes {
			t.Errorf("%s: Byzantine nodes %v, want all %d", name, bs[name], nodes)
		}
	}
	if len(f6["c"]) != nodes || len(f6["kind"]) != 3 || len(f6["type"]) != 2 || len(f6["offset"]) != 3 {
		t.Errorf("S-F6 variants %v, want 4 crashed nodes, 3 answer kinds, 2 crash types, 3 offsets of b", f6)
	}
	for b := range nodes {
		if len(byz[b]) != len(mixBehaviors) {
			t.Errorf("Byzantine node %d: behaviors %v, want %d", b, byz[b], len(mixBehaviors))
		}
	}
}

// AC-06 (a), configuration part: the NonHonest of each byzantine configuration has its Byzantine validator.
func TestMR_AC06a_ByzantineNonHonest(t *testing.T) {
	n := 0
	for seed := uint64(1); seed <= 1000; seed++ {
		p := mixOf(seed)
		if p.category != CatByzantine {
			continue
		}
		n++
		if !slices.Equal(p.nonHonest, []int{p.byz.node}) || p.byz.node < 0 || p.byz.node >= nodes {
			t.Errorf("seed %d: NonHonest %v, byz %+v", seed, p.nonHonest, p.byz)
		}
	}
	if n != 200 {
		t.Errorf("%d byzantine seeds, want 200", n)
	}
	// And a run keeps it in the result.
	_, res := runSim(Config{Seed: 6, Scenario: ScenarioMix, TargetHeight: 10}, nil)
	if res.Failure != "" || !slices.Equal(res.NonHonest, mixOf(6).nonHonest) || len(res.NonHonest) != 1 {
		t.Errorf("seed 6: %q (%s), NonHonest %v", res.Failure, res.Detail, res.NonHonest)
	}
}

// ---- AC-01 (f), R-01

// AC-01 (f): mix refuses a caller Faults, NonHonest or Workload before the first event.
func TestMR_AC01f_MixRefusesCallerFields(t *testing.T) {
	for name, cfg := range map[string]Config{
		"faults":    {Seed: 10, Scenario: ScenarioMix, TargetHeight: 10, Faults: Faults{PreLoss: 0.1}},
		"time":      {Seed: 10, Scenario: ScenarioMix, TargetHeight: 10, Faults: Faults{TimeLimit: time.Second}},
		"nonhonest": {Seed: 10, Scenario: ScenarioMix, TargetHeight: 10, NonHonest: []int{1}},
		"workload":  {Seed: 10, Scenario: ScenarioMix, TargetHeight: 10, Workload: []ClientTx{{Node: 0, Tx: setTx("k", "v")}}},
	} {
		s, res := runSim(cfg, nil)
		if res.Failure != "usage" || res.Events != 0 || s != nil || res.Scenario != ScenarioMix {
			t.Errorf("%s: failure %q events %d (%s)", name, res.Failure, res.Events, res.Detail)
		}
	}
}

// R-01: the run target is the larger of Config.TargetHeight and the target of the category.
func TestMR_R01_TargetIsTheLarger(t *testing.T) {
	_, res := runSim(Config{Seed: 10, Scenario: ScenarioMix, TargetHeight: 25}, nil)
	if res.Failure != "" || slices.ContainsFunc(res.Heights, func(h types.Height) bool { return h < 25 }) {
		t.Errorf("target 25: %q, heights %v", res.Failure, res.Heights)
	}
	_, res = runSim(Config{Seed: 10, Scenario: ScenarioMix, TargetHeight: 3}, nil)
	if res.Failure != "" || slices.ContainsFunc(res.Heights, func(h types.Height) bool { return h < mixTarget }) {
		t.Errorf("target 3: %q, heights %v", res.Failure, res.Heights)
	}
}

// ---- AC-02 (a), AC-06 (b)

// AC-02 (a) (NFR-03): two runs of a mix seed give equal results, also the digest.
// The seeds are 118..139 (see mixFirst). The runs of the same seeds are in the runner test.
func TestMR_AC02a_TwoRunsEqual(t *testing.T) {
	for seed := uint64(mixFirst); seed < mixFirst+mixCount; seed++ {
		t.Run(fmt.Sprint(seed), func(t *testing.T) {
			t.Parallel()
			cfg := Config{Seed: seed, Scenario: ScenarioMix, TargetHeight: 10}
			a, b := Run(cfg), Run(cfg)
			if !reflect.DeepEqual(a, b) {
				t.Errorf("two runs differ: %q %d events, %q %d events", a.Failure, a.Events, b.Failure, b.Events)
			}
			if a.Failure != "" || a.Mix == nil || a.Scenario != ScenarioMix || a.Seed != seed {
				t.Errorf("result %q (%s), mix %+v", a.Failure, a.Detail, a.Mix)
			}
		})
	}
}

// AC-06 (b): for each named scenario, a mix seed of the category named gives the
// result of the named scenario with the scenario seed; the digest is equal and
// only the seed, the scenario name and the mix fields differ.
func TestMR_AC06b_NamedSeedGivesTheScenarioRun(t *testing.T) {
	covered := map[string]bool{}
	for _, seed := range []uint64{8, 9, 18, 19, 28, 29} {
		p := mixOf(seed)
		if p.category != CatNamed {
			t.Fatalf("seed %d is in the category %s", seed, p.category)
		}
		covered[p.scenario] = true
		t.Run(fmt.Sprintf("%d-%s", seed, p.scenario), func(t *testing.T) {
			t.Parallel()
			m := Run(Config{Seed: seed, Scenario: ScenarioMix, TargetHeight: 10})
			n := Run(Config{Seed: p.scenarioSeed, Scenario: p.scenario, TargetHeight: 10})
			if m.Failure != "" || m.Digest != n.Digest || m.Mix == nil || m.Mix.Scenario != p.scenario || m.Mix.ScenarioSeed != p.scenarioSeed || m.Mix.Category != CatNamed {
				t.Fatalf("mix %q (%s) digest %x, scenario run %q digest %x, mix %+v", m.Failure, m.Detail, m.Digest, n.Failure, n.Digest, m.Mix)
			}
			m.Seed, m.Scenario, m.Mix = n.Seed, n.Scenario, nil
			if !reflect.DeepEqual(m, n) {
				t.Errorf("results differ besides the seed, the scenario and the mix fields")
			}
		})
	}
	if len(covered) != len(Scenarios) {
		t.Errorf("seeds cover %v", covered)
	}
}

// ---- AC-04: the stop rules

// R-04, A-02 (crash): the run stops only after the last restart and 3 heights
// after T0 at each node; a run of delay or loss-partition has the status checked.
func TestMR_AC04_StopRules(t *testing.T) {
	for _, cat := range []string{CatCrash, CatDelay, CatLossPartition} {
		t.Run(cat, func(t *testing.T) {
			t.Parallel()
			n := 0
			for seed := uint64(1); n < 3 && seed < 300; seed++ {
				p := mixOf(seed)
				if p.category != cat || p.faults.Delta < 150*time.Millisecond { // the heavy runs of a small delta are in the full-mode run
					continue
				}
				n++
				s, res := runSim(Config{Seed: seed, Scenario: ScenarioMix, TargetHeight: 10}, nil)
				if res.Failure != "" {
					t.Fatalf("seed %d: %s: %s", seed, res.Failure, res.Detail)
				}
				b := res.Checks.Bound
				if cat != CatCrash {
					if b.Status != BoundChecked || b.Span <= b.B0 {
						t.Errorf("seed %d: status %q, span %v, B0 %v", seed, b.Status, b.Span, b.B0)
					}
					continue
				}
				if s.now < p.lastRestartOf() || b.T0 < p.t0 {
					t.Errorf("seed %d: the run ends at %v, T0 %v, last restart %v", seed, s.now, b.T0, p.t0)
				}
				for i := range nodes {
					if k := newHeights(s.col.commits, i, b.T0); k < minNewHeights {
						t.Errorf("seed %d: node %d has %d new heights after T0, want %d", seed, i, k, minNewHeights)
					}
				}
			}
			if n < 3 {
				t.Fatalf("%d seeds", n)
			}
		})
	}
}

// MR-R1-04 (R-03, R-06): a run of a mix seed with the behavior far-future delivers
// the far-future prevotes (height at least FarFutureOffset) to each honest node.
func TestMR_R03_FarFutureVotesReachHonestNodes(t *testing.T) {
	const seed = 126 // category byzantine, behavior far-future
	if p := mixOf(seed); p.category != CatByzantine || !p.farFuture || p.behavior != "far-future" {
		t.Fatalf("seed %d: %s %q, want the behavior far-future", seed, p.category, p.behavior)
	}
	var far [nodes]int
	var honest [nodes]bool
	_, res := runSim(Config{Seed: seed, Scenario: ScenarioMix, TargetHeight: 10, onNew: func(s *sim) {
		honest = s.honest
		s.onDeliver = func(to, _ int, _ node.Peer, _ node.ConnID, frame []byte) {
			typ, body, err := types.DecodeFrame(frame)
			if err != nil || typ != types.FrameVote || !s.honest[to] {
				return
			}
			if m, err := types.DecodeVote(body); err == nil && m.Vote.Vote.Kind == types.KindPrevote &&
				m.Vote.Vote.Height >= byzantine.FarFutureOffset && m.Vote.Verify(chainID, s.vs) {
				far[to]++
			}
		}
	}}, nil)
	if res.Failure != "" {
		t.Fatalf("seed %d: %s: %s", seed, res.Failure, res.Detail)
	}
	for n := range nodes {
		// The run may end before the last send time, so each node needs one or more.
		if honest[n] && far[n] < 1 {
			t.Errorf("honest node %d got %d far-future prevotes, want 1 or more", n, far[n])
		}
	}
}

// lastRestartOf is the latest restart of the faults of the plan.
func (p *mixPlan) lastRestartOf() (t time.Duration) {
	for _, c := range p.faults.Crashes {
		t = max(t, c.RestartAt)
	}
	return t
}
