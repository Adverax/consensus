// Package consensus is the pure Tendermint state machine (contract C1). It has
// no goroutines, no clock and no I/O: the same input sequence gives the same
// action sequence (C1 inv. 1).
//
// It does all rules of Algorithm 1 of Buchman, Kwon, Milosevic
// (arXiv:1807.04938), lines 11-67. The rules are in rules.go, one function for
// each rule with its line numbers. The fixed rule order is in the comment of
// run.
package consensus

import (
	"cmp"
	"math"
	"slices"
	"time"

	"github.com/adverax/consensus/internal/types"
)

// Step is the step of a round.
type Step uint8

// Steps of a round.
const (
	StepPropose Step = iota + 1
	StepPrevote
	StepPrecommit
)

// Config holds the timeouts. The timeout of round r for a step is base + r*delta (C1 inv. 9).
type Config struct {
	ProposeBase, ProposeDelta     time.Duration
	PrevoteBase, PrevoteDelta     time.Duration
	PrecommitBase, PrecommitDelta time.Duration
}

const maxDuration = time.Duration(math.MaxInt64)

// timeout is base + r*delta of the step. If the sum does not fit in a
// time.Duration, it is the largest time.Duration (A-04).
func (c Config) timeout(s Step, r types.Round) time.Duration {
	base, delta := c.ProposeBase, c.ProposeDelta
	switch s {
	case StepPrevote:
		base, delta = c.PrevoteBase, c.PrevoteDelta
	case StepPrecommit:
		base, delta = c.PrecommitBase, c.PrecommitDelta
	}
	base = max(base, 0)
	if r <= 0 || delta <= 0 {
		return base
	}
	if time.Duration(r) > (maxDuration-base)/delta {
		return maxDuration
	}
	return base + time.Duration(r)*delta
}

// Input is an event for the core.
type Input interface{ isInput() }

// StartHeight starts height H.
type StartHeight struct{ H types.Height }

// ProposalIn is a proposal with its block. The node has checked the signature,
// hash(Block) = Value and the height (C1 inv. 2).
type ProposalIn struct {
	Proposal types.SignedProposal
	Block    types.Block
}

// VoteIn is a vote, also an own vote that the node feeds back.
type VoteIn struct{ Vote types.SignedVote }

// TimeoutIn reports that a timeout fired.
type TimeoutIn struct {
	H    types.Height
	R    types.Round
	Step Step
}

func (StartHeight) isInput() {}
func (ProposalIn) isInput()  {}
func (VoteIn) isInput()      {}
func (TimeoutIn) isInput()   {}

// Action is an effect that the node carries out.
type Action interface{ isAction() }

// SendProposal asks the node to sign and broadcast a proposal.
type SendProposal struct {
	Proposal types.Proposal
	Block    types.Block
	Snap     Snapshot
}

// SendVote asks the node to sign and broadcast a vote.
type SendVote struct {
	Vote types.Vote
	Snap Snapshot
}

// ScheduleTimeout asks the node to deliver a TimeoutIn after Delay.
type ScheduleTimeout struct {
	H     types.Height
	R     types.Round
	Step  Step
	Delay time.Duration
}

// Decide reports the decision of height H.
type Decide struct {
	H      types.Height
	R      types.Round
	Block  types.Block
	Commit types.Commit
}

func (SendProposal) isAction()    {}
func (SendVote) isAction()        {}
func (ScheduleTimeout) isAction() {}
func (Decide) isAction()          {}

// Ports are the synchronous services of the node.
type Ports interface {
	GetValue(h types.Height) types.Block // deterministic
	Valid(b types.Block) bool            // chain and application checks
}

// Snapshot is the state that the WAL keeps with a signed intent.
type Snapshot struct {
	H           types.Height
	R           types.Round
	Step        Step
	LockedRound types.Round
	LockedBlock *types.Block // nil if LockedRound = -1
	ValidRound  types.Round
	ValidBlock  *types.Block // nil if ValidRound = -1
}

type voteKey struct {
	round     types.Round
	kind      types.Kind
	validator types.ValidatorIndex
}

type roundValidator struct {
	round     types.Round
	validator types.ValidatorIndex
}

type proposalEntry struct {
	sp         types.SignedProposal
	block      types.Block
	hash       types.Hash
	validKnown bool
	valid      bool
}

// Machine is the consensus state machine of one validator.
type Machine struct {
	cfg   Config
	vs    types.ValidatorSet
	self  types.ValidatorIndex
	ports Ports

	h       types.Height // 0 until the first StartHeight
	round   types.Round
	step    Step
	decided bool

	lockedRound types.Round
	lockedBlock *types.Block
	validRound  types.Round
	validBlock  *types.Block

	// "For the first time" flags of the current round (lines 34, 36, 47).
	lockRuleRun         bool
	prevoteTimeoutSet   bool
	precommitTimeoutSet bool

	proposals map[types.Round]*proposalEntry
	votes     map[voteKey][]types.SignedVote // in store order

	// Round skip (lines 55-56): the distinct validators with a stored message
	// of each round, and the highest round that has f+1 of them.
	senders     map[roundValidator]struct{}
	senderCount map[types.Round]int
	skipTo      types.Round
}

// New makes a core. New(nil) has no height: Height() is 0 until the first
// StartHeight and there is no action (C1 inv. 7). New(restored) sets the state
// from the snapshot, never calls GetValue and returns one ScheduleTimeout for
// the restored step (C1 inv. 7, 8). A snapshot that breaks a rule of
// CheckSnapshot is a programmer error and panics (A-01).
func New(cfg Config, vs types.ValidatorSet, self types.ValidatorIndex, p Ports, restored *Snapshot) (*Machine, []Action) {
	m := &Machine{cfg: cfg, vs: vs, self: self, ports: p, lockedRound: types.NoRound, validRound: types.NoRound, skipTo: types.NoRound}
	if restored == nil {
		return m, nil
	}
	if rule := CheckSnapshot(restored); rule != "" {
		panic("consensus: invalid snapshot: " + rule)
	}
	m.resetHeight(restored.H)
	m.round, m.step = restored.R, restored.Step
	m.lockedRound, m.validRound = restored.LockedRound, restored.ValidRound
	if restored.LockedBlock != nil {
		b := *restored.LockedBlock
		m.lockedBlock = &b
	}
	if restored.ValidBlock != nil {
		b := *restored.ValidBlock
		m.validBlock = &b
	}
	return m, []Action{ScheduleTimeout{H: m.h, R: m.round, Step: m.step, Delay: cfg.timeout(m.step, m.round)}}
}

// CheckSnapshot returns the broken snapshot rule of A-01, or "". New uses it
// and panics on a rule; a caller that gets a snapshot from untrusted input (the
// node at restart, wal-signguard A-03) calls it first and refuses the snapshot.
func CheckSnapshot(s *Snapshot) string {
	switch {
	case s.H < 1:
		return "H must be at least 1"
	case s.R < 0 || s.R > types.MaxRound:
		return "R must be in 0..MaxRound"
	case s.Step < StepPropose || s.Step > StepPrecommit:
		return "Step must be propose, prevote or precommit"
	case s.LockedRound < types.NoRound || (s.LockedRound == types.NoRound) != (s.LockedBlock == nil):
		return "LockedRound is -1 if and only if LockedBlock is nil"
	case s.ValidRound < types.NoRound || (s.ValidRound == types.NoRound) != (s.ValidBlock == nil):
		return "ValidRound is -1 if and only if ValidBlock is nil"
	case s.LockedRound > s.R || s.ValidRound > s.R:
		return "LockedRound and ValidRound must not be above R"
	case s.LockedRound >= 0 && s.ValidRound < s.LockedRound:
		return "ValidRound must be at least LockedRound when the core is locked"
	case s.LockedBlock != nil && s.LockedBlock.Header.Height != s.H:
		return "LockedBlock must have height H"
	case s.ValidBlock != nil && s.ValidBlock.Header.Height != s.H:
		return "ValidBlock must have height H"
	}
	return ""
}

// Height is the current height, 0 before the first StartHeight.
func (m *Machine) Height() types.Height { return m.h }

// Proposer is proposer(h, r): validators take turns by height and round,
// index = (h-1 + r) mod n. Height 1, round 0 has validator 0. The sum is
// made modulo n, so it does not overflow.
func Proposer(vs types.ValidatorSet, h types.Height, r types.Round) types.ValidatorIndex {
	n := uint64(vs.N())
	return types.ValidatorIndex((uint64(h-1)%n + uint64(r)%n) % n)
}

// KnownVotes returns the stored votes of the current height, rounds 0..current
// round, with the stored conflicting votes, own votes and nil votes included, in
// order of round, kind, validator index, then store order (C1 inv. 4).
func (m *Machine) KnownVotes() []types.SignedVote {
	keys := make([]voteKey, 0, len(m.votes))
	for k := range m.votes {
		if k.round <= m.round {
			keys = append(keys, k)
		}
	}
	slices.SortFunc(keys, func(a, b voteKey) int {
		return cmp.Or(cmp.Compare(a.round, b.round), cmp.Compare(a.kind, b.kind), cmp.Compare(a.validator, b.validator))
	})
	var out []types.SignedVote
	for _, k := range keys {
		out = append(out, m.votes[k]...)
	}
	return out
}

// Handle processes one input and returns the actions in order.
func (m *Machine) Handle(in Input) []Action {
	var acts []Action
	switch in := in.(type) {
	case StartHeight:
		if !m.startHeight(in.H) {
			return nil
		}
		acts = m.startRound(0, nil)
	case ProposalIn:
		if !m.acceptProposal(in) {
			return nil
		}
	case VoteIn:
		if !m.acceptVote(in.Vote) {
			return nil
		}
	case TimeoutIn:
		var ok bool
		if acts, ok = m.onTimeout(in); !ok {
			return nil
		}
	default:
		return nil
	}
	acts = m.run(acts)
	return m.stamp(acts)
}

// startHeight applies C1 inv. 11: the first StartHeight sets any H >= 1;
// later ones only Height()+1.
func (m *Machine) startHeight(h types.Height) bool {
	if (m.h == 0 && h < 1) || (m.h != 0 && h != m.h+1) {
		return false
	}
	m.resetHeight(h)
	m.round = 0
	m.lockedRound, m.lockedBlock = types.NoRound, nil
	m.validRound, m.validBlock = types.NoRound, nil
	return true
}

// resetHeight clears the state of the height that is not a lock.
func (m *Machine) resetHeight(h types.Height) {
	m.h, m.decided = h, false
	m.lockRuleRun, m.prevoteTimeoutSet, m.precommitTimeoutSet = false, false, false
	m.proposals = map[types.Round]*proposalEntry{}
	m.votes = map[voteKey][]types.SignedVote{}
	m.senders = map[roundValidator]struct{}{}
	m.senderCount = map[types.Round]int{}
	m.skipTo = types.NoRound
}

// acceptProposal keeps the first proposal of proposer(H, R) for each round
// (C1 inv. 3, 4, 10, 12). Anything else gives no action.
func (m *Machine) acceptProposal(in ProposalIn) bool {
	p := in.Proposal.Proposal
	if m.h == 0 || m.decided || p.Height != m.h || p.Round < 0 || p.Round > types.MaxRound ||
		p.ValidRound < types.NoRound || p.ValidRound >= p.Round {
		return false
	}
	if p.Validator != Proposer(m.vs, m.h, p.Round) || m.proposals[p.Round] != nil {
		return false
	}
	hash := in.Block.Hash()
	if hash != p.Value || in.Block.Header.Height != m.h {
		return false
	}
	m.proposals[p.Round] = &proposalEntry{sp: in.Proposal, block: in.Block, hash: hash}
	m.noteSender(p.Round, p.Validator)
	return true
}

// acceptVote stores a vote by (round, kind, validator, value): C1 inv. 4. A
// vote with the identity of a stored vote is a duplicate, whatever its signature
// bytes. A conflicting vote (the validator has a stored vote of the same round
// and kind for another value) is stored only if f+1 other validators already
// have a stored vote for its value; this bounds the stored votes of a validator.
func (m *Machine) acceptVote(sv types.SignedVote) bool {
	v := sv.Vote
	if m.h == 0 || m.decided || v.Height != m.h || v.Round < 0 || v.Round > types.MaxRound ||
		(v.Kind != types.KindPrevote && v.Kind != types.KindPrecommit) || int(v.Validator) >= m.vs.N() {
		return false
	}
	key := voteKey{v.Round, v.Kind, v.Validator}
	stored := m.votes[key]
	for _, s := range stored {
		if s.Vote.Value == v.Value {
			return false
		}
	}
	// The sender has no stored vote for this value, so the count is of others.
	if len(stored) > 0 && m.count(v.Round, v.Kind, v.Value) < m.vs.F()+1 {
		return false
	}
	m.votes[key] = append(stored, sv)
	m.noteSender(v.Round, v.Validator)
	return true
}

// noteSender counts a validator once for a round, whatever the number and the
// kind of its stored messages (A-05), and keeps the highest round with f+1.
func (m *Machine) noteSender(r types.Round, v types.ValidatorIndex) {
	k := roundValidator{r, v}
	if _, seen := m.senders[k]; seen {
		return
	}
	m.senders[k] = struct{}{}
	m.senderCount[r]++
	if m.senderCount[r] >= m.vs.F()+1 {
		m.skipTo = max(m.skipTo, r)
	}
}

// voteFor returns the stored vote of validator i of a kind in round r for the
// value.
func (m *Machine) voteFor(r types.Round, kind types.Kind, i int, val types.Value) (types.SignedVote, bool) {
	for _, v := range m.votes[voteKey{r, kind, types.ValidatorIndex(i)}] {
		if v.Vote.Value == val {
			return v, true
		}
	}
	return types.SignedVote{}, false
}

// count returns the number of different validators with a stored vote of a kind
// in round r for the value.
func (m *Machine) count(r types.Round, kind types.Kind, val types.Value) int {
	n := 0
	for i := 0; i < m.vs.N(); i++ {
		if _, ok := m.voteFor(r, kind, i, val); ok {
			n++
		}
	}
	return n
}

// countAny returns the number of different validators with a stored vote of a
// kind in round r.
func (m *Machine) countAny(r types.Round, kind types.Kind) int {
	n := 0
	for i := 0; i < m.vs.N(); i++ {
		if len(m.votes[voteKey{r, kind, types.ValidatorIndex(i)}]) > 0 {
			n++
		}
	}
	return n
}

func (m *Machine) isValid(e *proposalEntry) bool {
	if !e.validKnown {
		e.valid, e.validKnown = m.ports.Valid(e.block), true
	}
	return e.valid
}

func (m *Machine) snapshot() Snapshot {
	return Snapshot{H: m.h, R: m.round, Step: m.step,
		LockedRound: m.lockedRound, LockedBlock: m.lockedBlock,
		ValidRound: m.validRound, ValidBlock: m.validBlock}
}

// stamp gives each send action the snapshot after this Handle call (C1 inv. 5).
func (m *Machine) stamp(acts []Action) []Action {
	snap := m.snapshot()
	for i, a := range acts {
		switch a := a.(type) {
		case SendProposal:
			a.Snap = snap
			acts[i] = a
		case SendVote:
			a.Snap = snap
			acts[i] = a
		}
	}
	return acts
}
