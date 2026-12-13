# Task state: readme

Status: ready
Previous status: planned (plan; no contract)
Last updated: 2026-12-13 (factory issue session, `/proven:elicit readme --factory`)
Plugin version: 3.15.0
Mode: factory, mandate profile r10 (mandate Q-068, Q-069, Q-073; budget Q-081; fuzz times Q-083; checkpoints Q-088; Q-089)
Contract: `goal.md` revision 4; approval: mandate r10, issue rule, contract review round 3 (PASS on r3, commit dd9d7ad; r4 = r3 plus the round 3 minor remedies and notes only; `review.md`). The owner approved the mandate, not this contract.
Project profile revision / architecture baseline: r10 / accepted (Q-050..Q-053)
Normative input identities: contracts.md r22 (§C1 inv. 1, C2, C3, C4, C6, C7 with notes r21 and r22, C8; no change by this task); ADR-0002, ADR-0003 (no change); threat model (T-18, T-27; no change); plan carried checks RAT-68 (readme part), RAT-98; RISK-16, RISK-31, RISK-34
Base commit: 1d7e553 (`main`; code outside `proven/` = spec-map candidate 56599c9)
Candidate: none (no delivery yet)
Machine record: `evidence.json` (not made; the delivery writes it with `proven-check set` and `proven-check run`)
Candidate identity exclusions: none
Integration checkout/branch: `/Users/romanmiakotin/factory/consensus`; branch `factory/readme` holds the issue records (fast-forwarded into `main`); the delivery continues on `factory/readme`
Protected pre-existing changes: `proven/factory/denials.md` and `proven/factory/sessions/*` (driver records; not task files; not staged by this task); untracked `proven/tasks/demo/evidence-notes/e2e_head.tmp` (OQ-76)
Linked risks: RISK-42 (new, open; reduce: the README check), RISK-31 (open; R-05 (d)), RISK-16 (accepted residual; R-01, R-05 (e)), RISK-34 (open; R-05 (i))

## Model confirmation
| Role | Expected | Actual/confirmed | Verification source |
|---|---|---|---|
| Coordinator (issue session) | Opus | claude-opus-5-5 (session model) | driver record `proven/factory/sessions/` (driver) |
| `proven:reviewer` contract review round 1 (a3d1779d34e83a438), round 2 (a122f6053f4ea9c81), round 3 (af98216efe3d306e6) | Opus | pending (driver) | driver record |

## Current design and decisions
No ADR and no contract change: the task writes the public `README.md` and adds a test-only README check. Mandate decisions A-01..A-05, A-07..A-09 (RAT-185..RAT-192), pending ratification. `CLAUDE.md` is out of scope (review RM-C2-08); its two text defects are the maintenance row of the plan and OQ-80 (preparing).

## Interface contracts
`goal.md` §Interface contracts (accepted with the contract under the mandate): the six required level-2 sections of `README.md` in a fixed order. No change of C1..C11, the CLI, the HTTP API, the logs or the `make` targets.

## Evidence
None yet (issue session). Contract reviews: `review.md` rounds 1–3.

## Review and minimality
Contract review round 1 FAIL (3 major), round 2 FAIL (1 major), round 3 PASS (6 minor, 9 notes; remedied in r4).

## Checkpoints and recovery
Issue session records committed on `factory/readme` and fast-forwarded into `main`.

## Blockers and next action
No blocker. Notes for the delivery: each README statement needs a source (C-05); the logs are JSON lines; the 100-height window is a limit of the client path, not a block rule; run each sim command of the README and the `git ls-files` link check through `proven-check run`; a README statement that R-01..R-06 require and that the code does not support parks the task (§Stop).
Next: `/proven:deliver readme --factory` (the driver starts it).
Resume: `/proven:deliver readme` from a new Opus session in `/Users/romanmiakotin/factory/consensus`.
