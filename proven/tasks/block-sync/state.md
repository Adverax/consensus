# Task state: block-sync

Status: in-progress
Previous status: ready (issue session, `/proven:elicit block-sync --factory`)
Previous status: planned (plan; M5 after kv-app, retransmission, wal-signguard, tcp-transport)
Last updated: 2026-12-12 (delivery session 1, `/proven:deliver block-sync --factory`)
Branch: `factory/block-sync` from `main` 4395f43 (designated checkout: `/Users/romanmiakotin/factory/consensus`)
Plugin version: 3.15.0
Mode: factory, mandate profile r10 (mandate Q-068, Q-069, Q-073; budget Q-081; fuzz times Q-083; checkpoints Q-088; Q-089)
Model confirmation: delivery session 1: `pending (driver)`; coordinator claude-opus-5-5 (runtime). Issue session (driver record `proven/factory/sessions/feb3a0fc-a335-4b7a-bf44-f02b6e554699.json`): coordinatorOk true, four `proven:reviewer` agents on claude-opus-5-5, all ok.
Contract: `goal.md` revision 5; approval: mandate r10, issue rule, contract review round 4 (`review.md`). The owner approved the mandate, not this contract.
Project profile revision / architecture baseline: r10 / accepted (Q-050..Q-053)
Normative input identities: contracts.md r20 (no change in this task, C-01); ADR-0002; ADR-0003 r2; ADR-0007 r4; threat model r11 (TB-2, T-12, T-13, T-29, T-32)
Base commit: 4395f43 (`main`; code outside `proven/` = f28541a, the tcp-transport candidate). Machine record: `proven-check set block-sync --base 4395f43 --contract 5 --approval "mandate r10"`.
Candidate: 844d97d (code = 2a36dd5, review round 1 repairs; earlier candidate 9ecfdaf)

## Design and contracts
- No architect session and no new ADR. Reason: goal r5 (four contract review rounds) and ADR-0007 r4 fix the behavior and the architecture; C2 §Sync, C4 r14 and C10 are the interface contracts and do not change (C-01). The new boundaries are internal Go interfaces that the contract delegates to the implementer (goal §Interface contracts); the node config fields, log events and sim record kinds are fixed by A-01, A-07, A-08 (RAT-118, RAT-124, RAT-125).
- Threat model r11 already covers TB-2, T-12, T-13, T-29, T-32; no new trust boundary, asset or untrusted input.

## Work plan (sequential; one writer: `proven:integrator` in the designated checkout)
Reason for sequential work: the node sync, the sim network and the runtime filter share the node API and the tests of each part need the other parts (AC-10, AC-11, AC-13, AC-14).
1. Baseline run on f28541a and node part (R-01..R-05, R-11; A-01..A-03, A-07; AC-01..AC-08; RISK-19 measurement).
2. Sim part (R-07, R-08; A-08; AC-09, AC-10 (b), AC-14; C-04 (b), (d)).
3. Runtime and transport part (R-06, R-09; A-04, A-05; AC-10 (a), AC-11, AC-12, AC-13; Makefile A-10).
4. AC-15, AC-16 mutants, AC-17, then the review.

## Work and checks
- Baseline (worktree `bin/tt-mut` at f28541a = base code): `BASE-test-race` `go test -race ./...` exit 0, 199.6 s; `BASE-sim-full` `make sim-full` exit 0, 2.05 s (commit 97cb115; logs in `evidence/`).
- Step 1 (integrator, d646b76): node sync in `internal/node` (`sync.go`; `Config.SyncDelay`, `Config.SyncRequestTimeout`; timer events `SyncDelay{H, ID}`, `SyncRequestTimeout{Attempt, H, Req}`); AC-01..AC-08 node tests pass; no existing node test changed. RISK-19: largest permitted response 1 231 324 B decodes with 1 324 107 B (1.08×), 1004 allocs; 2 MiB response with 524 222 empty txs: 12 582 929 B (6.00×), 1 alloc (`TestRISK19_DecodeBlockResponseMemory`).
- Step 2 (integrator, d829e7b): sim connection identity, `Reply`, `recSync` record (0x31, written before `recDecide`), test seams; AC-09 (a)–(e), AC-10 (b), AC-14 (a)–(i) pass, each case two runs with equal digests; AC-14 (f) seed 1328081 PASS. Golden file: 47 of 50 rows changed; 13 rows `liveness` → pass; no row regressed (C-04 (b) row rule holds; list in the integrator report, to the evidence package). C-04 (c), (d): no existing test changed (retransmission-off runs still `liveness`). `go test -race ./internal/sim/` 162 s (base 198 s); new sim tests 18.7 s.
- Step 3 (integrator, 256c3d6, 9ecfdaf): `BufferDrops()` view and AC-14 (d) drop-before-catch-up check; transport `CurrentConn` view; runtime filter `deliver`; start barrier removed; comments corrected (reply bound (L + n − 1) × 4 × MaxFrameSize); `TestStartBarrier` → `TestAC12a_NodeStartsWithNoPeerRunning` (C-04 (a), WS-R1-07 check kept); Makefile `demo-smoke` `-run` list + `-timeout 10m`. AC-10 (a), AC-11, AC-12 (a), (b), AC-13 (a), (b) pass. AC-13: (a) H0 = 6, catch-up 0.97 s, logs 1980/1979/2245/3005 B; (b) H0 = 8, catch-up 1.07 s, logs 3039/3304/3305/3619 B. `make demo-smoke` pass, 23.8 s.
- Coordinator notes on worker questions: a `SyncDelay` that fires during an attempt has no effect (R-02 "a trigger during an attempt does nothing"), and the end of the attempt starts it again (A-03 (4), (6)); an ended outbound connection stays current until a newer one is up (R-06 "a newer one is up"). The sim sync record arms on a `BlockResponse` delivery and marks the first `Append` of that delivery: open item for the review.
- Candidate recorded: `proven-check set block-sync --candidate current` → 9ecfdaf.
- C-04 (b) golden file rows (base f28541a → candidate 9ecfdaf; events old → new). `liveness` → pass (13): loss 1 1018→532, loss 2 1299→621, loss 3 1038→768, loss 4 1307→766, loss 6 1256→565, loss 7 1126→679, loss 42 1087→415, loss 1099511627776 1416→1270, allfaults-nocrash 3 1053→730, 4 921→682, 42 1305→507, 1000 1203→597, 1099511627776 1211→862. Same result, other event count (11): loss 1000 408→409; lockprops 3 1029→1030, 4 702→703, 6 1143→1146, 42 864→721, 1000 930→932, 1099511627776 886→887; allfaults-nocrash 1 435→438, 2 410→413, 5 460→465, 6 481→484. Digest only (23): 10 happy, 7 partition, loss 5, 5 lockprops. Unchanged (3): partition 2, 3, 1099511627776. Reason: the `SyncDelay` timer records, the sync frames and the `Reply` actions (C8 "each action"). No row changed from pass to a failure or from `liveness` to another failure.
- Step 4 (integrator, evidence ec0f4c5; worktree `bin/bs-mut` at 9ecfdaf, clean): AC-16 — 21 of 21 mutants (S1–S15, S17, S19–S23) killed by their paired tests (`evidence/mutants.md`). Candidate checks, all exit 0: `CAND-unit-acceptance` (`go test -race -count=1` node, sim, runtime, transport, archtest) 163.5 s; `CAND-quick-mode` 2.8 s vs `BASE-quick-mode` 2.9 s (`go test -race -count=1 -run TestQuickMode -v ./internal/sim/runner/`; a first run with the wrong path ran no test and was replaced under the same ID; `runs.jsonl` keeps both lines); `CAND-seed-1328081` PASS, heights [10 10 10 10]; `CAND-e2e-demo-smoke` 23.7 s.
- AC-15 measurements: quick mode base 2.9 s / candidate 2.8 s (≤ 2 min); full mode `BASE-sim-full` 2.05 s / `REG.sim-full` 2 s (≤ 10 min); per-package `-race` base → candidate: node 22.5 → 24.6 s, sim 198.3 → 163.2 s, sim/runner 8.8 → 7.2 s, runtime 13.8 → 20.1 s, transport 9.0 → 8.7 s, archtest 1.55 → 1.52 s (new tests add about 27 s: sim 18.7 s, runtime 8.3 s; limit 90 s). `make test-linux` pass (`REG.test-linux`).
- AC-17 measurements: `git diff --stat 4395f43 9ecfdaf -- . ':!proven'` 15 files (production: `internal/node/node.go`, `internal/node/sync.go`, `internal/runtime/runtime.go`, `internal/sim/sim.go`, `internal/sim/faults.go`, `internal/transport/transport.go`, `Makefile`; the rest tests, e2e, golden file), all in C-02 paths; `git diff --stat fad2015 9ecfdaf -- proven/architecture/contracts.md` empty; `internal/transport/transport.go:39` states the (L + n − 1) × replyQueue × MaxFrameSize bound.
- Full regression run (`proven-check regress block-sync --step <each>`, evidence dd55e11, code = 9ecfdaf): static 1 s, vuln 2 s, secrets 2 s, test-race 2 s, test-linux 173 s, sim-full 2 s, fuzz 554 s, demo-smoke 28 s, compose-smoke 7 s; all exit 0. `REG.test-race` took 12 package results from the Go test cache (the cache key is the same inputs; the changed packages also ran with `-count=1` in `CAND-unit-acceptance`).
- Review gate: `proven-check task block-sync --gate review` PASS (exit 0). Review package: `review-evidence/round1/` (identity, paths, three diff parts 1409 + 1192 + 1067 lines, evidence, inputs).

- Code review round 1 on 9ecfdaf (two new `proven:reviewer`, Opus, parallel; `review.md`): general PASS (5 minor, 2 notes), security CHANGES_REQUIRED (1 major BS-S1-01, 4 minor, 3 notes); consolidated CHANGES_REQUIRED; recorded with `proven-check set --review CHANGES_REQUIRED --blocker 0 --major 1 --round 1`.
- Repairs (integrator, 2a36dd5; mutants 844d97d): BS-S1-01 node test `TestSyncAC05_UndecodableFrameOfAnotherPeerHasNoEffect` + mutant S24 killed; BS-S1-02/BS-R1-03 `TestTT_S1_02_CurrentConnAfterRedial` (transport, 40 redials) and `TestAC11_ResponseOnTheRedialedConnectionIsAccepted` (runtime); mutant S25a (first connection stays current) killed by both; S25b (`cur` set after the reader starts, a race window) killed in 1 of 10 transport runs only — weak kill, recorded; BS-S1-03 comment (L + n − 1) × (replyQueue + 1) × MaxFrameSize; BS-R1-01 `session` order: open, set `cur`, `markUp` (Up implies the view is set, for AC-11 (b)), teardown order as base; BS-R1-02 2 s limit; BS-R1-04 `sync_rejected` height 2 check; BS-R1-06 `Height()+1`; BS-R1-07 vote between requests. Checks: gofmt, vet, staticcheck, archtest ok; `go test -race -count=1` node 25.1 s, transport 9.6 s, runtime 20.2 s, sim 161.2 s (golden test passes, digests unchanged), sim/runner 7.1 s; seed 42 two runs same digest; demo-smoke 24.1 s.
- Records: goal r6 (bound × 5; correction of a fact, RAT-129); threat model r12 (T-13, T-32 residuals, RAT-128); RISK-34 history; `proven-check set --contract 6`, `--candidate current` → 844d97d.

## Next
Candidate checks and full regression run on 844d97d; AC-17 raw records (BS-R1-05); then code review round 2 (new reviewer: repairs and the full candidate).

## Change history
- 2026-12-12 — delivery session 1: branch `factory/block-sync`; base 4395f43; status `in-progress`.
- 2026-12-12 — issue session: goal r1 draft; contract review rounds 1–3 FAIL (r1–r3), round 4 PASS on r4; r5 `ready` under the mandate.
