# Task state: design-doc

Status: ready
Previous status: planned (plan; no contract)
Last updated: 2026-12-13 (factory issue session, `/proven:elicit design-doc --factory`)
Plugin version: 3.15.0
Mode: factory, mandate profile r11 (mandate Q-068, Q-069, Q-073; budget Q-081; fuzz times Q-083; checkpoints Q-088; Q-089; design doc Q-138)
Contract: `goal.md` revision 5; approval: mandate r11, issue rule, contract review round 4 (PASS on r4, commit c24f709; r5 = r4 plus the round 4 minor remedies and notes only; `review.md`). The owner approved the mandate, not this contract. The owner approves the document itself (R-05, AC-10).
Project profile revision / architecture baseline: r11 / accepted (Q-050..Q-053)
Normative input identities: contracts.md (C1 inv. 9 and 12, C2, C3, C4; no change by this task); ADR-0002, ADR-0005, ADR-0006, ADR-0007 (no change); threat model (T-01, asset A1, T-09, T-12; no change); RISK-05, RISK-16, RISK-31, RISK-32, RISK-43, RISK-44
Base commit: b87e5fc (`main`)
Candidate: none yet
Machine record: none yet
Candidate identity exclusions: none
Integration checkout/branch: `/Users/romanmiakotin/factory/consensus`, branch `factory/design-doc` (from `main` b87e5fc; contract commits only)
Protected pre-existing changes: `proven/factory/denials.md` and `proven/factory/sessions/*` (driver records; not task files)
Linked risks: RISK-43 (new; reduce and monitor), RISK-44 (new; reduce), RISK-05 (residual accepted, Q-088, Q-138), RISK-16 (accepted), RISK-31 (open), RISK-32 (open)
Owner items: OQ-84 (mandate line text repair; does not block); the delivery adds the AC-10 approval row and the A-07 README-link decision row (A-08).

## Model confirmation
| Role | Expected | Actual/confirmed | Verification source |
|---|---|---|---|
| Coordinator (issue session) | Opus | claude-opus-5-5 (session model) | driver record |
| `proven:reviewer` contract review rounds 1–4 (a3ba4603562e7f491, a64e732e8d9365b62, aaa27510ad816e319, ae789fe11755d55b4) | Opus | pending (driver) | driver record |

## Current design and decisions
No architect session: the contract fixes the sections, the check rules and the scope; the task adds one public document and one test-only check, with no boundary, data or security decision. No ADR. Mandate decisions A-01..A-08 (RAT-193..RAT-200), pending ratification. Profile contradiction (mandate line 323 against F-17 r11 and Q-138) resolved by Q-138; text repair OQ-84.

## Next
`/proven:deliver design-doc --factory`. After AC-01..AC-09 pass, the delivery parks the task for the owner approval of the document (A-08, AC-10).
