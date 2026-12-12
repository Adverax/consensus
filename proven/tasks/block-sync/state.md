# Task state: block-sync

Status: ready
Previous status: planned (plan; M5 after kv-app, retransmission, wal-signguard, tcp-transport)
Last updated: 2026-12-12 (issue session, `/proven:elicit block-sync --factory`)
Branch: none yet (the delivery session makes `factory/block-sync` from `main`)
Plugin version: 3.15.0
Mode: factory, mandate profile r10 (mandate Q-068, Q-069, Q-073; budget Q-081; fuzz times Q-083; checkpoints Q-088; Q-089)
Model confirmation: this session: coordinator claude-opus-5-5 (from the runtime), four `proven:reviewer` agents (Opus); driver record `pending (driver)`.
Contract: `goal.md` revision 5; approval: mandate r10, issue rule, contract review round 4 (PASS on r4; r5 = r4 plus the round 4 minor remedies and notes only; rounds 1–3 FAIL; `review.md`). The owner approved the mandate, not this contract.
Project profile revision / architecture baseline: r10 / accepted (Q-050..Q-053)
Normative input identities: contracts.md r20 (no change in this task, C-01); ADR-0002; ADR-0003 r2; ADR-0007 r4; threat model r11 (TB-2, T-12, T-13, T-29, T-32)
Base commit for delivery: `main` at the start of the delivery (code outside `proven/` = f28541a at this session)
Candidate: none

## Work and checks
- Contract review round 1 on r1 (new `proven:reviewer`, Opus): FAIL, 6 major (BS-C-01..BS-C-06), 9 minor, 5 notes; remedies in r2.
- Round 2 on r2 (new reviewer): FAIL, 1 blocker (BS-C2-01: the r2 change of the block-interval pause changed the ratified RAT-12), 2 major; remedies in r3 (pause unchanged, RISK-35, carried check to demo).
- Round 3 on r3 (new reviewer): FAIL, 1 major (BS-C3-01: golden digest clause); remedies in r4.
- Round 4 on r4 (new reviewer): PASS, 0 blocker, 0 major, 5 minor, 4 notes; minor remedies and notes in r5; status `ready`.
- Registers: requirements block-sync/R, C, A rows (`approved` / `assumed`, delivery `not started`; R-10 `rejected`); answers Q-115, Q-116; RAT-118..RAT-127 pending; RISK-35 new (monitor; trigger the demo contract); RISK-12, RISK-15, RISK-17, RISK-19, RISK-21 history entries; plan row `ready`, five carried checks marked taken, three new carried checks (byzantine-nodes, invariants, demo); profile task sequence row `ready`.

Next: `/proven:deliver block-sync --factory` (the driver starts it).

## Change history
- 2026-12-12 — issue session: goal r1 draft; contract review rounds 1–3 FAIL (r1–r3), round 4 PASS on r4; r5 `ready` under the mandate.
