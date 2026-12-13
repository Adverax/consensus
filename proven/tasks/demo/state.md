# Task state: demo

Status: ready
Previous status: planned (plan; no contract)
Last updated: 2026-12-13 (factory issue session, `/proven:elicit demo --factory`)
Plugin version: 3.15.0
Mode: factory, mandate profile r10 (mandate Q-068, Q-069, Q-073; budget Q-081; fuzz times Q-083; checkpoints Q-088; Q-089)
Contract: `goal.md` revision 3; approval: mandate r10, issue rule, contract review round 2 (PASS on r2; r3 = r2 plus the round 2 minor remedies and notes only; `review.md`). The owner approved the mandate, not this contract.
Project profile revision / architecture baseline: r10 / accepted (Q-050..Q-053)
Normative input identities: contracts.md r21 (C2 §Sync, C6, C7 and C7 note r21, C9; the delivery adds a C7 note r22, A-06); ADR-0001, ADR-0002 r4, ADR-0003 r2, ADR-0008 r2 (no change); threat model (T-05, T-06, T-17, T-18, T-27; the delivery updates T-17, T-18, T-27 text); byzantine-nodes goal r6 (A-07); client-api goal r5 (A-05, A-08, A-09); block-sync goal r5 (A-01, A-06)
Base commit: 40882306b688e6eff1820408449b01a538aea0db (`main`; code outside `proven/` = client-api candidate cebecbe)
Candidate: none (no delivery yet)
Machine record: `evidence.json` (not made; the delivery writes it with `proven-check set` and `proven-check run`)
Candidate identity exclusions: none
Integration checkout/branch: `/Users/romanmiakotin/factory/consensus`; the delivery makes `factory/demo` from `main`
Protected pre-existing changes: `proven/factory/denials.md` and `proven/factory/sessions/*` (driver records; not task files; not staged by this task)
Linked risks: RISK-35 (open; response AC-06 + park rule; decide-by this contract), RISK-36 (open, monitor; AC-06 (e)), RISK-39 (open), RISK-40 (new, open; reduce), RISK-11 (open; closes with this task's evidence), RISK-33 (open; owner at the release gate; data from AC-01)

## Model confirmation
| Role | Expected | Actual/confirmed | Verification source |
|---|---|---|---|
| Coordinator (issue session) | Opus | claude-opus-5-5 (session model) | driver record `proven/factory/sessions/` (driver) |
| `proven:reviewer` contract review round 1 (a03b6e7c1d2f976a9), round 2 (af8fb2111ca9fc3a6) | Opus | pending (driver) | driver record |

## Current design and decisions
No new ADR: `cmd/byznode` is already a named binary in ADR-0003 r2; compose keeps ADR-0008 r2 (one named volume per node). Mandate decisions A-01..A-08 (RAT-170..RAT-177), pending ratification.

## Interface contracts
`goal.md` §Interface contracts (accepted with the contract under the mandate): `cmd/byznode` flags, HTTP rule and start line; exported runtime network-wrap option; compose key service, file names and rerun rule; two images; `make demo` output. No change of C1..C6, C8..C11 text.

## Evidence
None yet (issue session). Contract reviews: `review.md` rounds 1–2.

## Review and minimality
Contract review round 1 FAIL (3 major, 8 minor, 4 notes), round 2 PASS (12 minor, 5 notes; remedied in r3).

## Checkpoints and recovery
Issue session records committed on `main`.

## Blockers and next action
No blocker. Note for the delivery: run AC-06 first (RISK-35: a park with measured numbers is probable, review note DM-C2-16).
Next: `/proven:deliver demo --factory` (the driver starts it).
Resume: `/proven:deliver demo` from a new Opus session in `/Users/romanmiakotin/factory/consensus`.
