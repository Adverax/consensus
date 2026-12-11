package consensus

import (
	"slices"

	"github.com/adverax/consensus/internal/types"
)

// run applies the rules of Algorithm 1 until none fires. More than one rule can
// be enabled on one input. The core checks them in this fixed order, and
// starts again from the first rule after each rule that fired:
//
//  1. decide (49-54): a decision ends the height, so no later rule signs;
//  2. round skip (55-56);
//  3. prevote for the proposal (22-27, 28-33);
//  4. lock and precommit (36-43);
//  5. nil precommit (44-46);
//  6. schedule timeoutPrevote (34-35);
//  7. schedule timeoutPrecommit (47-48).
//
// Rules 6 and 7 are after rules 4 and 5, so the core does not schedule a
// timeoutPrevote for a step that rule 4 or 5 has already left (its handler,
// lines 61-64, would have no effect).
func (m *Machine) run(acts []Action) []Action {
	for !m.decided {
		var fired bool
		if acts, fired = m.decideRule(acts); fired {
			continue
		}
		if acts, fired = m.skipRule(acts); fired {
			continue
		}
		if acts, fired = m.prevoteRule(acts); fired {
			continue
		}
		if acts, fired = m.lockRule(acts); fired {
			continue
		}
		if acts, fired = m.nilPrecommitRule(acts); fired {
			continue
		}
		if acts, fired = m.prevoteTimeoutRule(acts); fired {
			continue
		}
		if acts, fired = m.precommitTimeoutRule(acts); fired {
			continue
		}
		break
	}
	return acts
}

// vote makes the vote action of this validator for the current round.
func (m *Machine) vote(kind types.Kind, val types.Value) Action {
	return SendVote{Vote: types.Vote{Kind: kind, Height: m.h, Round: m.round, Value: val, Validator: m.self}}
}

// startRound is Algorithm 1, lines 11-21: the proposer sends validValue with
// validRound if it has a valid value, else GetValue; the others schedule
// timeoutPropose.
func (m *Machine) startRound(r types.Round, acts []Action) []Action {
	m.round, m.step = r, StepPropose // lines 12-13
	m.lockRuleRun, m.prevoteTimeoutSet, m.precommitTimeoutSet = false, false, false
	if Proposer(m.vs, m.h, r) == m.self { // line 14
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

// prevoteRule is lines 22-27 (proposal with validRound = -1) and lines 28-33
// (proposal with 0 <= validRound < round and 2f+1 prevotes for it in validRound),
// at step propose. The prevote is for the block if it is valid and the lock
// allows it, else nil. The step becomes prevote (lines 27, 33).
func (m *Machine) prevoteRule(acts []Action) ([]Action, bool) {
	e := m.proposals[m.round]
	if m.step != StepPropose || e == nil { // lines 22, 28
		return acts, false
	}
	vr := e.sp.Proposal.ValidRound
	var lockOK bool
	if vr == types.NoRound {
		lockOK = m.lockedRound == types.NoRound || m.lockedBlock.Hash() == e.hash // line 23
	} else {
		if m.count(vr, types.KindPrevote, types.ValueOf(e.hash)) < m.vs.Quorum() { // line 28
			return acts, false
		}
		lockOK = m.lockedRound <= vr || m.lockedBlock.Hash() == e.hash // line 29
	}
	val := types.Value{} // lines 26, 32: nil
	if m.isValid(e) && lockOK {
		val = types.ValueOf(e.hash) // lines 24, 30
	}
	m.step = StepPrevote // lines 27, 33
	return append(acts, m.vote(types.KindPrevote, val)), true
}

// lockRule is lines 36-43: a valid proposal and 2f+1 prevotes for it in the
// current round, once per round, at step prevote or later. At step prevote the
// core locks and precommits; at a later step it only sets the valid value.
func (m *Machine) lockRule(acts []Action) ([]Action, bool) {
	e := m.proposals[m.round]
	if e == nil || m.lockRuleRun || m.step < StepPrevote ||
		m.count(m.round, types.KindPrevote, types.ValueOf(e.hash)) < m.vs.Quorum() || !m.isValid(e) { // line 36
		return acts, false
	}
	m.lockRuleRun = true
	block := e.block
	if m.step == StepPrevote { // line 37
		m.lockedBlock, m.lockedRound = &block, m.round                          // lines 38-39
		m.step = StepPrecommit                                                  // line 41
		acts = append(acts, m.vote(types.KindPrecommit, types.ValueOf(e.hash))) // line 40
	}
	m.validBlock, m.validRound = &block, m.round // lines 42-43
	return acts, true
}

// nilPrecommitRule is lines 44-46: 2f+1 nil prevotes in the current round at
// step prevote give a nil precommit and step precommit.
func (m *Machine) nilPrecommitRule(acts []Action) ([]Action, bool) {
	if m.step != StepPrevote || m.count(m.round, types.KindPrevote, types.Value{}) < m.vs.Quorum() { // line 44
		return acts, false
	}
	m.step = StepPrecommit                                                // line 46
	return append(acts, m.vote(types.KindPrecommit, types.Value{})), true // line 45
}

// prevoteTimeoutRule is lines 34-35: 2f+1 prevotes of any value in the current
// round at step prevote, for the first time in the round, schedule timeoutPrevote.
func (m *Machine) prevoteTimeoutRule(acts []Action) ([]Action, bool) {
	if m.step != StepPrevote || m.prevoteTimeoutSet || m.countAny(m.round, types.KindPrevote) < m.vs.Quorum() { // line 34
		return acts, false
	}
	m.prevoteTimeoutSet = true
	return append(acts, ScheduleTimeout{H: m.h, R: m.round, Step: StepPrevote, Delay: m.cfg.timeout(StepPrevote, m.round)}), true // line 35
}

// precommitTimeoutRule is lines 47-48: 2f+1 precommits of any value in the
// current round, at any step, for the first time in the round, schedule
// timeoutPrecommit.
func (m *Machine) precommitTimeoutRule(acts []Action) ([]Action, bool) {
	if m.precommitTimeoutSet || m.countAny(m.round, types.KindPrecommit) < m.vs.Quorum() { // line 47
		return acts, false
	}
	m.precommitTimeoutSet = true
	return append(acts, ScheduleTimeout{H: m.h, R: m.round, Step: StepPrecommit, Delay: m.cfg.timeout(StepPrecommit, m.round)}), true // line 48
}

// decideRule is lines 49-54: a valid proposal of round r (any round of the
// height) and 2f+1 precommits for it in round r. The commit holds the
// precommits of round r for the block, in ascending validator order (C10).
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

// skipRule is lines 55-56: stored messages of f+1 different validators with a
// round above the current round start the highest such round (A-05). The wire
// carries no round above MaxRound, so the round never goes above it (A-04).
func (m *Machine) skipRule(acts []Action) ([]Action, bool) {
	if m.skipTo <= m.round { // line 55
		return acts, false
	}
	return m.startRound(m.skipTo, acts), true // line 56
}

// onTimeout is lines 57-67. A timeout that does not match the current height,
// round and step gives no action. It returns the actions and whether the
// handler changed the state.
func (m *Machine) onTimeout(t TimeoutIn) ([]Action, bool) {
	if m.h == 0 || m.decided || t.H != m.h || t.R != m.round {
		return nil, false
	}
	switch t.Step {
	case StepPropose:
		return m.onTimeoutPropose()
	case StepPrevote:
		return m.onTimeoutPrevote()
	case StepPrecommit:
		return m.onTimeoutPrecommit()
	}
	return nil, false
}

// onTimeoutPropose is lines 57-60: prevote nil, step prevote.
func (m *Machine) onTimeoutPropose() ([]Action, bool) {
	if m.step != StepPropose { // line 58
		return nil, false
	}
	m.step = StepPrevote                                            // line 60
	return []Action{m.vote(types.KindPrevote, types.Value{})}, true // line 59
}

// onTimeoutPrevote is lines 61-64: precommit nil, step precommit.
func (m *Machine) onTimeoutPrevote() ([]Action, bool) {
	if m.step != StepPrevote { // line 62
		return nil, false
	}
	m.step = StepPrecommit                                            // line 64
	return []Action{m.vote(types.KindPrecommit, types.Value{})}, true // line 63
}

// onTimeoutPrecommit is lines 65-67: start round r+1 (not above MaxRound, A-04).
func (m *Machine) onTimeoutPrecommit() ([]Action, bool) {
	if m.round == types.MaxRound {
		return nil, false
	}
	return m.startRound(m.round+1, nil), true // line 67
}
