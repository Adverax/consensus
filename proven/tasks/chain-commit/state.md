# Task state: chain-commit

Status: done
Previous status: in-progress (delivery session)
Previous status: ready (issue session, `/proven:elicit chain-commit --factory`)
Previous status: planned (plan, factory readiness)
Last updated: 2026-12-11 (delivery session, `/proven:deliver chain-commit --factory`)
Plugin version: 3.15.0
Mode: factory, mandate profile r10 (mandate Q-068, Q-069, Q-073; budget Q-081; fuzz times Q-083; recovery rule Q-082; checkpoints Q-088)
Contract: `goal.md` revision 4, approval/source mandate r10, issue rule, contract review round 3 PASS (`review.md`; r4 = r3 plus the round 3 minor remedies only) (sha256 60d145607214a019b10b48954ef4c5241a98c743822a35abd9bba7936b67628a)
Project profile revision / architecture baseline: r10 / accepted (Q-050..Q-053)
Normative input identities: contracts.md r15 (C1, C2, C3, C10 frozen); threat model r9 (T-11, T-12); skeleton.md §Proposed task sequence rows 6, 7, 13, §Test strategy; design review 1 DRV-01; ADR-0002 r4, ADR-0003 r2, ADR-0004 r4; consensus-core goal r4 and message-validation goal r4 (non-goals name this task)
Base commit: 11deb06ed4b1dee900eee055b5a7e9e7dcb0b4ab (`main` at delivery start; code outside `proven/` = lock-properties merge 1dbef56; recorded with `proven-check set --base`)
Candidate: a4fd09b (commit a4fd09b05 on `factory/chain-commit`; records commit 6cf3773 changes only `proven/`)
Machine record: `evidence.json` (written only with `proven-check set` and `proven-check run`)
Candidate identity exclusions: none
Integration checkout/branch: `~/factory/consensus`, branch `factory/chain-commit` (from `main` 11deb06); one writer: `proven:integrator` (sequential; no parallel workers — one package boundary, one critical path)
Protected pre-existing changes: `proven/factory/` driver records (not task paths)
Linked risks: RISK-23 (open; A-03 time budget), RISK-24 (open; vote-conflicts; AC-06 is a regression test for it), RISK-15 (open; block-sync), RISK-26 (new, open; monitor; decide by the kv-app contract; not a blocking risk of this task)

## Model confirmation
| Role | Expected | Actual/confirmed | Verification source |
|---|---|---|---|
| Coordinator | Opus | Opus 5.5 (session model) | driver session record |
| Contract reviewers (rounds 1–3) | Opus | `proven:reviewer` claude-opus-5-5 (3 agents, modelsOk true) | driver record `proven/factory/sessions/925e1641-8c9d-4462-9111-3aa3d7a09b9d.json` (issue session) |
| Coordinator (delivery) | Opus | pending (driver) | driver session record |
| Integrator (delivery) | Sonnet | pending (driver) | driver session record |
| Code reviewer (delivery) | Opus | pending (driver) | driver session record |

Without CI (delivery policy section 4): the last `make vuln` and full end-to-end runs (demo-smoke, compose-smoke) are in `proven/tasks/lock-properties/evidence.json` (REG.* items, 2026-12-11), less than one day before this start; no extra run at the start. The full regression run of this task runs them again on the last candidate.

## Current design and decisions
`VerifyCommit` in `internal/chain` (A-01, RAT-45); full C10 `Valid` in the node port with the StateHash compare of the stub (A-02, RAT-46; execution in kv-app, carried check RAT-49); test parameters (A-03, RAT-47); mutants V1–V7 (A-04, RAT-48). No ADR. No architect session: the only boundary is the Go form of a frozen C10 function (interface contract in the delegated authority). The current architecture is sufficient: `internal/chain` depends only on `types` (ADR-0003), the change adds no goroutine, time or I/O (ADR-0002). Security areas not applicable: injection, authn/authz matrix, SSRF, LLM, data exposure, file upload (no such input or asset in this change); applicable: T-11, T-12 (negative tests AC-02..AC-05), resource use (at most n signature checks per proposal; `Valid` cached per proposal).

## Interface contracts
`chain.VerifyCommit(vs types.ValidatorSet, chainID string, h types.Height, blockHash types.Hash, c types.Commit) bool` (A-01; C10 semantics unchanged). `CheckBlock`/`Expect` form: delegated, internal. No wire, storage, CLI, HTTP or C1 change.

## Evidence
Environment: macOS (owner laptop), Go 1.27.5; Linux through `make test-linux` (Docker). All items in `evidence.json`, logs in `evidence/`.
- Baseline on 11deb06: BASE (`go test -race ./...`), BASE.check (`make check`), BASE.sim1..BASE.sim20, BASE.sim42 (`go run -buildvcs=true ./cmd/sim -seed k`) — exit 0 each. No failure on the base.
- Candidate a4fd09b (kind `check`), exit 0 each: C.race (`go test -race -count=1 ./...`), C.ac-tests (15 `TestCC_` tests, `-race -count=1 -v`), C.check (`make check`), C.sim1..C.sim20, C.sim42, C.diff-frozen (`contracts.md` unchanged: empty), C.diff-tests.
- AC-09 (a): the 21 `PASS … digest=` lines of base and candidate are equal (integrator compare; logs BASE.simk / C.simk).
- AC-03: (a) and (c) 1000 commits per validator set; (b) 6 commits per set (A-03; integrator claims, not recorded: 16 took about 90–100 s, 8 about 54 s; recorded: 6 take about 47 s for all AC-03 tests in C.ac-tests; floor 4 not reached; RISK-23; review finding CC-R1-01).
- AC-07: fault-free seed 42 — 40 heights checked, ≥ 5 per node; 50 fault seeds — 1293 stored heights checked, 278 commits with round ≥ 1, 35 runs end `liveness` (permitted, RISK-21).
- AC-10: mutants V1–V7 each make AC-01..AC-04 tests fail (`evidence/mutants/results.md`, `V1.diff`..`V7.diff`; plain `go test`, not recorded runs; the candidate is clean after each revert; C.ac-tests ran again after the mutants).
- C-02 changed existing test file: `internal/chain/chain_test.go` (`valid2` LastCommit gets real signatures of validators 0..2, and `Expect` gets `Validators`, because `CheckBlock` now verifies the signatures). No test removed or weakened.
- Full regression (`proven-check regress chain-commit`, r10 table) on a4fd09b: static, vuln, secrets, test-race, test-linux, sim-full (1000 seeds, 2 s), fuzz (30 s per target, 429 s), demo-smoke, compose-smoke — all exit 0; total 580 s, within the 15 min end-to-end limit and NFR-04.

## Review and minimality
Contract review rounds 1–3 in `review.md` §Contract review (round 3 PASS on r3).
Code review round 1 on a4fd09b: PASS (0 blocker, 0 major; minor CC-R1-01 and CC-R1-02 accepted as recorded residuals, 5 notes without change), `review.md` §Code review. Handoff: `review-package.md`, `evidence/review-r1-diff.patch`. Verdict recorded with `proven-check set --review PASS --round 1`. Minimality: one function of about 20 lines, one `Expect` field, one call in `CheckBlock`, one line in `node.go`; no new dependency; nothing removed as unnecessary (no unnecessary code found).
Interface contracts: A-01 form only (`chain.VerifyCommit`), accepted under the mandate (RAT-45); `contracts.md` unchanged (C.diff-frozen). No ADR (no important decision).

## Checkpoints and recovery
Contract records committed on `main` in the issue session. Delivery: code candidate a4fd09b, check records 6cf3773 and later `proven:` commits on `factory/chain-commit`. Merged into local `main` by the integrator: merge commit 8fe31a8 (no conflict; code on `main` = candidate a4fd09b). Smoke set on `main` (SMOKE.build, SMOKE.vet, SMOKE.sim42a, SMOKE.sim42b, SMOKE.demo) exit 0 each; sim42 digest e251557a…756a8a equals C.sim42; records commit 9f64cc3. Registers updated: requirements (F-03, F-06 partial; chain-commit rows verified), risks (RISK-23, RISK-26 reviewed), owner queue OQ-47 (ratification RAT-45..RAT-49, deferred to the release by Q-088).

## Blockers and next action
No blocker. Merge and smoke set done. Next: the driver selects kv-app (carried check RAT-49, RISK-26). M3 continues without a checkpoint stop (Q-088); ratification of RAT-45..RAT-49 waits for the release batch (OQ-47, Q-088).

Resume: `/proven:deliver chain-commit` from a new Opus session in the specified checkout.
