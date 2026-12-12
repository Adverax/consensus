# Task state: wal-signguard

Status: in-progress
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
Candidate: none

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
- Phase 3 (`proven:integrator`): sim on the sim disk, runtime file stores and A-09, `-data`, demo, compose, e2e; AC-09, AC-10, AC-12, AC-13, AC-15 (b), AC-23 — started.

## Registers
- Requirements: wal-signguard/R-01..R-10 delivery `in progress` (this session).
- Mandate decisions: RAT-89..RAT-98 pending.
- Risks: RISK-10, RISK-14, RISK-20, RISK-23, RISK-29, RISK-30, RISK-31 connected; no blocking risk.

Next: phase 2 by `proven:integrator`, then phase 3.

## Change history
- 2026-12-12 — delivery session 1 start: branch fast-forwarded to 2dbfbfc; `proven-check project` PASS (0 fail); `evidence.json` base e9faf55, contract 5; contracts.md r18 written.
- 2026-12-12 — second issue session: records merged into `main` (db4a755); `proven-check project` PASS; run outcome written again. No change of the contract, the registers or the status.
- 2026-12-12 — issue session: goal r1 draft; review rounds 1–3 FAIL; r4 round 4 PASS; r5 `ready` under the mandate. Registers: RAT-89..RAT-98, Q-105, Q-106, RISK-30, RISK-31; plan row `ready`.
