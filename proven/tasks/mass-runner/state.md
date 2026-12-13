# Task state: mass-runner

Status: done
Previous status: in-progress (delivery session 1, 2026-12-13)
Previous status: ready (issue session, 2026-12-13)
Previous status: planned (plan; no contract)
Last updated: 2026-12-13 (delivery session 1, `/proven:deliver mass-runner --factory`)
Plugin version: 3.15.0
Mode: factory, mandate profile r10 (mandate Q-068, Q-069, Q-073; budget Q-081; fuzz times Q-083; checkpoints Q-088; Q-089)
Contract: `goal.md` revision 3; approval: mandate r10, issue rule, contract review round 2 (PASS on r2; r3 = r2 plus the round 2 minor remedies and notes only; `review.md`). The owner approved the mandate, not this contract.
Project profile revision / architecture baseline: r10 / accepted (Q-050..Q-053)
Normative input identities: contracts.md r20 (no change, C-01); ADR-0002 r4; ADR-0003 r2; skeleton.md DRV-23, §Test strategy, row 16; threat model (no change); invariants goal r3; byzantine-nodes goal r6; mempool goal r4
Base commit: b1f070717eab0ac99e166cee7aa9b2391f80aa4f (`main`; code outside `proven/` = dc82786, empty `git diff --stat dc82786 b1f0707 -- . ':!proven'`)
Candidate: fdae441 (code commit on `factory/mass-runner`, tree e4867c13; 14 paths from the base, all in C-02; earlier candidate 8880c37)
Machine record: `evidence.json` (base, contract 3, approval "mandate r10", candidate fdae441)
Candidate identity exclusions: none
Integration checkout/branch: `/Users/romanmiakotin/factory/consensus`, branch `factory/mass-runner` from `main` b1f0707
Protected pre-existing changes: `proven/factory/denials.md` and `proven/factory/sessions/*` (driver records; not task files; not staged by this task)
Linked risks: RISK-13 (open; response R-04, AC-04), RISK-37 (open, monitor), RISK-38 (open, reduce), RISK-27 (open; sim part answered by AC-05 (f)), RISK-01 (open; AC-02), RISK-08, RISK-12

## Model confirmation
| Role | Expected | Actual/confirmed | Verification source |
|---|---|---|---|
| Coordinator (issue session 5b775abb) | Opus | claude-opus-5-5 | driver record `proven/factory/sessions/5b775abb-b43a-4267-82fd-fe10716b846e.json` (modelsOk true) |
| `proven:reviewer` contract review rounds 1–2 | Opus | claude-opus-5-5 (both) | same driver record |
| Coordinator (delivery session 1) | Opus | pending (driver) | driver record |
| `proven:integrator` (delivery session 1: implementation aa484a9532ea9727c; long checks a84a2bf297356641f; repairs a21acdc0656d5d11d; merge) | Sonnet | pending (driver) | driver record |
| `proven:clerk` (delivery session 1, a93430d177d3e5bef) | Sonnet | pending (driver) | driver record |
| `proven:reviewer` code review round 1 (a0103c2ddcc479d5e), round 2 (a7179d226dc6f2b8c) | Opus | pending (driver) | driver record |

## Current design and decisions
No ADR: the change stays inside `internal/sim` and `cmd/sim` (C-02), adds no package, no dependency and no boundary outside the `goal.md` §Interface contracts; ADR-0002 r4 and ADR-0003 r2 are sufficient. No architect: the contract gives the design to the level of the delegated choices (goal §Delegated choices). Mandate decisions A-01..A-06 (RAT-149..RAT-154, pending ratification).
Work plan: one `proven:integrator` in this checkout, in sequence (all paths are in `internal/sim` and `cmd/sim` and share `sim.go`; parallel work gives no benefit). Order: (1) base runs for AC-08 in a detached worktree of the base; (2) first slice: timing of `delay` (goal §Verification), A-02 values; (3) the mix, the workload check, the summary, the tests; (4) the candidate checks.
Base evidence: full regression run of the byzantine-nodes candidate dc82786 (same code; `proven/tasks/byzantine-nodes/evidence.json`, steps static..compose-smoke, 2026-12-13; same plugin version 3.15.0; no tool change since). This task also records base runs of kind `baseline` for AC-08.

## Interface contracts
`goal.md` §Interface contracts (accepted with the contract under the mandate): `cmd/sim` scenario `mix`, mode default `mix`, summary lines, failure name `workload`; `internal/sim` mix category in `sim.Result`. No change of C1–C11.

## Evidence
Integrator slice (1)–(4) done (session 1). Changed paths: new `internal/sim/mix.go`, `internal/sim/workload.go`, `cmd/sim/summary.go`, tests `internal/sim/mix_test.go`, `workload_test.go`, `mixbase_test.go`, `cmd/sim/mix_test.go`; edited `internal/sim/sim.go`, `oracle.go` (workload check call at the end of `verdict`), `cmd/sim/main.go`, `cmd/sim/main_test.go`, `internal/sim/runner/runner_test.go`, `Makefile` (comment), `CLAUDE.md` (simulation line). Base worktree `bin/mr-base` (detached b1f0707; never committed).

A-02 values (inside the contract ranges): Δ in [20 ms, 300 ms]; GST in [1 s, 5 s] (`crash` [0 s, 8 s]); `delay` maximum delay in [100 ms, 2 s]; other categories maximum delay in [20 ms, 300 ms]; lossy shares 1–50 %; PostLoss in (0, 10 %]. Time limits: `delay`, `loss-partition` GST + B0(R0 = GST / 1 s) + 30 s; others T0 + 120 s. `named` s' = q + 12·(40-bit hash of the seed), q = occurrence index of the scenario.

First slice (one `delay`/`loss-partition` run, GST 3 s, R0 = 0, status `checked` each): wall time without/with `-race`: Δ 20 ms 1.5 s / 23–24 s; 60 ms 0.56 / 9 s; 100 ms 0.37 / 6 s; 150 ms 0.28 / 4.5 s; 200 ms 0.23 / 3.7 s; 300 ms 0.24 / 3.7–4 s. Small Δ makes the heavy runs (Δ 20 ms: about 1 100 heights, 36 000 events, 36 s virtual time). Tests other than the quick-mode test use seeds with Δ ≥ 150 ms where A-06 permits.

Round 1 history — recorded runs on the earlier candidate 8880c37 (all exit 0; replaced by the same IDs on fdae441, see "Round 1 repairs" below; BASE rows stay current), environment: owner laptop (macOS, Go 1.27.5):
| ID | Kind | Command | Code | Duration |
|---|---|---|---|---|
| BASE-test-race-1/-2 | baseline | `go test -race -count=1 ./...` (worktree bin/mr-base) | b1f0707 | 195.2 s / 195.6 s |
| BASE-quick-1/-2 | baseline | `go test -race -count=1 -run TestQuickMode ./internal/sim/runner` | b1f0707 | 3.2 s / 3.0 s |
| BASE-sim-full-1/-2 | baseline | `make sim-full` | b1f0707 | 2.1 s / 1.8 s |
| CAND-test-race-1/-2 | check | `go test -race -count=1 ./...` | 8880c37 | 254.8 s / 253.6 s |
| CAND-quick-1/-2 | check | `go test -race -count=1 -run TestQuickMode -v ./internal/sim/runner` | 8880c37 | 14.5 s / 31.3 s |
| CAND-sim-full-1/-2 | check | `make sim-full` | 8880c37 | 9.9 s / 9.8 s |
| CAND-check | check | `make check` | 8880c37 | 0.8 s |
| CAND-seed42 | check | `go run -buildvcs=true ./cmd/sim -seed 42` | 8880c37 | 0.2 s |
| CAND-golden-diff | check | `git diff --exit-code b1f0707 HEAD -- internal/sim/testdata/ws_base_digests.txt` | 8880c37 | 0.0 s |
| CAND-ac-tests | check | `go test -race -count=1 -v -run 'TestMR_\|TestWS_AC10_CrashFreeDigestsEqualBase' ./internal/sim/... ./cmd/sim/...` | 8880c37 | 72.6 s |

AC-08: quick mode ≤ 31.3 s (limit 120 s); `make sim-full` ≤ 9.9 s (limit 600 s); `go test -race ./...` median 195.4 s → 254.2 s, +58.8 s (limit +120 s).
AC-04 (c), full-mode run (CAND-sim-full-1, seeds 1..1000): no failed seed; `checked` 200 (20.0 %), `short` 431, `not applicable (loss)` 369, `not applicable (faulty > f)` 0; `delay` and `loss-partition` 100 % `checked`, other categories 0 %; 14 `checked` seeds with R0 ≥ 1; largest gap/bound ratio 0.124 (seed 227). Check-count sums: commits 222 756; sync commits 1 676; Integrity checks 445 512; executed blocks 222 756; non-empty blocks 2 984; signed messages 510 100.
AC-05 (b): 100 `workload` seeds of 1..1000: 2 000 submitted, 1 924 eligible, 76 not eligible; each seed passes; each honest node has ≥ 1 non-empty block.
AC-08 means per seed (full-mode run): fault-free 266 events / 0.30 s virtual; delay 10 347 / 41.1 s; loss-partition 9 573 / 41.5 s; post-loss 795 / 6.4 s; crash 1 104 / 7.75 s; workload 1 049 / 8.2 s; byzantine 1 438 / 9.9 s; named 1 176 / 4.8 s; all 2 836 / 13.5 s.
C-04 changed tests: `TestQuickMode` runs `mix` (assertions kept; adds the ≥ 15 % `checked` assertion and logs the repeat command of each failed seed); `TestModeRunIsRepeatable` base 100 → 103 (mode run now `mix`; seeds 103..107 are short categories; same assertion).
Long checks on 8880c37 (integrator, session 1; records at cdc0e59, code = 8880c37): `proven-check regress mass-runner` steps static 0.9 s, vuln 1.6 s, secrets 3.4 s, test-race 250.2 s, test-linux 265.5 s, sim-full 10.6 s, fuzz 554.1 s, demo-smoke 24.5 s, compose-smoke 8.0 s — all exit 0. AC-09 `CAND-ac09` (`-mode full -seeds 5000 -base 1001`): exit 0, 51.1 s, 0 failed seeds; `checked` 1000 (20.0 %), `short` 2129, `not applicable (loss)` 1871, `faulty > f` 0; `delay`, `loss-partition` 100 % `checked`; 86 `checked` seeds with R0 ≥ 1; largest gap/bound ratio 0.155 (seed 1007). Extra record `CAND-ac09-1001` (1000 seeds, exit 0). AC-10 (`evidence-notes/mutants.md`, worktree `bin/mr-mut`, never committed): M1..M8 killed (M8 not equivalent), P1 331 failed seeds `liveness`, P2 564 `liveness`, P3 68 `scenario`; P1 with `-scenario happy` passes.
Review gate before round 1: `proven-check task mass-runner --gate review` PASS.

Round 1 repairs (integrator, session 1): candidate fdae441 (`internal/sim/mix.go`: `delay`/`loss-partition` limit = max(GST + 120 s, GST + B0(R0 bound) + 30 s), T0 = GST for these categories (no crash); tests in `internal/sim/mix_test.go`, `workload_test.go`, `cmd/sim/mix_test.go`). MR-R1-06 not done (the oracle count is local to `liveness`; reuse is not local). All records again on fdae441 (same IDs, all exit 0): CAND-test-race-1/-2 254.4 s / 255.1 s; CAND-quick-1/-2 28.6 s / 17.1 s; CAND-sim-full-1/-2 10.4 s / 10.6 s; CAND-check 1.2 s; CAND-seed42; CAND-golden-diff; CAND-ac-tests 76.0 s; CAND-ac09 51.1 s (5000 seeds, 0 failed; `checked` 20.0 %, `delay`/`loss-partition` 100 %; 86 with R0 ≥ 1; ratio 0.155 seed 1007). Regression steps on fdae441: static 1.0 s, vuln 1.6 s, secrets 4.3 s, test-race 252.3 s, test-linux 264.9 s, sim-full 10.3 s (1000 seeds, 0 failed; `checked` 20.0 %; 14 with R0 ≥ 1; ratio 0.124 seed 227), fuzz 554.8 s, demo-smoke 22.3 s, compose-smoke 8.0 s — all exit 0. `CAND-ac09-1001` dropped (earlier candidate only).
AC-08 on fdae441: quick mode ≤ 28.6 s; `make sim-full` ≤ 10.6 s; `go test -race ./...` median 254.8 s against base 195.4 s, +59.4 s (limit +120 s).
AC-11 (c) base side: `evidence-notes/base-ac11c.log` and `.md` (worktree `bin/mr-base-c` at b1f0707, byte-identical copy of `mixbase_test.go`; `TestMR_AC11c` passes at the base with the same literal digests; never committed).
Mutants of the repairs (`evidence-notes/mutants.md` "Round 1 repairs (code fdae441)", worktree `bin/mr-mut2`): R1 (no 120 s floor) killed; R2 (any crash makes it not eligible) killed; R3 (`c.At <= tc` removed) killed; R4 (`scheduleFarFuture()` deleted) killed; P1 331 failed seeds `liveness`; P2 564 `liveness`. The mutants "no +30 s" and "R0 bound 0" are not run: inside the A-02 range the 120 s floor always wins; the literal test cases with GST 10 s (outside the mix range) cover them by computation.

## Review and minimality
Contract review: `review.md` rounds 1 (FAIL, 4 major) and 2 (PASS, 6 minor, 8 notes); remedies in r3. Code review round 1 on 8880c37: INSUFFICIENT_EVIDENCE (0 blocker, 0 major, 5 minor, 3 notes; `review.md`); dispositions MR-R1-01..MR-R1-08 in `review.md`. MR-R1-01 decision (coordinator, reading of goal r3 A-02, not a contract change): the general floor T0 + 120 s also applies to `delay` and `loss-partition`.

## Checkpoints and recovery
Contract committed on `main` b1f0707. Delivery branch `factory/mass-runner`.

## Blockers and next action
None. Done gate: `proven-check task mass-runner --gate done` PASS (0 fail, 0 warn) at ff1a122 (candidate fdae441).
Completion: AC-01..AC-11 pass on fdae441 (Go tests `CAND-ac-tests`, `CAND-quick-*`, `CAND-test-race-*`; command runs `CAND-sim-full-*`, `CAND-ac09`, `CAND-seed42`, `CAND-golden-diff`; AC-10 mutants on 8880c37 and the repaired areas on fdae441; AC-11 (c) base side `evidence-notes/base-ac11c.*`). Review round 2 PASS. No ADR (see §Current design). Security: no trust boundary change (goal §Security; confirmed by both code reviews); tooling baseline steps static, vuln, secrets, fuzz exit 0. Residual: MR-R2-03 (note; AC-07 (b) sync-commit sum oracle), MR-R1-07 (note; C8 first-line hint). Risks: RISK-13 closed; RISK-37, RISK-38 open (monitor). Ratification: RAT-149..RAT-155 pending (OQ-71). Worktrees `bin/mr-base`, `bin/mr-base-c`, `bin/mr-mut`, `bin/mr-mut2` for the owner (OQ-72).
Next: none for this task (the factory driver selects the next task).

## Merge
- Merged into `main` by `proven:integrator` (agent a63c2c42bdded8ba5): merge commit 47a7e11 (main was at b1f0707); `git diff --stat fdae441 47a7e11 -- . ':!proven'` empty. Smoke set on main, all exit 0 (logs `evidence-notes/smoke-main/`, commit 0c2464b): build, vet, the six named scenarios with seed 42 (PASS lines), the determinism pair (`-seed 42` two times, same `git hash-object` of the two logs), `-seed 7 -scenario mix` (PASS), demo-smoke (PASS).

Resume: `/proven:deliver mass-runner` from a new Opus session in the specified checkout.
