# Task state: spec-map-tla-fix

Status: ready
Previous status: planned (plan; no contract; task made by owner answer Q-160)
Last updated: 2026-12-14 (factory issue session, `/proven:elicit spec-map-tla-fix --factory`)
Plugin version: 3.15.0
Mode: factory, mandate profile r11 (mandate Q-068, Q-069, Q-073; budget Q-081; fuzz times Q-083; checkpoints Q-088; Q-089; design doc Q-138; task Q-160)
Contract: `goal.md` revision 3; approval: mandate r11, issue rule, contract review round 2 (PASS on r2; r3 = r2 plus the round 2 minor remedies and notes only; `review.md`). The owner approved the mandate, not this contract. Answers log Q-161 (coordinator).
Project profile revision / architecture baseline: r11 at commit 2f0021e (in-place edits RAT-201, RAT-206, RAT-207, RAT-208) / accepted (Q-050..Q-053)
Normative input identities: owner answer Q-160; check record `proven/releases/v1.0.0/evidence/oq77-tla-check.md` (commit 2f0021e); spec-map goal r3; contracts revision 22 (no change)
Base commit: 2f0021e (`main` at the start of the issue session)
Candidate: none
Integration checkout/branch: `~/factory/consensus`, `main` (issue session: only `proven/` records change)
Protected pre-existing changes: `proven/factory/denials.md` and `proven/factory/sessions/*` (driver records; not task files; not staged by this task)
Linked risks: RISK-41 (open; this task is its correction; residual A-01, RAT-209)

## Model confirmation
| Role | Expected | Actual/confirmed | Verification source |
|---|---|---|---|
| Coordinator (issue session) | Opus | claude-opus-5-5 (session model) | driver record in `proven/factory/sessions/` |
| `proven:reviewer` contract review round 1 (a5f6ac51891fdfd70), round 2 (a6ad78433b78db800) | Opus | pending (driver) | same driver record |

## Next step
`/proven:deliver spec-map-tla-fix --factory`: one worker changes `docs/spec-map.md` (TLA+ section only) and `docs/specmap_test.go`; mutants T1..T17; code review; full regression run; then the coordinator updates RISK-41 and the records that still say that the TLA+ part waits for OQ-77 (review SMT-C-07).

## History
- 2026-12-14 — factory issue session: contract r1 draft; contract review round 1 CHANGES_REQUIRED (SMT-C-01 major); r2; round 2 PASS; r3 `ready`; RAT-208..RAT-214, OQ-105, Q-161.
