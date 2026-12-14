# Specification map

This document maps each line of Algorithm 1 of the Tendermint paper to the Go code that does it and to the tests that check it. It also lists where the code is intentionally different from Algorithm 1, and it links to the official TLA+ specification with a map of names.

An automated test, `docs/specmap_test.go`, reads this file. It fails when a line is missing or counted twice, when a referenced file, identifier, package or test does not exist, or when the TLA+ link has the wrong form. Run it with `go test ./docs/`.

## Sources

- Paper: "The latest gossip on BFT consensus", Buchman, Kwon, Milosevic, arXiv:1807.04938v3. The line numbers of Algorithm 1 in this document (1 to 67) are the line numbers of that version. Each line of the pseudocode has one number, also a header line, an `else` line and a function header. The descriptions below are written for this project. They do not copy the pseudocode of the paper: read the paper next to this map.
- Code: the repository at commit 652f82d.
- Contract of the core: C1 in `proven/architecture/contracts.md` (revision 22). A reference "C1 inv. n" is invariant n of C1.
- Reference forms (written in backticks in the tables). A code reference is the repository-relative file path, a colon and the identifier, for example "internal/consensus/rules.go:Machine.run". A method is "Type.Method" and a struct field is "Type.Field". A test reference is the repository-relative package path, a colon and the name of a top-level test function. Each cited test runs with `go test ./...` and has no build tag.

## Line map

### Line table

Kinds: `rule` (the line does, decides or starts something), `state` (a variable), `structure` (a line without behavior, with the reason in the description).

| Lines | Kind | Description | Code | Tests |
|---|---|---|---|---|
| 1 | structure | The heading of the list of variables. It holds no variable and has no behavior. | | |
| 2-4 | state | The height, the round and the step of the round. | `internal/consensus/consensus.go:Machine.h`, `internal/consensus/consensus.go:Machine.round`, `internal/consensus/consensus.go:Machine.step` | |
| 5 | state | The decision of a height. The core gives it as the Decide action (block and commit) and keeps only a flag that the height is decided. The block store of the node (C2) keeps the block. | `internal/consensus/consensus.go:Decide`, `internal/consensus/consensus.go:Machine.decided` | |
| 6-7 | state | The locked value and the locked round. The core keeps the full locked block. | `internal/consensus/consensus.go:Machine.lockedBlock`, `internal/consensus/consensus.go:Machine.lockedRound` | |
| 8-9 | state | The valid value and the valid round. The core keeps the full valid block. | `internal/consensus/consensus.go:Machine.validBlock`, `internal/consensus/consensus.go:Machine.validRound` | |
| 10 | rule | On start, the node sends StartHeight. The core sets the height, clears the state of the height and starts round 0. | `internal/consensus/consensus.go:Machine.Handle`, `internal/consensus/consensus.go:Machine.startHeight`, `internal/node/restart.go:Node.Start` | `internal/consensus:TestInv7and11_StartHeight`, `internal/consensus:TestL11to21_StartRound` |
| 11-21 | rule | Start of a round: set the round and the step propose. The proposer of the round sends a proposal: the valid value with its valid round if there is one, else a new block from GetValue with valid round -1. The other validators schedule timeoutPropose. The two else lines (17 and 20) are the other branches of the same decision and have no code of their own. | `internal/consensus/rules.go:Machine.startRound`, `internal/consensus/consensus.go:Proposer`, `internal/consensus/consensus.go:Config.timeout` | `internal/consensus:TestL11to21_AC01a_ProposerRotation`, `internal/consensus:TestL11to21_AC01b_StartRoundBySkip`, `internal/consensus:TestL11to21_StartRound`, `internal/consensus:TestInv9_AC02_TimeoutOfEachStepAndRound` |
| 22-27 | rule | At step propose, a proposal of the proposer with valid round -1: prevote the block if it is valid and the core is not locked on another block, else prevote nil. The step becomes prevote. Line 25 is the else branch. | `internal/consensus/rules.go:Machine.prevoteRule` | `internal/consensus:TestL22to27_AC03_PrevoteRule`, `internal/consensus:TestL26_InvalidProposalGivesNilPrevote`, `internal/consensus:TestL22_ProposalFromNonProposerIgnored` |
| 28-33 | rule | At step propose, a proposal with a valid round vr from 0 to round-1 and 2f+1 prevotes for it in round vr: prevote the block if it is valid and (the locked round is not above vr or the core is locked on this block), else prevote nil. The step becomes prevote. Line 31 is the else branch. | `internal/consensus/rules.go:Machine.prevoteRule` | `internal/consensus:TestL28to33_AC04_PrevoteRuleWithValidRound`, `internal/consensus:TestL28to33_AC04c_RestoredLockAtValidRound`, `internal/consensus:TestVC_AC01d_Line28` |
| 34-35 | rule | At step prevote, 2f+1 prevotes of any value in the round, for the first time in the round: schedule timeoutPrevote. | `internal/consensus/rules.go:Machine.prevoteTimeoutRule` | `internal/consensus:TestL34to35_AC05_PrevoteTimeout`, `internal/consensus:TestL36_TwoFPrevotesGiveNoPrecommit`, `internal/consensus:TestVC_AC01e_Line34` |
| 36-43 | rule | A valid proposal of the round and 2f+1 prevotes for it in the round, at step prevote or later, for the first time in the round. At step prevote: lock on the block, precommit it, step precommit. At step prevote or precommit: set the valid value and the valid round. | `internal/consensus/rules.go:Machine.lockRule` | `internal/consensus:TestL36to43_AC06_LockRule`, `internal/consensus:TestL36_LockAndPrecommit`, `internal/consensus:TestVC_AC01a_Line36` |
| 44-46 | rule | At step prevote, 2f+1 nil prevotes in the round: precommit nil, step precommit. | `internal/consensus/rules.go:Machine.nilPrecommitRule` | `internal/consensus:TestL44to46_AC07_NilPrecommit`, `internal/consensus:TestVC_AC01c_Line44` |
| 47-48 | rule | 2f+1 precommits of any value in the round, at any step, for the first time in the round: schedule timeoutPrecommit. | `internal/consensus/rules.go:Machine.precommitTimeoutRule` | `internal/consensus:TestL47to48_AC05_PrecommitTimeout`, `internal/consensus:TestL49_DecideWhenProposalComesLast`, `internal/consensus:TestVC_AC01f_Line47` |
| 49-54 | rule | A valid proposal of any round r of the height and 2f+1 precommits for it in round r, when the height has no decision yet: decide. The core gives Decide with the block and the commit and marks the height decided. The next height (lines 52-54: the height step, the reset of locks and logs, round 0) is done by the node with StartHeight(H+1); see "Height change" in the implementation choices. | `internal/consensus/rules.go:Machine.decideRule`, `internal/consensus/consensus.go:Machine.startHeight`, `internal/consensus/consensus.go:Machine.resetHeight`, `internal/node/node.go:Node.replay` | `internal/consensus:TestL49to54_AC08_Decide`, `internal/consensus:TestL49_Decide`, `internal/consensus:TestVC_AC01b_Line49`, `internal/consensus:TestCC_AC06_DecideCommitPassesVerifyCommit` |
| 55-56 | rule | Messages of f+1 different validators with a round above the current round: start that round. | `internal/consensus/rules.go:Machine.skipRule`, `internal/consensus/consensus.go:Machine.noteSender` | `internal/consensus:TestL55to56_AC10_RoundSkip`, `internal/consensus:TestVC_AC01g_Line55` |
| 57-60 | rule | The handler of timeoutPropose (line 57 is its header): if the height, the round and the step propose still match, prevote nil and go to step prevote. | `internal/consensus/rules.go:Machine.onTimeout`, `internal/consensus/rules.go:Machine.onTimeoutPropose` | `internal/consensus:TestL57to67_AC09_TimeoutHandlers`, `internal/consensus:TestL57to67_AC14_SilentValidator` |
| 61-64 | rule | The handler of timeoutPrevote (line 61 is its header): if the height, the round and the step prevote still match, precommit nil and go to step precommit. | `internal/consensus/rules.go:Machine.onTimeoutPrevote` | `internal/consensus:TestL57to67_AC09_TimeoutHandlers` |
| 65-67 | rule | The handler of timeoutPrecommit (line 65 is its header): if the height and the round still match, start the next round. | `internal/consensus/rules.go:Machine.onTimeoutPrecommit` | `internal/consensus:TestL57to67_AC09_TimeoutHandlers`, `internal/consensus:TestL57to67_AC14_SilentValidator` |

The order in which the core checks the rules on one input is in the comment of `Machine.run` (`internal/consensus/rules.go:Machine.run`) and in "Implementation choices" below.

### External functions to ports

Algorithm 1 uses these functions and does not define them. The core gets them from its ports and its actions (C1, C2).

| Function | Code | Algorithm 1 lines |
|---|---|---|
| `proposer` | `internal/consensus/consensus.go:Proposer` | 14, 22, 28, 36, 49 |
| `getValue` | `internal/consensus/consensus.go:Ports.GetValue` | 18 |
| `valid` | `internal/consensus/consensus.go:Ports.Valid`, `internal/consensus/consensus.go:Machine.isValid` | 23, 29, 36, 50 |
| `id` | `internal/types/block.go:Block.Hash`, `internal/types/types.go:ValueOf` | 24, 28, 30, 36, 40, 49 |
| `broadcast` | `internal/consensus/consensus.go:SendProposal`, `internal/consensus/consensus.go:SendVote` | 19, 24, 26, 30, 32, 40, 45, 59, 63 |
| `schedule` | `internal/consensus/consensus.go:ScheduleTimeout` | 21, 35, 48 |
| `timeoutPropose` | `internal/consensus/consensus.go:Config.timeout`, `internal/consensus/consensus.go:Config.ProposeBase` | 21 |
| `timeoutPrevote` | `internal/consensus/consensus.go:Config.timeout`, `internal/consensus/consensus.go:Config.PrevoteBase` | 35 |
| `timeoutPrecommit` | `internal/consensus/consensus.go:Config.timeout`, `internal/consensus/consensus.go:Config.PrecommitBase` | 48 |

## Differences from Algorithm 1

This section lists each difference between the code and Algorithm 1 that an accepted contract or an accepted task decision gives. The safety and liveness text comes from the text of C1 (`proven/architecture/contracts.md`) and from the design note of the vote-conflicts task (`proven/tasks/vote-conflicts/design-note.md`). It makes no other claim, other than the derivations that are marked as derived.

### Intended deviations

#### D-1 C1 inv. 4 (revision 17): a conflicting vote needs f+1 other supporters

- Lines: 28, 34, 36, 44, 47, 49, 55 (the lines that count messages).
- Code: Algorithm 1 counts all messages that a process gets. The core stores votes by round, kind, validator and value. The first vote of a validator for a round and kind is stored. A vote of the same validator for another value is stored only if, before this input, f+1 or more other validators have a stored vote for that value. Else the vote gives no action and the core does not keep it. A validator has not more than 1 + floor((n-1)/(f+1)) stored votes for one round and kind (2 for n = 4). Each count counts a validator not more than once. See `internal/consensus/consensus.go:Machine.acceptVote`, `internal/consensus/consensus.go:Machine.count`, `internal/consensus/consensus.go:Machine.countAny`, `internal/consensus/consensus.go:Machine.KnownVotes`.
- Safety: two sets of 2f+1 of n = 3f+1 validators share f+1 or more validators, and one or more of them is honest. No honest validator signs two values for one height, round and kind. Each core counts a subset of the signed votes, one per validator and value, as Algorithm 1 counts messages from 2f+1 distinct processes. The agreement argument and the lock argument use only this quorum property (design note section 4).
- Liveness: the premise is the retransmission of `KnownVotes` (F-22, C2) in place of the gossip of the paper. Each quorum for a value at an honest core has f+1 or more honest first votes; they reach each honest core. Each Byzantine vote of that quorum is stored at the core that holds the quorum and goes out in each retransmission. When it arrives after the honest support, it passes the f+1 condition. The design note, section 5, shows the schedule of RISK-24 with n = 4: the three honest cores decide in round 2. The premises of the design note (section 5): an honest validator signs not more than one vote for one height, round and kind (this is false for a restarted sim node before the sign guard, RISK-29); the core that holds a quorum of round r is in a round of r or higher, so `KnownVotes` includes round r.
- Clause: C1 revision 17 inv. 4 (a) to (e); owner decision Q-089; `proven/tasks/vote-conflicts/design-note.md` sections 2, 4 and 5.
- Tests: `internal/consensus:TestVC_AC02ab_StoreCondition`, `internal/consensus:TestVC_AC02c_StoreConditionN7`, `internal/consensus:TestVC_AC03a_BoundN4`, `internal/consensus:TestVC_AC03b_BoundN7`, `internal/consensus:TestVC_AC03c_BoundProperty`, `internal/consensus:TestVC_AC08_CountsOnlyForOwnValue`, `internal/consensus:TestVC_AC07_RetransmissionCarriesConflictingVote` (the liveness schedule), `internal/consensus:TestInv4_AC12b_FirstVoteCountsOnly`. The name of the last test is historical: it comes from C1 revision 16, where only the first vote counted. It now checks revision 17: a conflicting vote with two other supporters is stored (it gives the lock and the decision), and a conflicting vote with one other supporter is refused.

#### D-2 C1 inv. 13: restore at step prevote schedules timeoutPrevote at once

- Lines: 34-35 (with the handler of lines 61-64).
- Code: `New` with a snapshot at step prevote returns one ScheduleTimeout for timeoutPrevote of the restored round. Algorithm 1 schedules it only after 2f+1 prevotes of any value in the round (line 34). See `internal/consensus/consensus.go:New`.
- Safety: C1 inv. 13 states the effect: an earlier nil precommit, which is safe. C1 inv. 8: the timeout handlers are safe at any time in Algorithm 1.
- Liveness (derived from C1 inv. 13 and inv. 8; not C1 text): the restored validator does not wait for 2f+1 prevotes without a timer. It can send its nil precommit before it sees 2f+1 prevotes, so it can leave the round without the precommit that it would send later.
- Clause: C1 inv. 13 and inv. 8.
- Tests: `internal/consensus:TestInv7and8_AC11_RestoreSchedulesOneTimeout`.

#### D-3 C1 inv. 8: restore at step precommit schedules timeoutPrecommit at once

- Lines: 47-48 (with the handler of lines 65-67).
- Code: `New` with a snapshot at step precommit returns one ScheduleTimeout for timeoutPrecommit of the restored round. Line 47 needs 2f+1 precommits of any value first. When the timeout fires, the core starts the next round. See `internal/consensus/consensus.go:New`.
- Safety: C1 inv. 8: these handlers are safe at any time in Algorithm 1; they prevote nil, precommit nil or start round R+1.
- Liveness (derived from C1 inv. 8; not C1 text): the restored validator does not wait for 2f+1 precommits without a timer. It can start the next round before it sees 2f+1 precommits of the restored round.
- Clause: C1 inv. 8.
- Tests: `internal/consensus:TestInv7and8_AC11_RestoreSchedulesOneTimeout`.

#### D-4 C1 inv. 8: restore at step propose schedules timeoutPropose, also for the proposer

- Lines: 14-21.
- Code: `New` with a snapshot at step propose returns one ScheduleTimeout for timeoutPropose of the restored round, also when the validator is proposer of that round. It does not call GetValue and gives no proposal for the restored round. In Algorithm 1 the proposer sends a proposal and schedules no timeoutPropose. See `internal/consensus/consensus.go:New`.
- Safety: C1 inv. 8: the handler of timeoutPropose prevotes nil and is safe at any time in Algorithm 1.
- Liveness (derived from C1 inv. 8 and C2 restart step 6; not C1 text): if the proposer sent its proposal before the restart, the other validators have it. On restart the node signs a loaded proposal intent again, feeds it to the core and retransmits it (C2 restart step 6, `internal/node/restart.go:Node.resign`), so the proposal can reach the other validators again. If there is no loaded intent, the round has no proposal from this validator and it ends by the timeouts of lines 57-67; the proposer of the next round (the proposer formula) continues.
- Clause: C1 inv. 8.
- Tests: `internal/consensus:TestSM_RestoredProposerSchedulesTimeoutPropose` (the proposer case); `internal/consensus:TestInv7and8_AC11_RestoreSchedulesOneTimeout` (a validator that is not the proposer).

#### D-5 C1 inv. 7 and 8: after a restore, the "first time" conditions start again

- Lines: 34, 36, 47.
- Code: the Snapshot of C1 has the height, round, step, lock and valid value, and no "first time" flag. `New` with a snapshot clears the flags of lines 34, 36 and 47, and it restores no proposal and no vote. So in the restored round each of the three rules can fire once when its messages arrive again. A second timeoutPrevote or timeoutPrecommit of the round can be scheduled, and line 36 can set the valid value again. See `internal/consensus/consensus.go:New`, `internal/consensus/consensus.go:Machine.resetHeight`.
- Safety (derived from C1 inv. 8 and the C1 Snapshot): C1 inv. 8 says that the timeout handlers are safe at any time in Algorithm 1. The restored state has no message log and no first-time flag, so lines 34, 36 and 47 of Algorithm 1 apply to it unchanged. The handlers of lines 57-67 check the height and the round (lines 58, 62, 66; line 66 checks no step), and the handlers of lines 57-64 also the step (lines 58 and 62), so a second timer has no effect after the first one.
- Liveness (derived from the same text): no effect other than the extra timer.
- Clause: C1 Snapshot definition, inv. 7 and inv. 8.
- Tests: `internal/consensus:TestSM_RestoreStartsFirstTimeConditionsAgain`.

#### D-6 C1 inv. 14: no roll back after a sign-guard refusal

- Lines: 38-41 (lock and precommit), also the messages of lines 19, 24, 26, 30, 32, 40, 45, 59, 63.
- Code: the core changes its state when a rule fires (for example the lock in `Machine.lockRule`) and returns the vote as an action. If the sign guard of the node (C2 step 0) refuses the vote, the core is not rolled back, and a later snapshot can carry a lock without a signed precommit. The core has no input for a refusal. See `internal/consensus/rules.go:Machine.lockRule`, `internal/consensus/consensus.go:Machine.stamp`.
- Safety: in Algorithm 1 locks only increase (C1 inv. 14).
- Liveness: a refused vote is not fed back to the core, so the liveness of that round depends on the timeouts (C1 inv. 14).
- Clause: C1 inv. 14.
- Tests: `internal/node:TestWS_AC05_a_RefusedIntentLeavesNoRecordAndNoSecondSignature` shows the refusal of the guard (no record, no second signature). No direct test for the core state after a refusal: the core has no refusal input, so the behavior is the absence of a roll back.

#### D-7 C1 inv. 3: one proposal for each round

- Lines: 22, 28, 36, 49.
- Code: the core keeps the first proposal of proposer(H, R) for each round and gives no action for a second one. A second, different proposal of an equivocating proposer cannot fire line 22, 28, 36 or 49 in that round. A quorum of prevotes or precommits for the block of the second proposal does not lock and does not decide at this core in that round. See `internal/consensus/consensus.go:Machine.acceptProposal`.
- Safety: C1 inv. 3: the core accepts a proposal only from proposer(H, R). C1 inv. 6: Decide needs the proposal of round R for the block and 2f+1 precommits for it.
- Liveness: a core that kept the first proposal does not use a quorum for the second one in that round. (Derived from the code text above; premise: the first proposal stays kept for the round.)
- Clause: C1 inv. 3; the definition "Accepted input" of the lock-properties task contract (revision 7): a proposal is accepted if it is the first proposal of its round.
- Tests: `internal/consensus:TestSM_SecondProposalOfRoundCannotFireLines36And49` (lines 36 and 49); no direct test for lines 22 and 28, because the second proposal is refused before any rule reads it, and the test above shows that refusal.

### Implementation choices

Algorithm 1 gives no detail for these points.

| Choice | Lines | Behavior | Source | Tests |
|---|---|---|---|---|
| Rule order | 22-67 | When more than one rule is enabled on one input, the core checks the rules in a fixed order: decide, round skip, prevote for the proposal, lock and precommit, nil precommit, timeoutPrevote, timeoutPrecommit. After each rule that fires, it starts again from the first rule. | The comment of `internal/consensus/rules.go:Machine.run`; consensus-core task contract revision 4, "Rule order" | `internal/consensus:TestL49to54_AC08_Decide` (decide before the prevote of line 22), `internal/consensus:TestL36_LockAndPrecommit` (lock before timeoutPrevote); the other pairs have no direct test |
| Proposer formula | 14, 22, 28, 36, 49 | proposer(h, r) is validator (h-1+r) mod n, computed without overflow. | consensus-core task contract revision 4, R-02 | `internal/consensus:TestL11to21_AC01a_ProposerRotation` |
| Timeout formula | 21, 35, 48 | The timeout of round r for a step is base + r*delta of that step. If the sum does not fit in a duration, it is the largest duration. | C1 inv. 9; consensus-core task contract revision 4, R-03 and A-04 | `internal/consensus:TestInv9_AC02_TimeoutOfEachStepAndRound`, `internal/consensus:TestInv9_AC02_TimeoutOverflowSaturates` |
| Round limit MaxRound | 55-56, 65-67 | The core never starts a round above MaxRound. The handler of timeoutPrecommit at MaxRound gives no action. | consensus-core task contract revision 4, A-04 | `internal/consensus:TestL57to67_AC09_TimeoutHandlers`, `internal/consensus:TestL55to56_AC10_RoundSkip` |
| Round skip count | 55-56 | The core counts different validators with a stored proposal or vote of a higher round (a proposal only if the core kept it). With f+1 of them it starts the highest such round. | consensus-core task contract revision 4, A-05; C1 inv. 4 (e) | `internal/consensus:TestL55to56_AC10_RoundSkip`, `internal/consensus:TestVC_AC01g_Line55` |
| Duplicate and invalid inputs | 22, 28, 36, 49 | A duplicate gives no action. An input with a round outside 0 to MaxRound, an unknown kind, a validator index outside the set, a hash or height that does not match the block, or a proposal whose valid round is not in -1 to R-1 gives no action and no panic. A proposal with a valid round outside that range is never kept, so lines 28, 36 and 49 cannot fire for it (Algorithm 1 limits only line 28 to this range). | C1 inv. 2, inv. 4 (a) and (f); the definition "Accepted input" of the lock-properties task contract (revision 7) | `internal/consensus:TestInv4_DuplicateVoteCountsOnce`, `internal/consensus:TestInv4_AC12c_InvalidInputs`, `internal/consensus:TestProposalChecksBlockBinding` |
| Inputs of other heights | all | An input other than StartHeight with a height other than the current height gives no action. The core stores the proposals and votes of future rounds of the current height. | C1 inv. 10, 11, 12 | `internal/consensus:TestInv10_WrongHeightGivesNoAction` |
| Height change | 10, 52-54 | After a decision the core gives no more action for the height. The node sends StartHeight(H+1) after the commit; it clears the state of the height, also when the core did not decide it (the sync path). The first StartHeight can set any height from 1. Locks and valid values are reset by StartHeight. | C1 inv. 6, 7, 11; C2 | `internal/consensus:TestInv7and11_StartHeight`, `internal/consensus:TestL49to54_AC08_Decide` |
| Messages of heights h+1 and h+2 or more (node) | 22-56 (the lines that read messages) | Algorithm 1 keeps each message in its log. The node gives the core only messages of the current height h. A message of height h+1 goes to a buffer (one message for each validator, round and kind; the M = 4 lowest rounds for each validator) and reaches the core after StartHeight(h+1). A message of height h+2 or more is not kept: it starts a sync (trigger (a)). A dropped message has the effect of a lost message. Liveness premise: the retransmission of `KnownVotes` (F-22, C2) delivers it again. | C2 ingress rules 5 and 6; consensus-core task contract, A-02 (M = 4); `proven/tasks/vote-conflicts/design-note.md` section 6; code: `internal/node/node.go:BufferRounds`, `internal/node/node.go:Node.buffer`, `internal/node/node.go:Node.replay` | `internal/node:TestBufferLimits`, `internal/node:TestAC09b_BufferKeepsTheFourLowestRounds`, `internal/node:TestFutureMessagesReplayAfterCommit`, `internal/node:TestAC09d_ReplayOrderIsRoundKindValidator`, `internal/node:TestAC09c_VoteOfAFarHeightIsCountedOnly`, `internal/node:TestSyncAC02_TriggerAAndTheRotation`; no direct test for the retransmission that delivers a dropped message again |
| Valid kept for each proposal | 23, 29, 36, 50 | The core calls Valid one time for each kept proposal and keeps the result. This is not a difference of behavior while Valid gives one result for one block in a height: the application port is deterministic (the same state and the same block give the same result). | C1 inv. 1 and the Ports of C1; the C2 App port (`proven/architecture/contracts.md`, "C2 App port"); code: `internal/consensus/consensus.go:Machine.isValid` | no test is added, because this is not a difference |

## TLA+ specification

The official TLA+ specification of Algorithm 1 is the file `TendermintAcc_004_draft.tla`, in the directory `spec/light-client/accountability` of the CometBFT repository, at the release tag v0.38.0:

https://github.com/cometbft/cometbft/blob/v0.38.0/spec/light-client/accountability/TendermintAcc_004_draft.tla

- Maintainer: CometBFT (repository github.com/cometbft/cometbft). The specification comes from Informal Systems, the authors of the Tendermint specifications; the author names are those that the file gives.
- This project has no own TLA+ model and runs no model check. An own TLA+ model is a change scenario of the project.
- Check record: on 2026-12-14 the project checked the link, the names, the completeness of the name map and its line column against the file at tag v0.38.0, and the line numbers 1-67 of this map against Algorithm 1 of arXiv:1807.04938v3. The rows below agree with that check.
- The map covers the variables and the actions of the file, and one operator, StartRound. It does not cover the constants, the other operators (the fault model) and the invariants.
- StartRound is an operator that the actions use (it sets the round and the step). It is not an action of Next.
- The file merges some handlers of Algorithm 1 into one action; the lines column shows the lines that each action covers. The file models the timeouts as non-deterministic, so the action OnTimeoutPropose covers the schedule of timeoutPropose (lines 20-21) and the handler (lines 57-60).
- The file comment of UponProposalInPrevoteOrCommitAndPrevote gives lines 36-46, but the action does lines 36-43. Lines 44-46 are the action OnQuorumOfNilPrevotes. The row keeps 36-43.

| TLA+ name | Kind | Go identifier | Algorithm 1 lines |
|---|---|---|---|
| round | variable | `internal/consensus/consensus.go:Machine.round` | 3 |
| step | variable | `internal/consensus/consensus.go:Machine.step` | 4 |
| decision | variable | `internal/consensus/consensus.go:Machine.decided`, `internal/consensus/consensus.go:Decide` | 5 |
| lockedValue | variable | `internal/consensus/consensus.go:Machine.lockedBlock` | 6 |
| lockedRound | variable | `internal/consensus/consensus.go:Machine.lockedRound` | 7 |
| validValue | variable | `internal/consensus/consensus.go:Machine.validBlock` | 8 |
| validRound | variable | `internal/consensus/consensus.go:Machine.validRound` | 9 |
| msgsPropose | variable | `internal/consensus/consensus.go:Machine.proposals` | 19, 22, 28, 36, 49, 55 |
| msgsPrevote | variable | `internal/consensus/consensus.go:Machine.votes` | 24, 26, 28, 30, 32, 34, 36, 44, 55, 59 |
| msgsPrecommit | variable | `internal/consensus/consensus.go:Machine.votes` | 40, 45, 47, 49, 55, 63 |
| evidencePropose | variable | no counterpart: the core keeps no such set, and the detector of conflicting messages is in the package internal/evidence and runs in the node before the core (C2). | none |
| evidencePrevote | variable | no counterpart: the core keeps no such set, and the detector of conflicting messages is in the package internal/evidence and runs in the node before the core (C2). | none |
| evidencePrecommit | variable | no counterpart: the core keeps no such set, and the detector of conflicting messages is in the package internal/evidence and runs in the node before the core (C2). | none |
| action | variable | no counterpart: a variable of the model that names the last step of the model; the core returns the actions of each Handle call and keeps no such field. | none |
| Init | action | `internal/consensus/consensus.go:New` | 2-10 |
| StartRound | operator | `internal/consensus/rules.go:Machine.startRound` | 11-13 |
| InsertProposal | action | `internal/consensus/rules.go:Machine.startRound` | 14-19 |
| UponProposalInPropose | action | `internal/consensus/rules.go:Machine.prevoteRule` | 22-27 |
| UponProposalInProposeAndPrevote | action | `internal/consensus/rules.go:Machine.prevoteRule` | 28-33 |
| UponQuorumOfPrevotesAny | action | `internal/consensus/rules.go:Machine.prevoteTimeoutRule`, `internal/consensus/rules.go:Machine.onTimeoutPrevote` | 34-35, 61-64 |
| UponProposalInPrevoteOrCommitAndPrevote | action | `internal/consensus/rules.go:Machine.lockRule` | 36-43 |
| OnQuorumOfNilPrevotes | action | `internal/consensus/rules.go:Machine.nilPrecommitRule` | 44-46 |
| UponQuorumOfPrecommitsAny | action | `internal/consensus/rules.go:Machine.precommitTimeoutRule`, `internal/consensus/rules.go:Machine.onTimeoutPrecommit` | 47-48, 65-67 |
| UponProposalInPrecommitNoDecision | action | `internal/consensus/rules.go:Machine.decideRule` | 49-54 |
| OnRoundCatchup | action | `internal/consensus/rules.go:Machine.skipRule` | 55-56 |
| OnTimeoutPropose | action | `internal/consensus/rules.go:Machine.startRound`, `internal/consensus/rules.go:Machine.onTimeoutPropose` | 20-21, 57-60 |
| Next | action | `internal/consensus/consensus.go:Machine.Handle` | 10-67 |
