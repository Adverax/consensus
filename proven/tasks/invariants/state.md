# Task state: invariants

Status: ready
Previous status: planned (plan; M6 after sim-faults, kv-app)
Last updated: 2026-12-12 (issue session, `/proven:elicit invariants --factory`)
Branch: none yet (the delivery session makes `factory/invariants` from `main`)
Plugin version: 3.15.0
Mode: factory, mandate profile r10 (mandate Q-068, Q-069, Q-073; budget Q-081; fuzz times Q-083; checkpoints Q-088; Q-089)
Model confirmation: this session: coordinator claude-opus-5-5 (from the runtime); one `proven:architect` and two `proven:reviewer` agents (Opus); driver record `pending (driver)`.
Contract: `goal.md` revision 3; approval: mandate r10, issue rule, contract review round 2 (PASS on r2; r3 = r2 plus the round 2 minor remedies and notes only; round 1 FAIL on r1; `review.md`). The owner approved the mandate, not this contract.
Project profile revision / architecture baseline: r10 / accepted (Q-050..Q-053)
Normative input identities: contracts.md r20 (no change in this task, C-01); ADR-0002 r4; ADR-0003 r2; ADR-0007 r4; skeleton.md DRV-23; threat model r12 (no change)
Base commit for delivery: `main` at the start of the delivery (code outside `proven/` = 42d4bdc at this session)
Candidate: none

## Work and checks
- Liveness bound analysis (profile §Deferred topics, NFR-02): `proven:architect`, this session; corrected by the contract review round 1 (A-05; RISK-37).
- Contract review round 1 on r1 (new `proven:reviewer`, Opus): FAIL, 7 major (IN-C-01..IN-C-07), 7 minor, 1 note; remedies in r2.
- Round 2 on r2 (new reviewer): PASS, 0 blocker, 0 major, 9 minor, 5 notes; minor remedies and notes in r3; status `ready`.
- Registers: requirements invariants/R, C, A rows (`approved` / `assumed`, delivery `not started`); answers Q-117, Q-118; RAT-131..RAT-139 pending; RISK-37 new (monitor); RISK-13 (response in progress), RISK-21 history entries; plan row `ready`, carried check block-sync → invariants marked taken, two new carried checks (byzantine-nodes, mass-runner); profile task sequence row `ready`.
- Notes for the delivery: the reviewer of round 2 proposes two probes at the start (IN-C2-01: the AC-06 (b) third configuration; IN-C2-07: the AC-06 (e) faults that reach R0 ≥ 1); both are calibrations that the contract gives to the delivery (A-07).

Next: `/proven:deliver invariants --factory` (the driver starts it).

## Change history
- 2026-12-12 — issue session: goal r1 draft; contract review round 1 FAIL (r1), round 2 PASS on r2; r3 `ready` under the mandate.
