# Task state: demo

Status: in-progress
Previous status: ready (issue session, contract r3)
Previous status: planned (plan; no contract)
Last updated: 2026-12-13 (factory delivery session 1, `/proven:deliver demo --factory`)
Plugin version: 3.15.0
Mode: factory, mandate profile r10 (mandate Q-068, Q-069, Q-073; budget Q-081; fuzz times Q-083; checkpoints Q-088; Q-089)
Contract: `goal.md` revision 3; approval: mandate r10, issue rule, contract review round 2 (PASS on r2; r3 = r2 plus the round 2 minor remedies and notes only; `review.md`). The owner approved the mandate, not this contract.
Project profile revision / architecture baseline: r10 / accepted (Q-050..Q-053)
Normative input identities: contracts.md r21 (C2 §Sync, C6, C7 and C7 note r21, C9; the delivery adds a C7 note r22, A-06); ADR-0001, ADR-0002 r4, ADR-0003 r2, ADR-0008 r2 (no change); threat model r14 (T-17, T-18, T-27 text written before the code, RAT-178, Q-131)
Base commit: 7e35dbb20464dd26badc0f3c6c0ecf8cb3218636 (`main` at the start of delivery; code outside `proven/` equals 4088230 and the client-api candidate cebecbe)
Candidate: e4e0789 (code commit 9728af8 = review round 2 test remedies on dec73fd; later commits change only `proven/`)
Previous candidate: 452b7b0 (code dec73fd; review round 2 PASS, full regression run pass; superseded by the round 2 remedies)
Previous candidate: 36735d7 (code cfac8b8; review round 1 PASS/PASS, full regression run pass; superseded by the round 1 remedies)
Machine record: `evidence.json` (base and contract recorded with `proven-check set`)
Candidate identity exclusions: none
Integration checkout/branch: `/Users/romanmiakotin/factory/consensus`, branch `factory/demo` from `main` 7e35dbb
Protected pre-existing changes: `proven/factory/denials.md` and `proven/factory/sessions/*` (driver records; not task files; not staged by this task)
Linked risks: RISK-35, RISK-36, RISK-39, RISK-40, RISK-11, RISK-33 (see goal r3 §Risks)

## Model confirmation
| Role | Expected | Actual/confirmed | Verification source |
|---|---|---|---|
| Coordinator and contract reviewers (issue session eb104da2) | Opus | confirmed (coordinatorOk true; no subagent with ok false) | driver record `proven/factory/sessions/eb104da2-57bc-4802-9308-ca0d96c0744a.json` |
| Coordinator (delivery session 1, this one) | Opus | pending (driver) | driver record |
| Workers and reviewers of delivery session 1 | per profile | pending (driver) | driver record |

## Current design and decisions
No new ADR: `cmd/byznode` is a named binary in ADR-0003 r2; compose keeps ADR-0008 r2 (one named volume per node). No architect session: the goal r3 interface contracts (accepted under the mandate with the contract) fix each new boundary; the remaining choices are delegated implementation choices (goal §Delegated choices).

## Interface contracts
`goal.md` r3 §Interface contracts (accepted with the contract under the mandate). Threat model r14 written before the code. The C7 note r22 in `contracts.md` is written by the coordinator after the code shows the final `keygen` option (A-06).

## Work assignment
| Worker | Agent | Checkout | Owned paths | ACs | Base |
|---|---|---|---|---|---|
| W1 (sequential) | `proven:integrator` | `/Users/romanmiakotin/factory/consensus`, branch `factory/demo` | `cmd/byznode/`, `cmd/node/`, `cmd/consensusctl/`, `internal/runtime/` (wrap option only), `internal/archtest/`, `e2e/`, `Makefile`, `Dockerfile`, `docker-compose.yml`, `.dockerignore`, `proven/tasks/demo/evidence*`, `proven/tasks/demo/evidence-notes/` | AC-01..AC-11; AC-06 first | 7e35dbb |

Sequential work: the slices share `e2e/` helpers, the `Makefile` and the Dockerfile; parallel workers give no benefit.

## Evidence
Baseline run: assigned to W1 (`proven-check run demo --id BASE --kind baseline -- go test -race ./...`). The "Without CI" rule: the last `make vuln` and full e2e runs are in the client-api full regression run of 2026-12-13 (`proven/tasks/client-api/evidence.json`, less than one day old).

W1 results (code commit cfac8b8): baseline `proven-check run demo --id BASE --kind baseline -- go test -race ./...` exit 0 on 7ea9d77. AC-06 passed twice with the 1 s default (H_k 3/4, H_r 9/10, D 10 s, (c) 7.6 s/5.6 s, (d) 10.2 s/6.2 s, 5 `source=sync` lines each; `evidence-notes/ac06.md`): RISK-35 has measured evidence, no park. Development runs: `go test -race ./...` exit 0 (47 s), `make demo-smoke` pass (142 s), `make compose-smoke` pass (72 s, 78 s, warm Docker cache). RISK-33 data: 18–20 Evidence items per honest node after about 16 s; honest logs 20–22 KB (`evidence-notes/demo-run.md`).
AC-10 mutants M1..M13: all killed (`evidence-notes/mutants.md`, commit 36735d7). Mutant worktrees `.claude/worktrees/demo-mut-1` (holds the uncommitted M6 file `internal/runtime/mut6.go`) and `.claude/worktrees/demo-mut-2` (clean), both detached at cfac8b8; the owner removes them (deletion is denied to agents).
Full regression run on candidate 36735d7 (recorded at 9f67797, code = cfac8b8): `proven-check regress demo`, all 9 steps exit 0 — static 1.5 s, vuln 1.7 s, secrets 5.9 s, test-race 2.3 s (Go test cache), test-linux 271 s, sim-full 11.6 s, fuzz 588 s, demo-smoke 146 s, compose-smoke 76 s; macOS host, Docker Desktop, Go 1.27.5. C-08 sum (demo-smoke + compose-smoke + sim-full) 233.6 s ≤ 15 min. Note: the clerk ran an extra `go test -race ./...` in the same checkout during fuzz and demo-smoke; the steps still passed (durations can include that load). Review gate `proven-check task demo --gate review` exit 0. Evidence package `review-evidence/round1/` (commit 8b9fed5).
Contracts r22: C7 note (revision 22) written by the coordinator from the delivered flags and messages (RAT-175).

## Review and minimality
Contract review round 1 FAIL (3 major), round 2 PASS (12 minor, 5 notes; remedied in r3). No code review yet.

## Checkpoints and recovery
Issue session records committed on `main`. Delivery branch `factory/demo` made from 7e35dbb.

## Blockers and next action
No blocker. Next: W1 does AC-06 first (RISK-35), then the other slices.
Resume: `/proven:deliver demo` from a new Opus session in `/Users/romanmiakotin/factory/consensus`.
