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
Candidate: 2a2ad21 (branch `factory/consensus-core`; code = base + 1253b92 + eb4a13a + cc9cb27 + 2a2ad21; 2a2ad21 adds only `internal/sim/risk21_test.go` (CR1-01); the other commits after cc9cb27 change only `proven/`)
Previous candidate: cc9cb27 (session 2)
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

Not run yet on cc9cb27: regression steps test-linux (session 1 run stopped, exit 143, not recorded), sim-full, fuzz-long, demo-smoke, compose-smoke.

Diagnostics (not ACs):
- Seed 1328081 (RISK-21): base FAIL (`BASE.seed1328081`, exit 1); candidate eb4a13a FAIL liveness, heights [3 6896 6896 6896] (`evidence/C.seed1328081.log`). Core code of cc9cb27 = eb4a13a (cc9cb27 changes only tests). Fails on the base too: pre-existing (goal §Verification). `SyncDiscards` of node 0: to be recorded (CR1-01).

## Review and minimality
Contract review: rounds 1–3 (round 3 PASS). Code review round 1 on eb4a13a: CHANGES_REQUIRED (1 major, 2 minor, 3 notes), `review.md`. Repairs: CR1-01 items dropped (this session), SyncDiscards pending; CR1-02 fail-before log kept; CR1-03 mixed-prevote case added (cc9cb27); CR1-04 wording (cc9cb27); CR1-05 regression steps (this session).

## Checkpoints and recovery
Branch `factory/consensus-core` at 257bdf4 plus records. No worktree.

## Blockers and next action
No blocker. Session 2 stopped while it waited for a background regression run (no outcome file). Session 3 plan: (1) the integrator adds one diagnostic test for CR1-01 (seed 1328081: when the run fails liveness, the node that stays behind has `SyncDiscards` > 0), commits it — a new candidate; (2) the coordinator sets the candidate; (3) the integrator runs the C.* checks and each regression step in the foreground (`--step`); (4) the last review (round 2). Coordinator item outside the contract (CC-C-26): threat-model header vs profile §Security baseline wording.

Resume: `/proven:deliver consensus-core --factory` from a new Opus session in the specified checkout.
