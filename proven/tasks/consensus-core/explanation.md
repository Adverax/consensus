# Consensus core: explanation note

Task `consensus-core`, contract revision 4. This note is for the owner review (Q-065). It is not the specification map (F-19).
The code is in `internal/consensus`. All rule functions are in `rules.go`. The machine, `New`, `Handle` and the vote counts are in `consensus.go`.
Test names start with the line numbers of Algorithm 1. Each test that §1 and §4 name exists and passes. §6 also names old tests that the task removed or renamed.

## 1. Algorithm 1 lines, code and tests

| Lines | Code (file, function) | Tests (package `internal/consensus` unless named) |
|---|---|---|
| 11–21 | `rules.go` `startRound`; `consensus.go` `Proposer`, `Config.timeout` | `TestL11to21_AC01a_ProposerRotation`, `TestL11to21_AC01b_StartRoundBySkip`, `TestL11to21_StartRound`, `TestInv9_AC02_TimeoutOfEachStepAndRound` |
| 22–27 | `rules.go` `prevoteRule` (`validRound` = −1) | `TestL22to27_AC03_PrevoteRule`, `TestL26_InvalidProposalGivesNilPrevote` |
| 28–33 | `rules.go` `prevoteRule` (0 ≤ `validRound` < round) | `TestL28to33_AC04_PrevoteRuleWithValidRound` (sub-cases `i_2f1_prevotes_in_vr_not_all_for_v` and `j_2f1_prevotes_in_vr_all_for_w`: 2f+1 prevotes in the valid round that are not all for the proposed block give no action), `TestL28to33_AC04c_RestoredLockAtValidRound` |
| 34–35 | `rules.go` `prevoteTimeoutRule` | `TestL34to35_AC05_PrevoteTimeout`, `TestL36_TwoFPrevotesGiveNoPrecommit` |
| 36–43 | `rules.go` `lockRule` | `TestL36to43_AC06_LockRule`, `TestL36_LockAndPrecommit` |
| 44–46 | `rules.go` `nilPrecommitRule` | `TestL44to46_AC07_NilPrecommit` |
| 47–48 | `rules.go` `precommitTimeoutRule` | `TestL47to48_AC05_PrecommitTimeout`, `TestL49_DecideWhenProposalComesLast` |
| 49–54 | `rules.go` `decideRule` | `TestL49to54_AC08_Decide`, `TestL49_Decide` |
| 55–56 | `rules.go` `skipRule`; `consensus.go` `noteSender` | `TestL55to56_AC10_RoundSkip` |
| 57–60 | `rules.go` `onTimeout`, `onTimeoutPropose` | `TestL57to67_AC09_TimeoutHandlers`, `TestL57to67_AC14_SilentValidator` |
| 61–64 | `rules.go` `onTimeoutPrevote` | `TestL57to67_AC09_TimeoutHandlers`, `TestL57to67_AC14_SilentValidator` |
| 65–67 | `rules.go` `onTimeoutPrecommit` | `TestL57to67_AC09_TimeoutHandlers`, `TestL57to67_AC14_SilentValidator` |

Other tests:
- Restore (C1 inv. 7, 8): `TestInv7and8_AC11_RestoreSchedulesOneTimeout`, `TestInv7_AC11_BrokenSnapshotPanics`.
- C1 invariants: `TestInv1_AC12a_Property`, `TestInv4_AC12b_FirstVoteCountsOnly`, `TestInv5_AC12d_SendsShareSnap`.
- Sim, package `internal/sim`: `TestAC13_OneSilentValidatorKeepsProgress`, `TestAC15a_AgreementWithDelaysCrashAndRestart`, `TestAC15b_PartitionGivesNoCommitAndNilPrevotes`.
- Runtime, package `internal/runtime`: `TestAC16_BlockIntervalKeepsRoundZero`.

## 2. Rule order

The function `run` in `rules.go` takes the first enabled rule. After each rule that fires, it starts again from rule 1. It stops when no rule is enabled.

1. Decide (49–54). A decision ends the height, so no later rule signs.
2. Round skip (55–56).
3. Prevote for the proposal (22–27, 28–33).
4. Lock and precommit (36–43).
5. Nil precommit (44–46).
6. Schedule timeoutPrevote (34–35).
7. Schedule timeoutPrecommit (47–48).

Rules 6 and 7 come after rules 4 and 5. Thus the core does not schedule a timeoutPrevote for a step that rule 4 or 5 has already left. Its handler (61–64) would have no effect.

## 3. Assumptions and decisions

- A-01: `New(restored)` is in this task. A snapshot that breaks a snapshot rule makes `New` panic. The node restart steps stay in wal-signguard.
- A-02: M = 4, the named value `node.BufferRounds`. The runtime and the sim use it.
- A-03: The timeout values do not change (sim: 1 s base, 500 ms delta; genesis keys: 1000 ms and 500 ms).
- A-04: The core never starts a round above `MaxRound`. A timeout delay that overflows is the largest `time.Duration`.
- A-05: The round skip counts different validators (f+1) that sent a stored message of a higher round. It starts the highest such round.
- A-06: This note has the form that this section and the sections above show.
- A-07: "The pause does not break rounds" means that each height 1..5 commits in round 0 with the 1 s pause. A control run without the pause gives the same rounds.
- RAT-36 (runtime pause): a timer that the node schedules in the loop pass that commits a block, or during the pause, starts its delay at the end of the pause. Before this change, a non-proposer scheduled timeoutPropose (1000 ms) in the commit call. At the end of the 1 s pause, the timer and the held proposal frame were ready together. The `select` could pick the timer first. The node then sent a nil prevote and the height went to round 1. Now the loop collects the timers of a pass and starts them after the pass, with the rest of the pause added. With `BlockInterval` = 0 the behavior is the same as before. Only `internal/runtime/runtime.go` changed. C1 and C2 did not change.

## 4. Intended deviations from C1

- Inv. 13. After a restore at step prevote, the core schedules timeoutPrevote at once. Algorithm 1 starts it only after 2f+1 prevotes of any value. The effect is safe: the node can send its nil precommit earlier. The test is `TestInv7and8_AC11_RestoreSchedulesOneTimeout`.
- Inv. 14. After a guard refusal (C2 step 0), the core does not roll back. A later snapshot can hold a lock without a signed precommit. Locks only increase in Algorithm 1, so this is safe. A refused vote is not fed back, so liveness for that round depends on timeouts. The sign guard is in wal-signguard. This task has no test for it.

## 5. Known limits (non-goals)

- No progress after a partition heals (S-F5). It needs retransmission (F-22). AC-15 checks only "no commit and no fork" during the partition.
- No block sync. Thus the h+2 discard stays (RISK-21).
- No Evidence detector, no `VerifyCommit`, no WAL restore and no sign guard in the node.
- No adversarial lock schedules and no `FuzzCoreSequence` (lock-properties).
- No named S-F1..S-F6 scenarios and no Byzantine nodes (byzantine-nodes).
- No liveness bound (invariants) and no specification map (spec-map).

## 6. Changed walking-skeleton tests (C-06)

| Old test | New test or change | Line |
|---|---|---|
| `TestL23_InvalidProposalGivesNoPrevote` | `TestL26_InvalidProposalGivesNilPrevote`: an invalid proposal gives a nil prevote and step prevote | 26–27 |
| `TestL36_TwoFPrevotesGiveNoPrecommit` | The third prevote of any value now schedules timeoutPrevote. It still gives no precommit | 34–35 |
| `TestL49_DecideWhenProposalComesLast` | The third precommit of any value now schedules timeoutPrecommit. The decision is unchanged | 47–48 |
| `internal/node/ingress_test.go` `TestAC06_BadSignaturesDoNotChangeTheState` | The timer step moved after the height 2 proposal. Before the proposal, the timeout gives a nil prevote | 58–59 |
| `internal/runtime/runtime_test.go` helper `decisions` | It also records the round of each commit. No assertion is weaker. `TestAC16_BlockIntervalKeepsRoundZero` is new | none |

## 7. Seed 42 digest (C-05)

`go run -buildvcs=true ./cmd/sim -seed 42` gives the digest `e251557a1284266bef11137f4a94a4a639ce275e522968de83a80f8319756a8a`. It is the same as on the base (906e990). The recorded runs `C.sim42a` and `C.sim42b` show it.
