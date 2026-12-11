# Task state: consensus-core

Status: ready
Previous status: planned (plan, factory readiness)
Last updated: 2026-12-11 (issue session, `/proven:elicit consensus-core --factory`)
Plugin version: 3.15.0
Mode: factory, mandate profile r7 (Q-068, Q-069, Q-073; r7 practice line RAT-26 ratified Q-078)
Contract: `goal.md` revision 4, approval/source mandate r7, issue rule, contract review round 3 PASS (`review.md`; r4 = r3 plus the round 3 remedies only) (sha256 db3a9564b15fee25a6a47d0cd7fabc81aaa9e7e5220567f4846bd03fb5ef3526 at issue)
Project profile revision / architecture baseline: r7 (task sequence row status updated to `ready`, a record only) / accepted (Q-050..Q-053)
Normative input identities: contracts.md r15 (sha256 df05a9d3…b8e9; ratified Q-078); threat model r9 (sha256 4d1aa15f…645b); skeleton.md §Proposed task sequence row 4, §Test strategy; ADR-0002 r4, ADR-0003 r2; plan §Carried checks (RAT-12 row)
Base commit: 73ed22622a08cd33635a974bce76161ab2cceea6 (`main` at issue; code outside `proven/` = 4fdff55)
Candidate: none (not delivered)
Machine record: `evidence.json` (written only with `proven-check set` and `proven-check run`; not made yet)
Candidate identity exclusions: only `proven/`
Integration checkout/branch: `/Users/romanmiakotin/factory/consensus`; the delivery session makes the task branch `factory/consensus-core` from `main`
Protected pre-existing changes: `docs/description.md` (owner file, ignored) — do not touch. Untracked driver records in `proven/factory/` (the driver commits them) — do not add.
Linked risks: RISK-09 open; RISK-21 open (response made more exact); RISK-22 open (new, reduce); RISK-01 open

## Model confirmation
| Role | Expected | Actual/confirmed | Verification source |
|---|---|---|---|
| Coordinator (issue session) | Opus | claude-opus-5-5 (session model ID); driver confirmation pending | driver record `proven/factory/sessions/` for this session |
| Contract reviewers (3 rounds) | Opus | `proven:reviewer` (Opus by definition): a75160612d8f123c2, a27a47a051d9e7d5c, a82af4e1256673f31; driver confirmation pending | same driver record |

## Current design and decisions
- Mandate decisions: A-01..A-07 (RAT-28..RAT-34), carried check to wal-signguard (RAT-35); pending ratification.
- Delegated to the implementer: core structure, rule order (recorded in the explanation note), test names with Algorithm 1 line IDs, the AC-14 test loop.
- Delegated to the coordinator only if AC-16 (a) fails by the round condition: a runtime-only change of the `-block-interval` pause, with its own `RAT-` row (RISK-22).

## Interface contracts
C1 and C2 unchanged (frozen); the task gives the C1 behavior that the walking skeleton did not have (goal §Interface contracts). M of C2 step 5 = 4 (A-02).

## Evidence
None yet (delivery).

## Review and minimality
Contract review: `review.md` §Contract review, rounds 1–3 (round 3 PASS on r3). Open note CC-C-26 is outside the contract (see below).

## Checkpoints and recovery
Contract records committed on `main` in this issue session (the commit after 73ed226). No worktree.

## Blockers and next action
No blocker. Next action: `/proven:deliver consensus-core --factory`. Notes for delivery: AC-16 (a) is expected to fail first by code reading (RISK-22) and to lead to the delegated runtime remedy; record the seed 42 digest change (C-05) and the changed walking-skeleton tests (C-06). Coordinator item outside the contract (CC-C-26): the threat-model header says "draft revision 9" and profile §Security baseline says "not made", while §Architecture baseline records it as accepted (Q-050); align at the next profile or threat-model revision (no effect on this task). M2 ends with the owner core review checkpoint after lock-properties (Q-065).

Resume: `/proven:deliver consensus-core` from a new Opus session in the specified checkout.
