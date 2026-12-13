# Task state: client-api

Status: ready
Previous status: planned (plan; no contract)
Last updated: 2026-12-13 (factory issue session, `/proven:elicit client-api --factory`)
Plugin version: 3.15.0
Mode: factory, mandate profile r10 (mandate Q-068, Q-069, Q-073; budget Q-081; fuzz times Q-083; checkpoints Q-088; Q-089)
Contract: `goal.md` revision 5; approval: mandate r10, issue rule, contract review round 4 (PASS on r4; r5 = r4 plus the round 4 minor remedies and notes only; `review.md`). The owner approved the mandate, not this contract.
Project profile revision / architecture baseline: r10 / accepted (Q-050..Q-053)
Normative input identities: contracts.md r20 (C2, C4, C6, C7; the delivery adds r21 clarifications, A-11); ADR-0001, ADR-0002 r4, ADR-0003 r2; threat model (T-18..T-22, T-31; no change); mempool goal r4; kv-app goal r4 (A-01); evidence goal r3 (A-04, A-07)
Base commit: cd9e16defa819da0a5da06feb25b1d8a8172eef0 (`main`; code outside `proven/` = merge 47a7e11 of mass-runner candidate fdae441)
Candidate: none (no delivery yet)
Machine record: `evidence.json` (not made; the delivery writes it with `proven-check set` and `proven-check run`)
Candidate identity exclusions: none
Integration checkout/branch: `/Users/romanmiakotin/factory/consensus`; the delivery makes `factory/client-api` from `main`
Protected pre-existing changes: `proven/factory/denials.md` and `proven/factory/sessions/*` (driver records; not task files; not staged by this task)
Linked risks: RISK-28 (open; response R-11, A-07, AC-12), RISK-39 (new, open; reduce, A-12), RISK-11 (open; real-TCP ACs), RISK-33 (open; owner at the release gate), RISK-23, RISK-30

## Model confirmation
| Role | Expected | Actual/confirmed | Verification source |
|---|---|---|---|
| Coordinator (issue session) | Opus | claude-opus-5-5 (session model) | driver record `proven/factory/sessions/` (driver) |
| `proven:reviewer` contract review round 1 (ad1cf2b7510b8e4f0), round 2 (ada298b8d741589aa), round 3 (a05197b318c4eb789), round 4 (ac568c52adfecad47) | Opus | pending (driver) | driver record |

## Current design and decisions
No ADR: the changes stay in `internal/api`, `internal/runtime`, `internal/node` (`Query`), `internal/transport` (`Tx` queue), `cmd/node` (server constructor) and `cmd/consensusctl`; no new package, no dependency, no boundary outside `goal.md` §Interface contracts; ADR-0001, ADR-0002 r4 and ADR-0003 r2 are sufficient. Mandate decisions A-01..A-12 (RAT-156..RAT-167) and the carried check to demo (RAT-168), pending ratification.

## Interface contracts
`goal.md` §Interface contracts (accepted with the contract under the mandate): C6 status codes, problem members, Host rule, JSON forms, limits; node method `Query`; `api.Source` `SubmitTx`, `Query`; the loop never blocks on an answer and takes requests during the pause; transport `TxDropped()`; CLI `put`, `get`, `status`, `evidence list`, `load`. No change of C1, C2 text, C3, C4, C8, C9, C10.

## Evidence
None yet (issue session). Contract reviews: `review.md` rounds 1–4.

Final gate: full regression run `proven-check regress client-api` (delivery)
Threat model entries covered and updates: T-18 (C-05), T-19 (AC-03, AC-04), T-20 (AC-03, AC-17), T-21 (AC-03, AC-13), T-22 (AC-07), T-31 (AC-12); no threat model change
Security tooling results vs thresholds and exceptions: delivery

## Review and minimality
Contract review rounds 1–3 FAIL (4, 2, 1 major), round 4 PASS (3 minor, 2 notes; remedied in r5).

## Checkpoints and recovery
Issue session records committed on `main`.

## Blockers and next action
No blocker. Next: `/proven:deliver client-api --factory` (the driver starts it).
Resume: `/proven:deliver client-api` from a new Opus session in `/Users/romanmiakotin/factory/consensus`.
