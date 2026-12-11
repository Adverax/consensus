package consensus

import (
	"fmt"
	"math/rand/v2"
	"reflect"
	"testing"

	"github.com/adverax/consensus/internal/types"
)

// AC-03 of lock-properties: random adversarial schedules. Three honest cores
// and one Byzantine validator (A-01, A-02). The adversary chooses each step: it
// delivers a held message (in order or not), drops one, fires a scheduled
// timeout of an honest core, or gives a message of the Byzantine validator to a
// subset of the honest cores. The schedule oracles run after each step and at
// the end (the net, lockprops_net_test.go) and LP-1..LP-7 run on each honest core.

const (
	lpSchedSeeds = 1000
	lpSchedSteps = 600
	lpRMax       = 5 // the highest round of a Byzantine message (A-02: R_max >= 4)
)

type lpAdv struct {
	rng                   *rand.Rand
	byz                   int
	pByz, pTimeout, pDrop int  // percent of the steps
	fifo                  bool // deliver mostly the oldest held message
}

// runSchedule runs the schedule of one seed. The Byzantine index and the number of heights depend on the seed.
func runSchedule(t *testing.T, seed uint64, counts *lpCounts) *lpNet {
	rng := rand.New(rand.NewPCG(seed, 29))
	byz := int(seed % 4)
	n := newLPNet(t, byz, types.Height(2+seed/4%2), counts)
	adv := &lpAdv{rng: rng, byz: byz,
		pByz: []int{5, 15, 30}[rng.IntN(3)], pTimeout: []int{3, 10, 25}[rng.IntN(3)], pDrop: []int{0, 3, 10}[rng.IntN(3)],
		fifo: rng.IntN(2) == 0}
	n.start()
	for step := 1; step <= lpSchedSteps && n.err == nil && !n.decided(n.maxH); step++ {
		adv.step(n)
		if n.err != nil {
			n.err = fmt.Errorf("seed %d step %d: %w; repeat: go test -run TestLP_AC03 -lp.sched=%d ./internal/consensus", seed, step, n.err, seed)
		}
	}
	if err := n.endCheck(); err != nil && n.err == nil {
		n.err = fmt.Errorf("seed %d, end of the schedule: %w; repeat: go test -run TestLP_AC03 -lp.sched=%d ./internal/consensus", seed, err, seed)
	}
	return n
}

func (a *lpAdv) step(n *lpNet) {
	switch x := a.rng.IntN(100); {
	case x < a.pByz:
		a.byzMessage(n)
	case x < a.pByz+a.pTimeout:
		if !a.fireRandom(n) {
			a.deliver(n)
		}
	case x < a.pByz+a.pTimeout+a.pDrop:
		if len(n.held) > 0 {
			i := a.rng.IntN(len(n.held))
			n.held = append(n.held[:i], n.held[i+1:]...)
		}
	default:
		if len(n.held) > 0 {
			a.deliver(n)
		} else if !a.fireRandom(n) {
			a.byzMessage(n)
		}
	}
}

func (a *lpAdv) deliver(n *lpNet) {
	if len(n.held) == 0 {
		return
	}
	i := 0
	if !a.fifo || a.rng.IntN(5) == 0 {
		i = a.rng.IntN(len(n.held))
	}
	n.deliver(i)
}

// fireRandom fires a random scheduled timeout of an honest core. It returns false if there is none.
func (a *lpAdv) fireRandom(n *lpNet) bool {
	type at struct{ core, i int }
	var all []at
	for _, c := range n.ids {
		for i := range n.nodes[c].timers {
			all = append(all, at{c, i})
		}
	}
	if len(all) == 0 {
		return false
	}
	t := all[a.rng.IntN(len(all))]
	n.fireTimer(t.core, t.i)
	return true
}

// block returns a block of height h for a Byzantine message: often a block that an
// honest core sent for the round, else one of the three valid blocks, the invalid
// block, or the block of an honest proposer.
func (a *lpAdv) block(n *lpNet, h types.Height, r types.Round) lpBlock {
	tags := []byte{1, 2, 3, lpBadTag, 0x10, 0x11, 0x12, 0x13}
	var seen []lpBlock
	for _, t := range tags {
		b := n.blocks.get(h, t)
		for _, v := range n.seen[[2]int32{int32(h), int32(r)}] {
			if v == b.val {
				seen = append(seen, b)
			}
		}
	}
	if len(seen) > 0 && a.rng.IntN(100) < 60 {
		return seen[a.rng.IntN(len(seen))]
	}
	return n.blocks.get(h, tags[a.rng.IntN(len(tags))])
}

// byzMessage gives a proposal or a vote of the Byzantine validator to a subset of the honest cores.
func (a *lpAdv) byzMessage(n *lpNet) {
	h := types.Height(1)
	for _, c := range n.ids {
		h = max(h, n.nodes[c].m.Height())
	}
	if a.rng.IntN(10) == 0 {
		h++ // a message of the next height, before the honest cores start it
	}
	r := types.Round(a.rng.IntN(lpRMax + 1))
	if a.rng.IntN(100) < 60 { // a round of an honest core
		r = min(n.nodes[n.ids[a.rng.IntN(len(n.ids))]].m.round+types.Round(a.rng.IntN(2)), lpRMax)
	}
	var in Input
	if (Proposer(n.vs, h, r) == types.ValidatorIndex(a.byz) && a.rng.IntN(100) < 50) || a.rng.IntN(100) < 4 {
		vr := types.NoRound
		if r > 0 && a.rng.IntN(100) < 40 {
			vr = types.Round(a.rng.IntN(int(r)))
		}
		in = lpPropIn(h, r, types.ValidatorIndex(a.byz), vr, a.block(n, h, r))
	} else {
		val := a.block(n, h, r).val
		if a.rng.IntN(100) < 15 {
			val = types.Value{}
		}
		kind := types.KindPrevote + types.Kind(a.rng.IntN(2))
		in = lpVoteIn(kind, h, r, a.byz, val)
	}
	var to []int
	for _, c := range n.ids {
		if a.rng.IntN(2) == 0 {
			to = append(to, c)
		}
	}
	if len(to) == 0 || a.rng.IntN(3) == 0 {
		to = n.ids
	}
	for _, c := range to {
		n.byzSend(c, in)
	}
}

// AC-03 (a): at least 1000 seeds, the schedule oracles hold, and the counts are not 0.
// AC-03 (b): one seed run two times gives the same steps and actions.
func TestLP_AC03_RandomSchedules(t *testing.T) {
	first, last := uint64(1), uint64(lpSchedSeeds)
	if *lpSched > 0 {
		first, last = uint64(*lpSched), uint64(*lpSched)
	}
	t.Logf("AC-03: seeds %d..%d, up to %d steps each; repeat one: go test -run TestLP_AC03 -lp.sched=<seed> ./internal/consensus", first, last, lpSchedSteps)
	var counts lpCounts
	var decRound1, decAfterEquiv, decisions int
	var byz [4]int
	for seed := first; seed <= last; seed++ {
		n := runSchedule(t, seed, &counts)
		if n.err != nil {
			t.Fatal(n.err)
		}
		decRound1 += n.decRound1
		decAfterEquiv += n.decAfterEquiv
		decisions += len(n.decs)
		byz[seed%4]++
	}
	t.Logf("AC-03 counts: %v, decisions %d, in a round >= 1 %d, after a Byzantine equivocation %d, Byzantine index %v", counts, decisions, decRound1, decAfterEquiv, byz)
	if *lpSched > 0 {
		return
	}
	if counts.lockSet == 0 || counts.lockMoved == 0 || counts.nilLock == 0 || counts.line29 == 0 || decRound1 == 0 || decAfterEquiv == 0 {
		t.Errorf("non-vacuity: a count is 0")
	}
	for i, c := range byz {
		if c == 0 {
			t.Errorf("the Byzantine index %d never occurs", i)
		}
	}
}

func TestLP_AC03b_SameSeedSameSteps(t *testing.T) {
	for seed := uint64(1); seed <= 8; seed++ {
		a := runSchedule(t, seed, &lpCounts{})
		b := runSchedule(t, seed, &lpCounts{})
		if a.err != nil || b.err != nil {
			t.Fatalf("seed %d: %v %v", seed, a.err, b.err)
		}
		if len(a.steps) == 0 || !reflect.DeepEqual(a.steps, b.steps) {
			t.Fatalf("seed %d: two runs give different steps or actions (%d, %d steps)", seed, len(a.steps), len(b.steps))
		}
	}
}
