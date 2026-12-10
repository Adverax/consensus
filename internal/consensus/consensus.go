// Package consensus is the pure Tendermint state machine (contract C1). It has
// no goroutines, no clock and no I/O: the same input sequence gives the same
// action sequence (C1 inv. 1).
//
// Walking-skeleton scope (task requirement R-04): Algorithm 1 of Buchman,
// Kwon, Milosevic (arXiv:1807.04938) lines 11-21 (StartRound), 22-27 (prevote
// for a proposal with validRound = -1), 36-43 (lock and precommit) and 49-54
// (decide). The other rules (line 26 nil prevote, 28-33, 34-35, 44-46, 47-48,
// 55-56, 57-67 timeout handlers) belong to later tasks (consensus-core,
// lock-properties) and are not implemented: a TimeoutIn changes no state.
package consensus

import (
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

func (c Config) timeout(s Step, r types.Round) time.Duration {
	base, delta := c.ProposeBase, c.ProposeDelta
	switch s {
	case StepPrevote:
		base, delta = c.PrevoteBase, c.PrevoteDelta
	case StepPrecommit:
		base, delta = c.PrecommitBase, c.PrecommitDelta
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
	lockRuleRun bool // line 36 "for the first time" in the current round

	proposals map[types.Round]*proposalEntry
	votes     map[voteKey]types.SignedVote
}

// New makes a core with no height: Height() is 0 until the first StartHeight
// (C1 inv. 7). Restore from a snapshot belongs to the wal-signguard task; a
// non-nil restored panics (a programmer error, never input).
func New(cfg Config, vs types.ValidatorSet, self types.ValidatorIndex, p Ports, restored *Snapshot) (*Machine, []Action) {
	if restored != nil {
		panic("consensus: restore is not implemented in the walking skeleton")
	}
	return &Machine{cfg: cfg, vs: vs, self: self, ports: p, lockedRound: types.NoRound, validRound: types.NoRound}, nil
}

// Height is the current height, 0 before the first StartHeight.
func (m *Machine) Height() types.Height { return m.h }

// Proposer is proposer(h, r): validators take turns by height and round,
// index = (h-1 + r) mod n. Height 1, round 0 has validator 0.
func Proposer(vs types.ValidatorSet, h types.Height, r types.Round) types.ValidatorIndex {
	return types.ValidatorIndex((uint64(h-1) + uint64(r)) % uint64(vs.N()))
}

// KnownVotes returns the votes of the current height, rounds 0..current round,
// own votes included, in order of round, kind and validator index.
func (m *Machine) KnownVotes() []types.SignedVote {
	var out []types.SignedVote
	for r := types.Round(0); r <= m.round && m.h != 0; r++ {
		for _, kind := range []types.Kind{types.KindPrevote, types.KindPrecommit} {
			for i := 0; i < m.vs.N(); i++ {
				if v, ok := m.votes[voteKey{r, kind, types.ValidatorIndex(i)}]; ok {
					out = append(out, v)
				}
			}
		}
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
	default: // TimeoutIn: the timeout handlers are not in this task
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
	m.h, m.round, m.decided = h, 0, false
	m.lockedRound, m.lockedBlock = types.NoRound, nil
	m.validRound, m.validBlock = types.NoRound, nil
	m.proposals = map[types.Round]*proposalEntry{}
	m.votes = map[voteKey]types.SignedVote{}
	return true
}

// startRound is Algorithm 1, lines 11-21.
func (m *Machine) startRound(r types.Round, acts []Action) []Action {
	m.round, m.step, m.lockRuleRun = r, StepPropose, false // lines 12-13
	if Proposer(m.vs, m.h, r) == m.self {                  // line 14
		var block types.Block
		if m.validBlock != nil { // lines 15-16
			block = *m.validBlock
		} else {
			block = m.ports.GetValue(m.h) // line 18
		}
		return append(acts, SendProposal{ // line 19
			Proposal: types.Proposal{Height: m.h, Round: r, ValidRound: m.validRound, Value: block.Hash(), Validator: m.self},
			Block:    block,
		})
	}
	return append(acts, ScheduleTimeout{H: m.h, R: r, Step: StepPropose, Delay: m.cfg.timeout(StepPropose, r)}) // line 21
}

// acceptProposal keeps the first proposal of proposer(H, R) for each round
// (C1 inv. 3, 4, 10). Anything else gives no action.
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
	return true
}

// acceptVote keeps the first vote of each validator per (round, kind): C1 inv. 4.
func (m *Machine) acceptVote(sv types.SignedVote) bool {
	v := sv.Vote
	if m.h == 0 || m.decided || v.Height != m.h || v.Round < 0 || v.Round > types.MaxRound ||
		(v.Kind != types.KindPrevote && v.Kind != types.KindPrecommit) || int(v.Validator) >= m.vs.N() {
		return false
	}
	key := voteKey{v.Round, v.Kind, v.Validator}
	if _, dup := m.votes[key]; dup {
		return false
	}
	m.votes[key] = sv
	return true
}

// count returns the number of votes of a kind in round r for the value.
func (m *Machine) count(r types.Round, kind types.Kind, val types.Value) int {
	n := 0
	for i := 0; i < m.vs.N(); i++ {
		if v, ok := m.votes[voteKey{r, kind, types.ValidatorIndex(i)}]; ok && v.Vote.Value == val {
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

// run applies the rules until none fires.
func (m *Machine) run(acts []Action) []Action {
	for !m.decided {
		var fired bool
		if acts, fired = m.prevoteRule(acts); fired {
			continue
		}
		if acts, fired = m.lockRule(acts); fired {
			continue
		}
		if acts, fired = m.decideRule(acts); fired {
			continue
		}
		break
	}
	return acts
}

// prevoteRule is lines 22-27 for validRound = -1, with a valid proposal that
// does not conflict with the lock. The nil prevote of line 26 for an
// invalid or conflicting proposal is not in this task: the step stays propose.
func (m *Machine) prevoteRule(acts []Action) ([]Action, bool) {
	e := m.proposals[m.round]
	if m.step != StepPropose || e == nil || e.sp.Proposal.ValidRound != types.NoRound { // line 22
		return acts, false
	}
	if !m.isValid(e) || (m.lockedRound != types.NoRound && m.lockedBlock.Hash() != e.hash) { // line 23
		return acts, false
	}
	m.step = StepPrevote                           // line 27
	return append(acts, SendVote{Vote: types.Vote{ // line 24
		Kind: types.KindPrevote, Height: m.h, Round: m.round, Value: types.ValueOf(e.hash), Validator: m.self,
	}}), true
}

// lockRule is lines 36-43: a valid proposal and 2f+1 prevotes for it, once per
// round, at step prevote or later.
func (m *Machine) lockRule(acts []Action) ([]Action, bool) {
	e := m.proposals[m.round]
	if e == nil || m.lockRuleRun || m.step < StepPrevote || !m.isValid(e) ||
		m.count(m.round, types.KindPrevote, types.ValueOf(e.hash)) < m.vs.Quorum() { // line 36
		return acts, false
	}
	m.lockRuleRun = true
	block := e.block
	if m.step == StepPrevote { // line 37
		m.lockedBlock, m.lockedRound = &block, m.round // lines 38-39
		m.step = StepPrecommit                         // line 41
		acts = append(acts, SendVote{Vote: types.Vote{ // line 40
			Kind: types.KindPrecommit, Height: m.h, Round: m.round, Value: types.ValueOf(e.hash), Validator: m.self,
		}})
	}
	m.validBlock, m.validRound = &block, m.round // lines 42-43
	return acts, true
}

// decideRule is lines 49-54: a valid proposal of round r and 2f+1 precommits
// for it in round r. The commit holds the precommits of round r for the block,
// in ascending validator order (C10).
func (m *Machine) decideRule(acts []Action) ([]Action, bool) {
	rounds := make([]types.Round, 0, len(m.proposals))
	for r := range m.proposals {
		rounds = append(rounds, r)
	}
	slices.Sort(rounds)
	for _, r := range rounds {
		e := m.proposals[r]
		val := types.ValueOf(e.hash)
		if m.count(r, types.KindPrecommit, val) < m.vs.Quorum() || !m.isValid(e) { // lines 49-50
			continue
		}
		c := types.Commit{Height: m.h, Round: r, BlockHash: e.hash}
		for i := 0; i < m.vs.N(); i++ {
			if v, ok := m.votes[voteKey{r, types.KindPrecommit, types.ValidatorIndex(i)}]; ok && v.Vote.Value == val {
				c.Sigs = append(c.Sigs, types.CommitSig{Validator: v.Vote.Validator, Sig: v.Sig})
			}
		}
		m.decided = true // lines 51-54: no action for this height until StartHeight(H+1)
		return append(acts, Decide{H: m.h, R: r, Block: e.block, Commit: c}), true
	}
	return acts, false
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
