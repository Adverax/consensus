package consensus

import (
	"fmt"
	"testing"

	"github.com/adverax/consensus/internal/types"
)

// AC-04 of lock-properties: named adversarial schedules, one for each lock rule
// shape. The steps are written in each test. Height 1 is used: proposer(1, r) is
// validator r mod 4. The oracles of AC-03 (LP-1..LP-7, Agreement, no honest
// equivocation, lock lemma) run at each step of each schedule.

// lpVote is a predicate for the held messages: a vote of kind in round r.
func lpVote(kind types.Kind, r types.Round) func(lpMsg) bool {
	return func(m lpMsg) bool {
		v, ok := m.vote()
		return ok && v.Kind == kind && v.Round == r
	}
}

func lpProposalMsg(m lpMsg) bool { _, ok := m.proposal(); return ok }

func lpAnd(fs ...func(lpMsg) bool) func(lpMsg) bool {
	return func(m lpMsg) bool {
		for _, f := range fs {
			if !f(m) {
				return false
			}
		}
		return true
	}
}

func lpFrom(ids ...int) func(lpMsg) bool {
	return func(m lpMsg) bool {
		for _, i := range ids {
			if m.from == i {
				return true
			}
		}
		return false
	}
}

func lpTo(ids ...int) func(lpMsg) bool {
	return func(m lpMsg) bool {
		for _, i := range ids {
			if m.to == i {
				return true
			}
		}
		return false
	}
}

// partition delivers the held messages inside each side, and fires the scheduled
// timeouts, until no message of one side waits and no core has a timeout.
// The messages between the sides stay held.
func (n *lpNet) partition(side func(core int) int) {
	n.t.Helper()
	same := func(m lpMsg) bool { return side(m.from) == side(m.to) }
	for {
		n.flush(same)
		if !n.fireEarliest() {
			break
		}
	}
	n.must()
}

func (n *lpNet) wantLock(core int, r types.Round, v lpBlock) {
	n.t.Helper()
	m := n.nodes[core].m
	if m.lockedRound != r || m.lockedBlock == nil || types.ValueOf(m.lockedBlock.Hash()) != v.val {
		n.t.Fatalf("core %d: lock round %d (block set %v), want round %d", core, m.lockedRound, m.lockedBlock != nil, r)
	}
}

func (n *lpNet) wantSent(core int, r types.Round, kind types.Kind, val types.Value) {
	n.t.Helper()
	if got, ok := n.sentBy(core, 1, r, kind); !ok || got != val {
		n.t.Fatalf("core %d, round %d, kind %d: sent %s (sent at all: %v), want %s", core, r, kind, lpShort(got), ok, lpShort(val))
	}
}

func lpShort(v types.Value) string {
	if !v.Present {
		return "nil"
	}
	return fmt.Sprintf("id(%x)", v.Hash[:3])
}

func lpRounds(decs []lpDecision) []string {
	var out []string
	for _, d := range decs {
		out = append(out, fmt.Sprintf("core %d round %d", d.core, d.r))
	}
	return out
}

func (n *lpNet) wantNoDecision() {
	n.t.Helper()
	if len(n.decs) != 0 {
		n.t.Fatalf("an honest core decided: %v", lpRounds(n.decs))
	}
}

// byzSendAll gives a Byzantine message to the honest cores.
func (n *lpNet) byzSendAll(in Input, to ...int) {
	n.t.Helper()
	for _, c := range to {
		n.byzSend(c, in)
	}
	n.must()
}

// AC-04 (a): S-F1 split. The Byzantine proposer of (1, 0) is validator 0. It
// sends v to core 1 and w to cores 2 and 3, its prevote id(w) only to cores 2
// and 3, and nil precommits to all. No honest core decides in round 0. Then it is silent and all
// messages arrive: the 3 honest cores decide the same block within the limit of A-04.
func TestLP_AC04a_SplitProposal(t *testing.T) {
	var counts lpCounts
	n := newLPNet(t, 0, 1, &counts)
	v, w := n.blocks.get(1, 1), n.blocks.get(1, 2)
	n.start()
	n.byzSendAll(lpPropIn(1, 0, 0, types.NoRound, v), 1)
	n.byzSendAll(lpPropIn(1, 0, 0, types.NoRound, w), 2, 3)
	n.byzSendAll(lpVoteIn(types.KindPrevote, 1, 0, 0, w.val), 2, 3)
	n.byzSendAll(lpVoteIn(types.KindPrecommit, 1, 0, 0, types.Value{}), 1, 2, 3)
	n.flush(lpAll)
	n.must()
	n.wantNoDecision()
	n.wantLock(2, 0, w) // the two cores with w lock it; core 1 does not
	n.wantLock(3, 0, w)
	if n.nodes[1].m.lockedRound != types.NoRound {
		t.Fatal("core 1 locked in round 0")
	}
	rh := n.settle(1)
	n.wantDecisionIn(1, rh)
	t.Logf("highest round at the heal %d, decisions: %v", rh, lpRounds(n.decs))
	// The worst case of the contract review (rounds 4 and 5): the core X that gets v (core 1) is
	// proposer(1, 1), so that the proposer of round 1 holds a proposal that differs from the block w
	// that the other two cores locked. All three honest cores decide in round 2.
	if Proposer(n.vs, 1, 1) != 1 {
		t.Fatalf("the core that gets v is not proposer(1, 1) (the proposer is %d)", Proposer(n.vs, 1, 1))
	}
	if len(n.decs) != 3 {
		t.Fatalf("%d decisions, want 3", len(n.decs))
	}
	for _, d := range n.decs {
		if d.r != 2 {
			t.Fatalf("core %d decided in round %d, want round 2", d.core, d.r)
		}
	}
}

// LP-C-22 (contract review round 4) and RISK-24: the Byzantine proposer of (1, 0) sends v to core 1 (X)
// and w to cores 2 and 3 (Y, Z); its prevote id(v) to X and its prevote id(w) to Y and Z; nil precommits.
// X keeps the prevote id(v) first. After C1 r17 inv. 4, X stores the relayed prevote id(w) as a conflicting
// vote once f+1 = 2 other validators have a prevote id(w) at X, so X can hold 3 prevotes id(w) of round 0.
// Then all messages arrive with the C2 retransmission (settle). The schedule oracles hold (Agreement, no honest
// equivocation, the lock lemma, LP-1..LP-7), and the three honest cores decide w in round 2 (design-note
// section 5). AC-06 of vote-conflicts.
func TestLP_AC03c_ConflictingByzantinePrevoteSafety(t *testing.T) {
	var counts lpCounts
	n := newLPNet(t, 0, 1, &counts)
	v, w := n.blocks.get(1, 1), n.blocks.get(1, 2)
	n.start()
	n.byzSendAll(lpPropIn(1, 0, 0, types.NoRound, v), 1)
	n.byzSendAll(lpPropIn(1, 0, 0, types.NoRound, w), 2, 3)
	n.byzSendAll(lpVoteIn(types.KindPrevote, 1, 0, 0, v.val), 1)
	n.byzSendAll(lpVoteIn(types.KindPrevote, 1, 0, 0, w.val), 2, 3)
	n.byzSendAll(lpVoteIn(types.KindPrecommit, 1, 0, 0, types.Value{}), 1, 2, 3)
	// Setup check, as a compare of first votes (design-note section 7, item 5): the first stored Byzantine
	// prevote of round 0 is id(v) at core 1 and id(w) at cores 2 and 3.
	first := func(core int) types.Value {
		got := storedValues(n.nodes[core].m, types.KindPrevote, 0, 0)
		if len(got) == 0 {
			t.Fatalf("setup: core %d stored no prevote of Byzantine validator 0 in round 0", core)
		}
		return got[0]
	}
	if first(1) != v.val || first(2) != w.val || first(3) != w.val {
		t.Fatalf("setup: first Byzantine prevotes of round 0 at cores 1, 2, 3 are %s %s %s, want id(v) id(w) id(w)",
			lpShort(first(1)), lpShort(first(2)), lpShort(first(3)))
	}
	if !n.accEquivocated[1] {
		t.Fatal("the schedule does not make two honest cores keep different first Byzantine votes (setup wrong)")
	}
	rh := n.settle(1)
	n.wantDecisionIn(1, rh)
	if len(n.decs) != 3 {
		t.Fatalf("%d decisions, want 3", len(n.decs))
	}
	for _, d := range n.decs {
		if d.hash != w.val.Hash || d.r != 2 {
			t.Errorf("core %d decided %x in round %d, want block w in round 2", d.core, d.hash[:4], d.r)
		}
	}
	// After the decisions the cores stay at height 1: core 1 keeps both Byzantine prevotes of round 0.
	got := map[types.Value]bool{}
	for _, sv := range n.nodes[1].m.KnownVotes() {
		if x := sv.Vote; x.Validator == 0 && x.Round == 0 && x.Kind == types.KindPrevote {
			got[x.Value] = true
		}
	}
	if !got[v.val] || !got[w.val] || len(got) != 2 {
		t.Errorf("KnownVotes of core 1 holds the Byzantine prevotes %v, want id(v) and id(w)", got)
	}
}

// AC-04 (b): fork attempt against a lock (line 23). Byzantine validator 1 is
// proposer(1, 1). Core 0 decides v in round 0 and core 2 locks v. Core 3 gets no
// message of cores 0 and 2. The Byzantine proposer then sends w with valid round -1
// to cores 2 and 3 and its prevote and precommit id(w) to all.
func TestLP_AC04b_ForkAgainstLock(t *testing.T) {
	var counts lpCounts
	n := newLPNet(t, 1, 1, &counts)
	v, w := n.blocks.get(1, 0x10), n.blocks.get(1, 2)
	pre0 := lpVote(types.KindPrevote, 0)
	n.start() // core 0 proposes v
	n.flush(lpAnd(lpProposalMsg, lpTo(2)))
	n.flush(lpAnd(pre0, lpFrom(0, 2), lpTo(0, 2)))
	n.byzSendAll(lpVoteIn(types.KindPrevote, 1, 0, 1, v.val), 0, 2) // cores 0 and 2 lock v and precommit v
	n.wantLock(0, 0, v)
	n.wantLock(2, 0, v)
	n.flush(lpAnd(lpVote(types.KindPrecommit, 0), lpFrom(0, 2), lpTo(0, 2)))
	n.byzSendAll(lpVoteIn(types.KindPrecommit, 1, 0, 1, v.val), 0)         // core 0 has the precommits of 0, 2, 1
	n.byzSendAll(lpVoteIn(types.KindPrecommit, 1, 0, 1, types.Value{}), 2) // core 2 has 3 precommits, not 3 for v
	if len(n.decs) != 1 || n.decs[0].core != 0 || n.decs[0].r != 0 || n.decs[0].hash != v.val.Hash {
		t.Fatalf("want core 0 to decide v in round 0, decisions %v", lpRounds(n.decs))
	}
	// Cores 2 and 3 go to round 1: core 2 by its timeoutPrecommit, core 3 by timeoutPropose and the round skip.
	n.fire(2, 0, StepPrecommit)
	n.fire(3, 0, StepPropose)
	n.wantLock(2, 0, v)
	prop := lpPropIn(1, 1, 1, types.NoRound, w)
	n.byzSendAll(prop, 2, 3)
	for _, kind := range []types.Kind{types.KindPrevote, types.KindPrecommit} {
		n.byzSendAll(lpVoteIn(kind, 1, 1, 1, w.val), 0, 2, 3)
	}
	n.wantSent(2, 1, types.KindPrevote, types.Value{}) // the lock holds against w
	n.flush(lpAnd(lpVote(types.KindPrevote, 1), lpFrom(2), lpTo(3)))
	if n.nodes[3].m.round != 1 {
		t.Fatalf("core 3 is in round %d, want the round skip to round 1", n.nodes[3].m.round)
	}
	r1 := func(m lpMsg) bool {
		if v, ok := m.vote(); ok {
			return v.Round == 1
		}
		p, _ := m.proposal()
		return p.Round == 1
	}
	n.flush(r1)
	n.fire(2, 1, StepPrevote)
	n.fire(3, 1, StepPrevote)
	n.flush(r1)
	n.must()
	for _, s := range n.sends {
		if s.kind == types.KindPrecommit && s.val == w.val {
			t.Fatalf("honest core %d precommitted w in round %d", s.core, s.r)
		}
	}
	for _, d := range n.decs {
		if d.hash == w.val.Hash {
			t.Fatalf("core %d decided w", d.core)
		}
	}
	if err := n.endCheck(); err != nil {
		t.Fatal(err)
	}
}

// lpPropRound is a predicate for the held messages: a proposal of round r.
func lpPropRound(r types.Round) func(lpMsg) bool {
	return func(m lpMsg) bool {
		p, ok := m.proposal()
		return ok && p.Round == r
	}
}

// lpLockedOnV is the common start of (c) and (d): three honest Machines (0, 1, 3)
// and Byzantine validator 2 (proposer(1, 2)). Core A = 3 locks v (the block of
// core 0) at round 0, with the prevote id(v) of validator 2. Cores 0 and 1 do not
// lock. No core decides. All honest cores go to round 1 by their timeouts. Core 1
// is proposer(1, 1): it proposes its own block w (valid round -1), which waits in held.
func lpLockedOnV(t *testing.T, n *lpNet, v lpBlock) {
	t.Helper()
	n.start()                                                    // core 0 proposes v
	n.flush(lpAnd(lpProposalMsg, lpTo(3)))                       // A prevotes v; core 1 gets no proposal
	n.fire(1, 0, StepPropose)                                    // core 1: prevote nil
	n.flush(lpVote(types.KindPrevote, 0))                        // prevotes of 0, 1, 3 reach all honest cores: no quorum for v
	n.byzSendAll(lpVoteIn(types.KindPrevote, 1, 0, 2, v.val), 3) // A: 2f+1 prevotes id(v): lock
	n.wantLock(3, 0, v)
	n.fire(0, 0, StepPrevote) // nil precommit
	n.fire(1, 0, StepPrevote) // nil precommit
	n.flush(lpVote(types.KindPrecommit, 0))
	for _, c := range []int{0, 1, 3} {
		n.fire(c, 0, StepPrecommit) // round 1
	}
	n.wantNoDecision()
	for _, c := range []int{0, 1, 3} {
		if n.nodes[c].m.round != 1 {
			t.Fatalf("core %d is in round %d, want 1", c, n.nodes[c].m.round)
		}
	}
	n.wantLock(3, 0, v)
	for _, c := range []int{0, 1} {
		if n.nodes[c].m.lockedRound != types.NoRound {
			t.Fatalf("core %d locked in round 0", c)
		}
	}
}

// AC-04 (c): a lock that a proposal with a valid round releases (line 29). Three
// honest Machines (0, 1, 3), Byzantine validator 2. Core A = 3 is locked on v at
// round 0. In round 1, 2f+1 prevotes id(w) occur (cores 0 and 1 and validator 2), and A
// does not lock w (it is at step precommit after its prevote timeout). In round 2,
// the Byzantine proposer sends w with valid round 1 to A at step propose: A prevotes id(w).
func TestLP_AC04c_LockReleased(t *testing.T) {
	var counts lpCounts
	n := newLPNet(t, 2, 1, &counts)
	v, w := n.blocks.get(1, 0x10), n.blocks.get(1, 0x11)
	lpLockedOnV(t, n, v)
	n.flush(lpPropRound(1))                            // cores 0 and 1 prevote w; A is locked on v
	n.wantSent(3, 1, types.KindPrevote, types.Value{}) // line 23: locked on v
	n.wantSent(0, 1, types.KindPrevote, w.val)
	n.wantSent(1, 1, types.KindPrevote, w.val)
	n.flush(lpVote(types.KindPrevote, 1))
	n.fire(3, 1, StepPrevote)                                    // precommit nil, step precommit
	n.byzSendAll(lpVoteIn(types.KindPrevote, 1, 1, 2, w.val), 3) // 2f+1 prevotes id(w) at step precommit
	n.wantLock(3, 0, v)                                          // not locked on w
	if m := n.nodes[3].m; m.validRound != 1 {
		t.Fatalf("validRound %d, want 1", m.validRound)
	}
	n.fire(0, 1, StepPrevote) // nil precommit
	n.fire(1, 1, StepPrevote) // nil precommit
	n.flush(lpVote(types.KindPrecommit, 1))
	n.fire(3, 1, StepPrecommit) // A: round 2, step propose
	if m := n.nodes[3].m; m.round != 2 || m.step != StepPropose {
		t.Fatalf("core 3: round %d, step %d, want round 2 at step propose", m.round, m.step)
	}
	n.byzSendAll(lpPropIn(1, 2, 2, 1, w), 3)
	n.wantSent(3, 2, types.KindPrevote, w.val)
	n.wantLock(3, 0, v)
	if err := n.endCheck(); err != nil {
		t.Fatal(err)
	}
	if counts.line29 == 0 || counts.nilLock == 0 {
		t.Errorf("the schedule did not reach line 23 and line 29: %v", counts)
	}
}

// AC-04 (d): a lock moves to a higher round (lines 36-43). Three honest Machines
// (0, 1, 3), Byzantine validator 2. Core A = 3 is locked on v at round 0. In round 1
// the valid proposal of w (from core 1) and 2f+1 prevotes id(w) (cores 0 and 1 and
// validator 2) reach A at step prevote.
func TestLP_AC04d_LockMoves(t *testing.T) {
	var counts lpCounts
	n := newLPNet(t, 2, 1, &counts)
	v, w := n.blocks.get(1, 0x10), n.blocks.get(1, 0x11)
	lpLockedOnV(t, n, v)
	n.flush(lpPropRound(1))
	n.wantSent(3, 1, types.KindPrevote, types.Value{}) // step prevote
	n.flush(lpVote(types.KindPrevote, 1))
	n.byzSendAll(lpVoteIn(types.KindPrevote, 1, 1, 2, w.val), 3)
	n.wantLock(3, 1, w)
	n.wantSent(3, 1, types.KindPrecommit, w.val)
	if counts.lockMoved != 1 {
		t.Errorf("lock moves %d, want 1", counts.lockMoved)
	}
	if err := n.endCheck(); err != nil {
		t.Fatal(err)
	}
}

// AC-04 (e): the valid value is carried (lines 15-16, 28-30, 42-43). Validator 3 is Byzantine.
// Core 0 proposes v in round 0. Core 1 (P) is at step precommit when it gets the proposal and the
// prevotes id(v) of 0, 2 and 3: it sets the valid value and no lock. Cores 0 and 2 lock v. No core decides.
// Validator 3 sends only that prevote. Core 1 is proposer(1, 1): it proposes v with valid round 0.
func TestLP_AC04e_ValidValueCarried(t *testing.T) {
	var counts lpCounts
	n := newLPNet(t, 3, 1, &counts)
	v := n.blocks.get(1, 0x10)
	pre0 := lpVote(types.KindPrevote, 0)
	n.start()                                   // core 0 proposes v
	n.flush(lpAnd(lpProposalMsg, lpTo(2)))      // core 2 prevotes v; core 1 gets no proposal
	n.fire(1, 0, StepPropose)                   // core 1: nil prevote
	n.flush(lpAnd(pre0, lpTo(1), lpFrom(0, 2))) // core 1: 3 prevotes, any value
	n.fire(1, 0, StepPrevote)                   // core 1: nil precommit, step precommit
	n.byzSendAll(lpVoteIn(types.KindPrevote, 1, 0, 3, v.val), 0, 1, 2)
	n.flush(lpAnd(pre0, lpFrom(0, 2), lpTo(0, 2))) // cores 0 and 2 lock v
	n.flush(lpAnd(lpProposalMsg, lpTo(1)))         // core 1: proposal at step precommit
	n.wantLock(0, 0, v)
	n.wantLock(2, 0, v)
	if m := n.nodes[1].m; m.lockedRound != types.NoRound || m.validRound != 0 || m.validBlock == nil || types.ValueOf(m.validBlock.Hash()) != v.val {
		t.Fatalf("core 1: lock round %d, valid round %d: want a valid value v without a lock", m.lockedRound, m.validRound)
	}
	n.flush(lpVote(types.KindPrecommit, 0))
	n.must()
	n.wantNoDecision()
	rh := n.settle(1)
	n.wantDecisionIn(1, rh)
	found := false
	for _, p := range n.own[1] {
		pp := p.Proposal.Proposal
		found = found || (pp.Round == 1 && pp.ValidRound == 0 && pp.Value == v.val.Hash)
	}
	if !found {
		t.Fatal("core 1 did not propose v with valid round 0 in round 1")
	}
	n.wantSent(0, 1, types.KindPrevote, v.val) // the locked cores prevote v by line 29
	n.wantSent(2, 1, types.KindPrevote, v.val)
	for _, d := range n.decs {
		if d.hash != v.val.Hash {
			t.Fatalf("core %d decided another block than v", d.core)
		}
	}
}

// AC-04 (f): a hidden lock across a 2-2 partition (S-F5), no Byzantine validator.
// Core A = 1 locks v in round 0. The other three cores get no 2f+1 prevotes id(v)
// and go to round 1 by timeouts. A 2-2 partition holds the messages between the
// groups {0, 1} and {2, 3}, while the cores fire their timeouts. After the heal all messages arrive.
func TestLP_AC04f_HiddenLock(t *testing.T) {
	var counts lpCounts
	n := newLPNet(t, -1, 1, &counts)
	v := n.blocks.get(1, 0x10)
	n.start()                                 // core 0 proposes v
	n.flush(lpAnd(lpProposalMsg, lpTo(1, 2))) // core 3 gets no proposal
	n.fire(3, 0, StepPropose)                 // core 3: nil prevote
	n.flush(func(m lpMsg) bool {              // the prevotes of round 0 that A needs, and 2 prevotes (v, v or nil) for each other core
		if !lpVote(types.KindPrevote, 0)(m) {
			return false
		}
		return (m.to == 1 && m.from != 3) || (m.to == 0 && m.from != 2) || (m.to == 2 && m.from != 1) || (m.to == 3 && m.from != 1)
	})
	n.wantLock(1, 0, v)
	for _, c := range []int{0, 2, 3} {
		n.fire(c, 0, StepPrevote) // nil precommit
	}
	n.flush(lpAnd(lpVote(types.KindPrecommit, 0), lpFrom(0, 2, 3), lpTo(0, 2, 3)))
	for _, c := range []int{0, 2, 3} {
		n.fire(c, 0, StepPrecommit) // round 1, no lock
	}
	for _, c := range []int{0, 2, 3} {
		if m := n.nodes[c].m; m.round != 1 || m.lockedRound != types.NoRound {
			t.Fatalf("core %d: round %d, lock round %d, want round 1 and no lock", c, m.round, m.lockedRound)
		}
	}
	n.partition(func(core int) int { return core / 2 }) // groups {0, 1} and {2, 3}
	n.wantNoDecision()
	if n.hasTimers() || n.maxRound() <= n.nodes[1].m.lockedRound {
		t.Fatalf("after the partition: timers %v, highest round %d, lock round of A %d", n.hasTimers(), n.maxRound(), n.nodes[1].m.lockedRound)
	}
	n.wantLock(1, 0, v)
	rh := n.settle(1)
	n.wantDecisionIn(1, rh)
	t.Logf("highest round at the heal %d, decisions: %v", rh, lpRounds(n.decs))
}
