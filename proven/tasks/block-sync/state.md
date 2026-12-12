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
Candidate: 9ecfdaf (`factory/block-sync`; code diff from base: 15 files, +3025/−200)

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

## Next
AC-16 mutants, AC-15 and AC-17 measurements, candidate checks, full regression run (factory: before the review), then review round 1.

## Change history
- 2026-12-12 — delivery session 1: branch `factory/block-sync`; base 4395f43; status `in-progress`.
- 2026-12-12 — issue session: goal r1 draft; contract review rounds 1–3 FAIL (r1–r3), round 4 PASS on r4; r5 `ready` under the mandate.
