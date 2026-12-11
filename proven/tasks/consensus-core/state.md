# Task state: consensus-core

Status: in-progress
Previous status: ready (issue session, 2026-12-11)
Previous status: planned (plan, factory readiness)
Last updated: 2026-12-11 (delivery session, `/proven:deliver consensus-core --factory`)
Plugin version: 3.15.0
Mode: factory, mandate profile r7 (Q-068, Q-069, Q-073; r7 practice line RAT-26 ratified Q-078)
Contract: `goal.md` revision 4, approval/source mandate r7, issue rule, contract review round 3 PASS (`review.md`; r4 = r3 plus the round 3 remedies only) (sha256 db3a9564b15fee25a6a47d0cd7fabc81aaa9e7e5220567f4846bd03fb5ef3526 at issue)
Project profile revision / architecture baseline: r7 / accepted (Q-050..Q-053)
Normative input identities: contracts.md r15 (sha256 df05a9d3…b8e9; ratified Q-078); threat model r9 (sha256 4d1aa15f…645b); skeleton.md §Proposed task sequence row 4, §Test strategy; ADR-0002 r4, ADR-0003 r2; plan §Carried checks (RAT-12 row)
Base commit: 906e990a199e2fe89fab032ffc78699471143998 (`main` at delivery start; code outside `proven/` = 4fdff55, `git diff --stat 4fdff55 73ed226 -- . ':!proven'` is empty; the commit after 73ed226 changes only `proven/`)
Candidate: eb4a13a23eccdde0b8b68d0f4f364ec8facc5a98 (commit eb4a13a, branch `factory/consensus-core`; code = base + 1253b92 + eb4a13a)
Machine record: `evidence.json` (base, contract and candidate recorded with `proven-check set`)
Candidate identity exclusions: only `proven/`
Integration checkout/branch: `/Users/romanmiakotin/factory/consensus`, branch `factory/consensus-core` from `main` 906e990
Protected pre-existing changes: `docs/description.md` (owner file, ignored) — do not touch. Driver records in `proven/factory/` (modified `denials.md`, untracked `sessions/314be601-….json`) — the driver commits them; do not add.
Linked risks: RISK-09 open; RISK-21 open; RISK-22 open; RISK-01 open

## Model confirmation
| Role | Expected | Actual/confirmed | Verification source |
|---|---|---|---|
| Coordinator (issue session) | Opus | claude-opus-5-5, confirmed (coordinatorOk true) | driver record `proven/factory/sessions/314be601-3be3-4cb4-bec9-bb7c6d1b1888.json` |
| Contract reviewers (3 rounds) | Opus | claude-opus-5-5 for a75160612d8f123c2, a27a47a051d9e7d5c, a82af4e1256673f31, confirmed (modelsOk true) | same driver record |
| Coordinator (delivery session) | Opus | pending (driver) | driver record of this session |
| Integrator / reviewer (delivery session) | Sonnet / Opus | pending (driver) | driver record of this session |

## Current design and decisions
- Mandate decisions: A-01..A-07 (RAT-28..RAT-34), carried check to wal-signguard (RAT-35); pending ratification.
- No architect: the contract fixes the rules (Algorithm 1 lines 11–67), the limits (A-01..A-07) and the permitted paths (C-04). The core structure is delegated to the implementer and stays inside `internal/consensus`, easy to change. No new boundary and no new ADR. No design review before code: no decision that is hard to change back.
- Delegated to the coordinator only if AC-16 (a) fails by the round condition: a runtime-only change of the `-block-interval` pause, with its own `RAT-` row (RISK-22).

## Interface contracts
C1 and C2 unchanged (frozen); the task gives the C1 behavior that the walking skeleton did not have (goal §Interface contracts). M of C2 step 5 = 4 (A-02). No new boundary: contract-first applies only as "the code agrees with C1 r15".

## Work plan (sequential, one writer)
| Step | Worker | Checkout / branch | Write paths | ACs |
|---|---|---|---|---|
| 1 | `proven:integrator` (Sonnet) | this checkout, `factory/consensus-core` | baseline runs (evidence only); `internal/consensus/**`; the M constant in `internal/node` and its use in `internal/runtime`, `internal/sim`; C-06 test changes | AC-01..AC-12, AC-14, AC-18 |
| 2 | `proven:integrator` (Sonnet) | same | `internal/sim/**` tests, `internal/runtime/**` tests (and the pause only by coordinator decision), `proven/tasks/consensus-core/explanation.md`, `proven/tasks/consensus-core/evidence/` through `proven-check run` | AC-13, AC-15, AC-16, AC-17, AC-19 |
No parallel workers: steps 2 depend on the core of step 1.

## Evidence
None yet.

## Review and minimality
Contract review: `review.md` §Contract review, rounds 1–3 (round 3 PASS on r3). Open note CC-C-26 is outside the contract.

## Checkpoints and recovery
Branch `factory/consensus-core` at 906e990 (no code commit yet). No worktree.

## Blockers and next action
No blocker. Next action: step 1 (integrator). Coordinator item outside the contract (CC-C-26): threat-model header vs profile §Security baseline wording; align at the next profile or threat-model revision.

Resume: `/proven:deliver consensus-core --factory` from a new Opus session in the specified checkout.
