# Task state: demo-smoke-wait

Status: ready
Previous status: planned (plan; no contract; task made by owner answer Q-170)
Last updated: 2026-12-14 (factory issue session, `/proven:elicit demo-smoke-wait --factory`)
Plugin version: 3.20.1
Mode: factory, mandate profile r11 (mandate Q-068, Q-069, Q-073; budget Q-081; fuzz times Q-083; checkpoints Q-088; Q-089; design doc Q-138; task Q-170)
Contract: `goal.md` revision 2, ready. Approval: mandate r11, issue rule, contract review round 1 PASS on r1 (`review.md`); r2 = minor remedies and notes only. Not an owner approval of the contract. Answers log Q-173 (coordinator).
Project profile revision / architecture baseline: r11 at commit 8d6cbeb (in-place edits RAT-201, RAT-206, RAT-207, RAT-208, RAT-221 ratified; RAT-225 pending) / accepted (Q-050..Q-053)
Normative input identities: owner answer Q-170 (OQ-107); RISK-46; demo goal r3 (interface item, A-02); contracts revision 22 (no change)
Base commit: 8d6cbeb (`main` at the start of the issue session)
Candidate: none
Integration checkout/branch: `~/factory/consensus`, `main` (issue session: only `proven/` records change)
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

## Next step
`/proven:deliver demo-smoke-wait --factory`: change the start-line check of `TestDemoSmoke` on a task branch from `main`; evidence per §Verification of `goal.md` r2 (scratch worktrees under `bin/` for AC-01..AC-04, not committed). Then the v1.0.0 release run repeats (Q-170).

## History
- 2026-12-14 — factory issue session: contract r1 draft; contract review round 1 PASS (5 minor, 3 notes); r2 with the remedies, `ready` under the issue rule; RAT-223, RAT-224 (assumptions), RAT-225 (profile edit of 8d6cbeb); OQ-111. Same session (migration to plugin 3.20.1, no approval necessary): `proven/architecture/overview.md`, `proven/domain.md` (12 rows, all `implemented`) and `proven/questions.md` made.
