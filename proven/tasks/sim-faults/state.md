# Task state: sim-faults

Status: ready
Previous status: planned (plan, factory readiness)
Last updated: 2026-12-10T19:09Z
Plugin version: 3.15.0
Mode: factory (`/proven:elicit sim-faults --factory`), mandate profile r6 (Q-068, Q-069, Q-073)
Contract: `goal.md` revision 5, approval/source mandate r6, issue rule, contract review round 4 PASS (`review.md`; r5 = r4 plus the round 4 remedies only) (sha256 98eb3030d92f91960ba90e2eceb3d930fa960ede1d94234975956b8b2201096a at issue)
Project profile revision / architecture baseline: r6 (Q-068, Q-069, Q-073) / accepted (Q-050..Q-053)
Normative input identities: contracts.md r14 (sha256 b591a3d8…9836; RAT-11..RAT-16 pending); threat model r9 (sha256 4d1aa15f…645b); skeleton.md §Test strategy row "Crash/restart"; ADR-0002 r4, ADR-0003 r2, ADR-0005 r10, ADR-0007 r4
Base commit: 0aa0de2d4e0d976458be58f4d39c87d5a5128c93 (`main`, message-validation merged)
Candidate: none (not started)
Machine record: `evidence.json` (written only with `proven-check set` and `proven-check run`)
Candidate identity exclusions: only `proven/`
Integration checkout/branch: not started (delivery selects it)
Protected pre-existing changes: `docs/description.md` (owner file, ignored) — do not touch. Untracked driver records in `proven/factory/` (the driver commits them) — do not add.
Linked risks: RISK-01 open; RISK-20 open (reduce, new); RISK-10, RISK-14 open (their tests in wal-signguard use this model); RISK-16 accepted residual

## Model confirmation
| Role | Expected | Actual/confirmed | Verification source |
|---|---|---|---|
| Coordinator (issue session) | Opus | claude-opus-5-5 (session model ID); driver confirmation pending | driver record `proven/factory/sessions/` for this session |
| Contract reviewers (issue session, 4 rounds) | Opus | `proven:reviewer` (Opus by definition), agents a10433ea286023a7f, a14e1f08af641c9ef, a8417ba6a793e1872, abb88d0bbb4aef860; driver confirmation pending | same driver record |

## Current design and decisions
- Assumptions A-01..A-08 (`goal.md`), accepted under the mandate: RAT-18..RAT-25 (pending ratification).
- Disk port: operations and semantics fixed in `goal.md` §Interface contracts; the Go form goes into contracts r15 with its own `RAT-` row before `done` (C-06).

## Interface contracts
- Disk port (new): `goal.md` §Interface contracts; contracts r15 owed before `done` (C-06).
- Sim fault configuration, observer hook, restart seam: internal to the sim context, documented in the package doc.
- C8: crash and restart digest records (already named by C8); `cmd/sim` unchanged.

## Evidence
| AC / contract / security / regression ID | Evidence ID | Command/check + environment | Result / exit | Observation or evidence path |
|---|---|---|---|---|
| contract trace check | CR-1..CR-4 | `proven:reviewer` rounds 1–4 | round 1, 2 CHANGES_REQUIRED; round 3, 4 PASS | `review.md` §Contract review |

Baseline suite run and pre-existing failures: not run (issue session)
Final gate: full regression run (no CI, Q-038)
Threat model entries covered and updates: T-14, T-15 (model part); no threat model change
Security tooling results vs thresholds and exceptions: not run (issue session)
Security areas not applicable (with reason) and evidence gaps: real hardware power loss (ADR-0005 limit, RISK-16)

## Review and minimality
Contract review: `review.md` rounds 1–4; last verdict PASS (round 4, r4); r5 = round 4 remedies only (coordinator check recorded in `review.md`).

## Checkpoints and recovery
Issue session files committed on `main` in 935a8cc: `proven/tasks/sim-faults/{goal.md,review.md,state.md,outcome.json}`, `proven/ratification.md`, `proven/requirements.md`, `proven/risks.md`, `proven/plan.md`, `proven/project.md` (task sequence status). Driver records in `proven/factory/` stay for the driver.

## Blockers and next action
No blocker. Next: `/proven:deliver sim-faults --factory`.

Resume: `/proven:deliver sim-faults` from a new Opus session in the specified checkout.
