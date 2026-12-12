package sim

import (
	"fmt"
	"math"
	"math/rand/v2"
	"reflect"
	"sort"
	"testing"
	"time"

	"github.com/adverax/consensus/internal/consensus"
	"github.com/adverax/consensus/internal/node"
	"github.com/adverax/consensus/internal/types"
	"github.com/adverax/consensus/internal/wal"
)

const ms = time.Millisecond

var fixedSeeds = []uint64{1, 2, 3, 4, 5, 6, 7, 42, 1000, 1 << 40}

// unitFaults is the configuration of AC-01: delays in [1 ms, 300 ms], delta 20 ms, GST 2 s.
func unitFaults() Faults {
	return Faults{Delay: Delay{Min: ms, Max: 300 * ms}, HasGST: true, GST: 2 * time.Second, Delta: 20 * ms}
}

type unitSend struct {
	id       int
	at       time.Duration
	from, to int
	r        route
}

// unitSends drives the network model without nodes: 1000 synthetic sends in
// [0, GST) and 1000 in [GST, 2 GST), between random node pairs.
func unitSends(seed uint64, f Faults) []unitSend {
	rng := rand.New(rand.NewPCG(seed, 99))
	m := newNetwork(f, nodes, rand.New(rand.NewPCG(seed, 7)))
	var out []unitSend
	for phase := 0; phase < 2; phase++ {
		for i := 0; i < 1000; i++ {
			at := time.Duration(phase)*2*time.Second + time.Duration(rng.Int64N(int64(2*time.Second)))
			from := rng.IntN(nodes)
			to := (from + 1 + rng.IntN(nodes-1)) % nodes
			out = append(out, unitSend{id: len(out), at: at, from: from, to: to, r: m.route(at, from, to)})
		}
	}
	return out
}

func TestAC01_NetworkDelayBounds(t *testing.T) {
	f := unitFaults()
	for _, seed := range fixedSeeds {
		deliveries := map[int]int{}
		sends := unitSends(seed, f)
		for _, s := range sends {
			if s.r.lost {
				t.Fatalf("seed %d: send %d lost with no loss configured", seed, s.id)
			}
			deliveries[s.id]++
			d := s.r.at - s.at
			if d < ms {
				t.Errorf("seed %d: send %d at %v delivered after %v", seed, s.id, s.at, d)
			}
			if s.at >= f.GST && d > f.Delta {
				t.Errorf("seed %d: post-GST send at %v delayed %v > delta", seed, s.at, d)
			}
			if s.at < f.GST && s.r.at > min(s.at+300*ms, f.GST+f.Delta) {
				t.Errorf("seed %d: pre-GST send at %v delivered at %v", seed, s.at, s.r.at)
			}
		}
		for _, s := range sends {
			if deliveries[s.id] != 1 {
				t.Errorf("seed %d: send %d has %d deliveries", seed, s.id, deliveries[s.id])
			}
		}
		if len(deliveries) != len(sends) {
			t.Errorf("seed %d: %d deliveries for %d sends", seed, len(deliveries), len(sends))
		}
	}
}

func TestAC02_NetworkReorders(t *testing.T) {
	f := unitFaults()
	for _, seed := range fixedSeeds {
		byPair := map[[2]int][]unitSend{}
		for _, s := range unitSends(seed, f) {
			byPair[[2]int{s.from, s.to}] = append(byPair[[2]int{s.from, s.to}], s)
		}
		for _, list := range byPair {
			sort.SliceStable(list, func(i, j int) bool { return list[i].at < list[j].at })
			for i := 1; i < len(list); i++ {
				if list[i-1].at < list[i].at && list[i-1].r.at > list[i].r.at {
					return // a later send arrives first
				}
			}
		}
	}
	t.Error("no reorder in any fixed seed")
}

func TestAC03_NetworkLoss(t *testing.T) {
	cases := []struct {
		name      string
		pre, post float64
	}{{"a", 1, 0}, {"b", 0, 1}, {"c", 0.3, 0.3}, {"d", 0, 0}}
	for _, c := range cases {
		f := unitFaults()
		f.PreLoss, f.PostLoss = c.pre, c.post
		var lostPre, lostPost, nPre, nPost int
		for _, seed := range fixedSeeds {
			for _, s := range unitSends(seed, f) {
				if s.at < f.GST {
					nPre++
					lostPre += b2i(s.r.lost)
				} else {
					nPost++
					lostPost += b2i(s.r.lost)
				}
				if s.r.lost && s.r.reason != LossRate {
					t.Errorf("case %s: reason %v", c.name, s.r.reason)
				}
			}
		}
		switch c.name {
		case "a":
			if lostPre != nPre || lostPost != 0 {
				t.Errorf("a: pre lost %d/%d, post lost %d/%d", lostPre, nPre, lostPost, nPost)
			}
		case "b":
			if lostPre != 0 || lostPost != nPost {
				t.Errorf("b: pre lost %d/%d, post lost %d/%d", lostPre, nPre, lostPost, nPost)
			}
		case "c":
			if lostPre == 0 || lostPre == nPre || lostPost == 0 || lostPost == nPost {
				t.Errorf("c: pre lost %d/%d, post lost %d/%d", lostPre, nPre, lostPost, nPost)
			}
		case "d":
			if lostPre != 0 || lostPost != 0 {
				t.Errorf("d: lost %d, %d", lostPre, lostPost)
			}
		}
	}
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

var halves = [][]int{{0, 1}, {2, 3}}

func TestAC04a_NetworkPartition(t *testing.T) {
	f := unitFaults()
	f.Partitions = []Partition{{Groups: halves, Start: 500 * ms, End: 1500 * ms}}
	inPart := func(t time.Duration) bool { return t >= 500*ms && t < 1500*ms }
	var cut, kept int
	for _, seed := range fixedSeeds {
		for _, s := range unitSends(seed, f) {
			cross := (s.from < 2) != (s.to < 2)
			want := cross && (inPart(s.at) || inPart(s.r.at))
			if s.r.lost != want {
				t.Errorf("seed %d: send %d (%v->%d, %d->%d) lost=%v, want %v", seed, s.id, s.at, s.r.at, s.from, s.to, s.r.lost, want)
			}
			if s.r.lost && s.r.reason != LossPartition {
				t.Errorf("seed %d: reason %v", seed, s.r.reason)
			}
			if cross && s.at < 500*ms && !s.r.lost {
				kept++
			}
			cut += b2i(s.r.lost)
		}
	}
	if cut == 0 || kept == 0 {
		t.Errorf("vacuous: %d lost, %d cross sends before the partition delivered", cut, kept)
	}
}

// lastAt follows the virtual time of the run through the observer, so that a
// digest-record hook can tell the time of a record.
type lastAt struct{ at time.Duration }

func (l *lastAt) observe(o Observation) { l.at = o.At }

func TestAC04b_PartitionBlocksCommit(t *testing.T) {
	f := Faults{HasGST: true, GST: time.Second, Delta: 20 * ms, TimeLimit: 5 * time.Second,
		Partitions: []Partition{{Groups: halves, Start: 0, End: time.Second}}}
	for _, seed := range fixedSeeds {
		var clock lastAt
		var firstCommit time.Duration = -1
		var cut int
		s, res := runSim(Config{Seed: seed, Scenario: ScenarioHappy, TargetHeight: 3, Faults: f, Observer: func(o Observation) {
			clock.observe(o)
			if o.Kind == ObsLoss && o.Reason == LossPartition {
				cut++
			}
		}}, func(kind byte, _ int, data []byte) {
			if kind == recDecide && firstCommit < 0 {
				firstCommit = clock.at
			}
		})
		logLiveness(t, fmt.Sprintf("%s seed %d", t.Name(), seed), res)
		if res.Failure != "" && res.Failure != InvLiveness {
			t.Fatalf("seed %d: %s: %s", seed, res.Failure, res.Detail)
		}
		if firstCommit >= 0 && firstCommit < time.Second {
			t.Errorf("seed %d: a node commits at %v during the partition", seed, firstCommit)
		}
		if cut == 0 {
			t.Errorf("seed %d: no message lost by the partition", seed)
		}
		agree(t, s)
	}
}

// agree checks that each height that two nodes commit has one block hash.
func agree(t *testing.T, s *sim) {
	t.Helper()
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
				t.Errorf("height %d: two nodes commit different blocks", h)
			}
		}
		if !have {
			return
		}
	}
}

func TestAC04c_InvalidConfigRefused(t *testing.T) {
	gst := Faults{HasGST: true, GST: time.Second, Delta: 20 * ms}
	with := func(f Faults, p ...Partition) Faults { f.Partitions = p; return f }
	bad := map[string]Faults{
		"partition ends after GST":   with(gst, Partition{Groups: halves, Start: 0, End: time.Second + ms}),
		"partition starts at GST":    with(gst, Partition{Groups: halves, Start: time.Second, End: 2 * time.Second}),
		"overlapping groups":         {Partitions: []Partition{{Groups: [][]int{{0, 1}, {1, 2, 3}}, Start: 0, End: ms}}},
		"groups do not cover":        {Partitions: []Partition{{Groups: [][]int{{0, 1}, {2}}, Start: 0, End: ms}}},
		"node out of range":          {Partitions: []Partition{{Groups: [][]int{{0, 1}, {2, 3, 4}}, Start: 0, End: ms}}},
		"GST without delta":          {HasGST: true, GST: time.Second},
		"GST with delta below 1 ms":  {HasGST: true, GST: time.Second, Delta: ms / 2},
		"post loss without GST":      {PostLoss: 0.5},
		"loss rate above 1":          {PreLoss: 1.5},
		"delay below 1 ms":           {Delay: Delay{Min: 0, Max: ms}},
		"crash restart before crash": {Crashes: []Crash{{Node: 1, At: 2 * ms, Type: CrashProcess, RestartAt: ms}}},
		"crash of a node twice":      {Crashes: []Crash{{Node: 1, At: ms, Type: CrashProcess}, {Node: 1, At: 2 * ms, Type: CrashPower}}},
		"crash with no type":         {Crashes: []Crash{{Node: 1, At: ms}}},
	}
	for name, f := range bad {
		calls := 0
		res := Run(Config{Seed: 1, Scenario: ScenarioHappy, TargetHeight: 3, Faults: f, Observer: func(Observation) { calls++ }})
		if res.Failure != "usage" || res.Events != 0 || calls != 0 {
			t.Errorf("%s: failure %q, %d events, %d observations", name, res.Failure, res.Events, calls)
		}
	}
	// The boundary of the half-open interval is valid: a partition that ends at GST.
	ok := with(gst, Partition{Groups: halves, Start: 0, End: time.Second})
	ok.TimeLimit = 2 * time.Second
	if res := Run(Config{Seed: 1, Scenario: ScenarioHappy, TargetHeight: 3, Faults: ok}); res.Failure == "usage" {
		t.Errorf("valid configuration refused: %s", res.Detail)
	}
}

func TestAC05_TimeLimit(t *testing.T) {
	for _, seed := range fixedSeeds {
		var latest time.Duration
		s, res := runSim(Config{Seed: seed, Scenario: ScenarioHappy, TargetHeight: 3,
			Faults:   Faults{PreLoss: 1, TimeLimit: 500 * ms},
			Observer: func(o Observation) { latest = max(latest, o.At) }}, nil)
		logLiveness(t, fmt.Sprintf("%s seed %d", t.Name(), seed), res)
		if res.Failure != InvLiveness {
			t.Errorf("seed %d: result %q, want liveness", seed, res.Failure)
		}
		if latest >= 500*ms {
			t.Errorf("seed %d: an event at %v is processed", seed, latest)
		}
		if len(s.q) == 0 {
			t.Errorf("seed %d: the run did not stop by the limit (queue empty)", seed)
		}
		res = Run(Config{Seed: seed, Scenario: ScenarioHappy, TargetHeight: 3, Faults: Faults{TimeLimit: 5 * time.Second}})
		if res.Failure != "" {
			t.Errorf("seed %d: fault-free run with a limit: %s: %s", seed, res.Failure, res.Detail)
		}
	}
}

// allFaults is the configuration of AC-06.
func allFaults() Faults {
	return Faults{
		Delay: Delay{Min: ms, Max: 300 * ms}, HasGST: true, GST: 3 * time.Second, Delta: 20 * ms,
		PreLoss: 0.05, PostLoss: 0.05, TimeLimit: 10 * time.Second,
		Partitions: []Partition{{Groups: halves, Start: 500 * ms, End: time.Second}},
		Crashes: []Crash{
			{Node: 2, At: 300 * ms, Type: CrashProcess, RestartAt: 600 * ms},
			{Node: 3, At: 400 * ms, Type: CrashPower, RestartAt: 800 * ms},
		},
	}
}

func TestAC06_FaultRunDeterminism(t *testing.T) {
	var digests = map[[32]byte]uint64{}
	for _, seed := range fixedSeeds {
		cfg := Config{Seed: seed, Scenario: ScenarioHappy, TargetHeight: 10, Faults: allFaults()}
		var first Result
		for i := 0; i < 2; i++ {
			var crashes, restarts []Observation
			c := cfg
			c.Observer = func(o Observation) {
				switch o.Kind {
				case ObsCrash:
					crashes = append(crashes, o)
				case ObsRestart:
					restarts = append(restarts, o)
				}
			}
			res := Run(c)
			if len(crashes) != 2 || len(restarts) != 2 {
				t.Fatalf("seed %d: %d crash and %d restart records", seed, len(crashes), len(restarts))
			}
			if crashes[0].Node != 2 || crashes[0].Crash != CrashProcess || crashes[1].Node != 3 || crashes[1].Crash != CrashPower {
				t.Errorf("seed %d: crash records %+v", seed, crashes)
			}
			if i == 0 {
				first = res
			} else if !reflect.DeepEqual(first, res) {
				t.Errorf("seed %d: two runs differ: %+v vs %+v", seed, first, res)
			}
		}
		if prev, dup := digests[first.Digest]; dup {
			t.Errorf("seeds %d and %d give the same digest", prev, seed)
		}
		digests[first.Digest] = seed
	}
}

// decideTimes is the virtual time at which each node commits each height.
type decideTimes map[int]map[types.Height]time.Duration

// faultFree runs the seed with no fault and gives the commit times.
func faultFree(t *testing.T, seed uint64) (decideTimes, []Observation) {
	t.Helper()
	var clock lastAt
	var obs []Observation
	times := decideTimes{}
	res := run(Config{Seed: seed, Scenario: ScenarioHappy, TargetHeight: 10, Faults: Faults{TimeLimit: 10 * time.Second}, Observer: func(o Observation) {
		clock.observe(o)
		obs = append(obs, o)
	}}, func(kind byte, n int, data []byte) {
		if kind == recDecide {
			if times[n] == nil {
				times[n] = map[types.Height]time.Duration{}
			}
			times[n][types.Height(be64(data))] = clock.at
		}
	})
	if res.Failure != "" {
		t.Fatalf("seed %d: %s: %s", seed, res.Failure, res.Detail)
	}
	return times, obs
}

func be64(b []byte) uint64 {
	var v uint64
	for _, x := range b[:8] {
		v = v<<8 | uint64(x)
	}
	return v
}

// crashTime is 1 ms after the node commits height 1, and it is before any node reaches height 10.
func crashTime(t *testing.T, seed uint64, n int) time.Duration {
	times, _ := faultFree(t, seed)
	at := times[n][1] + ms
	for i := range times {
		if times[i][10] <= at {
			t.Fatalf("seed %d: node %d reaches height 10 before the crash time %v", seed, i, at)
		}
	}
	return at
}

func crashFaults(node int, at time.Duration, typ CrashType, restart time.Duration) Faults {
	return Faults{TimeLimit: 10 * time.Second, Crashes: []Crash{{Node: node, At: at, Type: typ, RestartAt: restart}}}
}

func TestAC07_CrashRestart(t *testing.T) {
	var oldPending, inFlight int
	for _, seed := range fixedSeeds {
		_, base := faultFree(t, seed)
		at := crashTime(t, seed, 2)
		restart := at + 50*ms

		var clock lastAt
		var obs []Observation
		var heightAtCrash types.Height
		crashed := false
		var afterRestart bool
		var firstKind byte               // digest record kind of the first action of node 2 after the restart
		var wantSnap *consensus.Snapshot // the Snap of the segment on the disk of node 2 at the restart, if any
		var restoredB types.Height       // the blocks on that disk at the restart
		s, res := runSim(Config{Seed: seed, Scenario: ScenarioHappy, TargetHeight: 10, Faults: crashFaults(2, at, CrashProcess, restart),
			onNew: func(s *sim) {
				s.onRestart = func(i int, d *Disk) {
					c := d.Clone() // reads on the clone leave the disk and its log unchanged
					restoredB, _ = wal.NewFileBlocks(c, s.gen).Height()
					if _, snap, err := wal.NewFileWAL(c).Load(restoredB + 1); err == nil {
						wantSnap = &snap
					}
				}
			},
			Observer: func(o Observation) {
				clock.observe(o)
				obs = append(obs, o)
				crashed = crashed || o.Kind == ObsCrash
			}}, func(kind byte, n int, data []byte) {
			if kind == recDecide && n == 2 && !crashed {
				heightAtCrash = types.Height(be64(data))
			}
			if kind == recRestart && n == 2 {
				afterRestart = true
			} else if afterRestart && firstKind == 0 && n == 2 && (kind == recSendPropose || kind == recSendVote || kind == recSendOther || kind == recSchedule) {
				firstKind = kind
			}
		})
		logLiveness(t, fmt.Sprintf("%s seed %d restart", t.Name(), seed), res)
		if res.Failure != "" && res.Failure != InvLiveness {
			t.Fatalf("seed %d: %s: %s", seed, res.Failure, res.Detail)
		}
		if heightAtCrash < 1 {
			t.Fatalf("seed %d: node 2 has height %d at the crash", seed, heightAtCrash)
		}

		// The run is the same before the first crash (R-04).
		// The records before the crash record are the records of the fault-free run before the crash time.
		var pre, preBase []Observation
		for _, o := range obs {
			if o.Kind == ObsCrash {
				break
			}
			pre = append(pre, o)
		}
		for _, o := range base {
			if o.At < at {
				preBase = append(preBase, o)
			}
		}
		if a, b := pre, preBase; !reflect.DeepEqual(a, b) {
			for i := range a {
				if i >= len(b) || !reflect.DeepEqual(a[i], b[i]) {
					t.Logf("first difference at %d of %d/%d: %+v vs %+v", i, len(a), len(b), a[i], b[min(i, len(b)-1)])
					break
				}
			}
			t.Errorf("seed %d: the observations before the crash differ from the fault-free run", seed)
		}

		var crashSeen, restartSeen bool
		losses := map[[4]any]int{}
		for _, o := range obs {
			crashSeen = crashSeen || (o.Kind == ObsCrash && o.Node == 2 && o.At == at && o.Crash == CrashProcess)
			restartSeen = restartSeen || (o.Kind == ObsRestart && o.Node == 2 && o.At == restart)
			if o.Kind == ObsLoss && o.Node == 2 {
				if o.Reason != LossCrash {
					t.Errorf("seed %d: loss reason %v", seed, o.Reason)
				}
				losses[[4]any{o.At, o.From, o.Frame, o.DeliverAt}]++
			}
		}
		if !crashSeen || !restartSeen {
			t.Fatalf("seed %d: crash seen %v, restart seen %v", seed, crashSeen, restartSeen)
		}
		in := func(t time.Duration) bool { return t >= at && t < restart }
		fires := map[[2]any]bool{} // timers scheduled by the new instance: (fire time, timer)
		sent := map[[4]any]int{}
		delivered := map[[4]any]int{}
		for _, o := range obs {
			switch {
			case o.Node == 2 && (o.Kind == ObsDeliver || o.Kind == ObsFire) && in(o.At):
				t.Errorf("seed %d: node 2 gets a %v at %v while crashed", seed, o.Kind, o.At)
			case o.Kind == ObsSend && o.Node == 2 && (in(o.At) || in(o.DeliverAt)):
				k := [4]any{o.At, o.From, o.Frame, o.DeliverAt}
				if losses[k] == 0 {
					t.Errorf("seed %d: send to node 2 at %v has no loss record", seed, o.At)
				}
				losses[k]--
			case o.Kind == ObsSchedule && o.Node == 2 && o.At < at && o.DeliverAt >= restart:
				oldPending++
			case o.Kind == ObsSchedule && o.Node == 2 && o.At >= restart:
				fires[[2]any{o.DeliverAt, o.Timer}] = true
			case o.Kind == ObsSend && o.From == 2 && o.At < at && o.Node != 2:
				sent[[4]any{o.At, o.Node, o.Frame, o.DeliverAt}]++
			case o.Kind == ObsDeliver && o.From == 2 && o.Node != 2:
				delivered[[4]any{nil, o.Node, o.Frame, o.At}]++
			}
		}
		for _, o := range obs {
			if o.Kind == ObsFire && o.Node == 2 && o.At >= restart && !fires[[2]any{o.At, o.Timer}] {
				t.Errorf("seed %d: node 2 fires a timer of the crashed instance at %v", seed, o.At)
			}
			if o.Kind == ObsSend && o.From == 2 && o.At < at && o.Node != 2 && o.DeliverAt > at {
				if delivered[[4]any{nil, o.Node, o.Frame, o.DeliverAt}] == 0 {
					t.Errorf("seed %d: frame of node 2 sent at %v is not delivered at %v", seed, o.At, o.DeliverAt)
				}
				inFlight++
			}
		}

		// Blocks before the crash are in the store, and Start gives the first action.
		if top, _ := s.stores[2].Height(); top < heightAtCrash {
			t.Errorf("seed %d: store height %d below %d", seed, top, heightAtCrash)
		}
		for h := types.Height(1); h <= heightAtCrash; h++ {
			if _, _, err := s.stores[2].Load(h); err != nil {
				t.Errorf("seed %d: block %d of node 2 is not in its store: %v", seed, h, err)
			}
		}
		next := heightAtCrash + 1
		var first *Observation
		restarted := false
		for i, o := range obs {
			if o.Kind == ObsRestart {
				restarted = true
			} else if restarted && ((o.Kind == ObsSend && o.From == 2) || (o.Kind == ObsSchedule && o.Node == 2)) {
				first = &obs[i]
				break
			}
		}
		if first == nil {
			t.Fatalf("seed %d: no action of node 2 after the restart", seed)
		}
		if first.At != restart {
			t.Errorf("seed %d: first action at %v, want the restart time %v", seed, first.At, restart)
		}
		if consensus.Proposer(s.vs, next, 0) == 2 {
			if first.Kind != ObsSend || first.From != 2 || firstKind != recSendPropose {
				t.Errorf("seed %d: first action %v (record kind %#x), want the proposal of height %d", seed, first.Kind, firstKind, next)
			}
		} else if firstKind != recSchedule {
			t.Errorf("seed %d: first record kind %#x, want a timer schedule", seed, firstKind)
		} else {
			// wal-signguard C-04 (a), exact form: with the segment of height next on the disk, the
			// restart restores its Snap (C2 restart step 4 and 5), and the first timer is the
			// timer of the restored (H, R, step), with the delay of that step and round
			// (1 s + R * 500 ms). With no segment the first timer is the propose timer of round 0.
			wantR, wantStep, wantDelay := types.Round(0), consensus.StepPropose, time.Second
			if wantSnap != nil {
				if wantSnap.H != next {
					t.Errorf("seed %d: segment snapshot of height %d, want %d", seed, wantSnap.H, next)
				}
				wantR, wantStep = wantSnap.R, wantSnap.Step
				wantDelay = time.Second + time.Duration(wantR)*500*ms
			}
			want := node.ConsensusTimeout{In: consensus.TimeoutIn{H: next, R: wantR, Step: wantStep}}
			if first.Kind != ObsSchedule || !reflect.DeepEqual(first.Timer, want) || first.DeliverAt != restart+wantDelay {
				t.Errorf("seed %d: first action %+v, want timer %+v at %v (segment on the disk: %v)", seed, *first, want, restart+wantDelay, wantSnap != nil)
			}
		}
		if restoredB != heightAtCrash {
			t.Errorf("seed %d: the disk of node 2 holds %d blocks at the restart, want %d", seed, restoredB, heightAtCrash)
		}
		agree(t, s)

		// A crash without a restart.
		s2, res2 := runSim(Config{Seed: seed, Scenario: ScenarioHappy, TargetHeight: 10, Faults: crashFaults(2, at, CrashProcess, 0),
			Observer: func(o Observation) {
				if o.Node == 2 && o.At >= at && (o.Kind == ObsDeliver || o.Kind == ObsFire || o.Kind == ObsRestart) {
					t.Errorf("seed %d: %v for node 2 at %v after the crash", seed, o.Kind, o.At)
				}
			}}, nil)
		logLiveness(t, fmt.Sprintf("%s seed %d no restart", t.Name(), seed), res2)
		if res2.Failure != "" && res2.Failure != InvLiveness {
			t.Errorf("seed %d: no restart: %s: %s", seed, res2.Failure, res2.Detail)
		}
		agree(t, s2)
	}
	if oldPending == 0 || inFlight == 0 {
		t.Errorf("vacuous: %d timers of the old instance pending, %d frames in flight at the crash", oldPending, inFlight)
	}
}

func TestAC08_CrashDigest(t *testing.T) {
	for _, seed := range fixedSeeds {
		at2, at1 := crashTime(t, seed, 2), crashTime(t, seed, 1)
		variants := map[string]Faults{
			"base":      crashFaults(2, at2, CrashProcess, at2+50*ms),
			"time":      crashFaults(2, at2+ms, CrashProcess, at2+50*ms),
			"node":      crashFaults(1, at1, CrashProcess, at1+50*ms),
			"type":      crashFaults(2, at2, CrashPower, at2+50*ms),
			"restart":   crashFaults(2, at2, CrashProcess, at2+51*ms),
			"no-change": crashFaults(2, at2, CrashProcess, at2+50*ms),
		}
		digests := map[string][32]byte{}
		for name, f := range variants {
			var crashes, restarts int
			res := run(Config{Seed: seed, Scenario: ScenarioHappy, TargetHeight: 10, Faults: f}, func(kind byte, _ int, _ []byte) {
				crashes += b2i(kind == recCrash)
				restarts += b2i(kind == recRestart)
			})
			logLiveness(t, fmt.Sprintf("%s seed %d %s", t.Name(), seed, name), res)
			if res.Failure != "" && res.Failure != InvLiveness {
				t.Fatalf("seed %d %s: %s: %s", seed, name, res.Failure, res.Detail)
			}
			if crashes != 1 || restarts != 1 {
				t.Errorf("seed %d %s: %d crash and %d restart records", seed, name, crashes, restarts)
			}
			digests[name] = res.Digest
		}
		if digests["no-change"] != digests["base"] {
			t.Errorf("seed %d: the same configuration gives two digests", seed)
		}
		for _, name := range []string{"time", "node", "type", "restart"} {
			if digests[name] == digests["base"] {
				t.Errorf("seed %d: a change of %s does not change the digest", seed, name)
			}
		}
	}
}

// SF-R1-01: a crash schedule does not change a loss that has another reason.
// A send that a partition or the loss rate loses keeps its reason and its
// record at the send time, also when the drawn delivery is in a crash window.
func TestAC07_CrashDoesNotChangeEarlierLossReasons(t *testing.T) {
	var lostBoth int
	for name, base := range map[string]Faults{
		"partition": {Delay: Delay{Min: ms, Max: 300 * ms}, Partitions: []Partition{{Groups: halves, Start: 0, End: time.Second}}},
		"loss rate": {Delay: Delay{Min: ms, Max: 300 * ms}, PreLoss: 0.5},
	} {
		crashed := base
		crashed.Crashes = []Crash{{Node: 2, At: 100 * ms, Type: CrashProcess, RestartAt: 600 * ms}}
		for _, seed := range fixedSeeds {
			m0 := newNetwork(base, nodes, rand.New(rand.NewPCG(seed, 7)))
			m1 := newNetwork(crashed, nodes, rand.New(rand.NewPCG(seed, 7)))
			for i := 0; i < 400; i++ {
				sent := time.Duration(i) * ms / 4 // before the crash
				from := i % 2
				r0, r1 := m0.route(sent, from, 2), m1.route(sent, from, 2)
				if r0.at != r1.at {
					t.Fatalf("%s seed %d: the crash schedule moved a draw", name, seed)
				}
				if !r0.lost {
					continue
				}
				lostBoth++
				if !r1.lost || r1.reason != r0.reason || r1.late {
					t.Fatalf("%s seed %d: send at %v: without crash %+v, with crash %+v", name, seed, sent, r0, r1)
				}
			}
		}
	}
	if lostBoth == 0 {
		t.Error("vacuous: no loss")
	}
}

// SF-R1-01, at run level: the observations before the crash equal those of the
// same faults with no crash schedule.
func TestAC07_CrashKeepsRecordsOfPartitionedRun(t *testing.T) {
	var losses int
	for _, seed := range fixedSeeds {
		f := Faults{Delay: Delay{Min: ms, Max: 300 * ms}, PreLoss: 0.3, TimeLimit: 3 * time.Second,
			Partitions: []Partition{{Groups: halves, Start: 0, End: time.Second}}}
		var base, pre []Observation
		Run(Config{Seed: seed, Scenario: ScenarioHappy, TargetHeight: 3, Faults: f, Observer: func(o Observation) { base = append(base, o) }})
		f.Crashes = []Crash{{Node: 2, At: 100 * ms, Type: CrashProcess, RestartAt: 600 * ms}}
		Run(Config{Seed: seed, Scenario: ScenarioHappy, TargetHeight: 3, Faults: f, Observer: func(o Observation) { pre = append(pre, o) }})
		var a, b []Observation
		for _, o := range pre {
			if o.Kind == ObsCrash {
				break
			}
			a = append(a, o)
		}
		for _, o := range base {
			if o.At < 100*ms {
				b = append(b, o)
				losses += b2i(o.Kind == ObsLoss)
			}
		}
		if !reflect.DeepEqual(a, b) {
			t.Errorf("seed %d: records before the crash differ from the run without the crash schedule (%d vs %d)", seed, len(a), len(b))
		}
	}
	if losses == 0 {
		t.Error("vacuous: no loss record before the crash")
	}
}

// SF-R1-02: the limit is exclusive. A crash at 499 ms is processed, and a crash
// at 500 ms (the limit) is not.
func TestAC05_TimeLimitBoundary(t *testing.T) {
	for _, seed := range fixedSeeds {
		for at, want := range map[time.Duration]bool{499 * ms: true, 500 * ms: false} {
			crashes := 0
			Run(Config{Seed: seed, Scenario: ScenarioHappy, TargetHeight: 3,
				Faults:   Faults{PreLoss: 1, TimeLimit: 500 * ms, Crashes: []Crash{{Node: 1, At: at, Type: CrashProcess}}},
				Observer: func(o Observation) { crashes += b2i(o.Kind == ObsCrash) }})
			if (crashes == 1) != want || crashes > 1 {
				t.Errorf("seed %d: crash at %v with limit 500ms: %d crash records, processed want %v", seed, at, crashes, want)
			}
		}
	}
}

// SF-R1-03: a crash comes before the other events of the same time. Node x is
// a non-proposer of height 1 round 0 and crashes at the time of its propose
// timer (1 s); the timer of the old instance must not fire.
func TestAC07_CrashBeforeSameTimeEvents(t *testing.T) {
	for _, seed := range fixedSeeds {
		vs, _ := validators(seed)
		x := (int(consensus.Proposer(vs, 1, 0)) + 1) % nodes
		var firesAtCrash, othersFire, crashes int
		Run(Config{Seed: seed, Scenario: ScenarioHappy, TargetHeight: 3,
			Faults: Faults{PreLoss: 1, TimeLimit: 3 * time.Second, Crashes: []Crash{{Node: x, At: time.Second, Type: CrashProcess}}},
			Observer: func(o Observation) {
				crashes += b2i(o.Kind == ObsCrash)
				if o.Kind == ObsFire && o.At == time.Second {
					if o.Node == x {
						firesAtCrash++
					} else {
						othersFire++
					}
				}
			}})
		if crashes != 1 || firesAtCrash != 0 || othersFire == 0 {
			t.Errorf("seed %d: %d crash records, %d fires of node %d at 1s, %d fires of other nodes", seed, crashes, firesAtCrash, x, othersFire)
		}
	}
}

// SF-R1-06: values with no defined meaning are refused.
func TestAC04c_NaNOverflowAndTouchingRefused(t *testing.T) {
	nan := math.NaN()
	huge := time.Duration(math.MaxInt64 / 2)
	bad := map[string]Faults{
		"NaN pre loss":                   {PreLoss: nan},
		"NaN post loss":                  {HasGST: true, GST: time.Second, Delta: 20 * ms, PostLoss: nan},
		"huge delay":                     {Delay: Delay{Min: ms, Max: huge}},
		"huge delta":                     {HasGST: true, GST: time.Second, Delta: huge},
		"huge GST":                       {HasGST: true, GST: huge, Delta: 20 * ms},
		"restart equals next crash time": {Crashes: []Crash{{Node: 1, At: ms, Type: CrashProcess, RestartAt: 5 * ms}, {Node: 1, At: 5 * ms, Type: CrashProcess}}},
	}
	for name, f := range bad {
		res := Run(Config{Seed: 1, Scenario: ScenarioHappy, TargetHeight: 3, Faults: f})
		if res.Failure != "usage" || res.Events != 0 {
			t.Errorf("%s: failure %q, %d events", name, res.Failure, res.Events)
		}
	}
}
