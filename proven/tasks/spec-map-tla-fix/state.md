# Task state: spec-map-tla-fix

Status: done
Previous status: in-progress (factory delivery session); ready (factory issue session); planned (plan; no contract; task made by owner answer Q-160)
Last updated: 2026-12-14 (factory delivery session, `/proven:deliver spec-map-tla-fix --factory`)
Plugin version: 3.15.0
Mode: factory, mandate profile r11 (mandate Q-068, Q-069, Q-073; budget Q-081; fuzz times Q-083; checkpoints Q-088; Q-089; design doc Q-138; task Q-160)
Contract: `goal.md` revision 3; approval: mandate r11, issue rule, contract review round 2 (PASS on r2; r3 = r2 plus the round 2 minor remedies and notes only; `review.md`). The owner approved the mandate, not this contract. Answers log Q-161 (coordinator).
Project profile revision / architecture baseline: r11 at commit 2f0021e (in-place edits RAT-201, RAT-206, RAT-207, RAT-208) / accepted (Q-050..Q-053)
Normative input identities: owner answer Q-160; check record `proven/releases/v1.0.0/evidence/oq77-tla-check.md` (commit 2f0021e); spec-map goal r3; contracts revision 22 (no change)
Base commit: 2f0021e (contract base, `main` at the start of the issue session). Delivery base for `evidence.json`: 5ce153d (`main` at the start of the delivery session); `git diff --name-only 2f0021e 5ce153d -- . ':!proven'` is empty, so the two bases have the same code.
Candidate: f95c7a4 (tree 94d2298cb1c4; round 2 code commit; later commits change only `proven/`). Previous candidate: 2e52cac (tree d5a4ff7b8bd9, code commit 43e8567), review round 1 PASS.
Integration checkout/branch: `~/factory/consensus`, branch `factory/spec-map-tla-fix` from `main` 5ce153d. One writer: `proven:integrator` (Sonnet), sequential; no parallel workers (two files, one concern).
Interface contract: the name-map table of `docs/spec-map.md` §"TLA+ specification" as `goal.md` r3 §Interface contracts gives it (kind set `variable`, `action`, `operator`). Accepted with the contract under mandate r11 (RAT-210, RAT-213); no other boundary changes.
ADR: none necessary. The task corrects one document table and its test; no architecture decision changes (ADR-0001, ADR-0003 stay limits, C-04).
Baseline run: by the integrator before the change, `proven-check run spec-map-tla-fix --id BASE --kind baseline --checkout <base worktree> -- go test -race ./...`.
Protected pre-existing changes: `proven/factory/denials.md` and `proven/factory/sessions/*` (driver records; not task files; not staged by this task)
Linked risks: RISK-41 (open; this task is its correction; residual A-01, RAT-209)

## Model confirmation
| Role | Expected | Actual/confirmed | Verification source |
|---|---|---|---|
| Coordinator (issue session) | Opus | claude-opus-5-5 (session model) | driver record in `proven/factory/sessions/` |
| `proven:reviewer` contract review round 1 (a5f6ac51891fdfd70), round 2 (a6ad78433b78db800) | Opus | claude-opus-5-5 (both; `modelsOk: true`) | driver record `proven/factory/sessions/b39329f8-b139-4f4f-8e4e-91977bf65b99.json` |
| Coordinator (delivery session) | Opus | pending (driver) | driver record of this session |

## Next step
Done gate `proven-check task spec-map-tla-fix --gate done`: PASS (0 fail; 1 warn `done.architecture`: the r3 contract predates the section "Architecture changes"; no architecture change). Then: the `proven:integrator` merges `factory/spec-map-tla-fix` into local `main` and runs the smoke set; if the smoke set fails, the task becomes `reopened`. Owner items: OQ-105 (ratification RAT-208..RAT-214), OQ-106 (worktree removal). The v1.0.0 release run repeats on the new trunk commit before OQ-102 opens.

## Work and evidence
- Baseline: `proven-check run spec-map-tla-fix --id BASE --kind baseline --checkout bin/smtf-base -- go test -race ./...` on 5ce153d: exit 0, 20 packages ok, 545 s (`evidence/BASE.log`). "Without CI" rule: the last govulncheck and full end-to-end runs are in the readme-link full regression run of 2026-12-13 19:11Z (less than one day); the regression run of this task runs them again.
- Integrator (`proven:integrator`, agent a90e78260694fa4ac, sequential, in the main checkout): commit 43e8567 changes only `docs/spec-map.md` (TLA+ section) and `docs/specmap_test.go` (`TestSpecMap_TLA`: kind `operator` only for `StartRound`, R-06 (a)–(f)). gofmt, vet, `go test -race ./docs/` clean.
- AC-07 mutants T1..T17 in the temporary worktree `bin/smtf-mut` (not committed): all 17 detected by `TestSpecMap_TLA`; T11 also by `TestSpecMap_References`; control passes. Table: `bin/smtf-mutants.md` (git-ignored); copy to `evidence/` by the clerk before review.
- Coordinator check of the map diff against R-01..R-05 and C-03: rows and text agree with the check record; no hash; link line and other rows unchanged.
- Candidate 2e52cac checks (integrator a4d29ea0ce9aa39ad, a620604d36ee83b7d; `proven-check run`/`regress`, macOS host, Docker Desktop): AC-06 `go test -race -count=1 ./docs/` 0; AC-06-vet 0; AC-06-gofmt 0 (empty); AC-02 `git grep -L MessageProcessing HEAD -- docs/spec-map.md` 0 (the first form `git grep -c` gave the expected exit 1 and was replaced under the same ID); AC-08a `git diff --name-only 2f0021e HEAD -- . :!proven` 0 (two docs files). Regression steps all 0: static 2 s, vuln 2 s, secrets 14 s, test-race 3 s (cached), test-linux 371 s, sim-full 21 s, fuzz 589 s, demo-smoke 156 s, compose-smoke 81 s. Review gate exit 0. No baseline failures.
- Contract approval in `evidence.json` set to `mandate r11` (the form of the other factory tasks); Q-161 is the coordinator log entry, not an owner answer.
- Code review round 1 (reviewer af43fe78902fdab4b): PASS, 0 blocker, 0 major; SMT-D1, SMT-D3 minor and SMT-D4 note go to a repair round 2 (`review.md`). The repair makes a new candidate: related tests, the full regression run and a follow-up review again.
- Repair round 2 (integrator aaaf0f1e70c6d54cd): code commit f95c7a4, 2 lines in `docs/spec-map.md` (SMT-D3, SMT-D4 wording) and 1 line in `docs/specmap_test.go` (SMT-D1: lowercase and joined white space before the R-06 (f) comparison). New mutants T18..T20 and T8, T16, T17 again, all detected; control passes (`evidence/ac07-mutants-round2.md`, raw output). Temporary worktrees `bin/smtf-base`, `bin/smtf-mut`, `bin/smtf-mut2` stay (the driver denies `git worktree remove`; clean trees); removal goes to the owner queue.
- Candidate f95c7a4 checks, same IDs replaced: AC-06, AC-06-vet, AC-06-gofmt, AC-02, AC-08a all exit 0. Regression steps all exit 0: static 3 s, vuln 2 s, secrets 32 s, test-race 4 s, test-linux 452 s (fresh, `-count=1` in the container), sim-full 24 s, fuzz 593 s, demo-smoke 161 s, compose-smoke 76 s (records commit 8a9b4d3).

- Review gate on f95c7a4: exit 0. Code review round 2 (reviewer adee0997033ee4ae5): PASS, 0 blocker, 0 major, 0 minor; notes SMT-E1 (fixed), SMT-E2 (accepted), SMT-E3 (fixed). Recorded with `proven-check set --review PASS --blocker 0 --major 0 --round 2`.
- Records after verification: requirements register (spec-map-tla-fix rows `verified`; F-19, S-07 note), RISK-41 closed (residual RAT-209), release record v1.0.0 notes, answers log Q-162 (coordinator delivery decisions). Ratification: RAT-208..RAT-214 stay `pending` under OQ-105 (open); no new RAT row in delivery.
- Security: N/A as the contract gives (one public document and its test; no asset, boundary or input). gitleaks (step secrets) clean; the public-text and hex checks pass.
- Specification: `docs/spec-map.md` is the current specification of F-19 and agrees with the candidate. No runbook, alert or SLO applies (no operated service).

- Merge into the trunk (integrator a0464164c4f4e01a8): `git merge --ff-only factory/spec-map-tla-fix` on `main`, so `main` 5693c96 has exactly the tree of the branch. Smoke set on `main`: `go build ./...` 0; `go vet ./...` 0; `go test -count=1 -run 'Scenario|Determinism|TestSmokeSeed42|TestSF_AC01a' ./internal/sim/...` 0; `make demo-smoke` 2. The failure was `TestDemoSmoke` at `e2e/demo_test.go:226`, "validator 3 log has no byzantine_start line with behavior double-vote".
- Smoke failure analysis (integrator a44b271276b5f7177): one repeat of `make demo-smoke` on 5693c96 gave exit 0 (log `bin/smtf-demo-smoke-repeat.log`, not tracked). Cause: line 225 reads the validator 3 log one time without `waitFor`; validator 3 starts after a random 0–3 s delay (`demo_test.go:174-183`) and writes `byzantine_start` after its listeners open (`cmd/byznode/main.go:130`). The defect is in the demo test, which existed before this task. This task did not change it, and C-02 does not let it change it. The same code passed `make demo-smoke` on the candidate two times (REG.demo-smoke on e85e727 and on f95c7a4). New risk RISK-46; owner decision OQ-107 (test-only repair task).
- Decision (coordinator, Q-163): the status stays `done`, not `reopened`. The merge was a fast-forward, so it changed no code. The failure is a random failure of a test from before this task, and the repeat passed. A `reopened` task cannot repair it in its scope (C-02), so a new delivery would only repeat. The owner sees this in the report and in OQ-107.

## History
- 2026-12-14 — factory issue session: contract r1 draft; contract review round 1 CHANGES_REQUIRED (SMT-C-01 major); r2; round 2 PASS; r3 `ready`; RAT-208..RAT-214, OQ-105, Q-161.
