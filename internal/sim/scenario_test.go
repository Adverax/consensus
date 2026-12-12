package sim

// Tests of the named scenarios S-F1..S-F6 (task byzantine-nodes, slice 2): AC-01
// (a), (e), (f); AC-03; AC-04 (a); AC-05; AC-06 (a), (b); AC-07; AC-08; AC-11.
// "Test seeds" are fixedSeeds. Each named run is made two times with equal
// digests (NFR-03), once for all the tests of the package (namedRun).

import (
	"bytes"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/adverax/consensus/internal/byzantine"
	"github.com/adverax/consensus/internal/evidence"
	"github.com/adverax/consensus/internal/types"
)

// ---- the shared named runs

type namedRunT struct {
	once        sync.Once
	s           *sim
	res, second Result
}

var namedRuns sync.Map

// namedRun runs a named scenario with the target of cmd/sim (10) two times and
// returns the first run; the two runs must have equal digests (NFR-03).
func namedRun(t *testing.T, name string, seed uint64) (*sim, Result) {
	t.Helper()
	v, _ := namedRuns.LoadOrStore(fmt.Sprintf("%s/%d", name, seed), &namedRunT{})
	r := v.(*namedRunT)
	r.once.Do(func() {
		cfg := Config{Seed: seed, Scenario: name, TargetHeight: 10}
		r.s, r.res = runSim(cfg, nil)
		_, r.second = runSim(cfg, nil)
	})
	if r.res.Digest != r.second.Digest || r.res.Events != r.second.Events || r.res.Failure != r.second.Failure {
		t.Errorf("%s seed %d: two runs differ: %d events %q and %d events %q", name, seed, r.res.Events, r.res.Failure, r.second.Events, r.second.Failure)
	}
	return r.s, r.res
}

// eachSeed runs f on the shared run of each test seed, in parallel subtests. A
// run that does not pass stops the subtest.
func eachSeed(t *testing.T, name string, f func(t *testing.T, seed uint64, s *sim, res Result)) {
	t.Helper()
	t.Parallel()
	for _, seed := range fixedSeeds {
		t.Run(fmt.Sprint(seed), func(t *testing.T) {
			t.Parallel()
			s, res := namedRun(t, name, seed)
			if res.Failure != "" {
				t.Fatalf("%s seed %d: %s: %s", name, seed, res.Failure, res.Detail)
			}
			f(t, seed, s, res)
		})
	}
}

// honestEvidence is the Evidence of each honest node, all its instances.
func honestEvidence(s *sim) [nodes][]evidence.Evidence {
	var ev [nodes][]evidence.Evidence
	for _, in := range s.scn.insts {
		if s.honest[in.node] {
			ev[in.node] = append(ev[in.node], in.n.Evidence()...)
		}
	}
	return ev
}

// verifyViaJSON is the path of `consensusctl evidence verify`: JSON encode,
// evidence.Read, evidence.Verify with the chain ID and the set of the run.
func verifyViaJSON(t *testing.T, s *sim, e evidence.Evidence) evidence.Result {
	t.Helper()
	j, err := e.MarshalJSON()
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	got, err := evidence.Read(bytes.NewReader(j))
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	r, ce := evidence.Verify(got, chainID, s.vs)
	if ce != nil {
		t.Fatalf("verify: %v", ce)
	}
	return r
}

func byzOf(res Result) int { return res.NonHonest[0] }

// ---- AC-01

// AC-01 (a): each named scenario passes on each test seed; the result names the
// scenario; NonHonest is {b}, and empty for S-F5.
func TestSF_AC01a_NamedScenariosPass(t *testing.T) {
	for _, name := range Scenarios {
		t.Run(name, func(t *testing.T) {
			eachSeed(t, name, func(t *testing.T, seed uint64, s *sim, res Result) {
				if res.Scenario != name || res.Counts == nil {
					t.Errorf("result scenario %q, counts %v", res.Scenario, res.Counts)
				}
				p, _ := planOf(name, seed)
				switch {
				case name == ScenarioSF5 && len(res.NonHonest) != 0:
					t.Errorf("NonHonest %v, want none", res.NonHonest)
				case name != ScenarioSF5 && !slices.Equal(res.NonHonest, []int{p.b}):
					t.Errorf("NonHonest %v, want [%d]", res.NonHonest, p.b)
				}
				for i, h := range res.Heights {
					if s.honest[i] && h < p.target {
						t.Errorf("node %d at height %d, want %d", i, h, p.target)
					}
				}
			})
		})
	}
}

// AC-01 (a), A-01: b and c as a function of the seed.
func TestSF_AC01_PlanValues(t *testing.T) {
	t.Parallel()
	for seed := uint64(0); seed < 48; seed++ {
		for _, name := range []string{ScenarioSF1, ScenarioSF2, ScenarioSF3, ScenarioSF4} {
			if p, _ := planOf(name, seed); p.b != int(seed%4) || p.c != -1 || p.target != 10 {
				t.Errorf("%s seed %d: b %d c %d target %d", name, seed, p.b, p.c, p.target)
			}
		}
		p, _ := planOf(ScenarioSF6, seed)
		c := int(seed % 4)
		if p.c != c || p.b == c || p.b != (c+1+int(seed/4%3))%4 || p.target != 100 {
			t.Errorf("sf6 seed %d: b %d c %d target %d", seed, p.b, p.c, p.target)
		}
		cr := p.faults.Crashes[0]
		wantType := CrashProcess
		if seed/3%2 == 1 {
			wantType = CrashPower
		}
		if cr.Node != c || cr.At != 300*ms || cr.RestartAt != 3*time.Second || cr.Type != wantType || p.faults.TimeLimit != 60*time.Second {
			t.Errorf("sf6 seed %d: crash %+v", seed, cr)
		}
		if p.byz.cfg.SyncKind != byzantine.SyncKind(seed%3) {
			t.Errorf("sf6 seed %d: answer kind %d", seed, p.byz.cfg.SyncKind)
		}
		p5, _ := planOf(ScenarioSF5, seed)
		f := p5.faults
		if p5.b != -1 || len(p5.nonHonest) != 0 || !f.HasGST || f.GST != 5*time.Second || f.Delta != 20*ms || len(f.Partitions) != 1 ||
			f.Partitions[0].Start != 200*ms || f.Partitions[0].End != 5*time.Second || f.TimeLimit != 60*time.Second {
			t.Errorf("sf5 seed %d: %+v", seed, f)
		}
	}
	if _, ok := planOf("nosuch", 1); ok {
		t.Error("an unknown name has a plan")
	}
}

// AC-01 (f): a caller Faults or NonHonest that is not zero is refused as usage
// before the first event; with TargetHeight 3 the run target is the scenario target.
func TestSF_AC01f_CallerFields(t *testing.T) {
	t.Parallel()
	for _, name := range Scenarios {
		for _, cfg := range []Config{
			{Seed: 1, Scenario: name, TargetHeight: 3, Faults: Faults{TimeLimit: time.Second}},
			{Seed: 1, Scenario: name, TargetHeight: 3, Faults: Faults{PreLoss: 0.1}},
			{Seed: 1, Scenario: name, TargetHeight: 3, NonHonest: []int{0}},
			{Seed: 1, Scenario: name, TargetHeight: 3, byz: &byzSpec{}},
		} {
			res := Run(cfg)
			if res.Failure != "usage" || res.Events != 0 || res.Counts != nil {
				t.Errorf("%s %+v: result %q, events %d", name, cfg.Faults, res.Failure, res.Events)
			}
		}
	}
	if res := Run(Config{Seed: 1, Scenario: "nosuch", TargetHeight: 3}); res.Failure != "usage" {
		t.Errorf("unknown scenario: %q", res.Failure)
	}
	// The scenario target wins over a smaller caller target.
	for _, name := range []string{ScenarioSF3, ScenarioSF5} {
		res := Run(Config{Seed: 2, Scenario: name, TargetHeight: 3})
		if res.Failure != "" {
			t.Fatalf("%s: %s %s", name, res.Failure, res.Detail)
		}
		for i, h := range res.Heights {
			if (name == ScenarioSF5 || i != byzOf(res)) && h < 10 {
				t.Errorf("%s: node %d at height %d, want the scenario target 10", name, i, h)
			}
		}
	}
	// A larger caller target wins over the scenario target.
	if res := Run(Config{Seed: 2, Scenario: ScenarioSF5, TargetHeight: 14}); res.Failure != "" || slices.Min(res.Heights) < 14 {
		t.Errorf("target 14: %q %v", res.Failure, res.Heights)
	}
}

// The hook of an actor for a run that is not a named scenario (slice 3 uses it):
// one silent validator on the happy scenario.
func TestSF_ActorSeedOnHappy(t *testing.T) {
	t.Parallel()
	cfg := Config{Seed: 4, Scenario: ScenarioHappy, TargetHeight: 5, NonHonest: []int{3}, Faults: Faults{TimeLimit: 30 * time.Second},
		byz: &byzSpec{node: 3, cfg: byzantine.Config{Behaviors: byzantine.Silent}}}
	s, res := runSim(cfg, nil)
	if res.Failure != "" || res.Counts == nil || s.scn.actor == nil {
		t.Fatalf("result %q %s", res.Failure, res.Detail)
	}
	if c := res.Counts.Actor; totalFrames(c.Sent) != 0 || totalFrames(c.Dropped) == 0 {
		t.Errorf("counts %+v", c)
	}
}

// ---- AC-03 (S-F1)

func TestSF_AC03_EquivocatingProposer(t *testing.T) {
	eachSeed(t, ScenarioSF1, func(t *testing.T, seed uint64, s *sim, res Result) {
		b := byzOf(res)
		alts := s.scn.actor.Alterations()
		if len(alts) == 0 || len(res.Counts.Alterations) != len(alts) {
			t.Fatalf("no second block made: %d alterations", len(alts))
		}
		// (b) two block hashes of one round of b, each with an honest prevote.
		voted := map[[3]any]bool{}
		for _, m := range s.col.msgs {
			if m.kind == types.KindPrevote && s.honest[m.validator] && m.val.Present {
				voted[[3]any{m.h, m.r, m.val.Hash}] = true
			}
		}
		both := 0
		for _, a := range alts {
			if voted[[3]any{a.Height, a.Round, a.Original}] && voted[[3]any{a.Height, a.Round, a.Hash}] && a.Original != a.Hash {
				both++
			}
		}
		if both == 0 {
			t.Errorf("no round of b where both blocks get an honest prevote (%d second blocks)", len(alts))
		}
		// (c), (d): the node that receives both proposals has proposal Evidence for b.
		x := int(s.scn.actor.X())
		ev := honestEvidence(s)
		n := 0
		for _, e := range ev[x] {
			if e.Kind == types.KindProposal && int(e.Validator) == b {
				n++
				if r := verifyViaJSON(t, s, e); int(r.Validator) != b || r.Kind != types.KindProposal {
					t.Errorf("verified Evidence %+v", r)
				}
			}
		}
		if n == 0 {
			t.Errorf("node %d receives both proposals and has no proposal Evidence for %d (%d Evidence)", x, b, len(ev[x]))
		}
		// (e) no Evidence of an honest node names an honest validator.
		for node, list := range ev {
			for _, e := range list {
				if int(e.Validator) != b {
					t.Errorf("node %d has Evidence for validator %d, who is honest", node, e.Validator)
				}
			}
		}
	})
}

// ---- AC-04 (a) (S-F2)

func TestSF_AC04a_DoubleVote(t *testing.T) {
	eachSeed(t, ScenarioSF2, func(t *testing.T, seed uint64, s *sim, res Result) {
		b := byzOf(res)
		ev := honestEvidence(s)
		holders := 0
		for node, list := range ev {
			if len(list) > 0 {
				holders++
			}
			for _, e := range list {
				if int(e.Validator) != b {
					t.Errorf("node %d has Evidence for validator %d, who is honest", node, e.Validator)
				}
				if r := verifyViaJSON(t, s, e); int(r.Validator) != b {
					t.Errorf("verified Evidence names %d", r.Validator)
				}
				// The two values of the pair are two different block hashes (A-03).
				va, err1 := types.DecodeSignBytes(e.A.SignBytes)
				vb, err2 := types.DecodeSignBytes(e.B.SignBytes)
				if err1 != nil || err2 != nil || va.Vote == nil || vb.Vote == nil || !va.Vote.Value.Present || !vb.Vote.Value.Present ||
					va.Vote.Value.Hash == vb.Vote.Value.Hash {
					t.Errorf("node %d: Evidence values %+v %+v are not two different block hashes", node, va.Vote, vb.Vote)
				}
			}
		}
		if holders == 0 {
			t.Error("no honest node has Evidence")
		}
		t.Logf("seed %d: %d honest nodes with Evidence, counts %+v", seed, holders, res.Counts.Evidence)
	})
}

// ---- AC-05 (S-F3)

func TestSF_AC05_Silent(t *testing.T) {
	eachSeed(t, ScenarioSF3, func(t *testing.T, seed uint64, s *sim, res Result) {
		a := res.Counts.Actor
		if totalFrames(a.Sent) != 0 || a.Answered != 0 || a.Forged != 0 || totalFrames(a.Dropped) == 0 {
			t.Errorf("actor counts %+v: want no frame sent, no answer, some frames dropped", a)
		}
		if n := res.Counts.SentByB; n != 0 {
			t.Errorf("%d frames of b in the send records of the sim, want 0", n)
		}
		for i, h := range res.Heights {
			if s.honest[i] && h < 10 {
				t.Errorf("node %d at height %d", i, h)
			}
		}
		b := res.Checks.Bound
		if b.Status == "" {
			t.Error("no time bound status")
		}
		t.Logf("seed %d: bound %s ratio %.3f T0 %v", seed, b.Status, b.Ratio, b.T0)
	})
}

// ---- AC-06 (S-F4)

func TestSF_AC06a_BadSignatures(t *testing.T) {
	eachSeed(t, ScenarioSF4, func(t *testing.T, seed uint64, s *sim, res Result) {
		c := res.Counts
		for i := range s.honest {
			if !s.honest[i] {
				continue
			}
			if c.BadDelivered[i] < 1 || c.Invalid[i].Proposal+c.Invalid[i].Vote != c.BadDelivered[i] {
				t.Errorf("node %d: %d invalid_message events (check) for %d bad frames", i, c.Invalid[i].Proposal+c.Invalid[i].Vote, c.BadDelivered[i])
			}
			if c.Invalid[i].Other != 0 {
				t.Errorf("node %d: %d invalid_message events of another reason", i, c.Invalid[i].Other)
			}
		}
		if n := c.evidenceN(-1, 0, -1); n != 0 {
			t.Errorf("%d Evidence on honest nodes", n)
		}
	})
}

// action is one honest record of a run (a send, a timer, a schedule or a commit) with its virtual time.
type action struct {
	at   time.Duration
	kind byte
	node int
	data string
}

// runActions runs cfg and returns the honest action records. replace: each bad
// frame of b (a proposal or vote with an invalid signature) is replaced at its
// send by a frame with a valid header of the same type and length whose body does
// not decode; the number of replacements is returned.
func runActions(t *testing.T, cfg Config, replace bool) (Result, []action, int) {
	t.Helper()
	var s *sim
	var acts []action
	replaced := 0
	cfg.onNew = func(x *sim) {
		s = x
		if !replace {
			return
		}
		x.mutate = func(from, to int, frame []byte) []byte {
			if from != x.scn.plan.b || !x.honest[to] {
				return frame
			}
			typ, body, err := types.DecodeFrame(frame)
			if err != nil {
				return frame
			}
			bad := false
			switch typ {
			case types.FrameProposal:
				m, err := types.DecodeProposal(body)
				bad = err == nil && !m.Proposal.Verify(chainID, x.vs)
			case types.FrameVote:
				m, err := types.DecodeVote(body)
				bad = err == nil && !m.Vote.Verify(chainID, x.vs)
			}
			if !bad {
				return frame
			}
			f := slices.Clone(frame)
			for i := 5; i < len(f); i++ {
				f[i] = 0xFF
			}
			if t2, b2, err := types.DecodeFrame(f); err != nil || t2 != typ || len(f) != len(frame) {
				t.Errorf("replacement frame: header invalid: %v", err)
			} else if _, e1 := types.DecodeProposal(b2); typ == types.FrameProposal && e1 == nil {
				t.Error("replacement proposal decodes")
			} else if _, e2 := types.DecodeVote(b2); typ == types.FrameVote && e2 == nil {
				t.Error("replacement vote decodes")
			}
			replaced++
			return f
		}
	}
	_, res := runSim(cfg, func(kind byte, n int, data []byte) {
		switch kind {
		case recSendPropose, recSendVote, recSendOther, recSchedule, recDecide, recTimerFire:
			if s.honest[n] {
				acts = append(acts, action{s.now, kind, n, string(data)})
			}
		}
	})
	return res, acts, replaced
}

// AC-06 (b): the S-F4 run and the run with each bad frame replaced one for one by
// an undecodable frame of the same type and length give the same honest action
// records.
func TestSF_AC06b_DifferentialUndecodable(t *testing.T) {
	t.Parallel()
	for _, seed := range fixedSeeds {
		t.Run(fmt.Sprint(seed), func(t *testing.T) {
			t.Parallel()
			cfg := Config{Seed: seed, Scenario: ScenarioSF4, TargetHeight: 10}
			resA, a, _ := runActions(t, cfg, false)
			resB, b, replaced := runActions(t, cfg, true)
			if resA.Failure != "" {
				t.Fatalf("S-F4: %s %s", resA.Failure, resA.Detail)
			}
			if replaced == 0 {
				t.Fatal("no bad frame was replaced")
			}
			// The replaced run logs the frames as undecodable bodies, not as failed checks.
			if resB.Counts != nil {
				bad, other, delivered := 0, 0, 0
				for i := range resB.Counts.Invalid {
					bad += resB.Counts.Invalid[i].Proposal + resB.Counts.Invalid[i].Vote
					other += resB.Counts.Invalid[i].Other
					delivered += resA.Counts.BadDelivered[i]
				}
				// A replacement sent just before the end of the run is not delivered.
				if bad != 0 || other != delivered || other > replaced {
					t.Errorf("replaced run: %d check events, %d body events, %d bad frames delivered in S-F4, %d replacements", bad, other, delivered, replaced)
				}
			}
			if len(a) != len(b) {
				t.Fatalf("%d honest records and %d honest records with replaced frames", len(a), len(b))
			}
			for i := range a {
				if a[i] != b[i] {
					t.Fatalf("record %d differs: %+v and %+v", i, a[i], b[i])
				}
			}
			if len(a) == 0 {
				t.Error("no honest records")
			}
		})
	}
}

// ---- AC-07 (S-F5)

func TestSF_AC07_Partition(t *testing.T) {
	eachSeed(t, ScenarioSF5, func(t *testing.T, seed uint64, s *sim, res Result) {
		f := res.Counts.F5
		if f.Hs < 1 || f.Top > f.Hs+1 {
			t.Errorf("Hs %d, highest commit in the partition %d", f.Hs, f.Top)
		}
		for i := range s.honest {
			if f.AfterGST[i] < 1 || res.Heights[i] < 10 {
				t.Errorf("node %d: %d commits after GST, height %d", i, f.AfterGST[i], res.Heights[i])
			}
		}
		b := res.Checks.Bound
		if b.Status == "" || b.T0 != 5*time.Second || f.Start != 200*ms || f.GST != 5*time.Second {
			t.Errorf("bound %+v, F5 %+v", b, f)
		}
		t.Logf("seed %d: Hs %d top %d bound %s ratio %.3f", seed, f.Hs, f.Top, b.Status, b.Ratio)
	})
}

// scnTweakRun runs a named scenario with the seam on the check input.
func scnTweakRun(name string, seed uint64, tw func(*scnInput)) Result {
	_, res := runSim(Config{Seed: seed, Scenario: name, TargetHeight: 10, onNew: func(s *sim) { s.scnTweak = tw }}, nil)
	return res
}

// AC-07 (e): an input seam moves the time of one honest commit above Hs + 1 into
// [S, GST): the run fails with the A-02 name.
func TestSF_AC07e_NonVacuity(t *testing.T) {
	t.Parallel()
	for _, seed := range fixedSeeds[:3] {
		moved := false
		res := scnTweakRun(ScenarioSF5, seed, func(in *scnInput) {
			f := in.c.F5
			for i, r := range in.commits {
				if in.honest[r.node] && r.b.Header.Height > f.Hs+1 && r.at >= f.GST {
					in.commits[i].at = f.Start + ms
					moved = true
					return
				}
			}
		})
		if !moved {
			t.Fatalf("seed %d: no commit to move", seed)
		}
		wantRun(t, res, InvScenario, ScenarioSF5, "above Hs+1")
	}
}

// ---- AC-08 (S-F6)

func TestSF_AC08_CrashRestart(t *testing.T) {
	eachSeed(t, ScenarioSF6, func(t *testing.T, seed uint64, s *sim, res Result) {
		p, _ := planOf(ScenarioSF6, seed)
		c, b, f := p.c, p.b, res.Counts.F6
		if c == b || res.Counts.Crashed != c || res.Counts.Byz != b {
			t.Fatalf("c %d b %d counts %d %d", c, b, res.Counts.Crashed, res.Counts.Byz)
		}
		// (b)
		for i := range s.honest {
			if s.honest[i] && i != c && f.OthersAtC[i] < f.HeightAtC+2 {
				t.Errorf("node %d at height %d at the restart of c (height %d)", i, f.OthersAtC[i], f.HeightAtC)
			}
		}
		if f.SyncCommits() < 1 || f.SyncFrom(b) != 0 || res.Counts.SyncBySource[c][b] != 0 {
			t.Errorf("c: %d sync commits from %v, %d from b", f.SyncCommits(), f.SyncCommitSrc, f.SyncFrom(b))
		}
		// (c)
		if f.SentBefore == 0 || f.SentAfter == 0 {
			t.Errorf("c sent %d signed messages before its crash and %d after its restart", f.SentBefore, f.SentAfter)
		}
		// (d)
		if f.FirstSyncPeer != b || !f.FirstRequestOK || f.RequestsToB == 0 {
			t.Errorf("first sync peer %d (b %d), first request ok %v, %d requests to b", f.FirstSyncPeer, b, f.FirstRequestOK, f.RequestsToB)
		}
		if r := f.Requests[0]; r.To != b || r.Height > r.PeerHeight {
			t.Errorf("first request %+v", r)
		}
		switch byzantine.SyncKind(seed % 3) {
		case byzantine.SyncNoAnswer:
			if res.Counts.Actor.Answered != 0 || f.Rejected[b] != 0 {
				t.Errorf("kind 2: %d answers, %d rejections", res.Counts.Actor.Answered, f.Rejected[b])
			}
			// b does not answer: the next request goes to another peer, not before
			// the request timeout has passed.
			if len(f.Requests) < 2 {
				t.Fatalf("kind 2: %d requests of c, want 2 or more", len(f.Requests))
			}
			if r0, r1 := f.Requests[0], f.Requests[1]; r0.To != b || r1.To == b || r1.At < r0.At+syncReqTimeout {
				t.Errorf("kind 2: request 0 %+v, request 1 %+v: want the first to b and the next to another peer at or after %v", r0, r1, r0.At+syncReqTimeout)
			}
		default:
			if res.Counts.Actor.Forged == 0 || f.Rejected[b] == 0 {
				t.Errorf("kind %d: %d forged answers, %d rejections", seed%3, res.Counts.Actor.Forged, f.Rejected[b])
			}
		}
		t.Logf("seed %d: c %d b %d kind %d crash %v sync commits %d forged %d rejected %d bound %s", seed, c, b, seed%3, f.CrashType,
			f.SyncCommits(), res.Counts.Actor.Forged, f.Rejected[b], res.Checks.Bound.Status)
	})
}

// AC-08 (d), (e): over the first five test seeds each answer kind and each crash type occurs.
func TestSF_AC08_KindsAndCrashTypes(t *testing.T) {
	t.Parallel()
	kinds, crashes := map[byzantine.SyncKind]bool{}, map[CrashType]bool{}
	for _, seed := range fixedSeeds[:5] {
		_, res := namedRun(t, ScenarioSF6, seed)
		kinds[res.Counts.F6.AnswerKind] = true
		crashes[res.Counts.F6.CrashType] = true
	}
	if len(kinds) != 3 || len(crashes) != 2 {
		t.Errorf("answer kinds %v, crash types %v", kinds, crashes)
	}
}

// ---- AC-11

// AC-11 (a): an input seam that removes the expected result fails the run with
// the A-02 name and a detail that names the scenario and the missing result.
func TestSF_AC11a_MissingResult(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		seed uint64
		tw   func(*scnInput)
		want string
	}{
		{ScenarioSF1, 1, func(in *scnInput) {
			var keep []EvidenceCount
			for _, e := range in.c.Evidence {
				if e.Node != in.c.X || e.Kind != types.KindProposal {
					keep = append(keep, e)
				}
			}
			in.c.Evidence = keep
		}, "no proposal Evidence"},
		{ScenarioSF2, 1, func(in *scnInput) { in.c.Evidence, in.ev = nil, [nodes][]evidence.Evidence{} }, "no honest node has Evidence"},
		{ScenarioSF3, 1, func(in *scnInput) { in.c.Actor.Sent[types.FrameVote]++ }, "sent"},
		{ScenarioSF3, 1, func(in *scnInput) { in.c.SentByB++ }, "reached the network"},
		{ScenarioSF4, 1, func(in *scnInput) {
			for i := range in.honest {
				if in.honest[i] {
					in.c.Invalid[i].Vote-- // one bad frame was accepted: no invalid_message event
					return
				}
			}
		}, "invalid_message events"},
		{ScenarioSF5, 1, func(in *scnInput) {
			in.commits = slices.DeleteFunc(slices.Clone(in.commits), func(r commitRec) bool { return r.at < sf5Start })
		}, "before the partition"},
		{ScenarioSF6, 1, func(in *scnInput) {
			in.commits = slices.DeleteFunc(slices.Clone(in.commits), func(r commitRec) bool { return r.sync && r.node == in.c.Crashed })
		}, "no height by block sync"},
		{ScenarioSF6, 1, func(in *scnInput) {
			in.commits = slices.Clone(in.commits)
			for i, r := range in.commits {
				if r.sync && r.node == in.c.Crashed {
					in.commits[i].peer = in.c.Byz
				}
			}
		}, "who is not honest"},
	}
	for i, c := range cases {
		t.Run(fmt.Sprintf("%d-%s", i, c.name), func(t *testing.T) {
			t.Parallel()
			res := scnTweakRun(c.name, c.seed, c.tw)
			wantRun(t, res, InvScenario, c.name, "expected result missing", c.want)
		})
	}
}

// AC-11 (b): a safety failure and a missing expected result give the safety name.
func TestSF_AC11b_SafetyBeforeScenario(t *testing.T) {
	t.Parallel()
	const seed = 3 // b = 3: nodes 0 and 1 are honest
	a, b := newSynth(seed, chainSpec{n: 1}), newSynth(seed, chainSpec{n: 1, edit: altBlock(1)})
	cfg := Config{Seed: seed, Scenario: ScenarioSF2, TargetHeight: 10, onNew: func(s *sim) {
		s.scnTweak = func(in *scnInput) { in.c.Evidence, in.ev = nil, [nodes][]evidence.Evidence{} }
		s.tweak = func(in *oracleInput) {
			in.commits = append(in.commits, commitRec{node: 0, b: a.blocks[0], c: a.commits[0]}, commitRec{node: 1, b: b.blocks[0], c: b.commits[0]})
		}
	}}
	_, res := runSim(cfg, nil)
	wantRun(t, res, InvAgreement, "height 1")
	// The same run without the safety fault has the missing result.
	cfg.onNew = func(s *sim) {
		s.scnTweak = func(in *scnInput) { in.c.Evidence, in.ev = nil, [nodes][]evidence.Evidence{} }
	}
	_, res = runSim(cfg, nil)
	wantRun(t, res, InvScenario)
}

// AC-11 (c): the counts of A-05 are above zero for each check that A-05 names, for
// one seed of each scenario.
func TestSF_AC11c_Counts(t *testing.T) {
	t.Parallel()
	pos := func(t *testing.T, what string, n int) {
		t.Helper()
		if n <= 0 {
			t.Errorf("count %s is %d", what, n)
		}
	}
	t.Run("sf1", func(t *testing.T) {
		_, res := namedRun(t, ScenarioSF1, 1)
		c := res.Counts
		pos(t, "actor proposals changed", int(c.Actor.Changed[types.FrameProposal]))
		pos(t, "alterations", len(c.Alterations))
		pos(t, "Evidence", c.evidenceN(-1, types.KindProposal, c.Byz))
	})
	t.Run("sf2", func(t *testing.T) {
		_, res := namedRun(t, ScenarioSF2, 1)
		c := res.Counts
		pos(t, "actor votes changed", int(c.Actor.Changed[types.FrameVote]))
		pos(t, "Evidence", c.evidenceN(-1, 0, c.Byz))
	})
	t.Run("sf3", func(t *testing.T) {
		_, res := namedRun(t, ScenarioSF3, 1)
		pos(t, "actor frames dropped", int(totalFrames(res.Counts.Actor.Dropped)))
	})
	t.Run("sf4", func(t *testing.T) {
		_, res := namedRun(t, ScenarioSF4, 1)
		c := res.Counts
		pos(t, "actor frames changed", int(totalFrames(c.Actor.Changed)))
		pos(t, "actor frames added", int(totalFrames(c.Actor.Added)))
		for i := range c.Invalid {
			if i != c.Byz {
				pos(t, fmt.Sprintf("invalid_message of node %d", i), c.Invalid[i].Proposal+c.Invalid[i].Vote)
			}
		}
	})
	t.Run("sf5", func(t *testing.T) {
		_, res := namedRun(t, ScenarioSF5, 1)
		pos(t, "Hs", int(res.Counts.F5.Hs))
	})
	t.Run("sf6", func(t *testing.T) {
		_, res := namedRun(t, ScenarioSF6, 1)
		c := res.Counts
		f := c.F6
		pos(t, "sync commits of c", f.SyncCommits())
		honestSrc := 0
		for p, n := range c.SyncBySource[c.Crashed] {
			if p != c.Byz {
				honestSrc += n
			}
		}
		pos(t, "sync commits by source", honestSrc)
		pos(t, "signed messages of c before the crash", f.SentBefore)
		pos(t, "signed messages of c after the restart", f.SentAfter)
		pos(t, "requests to b", f.RequestsToB)
		pos(t, "answers or forged answers of b", int(c.Actor.Answered))
		if f.FirstSyncPeer < 0 || len(f.Requests) == 0 {
			t.Errorf("first sync peer %d, %d requests", f.FirstSyncPeer, len(f.Requests))
		}
		if strings.TrimSpace(res.Scenario) == "" {
			t.Error("no scenario name")
		}
	})
}
