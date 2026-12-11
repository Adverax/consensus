# Task state: kv-app

Status: in-progress
Previous status: ready (goal r4, factory issue session)
Previous status: planned (OQ-48 answered by the owner, Q-094: C2 revision with `App.Execute` and `App.Get`)
Previous status: parked (OQ-48)
Previous status: planned (plan, factory readiness)
Last updated: 2026-12-11 (factory delivery session, `/proven:deliver kv-app --factory`)
Plugin version: 3.15.0
Mode: factory, mandate profile r10 (mandate Q-068, Q-069, Q-073; budget Q-081; fuzz times Q-083; checkpoints Q-088)
Contract: `goal.md` revision 4, ready; approval: mandate r10, issue rule, contract review round 2 (PASS on r3; r4 = round 2 minor remedies only); `review.md`. The owner approved the mandate and the C2 behavior change (Q-094), not this contract.
Project profile revision / architecture baseline: r10 / accepted (Q-050..Q-053)
Normative input identities: contracts.md r16 (C2 App port r16 per Q-094, RAT-50; C1, C3, C4, C10 unchanged; C6); threat model r9 (T-11, T-21); skeleton.md §Proposed task sequence row 7; ADR-0002, ADR-0003 r2, ADR-0004 r4, ADR-0006 r6; `proven/plan.md` §Carried checks (RAT-49, RAT-58)
Base commit: f6cdeec (`main` at delivery start; code outside `proven/` = chain-commit candidate a4fd09b, `git diff --stat a4fd09b f6cdeec -- . ':!proven'` is empty; recorded with `proven-check set --base`)
Candidate: none
Machine record: `evidence.json` (base f6cdeec, contract 4, approval "mandate r10")
Candidate identity exclusions: none
Integration checkout/branch: `/Users/romanmiakotin/factory/consensus`, branch `factory/kv-app` from `main` f6cdeec
Protected pre-existing changes: `proven/factory/` driver records (not task paths; untracked `proven/factory/sessions/8f5bf947-….json` belongs to the driver)
Linked risks: RISK-26 (occurred; owner response Q-094 applied in contracts.md r16), RISK-23 (open; test time, A-05)

## Model confirmation
| Role | Expected | Actual/confirmed | Verification source |
|---|---|---|---|
| Coordinator (issue session) | Opus | claude-opus-5-5 | driver record `proven/factory/sessions/8f5bf947-49c0-4225-877d-059ea6bb0a2c.json` (coordinatorOk true) |
| Contract reviewer (rounds 1, 2) | Opus | claude-opus-5-5 (2 agents) | same driver record (modelsOk true) |
| Coordinator (this delivery session) | Opus | pending (driver) | driver session record |
| `proven:integrator` (code and tests) | Sonnet | pending (driver) | driver session record |
| `proven:reviewer` (code review) | Opus | pending (driver) | driver session record |

## Current design and decisions
C2 App port revision 16 (`Execute`, `Get`): behavior by the owner (Q-094), text and Go form accepted (mandate), RAT-50. Assumptions A-01..A-07 (RAT-51..RAT-57). Carried checks to mempool, byzantine-nodes and tcp-transport (RAT-58). No ADR: the contract, A-01, A-02 and ADR-0002/0003/0004/0006 settle the design; no new boundary, dependency or persistence decision. No architect session: the goal fixes the port, the encodings and the hash form; the work is in `internal/app`, `internal/node`, `internal/sim`, `internal/runtime` only.

## Interface contracts
C2 r16 `App` port (contracts.md §"C2 App port (revision 16)", accepted r16); transaction encoding and limits (goal r4 A-01, RAT-51); state hash form (goal r4 A-02, RAT-52). No other boundary changes (no wire frame, storage, CLI, HTTP or C1 change).

## Security
Threat model r9: T-11 (StateHash after execution, application rules) — AC-08, AC-17; T-21 (fuzz transaction decoder) — AC-01, AC-13. No new trust boundary, asset or untrusted input beyond the threat model (TB-1 block transaction lists already in T-11). ASVS not applicable (Q-022). Not applicable here: injection, authn/authz, SSRF, LLM, data exposure (no secrets or personal data in the app state), path traversal (key alphabet A-01 excludes `/`), deserialization other than the A-01 decoder (covered).

## Work assignments
| Worker | Model | Checkout / branch | Owned paths | ACs | Depends on |
|---|---|---|---|---|---|
| `proven:integrator` #1 | Sonnet | main checkout, `factory/kv-app` | `internal/app/**`, `internal/node/**`, `internal/sim/**`, `internal/runtime/**`, `cmd/**` (only stub wiring), `Makefile` (fuzz target list only), test files in those packages, `test/e2e` (AC-14 assertion only) | AC-01..AC-17 | base f6cdeec |
Sequential: one worker. Reason: the node tests (AC-07..AC-11) need the key-value application; a split saves little and adds an integration step.

## Evidence
Baseline: the full regression run of chain-commit on a4fd09b (`proven/tasks/chain-commit/evidence.json`, REG.* items, 2026-12-11) has the same executable inputs as base f6cdeec (empty diff outside `proven/`); tools unchanged in this clone. Without CI: last `make vuln` and e2e runs are from that run (< 1 day). Baseline items in this record: to be run by the integrator (`BASE`, `BASE.check`).

## Review and minimality
Contract review: round 1 FAIL on r2 (3 major), round 2 PASS on r3; r4 = round 2 minor remedies (`review.md`). Code review: not started.

## Checkpoints and recovery
Durable records: `goal.md` r4, `review.md`, `design-note.md`, this file, `evidence.json`; branch `factory/kv-app`.

## Blockers and next action
None. Next: integrator #1 makes the candidate.
