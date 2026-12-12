# Task state: wal-signguard

Status: ready
Previous status: planned (plan; M4 after sim-faults and chain-commit)
Last updated: 2026-12-12 (second factory issue session, `/proven:elicit wal-signguard --factory`: records merged into `main` db4a755)
Branch: `factory/wal-signguard` from `main` e9faf55 (code = retransmission merge b5b0431). The delivery session continues on this branch. The issue records are also on `main` (merge db4a755); `main` after e9faf55 has only `proven/` records (code unchanged).
Plugin version: 3.15.0
Mode: factory, mandate profile r10 (mandate Q-068, Q-069, Q-073; budget Q-081; fuzz times Q-083; checkpoints Q-088; Q-089)
Model confirmation: this session `pending (driver)` (coordinator; 4 × proven:reviewer, Opus, contract review rounds 1–4).
Contract: `goal.md` revision 5; approval: mandate r10, issue rule, contract review round 4 (PASS on r4; r5 = r4 plus the round 4 minor remedies and notes only); `review.md`. The owner approved the mandate, not this contract.
Project profile revision / architecture baseline: r10 / accepted (Q-050..Q-053)
Normative input identities: contracts.md r17 (C1, C2, C3, C5, C6, C11); ADR-0005 r10; ADR-0006 r6; ADR-0008 r2; threat model T-08, T-14..T-17; skeleton.md §Test strategy ("Crash/restart", "Review-driven sims", "Fuzz"); `proven/plan.md` §Carried checks (consensus-core → wal-signguard, RAT-35)
Base commit for delivery: e9faf55

## Design and contracts
- No architect session in the issue session. The contract fixes the decisions (A-01..A-09); the Go names, the place of the guard and the test helpers are delegated to the implementer.
- Contract text at delivery: contracts r18 = r17 plus the section "C5 record layouts" (A-01) and one C6 line (A-09); nothing else (C-01).

## Work and refs
- Issue session: goal r1 → r5; contract review rounds 1–3 FAIL (majors WS-C-01..06, WS-C2-01..02, WS-C3-01..02), round 4 PASS; r5 = r4 plus the round 4 minor remedies.
- Records commits on `factory/wal-signguard`: bc2567c (r3), 41ca524 (r4), and the `ready` commit of this session.

## Registers
- Requirements: wal-signguard/R-01..R-10, C-01..C-06, A-01..A-09 (approved / assumed, goal r5); F-09 contract ready, delivery unknown. Answers log Q-105, Q-106.
- Mandate decisions: RAT-89..RAT-98 pending.
- Risks: RISK-30 and RISK-31 new; RISK-10, RISK-14, RISK-20, RISK-29 reviewed. No blocking risk (RISK-31 decide-by: release gate).
- Plan: row `ready`; carried check RAT-35 taken (A-03); new carried check wal-signguard → readme (RAT-98).
- Open questions: none. Parked by: none.

Next: `/proven:deliver wal-signguard --factory` (the driver).

## Change history
- 2026-12-12 — second issue session: the first session committed the records only on `factory/wal-signguard` (427cb2f), so the driver found no run outcome on `main` (report 2026-12-12T00-13-17). The goal r5 contract was not issued again: it is approved under the mandate, and the code base is the same (`main` e9abb36 adds only `proven/factory/` records). Records merged into `main` (db4a755); `proven-check project` PASS; run outcome written again. No change of the contract, the registers or the status.
- 2026-12-12 — issue session: goal r1 draft; review round 1 FAIL; r2; round 2 FAIL; r3; round 3 FAIL; r4; round 4 PASS; r5 `ready` under the mandate. Registers: RAT-89..RAT-98, Q-105, Q-106, requirement rows, RISK-30, RISK-31 and history; plan row `ready` and carried checks.
