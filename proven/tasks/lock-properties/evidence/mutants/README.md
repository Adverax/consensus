# Mutant runs (AC-06, R-07, A-05)

Candidate: commit `7b7689b470b9eea7a4b2692eed7ba91c1aa1fd47` (repair round 1). The first line of each log file is this commit hash, and the second line is `mutant: Mn`. This replaces the first run of the first candidate a77bc6c (review LP-R1-02).

Each mutant was applied alone to `internal/consensus/rules.go` or `consensus.go` with the Edit tool, then reverted. After each revert, `git diff --stat -- internal/consensus/consensus.go internal/consensus/rules.go` was empty. No mutant is committed. Each `.diff` file is the diff against the commit above.

Command (run from the checkout root, for each mutant and for the candidate):

    go test ./internal/consensus ./internal/sim -run 'TestLP_|FuzzCoreSequence' -count=1 -v

`TestLP_` includes AC-01 .. AC-05 (the AC-05 tests are `TestLP_AC05_SimPartitionsKeepAgreement` and `TestLP_AC05_RepeatedSeedAndHookDigest` in `internal/sim`) and the named schedules, also `TestLP_AC03c_ConflictingByzantinePrevoteSafety` (LP-C-22). `FuzzCoreSequence` runs its seed corpus as a normal test. The 30 s fuzz run is not done for a mutant, because other tests of this task fail (AC-06).

Candidate without mutants: exit 0, 14 tests pass, 0 fail (`candidate.log`).

| Mutant | Algorithm 1 line | Change | Diff | Log | Failing tests | First failure line |
|---|---|---|---|---|---|---|
| M1 | 23 | `lockOK = true` for a proposal with valid round -1 | `M1.diff` | `M1.log` | AC04a, AC03c, AC04b, AC04c, AC04d, AC04f, AC03_RandomSchedules, AC03b_SameSeedSameSteps, AC01_LocalLockProperties, AC02_CorpusFiresLockRules, FuzzCoreSequence (11) | `TestLP_AC04a_SplitProposal` (`lockprops_named_test.go:140`): core 2: LP-4: prevote id(w) of round 1, valid round -1, against the lock (0, true) |
| M2 | 29 | `lockOK = true` for a proposal with valid round >= 0 | `M2.diff` | `M2.log` | AC03_RandomSchedules, AC01_LocalLockProperties (2) | `TestLP_AC03_RandomSchedules` (`lockprops_sched_test.go:201`): seed 210 step 256: core 3: LP-4: prevote id(w) of round 8, valid round 0, against the lock (5, true) |
| M3 | 28 | the check of 2f+1 prevotes in the valid round is off (`if false && ...`) | `M3.diff` | `M3.log` | AC03c, AC03_RandomSchedules, AC03b_SameSeedSameSteps, AC01_LocalLockProperties, AC02_CorpusFiresLockRules, FuzzCoreSequence (6) | `TestLP_AC03c_ConflictingByzantinePrevoteSafety` (`lockprops_named_test.go:195`): core 1: LP-4: prevote id(w) of round 2, valid round 0, without 2f+1 prevotes id(w) in it |
| M4 | 38-39 | the lock is not set at step prevote | `M4.diff` | `M4.log` | AC04a, AC03c, AC04b, AC04c, AC04d, AC04e, AC04f, AC03_RandomSchedules, AC03b_SameSeedSameSteps, AC01_LocalLockProperties, AC02_CorpusFiresLockRules, FuzzCoreSequence, AC05_SimPartitionsKeepAgreement (13) | `TestLP_AC04a_SplitProposal` (`lockprops_named_test.go:133`): core 3: LP-5: precommit of round 0, lockedRound after the call -1 |
| M5 | 15 | the proposer ignores validValue (`if false && m.validBlock != nil`) | `M5.diff` | `M5.log` | AC04a, AC03c, AC04e, AC04f, AC03_RandomSchedules, AC03b_SameSeedSameSteps, AC01_LocalLockProperties, AC02_CorpusFiresLockRules, FuzzCoreSequence (9) | `TestLP_AC04a_SplitProposal` (`lockprops_named_test.go:140`): core 2: LP-6: proposal with valid round 0 (validRound 0 before the call) without a valid proposal and 2f+1 prevotes |
| M6 | 10-11, 54 | `StartHeight(h+1)` keeps the lock and the valid value | `M6.diff` | `M6.log` | AC03_RandomSchedules, AC03b_SameSeedSameSteps, AC01_LocalLockProperties, AC02_CorpusFiresLockRules, FuzzCoreSequence (5) | `TestLP_AC03_RandomSchedules` (`lockprops_sched_test.go:201`): seed 2 step 12: core 0: LP-7: after StartHeight(2) lock (0, true) valid (0, true) |

The first failure line is the first `FAIL` of the log in test order. Each failing test name has the prefix `TestLP_`, except `FuzzCoreSequence`.

Notes:

- M2 is found only by the random tests (AC-01, AC-03). The named schedules (c) and (d) pass under M2. The named schedules have no case with `lockedRound > vr`.
- M3 is found by the random tests, the corpus, the fuzz target and the LP-C-22 safety schedule (`AC03c`). The named schedules (a)-(f) of AC-04 pass under M3. M6 needs more than the named schedules: they pass under M6.
- The simulation test of AC-05 fails only under M4 (no lock, so the non-vacuity count is 0). The sim runs are not sensitive to M1, M2, M3, M5 and M6 (under M6 the runs stop at height 1, and AC-05 still passes: it checks Agreement only).
- `go test` ran the two packages with `-count=1`.
