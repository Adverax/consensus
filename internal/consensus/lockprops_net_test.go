package consensus

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/adverax/consensus/internal/types"
)

// The test loop of AC-03 and AC-04 (lock-properties): honest Machines, with
// the Byzantine validator made by the test. The loop has no goroutines, no
// timers and no wall-clock time (C-03). The cores do not check signatures (the
// node does, C1 inv. 2), so the messages carry none.
//
// An honest core gets its own sends back as inputs at once (as the node does).
// A send to another honest core waits in `held`, until the test (the adversary)
// delivers it, in any order, or never. A timeout fires only if the core
// scheduled it, when the adversary decides.

var lpCfg = Config{
	ProposeBase: time.Second, ProposeDelta: 500 * time.Millisecond,
	PrevoteBase: time.Second, PrevoteDelta: 500 * time.Millisecond,
	PrecommitBase: time.Second, PrecommitDelta: 500 * time.Millisecond,
}

type lpMsg struct {
	from, to int
	in       Input
}

func (m lpMsg) vote() (types.Vote, bool) {
	v, ok := m.in.(VoteIn)
	return v.Vote.Vote, ok
}

func (m lpMsg) proposal() (types.Proposal, bool) {
	p, ok := m.in.(ProposalIn)
	return p.Proposal.Proposal, ok
}

type lpTimer struct {
	at  time.Duration
	seq int
	in  TimeoutIn
}

type lpNode struct {
	m      *Machine
	o      *lpOracle
	timers []lpTimer
}

// lpStep is one call of a core, for the repeat check of AC-03 (b).
type lpStep struct {
	core int
	in   Input
	acts []Action
}

type lpSend struct {
	core int
	h    types.Height
	r    types.Round
	kind types.Kind
	val  types.Value
}

type lpDecision struct {
	core int
	h    types.Height
	r    types.Round
	hash types.Hash
}

type lpNet struct {
	t     *testing.T
	vs    types.ValidatorSet
	nodes map[int]*lpNode
	ids   []int // honest validators, ascending
	byz   int   // the Byzantine validator, -1 for none
	maxH  types.Height

	held []lpMsg
	now  time.Duration
	seq  int

	own    map[int][]ProposalIn // own proposals of each honest core
	sends  []lpSend             // all honest sends
	sent   map[lpSend]types.Value
	decs   []lpDecision
	seen   map[[2]int32][]types.Value // values of the honest sends of (height, round)
	blocks lpBlocks
	steps  []lpStep

	byzVals       map[[3]int32][]types.Value // values that the Byzantine validator sent for (height, round, kind)
	equivocated   map[types.Height]bool
	decRound1     int // decisions in a round >= 1
	decAfterEquiv int // decisions after the Byzantine validator sent two different proposals or votes for one (h, r, kind)

	// accFirst is the first kept value of the Byzantine validator at each honest core for (core, height, round, kind).
	// accByz are the distinct first values per (height, round, kind). Two values for one key: two honest cores kept
	// different first Byzantine messages of one (h, r, kind) (LP-R1-06, T-05).
	accFirst        map[[4]int32]types.Value
	accByz          map[[3]int32][]types.Value
	accEquivocated  map[types.Height]bool
	decAfterAccEqui int // decisions at a height after two honest cores accepted different Byzantine messages of one (h, r, kind)

	earlyTimeouts int // unscheduled timeouts that the adversary gave (A-02)
	earlyActed    int // of them, the timeouts after which the core acted

	// sign is off by default. When on, each own vote of a core is signed with the key of its validator, and each
	// Byzantine input with the key of the Byzantine validator (AC-10 (b): VerifyCommit on a real commit).
	sign bool

	err error
}

// signVote returns the vote with a real signature of its validator.
func (n *lpNet) signVote(sv types.SignedVote) types.SignedVote {
	out, err := types.SignVote(key(int(sv.Vote.Validator)), chain, sv.Vote)
	if err != nil {
		n.fail("sign vote: %v", err)
		return sv
	}
	return out
}

// signProposal returns the proposal with a real signature of its validator.
func (n *lpNet) signProposal(sp types.SignedProposal) types.SignedProposal {
	out, err := types.SignProposal(key(int(sp.Proposal.Validator)), chain, sp.Proposal)
	if err != nil {
		n.fail("sign proposal: %v", err)
		return sp
	}
	return out
}

// newLPNet makes the honest cores (all validators except byz, which is -1 for none).
// The honest cores decide up to height maxH.
func newLPNet(t *testing.T, byz int, maxH types.Height, counts *lpCounts) *lpNet {
	n := &lpNet{t: t, vs: validators(4), nodes: map[int]*lpNode{}, byz: byz, maxH: maxH,
		own: map[int][]ProposalIn{}, sent: map[lpSend]types.Value{}, seen: map[[2]int32][]types.Value{}, blocks: lpBlocks{},
		byzVals: map[[3]int32][]types.Value{}, equivocated: map[types.Height]bool{},
		accFirst: map[[4]int32]types.Value{}, accByz: map[[3]int32][]types.Value{}, accEquivocated: map[types.Height]bool{}}
	for i := 0; i < 4; i++ {
		if i == byz {
			continue
		}
		m, _ := New(lpCfg, n.vs, types.ValidatorIndex(i), lpPorts{i}, nil)
		o := newLPOracle(n.vs, types.ValidatorIndex(i), counts)
		o.onAccept = func(h types.Height, r types.Round, kind types.Kind, from types.ValidatorIndex, val types.Value) {
			n.accepted(i, h, r, kind, from, val)
		}
		n.nodes[i] = &lpNode{m: m, o: o}
		n.ids = append(n.ids, i)
	}
	return n
}

// accepted is the oracle callback of the honest core `core` for a kept proposal or vote. It records the FIRST
// kept value of the Byzantine validator at each core for (height, round, kind). After C1 r17 a core can also
// keep a conflicting Byzantine vote; that does not count here (design-note section 7, item 5): the setup and the
// non-vacuity count need two cores with different first values.
func (n *lpNet) accepted(core int, h types.Height, r types.Round, kind types.Kind, from types.ValidatorIndex, val types.Value) {
	if int(from) != n.byz {
		return
	}
	k := [3]int32{int32(h), int32(r), int32(kind)}
	fk := [4]int32{int32(core), int32(h), int32(r), int32(kind)}
	if _, seen := n.accFirst[fk]; seen {
		return
	}
	n.accFirst[fk] = val
	if !slices.Contains(n.accByz[k], val) {
		n.accByz[k] = append(n.accByz[k], val)
		if len(n.accByz[k]) >= 2 {
			n.accEquivocated[h] = true
		}
	}
}

func (n *lpNet) start() {
	for _, i := range n.ids {
		n.call(i, StartHeight{H: 1})
	}
}

func (n *lpNet) fail(format string, args ...any) {
	if n.err == nil {
		n.err = fmt.Errorf(format, args...)
	}
}

// must stops a named schedule at the first violation.
func (n *lpNet) must() {
	n.t.Helper()
	if n.err != nil {
		n.t.Fatal(n.err)
	}
}

// call gives an input to an honest core, and carries out its actions: the
// own sends come back to the core, the others wait in held.
func (n *lpNet) call(core int, in Input) {
	queue := []Input{in}
	for len(queue) > 0 && n.err == nil {
		in := queue[0]
		queue = queue[1:]
		nd := n.nodes[core]
		acts, err := nd.o.handle(nd.m, in)
		n.steps = append(n.steps, lpStep{core, in, acts})
		if err != nil {
			n.fail("core %d: %v", core, err)
			return
		}
		for _, a := range acts {
			switch a := a.(type) {
			case SendProposal:
				pin := ProposalIn{Proposal: types.SignedProposal{Proposal: a.Proposal}, Block: a.Block}
				if n.sign {
					pin.Proposal = n.signProposal(pin.Proposal)
				}
				n.own[core] = append(n.own[core], pin)
				n.recordSend(lpSend{core, a.Proposal.Height, a.Proposal.Round, types.KindProposal, types.ValueOf(a.Proposal.Value)})
				queue = append(queue, pin)
				n.broadcast(core, pin)
			case SendVote:
				vin := VoteIn{Vote: types.SignedVote{Vote: a.Vote}}
				if n.sign {
					vin.Vote = n.signVote(vin.Vote)
				}
				n.recordSend(lpSend{core, a.Vote.Height, a.Vote.Round, a.Vote.Kind, a.Vote.Value})
				queue = append(queue, vin)
				n.broadcast(core, vin)
			case ScheduleTimeout:
				n.seq++
				nd.timers = append(nd.timers, lpTimer{n.now + a.Delay, n.seq, TimeoutIn{H: a.H, R: a.R, Step: a.Step}})
			case Decide:
				n.decide(lpDecision{core, a.H, a.R, a.Block.Hash()})
				if a.H < n.maxH {
					queue = append(queue, StartHeight{H: a.H + 1})
				}
			}
		}
	}
}

func (n *lpNet) broadcast(from int, in Input) {
	for _, to := range n.ids {
		if to != from {
			n.held = append(n.held, lpMsg{from, to, in})
		}
	}
}

// recordSend checks "no honest equivocation" and the lock lemma for a new send.
func (n *lpNet) recordSend(s lpSend) {
	k := lpSend{core: s.core, h: s.h, r: s.r, kind: s.kind}
	if old, ok := n.sent[k]; ok && old != s.val {
		n.fail("honest core %d sent two different messages of kind %d for height %d round %d", s.core, s.kind, s.h, s.r)
	}
	n.sent[k] = s.val
	n.sends = append(n.sends, s)
	sv := [2]int32{int32(s.h), int32(s.r)}
	if !slices.Contains(n.seen[sv], s.val) {
		n.seen[sv] = append(n.seen[sv], s.val)
	}
	if err := lemma([]lpSend{s}, n.decs); err != nil {
		n.fail("%v", err)
	}
}

// decide records a decision and checks Agreement and the lock lemma.
func (n *lpNet) decide(d lpDecision) {
	for _, e := range n.decs {
		if e.h == d.h && e.hash != d.hash {
			n.fail("Agreement: core %d decided another block than core %d at height %d", d.core, e.core, d.h)
		}
	}
	if d.r >= 1 {
		n.decRound1++
	}
	if n.equivocated[d.h] {
		n.decAfterEquiv++
	}
	if n.accEquivocated[d.h] {
		n.decAfterAccEqui++
	}
	n.decs = append(n.decs, d)
	if err := lemma(n.sends, []lpDecision{d}); err != nil {
		n.fail("%v", err)
	}
}

// lemma is the lock lemma (A-03): after an honest core decides v in round r at
// height h, no honest core sends a precommit id(w), w != v, at h in a round >= r.
func lemma(sends []lpSend, decs []lpDecision) error {
	for _, d := range decs {
		for _, s := range sends {
			if s.kind == types.KindPrecommit && s.h == d.h && s.r >= d.r && s.val.Present && s.val.Hash != d.hash {
				return fmt.Errorf("lock lemma: core %d decided in round %d at height %d, core %d sent a precommit for another block in round %d", d.core, d.r, d.h, s.core, s.r)
			}
		}
	}
	return nil
}

// endCheck is the end check of the schedule oracles.
func (n *lpNet) endCheck() error {
	if n.err != nil {
		return n.err
	}
	return lemma(n.sends, n.decs)
}

// byzSend gives a message of the Byzantine validator to an honest core.
func (n *lpNet) byzSend(to int, in Input) {
	var h types.Height
	var r types.Round
	var kind types.Kind
	var val types.Value
	if n.sign {
		switch x := in.(type) {
		case ProposalIn:
			x.Proposal = n.signProposal(x.Proposal)
			in = x
		case VoteIn:
			x.Vote = n.signVote(x.Vote)
			in = x
		}
	}
	switch in := in.(type) {
	case ProposalIn:
		p := in.Proposal.Proposal
		h, r, kind, val = p.Height, p.Round, types.KindProposal, types.ValueOf(p.Value)
	case VoteIn:
		v := in.Vote.Vote
		h, r, kind, val = v.Height, v.Round, v.Kind, v.Value
	}
	k := [3]int32{int32(h), int32(r), int32(kind)}
	if !slices.Contains(n.byzVals[k], val) {
		n.byzVals[k] = append(n.byzVals[k], val)
		if len(n.byzVals[k]) >= 2 {
			n.equivocated[h] = true
		}
	}
	n.call(to, in)
}

// flush delivers the held messages that ok accepts, in order, with the messages
// that the deliveries make, until none is left.
func (n *lpNet) flush(ok func(lpMsg) bool) {
	for n.err == nil {
		i := slices.IndexFunc(n.held, ok)
		if i < 0 {
			return
		}
		n.deliver(i)
	}
}

func (n *lpNet) deliver(i int) {
	m := n.held[i]
	n.held = slices.Delete(n.held, i, i+1)
	n.call(m.to, m.in)
}

func lpAll(lpMsg) bool { return true }

// fire fires the scheduled timeout (round r, step s) of an honest core.
func (n *lpNet) fire(core int, r types.Round, s Step) {
	n.t.Helper()
	nd := n.nodes[core]
	i := slices.IndexFunc(nd.timers, func(tm lpTimer) bool { return tm.in.R == r && tm.in.Step == s && tm.in.H == nd.m.Height() })
	if i < 0 {
		n.t.Fatalf("core %d has no scheduled timeout of round %d step %d", core, r, s)
	}
	n.fireTimer(core, i)
	n.must()
}

func (n *lpNet) fireTimer(core, i int) {
	nd := n.nodes[core]
	tm := nd.timers[i]
	nd.timers = slices.Delete(nd.timers, i, i+1)
	n.now = max(n.now, tm.at)
	n.call(core, tm.in)
}

func (n *lpNet) hasTimers() bool {
	for _, nd := range n.nodes {
		if len(nd.timers) > 0 {
			return true
		}
	}
	return false
}

// fireEarliest fires the scheduled timeout with the earliest time.
func (n *lpNet) fireEarliest() bool {
	core, idx := -1, -1
	for _, c := range n.ids {
		for i, tm := range n.nodes[c].timers {
			if core < 0 || tm.at < n.nodes[core].timers[idx].at || (tm.at == n.nodes[core].timers[idx].at && tm.seq < n.nodes[core].timers[idx].seq) {
				core, idx = c, i
			}
		}
	}
	if core < 0 {
		return false
	}
	n.fireTimer(core, idx)
	return true
}

func (n *lpNet) maxRound() types.Round {
	r := types.NoRound
	for _, c := range n.ids {
		r = max(r, n.nodes[c].m.round)
	}
	return r
}

func (n *lpNet) decided(h types.Height) bool {
	for _, c := range n.ids {
		if !slices.ContainsFunc(n.decs, func(d lpDecision) bool { return d.core == c && d.h == h }) {
			return false
		}
	}
	return true
}

// retransmit is the F-22 retransmission of C2: each honest core sends to the
// other honest cores its own proposals of the current height and KnownVotes().
// It does not relay the proposals of other validators.
func (n *lpNet) retransmit() {
	for _, from := range n.ids {
		m := n.nodes[from].m
		for _, p := range n.own[from] {
			if p.Proposal.Proposal.Height == m.Height() {
				n.broadcast(from, p)
			}
		}
		for _, v := range m.KnownVotes() {
			n.broadcast(from, VoteIn{Vote: v})
		}
	}
}

// settle is "All messages arrive" of AC-04: the loop delivers each held message
// and each new message before it fires any timeout, and before each timeout
// fires, the honest cores retransmit. It runs until all honest cores decided
// height h. It returns R_h of A-04: the highest round of an honest core when the
// last message that was held at the call is delivered.
func (n *lpNet) settle(h types.Height) types.Round {
	n.t.Helper()
	for k := len(n.held); k > 0 && n.err == nil; k-- {
		n.deliver(0)
	}
	rh := n.maxRound()
	n.flush(lpAll)
	for i := 0; !n.decided(h) && n.err == nil; i++ {
		if i > 2000 {
			n.t.Fatalf("no decision of height %d after 2000 timeouts (highest round %d)", h, n.maxRound())
		}
		n.retransmit()
		n.flush(lpAll)
		if n.decided(h) || !n.fireEarliest() {
			break
		}
		n.flush(lpAll)
	}
	n.must()
	if !n.decided(h) {
		n.t.Fatalf("stuck at height %d: no held message and no timeout, highest round %d", h, n.maxRound())
	}
	return rh
}

// wantDecisionIn checks that all honest cores decided the same block at height h in a round <= R_h + 2n (A-04).
func (n *lpNet) wantDecisionIn(h types.Height, rh types.Round) {
	n.t.Helper()
	limit := rh + types.Round(2*n.vs.N())
	var hash types.Hash
	for _, d := range n.decs {
		if d.h != h {
			continue
		}
		if hash == (types.Hash{}) {
			hash = d.hash
		}
		if d.hash != hash || d.r > limit {
			n.t.Fatalf("decision of core %d at height %d: round %d (limit %d), block %x (want %x)", d.core, h, d.r, limit, d.hash[:4], hash[:4])
		}
	}
	if err := n.endCheck(); err != nil {
		n.t.Fatal(err)
	}
}

// sentBy returns the sends of kind of an honest core in round r of height h.
func (n *lpNet) sentBy(core int, h types.Height, r types.Round, kind types.Kind) (types.Value, bool) {
	v, ok := n.sent[lpSend{core: core, h: h, r: r, kind: kind}]
	return v, ok
}
