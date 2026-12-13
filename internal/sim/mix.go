package sim

// The scenario mix (task mass-runner, A-02). For one seed, mix selects one fault
// category (seed mod 10) and the whole configuration of that category (faults,
// honest set, Byzantine actor, workload, target, time limit) only from the seed.
// The run itself is the usual run of the sim with that configuration, plus the
// stop rules of this file and the workload check of workload.go. No goroutine,
// no wall-clock time, no I/O (ADR-0002): each choice comes from a random source
// that the seed alone feeds.

import (
	"encoding/binary"
	"fmt"
	"math/rand/v2"
	"time"

	"github.com/adverax/consensus/internal/app"
	"github.com/adverax/consensus/internal/byzantine"
	"github.com/adverax/consensus/internal/types"
	"github.com/adverax/consensus/internal/wal"
)

// ScenarioMix is the scenario that selects a fault category for each seed.
const ScenarioMix = "mix"

// The categories of A-02, by seed mod 10: 0 fault-free, 1 delay, 2 loss-partition,
// 3 post-loss, 4 crash, 5 workload, 6 and 7 byzantine, 8 and 9 named.
const (
	CatFaultFree     = "fault-free"
	CatDelay         = "delay"
	CatLossPartition = "loss-partition"
	CatPostLoss      = "post-loss"
	CatCrash         = "crash"
	CatWorkload      = "workload"
	CatByzantine     = "byzantine"
	CatNamed         = "named"
)

// Categories lists the categories in the order of the seed classes.
var Categories = []string{CatFaultFree, CatDelay, CatLossPartition, CatPostLoss, CatCrash, CatWorkload, CatByzantine, CatNamed}

// MixInfo is what a run of the scenario mix tells about its configuration.
type MixInfo struct {
	Category string
	// Scenario and ScenarioSeed are the named scenario and its seed (category named).
	Scenario     string
	ScenarioSeed uint64
	Config       string // the main values of the configuration, for the detail of a failure
}

// Values inside the ranges of A-02 (A-06).
const (
	mixTag        = 0x6d6978
	mixTarget     = types.Height(10)
	mixLongRun    = 120 * time.Second // the time limit past T0 of the categories without a bound stop
	mixBoundExtra = 30 * time.Second  // the limit of delay and loss-partition past T0 + B0
	mixTxs        = 20                // the transactions of the category workload
	mixLastTxH    = 8                 // the highest trigger height of a transaction
	mixDeltaMin   = 20 * time.Millisecond
	mixDeltaMax   = 300 * time.Millisecond
	mixCrashMax   = 6 * time.Second // the latest crash
	mixRestartMax = 8 * time.Second // the latest restart
)

// mixFarTimes are the send times of the far-future votes of that behavior.
var mixFarTimes = []time.Duration{100 * time.Millisecond, 250 * time.Millisecond, 400 * time.Millisecond}

// mixBehaviors are the actor behaviors of the category byzantine.
var mixBehaviors = []struct {
	name string
	cfg  byzantine.Config
	far  bool
}{
	{"equivocating-proposer", byzantine.Config{Behaviors: byzantine.EquivocatingProposer, Split: byzantine.SplitGroups}, false},
	{"double-vote", byzantine.Config{Behaviors: byzantine.DoubleVote, VoteDelivery: byzantine.VotesToAll}, false},
	{"double-vote-split", byzantine.Config{Behaviors: byzantine.DoubleVote, VoteDelivery: byzantine.VotesSplitToX}, false},
	{"silent", byzantine.Config{Behaviors: byzantine.Silent}, false},
	{"bad-signature", byzantine.Config{Behaviors: byzantine.BadSignature}, false},
	{"invalid-proposal", byzantine.Config{Behaviors: byzantine.InvalidProposal}, false},
	{"far-future", byzantine.Config{}, true},
}

type stopKind byte

const (
	stopTarget   stopKind = iota // the target height only
	stopBound                    // the target, and the time bound status "checked" (delay, loss-partition)
	stopHeights                  // the target, past T0, and 3 new heights at each honest node (crash)
	stopWorkload                 // the target, the last restart, and the eligible transactions (A-03 (3))
)

// mixPlan is the configuration of one mix seed.
type mixPlan struct {
	category  string
	faults    Faults
	nonHonest []int
	byz       *byzSpec
	farFuture bool // the actor of byz sends far-future votes (it has no other behavior)
	workload  []ClientTx
	// scenario and scenarioSeed: the named scenario that runs in place of the mix seed.
	scenario     string
	scenarioSeed uint64
	behavior     string // the actor behavior of the category byzantine
	stop         stopKind
	t0           time.Duration // T0 of the stop rule stopHeights
	lastRestart  time.Duration
	config       string
	checkedAt    int // stopWorkload: the number of commit records at the last evaluation
}

// mixRand is the random source of one mix seed.
type mixRand struct{ *rand.Rand }

// between draws a duration in [lo, hi], in whole milliseconds.
func (r mixRand) between(lo, hi time.Duration) time.Duration {
	return lo + time.Duration(r.Int64N(int64((hi-lo)/time.Millisecond)+1))*time.Millisecond
}

// rate draws a loss rate of lo..hi percent.
func (r mixRand) rate(lo, hi int) float64 { return float64(lo+r.IntN(hi-lo+1)) / 100 }

// split draws a partition of the four nodes: 3 + 1 or 2 + 2.
func (r mixRand) split() [][]int {
	if r.IntN(2) == 0 {
		l := r.IntN(nodes)
		rest := []int{}
		for i := range nodes {
			if i != l {
				rest = append(rest, i)
			}
		}
		return [][]int{{l}, rest}
	}
	k := 1 + r.IntN(nodes-1) // node 0 with node k
	rest := []int{}
	for i := 1; i < nodes; i++ {
		if i != k {
			rest = append(rest, i)
		}
	}
	return [][]int{{0, k}, rest}
}

// crash draws one crash of node, with its restart (after the crash, in the
// limits of A-02), of a seeded type.
func (r mixRand) crash(node int) Crash {
	at := r.between(0, mixCrashMax)
	typ := CrashProcess
	if r.IntN(2) == 1 {
		typ = CrashPower
	}
	return Crash{Node: node, At: at, Type: typ, RestartAt: at + r.between(50*time.Millisecond, min(3*time.Second, mixRestartMax-at))}
}

// mixHash is a number that depends on the seed only (not on the random source of the plan).
func mixHash(seed uint64) uint64 {
	return binary.BigEndian.Uint64(sum(binary.BigEndian.AppendUint64([]byte("sim-mix"), seed)))
}

// boundLimit is the time limit of delay and loss-partition: past T0 + B0 of the
// highest R0 that a run can have (each round takes 1 s or more, so R0 <= GST / 1 s),
// and 30 s more, and not below T0 + 120 s (A-02). T0 of these two categories is
// GST: they have no crash (the oracle takes the latest of GST and the crashes).
func boundLimit(gst, delta time.Duration) time.Duration {
	b0, _ := bounds(delta, (nodes-1)/3, int(gst/time.Second))
	return max(gst+mixLongRun, gst+b0+mixBoundExtra)
}

// mixOf gives the configuration of the mix seed (A-02).
func mixOf(seed uint64) mixPlan {
	r := mixRand{rand.New(rand.NewPCG(seed, mixTag))}
	p := mixPlan{}
	switch seed % 10 {
	case 0:
		p.category = CatFaultFree
	case 1:
		p.category = CatDelay
		gst, delta := r.between(time.Second, 5*time.Second), r.between(mixDeltaMin, mixDeltaMax)
		p.faults = Faults{Delay: Delay{Min: time.Millisecond, Max: r.between(100*time.Millisecond, 2*time.Second)},
			HasGST: true, GST: gst, Delta: delta, TimeLimit: boundLimit(gst, delta)}
		p.stop = stopBound
	case 2:
		p.category = CatLossPartition
		gst, delta := r.between(time.Second, 5*time.Second), r.between(mixDeltaMin, mixDeltaMax)
		p.faults = Faults{Delay: Delay{Min: time.Millisecond, Max: r.between(20*time.Millisecond, 300*time.Millisecond)},
			HasGST: true, GST: gst, Delta: delta, PreLoss: r.rate(1, 50), TimeLimit: boundLimit(gst, delta)}
		p.faults.Partitions = []Partition{{Groups: r.split(), Start: r.between(0, gst-time.Millisecond), End: gst}}
		p.stop = stopBound
	case 3:
		p.category = CatPostLoss
		gst, delta := r.between(time.Second, 5*time.Second), r.between(mixDeltaMin, mixDeltaMax)
		p.faults = Faults{Delay: Delay{Min: time.Millisecond, Max: r.between(20*time.Millisecond, 300*time.Millisecond)},
			HasGST: true, GST: gst, Delta: delta, PreLoss: r.rate(0, 50), PostLoss: r.rate(1, 10), TimeLimit: gst + mixLongRun}
		if r.IntN(2) == 0 {
			p.faults.Partitions = []Partition{{Groups: r.split(), Start: r.between(0, gst-time.Millisecond), End: gst}}
		}
	case 4:
		p.category = CatCrash
		gst, delta := r.between(0, mixRestartMax), r.between(mixDeltaMin, mixDeltaMax)
		p.faults = Faults{Delay: Delay{Min: time.Millisecond, Max: r.between(20*time.Millisecond, 300*time.Millisecond)},
			HasGST: true, GST: gst, Delta: delta, PreLoss: r.rate(0, 20)}
		first := r.IntN(nodes)
		p.faults.Crashes = []Crash{r.crash(first)}
		if r.IntN(2) == 1 { // a second crash of another node
			p.faults.Crashes = append(p.faults.Crashes, r.crash((first+1+r.IntN(nodes-1))%nodes))
		}
		p.t0 = gst
		for _, c := range p.faults.Crashes {
			p.t0 = max(p.t0, c.RestartAt)
		}
		p.faults.TimeLimit = p.t0 + mixLongRun
		p.stop = stopHeights
	case 5:
		p.category = CatWorkload
		gst, delta := r.between(time.Second, 5*time.Second), r.between(mixDeltaMin, mixDeltaMax)
		p.faults = Faults{Delay: Delay{Min: time.Millisecond, Max: r.between(20*time.Millisecond, 300*time.Millisecond)},
			HasGST: true, GST: gst, Delta: delta, PreLoss: r.rate(1, 30), PostLoss: r.rate(0, 10)}
		p.faults.Partitions = []Partition{{Groups: r.split(), Start: r.between(0, gst-time.Millisecond), End: gst}}
		c := r.crash(r.IntN(nodes))
		p.faults.Crashes = []Crash{c}
		p.lastRestart = c.RestartAt
		p.faults.TimeLimit = max(gst, c.RestartAt) + mixLongRun
		for i := range mixTxs {
			tx, _ := app.Tx{Key: []byte(fmt.Sprintf("k%d", i%5)), Value: []byte(fmt.Sprintf("v%d", i))}.Encode()
			p.workload = append(p.workload, ClientTx{Node: r.IntN(nodes), Height: types.Height(r.IntN(mixLastTxH + 1)), Tx: tx})
		}
		p.stop = stopWorkload
	case 6, 7:
		p.category = CatByzantine
		j := int(seed/10*2 + seed%10 - 6) // the index of this seed among the byzantine seeds
		b, beh := j%nodes, mixBehaviors[j/nodes%len(mixBehaviors)]
		gst, delta := r.between(time.Second, 5*time.Second), r.between(mixDeltaMin, mixDeltaMax)
		p.faults = Faults{Delay: Delay{Min: time.Millisecond, Max: r.between(20*time.Millisecond, 300*time.Millisecond)},
			HasGST: true, GST: gst, Delta: delta, PreLoss: r.rate(0, 30), PostLoss: r.rate(0, 10), TimeLimit: gst + mixLongRun}
		if r.IntN(2) == 0 {
			p.faults.Partitions = []Partition{{Groups: r.split(), Start: r.between(0, gst-time.Millisecond), End: gst}}
		}
		p.nonHonest, p.byz, p.farFuture, p.behavior = []int{b}, &byzSpec{node: b, cfg: beh.cfg}, beh.far, beh.name
	default:
		p.category = CatNamed
		j := int(seed/10*2 + seed%10 - 8) // the index of this seed among the named seeds
		// The scenario seed keeps the variants of the scenario by its low part (q mod 12:
		// b = q mod 4, the sync kind q mod 3, the crash type, the offset of b) and takes
		// the other bits from the hash of the seed, so that the runs differ.
		p.scenario, p.scenarioSeed = Scenarios[j%len(Scenarios)], uint64(j/len(Scenarios))+12*(mixHash(seed)>>24)
	}
	p.config = p.describe()
	return p
}

// describe is the text of the main values of the configuration.
func (p *mixPlan) describe() string {
	if p.category == CatNamed {
		return fmt.Sprintf("scenario=%s scenario-seed=%d", p.scenario, p.scenarioSeed)
	}
	f := p.faults
	s := fmt.Sprintf("gst=%v delta=%v delay=%v..%v preloss=%g postloss=%g partitions=%d crashes=%d limit=%v",
		f.GST, f.Delta, f.Delay.Min, f.Delay.Max, f.PreLoss, f.PostLoss, len(f.Partitions), len(f.Crashes), f.TimeLimit)
	if len(p.nonHonest) > 0 {
		s += fmt.Sprintf(" byzantine=%d behavior=%s", p.nonHonest[0], p.behavior)
	}
	if len(p.workload) > 0 {
		s += fmt.Sprintf(" txs=%d", len(p.workload))
	}
	return s
}

// runMix is the run of the scenario mix: the usual run of the plan of the seed.
func runMix(cfg Config, onRecord func(kind byte, node int, data []byte), onIntent func(node int, in wal.Intent)) (*sim, Result) {
	res := Result{Seed: cfg.Seed, Scenario: ScenarioMix}
	// As a named scenario, mix sets Faults, NonHonest and the workload itself.
	if !cfg.Faults.isZero() || len(cfg.NonHonest) != 0 || len(cfg.Workload) != 0 || cfg.byz != nil {
		res.Failure, res.Detail = "usage", "scenario mix sets Faults, NonHonest and Workload: the caller value must be zero"
		return nil, res
	}
	p := mixOf(cfg.Seed)
	cfg.Scenario, cfg.Faults, cfg.NonHonest, cfg.Workload, cfg.byz, cfg.mix = ScenarioHappy, p.faults, p.nonHonest, p.workload, p.byz, &p
	cfg.TargetHeight = max(cfg.TargetHeight, mixTarget)
	if p.category == CatNamed { // the named scenario, with its seed, sets the rest
		cfg.Scenario, cfg.Seed = p.scenario, p.scenarioSeed
	}
	s, r := runSimHook(cfg, onRecord, onIntent)
	r.Seed, r.Scenario = res.Seed, ScenarioMix
	r.Mix = &MixInfo{Category: p.category, Scenario: p.scenario, ScenarioSeed: p.scenarioSeed, Config: p.config}
	return s, r
}

// ---- the stop rules (A-02, A-03 (3)); they apply after the target height

// mixDone tells if the run of a mix seed can stop, when each honest validator has
// reached the target. Only the category-specific part is here.
func (s *sim) mixDone() bool {
	m := s.mix
	switch m.stop {
	case stopBound:
		// The run goes on until the oracle gives the status "checked" to its records
		// (past T0 + B0 of the run, and 3 new heights at each checked node). The
		// cheap test first: B0 is not less than its value for R0 = 0.
		b0, _ := bounds(s.faults.Delta, s.vs.F(), 0)
		if s.now <= s.faults.GST+b0 {
			return false
		}
		in := oracleInput{vs: s.vs, honest: s.honest, commits: s.col.commits, rounds: s.col.rounds, faults: s.faults, end: s.now}
		var ck Checks
		in.liveness(&ck)
		return ck.Bound.Status == BoundChecked
	case stopHeights:
		if s.now <= m.t0 {
			return false
		}
		for n := range s.honest {
			if s.honest[n] && newHeights(s.col.commits, n, m.t0) < minNewHeights {
				return false
			}
		}
	case stopWorkload:
		return s.workloadDone()
	}
	return true
}

// newHeights is the number of heights that node commits after t0: the commit
// records with a time after t0 and a height above all earlier records of the node
// (the count of A-05 (8)).
func newHeights(commits []commitRec, node int, t0 time.Duration) (news int) {
	var top types.Height
	for _, r := range commits {
		if r.node == node && r.b.Header.Height > top {
			top = r.b.Header.Height
			if r.at > t0 {
				news++
			}
		}
	}
	return news
}

// scheduleFarFuture queues the far-future votes of the actor of the category
// byzantine (T-09): at the given times the actor sends one prevote far above the
// height of its node.
func (s *sim) scheduleFarFuture() {
	b := s.mix.byz.node
	for _, at := range mixFarTimes {
		s.at(at, func() { s.scn.actor.SendFarFuture(s.nodes[b].Height() + 1) })
	}
}
