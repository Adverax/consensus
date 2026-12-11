# Mutant runs (AC-06, R-07, A-05)

Each mutant was applied alone to `internal/consensus/rules.go` or `consensus.go`, then reverted. After each revert, `git diff --stat -- internal/consensus/consensus.go internal/consensus/rules.go` was empty. No mutant is committed.

Command (run from the checkout root, for each mutant and for the candidate):

    go test ./internal/consensus ./internal/sim -run 'TestLP_|FuzzCoreSequence' -count=1 -v

`TestLP_` includes AC-01 .. AC-05 (the AC-05 tests are `TestLP_AC05_SimPartitionsKeepAgreement` and `TestLP_AC05_RepeatedSeedAndHookDigest` in `internal/sim`). `FuzzCoreSequence` runs its seed corpus as a normal test. The 30 s fuzz run is not done for a mutant, because other tests of this task fail (AC-06).

Candidate without mutants: exit 0, 13 tests pass, 0 fail (`candidate.log`).

| Mutant | Algorithm 1 line | Change | Diff | Log | Failing tests | First failure line |
|---|---|---|---|---|---|---|
| M1 | 23 | `lockOK = true` for a proposal with valid round -1 | `M1.diff` | `M1.log` | AC04a, AC04b, AC04c, AC04d, AC04f, AC03_RandomSchedules, AC01_LocalLockProperties, AC02_CorpusFiresLockRules, FuzzCoreSequence | `TestLP_AC04a_SplitProposal`: core 2: LP-4: prevote id(w) of round 1, valid round -1, against the lock (0, true) |
| M2 | 29 | `lockOK = true` for a proposal with valid round >= 0 | `M2.diff` | `M2.log` | AC03_RandomSchedules, AC01_LocalLockProperties | `TestLP_AC03_RandomSchedules`: seed 168 step 213: core 2: LP-4: prevote id(w) of round 7, valid round 2, against the lock (5, true) |
| M3 | 28 | the check of 2f+1 prevotes in the valid round is off (`if false && ...`) | `M3.diff` | `M3.log` | AC03_RandomSchedules, AC03b_SameSeedSameSteps, AC01_LocalLockProperties, AC02_CorpusFiresLockRules, FuzzCoreSequence | `TestLP_AC03_RandomSchedules`: seed 1 step 109: core 3: LP-4: prevote id(w) of round 4, valid round 2, without 2f+1 prevotes id(w) in it |
| M4 | 38-39 | the lock is not set at step prevote | `M4.diff` | `M4.log` | AC04a, AC04b, AC04c, AC04d, AC04e, AC04f, AC03_RandomSchedules, AC03b_SameSeedSameSteps, AC01_LocalLockProperties, AC02_CorpusFiresLockRules, FuzzCoreSequence, AC05_SimPartitionsKeepAgreement | `TestLP_AC04a_SplitProposal`: core 3: LP-5: precommit of round 0, lockedRound after the call -1 |
| M5 | 15 | the proposer ignores validValue (`if false && m.validBlock != nil`) | `M5.diff` | `M5.log` | AC04a, AC04e, AC04f, AC03_RandomSchedules, AC03b_SameSeedSameSteps, AC01_LocalLockProperties, AC02_CorpusFiresLockRules, FuzzCoreSequence | `TestLP_AC04a_SplitProposal`: core 2: LP-6: proposal with valid round 0 (validRound 0 before the call) without a valid proposal and 2f+1 prevotes |
| M6 | 10-11, 54 | `StartHeight(h+1)` keeps the lock and the valid value | `M6.diff` | `M6.log` | AC03_RandomSchedules, AC03b_SameSeedSameSteps, AC01_LocalLockProperties, AC02_CorpusFiresLockRules, FuzzCoreSequence | `TestLP_AC03_RandomSchedules`: seed 2 step 12: core 0: LP-7: after StartHeight(2) lock (0, true) valid (0, true) |

Notes:

- M2 is found only by the random tests (AC-01, AC-03). The named schedules (c) and (d) pass under M2. The named schedules have no case with `lockedRound > vr`.
- M3 is found by the random tests, the corpus and the fuzz target. M3 and M6 need more than the named schedules: the named schedules pass under M3 and M6.
- The simulation test of AC-05 fails only under M4 (no lock, so the non-vacuity count is 0). The sim runs are not sensitive to M1, M2, M3, M5 and M6.
- The test names have the prefix `TestLP_`. `go test` ran the two packages with `-count=1`.
