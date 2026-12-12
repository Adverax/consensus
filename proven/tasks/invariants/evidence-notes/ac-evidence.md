# Evidence notes: invariants (candidate code ca7ea65, base 970c7b0)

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
| AC-06 (c), (d) | `TestINV_AC06_TimeBound` (1 seed, A-07) |
| AC-06 (e) | `TestINV_AC06e_RoundsAboveZeroAtT0` (5 seeds, A-07) |
| AC-06 (f) | `TestINV_AC06f_RestartMovesT0` |
| AC-06 (g) | `TestINV_AC06g_ShortRuns` |
| AC-06 (h) | `TestINV_AC06h_NodeDownFromStart` |
| AC-06 (i) | `TestINV_AC06i_R203StallWithNode3NotHonest`; `TestAC14d_R203StallEndsByASecondAttempt` keeps `liveness` |
| AC-06 (j) | `TestINV_AC06_OpenGap` |
| AC-07 | `TestINV_AC07_HonestSet` ((b) with 5 seeds, A-07) |
| AC-08 (a) | `TestINV_AC08_AgreementBeforeLiveness` |
| AC-08 (b) | `TestINV_AC08_OrderOfNames` |
| AC-08 (c) | `TestINV_AC08_EquivocationBeforeLiveness` |
| AC-09 (a) | `TestINV_AC09a_Seed1328081` |
| AC-09 (b) | `TestINV_AC09b_SyncCommitIsChecked` |
| AC-09 (c) | AC-03 (xi) |
| AC-10 | `TestWS_AC10_CrashFreeDigestsEqualBase` (passes in `CAND-test-race`); `CAND-golden-diff` exit 0; sim-full: 267317 events at base and at candidate |
| AC-11 | durations below |
| AC-12 | `mutants.md` (19 of 19 killed) |

## AC-06 (a) table
The 50 rows (status and reason, T0, R0, B0, B1, end - T0, largest gap / bound, checked set) are in `proven/tasks/invariants/evidence/CAND-ac06a-table.log` (lines starting with `ROW`). All 50 rows pass. Summary of the statuses: `happy` (T0 0), `partition`, `lockprops`: `short` (runs of less than 1.5 s after T0, B0 = B1 = 33.32 s, R0 = 0 in the golden rows); `loss` and `allfaults-nocrash`: `not applicable (loss)`.

## Full-mode ratio
From a temporary test (not committed) over the 1000 `happy` seeds of full mode (base 1, target 10): largest gap / bound 0.00185 (seed 620); status `short` for all 1000 seeds. `cmd/sim` does not print the counts (C8), so the committed code does not report it; the ratio is a temporary measurement.

## Existing tests that accept `liveness` (C-04, RISK-37)
All pass with the oracles on, unchanged: TestAC15a (`faultsAC15a`), TestLP_AC05 (`lockprops_sim_test.go`), TestEV_AC10 (`evidence_test.go`), TestAC13, TestAC15b, `faults_test.go` (:203, :431, :575, :603), `chaincommit_test.go:132`, `mempool_test.go:93`, `TestAC14c`, `TestAC14d`, `TestAC14i`, `retransmit_test.go` (non-vacuity). The part of R-06 that failed was not attributed run by run. Limit of this note: a test that accepts `liveness` also accepts a time-bound failure. In the golden rows no time-bound failure occurs (largest ratio above: all rows within bound). The tests with the silent node 3 (AC13, AC14c, AC14d) fail by part (a) (node 3 does not reach the target).

## Tests that turn off the time bound (C-04)
None. The test option `noTimeBound` (status `off (test)`) exists in `Config` but no test uses it.

## Honest-set field
`Config.NonHonest []int`; `Result.Checks` gives the counts of A-08.

## AC-11 durations (`runs.jsonl`)
| Check | Base | Candidate |
|---|---|---|
| `go test -race -count=1 ./internal/sim/...` | 164.4 s | 188.7 s (+24.3 s; limit +90 s) |
| `go test -race ./...` | 162.9 s | 196.2 s |
| quick mode (`TestQuickMode`, race) | 2.9 s | 3.1 s |
| `make sim-full` (1000 seeds) | 1.96 s | 2.18 s |

## Calibrated values
- AC-06 (b) third configuration: `Faults{HasGST, GST 3 s, Delta 20 ms, PreLoss 1, PostLoss 0.1, TimeLimit 30 s}`, target 5. With retransmission off: `liveness` for each of the 10 `fixedSeeds`; with it on: pass for each; both at the candidate (test) and at the base c061952 (temporary test in a detached worktree, 10 of 10 each). Other probes (candidate): PreLoss 1/0.5 with target 10 also 10 of 10; PreLoss 0.3, GST 2 s, target 20 gave 9 of 10 (not used).
- AC-06 (e): `lpSimFaults()` with PreLoss 0 and `Delay.Max` 3000 ms, GST 8 s, PostLoss 0, target 20: R0 >= 1 for 9 of 10 seeds in a probe (seed 1099511627776 gives 0); the test uses 5 seeds (all 5 give R0 = 1). With `Delay.Max` 1500 ms only seed 2 of 10 gave R0 = 1 (not used).
- AC-06 (f): target 400 (end at 14.1 s, T0 = 10 s).
- AC-06 (c), (d): window 2 B1 = 66.64 s and 0.25 B1; B1 = 33.32 s (default delay).

## Notes
- Cost control: the oracle memoizes `VerifyCommit` results (the nodes commit the same certificates) and verifies a signature of a message only when a key has two different sign bytes (`Checks.Messages` counts the distinct signed messages of honest validators, not verified signatures). The collector decodes a retransmitted frame one time.
- The oracle executes no A-05 argument error: no golden row, fixed seed, seed 1328081 or full-mode seed fails an oracle. No product-code defect was found.
- The temporary worktrees `bin/inv-base` (c061952) and `bin/inv-mut` (ca7ea65) are in `bin/` and are not committed; the driver does not permit their removal.
