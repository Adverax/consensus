# Task state: wal-signguard

Status: done
Previous status: in-progress (delivery session 1)
Previous status: ready (issue session, goal r5 under the mandate)
Previous status: planned (plan; M4 after sim-faults and chain-commit)
Last updated: 2026-12-12 (delivery session 1, `/proven:deliver wal-signguard --factory`)
Branch: `factory/wal-signguard`, fast-forwarded to `main` 2dbfbfc at the session start (2dbfbfc adds only `proven/` records after e9faf55). Merge into local `main` after `done` by `proven:integrator`, then the smoke set.
Plugin version: 3.15.0
Mode: factory, mandate profile r10 (mandate Q-068, Q-069, Q-073; budget Q-081; fuzz times Q-083; checkpoints Q-088; Q-089)
Model confirmation: previous session (`/proven:elicit wal-signguard --factory`, b462d760): driver record `proven/factory/sessions/b462d760-….json`, coordinator claude-opus-5-5, modelsOk true. Earlier issue session d869b827: four `proven:reviewer` on claude-opus-5-5, models confirmed (Q-107). This session: `pending (driver)`.
Contract: `goal.md` revision 5; approval: mandate r10, issue rule, contract review round 4 (`review.md`). The owner approved the mandate, not this contract.
Project profile revision / architecture baseline: r10 / accepted (Q-050..Q-053)
Normative input identities: contracts.md r18 (written this session: r17 plus "C5 record layouts (revision 18)" and one C6 line, A-01, A-09, C-01); ADR-0005 r10; ADR-0006 r6; ADR-0008 r2; threat model T-08, T-14..T-17; skeleton.md §Test strategy
Base commit for delivery: e9faf55 (`evidence.json` base)
Candidate: f5771411fe (f97599a2f9 plus the WS-R2-01 removal and the WS-R2-06 comment; code paths only C-02)

## Design and contracts
- Interface contracts: contracts.md r18 "C5 record layouts" (A-01; minimum intent record length 40 = 4 + 35 + 1, from C3: a vote with a 1-byte chain ID and a nil Value) and the C6 line for a node that has not started (A-09). Accepted (mandate) under RAT-89 and RAT-97 (the issue session recorded them); the text adds no decision beyond A-01 and A-09. CLI `-data` flag: A-02 (RAT-90). Internal Go interfaces: delegated to the implementer (goal §Interface contracts).
- Architect: not started. Goal r5 fixes the decisions (A-01..A-09) after four contract review rounds; the Go names, the place of the guard and the test helpers are delegated (goal §Delegated choices). No new ADR: the work implements ADR-0005 r10 and ADR-0006 r6.
- Threat model: no new trust boundary, asset or untrusted input beyond TB-3, T-08, T-14..T-17 (goal §Security); no update.

## Baseline evidence
- Executable inputs of e9faf55 = da81dd6 (retransmission candidate; `git diff --stat da81dd6 e9faf55 -- . ':!proven'` is empty). The retransmission full regression run on da81dd6 ended 2026-12-11T23:31Z (less than one day before this session): vuln and e2e records are current ("Without CI" rule).
- Baseline run for this task: worktree `bin/ws-base` at e9faf55 (detached), `proven-check run --kind baseline --checkout` (done, see "Work and refs").

## Work plan (sequential, one writer: `proven:integrator` in this checkout)
- Phase 1: `internal/wal` — record codec (A-01), file WAL, file block store, OS adapter, fuzz targets; AC-01, AC-02, AC-03, AC-11, AC-14, AC-15 (a).
- Phase 2: `internal/node` (+ A-03 check in `internal/consensus`) — ports, sign guard, step 0, restart steps 1–6, A-07, A-08; AC-04..AC-08, AC-21, AC-22.
- Phase 3: `internal/sim`, `internal/runtime`, `cmd/node`, `Makefile`, `docker-compose.yml`, `e2e/` — AC-09, AC-10, AC-12, AC-13, AC-15 (b), AC-16, AC-23.
- Phase 4: AC-17 changed-test list, AC-19 mutants, AC-20 explanation note, regression run (AC-18).
- Why sequential: phases 2 and 3 use the phase 1 types and the node interfaces; parallel work would need a frozen Go API first, and the cost of that is higher than the gain.

## Work and refs
- Baseline (clerk, d744e12): worktree `bin/ws-base` at e9faf55; BASE-test-race `go test -race -count=1 ./...` exit 0 (199.8 s; `internal/sim` 198 s, `internal/node` 8.8 s, `internal/wal` 1.3 s); BASE-sim-quick `go run -race ./cmd/sim -mode quick -base 1` exit 0 (100 seeds); BASE-sim-full `make sim-full` exit 0 (1000 seeds). Durations indicative (CPU shared with phase 1).
- Phase 1 (`proven:integrator`, commit ae83d66, only `internal/wal`): codec (A-01), `FileWAL`, `FileBlocks`, `OSDisk`, fuzz targets; tests `TestWS_AC01_*`, `TestWS_AC02_*`, `TestWS_AC03_*`, `TestWS_AC11_*`, `TestWS_AC14_*`, `FuzzSegmentDecode`, `FuzzBlockFileDecode`, `TestWS_AC15a_FileModes`. Worker checks: `make check` 0, `go test -race ./internal/wal/... ./internal/archtest/...` ok, `make fuzz FUZZTIME=10s` 0. Not yet recorded through `proven-check run` (candidate checks come after phase 4).
- Coordinator notes on phase 1 interpretations: the record CRC covers the payload (C5 "`u32 len | u32 CRC-32C | payload`"); the trailer CRC covers the header, the records and the Snap record (not the count), as C5 says; the decoders also refuse a non-canonical C10 block or commit encoding (follows from "one canonical encoding", R-08). No contract text change. The reviewer examines these.
- Phase 2 (`proven:integrator`, commit d3a4509): `internal/node` `guard.go`, `restart.go`, `node.go`; `internal/consensus` `CheckSnapshot` exported (A-03; `New` uses it); `wal.Mem` adapted and `wal.MemBlocks` (memory test double); `writeAtomic` closes the temp handle on an error path. Log events `intent_refused`, `start_refused`, `node_stopped`, `wal_drop_below_failed`, `restart_done` (B, intents). Tests `TestWS_AC04_*`..`TestWS_AC08_*`, `TestWS_AC21_*` (44 boundaries, 162 crash states), `TestWS_AC22_*`. AC-04 (h): `Height()`/`LastHash()` read no disk after the open (asserted); `Load` read and `Append` faults tested. Worker checks: `make check` clean; `go test -race` of node, wal, consensus, archtest, sim, runtime, cmd ok; node 12.1 s (base 8.8 s).
- C-04 list (phase 2): (1) five node test files use `&wal.MemBlocks{MemStore: …}` — (b); (2) `retransmit_test.go` `TestRT_AC01_TickSendsOwnProposalsThenKnownVotes`: the test-double core script order changed from (proposal r1, proposal r0, prevote r0) to (proposal r0, prevote r0, proposal r1), frame indexes adjusted, all assertions kept — coordinator ruling: permitted as (b) (the old script is an input that an honest core never gives and that guard rule (2) of R-03 now refuses; no assertion changed); (3) `sim/faults_test.go` `TestAC07_CrashRestart` assertion loosened from "propose timer (H+1, 0, propose)" to "a timeout of H+1" — not permitted as it stands (C-04: no weaker assertion); phase 3 must restore an exact assertion; (4) `consensus/restore_test.go` one added test — (c).
- Phase 3 (`proven:integrator`, commit a090e24): sim on one `sim.Disk` per node (PC `ProcessCrash`, PL one seeded `PowerLossPlan`; new objects at restart); runtime `Config.DataDir` with `OSDisk` and file stores, no store read before `Start` (A-09); `cmd/node -data` required (exit 2); `make demo` `.demo/node<i>`; compose `-data /data`. Tests `TestWS_AC09_*` (22 seeds × mixed, all-PL, all-PC; no cut), `TestWS_AC10_*` (base digests in `internal/sim/testdata/ws_base_digests.txt`, 5 crash-free configs × 10 seeds, all equal, C-06), `TestWS_AC12_*`, `TestWS_AC13a/b_*`, `TestWS_AC15b_*`, `TestWS_AC23_*`. `TestAC07_CrashRestart` now asserts the exact restored timer (stronger than base). Added test time about 26 s under `-race` (A-04 budget 90 s).
- Candidate a090e24 (superseded): regression steps all exit 0 (`REG.*`; test-race 248 s, test-linux 269 s, fuzz 529 s, demo-smoke 19 s, compose-smoke 8 s); AC18-fscheck 0; AC16-sim-quick 0 (3.5 s). CPU shared with the mutant run.
- Phase 4: AC-19 mutants in worktree `bin/ws-mut` (detached a090e24; never committed): 26 of 26 killed (`evidence/mutants/mutants.md`, `<ID>.diff`, `<ID>.log`); W7 first form (CRC compare only) was killed only by the bad-CRC case, so W7b (no trailer check) was added: killed, also by the "trailer removed" variant.
- Clerk drafts: `explanation.md` (AC-20; coordinator review pending) and `evidence/changed-tests.md` (AC-17). The draft found test gaps: the C-04 weakening of `TestRT_AC01_TickSendsOwnProposalsThenKnownVotes` (sort by round no longer checked), no test for undecodable sign bytes, for restart step 4 Snap.H ≠ B+1, and for "no second `Sync`".
- Repairs (`proven:integrator`, branch `ws-fix` 4f4a7b5 in `bin/ws-mut`, merged as 193ff05): `TestRT_AC01_b_TickSendsOwnProposalsSortedByRound` (fails when the sort is removed), `TestWS_AC04_i_UndecodableSignBytesRefused` (through the `PersistAndSign` test hook: the node builds sign bytes with the C3 encoder, so the branch is defensive), `TestWS_AC07_g_SegmentSnapHeightIsNotBPlusOneWithMemWAL`, `TestWS_AC04_j_NoSecondSyncOnAFailedFile` (fails with a second `Sync`). Test files only; no product defect.
- Candidate 193ff0579b: regression steps all exit 0 (run identity cfdfd35, `proven/` only after the candidate); `test-linux` run 1 exit 2 (`runs.jsonl` line 19): `internal/runtime` `TestWS_AC12_RestartResignsLoadedIntents` timeout 30 s, "B = 2, 1 intents in segment 3", "timeout (30s) waiting for node 3 sends each loaded intent again", all nodes Height 130; the log was overwritten by run 2 (exit 0). AC18-fscheck 0, AC16-sim-quick 0, AC18-diffstat 0 (49 files, +7246 −160). `--gate review` PASS.
- Code review round 1 (two `proven:reviewer`, parts A and B): CHANGES_REQUIRED, blocker 0, major 2 (WS-R1B-01 flaky AC-12 test; WS-R1B-02 no evidence of the AC-10 (b) base digest origin); `review.md`.
- AC-12 flake analysis (`proven:integrator`, branch `ws-fix2` 752cd8f in `bin/ws-mut`): test at fault. Restart step 6 sends nothing; the first retransmission tick (500 ms) sends the re-signed messages; if node 3 decides B+1 from the queued peer votes before that tick, the frames have no reason to exist. Repair: the peers' outbound network is muted from the stop of node 3 until its first tick; assertions unchanged. Not reproduced (macOS 20 of 20 before and after); Linux not run by the worker (driver denied a narrow `docker run`); the regression `test-linux` step is the Linux check.
- Review round 1 repairs (`proven:integrator`, `ws-fix2` 1932023, merged as f97599a2f9): WS-R1A-01 (constructor sync through the hook), WS-R1A-02 (`syncDir` closes the handle after a `Sync` error; `TestWS_C5_DirSyncFaultClosesTheHandle`), WS-R1B-03 (`Node.Height()` makes no store call after a stop; `Run` does not publish after a refused start; `TestWS_AC23_RefusedStartReadsNoStoreEntry`), WS-R1B-04 (AC-12 compares block file B after the final stop), WS-R1B-05 (`publish` returns the `LastHash` error), WS-R1B-06 (commit returns after a `Height()` error), WS-R1B-07 (package comment). Mutant round 2 on 1932023: 29 of 29 killed (27 earlier + G12b + G18; `evidence/mutants/mutants.md`, `*.r2.log`). AC10b-base-digests (baseline, worktree e9faf55, temporary test file deleted) exit 0; AC10b-base-diff (check, on f97599a2f9) exit 0: base digests equal `internal/sim/testdata/ws_base_digests.txt` (WS-R1B-02). The item AC10b-base-digests ran on e9faf55 plus one untracked temporary test file (`internal/sim/zz_digests_test.go`, deleted after the run), so its recorded identity is sha256:bd8cf1cd…, not the base; the review gate refused it as a baseline item. The coordinator removed the item from `evidence.json` (`--drop`); its log `evidence/AC10b-base-digests.log` stays as the record of the base digest output.
- Candidate f97599a2f9 (final regression, run identity 8d66f9a, `proven/` only after the candidate): all nine regression steps exit 0 (test-race 332 s, test-linux 289 s, fuzz 527 s, demo-smoke 14 s, compose-smoke 9 s; no failure, no re-run); AC18-fscheck 0; AC16-sim-quick 0 (3.0 s; full mode 3 s; NFR-04 limits 2 min and 10 min); AC18-diffstat 0 (49 files, +7419 −174, only C-02 paths); UNCACHED-runtime-sim (`go test -race -count=1` of runtime, sim, wal, node) 0 (sim 203.5 s, node 11.1 s, runtime 12.0 s, wal 1.7 s). `--gate review` PASS.
- Not applicable for this task (explanation note): C2 commit path step 3 `App.Apply` failure (no change in this task; kv-app) and step 5 `SyncDelay` (block-sync).

## Registers
- Requirements: wal-signguard/R-01..R-10 delivery `in progress` (this session).
- Mandate decisions: RAT-89..RAT-98 pending.
- Risks: RISK-10, RISK-14, RISK-20, RISK-23, RISK-29, RISK-30, RISK-31 connected; no blocking risk.

- Candidate f5771411fe (final): WS-R2-01 early return removed, WS-R2-06 comment. Regression (run identity e0318d2): all nine steps exit 0 (test-race 199 s, test-linux 207 s, fuzz 525 s, demo-smoke 13 s, compose-smoke 9 s); AC18-fscheck, AC16-sim-quick (3.0 s), AC18-diffstat (49 files, +7417 −174, C-02 paths only), UNCACHED-runtime-sim (sim 197.8 s) all exit 0. The ID AC10b-base-diff was used again for `git diff --exit-code f97599a2f9 f5771411fe -- internal/sim` (exit 0); the round 2 base digest comparison record is in commit 8d66f9a. Review rounds 2 and 3: PASS. `--gate review` and `--gate done` PASS.

## Acceptance evidence (candidate f5771411fe)
- AC-01, AC-02, AC-03, AC-11, AC-14, AC-15 (a): `internal/wal` tests and fuzz targets (REG.test-race, REG.test-linux, REG.fuzz).
- AC-04..AC-08, AC-21, AC-22: `internal/node` tests (also UNCACHED-runtime-sim).
- AC-09, AC-10: `internal/sim` tests; AC-10 (b) base digests equal (round 2 record AC10b-base-diff in 8d66f9a; `TestWS_AC10_CrashFreeDigestsEqualBase`).
- AC-12, AC-15 (b), AC-23: `internal/runtime` tests. AC-13: REG.demo-smoke, REG.compose-smoke.
- AC-16: quick mode 3.0 s (≤ 2 min), full mode 2–5 s (≤ 10 min); base 3.1 s and 2.1 s; per-package durations in the logs.
- AC-17: `evidence/changed-tests.md` (no test removed; the one weaker check is restored by `TestRT_AC01_b_…`; `TestAC07_CrashRestart` stronger).
- AC-18: regression steps, AC18-fscheck, AC18-diffstat; `contracts.md` differs from r17 only by the r18 section, the C6 line and the status line (review round 1 part A).
- AC-19: `evidence/mutants/mutants.md`: round 2 on 1932023 (= f97599a2f9 code): 29 of 29 killed; the round 3 delta removes 3 lines of `Node.Height()` only.
- AC-20: `explanation.md`.
- Security: TB-3 (AC-01, AC-02, AC-07, AC-14), T-14/T-15 (AC-03..AC-06, AC-21, mutants), T-16 (AC-06, AC-08), T-17 (AC-11, AC-15). `make vuln`, `make secrets`, `make check` exit 0. ASVS not applicable (Q-022). Not available: real-hardware power loss (RISK-16, accepted residual).
- Open minor items and notes: `review.md` rounds 1–3 (WS-R2-02, WS-R2-03, WS-R2-04, WS-R2-05, WS-R3-01, WS-R1A-06, WS-R1A-07).

## Merge
- `proven:integrator` merged `factory/wal-signguard` into local `main` as c46a32a (no conflict, no push). Smoke set on `main`: `go build ./...` 0; `go vet ./...` 0; `go test -race -count=1 -run 'TestSmokeSeed42|TestDeterminismPair|TestAC13|TestAC15|TestAC04a|TestAC04b|TestAC07_CrashRestart|TestWS_AC09|TestWS_AC10' ./internal/sim/` 0 (the sim tests have no S-F names; the full sim suite passed in the final regression on the same code); `make demo-smoke` 0. `git diff --stat f5771411fe main -- . ':!proven'` empty. The checkout is on `main`.

Next: the driver starts the next task of the plan.

## Change history
- 2026-12-12 — delivery session 1: phases 1–4, regression on a090e24, 193ff0579b, f97599a2f9, f5771411fe; code review rounds 1 (CHANGES_REQUIRED, 2 major), 2 and 3 (PASS); done gate PASS; `done`. Models: `pending (driver)`.
- 2026-12-12 — delivery session 1 start: branch fast-forwarded to 2dbfbfc; `proven-check project` PASS (0 fail); `evidence.json` base e9faf55, contract 5; contracts.md r18 written.
- 2026-12-12 — second issue session: records merged into `main` (db4a755); `proven-check project` PASS; run outcome written again. No change of the contract, the registers or the status.
- 2026-12-12 — issue session: goal r1 draft; review rounds 1–3 FAIL; r4 round 4 PASS; r5 `ready` under the mandate. Registers: RAT-89..RAT-98, Q-105, Q-106, RISK-30, RISK-31; plan row `ready`.
