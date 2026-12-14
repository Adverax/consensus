# Task state: pre-push-maint

Status: planned
Previous status: parked (OQ-103; answered Q-164: (1)+(a))
Previous status: planned (plan; no contract; task made by owner answer Q-157)
Parked by (answered): OQ-103 (the extent of the home-path replacement of Q-156: the 24 evidence logs recorded with `log_sha256`, and the files that later sessions write; RISK-45)
Last updated: 2026-12-14 (factory issue session, `/proven:elicit pre-push-maint --factory`)
Plugin version: 3.15.0
Mode: factory, mandate profile r11 (mandate Q-068, Q-069, Q-073; budget Q-081; fuzz times Q-083; checkpoints Q-088; Q-089; design doc Q-138; task Q-157)
Contract: `goal.md` revision 1, draft; no approval. The issue rule cannot set it to `ready` while OQ-103 is open (input contract 5.4 item 4: personal data). Answers log Q-159 (coordinator).
Project profile revision / architecture baseline: r11 at commit 36d949e (in-place edits RAT-201, RAT-206, RAT-207) / accepted (Q-050..Q-053)
Normative input identities: owner answers Q-152..Q-158; threat model revision 14; contracts revision 22; `docs/cft-vs-bft.md` blob e98089c5 (must not change)
Base commit: 36d949e (`main` at the start of the issue session)
Candidate: none
Integration checkout/branch: `~/factory/consensus`, `main` (issue session: only `proven/` records change)
Protected pre-existing changes: `proven/factory/denials.md` and `proven/factory/sessions/*` (driver records; not task files; not staged by this task)
Linked risks: RISK-45 (new, open, parks the task), RISK-25 (open; R-02 is its response), RISK-27, RISK-31 (accepted, Q-152, Q-153; R-03, R-05 state the residuals), RISK-06 (TZ residual stays with OQ-23)

## Model confirmation
| Role | Expected | Actual/confirmed | Verification source |
|---|---|---|---|
| Coordinator (issue session) | Opus | pending (driver) | driver record in `proven/factory/sessions/` |
| `proven:reviewer` contract review round 1 | Opus | pending (driver) | same driver record |

## Next step
After the owner answers OQ-103: the plan status becomes `planned`; the next factory issue session writes contract r2 (final R-07, AC-08, C-05; the RAT rows of A-01..A-05; the remedies of contract review round 1), runs the contract review, and sets `ready` if the issue rule holds.

## History
- 2026-12-14 — factory issue session: contract r1 draft; contract review round 1 on the draft; parked on OQ-103; RAT-207, OQ-104.
