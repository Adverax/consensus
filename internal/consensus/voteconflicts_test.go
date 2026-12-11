package consensus

// Tests of task vote-conflicts: C1 revision 17, inv. 4 (storage by (H, R, kind, validator, value), the f+1 store
// condition of a conflicting vote, the bound, the counts), inv. 6 (the Commit) and the KnownVotes comment.
// Expected results come from the C1 r17 text and Algorithm 1, not from the code. The test names carry the AC
// IDs of proven/tasks/vote-conflicts/goal.md (AC-06 is TestLP_AC03c_ConflictingByzantinePrevoteSafety).

import (
	"bytes"
	"fmt"
	"math/rand/v2"
	"reflect"
	"slices"
	"testing"

	chn "github.com/adverax/consensus/internal/chain"
	"github.com/adverax/consensus/internal/types"
)

// vc7 is a core unit of n = 7 (f = 2, quorum 5), height 1, driven with Handle only.
type vc7 struct {
	t *testing.T
	m *Machine
}

func newVC7(t *testing.T, self int) *vc7 {
	t.Helper()
	m, _ := New(cfg3, validators(7), types.ValidatorIndex(self), &recPorts{}, nil)
	m.Handle(StartHeight{H: 1})
	return &vc7{t: t, m: m}
}

func (c *vc7) vote(kind types.Kind, r types.Round, from int, val types.Value) []Action {
	c.t.Helper()
	return c.m.Handle(voteIn(c.t, kind, 1, r, from, val))
}

// storedValues returns the values of the stored votes of a validator for (round, kind), in store order.
func storedValues(m *Machine, kind types.Kind, r types.Round, from int) []types.Value {
	var out []types.Value
	for _, sv := range m.votes[voteKey{r, kind, types.ValidatorIndex(from)}] {
		out = append(out, sv.Vote.Value)
	}
	return out
}

// timerOf reports whether the actions hold ScheduleTimeout of the step in round r.
func timerOf(acts []Action, r types.Round, s Step) bool {
	return slices.ContainsFunc(timersOf(acts), func(x ScheduleTimeout) bool { return x.R == r && x.Step == s })
}

// toPrevoteStep gives timeoutPropose of round 0: the core is at step prevote with a nil prevote of its own.
func toPrevoteStep(t *testing.T, m *Machine) {
	t.Helper()
	if acts := m.Handle(TimeoutIn{H: 1, R: 0, Step: StepPropose}); len(sendsOf(acts)) != 1 {
		t.Fatalf("timeoutPropose: want the nil prevote, got %+v", acts)
	}
}

// AC-01 (a): line 36. Proposal x; validators 1, 2 prevote x; validator 0 prevotes g, then x (support 2): three
// different validators for x give the lock (x, 0) and the precommit id(x).
func TestVC_AC01a_Line36(t *testing.T) {
	x, g := valOf(bv), valOf(bw)
	c := newCore(t, 3)
	c.prop(0, types.NoRound, bv)
	c.prevote(0, 1, x)
	c.prevote(0, 2, x)
	c.prevote(0, 0, g)
	c.wantNoLocks("two prevotes for x and the first vote g")
	acts := c.prevote(0, 0, x)
	c.wantVotes("conflicting prevote x", acts, precom(0, x))
	c.wantLocks("lock", 0, &bv, 0, &bv)
}

// AC-01 (b): line 49. As (a) with precommits: Decide x with the entries of validators 0, 1, 2, one for each
// validator, in ascending order; VerifyCommit (C10) accepts it (AC-10 (a)).
func TestVC_AC01b_Line49(t *testing.T) {
	x, g := valOf(bv), valOf(bw)
	c := newCore(t, 3)
	c.prop(0, types.NoRound, bv)
	c.precommit(0, 1, x)
	c.precommit(0, 2, x)
	if d := decidesOf(c.precommit(0, 0, g)); len(d) != 0 {
		t.Fatalf("decision with 2 precommits for x: %+v", d)
	}
	ds := decidesOf(c.precommit(0, 0, x))
	if len(ds) != 1 {
		t.Fatalf("want Decide x, got %+v", ds)
	}
	checkCommit(t, ds[0], 0, bv, []types.ValidatorIndex{0, 1, 2}) // AC-10 (a): entries and signatures
	if !chn.VerifyCommit(validators(4), chain, 1, bv.Hash(), ds[0].Commit) {
		t.Fatalf("VerifyCommit refuses %+v", ds[0].Commit)
	}
}

// AC-01 (c): line 44, nil as the conflicting value. Step prevote; validators 1, 2 prevote nil; validator 0
// prevotes g, then nil: the nil precommit.
func TestVC_AC01c_Line44(t *testing.T) {
	g := valOf(bw)
	c := newCore(t, 3)
	toPrevoteStep(t, c.m)
	c.prevote(0, 1, nilV)
	c.prevote(0, 2, nilV)
	if s := sendsOf(c.prevote(0, 0, g)); len(s) != 0 {
		t.Fatalf("send after the first vote g: %+v", s)
	}
	c.wantVotes("conflicting nil prevote", c.prevote(0, 0, nilV), precom(0, nilV))
}

// AC-01 (d): line 28. Round 0 has no proposal and the prevotes of (a); the core goes to round 1 with the
// timeouts of round 0; the proposal of round 1 (proposer 1) with valid round 0 for x gives the prevote id(x).
func TestVC_AC01d_Line28(t *testing.T) {
	x, g := valOf(bv), valOf(bw)
	c := newCore(t, 3)
	toPrevoteStep(t, c.m)
	c.prevote(0, 1, x)
	c.prevote(0, 2, x)
	c.prevote(0, 0, g)
	c.prevote(0, 0, x) // no proposal in round 0: no lock
	c.wantNoLocks("no proposal in round 0")
	c.wantVotes("timeoutPrevote", c.timeout(0, StepPrevote), precom(0, nilV))
	c.timeout(0, StepPrecommit)
	c.wantState("round 1", StepPropose, 1)
	if proposerOf(1) != 1 {
		t.Fatalf("proposer(1, 1) is %d, want 1", proposerOf(1))
	}
	c.wantVotes("proposal with valid round 0", c.prop(1, 0, bv), pre(1, x))
}

// vc7Prevotes gives n = 7 the prevotes (or precommits) of (e) and (f): validators 1, 2, 3 vote x, validator 0
// votes g, then x (support 3 = f+1: stored). It returns the actions of the five inputs.
func vc7Votes(c *vc7, kind types.Kind, x, g types.Value) [][]Action {
	var out [][]Action
	for _, from := range []int{1, 2, 3} {
		out = append(out, c.vote(kind, 0, from, x))
	}
	out = append(out, c.vote(kind, 0, 0, g), c.vote(kind, 0, 0, x))
	return out
}

// AC-01 (e): line 34, n = 7 (quorum 5). 4 different validators have 5 stored prevotes: no timeoutPrevote.
// The fifth different validator (validator 4) schedules it.
func TestVC_AC01e_Line34(t *testing.T) {
	x, g := valOf(bv), valOf(bw)
	c := newVC7(t, 5)
	toPrevoteStep(t, c.m)
	for i, acts := range vc7Votes(c, types.KindPrevote, x, g) {
		if timerOf(acts, 0, StepPrevote) {
			t.Fatalf("input %d: timeoutPrevote scheduled with at most 4 different validators", i)
		}
	}
	if n := len(c.m.KnownVotes()); n != 5 { // validators 0 (twice), 1, 2, 3; the own vote is not fed back
		t.Fatalf("%d stored votes, want 5", n)
	}
	if !timerOf(c.vote(types.KindPrevote, 0, 4, x), 0, StepPrevote) {
		t.Fatal("no timeoutPrevote after the fifth different validator")
	}
}

// AC-01 (f): line 47, as (e) with precommits.
func TestVC_AC01f_Line47(t *testing.T) {
	x, g := valOf(bv), valOf(bw)
	c := newVC7(t, 5)
	for i, acts := range vc7Votes(c, types.KindPrecommit, x, g) {
		if timerOf(acts, 0, StepPrecommit) {
			t.Fatalf("input %d: timeoutPrecommit scheduled with at most 4 different validators", i)
		}
	}
	if !timerOf(c.vote(types.KindPrecommit, 0, 4, x), 0, StepPrecommit) {
		t.Fatal("no timeoutPrecommit after the fifth different validator")
	}
}

// AC-01 (g): line 55. Validator 0 sends two different prevotes of round 3; the second has support 0 and is
// refused: one different validator (< f+1) gives no round skip. A second validator does.
func TestVC_AC01g_Line55(t *testing.T) {
	x, g := valOf(bv), valOf(bw)
	c := newCore(t, 3)
	c.prevote(3, 0, g)
	mustNone(t, "second prevote of round 3, support 0", c.prevote(3, 0, x))
	if got := storedValues(c.m, types.KindPrevote, 3, 0); !reflect.DeepEqual(got, []types.Value{g}) {
		t.Fatalf("stored votes of validator 0 in round 3: %v, want the first vote only", got)
	}
	c.wantState("no round skip", StepPropose, 0)
	c.prevote(3, 1, x) // a second different validator
	c.wantState("round skip", StepPropose, 3)
}

// AC-02 (a), (b): n = 4. Validator 0 prevotes g; validator 1 prevotes x (support 1 = f): the prevote x of
// validator 0 is refused (no action, no state change, not kept). After validator 2 prevotes x (support 2 = f+1),
// the same vote is stored.
func TestVC_AC02ab_StoreCondition(t *testing.T) {
	x, g := valOf(bv), valOf(bw)
	c := newCore(t, 3)
	c.prevote(0, 0, g)
	c.prevote(0, 1, x)
	conflict := voteIn(t, types.KindPrevote, 1, 0, 0, x)
	snap, kv := c.m.snapshot(), c.m.KnownVotes()
	mustNone(t, "(a) support 1", c.m.Handle(conflict))
	if !reflect.DeepEqual(snap, c.m.snapshot()) || !reflect.DeepEqual(kv, c.m.KnownVotes()) {
		t.Fatal("(a) the refused vote changed the state")
	}
	c.prevote(0, 2, x)
	c.m.Handle(conflict) // (b) the same input again
	if got := storedValues(c.m, types.KindPrevote, 0, 0); !reflect.DeepEqual(got, []types.Value{g, x}) {
		t.Fatalf("(b) stored votes of validator 0: %v, want g and x", got)
	}
	if !slices.ContainsFunc(c.m.KnownVotes(), func(sv types.SignedVote) bool { return sv.Vote == conflict.Vote.Vote }) {
		t.Fatal("(b) KnownVotes does not contain the stored conflicting vote")
	}
}

// AC-02 (c): n = 7 (f = 2). Refused after 2 supporters, stored after 3.
func TestVC_AC02c_StoreConditionN7(t *testing.T) {
	x, g := valOf(bv), valOf(bw)
	c := newVC7(t, 6)
	c.vote(types.KindPrevote, 0, 0, g)
	c.vote(types.KindPrevote, 0, 1, x)
	c.vote(types.KindPrevote, 0, 2, x)
	c.vote(types.KindPrevote, 0, 0, x)
	if got := storedValues(c.m, types.KindPrevote, 0, 0); !reflect.DeepEqual(got, []types.Value{g}) {
		t.Fatalf("after 2 supporters: %v, want the first vote only", got)
	}
	c.vote(types.KindPrevote, 0, 3, x)
	c.vote(types.KindPrevote, 0, 0, x)
	if got := storedValues(c.m, types.KindPrevote, 0, 0); !reflect.DeepEqual(got, []types.Value{g, x}) {
		t.Fatalf("after 3 supporters: %v, want g and x", got)
	}
}

// AC-03 (a): n = 4. Validator 0 prevotes g (first); validators 1, 2 prevote x; validator 3 prevotes y. Then
// validator 0 prevotes x (support 2: stored), y (support 1: refused), z (no supporter: refused).
func TestVC_AC03a_BoundN4(t *testing.T) {
	x, g, y, z := valOf(bv), valOf(bw), valOf(bx), valOf(blockAt(1, 4))
	c := newCore(t, 3)
	c.prevote(0, 0, g)
	c.prevote(0, 1, x)
	c.prevote(0, 2, x)
	c.prevote(0, 3, y)
	for _, val := range []types.Value{x, y, z} {
		c.prevote(0, 0, val)
	}
	if got := storedValues(c.m, types.KindPrevote, 0, 0); !reflect.DeepEqual(got, []types.Value{g, x}) {
		t.Fatalf("stored votes of validator 0: %v, want g and x (2 = 1 + floor(3/2))", got)
	}
}

// AC-03 (b): n = 7. x and y each have 3 first votes of validators other than 0. Validator 0 sends g, x, y, z:
// g, x, y are stored and z is refused (3 = 1 + floor(6/3)).
func TestVC_AC03b_BoundN7(t *testing.T) {
	x, y, g, z := valOf(bv), valOf(bw), valOf(bx), valOf(blockAt(1, 4))
	c := newVC7(t, 6)
	for _, from := range []int{1, 2, 3} {
		c.vote(types.KindPrevote, 0, from, x)
	}
	for _, from := range []int{4, 5, 6} {
		c.vote(types.KindPrevote, 0, from, y)
	}
	for _, val := range []types.Value{g, x, y, z} {
		c.vote(types.KindPrevote, 0, 0, val)
	}
	if got := storedValues(c.m, types.KindPrevote, 0, 0); !reflect.DeepEqual(got, []types.Value{g, x, y}) {
		t.Fatalf("stored votes of validator 0: %v, want g, x, y", got)
	}
}

// vcBound checks the bound of C1 r17 inv. 4 (d) and the identity of each stored vote.
func vcBound(m *Machine, n int) error {
	bound := 1 + (n-1)/(m.vs.F()+1)
	for k, s := range m.votes {
		if len(s) > bound {
			return fmt.Errorf("%d stored votes of validator %d in (round %d, kind %d), bound %d", len(s), k.validator, k.round, k.kind, bound)
		}
		for i, sv := range s {
			v := sv.Vote
			if v.Round != k.round || v.Kind != k.kind || v.Validator != k.validator || v.Height != m.h {
				return fmt.Errorf("stored vote %+v under the key %+v", v, k)
			}
			for _, o := range s[:i] {
				if o.Vote.Value == v.Value {
					return fmt.Errorf("two stored votes with one value under the key %+v", k)
				}
			}
		}
	}
	return nil
}

// vcInputs are the values of the generators of AC-03 (c) and AC-09 (a): three blocks and nil.
type vcInputs struct {
	vs     types.ValidatorSet
	blocks [3]types.Block
	vals   [4]types.Value
}

var vcInputsOf = map[int]*vcInputs{} // by n; the values never change (key derivation and hashes are slow under -race)

func newVCInputs(n int) *vcInputs {
	if g, ok := vcInputsOf[n]; ok {
		return g
	}
	g := &vcInputs{vs: validators(n)}
	for i := range g.blocks {
		g.blocks[i] = blockAt(1, byte(i+1))
		g.vals[i] = valOf(g.blocks[i])
	}
	vcInputsOf[n] = g
	return g
}

// next draws an input for a core at height 1: mostly votes, with many conflicting votes of all validators; a
// value is the focus of the round most of the time, so that supporters (f+1) and quorums occur.
func (g *vcInputs) next(r *rand.Rand, m *Machine) Input {
	round := m.round
	if r.IntN(4) == 0 {
		round = types.Round(r.IntN(3))
	}
	switch x := r.IntN(100); {
	case x < 7:
		b := g.blocks[r.IntN(3)]
		vr := types.NoRound
		if round > 0 && r.IntN(3) == 0 {
			vr = types.Round(r.IntN(int(round)))
		}
		p := types.Proposal{Height: 1, Round: round, ValidRound: vr, Value: b.Hash(), Validator: Proposer(g.vs, 1, round)}
		return ProposalIn{Proposal: types.SignedProposal{Proposal: p}, Block: b}
	case x < 15:
		return TimeoutIn{H: 1, R: m.round, Step: StepPropose + Step(r.IntN(3))}
	}
	val := g.vals[int(round)%3]
	if y := r.IntN(100); y < 15 {
		val = g.vals[3]
	} else if y < 45 {
		val = g.vals[r.IntN(3)]
	}
	kind := types.KindPrevote + types.Kind(r.IntN(2))
	return lpVoteIn(kind, 1, round, r.IntN(g.vs.N()), val)
}

// vcSame is sameState with a direct compare of KnownVotes (a signed vote is comparable; reflect.DeepEqual of
// the 64-byte signatures is slow under -race).
func vcSame(a, b *Machine) bool {
	return reflect.DeepEqual(a.snapshot(), b.snapshot()) && a.Height() == b.Height() && slices.Equal(a.KnownVotes(), b.KnownVotes())
}

// vcRun drives three cores of n validators with one random sequence: the twin cores give equal actions and equal
// KnownVotes; a repeated input gives no action; the bound holds; a Decide has one entry per validator in
// ascending order, each the stored precommit of the round for the block. It returns the largest number of stored
// votes of one validator in one key.
func vcRun(seed uint64, n, steps int) (int, error) {
	r := rand.New(rand.NewPCG(seed, 41))
	g := newVCInputs(n)
	self := r.IntN(n)
	mk := func() *Machine {
		m, _ := New(cfg3, g.vs, types.ValidatorIndex(self), &recPorts{}, nil)
		return m
	}
	a, b, d := mk(), mk(), mk()
	most := 0
	for i := 0; i < steps; i++ {
		var in Input = StartHeight{H: 1}
		if i > 0 {
			in = g.next(r, a)
		}
		x, y := a.Handle(in), b.Handle(in)
		d1, d2 := d.Handle(in), d.Handle(in)
		if !reflect.DeepEqual(x, y) || !vcSame(a, b) {
			return 0, fmt.Errorf("seed %d n %d step %d: twin cores differ: %+v vs %+v", seed, n, i, x, y)
		}
		if !reflect.DeepEqual(d1, x) || len(d2) != 0 || !vcSame(a, d) {
			return 0, fmt.Errorf("seed %d n %d step %d: a repeated input changed the result: %+v, then %+v", seed, n, i, d1, d2)
		}
		if err := vcBound(a, n); err != nil {
			return 0, fmt.Errorf("seed %d n %d step %d: %w", seed, n, i, err)
		}
		for _, s := range a.votes {
			most = max(most, len(s))
		}
		for _, act := range x {
			dec, ok := act.(Decide)
			if !ok {
				continue
			}
			if len(dec.Commit.Sigs) < a.vs.Quorum() {
				return 0, fmt.Errorf("seed %d step %d: commit with %d entries", seed, i, len(dec.Commit.Sigs))
			}
			for j, e := range dec.Commit.Sigs {
				sv, ok := a.voteFor(dec.R, types.KindPrecommit, int(e.Validator), types.ValueOf(dec.Block.Hash()))
				if !ok || sv.Sig != e.Sig || (j > 0 && e.Validator <= dec.Commit.Sigs[j-1].Validator) {
					return 0, fmt.Errorf("seed %d step %d: commit entry %d (validator %d) is not the stored precommit, or not ascending", seed, i, j, e.Validator)
				}
			}
		}
	}
	return most, nil
}

// AC-03 (c): the bound under random sequences (testing/quick style, 600 sequences, n = 4 and n = 7) and under
// the inputs of FuzzCoreSequence (the seed corpus and 500 random choosers of the same generator).
func TestVC_AC03c_BoundProperty(t *testing.T) {
	var most [2]int
	for s := uint64(1); s <= 600; s++ {
		n := 4 + 3*int(s%2)
		m, err := vcRun(s, n, 60)
		if err != nil {
			t.Fatal(err)
		}
		most[s%2] = max(most[s%2], m)
	}
	t.Logf("largest number of stored votes of one validator in one key: n = 4: %d, n = 7: %d", most[0], most[1])
	if most[0] < 2 || most[1] < 2 {
		t.Errorf("non-vacuity: no sequence stored a conflicting vote (%v)", most)
	}

	run := func(name string, ch chooser) int {
		t.Helper()
		vs := validators(4)
		self := ch.intn(4)
		m, _ := New(cfg3, vs, types.ValidatorIndex(self), lpPorts{self}, nil)
		o := newLPOracle(vs, types.ValidatorIndex(self), &lpCounts{})
		gen := &lpGen{ch: ch, vs: vs, o: o, m: m, focus: map[[2]int32]byte{}, blocks: lpBlocks{}}
		var in Input = StartHeight{H: 1}
		most := 0
		for i := 0; i < 300; i++ {
			if i > 0 {
				if !ch.more() {
					break
				}
				in = gen.next()
			}
			acts, err := o.handle(m, in)
			if err == nil {
				err = vcBound(m, 4)
			}
			if err != nil {
				t.Fatalf("%s: input %d %+v: %v", name, i, in, err)
			}
			for _, s := range m.votes {
				most = max(most, len(s))
			}
			gen.feed(acts)
		}
		return most
	}
	fuzzMost := 0
	for name, data := range readCorpus(t) {
		fuzzMost = max(fuzzMost, run(name, &byteChooser{data}))
	}
	for s := uint64(1); s <= 500; s++ {
		fuzzMost = max(fuzzMost, run(fmt.Sprintf("seed %d", s), randChooser{rand.New(rand.NewPCG(s, 43))}))
	}
	t.Logf("FuzzCoreSequence generator: largest number of stored votes of one validator in one key: %d", fuzzMost)
	if fuzzMost < 2 {
		t.Errorf("non-vacuity: no FuzzCoreSequence input stored a conflicting vote (%d)", fuzzMost)
	}
}

// AC-04 (a): a stored first vote and a stored conflicting vote, each given again with the same signature and
// with other signature bytes: no action, no state change, KnownVotes keeps the first stored signature bytes.
func TestVC_AC04a_DuplicateIdentity(t *testing.T) {
	x, g := valOf(bv), valOf(bw)
	c := newCore(t, 3)
	first, conflict := voteIn(t, types.KindPrevote, 1, 0, 0, g), voteIn(t, types.KindPrevote, 1, 0, 0, x)
	c.m.Handle(first)
	c.prevote(0, 1, x)
	c.prevote(0, 2, x)
	c.m.Handle(conflict)
	if got := storedValues(c.m, types.KindPrevote, 0, 0); !reflect.DeepEqual(got, []types.Value{g, x}) {
		t.Fatalf("setup: stored votes of validator 0: %v", got)
	}
	snap, kv := c.m.snapshot(), c.m.KnownVotes()
	for name, in := range map[string]VoteIn{"first": first, "conflicting": conflict} {
		other := in
		other.Vote.Sig[0] ^= 0xff
		if other.Vote.Sig == in.Vote.Sig {
			t.Fatal("the other signature is equal")
		}
		for what, again := range map[string]VoteIn{"same bytes": in, "other signature": other} {
			mustNone(t, name+" vote, "+what, c.m.Handle(again))
			if !reflect.DeepEqual(snap, c.m.snapshot()) || !reflect.DeepEqual(kv, c.m.KnownVotes()) {
				t.Fatalf("%s vote, %s: the state changed", name, what)
			}
		}
	}
	for _, sv := range c.m.KnownVotes() {
		if sv.Vote.Validator == 0 && sv.Vote.Value == g && sv.Sig != first.Vote.Sig {
			t.Fatal("KnownVotes does not give the first stored signature bytes")
		}
	}
}

// AC-04 (b): the core is at step prevote with the proposal x of round 0; validators 0 and 1 prevote x (2 < 3
// different validators). The same vote of validator 0 again, then with other signature bytes, does not count again.
func TestVC_AC04b_DuplicateDoesNotCountAgain(t *testing.T) {
	x := valOf(bv)
	c := newCore(t, 3)
	c.prop(0, types.NoRound, bv)
	first := voteIn(t, types.KindPrevote, 1, 0, 0, x)
	c.m.Handle(first)
	c.prevote(0, 1, x)
	other := first
	other.Vote.Sig[0] ^= 0xff
	for what, in := range map[string]VoteIn{"same bytes": first, "other signature": other} {
		mustNone(t, what, c.m.Handle(in))
		c.wantNoLocks(what)
	}
}

// AC-05: KnownVotes has all stored votes of rounds 0..current round, with the conflicting votes, own and nil
// votes, no future-round vote, in the order round, kind, validator, then store order. The value of each
// conflicting vote sorts before the value of the first vote of its validator, so an order by value would differ.
func TestVC_AC05_KnownVotesOrder(t *testing.T) {
	lo, hi := valOf(bv), valOf(bw)
	if bytes.Compare(lo.Hash[:], hi.Hash[:]) > 0 {
		lo, hi = hi, lo
	}
	c := newCore(t, 3)
	c.prevote(0, 3, nilV) // own nil votes, fed back
	c.precommit(0, 3, nilV)
	c.precommit(0, 2, hi)
	c.prevote(0, 0, hi) // first vote
	c.prevote(0, 1, lo)
	c.prevote(0, 2, lo)
	c.prevote(0, 0, lo) // stored conflicting vote (support 2)
	c.toRound(1)
	c.precommit(1, 3, nilV)
	c.prevote(1, 1, hi)
	c.prevote(1, 2, lo)
	c.prevote(1, 3, lo)
	c.prevote(1, 1, lo)   // stored conflicting vote (support 2)
	c.prevote(3, 2, hi)   // a future round: stored, not returned
	c.prevote(0, 1, hi)   // refused (support 1 = validator 0): not kept
	c.precommit(0, 2, lo) // refused (support 0)
	type e struct {
		r    types.Round
		kind types.Kind
		from types.ValidatorIndex
		val  types.Value
	}
	want := []e{
		{0, types.KindPrevote, 0, hi}, {0, types.KindPrevote, 0, lo}, {0, types.KindPrevote, 1, lo}, {0, types.KindPrevote, 2, lo}, {0, types.KindPrevote, 3, nilV},
		{0, types.KindPrecommit, 2, hi}, {0, types.KindPrecommit, 3, nilV},
		{1, types.KindPrevote, 1, hi}, {1, types.KindPrevote, 1, lo}, {1, types.KindPrevote, 2, lo}, {1, types.KindPrevote, 3, lo},
		{1, types.KindPrecommit, 3, nilV},
	}
	var got []e
	for _, sv := range c.m.KnownVotes() {
		v := sv.Vote
		got = append(got, e{v.Round, v.Kind, v.Validator, v.Value})
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("KnownVotes\n got %+v\nwant %+v", got, want)
	}
}

// AC-08: two cores with the same votes: validator 0 prevotes x (first), validator 1 prevotes x, validators 2, 3
// prevote y, then validator 0 prevotes y (stored, support 2). The proposal is x at core A and y at core B.
// The conflicting vote counts for y only: B locks y and precommits; A does not lock x.
func TestVC_AC08_CountsOnlyForOwnValue(t *testing.T) {
	x, y := valOf(bv), valOf(bw)
	run := func(b types.Block) (*tc, []Action) {
		c := newCore(t, 1)
		c.prop(0, types.NoRound, b)
		c.prevote(0, 0, x)
		c.prevote(0, 1, x)
		c.prevote(0, 2, y)
		c.prevote(0, 3, y)
		return c, c.prevote(0, 0, y)
	}
	cb, acts := run(bw)
	cb.wantVotes("core B", acts, precom(0, y))
	cb.wantLocks("core B", 0, &bw, 0, &bw)
	ca, acts := run(bv)
	if s := sendsOf(acts); len(s) != 0 {
		t.Fatalf("core A sent %+v", s)
	}
	ca.wantNoLocks("core A")
	if got := storedValues(ca.m, types.KindPrevote, 0, 0); !reflect.DeepEqual(got, []types.Value{x, y}) {
		t.Fatalf("core A: stored votes of validator 0: %v, want x and y", got)
	}
}

// vcRisk24 is the AC-06 schedule (the RISK-24 schedule of LP-C-22) without the checks of the AC-06 test.
// The votes and proposals are really signed (the net option sign).
func vcRisk24(t *testing.T) *lpNet {
	var counts lpCounts
	n := newLPNet(t, 0, 1, &counts)
	n.sign = true
	v, w := n.blocks.get(1, 1), n.blocks.get(1, 2)
	n.start()
	n.byzSendAll(lpPropIn(1, 0, 0, types.NoRound, v), 1)
	n.byzSendAll(lpPropIn(1, 0, 0, types.NoRound, w), 2, 3)
	n.byzSendAll(lpVoteIn(types.KindPrevote, 1, 0, 0, v.val), 1)
	n.byzSendAll(lpVoteIn(types.KindPrevote, 1, 0, 0, w.val), 2, 3)
	n.byzSendAll(lpVoteIn(types.KindPrecommit, 1, 0, 0, types.Value{}), 1, 2, 3)
	n.wantDecisionIn(1, n.settle(1))
	return n
}

// AC-07: the Byzantine proposer 0 sends its prevote id(v) of round 0 to cores 1, 2, 3, its proposal w only to
// cores 2 and 3, then its prevote id(w) to cores 2 and 3 after their own prevotes id(w) arrived (support 2:
// stored). Cores 2 and 3 lock (w, 0). Then all messages arrive with the C2 retransmission: the three honest cores
// decide w. Core 1 can hold 3 prevotes id(w) of round 0 only if the retransmission carries the stored
// conflicting vote (the mutant M7: KnownVotes without it).
func TestVC_AC07_RetransmissionCarriesConflictingVote(t *testing.T) {
	var counts lpCounts
	n := newLPNet(t, 0, 1, &counts)
	v, w := n.blocks.get(1, 1), n.blocks.get(1, 2)
	n.start()
	n.byzSendAll(lpVoteIn(types.KindPrevote, 1, 0, 0, v.val), 1, 2, 3)
	n.byzSendAll(lpPropIn(1, 0, 0, types.NoRound, w), 2, 3)
	n.flush(lpAnd(lpVote(types.KindPrevote, 0), lpFrom(2, 3), lpTo(2, 3)))
	n.byzSendAll(lpVoteIn(types.KindPrevote, 1, 0, 0, w.val), 2, 3)
	n.byzSendAll(lpVoteIn(types.KindPrecommit, 1, 0, 0, types.Value{}), 1, 2, 3)
	for _, core := range []int{2, 3} {
		if got := storedValues(n.nodes[core].m, types.KindPrevote, 0, 0); !reflect.DeepEqual(got, []types.Value{v.val, w.val}) {
			t.Fatalf("core %d: stored Byzantine prevotes of round 0: %v, want id(v) first, then id(w)", core, got)
		}
		n.wantLock(core, 0, w)
	}
	rh := n.settle(1)
	n.wantDecisionIn(1, rh)
	if len(n.decs) != 3 {
		t.Fatalf("%d decisions, want 3", len(n.decs))
	}
	for _, d := range n.decs {
		if d.hash != w.val.Hash {
			t.Errorf("core %d decided %x, want w", d.core, d.hash[:4])
		}
	}
}

// AC-09 (a): the twin-core property with the conflicting votes of all validators: 1000 sequences (n = 4 and
// n = 7). Equal actions and equal KnownVotes on the twin cores; a repeated input gives no action.
func TestVC_AC09a_TwinCoresWithConflictingVotes(t *testing.T) {
	most := 0
	for s := uint64(1); s <= 1000; s++ {
		m, err := vcRun(s+10000, 4+3*int(s%2), 80)
		if err != nil {
			t.Fatal(err)
		}
		most = max(most, m)
	}
	t.Logf("1000 sequences; largest number of stored votes of one validator in one key: %d", most)
	if most < 2 {
		t.Error("non-vacuity: no sequence stored a conflicting vote")
	}
}

// AC-10 (b): the commit of each decision of the AC-06 schedule has one entry for each validator, in ascending
// order, and VerifyCommit (C10) accepts the Decide.Commit that the core made, unchanged. The votes of this
// schedule are really signed (the net option sign): each own vote with the key of its core, each Byzantine
// input with the key of validator 0.
func TestVC_AC10b_VerifyCommitOfRisk24(t *testing.T) {
	n := vcRisk24(t)
	seen := 0
	for _, s := range n.steps {
		for _, a := range s.acts {
			d, ok := a.(Decide)
			if !ok {
				continue
			}
			seen++
			c := d.Commit
			if !chn.VerifyCommit(validators(4), chain, d.H, d.Block.Hash(), c) || d.R != 2 {
				t.Errorf("core %d: VerifyCommit refuses the commit of round %d: %+v", s.core, d.R, c)
			}
			if len(c.Sigs) < validators(4).Quorum() {
				t.Errorf("core %d: %d entries in the commit", s.core, len(c.Sigs))
			}
			for i, e := range c.Sigs {
				if i > 0 && e.Validator <= c.Sigs[i-1].Validator {
					t.Errorf("core %d: entries are not in ascending order of the validator index: %+v", s.core, c.Sigs)
				}
				sv := types.SignedVote{Vote: types.Vote{Kind: types.KindPrecommit, Height: d.H, Round: c.Round, Value: types.ValueOf(d.Block.Hash()), Validator: e.Validator}, Sig: e.Sig}
				if !sv.Verify(chain, validators(4)) {
					t.Errorf("core %d: entry %d (validator %d) is not a signature of the precommit for hash(block)", s.core, i, e.Validator)
				}
			}
		}
	}
	if seen != 3 {
		t.Fatalf("%d decisions, want 3", seen)
	}
}
