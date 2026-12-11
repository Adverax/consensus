# Task state: kv-app

Status: done
Previous status: in-progress (factory delivery session)
Previous status: ready (goal r4, factory issue session)
Previous status: planned (OQ-48 answered by the owner, Q-094: C2 revision with `App.Execute` and `App.Get`)
Previous status: parked (OQ-48)
Previous status: planned (plan, factory readiness)
Last updated: 2026-12-11 (factory delivery session, `/proven:deliver kv-app --factory`)
Plugin version: 3.15.0
Mode: factory, mandate profile r10 (mandate Q-068, Q-069, Q-073; budget Q-081; fuzz times Q-083; checkpoints Q-088)
Contract: `goal.md` revision 4, ready; approval: mandate r10, issue rule, contract review round 2 (PASS on r3; r4 = round 2 minor remedies only); `review.md`. The owner approved the mandate and the C2 behavior change (Q-094), not this contract.
Project profile revision / architecture baseline: r10 / accepted (Q-050..Q-053)
Normative input identities: contracts.md r16 (C2 App port r16 per Q-094, RAT-50; C1, C3, C4, C10 unchanged; C6); threat model r9 (T-11, T-21); skeleton.md §Proposed task sequence row 7; ADR-0002, ADR-0003 r2, ADR-0004 r4, ADR-0006 r6; `proven/plan.md` §Carried checks (RAT-49, RAT-58)
Base commit: f6cdeec (`main` at delivery start; code outside `proven/` = chain-commit candidate a4fd09b, `git diff --stat a4fd09b f6cdeec -- . ':!proven'` is empty; recorded with `proven-check set --base`)
Candidate: d5f34fb9d6 (code = fca660a; d5f34fb adds only `proven/` evidence; recorded with `proven-check set --candidate current`). Previous candidate: cd066c76cd (code ad77bca), review round 1 CHANGES_REQUIRED.
Machine record: `evidence.json` (base f6cdeec, contract 4, approval "mandate r10"; stray item `tmp.demo` of an uncommitted tree dropped, its log stays)
Candidate identity exclusions: none
Integration checkout/branch: `/Users/romanmiakotin/factory/consensus`, branch `factory/kv-app` from `main` f6cdeec
Protected pre-existing changes: `proven/factory/` driver records (not task paths; untracked `proven/factory/sessions/8f5bf947-….json` belongs to the driver)
Linked risks: RISK-26 (occurred; owner response Q-094 applied in contracts.md r16), RISK-23 (open; test time, A-05)

## Model confirmation
| Role | Expected | Actual/confirmed | Verification source |
|---|---|---|---|
| Coordinator (issue session) | Opus | claude-opus-5-5 | driver record `proven/factory/sessions/8f5bf947-49c0-4225-877d-059ea6bb0a2c.json` (coordinatorOk true) |
| Contract reviewer (rounds 1, 2) | Opus | claude-opus-5-5 (2 agents) | same driver record (modelsOk true) |
| Coordinator (this delivery session) | Opus | pending (driver) | driver session record |
| `proven:integrator` (code and tests) | Sonnet | pending (driver) | driver session record |
| `proven:reviewer` (code review) | Opus | pending (driver) | driver session record |

## Current design and decisions
C2 App port revision 16 (`Execute`, `Get`): behavior by the owner (Q-094), text and Go form accepted (mandate), RAT-50. Assumptions A-01..A-07 (RAT-51..RAT-57). Carried checks to mempool, byzantine-nodes and tcp-transport (RAT-58). No ADR: the contract, A-01, A-02 and ADR-0002/0003/0004/0006 settle the design; no new boundary, dependency or persistence decision. No architect session: the goal fixes the port, the encodings and the hash form; the work is in `internal/app`, `internal/node`, `internal/sim`, `internal/runtime` only.

## Interface contracts
C2 r16 `App` port (contracts.md §"C2 App port (revision 16)", accepted r16); transaction encoding and limits (goal r4 A-01, RAT-51); state hash form (goal r4 A-02, RAT-52). No other boundary changes (no wire frame, storage, CLI, HTTP or C1 change).

## Security
Threat model r9: T-11 (StateHash after execution, application rules) — AC-08, AC-17; T-21 (fuzz transaction decoder) — AC-01, AC-13. No new trust boundary, asset or untrusted input beyond the threat model (TB-1 block transaction lists already in T-11). ASVS not applicable (Q-022). Not applicable here: injection, authn/authz, SSRF, LLM, data exposure (no secrets or personal data in the app state), path traversal (key alphabet A-01 excludes `/`), deserialization other than the A-01 decoder (covered).

## Work assignments
| Worker | Model | Checkout / branch | Owned paths | ACs | Depends on |
|---|---|---|---|---|---|
| `proven:integrator` #1 | Sonnet | main checkout, `factory/kv-app` | `internal/app/**`, `internal/node/**`, `internal/sim/**`, `internal/runtime/**`, `cmd/**` (only stub wiring), `Makefile` (fuzz target list only), test files in those packages, `test/e2e` (AC-14 assertion only) | AC-01..AC-17 | base f6cdeec |
Sequential: one worker. Reason: the node tests (AC-07..AC-11) need the key-value application; a split saves little and adds an integration step.

## Evidence
Baseline: the full regression run of chain-commit on a4fd09b (`proven/tasks/chain-commit/evidence.json`, REG.* items, 2026-12-11) has the same executable inputs as base f6cdeec (empty diff outside `proven/`); tools unchanged in this clone. Without CI: last `make vuln` and e2e runs are from that run (< 1 day). Baseline items in this record: to be run by the integrator (`BASE`, `BASE.check`).

Integrator #1 result (2026-12-11): code commits 40c5a4b, fcec67b, 033c011, ad77bca; evidence commit cd066c7. 12 files, +1401/−15 (mostly tests). Recorded items (exit 0): BASE, BASE.check (on 33a380d = base code); C.race, C.check, C.kvtime (app 4.5 s, node 1.4 s under `-race`, limit 60 s), C.simtime (8.0 s, limit 120 s), C.sim42a, C.sim42b, C.simfull, C.demo, C.c04 + C.c04-lists (AC-10 c: 1031 digests each — seed 42, seeds 1..1000, 30 fault seeds — equal, SHA-256 9373ff08…b1b4), C.mutants (M1..M11 each caught), C.fuzz-tx (30 s), C.vuln, C.secrets. C-02: no existing test changed (`Stub.Execute` gives the stub hash). AC-14 stub search is a Go test in `internal/archtest` (inside C.race). Reported deviations for review: AC-12 uses a crash/restart schedule with a constant 10 ms delay (the sim-faults schedule ends in liveness without sync); `GetValue` logs and leaves a zero StateHash if `Execute` fails (unreachable with empty lists; mempool carried check); sim keeps `apps` per node for the tests.

## Review and minimality
Contract review: round 1 FAIL on r2 (3 major), round 2 PASS on r3; r4 = round 2 minor remedies (`review.md`). Code review round 1 on cd066c76cd: CHANGES_REQUIRED (0 blocker, 1 major KV-R1-01; minors KV-R1-02, KV-R1-03; `review.md`).

Round 2 remedies (integrator #2, 2026-12-11): code commit fca660a (tests only: `internal/node/kvapp_test.go`, `internal/sim/kvapp_test.go`, `internal/app/kv_test.go`); evidence commit d5f34fb. KV-R1-01: AC-08 cases c′ (zero StateHash, 3 classes), c″ (skipped-state hash, 3 classes), d′ (1001 tx, zero and full hash); mutant M12 "Valid ignores the Execute error" now caught. KV-R1-03: AC-12 crash after k = 3..5 heights, offset per seed. KV-R1-04: not changed (the sim decide record is written before `Apply` and the sim is not reachable during the run; a per-height check needs a product sim change; equivalent while blocks are empty). KV-R1-05: ≥ 2 keys, reversed order. KV-R1-02: base list made again in a detached worktree `bin/c04-base` of f6cdeec with the temporary stub change and generator (patch log `C.c04-base-patch`), candidate list in worktree `bin/c04-cand` at fca660a; lists equal (1031 lines: seed 42, seeds 1..1000, 30 fault seeds; SHA-256 b438801f…af4a both); `C.c04`, `C.c04-lists` on the candidate. The two generator runs ran on dirty worktrees, so `proven-check` gives them a manifest identity, not the candidate: their items were dropped from the machine record (gate `evidence.stale`); their logs stay as provenance (`evidence/C.c04-base.log`, `evidence/C.c04-cand.log`). Mutants M1..M12 (M3 literal skip) all caught (`C.mutants`). Full regression REG.* on fca660a code: all 9 steps pass (static 1 s, vuln 2 s, secrets 1 s, test-race 71 s, sim-full 2 s, test-linux 75 s, fuzz 459 s, demo-smoke 11 s, compose-smoke 7 s). Items of the earlier code that the REG steps repeat were dropped (C.race, C.check, C.fuzz-tx, C.demo, C.simfull, C.vuln, C.secrets).
Worktrees `bin/c04-base` and `bin/c04-cand` (gitignored `bin/`) stay; their removal goes to the owner (deletion of worktrees is denied in factory sessions).

## Checkpoints and recovery
Durable records: `goal.md` r4, `review.md`, `design-note.md`, this file, `evidence.json`; branch `factory/kv-app`.
Merged into local `main` by integrator #3: merge commit 83147d2 (`--no-ff`; code equal to the candidate, empty diff outside `proven/`). Smoke set on 83147d2, all exit 0: `go build ./...`, `go vet ./...`, the S-F lock-property tests (`go test -race -count=1 -run 'TestLP_AC0' ./internal/consensus/`), determinism pair `cmd/sim -seed 42` ×2 (digest 15cc4dcf…; the change from the chain-commit digest e251557a… is the StateHash value change of C-04, shown equal to the base build by C.c04), `make demo-smoke`. Not pushed.

## Blockers and next action
None. Next: merge `factory/kv-app` into `main` and run the smoke set (`proven:integrator`); then the driver selects mempool.

## Acceptance evidence (candidate d5f34fb9d6, code fca660a; all recorded items exit 0)
| AC | Evidence |
|---|---|
| AC-01, AC-02 | `internal/app/tx_test.go` `TestAC01_*`, `TestAC02_RoundTripAndBitFlips` (1000 cases) — REG.test-race, REG.test-linux |
| AC-03..AC-06, AC-15 | `internal/app/kv_test.go` `TestAC03_ExecuteLists`, `TestAC04_*` (200), `TestAC05_StateHash` (reference `refHash`), `TestAC06_ExecuteThenApply` (200), `TestAC15_Get` — REG.test-race, C.kvtime |
| AC-07..AC-09, AC-11 | `internal/node/kvapp_test.go` `TestKV_AC07a_*`, `TestKV_AC07b_AC11b_*`, `TestKV_AC08_ValidExecutesTheBlock` (a–d, c′, c″, d′), `TestKV_AC09_ThreeNodesAgree`, `TestKV_AC11a_EmptyStore`, `TestKV_AC11c_*` — REG.test-race, C.kvtime |
| AC-10 | (a) C.sim42a = C.sim42b digest 15cc4dcf…, REG.sim-full; (b) `internal/sim/kvapp_test.go` `TestKV_AC10b_*` (per-height: see review KV-R2-03); (c) C.c04, C.c04-lists, C.c04-base-patch (1031 equal digests) |
| AC-12 | `TestKV_AC12_RestartAfterCommits` (20 seeds, crash after 3..5 heights) — C.simtime |
| AC-13 | `FuzzDecodeTx` — REG.fuzz (30 s per target) |
| AC-14 | `internal/archtest/kvapp_test.go` `TestKVApp_NoStubInProductWiring`; e2e `state_hash` assertion — REG.demo-smoke, REG.compose-smoke |
| AC-16 | REG.static, REG.vuln, REG.secrets, REG.test-race, REG.test-linux, REG.sim-full, REG.fuzz, REG.demo-smoke, REG.compose-smoke (macOS host; Linux in the pinned golang container) |
| AC-17 | C.mutants: M1..M11 (A-06; M3 as literal skip) and M12, each caught |
Security: T-11 — AC-08 (b, c, c′, c″, d, d′), M1, M3, M12; T-21 — AC-01, AC-02, AC-13. Security tooling baseline: REG.static (gofmt, vet, staticcheck, stdlib guard), REG.vuln (govulncheck), REG.secrets (gitleaks), race (REG.test-race) — all in thresholds. No failure on the baseline (BASE, BASE.check exit 0).
