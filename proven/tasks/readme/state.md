# Task state: readme

Status: in-progress
Previous status: ready (factory issue session, goal r4)
Previous status: planned (plan; no contract)
Last updated: 2026-12-13 (factory delivery session, `/proven:deliver readme --factory`)
Plugin version: 3.15.0
Mode: factory, mandate profile r10 (mandate Q-068, Q-069, Q-073; budget Q-081; fuzz times Q-083; checkpoints Q-088; Q-089)
Contract: `goal.md` revision 4; approval: mandate r10, issue rule, contract review round 3 (PASS on r3, commit dd9d7ad; r4 = r3 plus the round 3 minor remedies and notes only; `review.md`). The owner approved the mandate, not this contract.
Project profile revision / architecture baseline: r10 / accepted (Q-050..Q-053)
Normative input identities: contracts.md r22 (§C1 inv. 1, C2, C3, C4, C6, C7 with notes r21 and r22, C8; no change by this task); ADR-0002, ADR-0003 (no change); threat model (T-18, T-27; no change); plan carried checks RAT-68 (readme part), RAT-98; RISK-16, RISK-31, RISK-34
Base commit: 1d7e553 (`main`; code outside `proven/` = spec-map candidate 56599c9; `git diff --stat 56599c9 1d7e553 -- . ':!proven'` is empty)
Candidate: none (work in progress)
Machine record: `evidence.json` (base 1d7e553, contract 4, approval "mandate r10")
Candidate identity exclusions: none
Integration checkout/branch: `/Users/romanmiakotin/factory/consensus`, branch `factory/readme` (from `main` 10c7d21)
Protected pre-existing changes: `proven/factory/denials.md` and `proven/factory/sessions/*` (driver records; not task files; not staged by this task); untracked `proven/tasks/demo/evidence-notes/e2e_head.tmp` (OQ-76)
Linked risks: RISK-42 (open; reduce: the README check), RISK-31 (open; R-05 (d)), RISK-16 (accepted residual; R-01, R-05 (e)), RISK-34 (open; R-05 (i))

## Model confirmation
| Role | Expected | Actual/confirmed | Verification source |
|---|---|---|---|
| Coordinator (issue session ea13c853) | Opus | claude-opus-5-5 | driver record `proven/factory/sessions/ea13c853-700e-4172-b072-2f8f0d2a9967.json` (coordinatorOk true) |
| `proven:reviewer` contract review rounds 1–3 (a3d1779d34e83a438, a122f6053f4ea9c81, af98216efe3d306e6) | Opus | claude-opus-5-5 (each) | same driver record (modelsOk true) |
| Coordinator (delivery session) | Opus | pending (driver) | driver record |
| `proven:integrator` (delivery) | Sonnet | pending (driver) | driver record |

## Current design and decisions
No architect session: the contract fixes the sections, the check rules and the scope; the task adds one public document and one test-only check, with no boundary, data or security decision. No ADR (no important decision). Mandate decisions A-01..A-05, A-07..A-09 (RAT-185..RAT-192), pending ratification.

## Interface contracts
`goal.md` §Interface contracts (accepted with the contract under the mandate): the six required level-2 sections of `README.md` in a fixed order. No change of C1..C11, the CLI, the HTTP API, the logs or the `make` targets.

## Work assignment
One sequential writer (no parallel work: one document and one check that reads it).
| Worker | Model | Checkout | Owned write paths | ACs |
|---|---|---|---|---|
| `proven:integrator` | Sonnet | `/Users/romanmiakotin/factory/consensus`, branch `factory/readme`, base 1d7e553 | `README.md`, new `docs/readme_test.go`, `proven/tasks/readme/evidence/`, `proven/tasks/readme/evidence-notes/`, `evidence.json` and `runs.jsonl` through `proven-check run` only | AC-01..AC-07, AC-09, AC-10 |

Baseline evidence plan: the base code equals spec-map candidate 56599c9, whose full regression run (9/9 steps exit 0, 2026-12-13, including `make vuln`, `demo-smoke`, `compose-smoke`) is recorded in `proven/tasks/spec-map/evidence.json`; tools and plugin version did not change. The rule "Without CI" is satisfied by these runs (less than one day). The task still records its own baseline run `BASE` (`go test -race ./...` on the base).

## Evidence
None yet.

## Review and minimality
Contract review round 1 FAIL (3 major), round 2 FAIL (1 major), round 3 PASS (6 minor, 9 notes; remedied in r4). Code review: not started.

## Checkpoints and recovery
Issue session records committed on `factory/readme` and fast-forwarded into `main` (10c7d21).

## Blockers and next action
No blocker. Next: integrator writes the README and the check, runs the baseline and the AC-05 (c), AC-07 (i), AC-09 records and the mutants.
Resume: `/proven:deliver readme` from a new Opus session in `/Users/romanmiakotin/factory/consensus`.
