# Task state: message-validation

Status: in-progress
Previous status: ready (issue session, 2026-12-10)
Last updated: 2026-12-10
Plugin version: 3.15.0
Mode: factory (`/proven:deliver message-validation --factory`), mandate profile r5 (Q-068, Q-069)
Contract: `goal.md` revision 4, approval/source mandate r5, issue rule, contract review round 3 PASS (`review.md`) (sha256 722693dc…9323e at issue)
Project profile revision / architecture baseline: r5 (Q-068, Q-069) / accepted (Q-050..Q-053)
Normative input identities: contracts.md r14 (sha256 b591a3d8…9836; r14 accepted (mandate), RAT-13..RAT-16 pending); ADR-0002 r4, ADR-0003 r2, ADR-0004 r4; threat model r9
Base commit: 7e2c3c5e92a95ce4e6d533ad2d4e9f31d409ab49 (`main`; the code is the same as at abf0f9c and 4a754a4; later commits change only `proven/`)
Candidate: none (no code yet)
Machine record: `evidence.json` (written only with `proven-check set` and `proven-check run`)
Candidate identity exclusions: only `proven/`
Integration checkout/branch: `/Users/romanmiakotin/factory/consensus`, branch `factory/message-validation` (from `main` 7e2c3c5)
Protected pre-existing changes: `docs/description.md` (owner file, ignored) — do not touch. Untracked driver records in `proven/factory/` (the driver commits them) — do not add.
Linked risks: RISK-01 open (AC-06, AC-08 compare action sequences)

## Model confirmation
| Role | Expected | Actual/confirmed | Verification source |
|---|---|---|---|
| Coordinator (issue session d6d39b43) | Opus | claude-opus-5-5 | driver record `proven/factory/sessions/d6d39b43-2757-4726-9514-118a68f75f03.json` (coordinatorOk, modelsOk true) |
| Contract reviewers (issue session, 3 rounds) | Opus | claude-opus-5-5 (3 agents) | same driver record |
| Coordinator (this delivery session) | Opus | pending (driver) | driver, delivery policy 13 |
| Integrator / clerk / reviewer (this session) | Sonnet / Sonnet / Opus | pending (driver) | driver, delivery policy 13 |

## Current design and decisions
- Body layouts: contracts r14 §Body layouts (A-01..A-04, RAT-13..RAT-16, mandate decisions).
- Carried checks to byzantine-nodes and evidence: `proven/plan.md` §Carried checks (RAT-17).
- No architect session and no new ADR: contracts r14 gives the exact layouts; the ingress change is private to `internal/node` and keeps the C2 node port; ADR-0002/0003/0004 cover the rest.

## Interface contracts
`proven/architecture/contracts.md` r14 (C4 bodies of `Tx`, `BlockRequest`, `BlockResponse`), accepted (mandate), pending ratification. Frozen encodings unchanged (goal C-01). The node port `OnMessage` (C2) does not change.

## Work assignment
| Worker | Model | Checkout / branch | Owns | ACs | Depends on |
|---|---|---|---|---|---|
| `proven:integrator` (sequential) | Sonnet | main checkout, `factory/message-validation` | `internal/types/**`, `internal/node/**`, `Makefile` fuzz target list | AC-01..AC-11 | base 7e2c3c5 |
Parallel work: not used. The codec and the ingress are small and the ingress depends on the codecs.

## Evidence
Baseline run: pending (integrator, on base 7e2c3c5).

## Blockers
none

## Next action
Integrator: baseline runs, then the codecs and ingress, then the checks on the candidate.
