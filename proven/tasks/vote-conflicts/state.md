# Task state: vote-conflicts

Status: in-progress
Previous status: ready (factory issue session, goal r3)
Previous status: planned (plan; new task after checkpoint M2, owner Q-089)
Last updated: 2026-12-11 (factory delivery session, `/proven:deliver vote-conflicts --factory`)
Branch: `factory/vote-conflicts` from `main` 26eb563 (code outside `proven/` equal to base 55463b6)
Plugin version: 3.15.0
Mode: factory, mandate profile r10 (mandate Q-068, Q-069, Q-073; budget Q-081; fuzz times Q-083; checkpoints Q-088; task and C1 behavior change Q-089)
Contract: `goal.md` revision 3, ready; approval: mandate r10, issue rule, contract review round 2 (PASS on r2; r3 = round 2 minor remedies only), design review round 1 PASS; `review.md`. The owner approved the mandate and the C1 inv. 4 behavior change (Q-089), not this contract.
Project profile revision / architecture baseline: r10 / accepted (Q-050..Q-053)
Normative input identities: contracts.md r17 (C1 inv. 4, inv. 6 sentence, `KnownVotes` comment; RAT-70; C2, C3, C4, C10 unchanged); threat model r10 (T-04, T-05, T-09; RAT-71); `design-note.md` (architect design, design review PASS); `proven/plan.md` §Carried checks (lock-properties → vote-conflicts in; RAT-80 out); consensus-core goal r4 and lock-properties goal r7 (texts superseded by C1 r17, history only)
Base commit for delivery: 55463b6 (`main` at the issue session; code outside `proven/` = mempool merge 7014f67)
Candidate: 7300076506e7ebeec963543e84e63306a23541db (`factory/vote-conflicts`; review round 1 repairs, test files only; checks committed in 1e8c8a9)
Previous candidate: 1991146d5fc0532fae1fa9e10fff2d3b3ebeded7 (code review round 1 CHANGES_REQUIRED)
Linked risks: RISK-24 (response agreed by the owner, Q-089; applied by this task), RISK-29 (new; monitor; C-05), RISK-12 (reviewed), RISK-23 (test time, A-07)
Open questions: none. Parked by: none.

## Model confirmation
| Role | Expected | Actual/confirmed | Verification source |
|---|---|---|---|
| Coordinator (issue session) | Opus | claude-opus-5-5 | session model ID; the driver confirms after the session (delivery policy section 13) |
| Architect (design) | Opus | `proven:architect` (Opus by its definition) | driver session record |
| Design and contract reviewer (round 1), contract reviewer (round 2) | Opus | `proven:reviewer` (Opus by its definition), 2 new agents | driver session record |

| Coordinator (delivery session) | Opus | pending (driver) | driver session record |
| Integrator (code, tests, checks) | Sonnet | pending (driver) | driver session record |
| Clerk (evidence package) | Sonnet | pending (driver) | driver session record |
| Reviewer (last review) | Opus | pending (driver) | driver session record |

Driver result of the previous session (issue session 005e72ae): coordinator claude-opus-5-5; architect and 2 reviewers claude-opus-5-5; `modelsOk: true`; no denials (`proven/factory/sessions/005e72ae-80ec-422f-81b0-983693fd2c4d.json`).

## Delivery plan
- Design: `design-note.md` (architect, design review PASS). No new ADR: the decision is the C1 r17 contract text (accepted (mandate), RAT-70) with assumptions A-01..A-08 (RAT-72..RAT-79); the current architecture (ADR-0002, ADR-0003, ADR-0007) is sufficient, the change is private to `internal/consensus`.
- Interface contract: C1 r17 (`proven/architecture/contracts.md` §C1). No other boundary changes (no Go signature change).
- Work: sequential, one `proven:integrator` in the main checkout on `factory/vote-conflicts` (one package, one owner; parallel work gives no benefit). Write paths: `internal/consensus/**` only (C-05).
- Baseline: the code at HEAD 26eb563 equals 55463b6 outside `proven/` (`git diff --stat f7f91f3 55463b6 -- . ':!proven'` empty: the mempool full regression on f7f91f3, 2026-12-11, all steps exit 0, `proven/tasks/mempool/evidence.json`, is the recorded full run of the same executable inputs). This task records its own baseline run `BASE` (`go test -race ./...`) and the base sim digests (AC-12) before the code changes.

## Checks (recorded by `proven-check run`; logs in `evidence/`)
| ID | Command | Code | Exit | Result |
|---|---|---|---|---|
| BASE | `go test -race ./...` | 55463b6 code (HEAD 7b9824c) | 0 | pass; `internal/consensus` 30.7 s |
| BASE.sim | digest list: seed 42 and seeds 1..1000 (helper in git-ignored `.demo/simdigest/`, calls the sim runner; `cmd/sim -mode full` prints no per-seed digest) | base code | 0 | 1001 digests |
| C.test-race | `go test -race -count=1 ./...` | 1991146 | 0 | pass; `internal/consensus` 37.6–38.0 s (+7 s, A-07 limit 30 s) |
| C.check | `make check` | 1991146 | 0 | pass |
| C.ac12, C.ac12.cmp | candidate digest list; `git diff --no-index --exit-code` with the base list | 1991146 | 0 | equal, 1001 lines (AC-12) |
| C.ac12.s42a/b, C.ac12.s42cmp | `go run ./cmd/sim -seed 42` twice, compare | 1991146 | 0 | equal; digest 15cc4dcf…489c = base |
| C.fuzz | `make fuzz FUZZTIME=30s` | 1991146 | 0 | pass (AC-09 b) |
| C.scope | `git diff --exit-code --stat 55463b6 HEAD -- . ':!proven' ':!internal/consensus'` | 1991146 | 0 | empty (C-05, AC-14) |
| C.mutants | M1..M11 one at a time, reverted (`evidence/mutants.md`); clean-tree check | 1991146 | 0 | all killed (AC-15) |
The C.* rows above ran first on 1991146 and again with the same IDs on 7300076 (all exit 0; `internal/consensus` 37.97 s under `-race`). Added: BASE.time — `go test -race -count=1 ./internal/consensus` on worktree `bin/vc-base` at 55463b6, exit 0, 28.8 s (A-07: +9 s, limit 30 s). Mutants on 7300076: M1..M11 (M6a, M6b) all killed, diffs and logs in `evidence/mutants/` (VC-R1-03). Digest helper source: `evidence/simdigest-main.go.txt`, SHA-256 1f4bc6ee…c938 (VC-R1-04).
Environment: macOS (darwin), local Go toolchain, Docker Desktop for the Linux steps. Changed tests with old and new assertions: `evidence/test-changes.md` (AC-13).

## History
- 2026-12-11 — delivery: integrator (Sonnet) baseline BASE, BASE.sim; candidate 1991146 (product code `consensus.go`, `rules.go`; tests in `internal/consensus` only); candidate checks all exit 0; mutants all killed. Note: the unused test helper `settleSafety` was removed (staticcheck); `TestVC_AC10b` signs the Commit entries of the unsigned lock-properties net inputs before `VerifyCommit`.
- 2026-12-11 — issue session: architect design (`design-note.md`); C1 r17 and threat model r10 written; goal r1; review round 1 (design PASS, contract FAIL: VC-C-01, VC-C-02 major); goal r2; review round 2 (contract PASS, minors); goal r3 `ready` under the mandate. Registers: RAT-70..RAT-80, Q-101, Q-102, RISK-29, requirements rows; plan row `ready` and carried checks RAT-80.

## Next
`/proven:deliver vote-conflicts --factory` (the driver starts it). Delivery base 55463b6 or the `main` commit of the contract records (code outside `proven/` unchanged).
