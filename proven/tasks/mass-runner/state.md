# Task state: mass-runner

Status: in-progress
Previous status: ready (issue session, 2026-12-13)
Previous status: planned (plan; no contract)
Last updated: 2026-12-13 (delivery session 1, `/proven:deliver mass-runner --factory`)
Plugin version: 3.15.0
Mode: factory, mandate profile r10 (mandate Q-068, Q-069, Q-073; budget Q-081; fuzz times Q-083; checkpoints Q-088; Q-089)
Contract: `goal.md` revision 3; approval: mandate r10, issue rule, contract review round 2 (PASS on r2; r3 = r2 plus the round 2 minor remedies and notes only; `review.md`). The owner approved the mandate, not this contract.
Project profile revision / architecture baseline: r10 / accepted (Q-050..Q-053)
Normative input identities: contracts.md r20 (no change, C-01); ADR-0002 r4; ADR-0003 r2; skeleton.md DRV-23, §Test strategy, row 16; threat model (no change); invariants goal r3; byzantine-nodes goal r6; mempool goal r4
Base commit: b1f070717eab0ac99e166cee7aa9b2391f80aa4f (`main`; code outside `proven/` = dc82786, empty `git diff --stat dc82786 b1f0707 -- . ':!proven'`)
Candidate: none
Machine record: `evidence.json` (base, contract 3, approval "mandate r10")
Candidate identity exclusions: none
Integration checkout/branch: `/Users/romanmiakotin/factory/consensus`, branch `factory/mass-runner` from `main` b1f0707
Protected pre-existing changes: `proven/factory/denials.md` and `proven/factory/sessions/*` (driver records; not task files; not staged by this task)
Linked risks: RISK-13 (open; response R-04, AC-04), RISK-37 (open, monitor), RISK-38 (open, reduce), RISK-27 (open; sim part answered by AC-05 (f)), RISK-01 (open; AC-02), RISK-08, RISK-12

## Model confirmation
| Role | Expected | Actual/confirmed | Verification source |
|---|---|---|---|
| Coordinator (issue session 5b775abb) | Opus | claude-opus-5-5 | driver record `proven/factory/sessions/5b775abb-b43a-4267-82fd-fe10716b846e.json` (modelsOk true) |
| `proven:reviewer` contract review rounds 1–2 | Opus | claude-opus-5-5 (both) | same driver record |
| Coordinator (delivery session 1) | Opus | pending (driver) | driver record |
| `proven:integrator` (delivery session 1) | Sonnet | pending (driver) | driver record |

## Current design and decisions
No ADR: the change stays inside `internal/sim` and `cmd/sim` (C-02), adds no package, no dependency and no boundary outside the `goal.md` §Interface contracts; ADR-0002 r4 and ADR-0003 r2 are sufficient. No architect: the contract gives the design to the level of the delegated choices (goal §Delegated choices). Mandate decisions A-01..A-06 (RAT-149..RAT-154, pending ratification).
Work plan: one `proven:integrator` in this checkout, in sequence (all paths are in `internal/sim` and `cmd/sim` and share `sim.go`; parallel work gives no benefit). Order: (1) base runs for AC-08 in a detached worktree of the base; (2) first slice: timing of `delay` (goal §Verification), A-02 values; (3) the mix, the workload check, the summary, the tests; (4) the candidate checks.
Base evidence: full regression run of the byzantine-nodes candidate dc82786 (same code; `proven/tasks/byzantine-nodes/evidence.json`, steps static..compose-smoke, 2026-12-13; same plugin version 3.15.0; no tool change since). This task also records base runs of kind `baseline` for AC-08.

## Interface contracts
`goal.md` §Interface contracts (accepted with the contract under the mandate): `cmd/sim` scenario `mix`, mode default `mix`, summary lines, failure name `workload`; `internal/sim` mix category in `sim.Result`. No change of C1–C11.

## Evidence
None yet.

## Review and minimality
Contract review: `review.md` rounds 1 (FAIL, 4 major) and 2 (PASS, 6 minor, 8 notes); remedies in r3. Code review: not started.

## Checkpoints and recovery
Contract committed on `main` b1f0707. Delivery branch `factory/mass-runner`.

## Blockers and next action
None. Next: integrator slice (1)–(4).

Resume: `/proven:deliver mass-runner` from a new Opus session in the specified checkout.
