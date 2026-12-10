# Factory plan

This plan is only for factory mode (input contract, section 5.6). The driver reads it. Milestone IDs, task IDs and status values stay in English. `M0` is the walking skeleton task. The coordinator is the only writer. The owner approves the first plan with the mandate. If this plan and the `state.md` of a task do not agree, `state.md` is correct.
Mandate: `proven/project.md` revision 5 (mandate approved Q-068; run environment Q-069)
Last updated: 2026-12-10, factory readiness

Status: planned | ready | in-progress | done | parked | blocked | reopened | withdrawn
Depends on: task IDs, or `-`.
Parked by: `OQ-` IDs, or `-`.

| Task ID | Milestone | Features / scenarios | Depends on | Status | Parked by |
|---|---|---|---|---|---|
| walking-skeleton | M0 | F-01, F-04, F-10, F-11, F-15, F-21 (parts); S-02, S-04 | - | done | - |
| message-validation | M1 | F-04; S-F4 | walking-skeleton | planned | - |
| sim-faults | M1 | F-10; S-03, S-04, S-F5, S-F6 | walking-skeleton | planned | - |
| consensus-core | M2 | F-01, F-02; S-F1, S-F3, S-F5 | message-validation | planned | - |
| lock-properties | M2 | F-02; S-F1, S-F5 | sim-faults, consensus-core | planned | - |
| chain-commit | M3 | F-03, F-06; S-02, S-05 | consensus-core | planned | - |
| kv-app | M3 | F-07; S-05 | chain-commit | planned | - |
| mempool | M3 | F-08; S-05 | kv-app | planned | - |
| retransmission | M4 | F-22; S-04, S-F5 | sim-faults, consensus-core | planned | - |
| wal-signguard | M4 | F-09; S-06, S-F6 | sim-faults, chain-commit | planned | - |
| evidence | M5 | F-05; S-F1, S-F2 | message-validation, consensus-core | planned | - |
| tcp-transport | M5 | F-11; S-02 | message-validation | planned | - |
| block-sync | M5 | F-20; S-06, S-F6, S-F3 | kv-app, retransmission, wal-signguard | planned | - |
| invariants | M6 | F-13; S-03, S-04 | sim-faults, kv-app | planned | - |
| byzantine-nodes | M6 | F-12; S-03, S-F1..S-F6 | evidence, block-sync, invariants | planned | - |
| mass-runner | M6 | F-14; S-04 | invariants, byzantine-nodes | planned | - |
| client-api | M6 | F-21; S-05 | mempool, evidence | planned | - |
| demo | M6 | F-15; S-02 | tcp-transport, byzantine-nodes, client-api | planned | - |
| spec-map | M7 | F-19; S-07 | consensus-core, lock-properties | planned | - |
| readme | M7 | F-16; S-01 | demo, spec-map | planned | - |

`design-doc` (F-17) is outside the mandate scope: the owner writes it (Q-019); it stays in the profile task sequence, not in this plan.

## Change history
- 2026-12-10 — first plan (draft), from the task sequence of the profile and `proven/architecture/skeleton.md` §Proposed task sequence; approved with the mandate (owner Q-068, OQ-39; sha256 cffbf3e4032398906a89d445d4754e814da02d2a8fd6febce7bb72b0698bad86).
