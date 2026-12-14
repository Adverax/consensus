# Task: demo smoke test waits for the Byzantine start line

Task ID: demo-smoke-wait
Contract revision: 2
Status: ready
Approval: mandate r11, issue rule, contract review round 1 PASS on r1 (`proven/tasks/demo-smoke-wait/review.md` §Contract review round 1; r2 = r1 plus the round 1 minor remedies and notes only). The owner approved the mandate, not this contract.
Project profile: `proven/project.md` revision 11 at commit 8d6cbeb (r11 with the in-place edits RAT-201, RAT-206, RAT-207, RAT-208, RAT-221, all ratified, and RAT-225, pending: task row 25 and the M7 row name this task)
Features / scenarios / NFRs / screens: repair of a current feature, no new feature: F-15 (demo; "logs show detection and progress"), S-02, NFR-07 (the demo logs show the Byzantine validator), UI-01 (validator log output, key state "detection of a Byzantine validator"); test strategy row "Process end-to-end" and the smoke set (`make demo-smoke`). Owner answer that sets the scope: Q-170 (OQ-107, option 1).
Approved prototypes for UI changes: N/A (no graphical user interface, Q-023)
Baseline waiver: none
Frozen contract change: none (C-02)

## Desired outcome and rationale
`TestDemoSmoke` (`make demo-smoke`) does not fail only because the Byzantine validator (validator 3) started last and did not write its start line yet. The test waits up to 30 s for the same start line, as it already waits for the other log lines. If the line does not come, the test fails, as now.

Value: a smoke run, a factory merge smoke or the v1.0.0 release run does not fail without a defect of the product (RISK-46; owner Q-170: "a small repair task `demo-smoke-wait` (test only: wait up to 30 s for the start line of validator 3, the check stays as strict) before the release run repeats").

No behavior of the node, `byznode`, the CLI, the HTTP API, the simulator or the demo changes.

## Baseline and sources
- Code at `main` 8d6cbeb.
- `e2e/demo_test.go` (build tag `e2e`):
  - `startDemoCluster` (lines 174–183) starts the 4 processes in a random order (`rng.Perm`), with a random delay of 0–3 s before each start; validator 3 runs `byznode`.
  - `TestDemoSmoke` waits (`waitFor`) until each honest height is ≥ 1 (line 193), then for the height-1 `decided` line of each honest node (line 203), then reads `/status` of each honest node (empty-state hash, AC-02 (e) of the demo task).
  - Lines 225–227: one read, without a wait, of the validator 3 log: `hasEvent(c.procs[nodes-1].log, "byzantine_start", "behavior", "double-vote")`; if false, `t.Errorf("validator 3 log has no byzantine_start line with behavior double-vote\n%s", logTail(...))`.
  - Then the AC-02 (a) detection wait: `waitFor(t, 60*time.Second-time.Since(t0), ...)`, with `t0` set after the honest height ≥ 1 (line 199).
  - The demo task AC-02 row (`proven/tasks/demo/goal.md` r3) does not list this start-line check. The check comes from the demo interface item and A-02 (UI-01) and from the implementation. Q-170 sets the scope of this task.
- `byznode` writes `byzantine_start` (line 130) before `rt.Run` (line 134), so it cannot send a vote, and no detection can occur, before the line exists. A wait for the line uses only time in which the AC-02 (a) detection cannot occur, plus at most one poll period of `waitFor` (100 ms). The detection bound from `t0` does not become stricter in effect.
- Time guard: `make demo-smoke` has `-timeout 35m` (`Makefile` line 153); demo C-08 requires that the guard is at least the sum of the worst-case bounds of its tests. The wait adds at most 30 s to the worst case of `TestDemoSmoke`; the recorded passing runs of the whole target took 156–161 s (spec-map-tla-fix regression runs). The delivery records the sum again (§Verification).
- `cmd/byznode/main.go` line 130 writes `event=byzantine_start`, `behavior="double-vote"` after its P2P and HTTP listeners open and the runtime is made, before `rt.Run`.
- Cause of the random failure (RISK-46, `proven/tasks/spec-map-tla-fix/state.md` §Work and evidence; Q-163): 3 honest validators are a quorum (2f+1 = 3), so they can decide height 1 before validator 3 starts. Then line 225 reads the log before the line exists. Seen 2 times in 2 trunk smoke runs (spec-map-tla-fix 5693c96; pre-push-maint b1c0bbe); each repeat passed.
- Why 30 s is sufficient: the honest height ≥ 1 needs all 3 honest processes, so when the check runs, the start delay of validator 3 has started, and it is ≤ 3 s; the process start and the listeners take less than 1 s in the recorded runs. The bound is the owner's number (Q-170).
- Demo task contract `proven/tasks/demo/goal.md` r3: interface item "one start log line names the Byzantine behavior (`event=byzantine_start`, attributes `node`, `behavior="double-vote"`), so that the log of validator 3 shows that it is the Byzantine validator (UI-01)" (A-02, RAT-171); AC-02 (the `TestDemoSmoke` composition).
- `e2e/e2e_test.go` `waitFor(t, limit, what, cond)`: polls `cond` each 100 ms; at the limit it calls `t.Fatalf("timeout (%v) waiting for %s: %s", ...)`.

## Scope and non-goals
In scope: the start-line check of validator 3 in `TestDemoSmoke` (`e2e/demo_test.go` lines 225–227).

Non-goals (must not change):
- Product code, `cmd/*`, `Makefile`, the demo, compose, the `byznode` log line and all frozen contracts.
- The other checks of `TestDemoSmoke` and their bounds, also the AC-02 (a) detection bound of 60 s from `t0`.
- The other e2e tests. `TestDemo_AC01_MakeDemo` (`e2e/demomake_test.go` line 174) also reads the `byzantine_start` line one time, without a wait. That read comes after the wait until each of the 4 logs is not empty (line 109) and the wait for the honest height ≥ 1 (line 126); `make demo` has no random start delay, and `byznode` writes no line before `byzantine_start` on a normal start (`cmd/byznode/main.go`: only `config_error` comes earlier, and it stops the process). No failure of it is recorded. It stays as it is (Q-170 names only the demo smoke test); its residual exposure is recorded in RISK-46. `TestComposeSmoke` already waits for the line (`e2e/compose_test.go` line 330).
- The random start order and delays of `startDemoCluster` (they are the scenario of the demo task AC-02).

## Requirements
| ID | Requirement | Source / priority |
|---|---|---|
| R-01 | In `TestDemoSmoke`, the check that the validator 3 log has a `byzantine_start` line with `behavior` `double-vote` waits for that line up to 30 s from the point where the check starts. It does not read the log only one time. | Q-170 (OQ-107 option 1); RISK-46 response; F-15, NFR-07, UI-01; must |
| R-02 | If the line is not in the validator 3 log within the 30 s, `TestDemoSmoke` fails. The failure message names validator 3, the `byzantine_start` event and the `double-vote` behavior, and shows the tail of the validator 3 log (as the current message). | Q-170 ("the check stays as strict"); NFR-07; must |

## Constraints and invariants
Project constraints apply by reference: PC-13 (stdlib only), the e2e build tag, the layering rules of `CLAUDE.md` (no change expected).
| ID | Constraint or invariant | Source |
|---|---|---|
| C-01 | The check stays as strict: the same log (validator 3), the same event `byzantine_start`, the same attribute and value `behavior` = `double-vote`. No other line, attribute or log satisfies it. The check is not removed, not skipped and not made optional. | Q-170 |
| C-02 | Test only: outside `proven/`, the task changes only `e2e/demo_test.go`. No product code, no other test file, no `Makefile` change; no frozen contract (C1, C2, C3, C4, C10) change. | Q-170 ("test only"); mandate (reserved: frozen contracts) |
| C-03 | The other checks of `TestDemoSmoke` do not change: their conditions, their bounds (also 60 s for the honest height ≥ 1, 60 s for each height-1 `decided` line, and the AC-02 (a) detection bound of 60 s from `t0`), the place of `t0` and their order. | Q-170; demo goal r3 AC-02..AC-05 |
| C-04 | The wait bound is 30 s. | Q-170 |

## Interface contracts
N/A. No boundary changes. The task reads the current `byznode` log line (demo goal r3 §Interface contracts, A-02) and changes no format, flag, API or command.

## Architecture changes
none — the task changes one check in one end-to-end test file. No component, data store, dependency, boundary or ADR changes (ADR-0001..ADR-0008 stay; the e2e tests stay under the build tag `e2e`).
- Added: none
- Changed: none
- Removed: none
- Not changed: `cmd/byznode`, the demo composition, `make demo-smoke`, the smoke set and the regression steps of the profile
- New operational obligations: none
- ADRs: none
- Overview: none

## Domain changes
none — the task changes a test, not a business rule or a lifecycle. The rule that the Byzantine validator logs its start line (demo/A-02, RAT-171) does not change.
- Added: none
- Changed: none
- Removed: none
- Not changed: the `byzantine_start` log line of `byznode`; detection of validator 3 (F-05, S-F2)
- Lifecycles: none

## Security
N/A. The change is in a `_test.go` file under the build tag `e2e`; it is not in a product binary (T-27 stays). No asset, trust boundary or untrusted input changes. The test reads only the log file that it made in its temporary folder.

## Acceptance criteria
| ID | R/C IDs | Setup and action | Expected observable result | Verification / oracle |
|---|---|---|---|---|
| AC-01 | R-01, C-04 | Scratch worktree of the candidate (not committed). Change only `startDemoCluster`: the start order is 0, 1, 2, 3; the delay of validators 0, 1 and 2 is 0; the delay of validator 3 is 18 s (less than the 30 s bound, so the wait has a real length). Run `go test -tags e2e -count=1 -v -run '^TestDemoSmoke$' ./e2e`. | Exit 0. The test log shows `start node 3 after 18s` as the last start line. | Integration (real processes). Oracle: R-01 — the late start that RISK-46 describes does not fail the test. Record the scratch diff and the output. |
| AC-02 | R-01 (regression oracle) | The same scratch change as AC-01, applied to the base 8d6cbeb (not committed). Same command. | Exit 1. The failure line says `validator 3 log has no byzantine_start line with behavior double-vote`. | Integration. Oracle: RISK-46 (the failure that the task repairs occurs on the base with the late start; height 1 has an honest proposer, validator 0, so the three honest nodes decide it without validator 3). Shows that AC-01 is a real check. Record the scratch diff and the output. |
| AC-03 | R-02, C-01, C-04 | Scratch worktree of the candidate (not committed). Change only the expected `behavior` value in the condition of the start-line check to a value that `byznode` does not write (for example `double-vote-x`). Run `go test -tags e2e -count=1 -json -run '^TestDemoSmoke$' ./e2e`. | Exit 1. The test fails at the start-line check, not later (no output of the AC-02 (a) detection wait comes before the failure). The failure output names validator 3, `byzantine_start` and `double-vote` (the C-01 value of the message), contains the tail of the validator 3 log, and has the text `timeout (30s)`. In the `-json` events, the time from the event of the last `start node` line to the failure event is ≥ 30 s. A code read confirms that the wait limit is `30*time.Second` and that the wait starts at the place of the old check. | Integration plus code read. Oracle: Q-170 "the check stays as strict"; R-02; C-04. Record the scratch diff and the output. |
| AC-04 | C-01 | Code read of the candidate diff by the reviewer, and a second scratch mutant (not committed): the check looks in the log of validator 0 in place of validator 3. Run the AC-01 command. | The diff keeps `byzantine_start`, `behavior`, `double-vote` and the validator 3 log in the check. The mutant run gives exit 1 at the start-line check. | Code review plus integration. Oracle: C-01. |
| AC-05 | C-02 | `git diff --name-only 8d6cbeb <candidate> -- . ':!proven'` | Only `e2e/demo_test.go`. | Automated (Git). Oracle: C-02. |
| AC-06 | C-03 | `git diff 8d6cbeb <candidate> -- e2e/demo_test.go`, read by the reviewer. | Only the lines of the start-line check (and a comment, if any) change. The lines of the other checks, their bounds and the place of `t0` are the same. | Code review. Oracle: C-03. |
| AC-07 | R-01, F-15, NFR-07 | Candidate, macOS host. `go test -tags e2e -count=3 -run '^TestDemoSmoke$' ./e2e` (3 runs with new random seeds). | Exit 0; 3 passes. Each run logs its start order. | Integration. Oracle: demo goal r3 AC-02..AC-05 (unchanged checks), F-15. |
| AC-08 | C-02, regression | Candidate. The full regression run of the profile (§Regression steps: static, vuln, secrets, test-race, test-linux, sim-full, fuzz, demo-smoke, compose-smoke), with `proven-check regress`. | Each step exit 0. `make check` includes `gofmt`, `go vet` and `staticcheck` with the tag `e2e`. | Automated. Oracle: profile §Verification. |

## Verification and regression obligations
- Environment: the owner's macOS host of the factory clone, Docker Desktop for test-linux and compose-smoke (profile §Verification; mandate run environment).
- AC-01..AC-04 use scratch worktrees under `bin/` (git-ignored) that are not committed; record each scratch diff and the raw output in `evidence/`. The driver denies the removal of worktrees: list them for the owner queue.
- The "Without CI" rule of the profile applies: the regression run of AC-08 also gives the govulncheck and the full e2e runs.
- Expected time: AC-01..AC-04 about 1–2 min each; AC-07 about 3–5 min; AC-08 about 25 min (recorded step times of the earlier tasks). Each check runs in the foreground (mandate practice line).
- Negative scenarios: AC-02, AC-03, AC-04.
- Time guard (demo C-08): record in `state.md` that the 35 min guard of `make demo-smoke` is still at least the sum of the worst-case bounds of its tests with the new 30 s wait.

## Delegated choices and preferences
- Delegated (Sonnet implementer or integrator, reversible): the form of the wait in the code (for example the current `waitFor` helper with a condition that returns the current message and log tail), the comment text, and if the condition also calls the crash check of the cluster as the other waits do.
- Preference: use the current `waitFor` helper, as the other waits of the test do (Q-170 "as the test already does for other lines").

## Risks, assumptions and open questions
Risks: RISK-46 (open; this task is its reduce response; the owner agreed the response in Q-170). RISK-11 (end-to-end timing; no change). No new risk.
Open questions: none. No decision parks the task.
| ID | Assumption | Alternatives and reason | Ratification |
|---|---|---|---|
| A-01 | When the 30 s end without the line, the test stops at once (`t.Fatalf`, as `waitFor` and the other waits of `TestDemoSmoke` do). The current check calls `t.Errorf` and continues. | Alternative: a wait that ends with `t.Errorf` and lets the later checks run. Reason: the test fails in the two cases (the same strictness, C-01); the current helper is the form that Q-170 names ("as the test already does for other lines"); easy to change back. | RAT-223 |
| A-02 | The 30 s count from the place of the current check (after the height-1 `decided` and the empty-state checks), not from the start of the validator 3 process. | Alternative: count from the process start (needs a time stamp of the start in the test). Reason: the place of the check does not change (C-03); at that place the remaining start delay of validator 3 is ≤ 3 s, so 30 s is sufficient; easy to change back. | RAT-224 |

## Stop and resource limits
The delivery policy and the mandate apply. If AC-02 does not fail on the base (the late start does not reproduce the failure), do not weaken AC-01: record the result and give the item to the reviewer; the task stays in progress until the oracle is shown, or becomes `blocked` with the reason.

## Change history
- r1 — draft (factory issue session, 2026-12-14), from owner answer Q-170 and RISK-46.
- r2 — contract review round 1 (PASS) remedies: `t0` line reference (DSW-C1-01); corrected reason for `TestDemo_AC01_MakeDemo`, residual in RISK-46 (DSW-C1-02); AC-03 oracle with `-json` event times, the `timeout (30s)` text and a code read (DSW-C1-03), message names `double-vote` (DSW-C1-04); AC-01 and AC-02 with fixed order, honest delays 0 and validator 3 delay 18 s (DSW-C1-05); baseline notes on the demo AC-02 row (DSW-C1-06), the 35 min guard (DSW-C1-07) and why the wait does not change the detection bound (DSW-C1-08). No requirement, constraint or assumption changes.
