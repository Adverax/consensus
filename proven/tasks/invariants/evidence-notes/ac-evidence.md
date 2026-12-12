# Evidence notes: invariants (candidate code a848662, record candidate 1af7cf3; base 970c7b0; earlier code ca7ea65, 2687226)

Repair commit 2687226: contract seed counts restored (A-07 reductions removed), unused `noTimeBound` removed, `logLiveness` log lines in the tests that accept `liveness`, test `TestINV_FullModeRatio`.

Code commits: 9aa63af (oracles, `internal/sim/oracle.go`, `internal/sim/sim.go`), ca7ea65 (tests). Files: `internal/sim/oracle_test.go` (synthetic chain, input seams), `internal/sim/oracle_run_test.go` (runs), `internal/sim/sync_test.go` (field `nonHonest` only), `cmd/sim/invariants_test.go`.

## Test for each AC
| AC | Tests |
|---|---|
| AC-01 (a) | `TestINV_AC01_FailLineForEachName` (cmd/sim) |
| AC-01 (b) | `TestINV_AC01_PassLine` (cmd/sim); run `CAND-seed42` |
| AC-01 (c) | `TestINV_AC01_Counts` |
| AC-02 (a)-(e) | `TestINV_AC02_Agreement/{a,b,c,d,e}` |
| AC-02 (f) | `TestINV_AC06a_GoldenRows` (happy, loss, partition rows; same 50 runs) |
| AC-03 (i)-(vi), (xi), (xiii) | `TestINV_AC03_CertificateFaults/*` |
| AC-03 (vii)-(x), (xii) | `TestINV_AC03_BlockFaults/*` |
| AC-03 (xiii), run seam | `TestINV_AC03_StoredCommitOfARun` |
| AC-03 (xiv) | `TestINV_AC03_Property` (testing/quick, 25 cases) |
| AC-04 (a) | `TestINV_AC04_WorkloadRun` |
| AC-04 (b)-(f) | `TestINV_AC04_Validity/*` |
| AC-05 (a), (e) | `TestINV_AC05_ConflictingPrevote` |
| AC-05 (b) | `TestINV_AC05_ConflictingProposals` |
| AC-05 (c) | `TestINV_AC05_ConflictAcrossARestart` |
| AC-05 (d) | `TestINV_AC05_InvalidFramesGiveNoViolation` |
| AC-05 (f) | `TestINV_AC05_CertificateEntryConflict` |
| AC-05 (g) | `TestINV_AC06a_GoldenRows` |
| AC-06 (a) | `TestINV_AC06a_GoldenRows` (table below, log `evidence/CAND-ac06a-table.log`) |
| AC-06 (b) | first two configurations: `TestRT_AC05_EventualDeliveryAfterGST`, `TestRT_AC06_ProgressAfterPartitionHeal` (existing, 10 seeds, assert `liveness` with retransmission off); third: `TestINV_AC06b_NonVacuityWithLossAfterGST` |
| AC-06 (c), (d) | `TestINV_AC06_TimeBound` (3 seeds) |
| AC-06 (e) | `TestINV_AC06e_RoundsAboveZeroAtT0` (10 seeds; asserts R0 >= 1 for at least 1 seed) |
| AC-06 (f) | `TestINV_AC06f_RestartMovesT0` |
| AC-06 (g) | `TestINV_AC06g_ShortRuns` |
| AC-06 (h) | `TestINV_AC06h_NodeDownFromStart` |
| AC-06 (i) | `TestINV_AC06i_R203StallWithNode3NotHonest`; `TestAC14d_R203StallEndsByASecondAttempt` keeps `liveness` |
| AC-06 (j) | `TestINV_AC06_OpenGap` |
| AC-07 | `TestINV_AC07_HonestSet` ((b) with 10 seeds) |
| AC-08 (a) | `TestINV_AC08_AgreementBeforeLiveness` |
| AC-08 (b) | `TestINV_AC08_OrderOfNames` |
| AC-08 (c) | `TestINV_AC08_EquivocationBeforeLiveness` |
| AC-09 (a) | `TestINV_AC09a_Seed1328081` |
| AC-09 (b) | `TestINV_AC09b_SyncCommitIsChecked` |
| AC-09 (c) | AC-03 (xi) |
| AC-10 | `TestWS_AC10_CrashFreeDigestsEqualBase` (passes in `CAND-test-race`); `CAND-golden-diff` exit 0; sim-full: 267317 events at base and at candidate |
| AC-11 | durations below |
| AC-12 | `mutants.md` (19 of 19 killed on K = a848662, patch and log for each mutant) |

## AC-06 (a) table
The 50 rows (status and reason, T0, R0, B0, B1, end - T0, largest gap / bound, checked set) are in `proven/tasks/invariants/evidence/CAND-ac06a-table.log` (lines starting with `ROW`). All 50 rows pass. Summary of the statuses: `happy` (T0 0), `partition`, `lockprops`: `short` (runs of less than 1.5 s after T0, B0 = B1 = 33.32 s, R0 = 0 in the golden rows); `loss` and `allfaults-nocrash`: `not applicable (loss)`.

## Full-mode ratio (repair commit 2687226)
Test `TestINV_FullModeRatio` (`oracle_run_test.go`) runs the 1000 `happy` seeds of full mode (base 1, target 10, no faults) and logs the largest gap / bound and the status counts. It is skipped unless the flag `-inv.fullratio` is set. Recorded run `CAND-fullmode-ratio` (`go test -count=1 -v -run TestINV_FullModeRatio ./internal/sim/ -args -inv.fullratio`, log `evidence/CAND-fullmode-ratio.log`): largest gap / bound 0.00185 (seed 620); status `short` for all 1000 seeds (each run is shorter than B0). `cmd/sim` does not print the counts (C8).

## Existing tests that accept `liveness` (C-04, RISK-37)
Each test calls `logLiveness` (`oracle_run_test.go`) after its run: a log line only, no assertion changed. The line names the part of R-06: (a) target not reached (the stop detail "heights ... after N events"), or (b) time bound (detail "... exceeds the bound"). Recorded run `CAND-liveness-attribution` (`go test -race -count=1 -v -run 'TestAC13|TestAC14|TestAC15|TestAC04b|TestAC05_TimeLimit$|TestAC07_CrashRestart|TestAC08_CrashDigest|TestCC_AC07|TestMP_AC1|TestEV_AC10|TestLP_AC05|TestRT_AC0' ./internal/sim/...`, exit 0, log `evidence/CAND-liveness-attribution.log`, lines `LIVENESS`). 63 runs ended with `liveness`: 63 by part (a), 0 by part (b).

| Test | Seeds / config | Runs with `liveness` | Part | Detail (all seeds alike) |
|---|---|---|---|---|
| TestAC13_OneSilentValidatorKeepsProgress | 10 `fixedSeeds`, node 3 crashed at 0, limit 10 s | 10 | (a) | heights [19 19 19 0] |
| TestAC15b_PartitionGivesNoCommitAndNilPrevotes | 10 `fixedSeeds`, partition to GST 5 s, limit 5 s | 10 | (a) | heights [0 0 0 0] after 119 events |
| TestAC05_TimeLimit | 10 `fixedSeeds`, PreLoss 1, limit 500 ms | 10 | (a) | heights [0 0 0 0] after 0 events |
| TestAC07_CrashRestart (no-restart run) | 10 `fixedSeeds`, node 2 crashed, no restart | 10 | (a) | heights [18 18 1 18] |
| TestRT_AC05_EventualDeliveryAfterGST (retransmission off) | 10 `fixedSeeds` | 10 | (a) | heights [0 0 0 0] after 7 events |
| TestRT_AC06_ProgressAfterPartitionHeal (retransmission off) | 10 `fixedSeeds` | 10 | (a) | heights [0 0 0 0] after 12 events |
| TestAC14c_SilentValidatorAndALaggingNode | node 3 silent | 1 | (a) | heights [43 43 43 0] |
| TestAC14d_R203StallEndsByASecondAttempt | node 3 silent, request drop | 1 | (a) | heights [39 39 39 0] |
| TestAC14i_SilentFirstSyncPeer | node 3 silent | 1 | (a) | heights [55 55 55 0] |
| TestAC15a (`faultsAC15a`), TestLP_AC05 (all seeds), TestEV_AC10 (both tests), TestAC04b, TestAC08_CrashDigest, TestCC_AC07_FaultRunsStoreVerifiableChains, TestMP_AC10 | their seeds | 0 | none | each run passed or ended in a way that is not `liveness`; the tests accept `liveness`, but none of these runs ended with it |

No run fails by part (b), so no finding for RISK-37. Exception (review round 2, INV-R2-01, open minor): `TestWS_AC09_NoEquivocationAcrossRestarts` (`ws_test.go:234`) accepts each failure name except `node-alive`, `agreement`, `usage` and `internal`, and has no `logLiveness` call; its runs have PostLoss 0.05, so the bound status is `not applicable (loss)` and no bound failure can hide there. The other tests that accept `liveness` have a `logLiveness` call; the attribution run selects them by name, and the table lists each run that ended with `liveness`. The golden rows (`TestINV_AC06a_GoldenRows`) pass.

## Tests that turn off the time bound (C-04)
None. The unused test option `noTimeBound` (status `off (test)`) was removed in the repair commit; no test needs it.

## Honest-set field
`Config.NonHonest []int`; `Result.Checks` gives the counts of A-08.

## AC-11 durations (`runs.jsonl`)
| Check | Base | Candidate |
|---|---|---|
| `go test -race -count=1 ./internal/sim/...` | 164.4 s | 188.7 s (+24.3 s; limit +90 s) at ca7ea65 with the A-07 reduced counts (not permitted: the addition is below 90 s) |
| same, at the repair commit 2687226 with the contract counts (AC-02 (f), AC-05 (g) 10 seeds; AC-06 (c)-(d) 3; AC-06 (e) 10; AC-07 (b) 10) | 164.4 s | working run during the repair: 188.1 s (+23.7 s). This working figure was not the recorded one: the recorded run `CAND-test-race` on that code gave +74.1 s (limit +90 s). No A-07 reduction is used. |
| same, base 970c7b0 in a clean worktree `bin/inv-base3`, recorded `BASE-sim-test-race` (INV-R1-04) | 177.5 s (`sim` package 176.3 s, `runner` 8.0 s) | measured at K, no recorded ID (the coordinator records the candidate): 324.7 s (`sim` 324.7 s, `runner` 7.8 s) in the run that followed the base run at once, then 217.7 s (`sim` 217.7 s, `runner` 15.2 s) in a repeat; one run at K during the repair (same command with `cmd/sim`) gave `sim` 181.7 s. The three values differ by a factor of 1.8 on the same code (the `runner` package also changed from 7.8 s to 15.2 s), so the host load changes the times. Against the recorded base 177.5 s: +147 s, +40 s and +4 s. Only the first exceeds the limit of +90 s; the coordinator must record the candidate on a quiet host before the AC-11 verdict. |
| same, recorded pair on a quiet host at the candidate a848662 (coordinator, INV-R2-02): `BASE-sim-test-race` (worktree `bin/inv-base3` at 970c7b0) then `CAND-sim-test-race` at once | 189.7 s (`sim` 189.2 s) | 203.2 s (`sim` 202.2 s): +13.6 s, limit +90 s. All recorded base runs: 164.4, 177.5, 189.7 s; all recorded candidate runs of this code: 197.6 to 203.2 s; addition +13 s to +39 s. AC-11 verdict: pass. The unrecorded 324.7 s run was host load (the `runner` package also doubled). |
| `go test -race ./...` | 162.9 s | 196.2 s (ca7ea65); 202.7 s (`CAND-test-race`, a848662) |
| quick mode (`TestQuickMode`, race) | 2.9 s | 3.1 s |
| `make sim-full` (1000 seeds) | 1.96 s | 2.18 s |

## Repair of review round 1 (commit K = a848662)
- INV-R1-06: `oracle_test.go` signs the changed certificates (AC-02 alternative chains from height `at` on, AC-03 (v), (viii)) in round 1; the honest chain uses round 0. `wantOnly` asserts that all other verdict slots are empty; it is used for AC-02 (a)-(d), AC-03 (i)-(x), (xi), (xiii) and AC-04 (b)-(f).
- INV-R1-10: `liveness` ignores a crash with `At` after the end of the run, and a restart after the end (the node is then down at the end). `TestINV_AC06f_RestartMovesT0` has a second crash of node 2 at 50 s (the run ends before it) and asserts T0 = 10 s and the checked set [0 1 2 3].
- INV-R1-11: `NodeChecks.SyncIntegr` counts the sync commits that Integrity checks; AC-09 (b) asserts `SyncIntegr == SyncCommits >= 1`.
- INV-R1-08: `newNode` (sim.go) sets `RetransmitPeriod`, `SyncDelay` and `SyncRequestTimeout` from the sim constants P, S, Q of the bound (the values equal the node defaults, so no run changes; `internal/node` unchanged).
- INV-R1-05: the restart run of `TestAC07_CrashRestart` calls `logLiveness`.

## AC-06 (e) and (i), recorded runs (INV-R1-02, INV-R1-03)
- AC-06 (e): `CAND-ac06e` (`go test -count=1 -v -run TestINV_AC06e_RoundsAboveZeroAtT0 ./internal/sim/`, exit 0, log `evidence/CAND-ac06e.log`, on K). R0 >= 1 for 9 of 10 seeds: seeds 1, 2, 3, 4, 5, 6, 7, 42 and 1099511627776 give R0 = 1 and B0 = 39.32 s; seed 1000 gives R0 = 0 and B0 = 33.32 s. All ten runs have status `short`.
- AC-06 (i): `CAND-ac06i` (`go test -count=1 -v -run TestINV_AC06i_R203StallWithNode3NotHonest ./internal/sim/`, exit 0, log `evidence/CAND-ac06i.log`, on K). Status `short`, largest gap / bound 0.2705. The setup has a time limit of 30 s, below B0, so the run is `short`: the check covers only R-06 (a) (nodes 0, 1 and 2 reach the target after the stall), and does not cover the time bound (b) of this scenario.

## Base calibration of AC-06 (b), third configuration (INV-R1-07)
`BASE-ac06b-third` (baseline, `proven-check` accepted the worktree `bin/inv-base2` at 970c7b0 with one extra temporary test file; the file is not committed, a copy is `evidence-notes/base-ac06b-third_test.go.txt`; log `evidence/BASE-ac06b-third.log`): configuration `Faults{HasGST, GST 3 s, Delta 20 ms, PreLoss 1, PostLoss 0.1, TimeLimit 30 s}`, target 5, 10 `fixedSeeds`: retransmission off gives `liveness` for 10 of 10 seeds; retransmission on gives pass for 10 of 10 seeds.

## Calibrated values
- AC-06 (b) third configuration: `Faults{HasGST, GST 3 s, Delta 20 ms, PreLoss 1, PostLoss 0.1, TimeLimit 30 s}`, target 5. With retransmission off: `liveness` for each of the 10 `fixedSeeds`; with it on: pass for each; both at the candidate (test) and at the base 970c7b0 (`BASE-ac06b-third`, temporary test in the detached worktree `bin/inv-base2`, 10 of 10 each). Other probes (candidate): PreLoss 1/0.5 with target 10 also 10 of 10; PreLoss 0.3, GST 2 s, target 20 gave 9 of 10 (not used).
- AC-06 (e): `lpSimFaults()` with PreLoss 0 and `Delay.Max` 3000 ms, GST 8 s, PostLoss 0, target 20: R0 >= 1 for 9 of 10 seeds (`CAND-ac06e`: seed 1000 gives 0); the test uses the 10 seeds and asserts R0 >= 1 for at least 1. With `Delay.Max` 1500 ms only seed 2 of 10 gave R0 = 1 (not used).
- AC-06 (f): target 400 (end at 14.1 s, T0 = 10 s).
- AC-06 (c), (d): window 2 B1 = 66.64 s and 0.25 B1; B1 = 33.32 s (default delay).

## Notes
- Cost control: the oracle memoizes `VerifyCommit` results (the nodes commit the same certificates) and verifies a signature of a message only when a key has two different sign bytes (`Checks.Messages` counts the distinct signed messages of honest validators, not verified signatures). The collector decodes a retransmitted frame one time.
- The oracle executes no A-05 argument error: no golden row, fixed seed, seed 1328081 or full-mode seed fails an oracle. No product-code defect was found.
- The temporary worktrees `bin/inv-base` (c061952) and `bin/inv-mut` (ca7ea65) are in `bin/` and are not committed; the driver does not permit their removal.
