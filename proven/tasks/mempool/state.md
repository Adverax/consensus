# Task state: mempool

Status: done
Previous status: in-progress (factory delivery session)
Previous status: ready (goal r4, factory issue session)
Previous status: planned (plan, factory readiness)
Last updated: 2026-12-11 (factory delivery session, `/proven:deliver mempool --factory`)
Plugin version: 3.15.0
Mode: factory, mandate profile r10 (mandate Q-068, Q-069, Q-073; budget Q-081; fuzz times Q-083; checkpoints Q-088)
Contract: `goal.md` revision 4, ready; approval: mandate r10, issue rule, contract review round 3 (PASS on r3; r4 = round 3 minor remedies only); `review.md`. The owner approved the mandate, not this contract.
Project profile revision / architecture baseline: r10 / accepted (Q-050..Q-053)
Normative input identities: contracts.md r16 (C2 node methods row, ingress, commit path, restart; C4 `Tx` and body layouts; C8; C1, C3, C10 unchanged); threat model r9 (T-31, T-21); skeleton.md §Proposed task sequence row 8; ADR-0002, ADR-0003 r2, ADR-0006 r6; `proven/plan.md` §Carried checks (RAT-58 in; RAT-68 out); kv-app goal r4 (A-01, AC-05); message-validation goal r4 (R-02, AC-05)
Base commit: 233aef7 (`main` at delivery start; code outside `proven/` = kv-app code fca660a, `git diff --stat fca660a 233aef7 -- . ':!proven'` is empty; recorded with `proven-check set --base`)
Candidate: f7f91f38ea (round 1 repairs on 9a22b28; recorded with `proven-check set --candidate f7f91f3`). Previous candidate: 1641944e78 (tree daacd067d4), review round 1 INSUFFICIENT_EVIDENCE.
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
| `proven:reviewer` (code review round 1: general and security; round 2) | Opus | pending (driver) | driver session record |
| `proven:integrator` (2, round 1 repairs) and `proven:clerk` (2 review packages) | Sonnet | pending (driver) | driver session record |

## Current design and decisions
Mandate decisions RAT-59..RAT-68 (goal r4). No architect session and no ADR: the goal fixes the `SubmitTx` Go form, the sentinels, the check order, the pool limits (A-01), the selection and error path (A-02), the window (A-03, A-04), the commit step position (A-08) and the sim workload (A-05). The package `internal/mempool` is in ADR-0003. The internal form of the pool is delegated to the implementer (goal §Delegated choices). No new boundary, dependency or persistence decision.

## Interface contracts
`SubmitTx` Go form and results (goal r4 §Interface contracts, RAT-59); transaction hash A-06 (RAT-59); C8 digest record for the workload option only (RAT-64); sim workload option as a test interface of `internal/sim` (A-05). No wire frame, storage, C1, C2, C3, C4, C6, C7 or C10 change (C-01).

## Security
Threat model r9: T-31 (no relay of relayed transactions, dedupe, limits) — AC-03, AC-04, AC-05, AC-07, AC-12; T-21 (malformed transaction) — AC-02, AC-04 (b). No new trust boundary, asset or untrusted input beyond TB-1 and TB-4 of the threat model. ASVS not applicable (Q-022).

## Work assignments
| Worker | Model | Checkout / branch | Owned paths | Acceptance IDs | Status |
|---|---|---|---|---|---|
| `proven:integrator` (1) | Sonnet | main checkout, `factory/mempool` from 233aef7 | `internal/mempool/`, `internal/node/`, `internal/sim/`, `internal/runtime/` tests, `internal/archtest/` if needed | AC-01..AC-14, AC-16; baseline runs | done: candidate 1641944 |

Sequential work: one writer. Reason: the parts (pool, node use, sim workload, runtime test) share `SubmitTx` and the node; parallel work gives no benefit at this size.

Changed code paths (`git diff --stat 233aef7 1641944 -- . ':!proven'`): `internal/mempool/mempool.go`, `internal/mempool/mempool_test.go` (new), `internal/node/node.go`, `internal/node/mempool_test.go` (new), `internal/sim/sim.go`, `internal/sim/mempool_test.go` (new), `internal/runtime/mempool_test.go` (new). No existing test file changed. Scratch: ignored `bin/mp-base` (detached worktree 233aef7), `bin/mp-cand` (detached worktree 1641944), `bin/mp-c04/` (AC-11 lists), `bin/mp-mut/` (mutant diffs and table); the worktrees each hold an untracked temporary test file, never committed.

## Checks
Environment: macOS (darwin), local Go toolchain; `test-linux` and `compose-smoke` in the pinned Docker images of the Makefile. All runs through `proven-check run` / `regress`; logs in `evidence/`.

| ID | Command | Code identity | Exit | Result |
|---|---|---|---|---|
| BASE | `go test -race ./...` | 2ce4617 (code = 233aef7) | 0 | pass, no baseline failure |
| BASE.check | `make check` | 2ce4617 (code = 233aef7) | 0 | pass |
| C.test-race | `go test -race -count=1 ./...` | 1641944 | 0 | pass |
| C.check | `make check` | 1641944 | 0 | pass |
| C.timing | `go test -race -count=1 -v` (task tests) | 1641944 | 0 | A-07: node tests 1.7 s, pool 0.2 s, AC-10 4.8 s, AC-11 a 0.5 s, AC-13 1.05 s; full counts kept (20 seeds × 20 tx); AC-10 replacements 0 of 5 |
| C.sim42 | `go run -buildvcs=true ./cmd/sim -seed 42` | 1641944 | 0 | pass |
| C.ac11b | `diff bin/mp-c04/base.txt bin/mp-c04/cand.txt` | 1641944 | 0 | equal lists, seed 42 + seeds 1..1000 (1001 lines); base list from worktree 233aef7 |
| C.ac11b.sha | `shasum -a 256` of the two lists | 1641944 | 0 | both 6075ad80a038450c1a2273fff99819bf1377f1f710e1e5e16d25847b60276bc5 |
| C.mutants | `cat bin/mp-mut/results.txt` | 1641944 | 0 | AC-14: M1..M16 each killed by ≥ 1 AC test |
| REG.* | `proven-check regress mempool` (static, vuln, secrets, test-race, test-linux, sim-full, fuzz, demo-smoke, compose-smoke) | 1641944 | 0 each | full regression pass, 647 s |

Not run: `C.fuzz` as a separate check (no fuzz target added and no fuzzed decoder changed; the regress step `fuzz` ran). Integrator note: the AC-10 test checks the `StateHash` of each stored block against the reference hash of the chain up to that height, and the final `StateHash()` of each application; it does not read the application after each single `Apply` (no sim hook). The review decides if this oracle is sufficient.

## Blockers and next action
Review round 2 (new `proven:reviewer`, Opus) on f7f91f3: PASS (0 blocker, 0 major, 0 minor, 3 notes; `review.md`); identity after the review unchanged. Done gate `proven-check task mempool --gate done` exit 0 (records commit after 65dd518). Requirements register: F-08 and mempool rows `verified` (candidate f7f91f3). Risks: RISK-27, RISK-28 open (new); RISK-21, RISK-23 open (reviewed); RISK-11 open (AC-13 reduces it for the relay path). Ratification: RAT-59..RAT-69 pending → OQ-52. Worktree removal → OQ-53. Merge: `proven:integrator` merged `factory/mempool` into `main` as 7014f67 (no conflicts; `main` was at 233aef7; `git diff --stat f7f91f3 7014f67 -- . ':!proven'` empty). Smoke set on 7014f67: `make demo-smoke` exit 0 (`TestDemoSmoke` PASS), `go build ./...` exit 0 (log `bin/mp-merge-smoke.log`, not a task record). Next: none for this task; the driver selects the next task.

Round 1 result (`review.md`): general INSUFFICIENT_EVIDENCE (MP-CODE-01 major: mutant evidence not durable), security PASS; minors repaired. `proven:integrator` (2) made candidate f7f91f3 (`git diff --stat 1641944 f7f91f3 -- . ':!proven'`: `internal/mempool/mempool_test.go`, `internal/node/mempool_test.go`, `internal/node/node.go` comment, `internal/sim/mempool_test.go`, `internal/sim/sim.go` unexported test hook `onNew`). All checks above recorded again on f7f91f3, exit 0: C.test-race, C.check, C.timing (AC-10 5.06 s, 0 replacements), C.sim42, C.ac11b + C.ac11b.sha (lists equal, sha256 6075ad80…6bc5), C.mutants (M1..M17, real outputs in `evidence/mutants/`), REG.* (9 steps, 660 s). New risks RISK-27, RISK-28.

Earlier: review gate `proven-check task mempool --gate review` exit 0 (records commit 9a22b28). Evidence package: `review-diff.patch` (sha256 cfa05010cb22f94d0f3a796397c2c64d9b34aa31e987522eff0f568aa6233ec3, 1832 lines), `review-evidence.md`. Round 1 running: one general code review and one security review (TB-1, TB-4 inputs), two new `proven:reviewer` agents. Next: record verdicts in `review.md`.
