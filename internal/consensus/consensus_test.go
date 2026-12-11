package consensus

import (
	"bytes"
	"crypto/ed25519"
	"math/rand/v2"
	"reflect"
	"testing"
	"testing/quick"
	"time"

	"github.com/adverax/consensus/internal/types"
)

const chain = "test-chain"

func key(i int) ed25519.PrivateKey {
	return ed25519.NewKeyFromSeed(bytes.Repeat([]byte{byte(i + 1)}, ed25519.SeedSize))
}

func validators(n int) types.ValidatorSet {
	vs := types.ValidatorSet{Keys: make([]types.PublicKey, n)}
	for i := range vs.Keys {
		copy(vs.Keys[i][:], key(i).Public().(ed25519.PublicKey))
	}
	return vs
}

// ports is a test double: GetValue is deterministic, Valid is switchable.
type ports struct{ invalid bool }

func (p *ports) GetValue(h types.Height) types.Block {
	return blockAt(h, 0)
}

func (p *ports) Valid(b types.Block) bool { return !p.invalid }

func blockAt(h types.Height, tag byte) types.Block {
	return types.Block{Header: types.Header{ChainID: chain, Height: h, StateHash: types.Hash{tag}}}
}

var cfg = Config{ProposeBase: time.Second, ProposeDelta: 500 * time.Millisecond}

func newMachine(t *testing.T, self int) (*Machine, *ports) {
	t.Helper()
	p := &ports{}
	m, acts := New(cfg, validators(4), types.ValidatorIndex(self), p, nil)
	if len(acts) != 0 || m.Height() != 0 {
		t.Fatalf("New(nil): %v, height %d", acts, m.Height())
	}
	return m, p
}

func proposalIn(t *testing.T, h types.Height, r types.Round, from int, b types.Block) ProposalIn {
	t.Helper()
	sp, err := types.SignProposal(key(from), chain, types.Proposal{Height: h, Round: r, ValidRound: types.NoRound, Value: b.Hash(), Validator: types.ValidatorIndex(from)})
	if err != nil {
		t.Fatal(err)
	}
	return ProposalIn{Proposal: sp, Block: b}
}

func voteIn(t *testing.T, kind types.Kind, h types.Height, r types.Round, from int, val types.Value) VoteIn {
	t.Helper()
	sv, err := types.SignVote(key(from), chain, types.Vote{Kind: kind, Height: h, Round: r, Value: val, Validator: types.ValidatorIndex(from)})
	if err != nil {
		t.Fatal(err)
	}
	return VoteIn{Vote: sv}
}

func hash1() types.Hash { return blockAt(1, 0).Hash() }

func mustNone(t *testing.T, what string, acts []Action) {
	t.Helper()
	if len(acts) != 0 {
		t.Errorf("%s: want no action, got %+v", what, acts)
	}
}

func TestL11to21_StartRound(t *testing.T) {
	for _, tc := range []struct {
		h        types.Height
		proposer int
	}{{1, 0}, {2, 1}, {5, 0}} {
		for self := 0; self < 4; self++ {
			m, _ := newMachine(t, self)
			acts := m.Handle(StartHeight{H: tc.h})
			if self == tc.proposer { // lines 14-19
				want := blockAt(tc.h, 0)
				sp, ok := acts[0].(SendProposal)
				if len(acts) != 1 || !ok || sp.Block.Hash() != want.Hash() || sp.Proposal.Value != want.Hash() ||
					sp.Proposal.ValidRound != types.NoRound || sp.Proposal.Round != 0 || sp.Proposal.Height != tc.h ||
					int(sp.Proposal.Validator) != self || sp.Snap.Step != StepPropose || sp.Snap.LockedRound != types.NoRound {
					t.Errorf("h=%d self=%d: %+v", tc.h, self, acts)
				}
			} else { // line 21
				want := ScheduleTimeout{H: tc.h, R: 0, Step: StepPropose, Delay: time.Second}
				if len(acts) != 1 || acts[0] != want {
					t.Errorf("h=%d self=%d: %+v", tc.h, self, acts)
				}
			}
			if m.Height() != tc.h {
				t.Errorf("Height() = %d", m.Height())
			}
		}
	}
}

func TestInv9_TimeoutGrowsWithRound(t *testing.T) {
	if got := cfg.timeout(StepPropose, 3); got != time.Second+3*500*time.Millisecond {
		t.Errorf("timeoutPropose(3) = %v", got)
	}
}

func TestL22to27_PrevoteValidProposal(t *testing.T) {
	m, _ := newMachine(t, 1)
	m.Handle(StartHeight{H: 1})
	acts := m.Handle(proposalIn(t, 1, 0, 0, blockAt(1, 0)))
	sv, ok := acts[0].(SendVote)
	if len(acts) != 1 || !ok || sv.Vote.Kind != types.KindPrevote || sv.Vote.Value != types.ValueOf(hash1()) ||
		sv.Vote.Round != 0 || sv.Vote.Height != 1 || sv.Vote.Validator != 1 || sv.Snap.Step != StepPrevote {
		t.Fatalf("%+v", acts)
	}
	// The same proposal again gives no action.
	mustNone(t, "duplicate proposal", m.Handle(proposalIn(t, 1, 0, 0, blockAt(1, 0))))
}

// C-06: the walking skeleton gave no prevote for an invalid proposal (step stayed
// propose). Line 26 gives a nil prevote and line 27 moves to step prevote.
func TestL26_InvalidProposalGivesNilPrevote(t *testing.T) {
	m, p := newMachine(t, 1)
	m.Handle(StartHeight{H: 1})
	p.invalid = true
	acts := m.Handle(proposalIn(t, 1, 0, 0, blockAt(1, 0)))
	sv, ok := acts[0].(SendVote)
	if len(acts) != 1 || !ok || sv.Vote.Kind != types.KindPrevote || sv.Vote.Value != (types.Value{}) || sv.Snap.Step != StepPrevote {
		t.Fatalf("invalid proposal: want one nil prevote, got %+v", acts)
	}
}

func TestL22_ProposalFromNonProposerIgnored(t *testing.T) { // T-28, C1 inv. 3
	m, _ := newMachine(t, 1)
	m.Handle(StartHeight{H: 1})
	mustNone(t, "proposal of validator 2", m.Handle(proposalIn(t, 1, 0, 2, blockAt(1, 0))))
	// The real proposer is still accepted afterwards.
	if acts := m.Handle(proposalIn(t, 1, 0, 0, blockAt(1, 0))); len(acts) != 1 {
		t.Errorf("proposer rejected: %+v", acts)
	}
}

func TestProposalChecksBlockBinding(t *testing.T) {
	m, _ := newMachine(t, 1)
	m.Handle(StartHeight{H: 1})
	in := proposalIn(t, 1, 0, 0, blockAt(1, 0))
	in.Block = blockAt(1, 9) // hash(block) != Value
	mustNone(t, "block does not match Value", m.Handle(in))
	in = proposalIn(t, 1, 0, 0, blockAt(2, 0)) // block height != H
	mustNone(t, "block of another height", m.Handle(in))
}

// prevotesAndLock drives validator 1 to the lock at height 1.
func lockedMachine(t *testing.T) *Machine {
	m, _ := newMachine(t, 1)
	m.Handle(StartHeight{H: 1})
	m.Handle(proposalIn(t, 1, 0, 0, blockAt(1, 0)))
	m.Handle(voteIn(t, types.KindPrevote, 1, 0, 1, types.ValueOf(hash1()))) // own vote fed back
	m.Handle(voteIn(t, types.KindPrevote, 1, 0, 0, types.ValueOf(hash1())))
	acts := m.Handle(voteIn(t, types.KindPrevote, 1, 0, 2, types.ValueOf(hash1())))
	sv, ok := acts[0].(SendVote)
	if len(acts) != 1 || !ok || sv.Vote.Kind != types.KindPrecommit || sv.Vote.Value != types.ValueOf(hash1()) ||
		sv.Snap.Step != StepPrecommit || sv.Snap.LockedRound != 0 || sv.Snap.LockedBlock == nil ||
		sv.Snap.LockedBlock.Hash() != hash1() || sv.Snap.ValidRound != 0 || sv.Snap.ValidBlock == nil {
		t.Fatalf("lock and precommit: %+v", acts)
	}
	return m
}

func TestL36_LockAndPrecommit(t *testing.T) { lockedMachine(t) }

func TestL36_TwoFPrevotesGiveNoPrecommit(t *testing.T) {
	m, _ := newMachine(t, 1)
	m.Handle(StartHeight{H: 1})
	m.Handle(proposalIn(t, 1, 0, 0, blockAt(1, 0)))
	m.Handle(voteIn(t, types.KindPrevote, 1, 0, 1, types.ValueOf(hash1())))
	mustNone(t, "2 of 4 prevotes", m.Handle(voteIn(t, types.KindPrevote, 1, 0, 0, types.ValueOf(hash1()))))
	// A prevote for another value or nil does not count for this value (line 36).
	// C-06: the third prevote (any value) now schedules timeoutPrevote for the
	// first time (lines 34-35); the walking skeleton gave no action. It gives no precommit.
	acts := m.Handle(voteIn(t, types.KindPrevote, 1, 0, 2, types.ValueOf(blockAt(1, 9).Hash())))
	if len(acts) != 1 || acts[0] != (ScheduleTimeout{H: 1, R: 0, Step: StepPrevote}) {
		t.Fatalf("prevote for another block: want only the timeoutPrevote, got %+v", acts)
	}
	mustNone(t, "nil prevote", m.Handle(voteIn(t, types.KindPrevote, 1, 0, 3, types.Value{})))
}

func TestInv4_DuplicateVoteCountsOnce(t *testing.T) {
	m, _ := newMachine(t, 1)
	m.Handle(StartHeight{H: 1})
	m.Handle(proposalIn(t, 1, 0, 0, blockAt(1, 0)))
	m.Handle(voteIn(t, types.KindPrevote, 1, 0, 1, types.ValueOf(hash1())))
	for i := 0; i < 3; i++ { // the same validator three times: one vote
		mustNone(t, "duplicate prevote", m.Handle(voteIn(t, types.KindPrevote, 1, 0, 0, types.ValueOf(hash1()))))
	}
	// A different vote of the same validator for the same (round, kind) is ignored too.
	mustNone(t, "second vote of validator 0", m.Handle(voteIn(t, types.KindPrevote, 1, 0, 0, types.Value{})))
	if n := len(m.KnownVotes()); n != 2 {
		t.Errorf("KnownVotes = %d, want 2", n)
	}
}

func TestL36_PrevotesBeforeProposalShareSnapshot(t *testing.T) { // C1 inv. 5
	m, _ := newMachine(t, 1)
	m.Handle(StartHeight{H: 1})
	for _, from := range []int{0, 2, 3} {
		mustNone(t, "early prevote", m.Handle(voteIn(t, types.KindPrevote, 1, 0, from, types.ValueOf(hash1()))))
	}
	acts := m.Handle(proposalIn(t, 1, 0, 0, blockAt(1, 0)))
	if len(acts) != 2 {
		t.Fatalf("want prevote and precommit, got %+v", acts)
	}
	a, b := acts[0].(SendVote), acts[1].(SendVote)
	if a.Vote.Kind != types.KindPrevote || b.Vote.Kind != types.KindPrecommit || !reflect.DeepEqual(a.Snap, b.Snap) || a.Snap.Step != StepPrecommit {
		t.Errorf("%+v", acts)
	}
}

func TestL49_Decide(t *testing.T) {
	m := lockedMachine(t)
	val := types.ValueOf(hash1())
	m.Handle(voteIn(t, types.KindPrecommit, 1, 1, 3, val))                                 // a precommit of round 1 never counts for round 0
	m.Handle(voteIn(t, types.KindPrecommit, 1, 0, 3, types.ValueOf(blockAt(1, 9).Hash()))) // another value
	m.Handle(voteIn(t, types.KindPrecommit, 1, 0, 2, val))
	m.Handle(voteIn(t, types.KindPrecommit, 1, 0, 1, val))
	acts := m.Handle(voteIn(t, types.KindPrecommit, 1, 0, 0, val))
	d, ok := acts[0].(Decide)
	if len(acts) != 1 || !ok || d.H != 1 || d.R != 0 || d.Block.Hash() != hash1() {
		t.Fatalf("%+v", acts)
	}
	want := []types.ValidatorIndex{0, 1, 2}
	if d.Commit.Height != 1 || d.Commit.Round != 0 || d.Commit.BlockHash != hash1() || len(d.Commit.Sigs) != len(want) {
		t.Fatalf("commit %+v", d.Commit)
	}
	for i, s := range d.Commit.Sigs {
		sb, _ := types.Vote{Kind: types.KindPrecommit, Height: 1, Round: 0, Value: val, Validator: s.Validator}.SignBytes(chain)
		if s.Validator != want[i] || !types.VerifySig(validators(4).Keys[s.Validator], sb, s.Sig) {
			t.Errorf("commit entry %d: %+v", i, s)
		}
	}
	// C1 inv. 6: no action for H until StartHeight(H+1).
	mustNone(t, "vote after decide", m.Handle(voteIn(t, types.KindPrecommit, 1, 0, 3, val)))
	mustNone(t, "proposal after decide", m.Handle(proposalIn(t, 1, 1, 2, blockAt(1, 0))))
	// Height 2: the proposer is validator 1, which is this machine.
	acts = m.Handle(StartHeight{H: 2})
	if sp, ok := acts[0].(SendProposal); len(acts) != 1 || !ok || sp.Proposal.Height != 2 || sp.Snap.LockedRound != types.NoRound {
		t.Errorf("height 2: %+v", acts)
	}
}

func TestL49_DecideWhenProposalComesLast(t *testing.T) {
	m, _ := newMachine(t, 2)
	m.Handle(StartHeight{H: 1})
	val := types.ValueOf(hash1())
	for _, from := range []int{0, 1} {
		mustNone(t, "precommit", m.Handle(voteIn(t, types.KindPrecommit, 1, 0, from, val)))
	}
	// C-06: the third precommit (any value) now schedules timeoutPrecommit for
	// the first time (lines 47-48); the walking skeleton gave no action.
	if a := m.Handle(voteIn(t, types.KindPrecommit, 1, 0, 3, val)); len(a) != 1 || a[0] != (ScheduleTimeout{H: 1, R: 0, Step: StepPrecommit}) {
		t.Fatalf("third precommit: want only the timeoutPrecommit, got %+v", a)
	}
	acts := m.Handle(proposalIn(t, 1, 0, 0, blockAt(1, 0)))
	last, ok := acts[len(acts)-1].(Decide)
	if !ok || last.Commit.Round != 0 || len(last.Commit.Sigs) != 3 {
		t.Fatalf("%+v", acts)
	}
}

func TestL49_TwoFPrecommitsDoNotDecide(t *testing.T) {
	m, _ := newMachine(t, 2)
	m.Handle(StartHeight{H: 1})
	m.Handle(proposalIn(t, 1, 0, 0, blockAt(1, 0)))
	val := types.ValueOf(hash1())
	for _, from := range []int{0, 1} {
		for _, a := range m.Handle(voteIn(t, types.KindPrecommit, 1, 0, from, val)) {
			if _, ok := a.(Decide); ok {
				t.Fatal("decided with 2 of 4 precommits")
			}
		}
	}
}

func TestInv10_WrongHeightGivesNoAction(t *testing.T) {
	m, _ := newMachine(t, 1)
	m.Handle(StartHeight{H: 1})
	mustNone(t, "proposal of height 2", m.Handle(proposalIn(t, 2, 0, 1, blockAt(2, 0))))
	mustNone(t, "vote of height 2", m.Handle(voteIn(t, types.KindPrevote, 2, 0, 0, types.ValueOf(hash1()))))
	mustNone(t, "timeout of height 2", m.Handle(TimeoutIn{H: 2, R: 0, Step: StepPropose}))
	if len(m.KnownVotes()) != 0 {
		t.Error("a vote of another height was stored")
	}
}

func TestInv7and11_StartHeight(t *testing.T) {
	m, _ := newMachine(t, 0)
	mustNone(t, "vote before start", m.Handle(voteIn(t, types.KindPrevote, 1, 0, 1, types.Value{})))
	mustNone(t, "start at 0", m.Handle(StartHeight{H: 0}))
	if m.Height() != 0 {
		t.Fatal("height set by an invalid start")
	}
	if len(m.Handle(StartHeight{H: 5})) == 0 || m.Height() != 5 {
		t.Fatal("first StartHeight(5) not accepted")
	}
	mustNone(t, "start at 7", m.Handle(StartHeight{H: 7}))
	mustNone(t, "start at 5 again", m.Handle(StartHeight{H: 5}))
	if len(m.Handle(StartHeight{H: 6})) == 0 || m.Height() != 6 { // not decided: still accepted (sync path)
		t.Fatal("StartHeight(6) not accepted")
	}
}

// randomInput draws a mix of valid and nonsense inputs.
func randomInput(r *rand.Rand, vs types.ValidatorSet) Input {
	h := types.Height(r.IntN(4)) // includes 0
	round := types.Round(r.IntN(3))
	from := r.IntN(5) // includes an index outside the set
	val := types.ValueOf(blockAt(h, byte(r.IntN(2))).Hash())
	if r.IntN(4) == 0 {
		val = types.Value{}
	}
	switch r.IntN(5) {
	case 0:
		return StartHeight{H: h}
	case 1:
		b := blockAt(h, byte(r.IntN(2)))
		vr := types.NoRound
		if round > 0 && r.IntN(3) == 0 {
			vr = round - 1
		}
		p := types.Proposal{Height: h, Round: round, ValidRound: vr, Value: b.Hash(), Validator: types.ValidatorIndex(from)}
		if r.IntN(8) == 0 {
			p.Value = types.Hash{1}
		}
		return ProposalIn{Proposal: types.SignedProposal{Proposal: p}, Block: b}
	case 2:
		return TimeoutIn{H: h, R: round, Step: Step(1 + r.IntN(3))}
	default:
		kind := types.KindPrevote + types.Kind(r.IntN(2))
		return VoteIn{Vote: types.SignedVote{Vote: types.Vote{Kind: kind, Height: h, Round: round, Value: val, Validator: types.ValidatorIndex(from)}}}
	}
}

// C1 inv. 1: the same input sequence gives the same action sequence. The
// sequences are random, so this also covers "no panic on any input" (inv. 4)
// and the shape of each Decide (inv. 6).
func TestProperty_SameInputsSameActions(t *testing.T) {
	vs := validators(4)
	cfg := &quick.Config{MaxCount: 300}
	err := quick.Check(func(seed uint64) bool {
		r := rand.New(rand.NewPCG(seed, 1))
		self := types.ValidatorIndex(r.IntN(4))
		a, _ := New(Config{ProposeBase: time.Second}, vs, self, &ports{}, nil)
		b, _ := New(Config{ProposeBase: time.Second}, vs, self, &ports{}, nil)
		a.Handle(StartHeight{H: 1})
		b.Handle(StartHeight{H: 1})
		for i := 0; i < 60; i++ {
			in := randomInput(r, vs)
			x, y := a.Handle(in), b.Handle(in)
			if !reflect.DeepEqual(x, y) || !reflect.DeepEqual(a.KnownVotes(), b.KnownVotes()) || a.Height() != b.Height() {
				t.Logf("seed %d step %d input %+v: %+v vs %+v", seed, i, in, x, y)
				return false
			}
			for _, act := range x {
				if d, ok := act.(Decide); ok && (len(d.Commit.Sigs) < vs.Quorum() || d.Commit.BlockHash != d.Block.Hash() || d.Commit.Height != d.H) {
					t.Logf("bad Decide %+v", d)
					return false
				}
			}
		}
		return true
	}, cfg)
	if err != nil {
		t.Fatal(err)
	}
}
