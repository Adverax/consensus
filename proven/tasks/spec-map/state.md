# Task state: spec-map

Status: ready
Previous status: planned (plan; no contract)
Last updated: 2026-12-13 (factory issue session, `/proven:elicit spec-map --factory`)
Plugin version: 3.15.0
Mode: factory, mandate profile r10 (mandate Q-068, Q-069, Q-073; budget Q-081; fuzz times Q-083; checkpoints Q-088; Q-089)
Contract: `goal.md` revision 3; approval: mandate r10, issue rule, contract review round 2 (PASS on r2; r3 = r2 plus the round 2 minor remedies and notes only; `review.md`). The owner approved the mandate, not this contract.
Project profile revision / architecture baseline: r10 / accepted (Q-050..Q-053)
Normative input identities: contracts.md r22 (§C1 inv. 3, 4 (r17), 6, 7, 8, 9, 10, 11, 13, 14; no change by this task); consensus-core goal r4 (R-02, A-04, A-05); lock-properties goal r7 ("Accepted input"); vote-conflicts goal r3 and design-note §5; ADR-0001, ADR-0003 (no change)
Base commit: 652f82d (`main`; code outside `proven/` = demo candidate e4e0789)
Candidate: none (no delivery yet)
Machine record: `evidence.json` (not made; the delivery writes it with `proven-check set` and `proven-check run`)
Candidate identity exclusions: none
Integration checkout/branch: `/Users/romanmiakotin/factory/consensus`; the delivery makes `factory/spec-map` from `main`
Protected pre-existing changes: `proven/factory/denials.md` and `proven/factory/sessions/*` (driver records; not task files; not staged by this task); untracked `proven/tasks/demo/evidence-notes/e2e_head.tmp` (OQ-76)
Linked risks: RISK-41 (new, open; reduce: release tag only, limit stated, owner check row at the release gate), RISK-09 (open; no change)

## Model confirmation
| Role | Expected | Actual/confirmed | Verification source |
|---|---|---|---|
| Coordinator (issue session) | Opus | claude-opus-5-5 (session model) | driver record `proven/factory/sessions/` (driver) |
| `proven:reviewer` contract review round 1 (aee00fc6207ff1913), round 2 (aaef18fddf4e7fab7) | Opus | pending (driver) | driver record |

## Current design and decisions
No ADR and no contract change: the task adds one public document (`docs/spec-map.md`) and a test-only check. Mandate decisions A-01..A-05 (RAT-179..RAT-183), pending ratification.

## Interface contracts
`goal.md` §Interface contracts (accepted with the contract under the mandate): the form of `docs/spec-map.md` (sections, table columns, reference formats of A-04). No change of C1..C11.

## Evidence
None yet (issue session). Contract reviews: `review.md` rounds 1–2.

## Review and minimality
Contract review round 1 FAIL (1 major, 6 minor, 2 notes), round 2 PASS (7 minor, 5 notes; remedied in r3).

## Checkpoints and recovery
Issue session records committed on `main`.

## Blockers and next action
No blocker. Notes for the delivery: no network (C-04); a difference from Algorithm 1 that no accepted decision gives parks the task (§Stop), also for the two code facts of R-03; the delivery adds the owner queue row of AC-04 (d).
Next: `/proven:deliver spec-map --factory` (the driver starts it).
Resume: `/proven:deliver spec-map` from a new Opus session in `/Users/romanmiakotin/factory/consensus`.
