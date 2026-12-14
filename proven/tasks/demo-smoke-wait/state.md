# Task state: demo-smoke-wait

Status: in-progress
Previous status: ready (factory issue session, contract r2)
Previous status: planned (plan; no contract; task made by owner answer Q-170)
Last updated: 2026-12-14 (factory delivery session, `/proven:deliver demo-smoke-wait --factory`)
Plugin version: 3.20.1
Mode: factory, mandate profile r11 (mandate Q-068, Q-069, Q-073; budget Q-081; fuzz times Q-083; checkpoints Q-088; Q-089; design doc Q-138; task Q-170)
Contract: `goal.md` revision 2, ready. Approval: mandate r11, issue rule, contract review round 1 PASS on r1 (`review.md`); r2 = minor remedies and notes only. Not an owner approval of the contract. Answers log Q-173 (coordinator).
Project profile revision / architecture baseline: r11 at commit 8d6cbeb (in-place edits RAT-201, RAT-206, RAT-207, RAT-208, RAT-221 ratified; RAT-225 pending) / accepted (Q-050..Q-053)
Normative input identities: owner answer Q-170 (OQ-107); RISK-46; demo goal r3 (interface item, A-02); contracts revision 22 (no change)
Base commit: 8d6cbeb (`main` at the start of the issue session)
Candidate: none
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

## Next step
W1 (integrator): baseline runs, code change, AC-01..AC-08. Then clerk pre-review gate, then the code review.

## History
- 2026-12-14 — factory issue session: contract r1 draft; contract review round 1 PASS (5 minor, 3 notes); r2 with the remedies, `ready` under the issue rule; RAT-223, RAT-224 (assumptions), RAT-225 (profile edit of 8d6cbeb); OQ-111. Same session (migration to plugin 3.20.1, no approval necessary): `proven/architecture/overview.md`, `proven/domain.md` (12 rows, all `implemented`) and `proven/questions.md` made.
