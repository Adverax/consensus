# Task state: message-validation

Status: ready
Last updated: 2026-12-10
Plugin version: 3.15.0
Contract: `goal.md` revision 4, approval/source mandate r5, issue rule, contract review round 3 PASS (`review.md`) (sha256 722693dc…9323e at issue)
Project profile revision / architecture baseline: r5 (Q-068, Q-069) / accepted (Q-050..Q-053)
Normative input identities: contracts.md r14 (sha256 b591a3d8…9836; r14 accepted (mandate), RAT-13..RAT-16 pending); ADR-0002 r4, ADR-0003 r2, ADR-0004 r4; threat model r9
Base commit: abf0f9cdc2a6e66aa307ac2ed7d8989aa8b8b792 (branch `main`)
Candidate: none (no code yet)
Machine record: `evidence.json` (written only with `proven-check set` and `proven-check run`)
Candidate identity exclusions: only `proven/`
Integration checkout/branch: to be set by delivery
Protected pre-existing changes: `docs/description.md` (owner file, ignored) — do not touch
Linked risks: RISK-01 open (AC-06, AC-08 compare action sequences)

## Model confirmation
| Role | Expected | Actual/confirmed | Verification source |
|---|---|---|---|
| Coordinator (issue session) | Opus | Opus (claude-opus-5-5) | session runtime metadata |
| Contract reviewers (rounds 1–3) | Opus | Opus by definition | `proven:reviewer` definition; the driver confirms models after the session (delivery policy 13) |

## Current design and decisions
- Body layouts: contracts r14 §Body layouts (A-01..A-04, RAT-13..RAT-16, mandate decisions).
- Carried checks to byzantine-nodes and evidence: `proven/plan.md` §Carried checks (RAT-17).

## Interface contracts
`proven/architecture/contracts.md` r14 (C4 bodies of `Tx`, `BlockRequest`, `BlockResponse`), accepted (mandate), pending ratification. Frozen encodings unchanged (goal C-01).

## Blockers
none
