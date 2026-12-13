# Task state: client-api

Status: done
Previous status: in-progress (delivery sessions 1–2)
Previous status: ready (issue session, goal r5)
Previous status: planned (plan; no contract)
Last updated: 2026-12-13 (factory delivery session, `/proven:deliver client-api --factory`)
Plugin version: 3.15.0
Mode: factory, mandate profile r10 (mandate Q-068, Q-069, Q-073; budget Q-081; fuzz times Q-083; checkpoints Q-088; Q-089)
Contract: `goal.md` revision 5; approval: mandate r10, issue rule, contract review round 4 (PASS on r4; r5 = r4 plus the round 4 minor remedies and notes only; `review.md`). The owner approved the mandate, not this contract.
Project profile revision / architecture baseline: r10 / accepted (Q-050..Q-053)
Normative input identities: contracts.md r21 (written in this session from goal r5 A-11; r20 before); ADR-0001, ADR-0002 r4, ADR-0003 r2; threat model (T-18..T-22, T-31; no change); mempool goal r4; kv-app goal r4 (A-01); evidence goal r3 (A-04, A-07)
Base commit: 100c7bc0aaaa5b8b8c1cb202dedf2176be4fab96 (`main`; the code outside `proven/` is the same as cd9e16d and as merge 47a7e11 of mass-runner candidate fdae441: `git diff --stat cd9e16d 100c7bc -- . ':!proven'` is empty)
Candidate: 03e9a47111 (`factory/client-api`; candidate 3, code = cebecbe = candidate 2 36924ed plus repair round R2: commits 1ae87e1, cebecbe, test file `internal/api/client_test.go` and the `cmd/consensusctl/main.go` comment only; earlier: candidate 2 36924ed, candidate 1 8f29322)
Machine record: `evidence.json` (base 100c7bc, contract 5, approval "mandate r10")
Candidate identity exclusions: none
Integration checkout/branch: `/Users/romanmiakotin/factory/consensus`, branch `factory/client-api` from `main` 100c7bc
Protected pre-existing changes: `proven/factory/denials.md` and `proven/factory/sessions/*` (driver records; not task files; not staged by this task)
Linked risks: RISK-28 (open; response R-11, A-07, AC-12), RISK-39 (open; reduce, A-12), RISK-11 (open; real-TCP ACs), RISK-33 (open; owner at the release gate), RISK-23, RISK-30

## Model confirmation
| Role | Expected | Actual/confirmed | Verification source |
|---|---|---|---|
| Coordinator (issue session d8ce314c) | Opus | claude-opus-5-5 | driver record `proven/factory/sessions/d8ce314c-18d4-4517-899f-5dde2409ecf1.json` (coordinatorOk, modelsOk true) |
| `proven:reviewer` contract review rounds 1–4 (ad1cf2b7510b8e4f0, ada298b8d741589aa, a05197b318c4eb789, ac568c52adfecad47) | Opus | claude-opus-5-5 (each) | same driver record |
| Coordinator, workers and reviewers (delivery session 1, 013ee974) | Opus / per profile | confirmed (coordinatorOk, modelsOk true) | driver record `main:proven/factory/sessions/013ee974-2883-4d0a-b7d3-087bc2520fe0.json` (commit 378e90a on `main`) |
| Coordinator (delivery session 2, this one) | Opus | pending (driver) | driver record |
| Workers and reviewers of delivery session 2 | per profile | pending (driver) | driver record |

## Current design and decisions
No ADR and no architect session: `goal.md` r5 fixes the Go forms, status codes, problem members, CLI arguments, the `Tx` queue form (A-07) and the loop request rule; the delegated choices (goal §Delegated choices) are implementation details. The changes stay in `internal/api`, `internal/runtime`, `internal/node` (`Query`), `internal/transport` (`Tx` queue), `cmd/node` (server constructor) and `cmd/consensusctl`; no new package, no dependency; ADR-0001, ADR-0002 r4 and ADR-0003 r2 are sufficient. Mandate decisions A-01..A-12 (RAT-156..RAT-167) and the carried check to demo (RAT-168), pending ratification.

## Interface contracts
`goal.md` §Interface contracts (accepted with the contract under the mandate). Written into `proven/architecture/contracts.md` as revision 21 in this session (A-11, RAT-166): "C2 node method `Query` (revision 21)", "C6 clarifications (revision 21)", "C7 note (revision 21)". No change of the C1, C2, C3, C4 or C10 text.

## Work plan (dependencies and owners)
| Worker | Agent | Checkout / branch | Owned write paths | ACs | Depends on |
|---|---|---|---|---|---|
| W1 transport | `proven:integrator` | `.claude/worktrees/client-api-w1`, branch `client-api-w1` from f66c320 | `internal/transport/**` | AC-12 (a), (c); R-11 | none |
| W2 CLI | `proven:integrator` | `.claude/worktrees/client-api-w2`, branch `client-api-w2` from f66c320 | `cmd/consensusctl/**` | AC-10, AC-11 (a)–(d), (f1), (f2); R-09, R-10 | C6/C7 r21 only (no Go dependency on W3) |
Routing note: the first `proven:implementer` starts (4 agents) stopped before any edit: the native `isolation: worktree` of the implementer profile made worktrees from 2dbfbfc (an old commit, not `main`), as delivery policy section 5 warns. They left four clean worktrees `.claude/worktrees/agent-*` (no changes; removal needs the owner, because the driver denies worktree deletion). W1 and W2 run as `proven:integrator` (Sonnet, the same family) in worktrees that the coordinator made with `git worktree add` from f66c320.
| W3 integration | `proven:integrator` | `/Users/romanmiakotin/factory/consensus`, `factory/client-api` | `internal/api/**`, `internal/runtime/**`, `internal/node/**`, `cmd/node/**`, `Makefile`, the C-02 setup-only test changes; then merges W1 and W2 | baseline run; AC-01..AC-09, AC-13, AC-17, AC-18; then AC-11 (e), AC-12 (b) | W1, W2 for the merge |
Shared resources: test ports are `127.0.0.1:0` (ephemeral); AC-10 (f) uses port 27000 only when free. The coordinator owns `proven/`.

## Worker results
- W1 done: branch `client-api-w1` commit 557bd31 (`internal/transport/transport.go`, new `internal/transport/txqueue_test.go`). Worker run (not candidate evidence): gofmt, vet, `go test -race ./internal/transport/` (9.7 s), archtest, exit 0; AC-12 (a) TxDropped 3976, non-Tx drops 0, 4096 votes in order, 1024 Tx; AC-12 (c) non-Tx drops 0, TxDropped > 0 (30/30 runs). Mutants M13, M14 killed. Worker risk: AC-12 (c) relies on a small test read buffer; port reuse in AC-12 (a).
- W2 done: branch `client-api-w2` commit 6a648fd (`cmd/consensusctl`: new `client.go`, `load.go`, `client_test.go`, `load_test.go`; `main.go` usage and dispatch; `evidence.go` routes `evidence list`; `evidence_test.go` only the C-02 case `list` → `nope`). Worker run: gofmt, vet, `go test -race ./cmd/consensusctl/ ./internal/archtest/` (14.8 s), staticcheck, exit 0. Mutants M15, M16, M22, M25, M26 killed. Worker choices where the goal is silent (for the code review): a transport error on `POST /tx` counts as submitted, not accepted or rejected; 3xx is an error answer; `--addr` not validated (bad value = exit 1); time zero = first POST start.
- W3 done: branch `factory/client-api` commits 8142a39 (node `Query`), 43e7cfe (runtime `SubmitTx`/`Query` through the loop), d651ce0 (api `POST /tx`, `GET /kv`, common rules, `NewServer`; `cmd/node` uses it), 2260ed9 (test fixes), ea3330a (gofmt). Baseline `BASE-test-race` (`go test -race ./...` on f66c320, code = base) exit 0: no baseline failures. Worker records `W3-vet`, `W3-test-pkgs`, `W3-make-check`, `W3-fuzz-30s`, `W3-test-all` exit 0 on ea3330a (slice, not candidate; dropped at the candidate). Mutants M1–M12, M17–M21, M23, M24 killed (M12 after a test fix; M11 by `-race`; M23/M24 end as test timeout/fail). Worker notes for the review: other source errors → 503; `HEAD` on a GET path → 405; no 5xx log line (the api package has no logger); AC-09 CLI parts left as TODO for the merge.
- I1 (integrator) done: merges a4b130a (W1), 3ddc676 (W2), no conflicts; 8f29322 `internal/runtime/client_test.go`: AC-09 CLI parts through the built `consensusctl` binary (`os/exec`; `cmd/consensusctl` is package main), AC-11 (e), AC-12 (b) (16 clients, 6000 tx, ≥ 4500 accepted checked; counters read through `rt.tr` in package `runtime`). Durations under `-race`: AC-09 2.5 s, AC-11 (e) 6.9 s, AC-12 (b) 9.3 s, AC-07 a/b 1.5/0.4 s, AC-18 a/b/c 0.2/2.2/1.2 s; package `internal/runtime` 44–47 s. `I1-test-race` (`go test -race ./...`) exit 0 on 8f29322; `make check` exit 0 (not recorded). Integrator note: AC-12 (b) does not assert `TxDropped() > 0` (the goal does not ask for it); its validity condition (≥ 4500 accepted, so > 4096 `Tx` frames for node 3) is asserted; the fail on the base queue is the AC-14 mutant M13.

## Evidence (candidate 8f29322; records run at bdf3d8f, code = 8f29322)
| ID | Command | Exit | Result |
|---|---|---|---|
| BASE-test-race (baseline) | `go test -race ./...` on f66c320 (code = base 100c7bc) | 0 | no baseline failures |
| I1-test-race | `go test -race ./...` | 0 | full suite; 11 of 18 packages replayed from the Go test cache (correction after review CA-CODE-04; the earlier text said "uncached"); `internal/runtime` 44–47 s |
| REG steps (`proven-check regress client-api`, r10 table) | static, vuln, secrets, test-race, test-linux, sim-full, fuzz, demo-smoke, compose-smoke | 0 each | durations 1, 2, 5, 0 (cached), 265, 10, 587, 25, 8 s. The `test-race` step replayed the Go test cache of the identical uncached I1-test-race run on the same code (`go clean -testcache` is denied by the driver); `test-linux` ran the full suite uncached in the golang container (`-count=1`). `fuzz` includes `FuzzTxRequest` (AC-13), 19 targets. |
| CAND-seed42 | `go run ./cmd/sim -seed 42` | 0 | PASS, digest bb372b41…8a89 |
| CAND-ac15-digests | `git diff --no-index --exit-code` of `evidence-notes/digests-base.txt` and `digests-cand.txt` | 0 | AC-15: 1001 lines each (seed 42 + full-mode seeds 1..1000), equal; SHA-256 84e96e82…5d86a each (`evidence-notes/ac15.md`); coordinator ran the compare because the driver denied `cmp` |
AC-14 (`evidence-notes/mutants.md`, worktree `.claude/worktrees/client-api-mut` at 8f29322, never committed): M1..M26 applied one at a time; 26 of 26 killed (each test run exit 1; control runs of the same test sets on the unmutated tree pass). M24 killed by the 300 s timeout of `TestCA_AC18c`; M10 run on the 405 answer only; M13 does not fail AC-12 (b) (information; AC-12 (a), (c) kill it). Diffs and logs: `evidence-notes/mut-M*.diff`, `mut-M*.log`.
Review gate: `proven-check task client-api --gate review` PASS (0 fail, 0 warn). Review package: `review-evidence/` (identity, diffs by concern; 21 paths).

### Candidate 2 (36924ed) — repair round R1
Commits a98824a (api: escapes tests, HEAD as GET, ASCII localhost, chunked/Expect/escaped-duplicate/duplicate-charset tests), c5eb126 (transport: non-`Tx` drop log count, writer priority only between the two queues), d7e0643 (CLI AC-10 (a) against `api.Handler`), 36924ed (AC-12 (b) waits for node 0 height + 2 before the counters). Tests that failed before their fix: `TestTxQueue_OtherDropLogStepsIgnoreTxDrops`, `TestCA_HeadIsGetWithoutBody`, `TestCA_LoopbackHostLocalhostASCII`; AC-12 (b) now fails under M13. The CA-SEC-03 tests passed on the old code (coverage, not defects).
| ID | Command | Exit | Result |
|---|---|---|---|
| R1-test-race | `go test -race -count=1 ./...` | 0 | 256 s, uncached |
| R1-ac10-verbose | `go test -race -count=1 -v -run TestAC10 ./cmd/consensusctl/` | 0 | AC-10 (f) ran (no skip) |
| R1-fuzz-txrequest (security) | `go test -run NONE -fuzz FuzzTxRequest -fuzztime 60s -fuzzminimizetime 0 ./internal/api/` | 0 | 15.2 M execs, counter rises the whole minute (CA-SEC-02 / CA-CODE-07) |
`make check` exit 0 (`evidence-notes/R1-make-check.log`, not a recorder item). Mutants on 36924ed (`evidence-notes/mutants.md` "Round 1 repairs"): M1, M2, M3, M4, M10, M13 (unit and AC-12 (b)), M14, M16, M27 (new, valid escapes rejected), M28 (new, `strings.EqualFold`), M29 (new, HEAD disabled): 12 of 12 killed. The other mutants of A-10 touch code that R1 did not change (node, runtime, CLI code, decoder member rules); their candidate 1 results stand.
AC-15 carries over: R1 changed only `internal/api`, `internal/transport` and test files of `cmd/consensusctl` and `internal/runtime`; `go list -deps ./cmd/sim ./internal/sim/...` contains none of `internal/api`, `internal/transport`, `internal/runtime` (project) or `cmd/consensusctl`, so the sim code and its digests are the same as at 8f29322 (equal to the base, `evidence-notes/ac15.md`). The record CAND-ac15-digests of candidate 1 was dropped (it ran on the earlier candidate); its log stays. `sim-full` and CAND-seed42 run again on candidate 2.

Without CI: the last full regression run (vuln, e2e: demo-smoke, compose-smoke) is mass-runner candidate fdae441, 2026-12-13 (`proven/tasks/mass-runner/evidence.json`), less than one day ago; no extra start run.
Baseline run: W3 runs `go test -race ./...` on the base before code changes (kind baseline).

### Candidate 3 (cebecbe; records commit b59759d) — final evidence
Environment: macOS (darwin) checkout `/Users/romanmiakotin/factory/consensus`, Go of the project toolchain; `test-linux` in the pinned golang container; Docker for compose-smoke. Code of cebecbe = code of 03e9a47, bac45f6, b59759d (`git diff --stat cebecbe <rev> -- . ':!proven'` empty, checked by the coordinator).
| ID | Command | Exit | Result |
|---|---|---|---|
| R2-test-race | `go test -race -count=1 ./...` | 0 | 252.7 s, uncached, 18 of 18 packages ok |
| R2-fuzz-txrequest (security) | `go test -run NONE -fuzz FuzzTxRequest -fuzztime 60s -fuzzminimizetime 0 ./internal/api/` | 0 | 14.57 M execs |
| REG (`proven-check regress client-api --fresh`) | static, vuln, secrets, test-race, test-linux, sim-full, fuzz, demo-smoke, compose-smoke | 0 each | 1, 2, 5, 22 (cached replay of R2-test-race; uncached runs: R2-test-race and test-linux), 263, 10, 585, 34, 8 s; total 929 s |
| CAND-seed42 | `go run -buildvcs=true ./cmd/sim -seed 42` | 0 | PASS, heights [10 10 10 10], 267 events, digest bb372b41…8a89 (equal to base) |
| CAND-ac15-digests | `git diff --no-index --exit-code evidence-notes/digests-base.txt evidence-notes/digests-cand3.txt` | 0 | AC-15: 1001 lines each, SHA-256 84e96e82…5d86a each (`ac15.md`) |
AC-14 (`mutants.md` "Candidate 3 (cebecbe), all mutants"; worktree `.claude/worktrees/client-api-mut` at cebecbe, clean after the runs): M1..M29 applied one at a time by hand: 29 of 29 killed (M24 by the 300 s timeout of `TestCA_AC18c`; M20 with the disclosed worktree-only `Logf` edit, fails both AC-17 (b) assertions); control runs A, N, T, R, C exit 0. Every `mut-M*-r3.log` shows `FAIL` or the timeout panic (coordinator check).
Acceptance: AC-01..AC-18 pass on cebecbe (the API, runtime, transport, node and CLI tests in R2-test-race and REG.test-linux; AC-13 fuzz; AC-14 mutants; AC-15 digests; AC-16 = the full regression; AC-10 (f) and AC-09 CLI by the built binary). Not satisfied: none. Not run: none. Baseline failures: none (BASE-test-race).
Review gate: `proven-check task client-api --gate review` PASS (0 fail, 0 warn) on candidate 3.

Final gate: full regression run `proven-check regress client-api --fresh` on candidate 3 (above).
Threat model entries covered and updates: T-18 (C-05, compose-smoke), T-19 (AC-03, AC-04), T-20 (AC-03, AC-17, AC-18), T-21 (AC-01, AC-03, AC-13), T-22 (AC-07), T-31 (AC-12); threat model r13 (T-20, T-21, T-31 text; RAT-169, Q-128).
Security tooling results vs thresholds and exceptions: `make check` (gofmt, vet, staticcheck, stdlib guard), `make vuln` (no finding), `make secrets` (no finding) exit 0 on candidate 3; no exception. Not applicable: TLS and authentication (Q-022, NFR-08), ASVS (Q-022), browser end-to-end and visual tests (no browser layer, Q-023), request smuggling (no proxy), HTTP/2 (not enabled), migrations, load SLOs, alerts and runbooks (no deployment and no SLO in this profile; no new failure mode outside the API answers).

## Review and minimality
Contract review rounds 1–3 FAIL (4, 2, 1 major), round 4 PASS (3 minor, 2 notes; remedied in r5). Code review round 1 on 8f29322 (general + security, two new Opus reviewers): CHANGES_REQUIRED, 0 blocker, 1 major (CA-CODE-01 = CA-SEC-01), minors and notes; all accepted, repair round R1 (`review.md`). Round 2 on 36924ed (general + security, two new Opus reviewers): PASS, 0 blocker, 0 major; minors CA-R2-01, CA-R2-02, CA-R2S-01 repaired (R2, threat model r13), notes recorded. Round 3 on cebecbe (one new Opus reviewer, R2 delta and candidate 3 evidence): PASS, notes only (CA-R3-01..05, recorded). Minimality: no unnecessary product code found in any round; the R2 delta is test code and one comment; not added: a C6 text change for `HEAD` (CA-R2-06), a CLI output filter (CA-R2S-02), load counter changes (CA-R2-03, CA-R2-04).
Contracts: the candidate agrees with goal r5 §Interface contracts and contracts.md r21 (rounds 2 and 3). ADRs: none needed (ADR-0001, ADR-0002 r4, ADR-0003 r2 hold; archtest in the suite).

## Checkpoints and recovery
Issue session records committed on `main` (100c7bc). Delivery branch `factory/client-api`.
Merged into `main` by `proven:integrator`: merge commit a7b2437 (main was at 378e90a); `git diff --stat cebecbe a7b2437 -- . ':!proven'` empty. Smoke set on `main`, all exit 0 (logs `evidence-notes/smoke-main/`, commit 9280a26): build, vet, S-F1..S-F6 with seed 42, the determinism pair (`-seed 42` two times, same `git hash-object` a4f3fdaa…), demo-smoke. Not pushed.

## Blockers and next action
Delivery session 1 stopped (driver: no run outcome) during the full regression run on candidate 2: REG static, vuln, secrets, test-race, test-linux, sim-full done on 36924ed (records commit 8f03b3f); REG.fuzz interrupted (log changed after record), REG.demo-smoke, REG.compose-smoke and CAND-seed42 stale (candidate 1). Review package round 2 prepared (`review-evidence/round2/`).
Session 2 (resume): verified refs (`factory/client-api` a31d046, candidate code 36924ed; `main` 378e90a = 100c7bc + driver records only). Next: `proven:integrator` finishes the regression (`proven-check regress client-api` resume: fuzz, demo-smoke, compose-smoke) and CAND-seed42 in the foreground; then the code review round 2 (new Opus reviewer) on candidate 2.
Session 2: full regression on 36924ed complete (REG fuzz 585 s, demo-smoke 29 s, compose-smoke 8 s exit 0; CAND-seed42 PASS digest bb372b41…8a89; commit 7987c75). Code review round 2 on 36924ed: PASS, 0 blocker, 0 major (`review.md`); threat model r13 (RAT-169) for CA-R2S-01. Next: repair round R2 (`proven:integrator`, test-only and comment: CA-R2-01, CA-R2-05) → candidate 3; then AC-14 mutants M1–M29 and the AC-15 compare on candidate 3 (CA-R2-02), full regression, and a focused Opus review of the R2 delta.
Repair round R2 done: 1ae87e1 (AC-17 (b) valid slow body; package comment), cebecbe (AC-17 (b) sends to the end, so the no-call check can fail; M20 now fails it: `SubmitTx got 1 calls, want none`, `evidence-notes/mut-M20-r2.log`; correct code 10.0 s). Candidate 3 recorded; R1-* records dropped (logs stay). Next: `proven:integrator` on candidate 3: mutants M1–M29 (AC-14), AC-15 digest compare, `-count=1` suite, `FuzzTxRequest` 60 s, full regression `--fresh`, seed 42.
Candidate 3 verified and reviewed (above). Done gate `proven-check task client-api --gate done` PASS (0 fail, 0 warn). Owner queue: OQ-73 (ratification RAT-156..RAT-169), OQ-74 (worktree removal). Next: `proven:integrator` merges `factory/client-api` into `main` and runs the smoke set.
No blocker.
Resume: `/proven:deliver client-api` from a new Opus session in `/Users/romanmiakotin/factory/consensus`.
