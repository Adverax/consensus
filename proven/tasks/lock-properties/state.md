# Task state: lock-properties

Status: ready
Previous status: planned (plan, factory readiness)
Last updated: 2026-12-11 (issue session, `/proven:elicit lock-properties --factory`)
Plugin version: 3.15.0
Mode: factory, mandate profile r9 (mandate Q-068, Q-069, Q-073; budget Q-081; fuzz times Q-083; recovery rule Q-082)
Contract: `goal.md` revision 6, approval/source mandate r9, issue rule, contract review round 5 PASS (`review.md`; r6 = r5 plus the round 5 minor remedy only) (sha256 4a98f666ac752f6149d73d000ae8b723bbe9782d26e7430f1b2db72227fc802e before this status record)
Project profile revision / architecture baseline: r9 / accepted (Q-050..Q-053)
Normative input identities: contracts.md r15 (C1 frozen; C2 retransmission rule); threat model r9 (T-04, T-05, T-10); skeleton.md §Proposed task sequence row 5, §Test strategy rows Property and Fuzz; ADR-0002 r4, ADR-0003 r2; consensus-core goal r4 (non-goals name this task)
Base commit: none yet (delivery start); `main` at issue = 0b497e1 (code outside `proven/` = consensus-core candidate ddc37bd)
Candidate: none
Machine record: `evidence.json` (written only with `proven-check set` and `proven-check run`)
Candidate identity exclusions: none
Integration checkout/branch: `~/factory/consensus`, `main` (delivery branch `factory/lock-properties` at delivery start)
Protected pre-existing changes: `proven/factory/` driver records (not task paths)
Linked risks: RISK-09 (open), RISK-01 (open), RISK-21 (open, AC-05 permits a `liveness` end), RISK-23 (new, open), RISK-24 (new, open; owner OQ-44; not a blocking risk of this task)

## Model confirmation
| Role | Expected | Actual/confirmed | Verification source |
|---|---|---|---|
| Coordinator | Opus | Opus 5.5 (session model) | driver session record |
| Contract reviewers (rounds 1–5) | Opus | `proven:reviewer` (Opus by definition) | driver session record |

## Current design and decisions
Test-only task: core-level schedules (A-01), adversary model (A-02), oracles with the lock lemma (A-03), test parameters (A-04), mutants (A-05), explanation note (A-06), defect repair rule (A-07); mandate decisions RAT-37..RAT-43 (pending ratification). No ADR.

## Interface contracts
None: no boundary changes (goal §Interface contracts). C1 unchanged (C-01). One unexported test hook in `internal/sim/sim.go` is permitted (C-04); it is not an interface contract.

## Evidence
None yet (delivery).

## Review and minimality
Contract review rounds 1–5 in `review.md` §Contract review (round 5 PASS on r5).

## Checkpoints and recovery
Contract records committed on `main` in the issue session.

## Blockers and next action
No blocker. Next: `/proven:deliver lock-properties --factory` (the driver starts it). M2 ends after this task with the owner core review checkpoint (Q-065); OQ-43, OQ-44 and the ratification of RAT-37..RAT-43 are for that checkpoint.

Resume: `/proven:deliver lock-properties` from a new Opus session in the specified checkout.
