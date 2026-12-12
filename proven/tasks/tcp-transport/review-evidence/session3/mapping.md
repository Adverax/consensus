# AC to test mapping

Source: `grep -n` for AC IDs and TT-R/TT-S/TT-C IDs in `internal/transport/tt_test.go` and `internal/types/tt_frame_test.go` at the candidate (HEAD code equals `f28541a`). The comment line is the line that cites the ID; the function line is the `func` line. Existing tests that the goal names for AC-05 and AC-07 are listed from the goal text; their lines come from `grep` of `func`.

| AC | Test function | func line | Citing comment line |
|---|---|---|---|
| AC-01 (a), (b) | `TestTT_AC01_LargestFrames` | `internal/transport/tt_test.go:309` | 307 ("AC-01 (a), (b)"); line 340 cites "contract review TT-C-10" |
| AC-01 (c) | `TestTT_AC01_OversizeHeaderClosesConnection` | `internal/transport/tt_test.go:364` | 362 |
| AC-01 (d) | `TestTT_AC01_ReadFrameBound` | `internal/types/tt_frame_test.go:33` | 31 |
| AC-02 (a), (b) | `TestTT_AC02_InboundLimitBeforeHello` | `internal/transport/tt_test.go:381` | 379 |
| AC-02 (c) | `TestTT_AC02_InboundLimitAfterHello` | `internal/transport/tt_test.go:424` | 423 |
| AC-03 | `TestTT_AC03_ReceivedBytesBound` | `internal/transport/tt_test.go:455` | 453 |
| AC-04 | `TestTT_AC04_Reply` | `internal/transport/tt_test.go:527` | 525 |
| AC-05 | existing `TestHelloMismatch`, `TestFirstFrameMustBeHello`, `TestFirstFrameLengthBound` | `internal/transport/transport_test.go:93`, `:115`, `:133` | no citation in the two new files |
| AC-06 | `TestTT_AC06_Reconnect` | `internal/transport/tt_test.go:620` | 618 |
| AC-07 | existing `TestInProcessCluster` (`internal/runtime/runtime_test.go:265`), `TestStartBarrier` (`internal/runtime/runtime_test.go:354`), `TestDemoSmoke` (`e2e/e2e_test.go:234`), `TestWS_AC13a_NoDataFlag` (`e2e/restart_test.go:49`), `TestWS_AC13b_KillRestart` (`e2e/restart_test.go:122`); `make compose-smoke` | as listed | no citation in the two new files |
| AC-08 | mutant runs T1..T15 (with T10a, T10b); evidence `proven/tasks/tcp-transport/evidence/AC08-mutants.md` | n/a | no citation in the two new files |
| AC-09 | regression steps and comparisons in `evidence.json` (ids `REG.*`, `AC09-*`) | n/a | no citation in the two new files |

## Tests with TT-R / TT-S IDs

| ID cited | Test function | func line | Citing comment line | Requirements the comment names |
|---|---|---|---|---|
| TT-R1-01 | `TestTT_R1_01_FullFrameDeliveredAfterConnectionFails` | `internal/transport/tt_test.go:663` | 658 | R-03, R-04 (f) |
| TT-R1-02 | `TestTT_S1_03_OversizeHeaderAllocatesNothing` (shared comment "TT-S1-03, TT-R1-02") | `internal/transport/tt_test.go:772` | 770 | R-01, T-08 |
| TT-R2 | `TestTT_R2_RedialWithFullInbox` | `internal/transport/tt_test.go:857` | 853 | R-03 |
| TT-S1-01 | `TestTT_S1_01_StalledBodyReleasesBudget` | `internal/transport/tt_test.go:732` | 727 | RAT-115, R-03 |
| TT-S1-03 | `TestTT_S1_03_OversizeHeaderAllocatesNothing` | `internal/transport/tt_test.go:772` | 770 | R-01, T-08 |
| TT-S1-03b | `TestTT_S1_03b_NoAllocationWhileWaitingForBudget` | `internal/transport/tt_test.go:817` | 812 | R-01, T-08 |
| TT-C-10 | cited in `TestTT_AC01_LargestFrames` | `internal/transport/tt_test.go:309` | 340 | contract review lengths of A-01 |

## Facts

- The two new test files hold 13 `Test` functions (12 in `tt_test.go`, 1 in `tt_frame_test.go`). No `Fuzz` or `Benchmark` function in them.
- No new test file cites an ID of TT-S1-02. The clerk did not search other files for it.
- `T-29` impostor behavior (goal AC-04): the citing test is `TestTT_AC04_Reply`. The test file has no comment that names `T-29` or `T-23` in the grep output (the grep pattern did not include them).
