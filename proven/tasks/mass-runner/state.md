# Task state: mass-runner

Status: ready
Previous status: planned (plan; no contract)
Last updated: 2026-12-13 (issue session, `/proven:elicit mass-runner --factory`)
Plugin version: 3.15.0
Mode: factory, mandate profile r10 (mandate Q-068, Q-069, Q-073; budget Q-081; fuzz times Q-083; checkpoints Q-088; Q-089)
Contract: `goal.md` revision 3; approval: mandate r10, issue rule, contract review round 2 (PASS on r2; r3 = r2 plus the round 2 minor remedies and notes only; `review.md`). The owner approved the mandate, not this contract.
Project profile revision / architecture baseline: r10 / accepted (Q-050..Q-053)
Normative input identities: contracts.md r20 (no change, C-01); ADR-0002 r4; ADR-0003 r2; skeleton.md DRV-23, §Test strategy, row 16; threat model (no change); invariants goal r3; byzantine-nodes goal r6; mempool goal r4
Base commit: to be set by the delivery (contract written at `main` 413df3d; code outside `proven/` = dc82786)
Candidate: none
Machine record: `evidence.json` (written only with `proven-check set` and `proven-check run`; not made yet)
Candidate identity exclusions: none
Integration checkout/branch: `~/factory/consensus`; the delivery makes `factory/mass-runner` from `main`
Protected pre-existing changes: `proven/factory/denials.md` and `proven/factory/sessions/*` (driver records; not task files)
Linked risks: RISK-13 (open; response R-04, AC-04), RISK-37 (open, monitor), RISK-38 (new, open, reduce), RISK-27 (open; sim part answered by AC-05 (f)), RISK-01 (open; AC-02), RISK-08, RISK-12

## Model confirmation
| Role | Expected | Actual/confirmed | Verification source |
|---|---|---|---|
| Coordinator (issue session) | Opus | claude-opus-5-5 | runtime |
| `proven:reviewer` contract review rounds 1–2 | Opus | pending (driver) | driver record |

## Current design and decisions
No ADR. Mandate decisions A-01..A-06 (RAT-149..RAT-154, pending ratification). First slice of the delivery: the timing of a `checked` run (goal §Verification), before the tests that depend on the A-02 values.

## Interface contracts
`goal.md` §Interface contracts: `cmd/sim` scenario `mix`, mode default `mix`, summary lines, failure name `workload`; `internal/sim` mix category in `sim.Result`. No change of C1–C11.

## Evidence
None yet (issue session).

## Review and minimality
Contract review: `review.md` rounds 1 (FAIL, 4 major) and 2 (PASS, 6 minor, 8 notes); remedies in r3.

## Checkpoints and recovery
Contract committed on `main` with the registers (issue session commit).

## Blockers and next action
None. Next: `/proven:deliver mass-runner --factory`.

Resume: `/proven:deliver mass-runner` from a new Opus session in the specified checkout.
