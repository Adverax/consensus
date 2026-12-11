package consensus

import (
	"flag"
	"fmt"
	"slices"

	"github.com/adverax/consensus/internal/types"
)

// Lock properties LP-1..LP-7 of lock-properties (goal r7, section "Acceptance
// criteria"). One oracle checks them after each Handle call of an honest core.
// The oracle counts the votes from the accepted inputs, not from the core state.
// It reads the core state (the lock and the valid value) before and after each
// call. AC-01 (testing/quick), AC-02 (FuzzCoreSequence), AC-03 (random
// schedules) and AC-04 (named schedules) use it.
//
// Count of the line-29 prevote (lpCounts.line29): a prevote id(w) over an actual
// lock, that is 0 <= lockedRound <= vr and lockedValue != w (goal r7, AC-01).

var (
	lpSeed  = flag.Int64("lp.seed", 20261211, "master seed of the AC-01 property test (testing/quick)")
	lpSched = flag.Int("lp.sched", 0, "run only the random schedule with this seed (AC-03); 0 runs all")
)

// lpBadTag is the tag of the one invalid block of the generators.
const lpBadTag = 9

func lpValid(b types.Block) bool { return b.Header.StateHash[0] != lpBadTag }

// lpPorts is the Ports of an honest core: each core proposes its own block
// (tag 0x10+self), so that the proposals of different proposers differ.
type lpPorts struct{ self int }

func (p lpPorts) GetValue(h types.Height) types.Block { return blockAt(h, byte(0x10+p.self)) }
func (p lpPorts) Valid(b types.Block) bool            { return lpValid(b) }

// lpCounts are the non-vacuity counts of the lock rules.
type lpCounts struct {
	lockSet    int // lock -1 -> r
	lockMoved  int // lock moved to a different block in a higher round
	nilLock    int // nil prevote because of the lock (line 23 or 29 false)
	line29     int // prevote id(w) by line 29 over a lock: 0 <= lockedRound <= vr and lockedValue != w
	newHeights int // accepted StartHeight after the first
}

func (c lpCounts) String() string {
	return fmt.Sprintf("lock set %d, lock moved %d, nil prevote because of the lock %d, line-29 prevote over a lock %d, new heights %d",
		c.lockSet, c.lockMoved, c.nilLock, c.line29, c.newHeights)
}

type lpState struct {
	lr, vr types.Round
	lv, vv types.Value // nil value: not Present
}

// stateOf reads the lock and the valid value of the core. The core keeps a
// block by pointer and never changes it, so the oracle hashes each pointer once
// (a hash is slow under -race).
func (o *lpOracle) stateOf(m *Machine) lpState {
	val := func(b *types.Block) types.Value {
		if b == nil {
			return types.Value{}
		}
		v, ok := o.hashes[b]
		if !ok {
			v = types.ValueOf(b.Hash())
			o.hashes[b] = v
		}
		return v
	}
	return lpState{lr: m.lockedRound, vr: m.validRound, lv: val(m.lockedBlock), vv: val(m.validBlock)}
}

var lpFresh = lpState{lr: types.NoRound, vr: types.NoRound}

type lpProp struct {
	vr    types.Round
	hash  types.Hash
	valid bool
}

type lpOracle struct {
	vs     types.ValidatorSet
	self   types.ValidatorIndex
	counts *lpCounts

	h       types.Height
	decided bool
	votes   map[voteKey][]types.Value // accepted votes of the height: the set of values of each (round, kind, validator), C1 r17 inv. 4
	props   map[types.Round]lpProp    // accepted proposals of the height
	sent    map[voteKey]bool          // own sends of the height; a proposal has the kind KindProposal
	hashes  map[*types.Block]types.Value

	// onAccept, if set, sees each kept vote (also a stored conflicting vote) and proposal with its value.
	// A proposal has the kind KindProposal and the proposer as sender.
	onAccept func(h types.Height, r types.Round, kind types.Kind, from types.ValidatorIndex, val types.Value)
}

func newLPOracle(vs types.ValidatorSet, self types.ValidatorIndex, counts *lpCounts) *lpOracle {
	return &lpOracle{vs: vs, self: self, counts: counts, hashes: map[*types.Block]types.Value{}}
}

// support is the model count of the validators with an accepted vote of (round, kind) for val.
func (o *lpOracle) support(r types.Round, kind types.Kind, val types.Value) int {
	n := 0
	for i := 0; i < o.vs.N(); i++ {
		if slices.Contains(o.votes[voteKey{r, kind, types.ValidatorIndex(i)}], val) {
			n++
		}
	}
	return n
}

// holds is "held": 2f+1 or more different validators with an accepted vote of (round, kind) for val.
func (o *lpOracle) holds(r types.Round, kind types.Kind, val types.Value) bool {
	return o.support(r, kind, val) >= o.vs.Quorum()
}

// quorumValue returns a value with a held quorum of (round, kind). It is for the generators.
func (o *lpOracle) quorumValue(r types.Round, kind types.Kind) (types.Value, bool) {
	for i := 0; i < o.vs.N(); i++ {
		for _, v := range o.votes[voteKey{r, kind, types.ValidatorIndex(i)}] {
			if o.holds(r, kind, v) {
				return v, true
			}
		}
	}
	return types.Value{}, false
}

// accept updates the model with an input, by the definition of "accepted input" (C1 inv. 2, 3, 4, 6, 10, 11).
// It returns true for an accepted StartHeight.
func (o *lpOracle) accept(in Input) bool {
	switch in := in.(type) {
	case StartHeight:
		if (o.h == 0 && in.H < 1) || (o.h != 0 && in.H != o.h+1) {
			return false
		}
		o.h, o.decided = in.H, false
		o.votes, o.props, o.sent = map[voteKey][]types.Value{}, map[types.Round]lpProp{}, map[voteKey]bool{}
		return true
	case ProposalIn:
		p := in.Proposal.Proposal
		if o.h == 0 || o.decided || p.Height != o.h || p.Round < 0 || p.ValidRound < types.NoRound || p.ValidRound >= p.Round ||
			p.Validator != Proposer(o.vs, o.h, p.Round) || in.Block.Header.Height != o.h {
			return false
		}
		if _, dup := o.props[p.Round]; !dup && in.Block.Hash() == p.Value {
			o.props[p.Round] = lpProp{vr: p.ValidRound, hash: p.Value, valid: lpValid(in.Block)}
			if o.onAccept != nil {
				o.onAccept(o.h, p.Round, types.KindProposal, p.Validator, types.ValueOf(p.Value))
			}
		}
	case VoteIn:
		v := in.Vote.Vote
		if o.h == 0 || o.decided || v.Height != o.h || v.Round < 0 || (v.Kind != types.KindPrevote && v.Kind != types.KindPrecommit) ||
			int(v.Validator) >= o.vs.N() {
			return false
		}
		// C1 r17 inv. 4: a stored value is a duplicate; a conflicting vote needs f+1 other validators with its value.
		k := voteKey{v.Round, v.Kind, v.Validator}
		if have := o.votes[k]; !slices.Contains(have, v.Value) && (len(have) == 0 || o.support(v.Round, v.Kind, v.Value) >= o.vs.F()+1) {
			o.votes[k] = append(have, v.Value)
			if o.onAccept != nil {
				o.onAccept(o.h, v.Round, v.Kind, v.Validator, v.Value)
			}
		}
	}
	return false
}

// lockAllows is the lock condition of lines 23 and 29 for a proposal with valid round vr.
func lockAllows(vr types.Round, w types.Value, lr types.Round, lv types.Value) bool {
	if vr == types.NoRound {
		return lr == types.NoRound || lv == w
	}
	return lr <= vr || lv == w
}

// handle runs one Handle call of the core and checks LP-1..LP-7 for it.
func (o *lpOracle) handle(m *Machine, in Input) ([]Action, error) {
	before := o.stateOf(m)
	acts := m.Handle(in)
	newHeight := o.accept(in)
	if newHeight {
		before = lpFresh // the reset of StartHeight (lines 10-11)
		if o.h > 1 {
			o.counts.newHeights++
		}
	}
	after := o.stateOf(m)
	err := o.check(before, after, newHeight, acts)
	for _, a := range acts {
		if _, ok := a.(Decide); ok {
			o.decided = true
		}
	}
	return acts, err
}

func (o *lpOracle) check(b, a lpState, newHeight bool, acts []Action) error {
	// LP-2
	if (a.lr == types.NoRound) != !a.lv.Present || (a.vr == types.NoRound) != !a.vv.Present || (a.lr >= 0 && a.vr < a.lr) {
		return fmt.Errorf("LP-2: lock (%d, %v) valid (%d, %v)", a.lr, a.lv.Present, a.vr, a.vv.Present)
	}
	if newHeight { // LP-7 (the oracle compares with the reset state)
		if a != lpFresh {
			return fmt.Errorf("LP-7: after StartHeight(%d) lock (%d, %v) valid (%d, %v)", o.h, a.lr, a.lv.Present, a.vr, a.vv.Present)
		}
	} else if a.lr < b.lr || a.vr < b.vr { // LP-1
		return fmt.Errorf("LP-1: lockedRound %d -> %d, validRound %d -> %d", b.lr, a.lr, b.vr, a.vr)
	}
	if !newHeight && b.lr == types.NoRound && a.lr >= 0 {
		o.counts.lockSet++
	}
	if b.lr >= 0 && a.lr > b.lr && a.lv != b.lv {
		o.counts.lockMoved++
	}

	lr, lv := b.lr, b.lv // the lock in effect at the next send
	var lastPre *types.Vote
	for _, act := range acts {
		switch s := act.(type) {
		case SendVote:
			v := s.Vote
			if v.Height != o.h || v.Validator != o.self || (v.Kind != types.KindPrevote && v.Kind != types.KindPrecommit) {
				return fmt.Errorf("LP-6: send %+v is not an own vote of height %d", v, o.h)
			}
			k := voteKey{v.Round, v.Kind, o.self}
			if o.sent[k] { // LP-6
				return fmt.Errorf("LP-6: second vote of kind %d in round %d", v.Kind, v.Round)
			}
			o.sent[k] = true
			if err := o.checkVote(v, lr, lv); err != nil {
				return err
			}
			if v.Kind == types.KindPrecommit && v.Value.Present {
				v := v
				lastPre, lr, lv = &v, v.Round, v.Value
			}
		case SendProposal:
			if err := o.checkProposal(s.Proposal, b, newHeight); err != nil {
				return err
			}
		}
	}
	// LP-3: a lock change comes with a precommit id(v) of round r, and the lock is (v, r).
	if !newHeight && (a.lr != b.lr || a.lv != b.lv) && (lastPre == nil || lastPre.Round != a.lr || lastPre.Value != a.lv) {
		return fmt.Errorf("LP-3: lock (%d, %v) -> (%d, %v) without the matching precommit", b.lr, b.lv.Present, a.lr, a.lv.Present)
	}
	if lastPre != nil && a.lr < lastPre.Round { // LP-5
		return fmt.Errorf("LP-5: precommit of round %d, lockedRound after the call %d", lastPre.Round, a.lr)
	}
	return nil
}

// checkVote checks LP-3, LP-4 and LP-5 for a send, with the lock (lr, lv) in effect at the send.
func (o *lpOracle) checkVote(v types.Vote, lr types.Round, lv types.Value) error {
	p, have := o.props[v.Round]
	holdsProp := have && p.valid && v.Value.Present && types.ValueOf(p.hash) == v.Value
	switch {
	case v.Kind == types.KindPrecommit && v.Value.Present: // LP-3, LP-5: lines 36-41
		if !holdsProp || !o.holds(v.Round, types.KindPrevote, v.Value) {
			return fmt.Errorf("LP-3/LP-5: precommit id(v) of round %d without a valid proposal and 2f+1 prevotes", v.Round)
		}
	case v.Kind == types.KindPrevote && v.Value.Present: // LP-4: lines 22-24, 28-30
		if !holdsProp {
			return fmt.Errorf("LP-4: prevote id(w) of round %d without a valid proposal for w", v.Round)
		}
		if p.vr >= 0 && !o.holds(p.vr, types.KindPrevote, v.Value) {
			return fmt.Errorf("LP-4: prevote id(w) of round %d, valid round %d, without 2f+1 prevotes id(w) in it", v.Round, p.vr)
		}
		if !lockAllows(p.vr, v.Value, lr, lv) {
			return fmt.Errorf("LP-4: prevote id(w) of round %d, valid round %d, against the lock (%d, %v)", v.Round, p.vr, lr, lv.Present)
		}
		if p.vr >= 0 && lr >= 0 && lr <= p.vr && lv != v.Value {
			o.counts.line29++
		}
	case v.Kind == types.KindPrevote: // nil prevote: count the lock as the cause
		if have && p.valid && (p.vr == types.NoRound || o.holds(p.vr, types.KindPrevote, types.ValueOf(p.hash))) &&
			!lockAllows(p.vr, types.ValueOf(p.hash), lr, lv) {
			o.counts.nilLock++
		}
	}
	return nil
}

// checkProposal checks LP-6 for a proposal send (lines 15-19).
func (o *lpOracle) checkProposal(p types.Proposal, b lpState, newHeight bool) error {
	if p.Height != o.h || p.Validator != o.self || Proposer(o.vs, o.h, p.Round) != o.self {
		return fmt.Errorf("LP-6: proposal %+v is not an own proposal of proposer(%d, %d)", p, o.h, p.Round)
	}
	k := voteKey{p.Round, types.KindProposal, o.self}
	if o.sent[k] {
		return fmt.Errorf("LP-6: second proposal of round %d", p.Round)
	}
	o.sent[k] = true
	if p.ValidRound == types.NoRound {
		if !newHeight && b.vr != types.NoRound {
			return fmt.Errorf("LP-6: proposal with valid round -1, but validRound %d before the call", b.vr)
		}
		return nil
	}
	held, ok := o.props[p.ValidRound]
	if !ok || !held.valid || held.hash != p.Value || !o.holds(p.ValidRound, types.KindPrevote, types.ValueOf(p.Value)) || p.ValidRound < b.vr {
		return fmt.Errorf("LP-6: proposal with valid round %d (validRound %d before the call) without a valid proposal and 2f+1 prevotes", p.ValidRound, b.vr)
	}
	return nil
}
