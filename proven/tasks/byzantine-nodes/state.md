# Task state: byzantine-nodes

Status: ready
Previous status: planned (plan; M6 after evidence, block-sync, invariants)
Last updated: 2026-12-12 (issue session, `/proven:elicit byzantine-nodes --factory`)
Plugin version: 3.15.0
Mode: factory, mandate profile r10 (mandate Q-068, Q-069, Q-073; budget Q-081; fuzz times Q-083; checkpoints Q-088; Q-089)
Model confirmation: issue session: coordinator claude-opus-5-5 (runtime); five `proven:reviewer` contract reviews (Opus by the agent profile); subagent models `pending (driver)`.
Contract: `goal.md` revision 6; approval: mandate r10, issue rule, contract review round 5 (PASS on r5; r6 = r5 plus the round 5 minor remedy only; rounds 1–4 FAIL; `review.md`). The owner approved the mandate, not this contract.
Project profile revision / architecture baseline: r10 / accepted (Q-050..Q-053)
Normative input identities: contracts.md r20 (no change, C-01); ADR-0002 r4; ADR-0003 r2; ADR-0007 r4; skeleton.md §NFR coverage, §Test strategy, row 15; threat model r12 (no change)
Base commit for delivery: `main` at the commit of this issue session (code outside `proven/` = a848662)
Candidate: none
Machine record: `evidence.json` (written only with `proven-check set` and `proven-check run`; not made yet)
Candidate identity exclusions: none
Linked risks: RISK-32 (open, monitor; response in this contract), RISK-37 (open, monitor), RISK-13 (open; no change), RISK-23 (test time), RISK-24 (closed; AC-04 (b) regression)

## Current design and decisions
- Mandate decisions A-01..A-08 = RAT-141..RAT-148 (pending ratification). A-07 is a plan decision: `cmd/byznode` in the demo task (new carried check byzantine-nodes → demo).
- Delegated to the implementer: Go names, file layout, actor hook form, seed functions inside A-03, detail text (goal §Delegated choices).

## Interface contracts
- No change of C1–C11. New package `internal/byzantine` (actors on the C2 `Network` port); `internal/sim` scenario names, failure name `scenario`, counts; the caller-field rule for named scenarios (goal §Interface contracts).

## Evidence
None yet (issue session only).

## Blockers and next action
No blocker. Next: `/proven:deliver byzantine-nodes --factory` (the driver starts it).
Resume: `/proven:deliver byzantine-nodes` from a new Opus session in `~/factory/consensus`.
