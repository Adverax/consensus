# Task state: demo

Status: done
Previous status: in-progress (factory delivery session 1)
Previous status: ready (issue session, contract r3)
Previous status: planned (plan; no contract)
Last updated: 2026-12-13 (factory delivery session 1, `/proven:deliver demo --factory`)
Plugin version: 3.15.0
Mode: factory, mandate profile r10 (mandate Q-068, Q-069, Q-073; budget Q-081; fuzz times Q-083; checkpoints Q-088; Q-089)
Contract: `goal.md` revision 3; approval: mandate r10, issue rule, contract review round 2 (PASS on r2; r3 = r2 plus the round 2 minor remedies and notes only; `review.md`). The owner approved the mandate, not this contract. No change of the contract during delivery.
Project profile revision / architecture baseline: r10 / accepted (Q-050..Q-053)
Normative input identities: contracts.md r22 (C7 note r22 added by this task, RAT-175, Q-132; C1..C6, C8..C11 text unchanged); ADR-0001, ADR-0002 r4, ADR-0003 r2, ADR-0008 r2 (no change); threat model r14 (T-17, T-18, T-27 text written before the code, RAT-178, Q-131)
Base commit: 7e35dbb20464dd26badc0f3c6c0ecf8cb3218636 (`main` at the start of delivery)
Candidate: e4e0789 (code commit 9728af8; later commits change only `proven/`)
Previous candidate: 452b7b0 (code dec73fd; review round 2 PASS; superseded by the round 2 test remedies)
Previous candidate: 36735d7 (code cfac8b8; review round 1 PASS/PASS; superseded by the round 1 test remedies)
Machine record: `evidence.json` (BASE baseline run; REG.* full regression steps on the candidate; review PASS round 3); `proven-check task demo --gate done` exit 0
Candidate identity exclusions: none
Integration checkout/branch: `/Users/romanmiakotin/factory/consensus`, branch `factory/demo` from `main` 7e35dbb; merge into `main` by `proven:integrator` after this record
Protected pre-existing changes: `proven/factory/denials.md` and `proven/factory/sessions/*` (driver records; not staged by this task); untracked scratch file `proven/tasks/demo/evidence-notes/e2e_head.tmp` (not a task record; agents cannot delete files; the owner removes it)

## Model confirmation
| Role | Expected | Actual/confirmed | Verification source |
|---|---|---|---|
| Coordinator and contract reviewers (issue session eb104da2) | Opus | confirmed (coordinatorOk true; no subagent with ok false) | driver record `proven/factory/sessions/eb104da2-57bc-4802-9308-ca0d96c0744a.json` |
| Coordinator (delivery session 1, this one) | Opus | pending (driver) | driver record |
| Workers (integrator ×4, clerk ×3) and reviewers (×4) of delivery session 1 | Sonnet / Opus per profile | pending (driver) | driver record |

## Current design and decisions
No new ADR and no architect session: `cmd/byznode` is a named binary in ADR-0003 r2; compose keeps ADR-0008 r2 (one named volume per node); the goal r3 interface contracts fix each new boundary. Delivery decisions: Q-131 (threat model r14), Q-132 (contracts r22; AC-06 D = 15 s inside A-05).

## Interface contracts
- `goal.md` r3 §Interface contracts (accepted with the contract under the mandate).
- `proven/architecture/contracts.md` revision 22, "C7 note (revision 22)": `byznode` flags, HTTP rule, start line; `keygen --host-prefix`, `--volumes` and the rerun rule; compose key service; two images (RAT-175). The candidate agrees (reviews rounds 1–3).
- Threat model revision 14: T-17, T-18, T-27 (RAT-178).

## Acceptance evidence (candidate e4e0789; full regression run recorded at 279c875 = code 9728af8; macOS, Docker Desktop, Go 1.27.5)
| AC | Test / evidence | Result |
|---|---|---|
| AC-01 | `TestDemo_AC01_MakeDemo` in `make demo-smoke` (real `make demo`, default ports) | pass (REG.demo-smoke) |
| AC-02..AC-05 | `TestDemoSmoke` (byznode at index 3; detection, Evidence verify, progress, put/get/load, agreement and state hash) | pass (REG.demo-smoke) |
| AC-06 | `TestDemoAC06_KillRestartCatchUp`, default 1 s pause, D = 15 s | pass; H_k 4, H_r 14, (c) 9.9 s, (d) 12.2 s after (c), 9 `source=sync` (REG.demo-smoke; `evidence-notes/ac06.md`) |
| AC-07 | `TestComposeSmoke` in `make compose-smoke` (Docker only on the host) | pass (REG.compose-smoke) |
| AC-08 | `internal/archtest` (`cmd/node`, `cmd/byznode`, `cmd/consensusctl`, `internal/runtime` rows) | pass (REG.test-race, REG.test-linux) |
| AC-09 | `proven-check regress demo`: static, vuln, secrets, test-race, test-linux, sim-full, fuzz, demo-smoke, compose-smoke | all 9 steps exit 0; C-08 sum 241.9 s ≤ 15 min |
| AC-10 | Mutants M1..M14 and M4 r3 | all killed (`evidence-notes/mutants.md`) |
| AC-11 | `cmd/byznode` and `cmd/node` HTTP rule tests | pass (REG.test-race, REG.test-linux) |
Known gap (goal r3): the A-03 client-step failure path of `make demo` has no automated test; review round 1 read the recipe and found the A-03 behavior.
Security: T-17, T-18, T-27 negative tests (AC-01 (a)(h), AC-07 (d)(e)(f)(j), AC-08, AC-11) kill the security mutants M4, M5, M6, M9, M11, M13, M14; security tooling (staticcheck, vet, govulncheck, gitleaks) clean in each regression run. Not applicable: TB-2, TB-5 code (no change); ASVS (Q-022); hosting and rollout (no staging).
Baseline: `proven-check run demo --id BASE --kind baseline -- go test -race ./...` exit 0 on 7ea9d77 (= base 7e35dbb outside `proven/`). No failure came from the baseline.

## Review and minimality
Contract review: round 1 FAIL, round 2 PASS. Code review: round 1 general PASS and security PASS (7 minor), round 2 PASS (3 minor), round 3 PASS (1 note), all on the full candidate chain; minor findings remedied in test code; kept notes in `review.md`. Reviewers found the diff minimal; one small generalization kept and documented (`--host-prefix` without `--volumes`, DM-R1-09).

## Checkpoints and recovery
All records committed on `factory/demo`. Worktrees left for the owner to remove (deletion denied to agents): `.claude/worktrees/demo-mut-1` (uncommitted M6 file), `demo-mut-2` (clean), `demo-mut-3` (uncommitted M14 import), `demo-mut-4` (uncommitted M4 change); all detached; no product work in them.

## Blockers and next action
No blocker. Merged into `main` as 5b39d15 (`--no-ff`; code on `main` equals the candidate code 9728af8). Smoke set on `main` passed: build, vet, sim S-F1..S-F6 seed 42, determinism pair (seed 7, equal digests), `make demo-smoke` (`evidence-notes/smoke-main/summary.md`, commit a569313).
Resume: `/proven:deliver demo` from a new Opus session in `/Users/romanmiakotin/factory/consensus`.
