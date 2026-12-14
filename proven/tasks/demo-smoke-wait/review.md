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

## Round 1 (code review)
Type: integrated implementation (last review of the integrated candidate, factory mode)
Reviewer/profile and confirmed model: new `proven:reviewer` (Opus), independent of the author; read-only tools; model: pending (driver)
Contract revision and source identity: `goal.md` revision 2 (mandate r11, issue rule); Q-170, RISK-46, demo goal r3
Baseline / candidate identity: base 8d6cbeb; candidate 883df33 (tree 6d7466ab…); records on HEAD 519d388 (commits after 883df33 change only `proven/`; coordinator checked `git diff --stat 883df33 HEAD -- . ':!proven'` empty before and after the review)
Scope and inspected evidence: plugin references; `goal.md` r2, `review.md`, `state.md`, `runs.jsonl`, `evidence/review-package.md`; code `e2e/demo_test.go` (whole), `e2e/e2e_test.go:120-250`, `cmd/byznode/main.go`, `Makefile`; logs AC01..AC07, REG.static, REG.demo-smoke, REG.compose-smoke, REG.test-race; scratch diffs ac01..ac04; `evidence/expect-main.go.txt`; `evidence/time-guard.md`
Verdict: PASS (0 blocker, 0 major, 1 minor, 3 notes)
Long checks pending: none (factory mode: all nine regression steps ran in the foreground before the review, exit 0 each)
Architecture changes conformance: `none` is correct; one check in one `_test.go` file under the build tag `e2e`; no component, store, dependency, boundary, guarantee or ADR change
Domain changes conformance: `none` is correct; a test oracle changes, not a business rule; `cmd/byznode` is not in the diff
Security and test adequacy: security N/A confirmed (test code under `//go:build e2e`, T-27 stays; reads only its own `t.TempDir()` log). `make check`, `make vuln`, `make secrets` exit 0; no rule disabled. Oracles not vacuous: AC-02 fails on the base, AC-01 passes on the candidate with the same setup; AC-03 and AC-04 fail at `demo_test.go:226` with `timeout (30s)`; the checker cannot pass when the test did not run
Minimality assessment: minimal; one 6-line `waitFor` closure with the current helper and one comment line; no new helper, dependency, flag or refactor

| Finding ID | Severity | Criterion / invariant | Location and evidence | Counterexample / reproduction and impact | Smallest remedy / uncertainty | Disposition / verification |
|---|---|---|---|---|---|---|
| DSW-R1-01 | minor | R-01, AC-01 oracle, A-02 rationale | `e2e/demo_test.go:174-184`: `startDemoCluster` sleeps on the test goroutine and returns after all 4 processes started; `goal.md` lines 32, 87, 114 say that the start delay of validator 3 can still run when the check starts | In AC-01 the 18 s delay passes before any wait, so the wait covers only the process start of `byznode` (the true RISK-46 race, shown by AC-02 on the base). No run showed the wait pass when the line comes seconds after the wait starts. The contract conclusion stays conservative (remaining delay 0 s, not ≤ 3 s) | Correct the three sentences in a next contract revision; optional scratch check with a late asynchronous start of validator 3. Uncertainty low | closed (evidence): added check AC01b on candidate 883df33 (`evidence/AC01b.log`, `evidence/ac01b-scratch.diff`, commit 7115acc): validators 0..2 start at once, validator 3 starts in a goroutine 8 s later; log order: wait begins (line 6), `start node 3 after 8s (late, async)` (line 7), wait ends (line 8); detection 22.5 s after `t0`; `--- PASS: TestDemoSmoke`; exit 0. The wording error of `goal.md` r2 (lines 32, 87, 114) stays as a known item of the contract: the AC text and the oracle do not change, and the conclusion stays correct. No new contract revision in this task |
| DSW-R1-02 | note | R-02, A-01, failure path | `demo_test.go:226-231`: no `c.crashed()` call in the new condition (delegated choice, `goal.md` line 105) | If `byznode` exits before its start line, the test waits 30 s and fails with the R-02 message and the log tail (which shows the exit cause), not at once with "node 3 exited". The test still fails; C-01 holds | none necessary | accepted (delegated choice; R-02 message in all failure cases) |
| DSW-R1-03 | note | AC-03 oracle, evidence quality | `expect-main.go.txt:94-117`, `AC03.log`: the forbid string alone cannot show "not later"; `-minsec` measures to the end of the test; raw `-json` events not kept; the first AC03 run (wrong log-tail marker of the checker) was replaced under the same ID (`runs.jsonl` line 5) | AC-03 stays shown: no subtest `=== RUN` line, failure at line 226 with `timeout (30s)`, the code has `30*time.Second`, the tail has `"node":3` lines. The marker change repaired the checker, not the AC | keep raw `-json` output next to the checker output in future tasks | accepted |
| DSW-R1-04 | note | AC-08 evidence | `REG.test-race.log`: 18 cached results (3 s) | The Go test cache keys on the inputs; `go test -race ./...` does not build the `e2e`-tagged file; a cached pass on the same inputs is valid | none | accepted |

Residual risks and unverified checks: the reviewer could not run Git (identities from the clerk package, matched by blob IDs and line-number fingerprints in the logs). RISK-46 keeps one exposure outside this task: `TestDemo_AC01_MakeDemo` (`e2e/demomake_test.go:174`), already in the risk register. No new `RISK-` ID.
