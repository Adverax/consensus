package sim

import (
	"fmt"
	"os"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/adverax/consensus/internal/node"
	"github.com/adverax/consensus/internal/types"
	"github.com/adverax/consensus/internal/wal"
)

// Tests of wal-signguard phase 3: the sim on the sim disk (R-06, A-04).

type wsCfg struct {
	name   string
	target types.Height
	f      Faults
}

// wsCrashFree is the set of AC-10 (b): the happy path and the existing loss and
// partition configurations of the package, with no crash.
func wsCrashFree() []wsCfg {
	loss := unitFaults()
	loss.PreLoss, loss.PostLoss, loss.TimeLimit = 0.1, 0.05, 10*time.Second
	part := Faults{HasGST: true, GST: time.Second, Delta: 20 * ms, TimeLimit: 5 * time.Second,
		Partitions: []Partition{{Groups: halves, Start: 0, End: time.Second}}}
	af := allFaults()
	af.Crashes = nil
	return []wsCfg{
		{"happy", 10, Faults{}},
		{"loss", 10, loss},
		{"partition", 3, part},
		{"lockprops", 6, lpSimFaults()},
		{"allfaults-nocrash", 10, af},
	}
}

// TestWS_AC10_CrashFreeDigestsEqualBase (C-06): for each configuration with no
// crash, the digest, the event count and the result equal the values in the
// golden file. The file was first made at the base e9faf55 (a detached
// worktree), never with this code. A later task that changes a digest on
// purpose must write the file again and say why.
//
// Task block-sync (C-04 (b)) wrote the file again at its candidate; the base is
// now f28541a (the tcp-transport candidate, main fad2015). Why: the node now
// schedules SyncDelay timers (a SyncDelay schedule record and, if it fires, a
// timer-fire record), sends BlockRequest frames, and the sim has Reply, so the
// sync frames and timer events change the event digests (C8). Rule that the
// change followed: each row has the base result, or changes from liveness to
// pass; no row got a new failure. In 13 of the 50 rows the base result was
// liveness and the candidate passes (the node catches up by sync).
func TestWS_AC10_CrashFreeDigestsEqualBase(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile("testdata/ws_base_digests.txt")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{}
	for _, l := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		f := strings.SplitN(l, " ", 4) // DIGEST name seed rest
		want[f[1]+" "+f[2]] = f[3]
	}
	n := 0
	for _, c := range wsCrashFree() {
		for _, seed := range fixedSeeds {
			res := Run(Config{Seed: seed, Scenario: ScenarioHappy, TargetHeight: c.target, Faults: c.f})
			got := fmt.Sprintf("%x %d %q", res.Digest, res.Events, res.Failure)
			key := c.name + " " + strconv.FormatUint(seed, 10)
			if want[key] != got {
				t.Errorf("%s: candidate %s, base %s", key, got, want[key])
			}
			n++
		}
	}
	if n != len(want) {
		t.Errorf("%d runs, %d base lines", n, len(want))
	}
}

// TestWS_AC10_CrashRunsDeterministic (NFR-03): two runs of one seed with crashes
// of both types on the sim disk give the same digest and the same event count.
func TestWS_AC10_CrashRunsDeterministic(t *testing.T) {
	t.Parallel()
	for _, seed := range fixedSeeds {
		cfg := Config{Seed: seed, Scenario: ScenarioHappy, TargetHeight: 10, Faults: allFaults()}
		a, b := Run(cfg), Run(cfg)
		if a.Digest != b.Digest || a.Events != b.Events || !reflect.DeepEqual(a, b) {
			t.Errorf("seed %d: two runs differ: %+v vs %+v", seed, a, b)
		}
	}
}

// wsInstance is one node instance: the objects that a build made.
type wsInstance struct {
	n  *node.Node
	w  *wal.FileWAL
	st *wal.FileBlocks
}

type wsRestart struct {
	node   int
	logLen int          // length of the disk log when the restart event ran
	b      types.Height // the blocks on the disk at the restart
	seg    bool         // segment B+1 is on the disk at the restart
}

// wsRun is a run with the AC-09 hooks.
type wsRun struct {
	s        *sim
	res      Result
	signs    map[[4]uint64]string // node, H, R, kind -> sign bytes
	conflict []string
	insts    [nodes][]wsInstance
	restarts []wsRestart
}

func wsRunHooked(t *testing.T, seed uint64, f Faults) *wsRun {
	t.Helper()
	r := &wsRun{signs: map[[4]uint64]string{}}
	cfg := Config{Seed: seed, Scenario: ScenarioHappy, TargetHeight: 10, Faults: f}
	cfg.onNew = func(s *sim) {
		s.onBuild = func(i int, n *node.Node, w *wal.FileWAL, st *wal.FileBlocks) {
			r.insts[i] = append(r.insts[i], wsInstance{n, w, st})
		}
		s.onFrame = func(i int, frame []byte) {
			typ, body, err := types.DecodeFrame(frame)
			if err != nil {
				return
			}
			var sb []byte
			var key [4]uint64
			switch typ {
			case types.FrameProposal:
				m, err := types.DecodeProposal(body)
				if err != nil {
					return
				}
				p := m.Proposal.Proposal
				if int(p.Validator) != i { // a relayed message of another validator
					return
				}
				sb, _ = p.SignBytes(chainID)
				key = [4]uint64{uint64(i), uint64(p.Height), uint64(p.Round), uint64(types.KindProposal)}
			case types.FrameVote:
				m, err := types.DecodeVote(body)
				if err != nil {
					return
				}
				v := m.Vote.Vote
				if int(v.Validator) != i { // a relayed vote of another validator
					return
				}
				sb, _ = v.SignBytes(chainID)
				key = [4]uint64{uint64(i), uint64(v.Height), uint64(v.Round), uint64(v.Kind)}
			default:
				return
			}
			if prev, ok := r.signs[key]; ok && prev != string(sb) {
				r.conflict = append(r.conflict, fmt.Sprintf("node %d (H,R,kind) %v: two different sign bytes", i, key[1:]))
			}
			r.signs[key] = string(sb)
		}
		s.onRestart = func(i int, d *Disk) {
			c := d.Clone() // the clone: the read does not enter the log of the disk
			blocks, _ := c.ReadDir("blocks")
			segs, _ := c.ReadDir("wal")
			var b types.Height
			for slices.Contains(blocks, strconv.FormatUint(uint64(b+1), 10)+".blk") {
				b++
			}
			r.restarts = append(r.restarts, wsRestart{node: i, logLen: len(d.Log()), b: b,
				seg: slices.Contains(segs, strconv.FormatUint(uint64(b+1), 10)+".wal")})
		}
		r.s = s
	}
	s, res := runSim(cfg, nil)
	r.s, r.res = s, res
	return r
}

func wsPower(f Faults) Faults {
	f.Crashes = slices.Clone(f.Crashes)
	for i := range f.Crashes {
		f.Crashes[i].Type = CrashPower
	}
	return f
}

func wsProcess(f Faults) Faults {
	f.Crashes = slices.Clone(f.Crashes)
	for i := range f.Crashes {
		f.Crashes[i].Type = CrashProcess
	}
	return f
}

// TestWS_AC09_NoEquivocationAcrossRestarts (R-06, R-07, S-F6, RISK-29): sim runs
// with a crash and a restart of nodes 2 and 3 on the sim disk, with mixed crash
// types, with both of type PL and with both of type PC.
func TestWS_AC09_NoEquivocationAcrossRestarts(t *testing.T) {
	t.Parallel()
	seeds := slices.Clone(fixedSeeds)
	for s := uint64(100); s <= 111; s++ {
		seeds = append(seeds, s)
	}
	variants := []struct {
		name string
		f    Faults
	}{{"mixed", allFaults()}, {"all-PL", wsPower(allFaults())}, {"all-PC", wsProcess(allFaults())}}
	for _, v := range variants {
		t.Run(v.name, func(t *testing.T) {
			t.Parallel()
			wsAC09Variant(t, v.name, v.f, seeds)
		})
	}
}

// wsFailureAllowed is the rule of AC-09 for Result.Failure (byzantine-nodes
// R-12, AC-12 (a)): the empty failure and `liveness` (logged by logLiveness)
// pass; each other failure name fails the test.
func wsFailureAllowed(failure string) bool {
	return failure == "" || failure == InvLiveness
}

// TestWS_AC12a_FailureRule shows the rule of wsFailureAllowed: it refuses each
// failure name other than "" and liveness.
func TestWS_AC12a_FailureRule(t *testing.T) {
	t.Parallel()
	for _, f := range []string{"", InvLiveness} {
		if !wsFailureAllowed(f) {
			t.Errorf("failure %q refused", f)
		}
	}
	for _, f := range []string{InvAgreement, InvIntegrity, InvValidity, InvEquivocation, InvNodeAlive, "usage", "internal", "scenario", "nosuch"} {
		if wsFailureAllowed(f) {
			t.Errorf("failure %q accepted", f)
		}
	}
}

// TestWS_AC12b_RestartAfterEnd (R-12, AC-12 (b), INV-R2-04): node 1 crashes at
// 300 ms and its restart time (20 s) is after the end of the run (the time limit
// is 10 s). The node is down at the end, so it is not in the checked set, and
// T0 is the crash time, not the restart time.
func TestWS_AC12b_RestartAfterEnd(t *testing.T) {
	t.Parallel()
	f := Faults{TimeLimit: 10 * time.Second,
		Crashes: []Crash{{Node: 1, At: 300 * ms, Type: CrashProcess, RestartAt: 20 * time.Second}}}
	for _, seed := range fixedSeeds[:3] {
		_, res := runSim(Config{Seed: seed, Scenario: ScenarioHappy, TargetHeight: 1000, Faults: f}, nil)
		logLiveness(t, fmt.Sprintf("seed %d", seed), res)
		if res.Failure != InvLiveness {
			t.Errorf("seed %d: failure %q (%s), want %q", seed, res.Failure, res.Detail, InvLiveness)
		}
		b := res.Checks.Bound
		if !slices.Equal(b.Checked, []int{0, 2, 3}) {
			t.Errorf("seed %d: checked set %v, want [0 2 3]", seed, b.Checked)
		}
		if b.T0 != 300*ms {
			t.Errorf("seed %d: T0 %v, want 300ms", seed, b.T0)
		}
	}
}

func wsAC09Variant(t *testing.T, vname string, f Faults, seeds []uint64) {
	var withSeg, restartsSeen int
	{
		for _, seed := range seeds {
			v := struct {
				name string
				f    Faults
			}{vname, f}
			r := wsRunHooked(t, seed, v.f)
			name := fmt.Sprintf("%s seed %d", v.name, seed)
			logLiveness(t, name, r.res)
			if !wsFailureAllowed(r.res.Failure) {
				t.Errorf("%s: failure %s: %s", name, r.res.Failure, r.res.Detail)
			}
			for _, c := range r.conflict {
				t.Errorf("%s: %s", name, c)
			}
			agree(t, r.s)
			if len(r.restarts) != 2 {
				t.Errorf("%s: %d restarts, want 2", name, len(r.restarts))
			}
			restartsSeen += len(r.restarts)
			log := func(i int) []OpRecord { return r.s.disks[i].Log() }
			for k, rs := range r.restarts {
				end := len(log(rs.node))
				for _, later := range r.restarts[k+1:] {
					if later.node == rs.node {
						end = later.logLen
						break
					}
				}
				if !rs.seg {
					continue
				}
				withSeg++
				want := fmt.Sprintf("wal/%d.wal", rs.b+1)
				found := false
				for _, op := range log(rs.node)[rs.logLen:end] {
					found = found || (op.Op == OpReadFile && op.Path == want && !op.Failed)
				}
				if !found {
					t.Errorf("%s: node %d: no ReadFile of %s after the restart", name, rs.node, want)
				}
			}
			// G15: each restart makes new WAL, store and node objects.
			for i := range r.insts {
				for a := range r.insts[i] {
					for b := a + 1; b < len(r.insts[i]); b++ {
						x, y := r.insts[i][a], r.insts[i][b]
						if x.n == y.n || x.w == y.w || x.st == y.st {
							t.Errorf("%s: node %d: instance %d keeps an object of instance %d", name, i, b, a)
						}
					}
				}
			}
			if len(r.insts[2]) != 2 || len(r.insts[3]) != 2 || len(r.insts[0]) != 1 {
				t.Errorf("%s: instances %d %d %d %d, want 1 1 2 2 builds", name, len(r.insts[0]), len(r.insts[1]), len(r.insts[2]), len(r.insts[3]))
			}
		}
	}
	if restartsSeen == 0 || withSeg == 0 {
		t.Errorf("vacuous: %d restarts, %d with segment B+1 on the disk", restartsSeen, withSeg)
	}
	t.Logf("%d restarts, %d with a segment B+1", restartsSeen, withSeg)
}

// TestWS_AC09_StoreReadErrorFailsRun (R-06): a store read error of a sim check
// fails the run with node-alive, never a zero hash.
func TestWS_AC09_StoreReadErrorFailsRun(t *testing.T) {
	cfg := Config{Seed: 1, Scenario: ScenarioHappy, TargetHeight: 3}
	var s0 *sim
	cfg.onNew = func(s *sim) { s0 = s }
	s, res := runSim(cfg, nil)
	if res.Failure != "" {
		t.Fatalf("run: %s %s", res.Failure, res.Detail)
	}
	if _, err := s.hashOf(0, 1); err != nil {
		t.Fatal(err)
	}
	// A bit flip in block 2 of node 0: the check reads the disk and gets an error.
	if err := s0.disks[0].FlipBit("blocks", "2.blk", 10, 0); err != nil {
		t.Fatal(err)
	}
	s.stores[0] = wal.NewFileBlocks(s.disks[0], s.gen)
	if _, err := s.hashOf(0, 2); err == nil {
		t.Error("hashOf returns no error for a damaged block file")
	}
	res = s.finish(Result{})
	if res.Failure != InvNodeAlive {
		t.Errorf("finish: failure %q, want %q", res.Failure, InvNodeAlive)
	}
}
