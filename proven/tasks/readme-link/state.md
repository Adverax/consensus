# Task state: readme-link

Status: ready
Previous status: planned (plan; no contract; task made by owner answer Q-143)
Last updated: 2026-12-13 (factory issue session, `/proven:elicit readme-link --factory`)
Plugin version: 3.15.0
Mode: factory, mandate profile r11 (mandate Q-068, Q-069, Q-073; budget Q-081; fuzz times Q-083; checkpoints Q-088; Q-089; design doc Q-138; task Q-143)
Contract: `goal.md` revision 3; approval: mandate r11, issue rule, contract review round 2 (PASS on r2, commit f52376b; r3 = r2 plus the round 2 minor remedies and notes only; `review.md`); answers log Q-146 (coordinator). The owner approved the mandate, not this contract.
Project profile revision / architecture baseline: r11 at commit 62a410d (in-place edits RAT-201, RAT-206) / accepted (Q-050..Q-053)
Normative input identities: `docs/cft-vs-bft.md` blob e98089c550236e3c3a24421f3934e0176fd923fb (owner approval Q-142; must not change, C-01); readme contract r4 (R-07, A-01, A-03, A-04); design-doc contract r5 (R-01, A-07); no contract, ADR or threat model change
Base commit: d6718e6 (`main` at the start of the issue session; the contract and register commits after it change only `proven/`)
Candidate: none (delivery not started)
Machine record: `evidence.json` (not made yet; the delivery makes it)
Candidate identity exclusions: none
Integration checkout/branch: `/Users/romanmiakotin/factory/consensus`; the delivery makes the branch `factory/readme-link` from `main`
Protected pre-existing changes: `proven/factory/denials.md` and `proven/factory/sessions/*` (driver records; not task files; not staged by this task)
Linked risks: RISK-42 (open; reduce: the A-03 check fails when the design doc path or title no longer agrees)

## Model confirmation
| Role | Expected | Actual/confirmed | Verification source |
|---|---|---|---|
| Coordinator (issue session) | Opus | pending (driver) | driver record in `proven/factory/sessions/` |
| `proven:reviewer` contract review rounds 1–2 (aac6bbd80e8fde419, ac55f99e7d8532e1c) | Opus | pending (driver) | same driver record |

## Current design and decisions
No architect session: the contract fixes the place, the link form and the check; the task adds one README paragraph and one test-only check, with no boundary, data or security decision. No ADR. Mandate decisions A-01..A-04 (RAT-202..RAT-205) and the profile in-place edit RAT-206, all pending.

## Interface contracts
`goal.md` §Interface contracts: the readme interface contract stays (six required sections in order; no new heading). No change of C1..C11, the CLI, the HTTP API, the logs or the `make` targets.

## Evidence
None yet. Delivery: AC-01..AC-07 of `goal.md` r3; full regression run `proven-check regress readme-link`.

## Review and minimality
Contract review: `review.md` rounds 1 (CHANGES_REQUIRED) and 2 (PASS). Code review: the delivery.

## Checkpoints and recovery
Contract commits on `main`: 433fa39 (r1), f52376b (r2), and the r3 commit of this session.

## Blockers and next action
None. Next: `/proven:deliver readme-link --factory` (the driver starts it).
Resume: `/proven:deliver readme-link` from a new Opus session in the specified checkout.
