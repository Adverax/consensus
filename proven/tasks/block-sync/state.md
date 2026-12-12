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
Candidate: none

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
- (none yet)

## Next
Delegate step 1 to `proven:integrator`.

## Change history
- 2026-12-12 — delivery session 1: branch `factory/block-sync`; base 4395f43; status `in-progress`.
- 2026-12-12 — issue session: goal r1 draft; contract review rounds 1–3 FAIL (r1–r3), round 4 PASS on r4; r5 `ready` under the mandate.
