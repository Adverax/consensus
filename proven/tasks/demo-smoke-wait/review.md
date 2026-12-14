# Review: demo-smoke-wait

## Contract review round 1

Subject: `proven/tasks/demo-smoke-wait/goal.md` revision 1 (draft), base `main` 8d6cbeb.
Reviewer: new `proven:reviewer` (Opus), independent of the coordinator; read-only tools. Factory issue session, 2026-12-14.
Method: trace check of input contract §5.4 item 5 — each R and AC against its cited clause (F-15, S-02, NFR-07, UI-01; Q-170 and OQ-107; RISK-46; demo goal r3), each assumption against item 4, the scope against item 3; baseline facts against the code (`e2e/demo_test.go`, `e2e/e2e_test.go`, `e2e/demomake_test.go`, `e2e/compose_test.go`, `cmd/byznode/main.go`, `Makefile`).
Limit: the reviewer could not run Git; it accepted the base commit from the session.

Verdict: PASS (0 blocker, 0 major, 5 minor, 3 notes).

Trace result: R-01, R-02 and C-01..C-04 follow from Q-170; R-01 and R-02 cite approved profile items (item 2); no added requirement, scope or constraint (item 3); nothing that Q-170 requires is missing; A-01 and A-02 obey item 4 (alternatives, reason, easy to change back, no reserved item); no other silent assumption. Interface contracts N/A, Architecture changes `none`, Domain changes `none` and Security N/A are correct.

| ID | Severity | Location | Finding | Disposition (r2) |
|---|---|---|---|---|
| DSW-C1-01 | minor | §Baseline, `t0` | `t0` is set at `e2e/demo_test.go:199`, not line 208. | fixed: line 199 |
| DSW-C1-02 | minor | §Scope and non-goals, `TestDemo_AC01_MakeDemo` | The read at `demomake_test.go:174` does not come after the client step (line 198); it comes after the non-empty-logs wait (line 109) and the honest height wait (line 126). | fixed: reason corrected (also: `byznode` writes no line before `byzantine_start` on a normal start); residual exposure added to RISK-46 |
| DSW-C1-03 | minor | AC-03 timing oracle | `go test -v` has no per-line time stamps; `timeout (30s)` shows only the limit; with "or" the window cannot be falsified. | fixed: `-json` events (time from the last `start node` event to the failure ≥ 30 s), the `timeout (30s)` text and a code read of the limit and place |
| DSW-C1-04 | minor | AC-03 message | "names the expected behavior" is ambiguous when the mutant changes only the condition. | fixed: the message names `double-vote` (the C-01 value) |
| DSW-C1-05 | minor | AC-01, AC-02 | Honest delays not set; 8 s may not reproduce the failure on the base. | fixed: order 0, 1, 2, 3; honest delays 0; validator 3 delay 18 s (< 30 s); the height-1 proposer is honest (validator 0) |
| DSW-C1-06 | note | §Baseline, demo r3 | Demo r3 AC-02 does not list the start-line check; it comes from the interface item, A-02 (UI-01) and the code. | fixed: stated in §Baseline |
| DSW-C1-07 | note | C-02 and demo C-08 | The new wait adds 30 s to the worst case of the 35 min guard of `make demo-smoke`. | fixed: §Baseline note and a §Verification record item |
| DSW-C1-08 | note | C-03, AC-06 against R-01 | No conflict: `byzantine_start` (`main.go:130`) comes before `rt.Run` (line 134), so no detection can occur before the line; the wait uses only that time plus at most 100 ms. | accepted: stated in §Baseline |

Result: r2 = r1 plus these minor remedies and notes. No requirement, constraint, assumption or scope changes, so no second round is necessary (same practice as spec-map-tla-fix r3 and design-doc). The contract is `ready` under mandate r11 and the issue rule.
