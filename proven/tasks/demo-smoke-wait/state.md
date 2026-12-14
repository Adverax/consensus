# Task state: demo-smoke-wait

Status: done
Previous status: in-progress (factory delivery session)
Previous status: ready (factory issue session, contract r2)
Previous status: planned (plan; no contract; task made by owner answer Q-170)
Last updated: 2026-12-14 (factory delivery session, `/proven:deliver demo-smoke-wait --factory`)
Plugin version: 3.20.1
Mode: factory, mandate profile r11 (mandate Q-068, Q-069, Q-073; budget Q-081; fuzz times Q-083; checkpoints Q-088; Q-089; design doc Q-138; task Q-170)
Contract: `goal.md` revision 2, ready. Approval: mandate r11, issue rule, contract review round 1 PASS on r1 (`review.md`); r2 = minor remedies and notes only. Not an owner approval of the contract. Answers log Q-173 (coordinator).
Project profile revision / architecture baseline: r11 at commit 8d6cbeb (in-place edits RAT-201, RAT-206, RAT-207, RAT-208, RAT-221 ratified; RAT-225 pending) / accepted (Q-050..Q-053)
Normative input identities: owner answer Q-170 (OQ-107); RISK-46; demo goal r3 (interface item, A-02); contracts revision 22 (no change)
Base commit: 8d6cbeb (`main` at the start of the issue session)
Candidate: 883df33 (code commit on `factory/demo-smoke-wait`; only `e2e/demo_test.go` changes against 8d6cbeb; later commits change only `proven/`)
Integration checkout/branch: `~/factory/consensus`, branch `factory/demo-smoke-wait` from `main` 0ed2a56 (0ed2a56 = 8d6cbeb plus `proven/` records only: `git diff --stat 8d6cbeb 0ed2a56 -- . ':!proven'` is empty)
Machine record: `proven-check set --base 8d6cbeb --contract 2 --approval "mandate r11"`; exclusions: none (profile)
Protected pre-existing changes: `proven/factory/denials.md` and `proven/factory/sessions/*` (driver records; not task files; not staged by this task)
Linked risks: RISK-46 (open; this task is its reduce response, agreed by the owner Q-170)
Open owner items that do not block the task: OQ-111 (ratification RAT-223..RAT-225)

## Model confirmation
| Role | Expected | Actual/confirmed | Verification source |
|---|---|---|---|
| Coordinator (issue session) | Opus | claude-opus-5-5 (session model) | driver record in `proven/factory/sessions/` |
| `proven:reviewer` contract review round 1 | Opus | pending (driver) | same driver record |
| `proven:architect` (architecture overview migration content) | Opus | pending (driver) | same driver record |
| `proven:clerk` (domain register migration draft) | Sonnet | pending (driver) | same driver record |

Issue session result of the driver (`proven/factory/sessions/d183c019-cb2b-4103-88a2-777b64ea7081.json`): coordinator ok; `proven:clerk` claude-sonnet-5-5 ok; `proven:architect` claude-opus-5-5 ok; `proven:reviewer` claude-opus-5-5 ok; `modelsOk: true`. The rows above are confirmed by that record.

Delivery session (this session):
| Role | Expected | Actual/confirmed | Verification source |
|---|---|---|---|
| Coordinator | Opus | claude-opus-5-5 (session model) | pending (driver) |
| `proven:integrator` | Sonnet | pending (driver) | driver record |
| `proven:clerk` | Sonnet | pending (driver) | driver record |
| `proven:reviewer` | Opus | pending (driver) | driver record |

## Design and contracts
- Design: no architect. The change replaces one read of a log with a wait through the current `waitFor` helper in one test file. No component, boundary, data or ADR changes (contract §Architecture changes `none`). The current architecture is sufficient.
- Interface contracts: none apply (contract §Interface contracts N/A: no boundary changes; the test reads the current `byznode` log line, demo goal r3 A-02).
- Threat model: no change (contract §Security N/A; test code under the build tag `e2e`, T-27 stays). Security areas: not applicable, the change adds no input, asset or boundary.

## Work plan (one sequential worker; no parallel work: one file, one owner)
| Worker | Agent | Checkout | Owns | Items |
|---|---|---|---|---|
| W1 | `proven:integrator` (Sonnet) | `~/factory/consensus`, branch `factory/demo-smoke-wait` | `e2e/demo_test.go`; scratch worktrees `bin/dsw/*` (ignored, not committed); evidence runs through `proven-check run` | baseline runs; code change (R-01, R-02, C-01..C-04); AC-01..AC-07; AC-08 regression |

Baseline decision: the recorded full regression run of pre-push-maint on 97aaeb5 (nine steps exit 0, 2026-12-14; `proven/tasks/pre-push-maint/evidence.json`, `REG.*` and the state line "Full regression on 97aaeb5"). `git diff --stat 97aaeb5 8d6cbeb -- . ':!proven'` is empty. Tool change after that run: the plugin went 3.20.0 → 3.20.1; 3.20.1 changed only the report of `/proven:elicit` and no rule of delivery; Go toolchain, staticcheck, govulncheck, gitleaks and Docker images did not change. Because the plugin version changed, W1 also records task baseline runs on 8d6cbeb in a detached worktree (`--kind baseline --checkout`): `make check` and the related end-to-end target `TestDemoSmoke`. "Without CI" rule: the last govulncheck and full e2e runs are of 2026-12-14 (pre-push-maint), less than one day old; AC-08 runs them again on the candidate.

## Work and evidence
Environment: owner macOS host (factory clone), Go toolchain of the project, Docker Desktop for test-linux and compose-smoke. All runs through `proven-check run`/`regress`; logs in `evidence/`; records commits 2d67f9f (baseline) and 919ea15 (acceptance and regression).

- W1a (integrator): baseline on 8d6cbeb in the detached worktree `bin/dsw/base`: `BASE-check` = `make check` exit 0 (3 s); `BASE-demosmoke` = `go test -tags e2e -count=1 -v -run '^TestDemoSmoke$' ./e2e` exit 0 (83 s; validator 3 started first in that random order, so RISK-46 did not occur). Code commit 883df33: the one read at lines 225–227 becomes `waitFor(t, 30*time.Second, "the byzantine_start line of validator 3", …)` with the same log, event, attribute and value, and the same failure text plus the log tail; no `c.crashed()` call in this condition (a crash of validator 3 also ends as the R-02 message). `gofmt -l e2e/` empty; `go vet -tags e2e ./e2e` exit 0.
- W1b first try: the driver denied `go -C <dir> test …` (not in the mandate). No check ran. Second try: the scratch runs use the throwaway checker `bin/dsw/expect/main.go` (git-ignored, not committed; source copy `evidence/expect-main.go.txt`) through `go run` (a mandate command). The checker runs `go test` in the scratch worktree, compares the exit code and the substrings, and exits 0 only when the expected result occurs. Same pattern as pre-push-maint AC09 (`go run bin/ppm/r06/main.go`).
- Acceptance results on candidate 883df33 (recorder identity 2d67f9f = 883df33 plus `proven/` only):

| AC | Recorded command (short) | Exit | Result |
|---|---|---|---|
| AC-01 | checker `-dir bin/dsw/ac01 -code 0` — `go test -tags e2e -count=1 -v -run '^TestDemoSmoke$' ./e2e`; scratch: order 0,1,2,3, delays 0,0,0,18 s (`evidence/ac01-scratch.diff`) | 0 | pass: `start node 3 after 18s` is the last start line; `--- PASS: TestDemoSmoke (126.02s)` |
| AC-02 | checker `-dir bin/dsw/base -code 1` — same command on 8d6cbeb with the same scratch change (`evidence/ac02-scratch.diff`) | 0 | pass: the test fails on the base with `validator 3 log has no byzantine_start line with behavior double-vote` (oracle shown) |
| AC-03 | checker `-dir bin/dsw/ac03 -code 1 -json -minsec 30` — `go test … -json …`; scratch: `double-vote-x` in the condition (`evidence/ac03-scratch.diff`) | 0 | pass: 31.672 s from the last `start node` event to the fail event; `timeout (30s)`, `validator 3`, `byzantine_start`, `double-vote` and a validator 3 log tail marker present; no detection-wait output. First recorded run of AC03 failed only on a wrong tail marker of the checker (the 2000-byte tail held `decided` lines of node 3, not the start line); re-run with the same ID and the marker `"event":"decided","node":3`; the oracle did not change |
| AC-04 | checker `-dir bin/dsw/ac04 -code 1`; scratch: validator 0 log in the condition (`evidence/ac04-scratch.diff`) | 0 | pass: `timeout (30s) waiting for the byzantine_start line of validator 3` |
| AC-05 | `git diff --name-only 8d6cbeb 883df33 -- . ':!proven'` | 0 | only `e2e/demo_test.go` |
| AC-06 | `git diff 8d6cbeb 883df33 -- e2e/demo_test.go` | 0 | recorded for the reviewer |
| AC-07 | `go test -tags e2e -count=3 -v -run '^TestDemoSmoke$' ./e2e` | 0 | 3 passes (84.19, 84.39, 88.27 s); start orders (2,1,3,0), (0,1,2,3), (3,0,2,1) |
| AC-08 | `proven-check regress demo-smoke-wait --step …` (7 calls) | 0 each | static 2 s, vuln 2 s, secrets 6 s, test-race 3 s (Go test cache), test-linux 329 s, sim-full 23 s, fuzz 590 s, demo-smoke 159 s, compose-smoke 107 s |

- Failed or not run: none. Failures from the baseline: none in the recorded runs (RISK-46 is a random failure of the base; AC-02 shows it with the forced late start).
- Time guard (demo C-08, `evidence/time-guard.md`): the worst-case bounds of the six tests of `make demo-smoke` sum to about 1572 s (26.2 min) with the new 30 s wait (TestDemoSmoke 472 → 502 s), against the 35 min (2100 s) guard. Two terms are estimates (`TestWS_AC13a_NoDataFlag` about 10 s; ctl calls). The guard holds.
- Scratch worktrees (stay; the driver denies `git worktree remove`): `bin/dsw/base` (8d6cbeb), `bin/dsw/ac01`, `bin/dsw/ac03`, `bin/dsw/ac04` (883df33, scratch edits only). Removal goes to the owner queue.

- Review gate: `proven-check task demo-smoke-wait --gate review` PASS (0 fail, 0 warn) on HEAD 519d388; clerk pre-review check: no missing item; package `evidence/review-package.md`.
- Code review round 1 (`review.md`): PASS, 0 blocker, 0 major, 1 minor (DSW-R1-01), 3 notes. Identity checked before and after: `git diff --stat 883df33 HEAD -- . ':!proven'` empty.
- DSW-R1-01 repair (evidence only, no code change): W1c added AC01b. `proven-check run demo-smoke-wait --id AC01b --kind check -- go run …/bin/dsw/expect/main.go -dir …/bin/dsw/ac01b -code 0 …` exit 0 (99.9 s; recorded on 519d388 = 883df33 plus `proven/`): validators 0..2 start at once, validator 3 starts in a goroutine 8 s later; `AC01b.log` lines 6–8: wait begins, `start node 3 after 8s (late, async)`, wait ends; detection 22.5 s after `t0`; `--- PASS: TestDemoSmoke (97.89s)`. Scratch diff `evidence/ac01b-scratch.diff`; records commit 7115acc. Review gate again PASS. The candidate code did not change, so the round 1 verdict stays valid. The wording error of `goal.md` r2 (lines 32, 87, 114) stays a known item (Q-174).
- Registers: requirements rows `demo-smoke-wait/*` verified on 883df33; answers log Q-174; RISK-46 response done, stays open for the residual of `TestDemo_AC01_MakeDemo`; owner queue OQ-112 (removal of the `bin/dsw/` worktrees). Architecture overview and domain register: no change (sections `none`). No ADR. No new `RAT-` row; the pending rows RAT-223..RAT-225 are in OQ-111.
- Code that was not added: no new helper, no crash check in the new wait (delegated choice, DSW-R1-02), no change of `TestDemo_AC01_MakeDemo` (out of scope).

- Done gate: `proven-check task demo-smoke-wait --gate done` PASS (0 fail, 0 warn) on 87194e3's parent; status `done` committed in 87194e3.
- Merge (integrator): `main` fast-forward 0ed2a56 → 87194e3 (no push); `git diff --stat 883df33 main -- . ':!proven'` empty. Trunk smoke set on 87194e3: `go build ./...` exit 0; `go vet ./...` exit 0; S-F1..S-F6 seed 42 (`sf1-equivocating-proposer`, `sf2-double-vote`, `sf3-silent`, `sf4-bad-signatures`, `sf5-partition`, `sf6-crash-restart`) each PASS; determinism pair `-seed 42` two runs identical (digest bb372b41…, the same as the pre-push-maint record); `make demo-smoke` exit 0 on the first run (162.3 s; all six tests pass, `TestDemoSmoke` 83.8 s). The merge changed no code of the candidate; the task stays `done`.

## Next step
None for this task. Next factory step: the v1.0.0 release session repeats on the final `main` (Q-170). Owner items: OQ-111 (ratification), OQ-112 (worktree removal).

## History
- 2026-12-14 — factory issue session: contract r1 draft; contract review round 1 PASS (5 minor, 3 notes); r2 with the remedies, `ready` under the issue rule; RAT-223, RAT-224 (assumptions), RAT-225 (profile edit of 8d6cbeb); OQ-111. Same session (migration to plugin 3.20.1, no approval necessary): `proven/architecture/overview.md`, `proven/domain.md` (12 rows, all `implemented`) and `proven/questions.md` made.
