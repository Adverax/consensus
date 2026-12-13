# Task state: client-api

Status: in-progress
Previous status: ready (issue session, goal r5)
Previous status: planned (plan; no contract)
Last updated: 2026-12-13 (factory delivery session, `/proven:deliver client-api --factory`)
Plugin version: 3.15.0
Mode: factory, mandate profile r10 (mandate Q-068, Q-069, Q-073; budget Q-081; fuzz times Q-083; checkpoints Q-088; Q-089)
Contract: `goal.md` revision 5; approval: mandate r10, issue rule, contract review round 4 (PASS on r4; r5 = r4 plus the round 4 minor remedies and notes only; `review.md`). The owner approved the mandate, not this contract.
Project profile revision / architecture baseline: r10 / accepted (Q-050..Q-053)
Normative input identities: contracts.md r21 (written in this session from goal r5 A-11; r20 before); ADR-0001, ADR-0002 r4, ADR-0003 r2; threat model (T-18..T-22, T-31; no change); mempool goal r4; kv-app goal r4 (A-01); evidence goal r3 (A-04, A-07)
Base commit: 100c7bc0aaaa5b8b8c1cb202dedf2176be4fab96 (`main`; the code outside `proven/` is the same as cd9e16d and as merge 47a7e11 of mass-runner candidate fdae441: `git diff --stat cd9e16d 100c7bc -- . ':!proven'` is empty)
Candidate: none (work in progress)
Machine record: `evidence.json` (base 100c7bc, contract 5, approval "mandate r10")
Candidate identity exclusions: none
Integration checkout/branch: `/Users/romanmiakotin/factory/consensus`, branch `factory/client-api` from `main` 100c7bc
Protected pre-existing changes: `proven/factory/denials.md` and `proven/factory/sessions/*` (driver records; not task files; not staged by this task)
Linked risks: RISK-28 (open; response R-11, A-07, AC-12), RISK-39 (open; reduce, A-12), RISK-11 (open; real-TCP ACs), RISK-33 (open; owner at the release gate), RISK-23, RISK-30

## Model confirmation
| Role | Expected | Actual/confirmed | Verification source |
|---|---|---|---|
| Coordinator (issue session d8ce314c) | Opus | claude-opus-5-5 | driver record `proven/factory/sessions/d8ce314c-18d4-4517-899f-5dde2409ecf1.json` (coordinatorOk, modelsOk true) |
| `proven:reviewer` contract review rounds 1–4 (ad1cf2b7510b8e4f0, ada298b8d741589aa, a05197b318c4eb789, ac568c52adfecad47) | Opus | claude-opus-5-5 (each) | same driver record |
| Coordinator (this delivery session) | Opus | pending (driver) | driver record |
| Workers and reviewers of this session | per profile | pending (driver) | driver record |

## Current design and decisions
No ADR and no architect session: `goal.md` r5 fixes the Go forms, status codes, problem members, CLI arguments, the `Tx` queue form (A-07) and the loop request rule; the delegated choices (goal §Delegated choices) are implementation details. The changes stay in `internal/api`, `internal/runtime`, `internal/node` (`Query`), `internal/transport` (`Tx` queue), `cmd/node` (server constructor) and `cmd/consensusctl`; no new package, no dependency; ADR-0001, ADR-0002 r4 and ADR-0003 r2 are sufficient. Mandate decisions A-01..A-12 (RAT-156..RAT-167) and the carried check to demo (RAT-168), pending ratification.

## Interface contracts
`goal.md` §Interface contracts (accepted with the contract under the mandate). Written into `proven/architecture/contracts.md` as revision 21 in this session (A-11, RAT-166): "C2 node method `Query` (revision 21)", "C6 clarifications (revision 21)", "C7 note (revision 21)". No change of the C1, C2, C3, C4 or C10 text.

## Work plan (dependencies and owners)
| Worker | Agent | Checkout / branch | Owned write paths | ACs | Depends on |
|---|---|---|---|---|---|
| W1 transport | `proven:implementer` | isolated worktree from `main` 100c7bc | `internal/transport/**` | AC-12 (a), (c); R-11 | none |
| W2 CLI | `proven:implementer` | isolated worktree from `main` 100c7bc | `cmd/consensusctl/**` | AC-10, AC-11 (a)–(d), (f1), (f2); R-09, R-10 | C6/C7 r21 only (no Go dependency on W3) |
| W3 integration | `proven:integrator` | `/Users/romanmiakotin/factory/consensus`, `factory/client-api` | `internal/api/**`, `internal/runtime/**`, `internal/node/**`, `cmd/node/**`, `Makefile`, the C-02 setup-only test changes; then merges W1 and W2 | baseline run; AC-01..AC-09, AC-13, AC-17, AC-18; then AC-11 (e), AC-12 (b) | W1, W2 for the merge |
Shared resources: test ports are `127.0.0.1:0` (ephemeral); AC-10 (f) uses port 27000 only when free. The coordinator owns `proven/`.

## Evidence
Without CI: the last full regression run (vuln, e2e: demo-smoke, compose-smoke) is mass-runner candidate fdae441, 2026-12-13 (`proven/tasks/mass-runner/evidence.json`), less than one day ago; no extra start run.
Baseline run: W3 runs `go test -race ./...` on the base before code changes (kind baseline).

Final gate: full regression run `proven-check regress client-api` (delivery)
Threat model entries covered and updates: T-18 (C-05), T-19 (AC-03, AC-04), T-20 (AC-03, AC-17), T-21 (AC-03, AC-13), T-22 (AC-07), T-31 (AC-12); no threat model change
Security tooling results vs thresholds and exceptions: delivery

## Review and minimality
Contract review rounds 1–3 FAIL (4, 2, 1 major), round 4 PASS (3 minor, 2 notes; remedied in r5). Code review: not yet.

## Checkpoints and recovery
Issue session records committed on `main` (100c7bc). Delivery branch `factory/client-api`.

## Blockers and next action
No blocker. Next: W1, W2, W3 start.
Resume: `/proven:deliver client-api` from a new Opus session in `/Users/romanmiakotin/factory/consensus`.
