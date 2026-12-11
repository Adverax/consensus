# Task state: consensus-core

Status: done
Previous status: in-progress (delivery sessions 1–3, 2026-12-11)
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
Previous candidate: 2a2ad21 (session 3, review round 2); cc9cb27 (session 2); eb4a13a (session 1, review round 1)
Machine record: `evidence.json`, candidate ddc37bd, review round 3 PASS. Items dropped (their logs stay): of eb4a13a — C.test, C.check, C.demo (covered by the regression steps), C.seed1328081 (diagnostic, CR1-01), PRE.ac16-base-runtime (fail-before evidence, CR1-02); of 2a2ad21 — C.risk21 (diagnostic, CR2-01).
Candidate identity exclusions: only `proven/`
Integration checkout/branch: `/Users/romanmiakotin/factory/consensus`, branch `factory/consensus-core` (from `main` 906e990; `main` 1b81d29 merged in 257bdf4 and `main` d89f1f8 merged in ae4160c, `proven/` only)
Protected pre-existing changes: `docs/description.md` (owner file, ignored) — do not touch. Driver records in `proven/factory/` — the driver commits them; do not add.
Linked risks: RISK-09 open; RISK-21 open; RISK-22 closed (RAT-36 remedy, C.ac16); RISK-01 open

## Model confirmation
| Role | Expected | Actual/confirmed | Verification source |
|---|---|---|---|
| Coordinator (issue session) | Opus | claude-opus-5-5, confirmed (coordinatorOk true) | driver record `proven/factory/sessions/314be601-3be3-4cb4-bec9-bb7c6d1b1888.json` |
| Contract reviewers (3 rounds) | Opus | claude-opus-5-5, confirmed (modelsOk true) | same driver record |
| Coordinator, integrator, clerk, reviewer (delivery session 1) | Opus / Sonnet / Sonnet / Opus | confirmed (coordinatorOk true, modelsOk true, 6 subagents ok) | driver record `proven/factory/sessions/94480b45-a91b-4a4a-9468-7f4e92efea2b.json` |
| Coordinator and integrator (delivery session 2) | Opus / Sonnet | confirmed (coordinatorOk true, modelsOk true; integrator claude-sonnet-5-5) | driver record `proven/factory/sessions/51e56c22-24d1-4dab-b216-822760ec1449.json` |
| Coordinator (claude-opus-5-5, session model ID), 4 integrators, 1 clerk, 2 reviewers (delivery session 3) | Opus / Sonnet / Sonnet / Opus | pending (driver) | driver record of this session |

## Current design and decisions
- Mandate decisions: A-01..A-07 (RAT-28..RAT-34), carried check to wal-signguard (RAT-35), runtime pause remedy (RAT-36); pending ratification (owner queue OQ-43).
- No architect: the contract fixes the rules (Algorithm 1 lines 11–67), the limits (A-01..A-07) and the permitted paths (C-04). No new boundary and no new ADR.
- RAT-36 (answers log Q-084; renumbered from Q-083 at the merge ae4160c, ID collision with the owner answer Q-083): the delegated runtime remedy of AC-16. The `-block-interval` pause also delays the timers. Fail-before: `evidence/PRE.ac16-base-runtime.log` ((a) FAIL only by the round condition, heights 2..5 in round 1; (b) control PASS). Pass after: `C.ac16`.

## Interface contracts
C1 and C2 unchanged (frozen); `C.diffstat` shows no change of `contracts.md`, `internal/types`, and only the M constant in `internal/node` (A-02, C-04) and the C-06 change of `ingress_test.go`. No new boundary: contract-first applies only as "the code agrees with C1 r15" (review rounds 1–3: no deviation from Algorithm 1 lines 11–67 or C1 inv. 1–14).

## Security
Threat model entries T-04, T-05, T-09, T-10: negative tests pass (AC-12 (a), (b), (c), AC-10 (b), (e), (f), AC-03, AC-04 (a)–(j), AC-06, AC-07, AC-15; review round 2 checked that each fails when its protection is removed). No new trust boundary, asset or untrusted input: the threat model does not change. Security tooling baseline on the candidate: REG.static (vet, staticcheck, gofmt, stdlib guard), REG.vuln (no vulnerabilities), REG.secrets (no leaks), C.race-fresh and REG.test-linux (race), REG.fuzz (13 targets × 30 s, profile r9). Not applicable: OWASP ASVS (Q-022), injection, authentication, SSRF, LLM, browser checks, data exposure (no user interface, no external input in the core; the node and transport boundaries do not change).

## Work plan (sequential, one writer)
Session 1: commits 1253b92, eb4a13a; review round 1. Session 2: repairs cc9cb27; regression partial (stopped). Session 3: merge of `main` (profile r9), diagnostic test 2a2ad21, checks, review round 2, removal ddc37bd (CR2-01), checks, review round 3 PASS. No parallel workers.

## Evidence (candidate ddc37bd; records on 5a58bd3, which differs from ddc37bd only in `proven/`; commit 8d3a713; macOS darwin, go1.27.5; logs in `evidence/`)
| ID | Command | Exit | Covers |
|---|---|---|---|
| C.ac-verbose | `go test -count=1 -v ./internal/consensus/ ./internal/sim/ ./internal/runtime/` | 0 | AC-01..AC-16 (tests named by AC and Algorithm 1 lines); AC-13 rounds [1 1]; AC-15 (a) 20 heights in round ≥ 1, 73 nil precommits |
| C.ac16 | `go test -race -count=3 -v -run TestAC16 ./internal/runtime/` | 0 | AC-16 (a), (b): round 0 for heights 1..5 in 3 of 3 runs |
| C.sim42a, C.sim42b | `go run -buildvcs=true ./cmd/sim -seed 42` (two runs) | 0, 0 | AC-19, C-05: digest e251557a…756a8a in both runs (equal to the base) |
| C.quick | `go run -buildvcs=true ./cmd/sim -mode quick` | 0 | AC-19, NFR-04 (100 seeds) |
| C.diffstat | `git diff --stat 906e990 -- proven/architecture/contracts.md internal/types internal/node` | 0 | C-01, C-04 |
| C.race-fresh | `go test -race -count=1 ./...` | 0 | AC-18 (`internal/node` buffer tests), AC-19, C-03; all 14 test packages `ok`, none cached (CR2-02) |
| REG.static, REG.vuln, REG.secrets, REG.test-race, REG.test-linux, REG.sim-full, REG.fuzz, REG.demo-smoke, REG.compose-smoke | the nine regression steps of profile r9 (`proven-check regress --step <name>`) | 0 (each) | full regression run; AC-18 also in REG.test-linux; sim-full 1000 seeds; demo-smoke and compose-smoke (smoke set and full end-to-end) |
| AC-17 | read `explanation.md` | — | reviewer rounds 1–3 |

Baseline: BASE, BASE.check, BASE.sim42 exit 0; BASE.seed1328081 exit 1 (RISK-21 diagnostic). They ran on 32ce2ee: same code as 906e990 (CR1-06).

Diagnostics (not ACs):
- Seed 1328081 (RISK-21), goal §Verification: base FAIL liveness, heights [3 4 4 4] after 117 events (`BASE.seed1328081`, exit 1). Candidate FAIL liveness, heights [3 6896 6896 6896] after 200000 events (`C.seed1328081.log`; the core of eb4a13a = the core of cc9cb27 and of ddc37bd). The node that stays behind (node 0) has `SyncDiscards` 58572; nodes 1–3 have 0 (`evidence/C.risk21.log`, a test run on 2a2ad21; the test file was removed by the CR2-01 repair, and the core code did not change). Result: the failure is the h+2 discard and it fails on the base too, thus it is pre-existing (RISK-21), not a regression. CR1-01 closed.
- PRE.ac16 provenance (CR2-03, CR3-02): `evidence/PRE.ac16-base-runtime.log` came from session 1: the AC-16 test on the candidate core of eb4a13a with `internal/runtime/runtime.go` of the base 906e990 (record of session 1). The exact command is not recorded (the log has no command line). The log has 3 iterations, thus `-count=3`; `-race` is unknown (inferred by the coordinator). Review round 2 checked the link: the file:line references agree with the candidate test file.

## Review and minimality
Contract review: rounds 1–3 (round 3 PASS). Code review round 1 on eb4a13a: CHANGES_REQUIRED (1 major, 2 minor, 3 notes), all closed. Round 2 on 2a2ad21: CHANGES_REQUIRED (1 major CR2-01: the added diagnostic test was outside C-04 and cost about 5 min for each race run; removed in ddc37bd), all closed or accepted. Round 3 on ddc37bd: PASS (0 blocker, 0 major, 0 minor; 3 record notes, fixed in this file). Remaining lower-risk items: CR2-04 (the AC-15 lock diagnostic counts only locks on committed blocks; known limit, lock-properties and RISK-09). Removed code without need: `internal/sim/risk21_test.go`. Minimality (round 3): 16 changed code files, all in C-04 or C-06.

## Checkpoints and recovery
Branch `factory/consensus-core`: code candidate ddc37bd; records after it change only `proven/`. No worktree.

## Blockers and next action
No blocker. Done gate PASS. Merge (delivery policy 13): `proven:integrator` fast-forwarded `main` d89f1f8 → d844c85 (`git merge --ff-only factory/consensus-core`); code outside `proven/` = ddc37bd (empty diff). Smoke set on `main` (d844c85, records 3696f54): SMOKE.build, SMOKE.vet, SMOKE.sim42a, SMOKE.sim42b (digest e251557a… equal in the pair), SMOKE.demo (`make demo-smoke`) exit 0. Not available: sim S-F1..S-F6 scenario runs (the sim has only the `happy` scenario; the S-F scenarios come with later tasks; same as the sim-faults smoke record). Coordinator item outside the contract (CC-C-26): threat-model header vs profile §Security baseline wording. Carried check to wal-signguard: RAT-35. M2 ends with the owner core review checkpoint after lock-properties (Q-065).

Resume: `/proven:deliver consensus-core --factory` from a new Opus session in the specified checkout.
