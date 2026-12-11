# Task state: mempool

Status: in-progress
Previous status: ready (goal r4, factory issue session)
Previous status: planned (plan, factory readiness)
Last updated: 2026-12-11 (factory delivery session, `/proven:deliver mempool --factory`)
Plugin version: 3.15.0
Mode: factory, mandate profile r10 (mandate Q-068, Q-069, Q-073; budget Q-081; fuzz times Q-083; checkpoints Q-088)
Contract: `goal.md` revision 4, ready; approval: mandate r10, issue rule, contract review round 3 (PASS on r3; r4 = round 3 minor remedies only); `review.md`. The owner approved the mandate, not this contract.
Project profile revision / architecture baseline: r10 / accepted (Q-050..Q-053)
Normative input identities: contracts.md r16 (C2 node methods row, ingress, commit path, restart; C4 `Tx` and body layouts; C8; C1, C3, C10 unchanged); threat model r9 (T-31, T-21); skeleton.md §Proposed task sequence row 8; ADR-0002, ADR-0003 r2, ADR-0006 r6; `proven/plan.md` §Carried checks (RAT-58 in; RAT-68 out); kv-app goal r4 (A-01, AC-05); message-validation goal r4 (R-02, AC-05)
Base commit: 233aef7 (`main` at delivery start; code outside `proven/` = kv-app code fca660a, `git diff --stat fca660a 233aef7 -- . ':!proven'` is empty; recorded with `proven-check set --base`)
Candidate: none
Machine record: `evidence.json` (base 233aef7, contract 4, approval "mandate r10")
Candidate identity exclusions: none
Integration checkout/branch: `/Users/romanmiakotin/factory/consensus`, branch `factory/mempool` from `main` 233aef7
Protected pre-existing changes: `proven/factory/` driver records (`denials.md` modified, untracked `proven/factory/sessions/*.json`); not task paths, not committed by this task. Nested worktrees `bin/c04-base`, `bin/c04-cand` (kv-app, ignored `bin/`) stay.
Linked risks: RISK-21 (open; AC-10 replacement rule, AC-13 pause), RISK-23 (open; test time, A-07), RISK-11 (open; AC-13)

## Model confirmation
| Role | Expected | Actual/confirmed | Verification source |
|---|---|---|---|
| Coordinator (issue session) | Opus | claude-opus-5-5 | driver record `proven/factory/sessions/d3eb0eb8-d76f-4b34-a784-1b64f26f9a33.json` (coordinatorOk true) |
| Contract reviewer (rounds 1, 2, 3) | Opus | claude-opus-5-5 (3 agents) | same driver record (modelsOk true) |
| Coordinator (this delivery session) | Opus | pending (driver) | driver session record |
| `proven:integrator` (code and tests) | Sonnet | pending (driver) | driver session record |
| `proven:reviewer` (code review) | Opus | pending (driver) | driver session record |

## Current design and decisions
Mandate decisions RAT-59..RAT-68 (goal r4). No architect session and no ADR: the goal fixes the `SubmitTx` Go form, the sentinels, the check order, the pool limits (A-01), the selection and error path (A-02), the window (A-03, A-04), the commit step position (A-08) and the sim workload (A-05). The package `internal/mempool` is in ADR-0003. The internal form of the pool is delegated to the implementer (goal §Delegated choices). No new boundary, dependency or persistence decision.

## Interface contracts
`SubmitTx` Go form and results (goal r4 §Interface contracts, RAT-59); transaction hash A-06 (RAT-59); C8 digest record for the workload option only (RAT-64); sim workload option as a test interface of `internal/sim` (A-05). No wire frame, storage, C1, C2, C3, C4, C6, C7 or C10 change (C-01).

## Security
Threat model r9: T-31 (no relay of relayed transactions, dedupe, limits) — AC-03, AC-04, AC-05, AC-07, AC-12; T-21 (malformed transaction) — AC-02, AC-04 (b). No new trust boundary, asset or untrusted input beyond TB-1 and TB-4 of the threat model. ASVS not applicable (Q-022).

## Work assignments
| Worker | Model | Checkout / branch | Owned paths | Acceptance IDs | Status |
|---|---|---|---|---|---|
| `proven:integrator` (1) | Sonnet | main checkout, `factory/mempool` from 233aef7 | `internal/mempool/`, `internal/node/`, `internal/sim/`, `internal/runtime/` tests, `internal/archtest/` if needed | AC-01..AC-14, AC-16; baseline runs | started |

Sequential work: one writer. Reason: the parts (pool, node use, sim workload, runtime test) share `SubmitTx` and the node; parallel work gives no benefit at this size.

## Checks
None yet.

## Blockers and next action
None. Next: integrator gives the candidate with checks; then review gate.
