# Task state: consensus-core

Status: in-progress
Previous status: ready (issue session, 2026-12-11)
Previous status: planned (plan, factory readiness)
Last updated: 2026-12-11 (delivery session 3, `/proven:deliver consensus-core --factory`)
Plugin version: 3.15.0
Mode: factory, mandate profile r9 (r9 = r8 with fuzz 30 s per target in task regression runs, owner Q-083; r8 run budget 1000 USD, owner Q-081; mandate Q-068, Q-069, Q-073; recovery rule Q-082)
Contract: `goal.md` revision 4, approval/source mandate r7, issue rule, contract review round 3 PASS (`review.md`; r4 = r3 plus the round 3 remedies only) (sha256 db3a9564b15fee25a6a47d0cd7fabc81aaa9e7e5220567f4846bd03fb5ef3526 at issue). Profiles r8 and r9 change only the run budget and the fuzz step: no effect on the contract.
Project profile revision / architecture baseline: r9 / accepted (Q-050..Q-053)
Normative input identities: contracts.md r15 (sha256 df05a9d3…b8e9; ratified Q-078); threat model r9 (sha256 4d1aa15f…645b); skeleton.md §Proposed task sequence row 4, §Test strategy; ADR-0002 r4, ADR-0003 r2; plan §Carried checks (RAT-12 row)
Base commit: 906e990a199e2fe89fab032ffc78699471143998 (`main` at delivery start; code outside `proven/` = 4fdff55)
Candidate: ddc37bd6d1d4ccce881245e767ba28312436dfc2 (branch `factory/consensus-core`; ddc37bd removes `internal/sim/risk21_test.go` again (CR2-01), thus the code outside `proven/` is equal to cc9cb27: `git diff --stat cc9cb27 ddc37bd -- . ':(exclude)proven'` is empty)
Previous candidate: 2a2ad21 (session 3, review round 2); cc9cb27 (session 2)
Machine record: `evidence.json` (candidate cc9cb27 set in session 2; items of candidate eb4a13a dropped: C.test, C.check, C.demo (covered by REG.test-race, REG.static and the demo-smoke step), C.seed1328081 (diagnostic, CR1-01), PRE.ac16-base-runtime (fail-before evidence, CR1-02); their logs stay)
Candidate identity exclusions: only `proven/`
Integration checkout/branch: `/Users/romanmiakotin/factory/consensus`, branch `factory/consensus-core` (from `main` 906e990; `main` 1b81d29 merged in 257bdf4 and `main` d89f1f8 merged in ae4160c, `proven/` only)
Protected pre-existing changes: `docs/description.md` (owner file, ignored) — do not touch. Driver records in `proven/factory/` — the driver commits them; do not add.
Linked risks: RISK-09 open; RISK-21 open; RISK-22 open (remedy RAT-36 applied); RISK-01 open

## Model confirmation
| Role | Expected | Actual/confirmed | Verification source |
|---|---|---|---|
| Coordinator (issue session) | Opus | claude-opus-5-5, confirmed (coordinatorOk true) | driver record `proven/factory/sessions/314be601-3be3-4cb4-bec9-bb7c6d1b1888.json` |
| Contract reviewers (3 rounds) | Opus | claude-opus-5-5, confirmed (modelsOk true) | same driver record |
| Coordinator, integrator, clerk, reviewer (delivery session 1) | Opus / Sonnet / Sonnet / Opus | confirmed (coordinatorOk true, modelsOk true, 6 subagents ok) | driver record `proven/factory/sessions/94480b45-a91b-4a4a-9468-7f4e92efea2b.json` |
| Coordinator and integrator (delivery session 2) | Opus / Sonnet | confirmed (coordinatorOk true, modelsOk true; integrator claude-sonnet-5-5) | driver record `proven/factory/sessions/51e56c22-24d1-4dab-b216-822760ec1449.json` |
| Coordinator and subagents (delivery session 3) | Opus / Sonnet / Opus | pending (driver) | driver record of this session |

## Current design and decisions
- Mandate decisions: A-01..A-07 (RAT-28..RAT-34), carried check to wal-signguard (RAT-35); pending ratification.
- No architect: the contract fixes the rules (Algorithm 1 lines 11–67), the limits (A-01..A-07) and the permitted paths (C-04). No new boundary and no new ADR.
- RAT-36 (answers log Q-084; renumbered from Q-083 at the merge ae4160c, ID collision with the owner answer Q-083): the delegated runtime remedy of AC-16. The `-block-interval` pause also delays the timers. Fail-before: `evidence/PRE.ac16-base-runtime.log` (candidate core with the base `runtime.go`: (a) FAIL, heights 1..5 in round 1; (b) control PASS). Pass after: `C.ac16`.

## Interface contracts
C1 and C2 unchanged (frozen); `C.diffstat` shows no change of `contracts.md`, `internal/types`, and only the M constant in `internal/node` (A-02, C-04). No new boundary: contract-first applies only as "the code agrees with C1 r15".

## Work plan (sequential, one writer)
Steps 1 and 2 of session 1 done (commits 1253b92, eb4a13a; repairs cc9cb27). Session 2: `proven:integrator` runs the remaining regression steps on cc9cb27 in this checkout; then the last review.

## Evidence (candidate cc9cb27, macOS darwin, go1.27.5; logs in `evidence/`)
| ID | Command | Exit | Covers |
|---|---|---|---|
| C.ac-verbose | `go test -count=1 -v ./internal/consensus/ ./internal/sim/ ./internal/runtime/` | 0 | AC-01..AC-15 (tests named by AC and Algorithm 1 lines), AC-18 (h+1 buffer tests) |
| C.ac16 | `go test -race -count=3 -v -run TestAC16 ./internal/runtime/` | 0 | AC-16 (a), (b), rounds logged |
| C.sim42a, C.sim42b | `go run -buildvcs=true ./cmd/sim -seed 42` (two runs) | 0, 0 | AC-19, C-05 (same digest) |
| C.quick | `go run -buildvcs=true ./cmd/sim -mode quick` | 0 | AC-19 |
| C.diffstat | `git diff --stat 906e990 -- proven/architecture/contracts.md internal/types internal/node` | 0 | C-01, C-04 |
| REG.static, REG.vuln, REG.secrets, REG.test-race | regression steps of the profile | 0 | AC-19, security baseline |
| AC-17 | read `explanation.md` | — | reviewer |

Session 3, candidate 2a2ad21 (records on 1228ebc, commit f2563da): all C.* above, C.risk21, and all nine regression steps of profile r9 (static, vuln, secrets, test-race, test-linux 221 s, sim-full 1000 seeds, fuzz 13 targets × 30 s, demo-smoke, compose-smoke) exit 0. C.ac16: each height 1..5 in round 0 in all 3 runs, (a) and (b). C.sim42a/b digest e251557a…756a8a, equal (and the same as the base: CR2-06). Review round 2 then asked to remove 2a2ad21 (CR2-01): the next candidate repeats the checks.

Diagnostics (not ACs):
- Seed 1328081 (RISK-21), goal §Verification: base FAIL liveness, heights [3 4 4 4] after 117 events (`BASE.seed1328081`, exit 1). Candidate FAIL liveness, heights [3 6896 6896 6896] after 200000 events (`C.seed1328081.log`, core of eb4a13a = core of cc9cb27 and of the later candidates). The node that stays behind (node 0) has `SyncDiscards` 58572; nodes 1–3 have 0 (`evidence/C.risk21.log`, a test run on 2a2ad21; the test file is removed by the CR2-01 repair, the core code does not change). Result: the failure is the h+2 discard and fails on the base too, thus pre-existing (RISK-21), not a regression. CR1-01 closed.
- PRE.ac16 provenance (CR2-03): `evidence/PRE.ac16-base-runtime.log` came from session 1: the AC-16 test on the candidate core of eb4a13a with `internal/runtime/runtime.go` of the base 906e990 (record of session 1). The exact command is not recorded (the log has no command line); its form agrees with `go test -v -run TestAC16 ./internal/runtime/` (inferred by the coordinator). The reviewer of round 2 checked the link: the file:line references agree with the candidate test file, and round 1 commits occur only with a core that has timeout handlers.

## Review and minimality
Contract review: rounds 1–3 (round 3 PASS). Code review round 1 on eb4a13a: CHANGES_REQUIRED (1 major, 2 minor, 3 notes); all closed in round 2. Code review round 2 (last review) on 2a2ad21: CHANGES_REQUIRED (0 blocker, 1 major, 1 minor, 4 notes), `review.md`. CR2-01 (major): remove `internal/sim/risk21_test.go` (C-04; about 5 min more for each race run). CR2-02 (minor): a fresh macOS race run (`C.race-fresh`). CR2-03: this state text. CR2-04: known limit of the AC-15 diagnostic, no change. CR2-05: `explanation.md` line 5 fixed. CR2-06: no action.

## Checkpoints and recovery
Branch `factory/consensus-core` at 257bdf4 plus records. No worktree.

## Blockers and next action
No blocker. Session 2 stopped while it waited for a background regression run (no outcome file). Session 3: steps (1)–(4) done (diagnostic test 2a2ad21, checks, review round 2 CHANGES_REQUIRED). Next: (5) the integrator removes `internal/sim/risk21_test.go` (CR2-01) — a new candidate; (6) the coordinator sets it and drops C.risk21; (7) the integrator runs the C.* checks, `C.race-fresh` and the regression steps; (8) review round 3 of the repair, by a new reviewer. Coordinator item outside the contract (CC-C-26): threat-model header vs profile §Security baseline wording.

Resume: `/proven:deliver consensus-core --factory` from a new Opus session in the specified checkout.
