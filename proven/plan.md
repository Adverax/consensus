# Factory plan

This plan is only for factory mode (input contract, section 5.6). The driver reads it. Milestone IDs, task IDs and status values stay in English. `M0` is the walking skeleton task. The coordinator is the only writer. The owner approves the first plan with the mandate. If this plan and the `state.md` of a task do not agree, `state.md` is correct.
Mandate: `proven/project.md` revision 10 (mandate approved Q-068; run environment Q-069; permitted actions Q-073; checkpoints Q-088)
Last updated: 2026-12-12, invariants delivery session (done)

Status: planned | ready | in-progress | done | parked | blocked | reopened | withdrawn
Depends on: task IDs, or `-`.
Parked by: `OQ-` IDs, or `-`.

| Task ID | Milestone | Features / scenarios | Depends on | Status | Parked by |
|---|---|---|---|---|---|
| walking-skeleton | M0 | F-01, F-04, F-10, F-11, F-15, F-21 (parts); S-02, S-04 | - | done | - |
| message-validation | M1 | F-04; S-F4 | walking-skeleton | done | - |
| sim-faults | M1 | F-10; S-03, S-04, S-06, S-F5, S-F6 | walking-skeleton | done | - |
| consensus-core | M2 | F-01, F-02; S-F1, S-F3, S-F5 | message-validation | done | - |
| lock-properties | M2 | F-02; S-F1, S-F5 | sim-faults, consensus-core | done | - |
| chain-commit | M3 | F-03, F-06; S-02, S-05 | consensus-core | done | - |
| kv-app | M3 | F-07; S-05 | chain-commit | done | - |
| mempool | M3 | F-08; S-05 | kv-app | done | - |
| vote-conflicts | M4 | F-01; S-F2, NFR-02 (RISK-24) | consensus-core, lock-properties | done | - |
| retransmission | M4 | F-22; S-04, S-F5 | sim-faults, consensus-core, vote-conflicts | done | - |
| wal-signguard | M4 | F-09; S-06, S-F6 | sim-faults, chain-commit | done | - |
| evidence | M5 | F-05; S-F1, S-F2 | message-validation, consensus-core | done | - |
| tcp-transport | M5 | F-11; S-02 | message-validation | done | - |
| block-sync | M5 | F-20; S-06, S-F6, S-F3 | kv-app, retransmission, wal-signguard, tcp-transport | done | - |
| invariants | M6 | F-13; S-03, S-04 | sim-faults, kv-app | done | - |
| byzantine-nodes | M6 | F-12; S-03, S-F1..S-F6 | evidence, block-sync, invariants | planned | - |
| mass-runner | M6 | F-14; S-04 | invariants, byzantine-nodes | planned | - |
| client-api | M6 | F-21; S-05 | mempool, evidence | planned | - |
| demo | M6 | F-15; S-02 | tcp-transport, byzantine-nodes, client-api | planned | - |
| spec-map | M7 | F-19; S-07 | consensus-core, lock-properties | planned | - |
| readme | M7 | F-16; S-01 | demo, spec-map | planned | - |

`design-doc` (F-17) is outside the mandate scope: the owner writes it (Q-019); it stays in the profile task sequence, not in this plan.

## Carried checks
Checks that a task contract gives to a later task (mandate decisions; the later contract must include them):
| Check | From | To | Source |
|---|---|---|---|
| T-09 simulation check: a vote at height h+10^9 from a Byzantine sender gives no core input and no buffer entry, and the honest nodes keep their progress | message-validation (goal r3, non-goals) | byzantine-nodes | threat model T-09; RAT-17 |
| T-01 / S-F4 simulation check: a Byzantine validator sends messages with bad signatures; the honest core gets no input from them and the honest state does not change | message-validation (goal r4, non-goals) | byzantine-nodes | threat model T-01; profile S-F4; RAT-17 |
| T-33 check: a proposal whose block does not match the signed hash makes no Evidence | message-validation (goal r3, non-goals) | evidence | threat model T-33; RAT-17 (taken: evidence goal r3 AC-02 (h)) |
| The C2 revision with read-only `App.Execute(block)` and `App.Get(key)` (the behavior change of the frozen C2 is approved by the owner, Q-094); `Valid` and `GetValue` use `Execute` (C10) | kv-app (OQ-48) | kv-app; `Get` used by client-api | C2, C10, RISK-26 |
| `GetValue` with transactions: the proposer puts only transactions that `App.Execute` accepts into the block, so `Execute` of the proposed block gives no error (C2 r16 item 3 gives no error path for `GetValue`); no panic and no zero StateHash; the A-01 limit of 1000 transactions per block | kv-app (goal r4, review KV-CR-05) | mempool | C2 r16 item 3; kv-app/A-01; RAT-58 |
| T-11 simulation check: a Byzantine proposer sends blocks with a wrong StateHash and with an invalid transaction; the honest nodes prevote nil, commit no such block, and keep equal state hashes | kv-app (goal r4, review KV-CR-09) | byzantine-nodes | threat model T-11 ("sim with an invalid-proposal variant"); RAT-58 |
| The final MaxFrameSize holds the largest block that kv-app/A-01 permits (1000 transactions of up to 1095 bytes each, about 1.1 MB, plus header and LastCommit) | kv-app (goal r4, review KV-CR-24) | tcp-transport | C4; kv-app/A-01; RAT-58 (taken: tcp-transport goal r2 R-01, A-01, AC-01) |
| The RISK-24 schedule (`TestLP_AC03c_ConflictingByzantinePrevoteSafety`, lock-properties) must decide after the C1 revision (the behavior change of the frozen C1 inv. 4 is approved by the owner, Q-089; the contract details stay in the delegated authority); Agreement and the lock lemma still hold; the design gets an independent design review before code | lock-properties (RISK-24, owner Q-089) | vote-conflicts | RISK-24, C1 inv. 4 (taken: vote-conflicts goal r3 R-07, R-08, AC-06, AC-11; design review round 1 PASS) |
| The runtime `-block-interval` pause (the node does not read frames for the interval after a commit) does not break rounds once timeout handlers change state | walking skeleton (RAT-12, owner note at ratification Q-078) | consensus-core | RAT-12, C1 inv. 9 (taken: consensus-core goal r4 R-12, AC-16, A-07, RAT-34) |
| `Valid` executes the block transactions and compares the block StateHash with the application state hash after the execution (C10 "execute before propose; `Valid` executes again and compares"); chain-commit kept the compare with the stub state hash (A-02). If the execution needs a change of the C2 `App` port text, park it (frozen contract; RISK-26) | chain-commit (goal r4, A-02) | kv-app | C10 `Valid`; chain-commit/A-02; RAT-46, RAT-49; RISK-26 |
| Client-transaction workload with loss, partitions and crashes in the seed mix: each transaction submitted to a validator that does not restart before its commit is committed exactly once within the committed window (mempool/A-03); the F-13 Validity oracle sees non-empty blocks | mempool (goal r4, non-goals; review MP-CR-01) | mass-runner | F-08, S-05; mempool/A-05; RISK-21; RAT-68 |
| The HTTP form of each `SubmitTx` result (also `ErrAlreadyCommitted` and `ErrMempoolFull`); the README limit "the same transaction bytes cannot commit again within 100 heights" (no nonce in kv-app/A-01) | mempool (goal r4, A-03; review MP-CR-13) | client-api, readme | C6 `POST /tx`; mempool/A-03; RAT-68 |
| A burst of accepted `POST /tx` submissions must not make consensus frames drop: `Tx` broadcasts share the per-peer send queue (4096 frames) with proposals and votes, and the pool takes up to 5000 transactions; a rate limit or a separate or lower-priority queue for `Tx` frames, with a burst test against one slow peer | mempool (delivery, code review MP-SEC-04, MP-CODE-11) | client-api | RISK-28; T-31; RAT-69 |
| Examine a refusal with a log line, in place of the `New` panic, when a segment Snap breaks the consensus-core/A-01 snapshot rules at restart; if that needs a change of the C2 text (C2 restart step 4), park it (frozen contract) | consensus-core (goal r4, A-01) | wal-signguard | consensus-core/A-01; RAT-35; C2 restart step 4; C5 `Load` (taken: wal-signguard goal r5 R-04, A-03, AC-07 (d); no C2 text change, contract review round 1) |
| Node-level check that the RISK-24 split (one Byzantine validator sends different prevotes of one round to different honest nodes) decides with the real retransmission; the node relays `KnownVotes` with the stored conflicting votes (C1 r17) | vote-conflicts (goal r3, non-goals; design-note §6) | retransmission | RISK-24; C1 r17; RAT-80 (taken: retransmission goal r5 R-08, AC-07) |
| S-F2 double-vote node with split delivery: honest nodes make progress after GST and Agreement holds; runs that combine a restart and a Byzantine node only after wal-signguard | vote-conflicts (goal r3, non-goals; design-note §8) | byzantine-nodes | S-F2; RISK-29; RAT-80 |
| Record the C1 r17 deviation: a conflicting vote without f+1 other supporters is refused (Algorithm 1 counts all messages); liveness argument in vote-conflicts design-note §5 | vote-conflicts (design-note §6) | spec-map | F-19; C1 r17; RAT-80 |
| `consensusctl evidence list` reads `GET /evidence`; the C6 common rules (421 for a non-loopback Host, RFC 9457 errors) also cover `GET /evidence` | evidence (goal r3, A-04, A-07 (1)) | client-api | C6, C7; RAT-102, RAT-105 |
| S-F2 double-vote: one or more honest nodes have Evidence for the Byzantine validator; a double-proposal case where one honest node receives both proposals gives proposal Evidence on that node; `consensusctl evidence verify` accepts each; no Evidence names an honest validator; the ADR-0007 R2-06 simulation "equivocation through the h+1 buffer — Evidence made" with a Byzantine node | evidence (goal r3, A-07 (2)) | byzantine-nodes | F-05, S-F2, S-F1; ADR-0007; RISK-32; RAT-105 |
| The demo logs show the `equivocation_detected` line (attributes `node`, `evidence`) of the Byzantine validator | evidence (goal r3, R-04, A-07 (3)) | demo | NFR-07, F-15; RAT-105 |
| README limits: a node's data directory must not be shared, deleted or restored from an older copy while the validator is in the set (the node can then sign again at the height of the lost segment) | wal-signguard (goal r5, review WS-C4-04) | readme | RISK-31; F-16 (limits); S-F6; RAT-98 |
| The node answers `BlockRequest` through the TCP `Reply` (C2 §Sync); a `BlockResponse` injected on an impostor inbound connection does not move the sync attempt, in a real-TCP integration test; the sim `Network.Reply` gives the tcp-transport R-04 behavior | tcp-transport (goal r2, A-06 (1)) | block-sync | T-29; C2 §Sync; ADR-0007 r4 (R2-01, R3-05); RAT-112 (taken: block-sync goal r5 R-01, R-04, R-07, AC-01, AC-09, AC-11) |
| Remove or bound the start barrier (RAT-10, replaced by tcp-transport/A-05): `make demo-smoke` with random start order passes without the barrier, and three validator processes progress when the fourth is never started (S-F3 on TCP) | tcp-transport (goal r2, A-05, A-06 (2)) | block-sync | RAT-10; RISK-17; S-F3; RAT-111, RAT-112 (taken: block-sync goal r5 R-09, A-05, AC-12) |
| With the barrier decision, correct the comment `internal/runtime/runtime.go:20` ("the tcp-transport task removes the barrier or keeps it"; A-05 moved the decision to block-sync) | tcp-transport (delivery, review TT-R2-05) | block-sync | RAT-111; RAT-117 (taken: block-sync goal r5 R-09, C-02) |
| Correct the reply memory bound text to (L + n − 1) × 4 × MaxFrameSize (outbound connections also have reply queues) | tcp-transport (delivery, review TT-S1-04, TT-S2-04) | block-sync | tcp-transport R-04, A-04; RAT-117 (taken: block-sync goal r5 §Security, AC-17) |
| Accept a `BlockResponse` only on the current connection of the sync attempt: after a redial, frames that an old outbound connection read can arrive after frames of the new connection with the same `from` | tcp-transport (delivery, review TT-R2-03, TT-S2-02) | block-sync | C2 §Sync; T-29; RAT-117 (taken: block-sync goal r5 R-06, A-04, AC-10) |
| S-F6 named scenario with a Byzantine sync server: it answers with a forged or mixed-round certificate (T-12), and a silent sync peer (T-13); the honest node catches up from an honest peer | block-sync (goal r5, A-09) | byzantine-nodes | S-F6; T-12; T-13; RAT-126 |
| The Agreement and Integrity oracles cover the heights of both commit sources (the sim commit record and the sync-source record of block-sync R-08); seed 1328081 `happy` is a regression seed | block-sync (goal r5, A-09) | invariants | F-13; NFR-01; RISK-21; RAT-126 (taken: invariants goal r3 R-02, R-03, R-09, AC-03 (xi), AC-09) |
| With the default 1 s `-block-interval` pause (RAT-12), a restarted validator process reaches the height of the others within a stated bound; if that needs a change of the pause rule (RAT-12, an accepted decision), park it for the owner | block-sync (goal r5, A-06, A-09) | demo | F-20, S-06, F-15; RAT-12; RISK-35; RAT-123, RAT-126 |
| Each named scenario S-F1..S-F6 marks its Byzantine validator in the honest set of the run (`sim.Config`, invariants R-07), so that the F-13 oracles check only the honest validators | invariants (goal r3, A-09) | byzantine-nodes | F-12, F-13, S-03; RAT-139 |
| The runs report the F-13 check counts and the liveness bound status (invariants A-08); a part of the seed mix has status `checked` (PostLoss 0 after GST, GST inside the run, run length past T0 + B0 with ≥ 3 heights after T0; DRV-23 "GST placement", "run length"); the evidence gives the fraction of seeds in each status (RISK-13 can close only with this evidence or an owner acceptance) | invariants (goal r3, A-05, A-09) | mass-runner | F-14, F-13, NFR-02; RISK-13; RISK-37; RAT-135, RAT-139 |
| `TestWS_AC09_NoEquivocationAcrossRestarts` refuses each failure except `liveness` and logs the liveness part; a test of a restart after the end of the run (down at the end, T0 does not move) | invariants (delivery, review INV-R2-01, INV-R2-04) | byzantine-nodes | F-13; RAT-140 |

## Change history
- 2026-12-12 — invariants `done` (candidate 1af7cf3, code a848662; code review round 2 PASS; full regression run PASS); new carried check invariants → byzantine-nodes (RAT-140); no sequence or dependency change.
- 2026-12-12 — invariants `ready` (goal r3, issued under the mandate; contract review round 2 PASS after round 1 FAIL; RAT-131..RAT-139); it takes the carried check block-sync → invariants (RAT-126) as R-02, R-03, R-09; new carried checks invariants → byzantine-nodes, mass-runner (RAT-139; RISK-13, RISK-37); no sequence or dependency change.
- 2026-12-12 — block-sync `ready` (goal r5, issued under the mandate; contract review round 4 PASS after rounds 1–3 FAIL; RAT-118..RAT-127); it takes the five carried checks tcp-transport → block-sync (RAT-112, RAT-117); new carried checks block-sync → byzantine-nodes, invariants, demo (RAT-126; RISK-35); no sequence or dependency change.
- 2026-12-12 — tcp-transport `done` (candidate f28541a; code review round 2 PASS; done gate PASS); next task block-sync. Three carried checks tcp-transport → block-sync from code review round 2 (TT-R2-03, TT-R2-05, TT-S2-04; RAT-117); no sequence change.
- 2026-12-12 — tcp-transport `ready` (goal r2, issued under the mandate; contract review round 1 PASS; RAT-107..RAT-114); it takes the carried check kv-app → tcp-transport (RAT-58) as R-01 / AC-01; new dependency block-sync → tcp-transport and two carried checks tcp-transport → block-sync (RAT-112); no sequence change.
- 2026-12-12 — evidence `ready` (goal r3, issued under the mandate; contract review round 2 PASS; RAT-99..RAT-106); it takes the carried check message-validation → evidence (T-33, RAT-17) as AC-02 (h); new carried checks evidence → client-api, byzantine-nodes, demo (RAT-105; RISK-32); no sequence or dependency change.
- 2026-12-12 — wal-signguard `ready` (goal r5, issued under the mandate; contract review round 4 PASS; RAT-89..RAT-98); it takes the carried check consensus-core → wal-signguard (RAT-35) as A-03; new carried check wal-signguard → readme (RAT-98, RISK-31); no sequence or dependency change.
- 2026-12-12 — retransmission `done` (candidate da81dd6; review rounds 1 and 2 PASS; full regression pass); carried check vote-conflicts → retransmission (RAT-80 (1)) done by AC-07; RISK-24 closed. No sequence or dependency change.
- 2026-12-11 — retransmission `ready` (goal r5, issued under the mandate; contract review round 4 PASS; RAT-81..RAT-88); it takes the carried check vote-conflicts → retransmission (RAT-80 (1)) as R-08 / AC-07; no new carried check; no sequence or dependency change.
- 2026-12-11 — vote-conflicts `ready` (goal r3, issued under the mandate; design review PASS; contract review round 2 PASS; C1 r17 per Q-089; RAT-70..RAT-80); carried checks vote-conflicts → retransmission, byzantine-nodes, spec-map (RAT-80); no sequence or dependency change.
- 2026-12-11 — mempool `done` (candidate f7f91f3, code review round 2 PASS, full regression pass); carried check mempool → client-api (protect consensus frames from a `Tx` burst, RISK-28, RAT-69); no sequence or dependency change.
- 2026-12-11 — mempool `ready` (goal r4, issued under the mandate; contract review round 3 PASS; RAT-59..RAT-68); carried checks mempool → mass-runner (lossy client-transaction workload) and → client-api, readme (`SubmitTx` results, A-03 limit text) (RAT-68); no sequence or dependency change.
- 2026-12-11 — kv-app `done` (candidate d5f34fb9d6, code fca660a; code review round 2 PASS; full regression pass; RISK-26 closed; ratification OQ-50, deferred to the release by Q-088); no sequence or dependency change.
- 2026-12-11 — kv-app `ready` (goal r4, issued under the mandate; contract review round 2 PASS; C2 r16 per Q-094; RAT-50..RAT-58); carried checks kv-app → mempool, byzantine-nodes, tcp-transport (RAT-58); no sequence or dependency change.
- 2026-12-11 — OQ-48 answered (Q-094): kv-app `planned` again; its contract is issued again with the C2 revision (`App.Execute`, `App.Get`) approved by the owner.
- 2026-12-11 — kv-app `parked` (OQ-48): the carried check RAT-49 shows that the C10 execution needs an `App` operation that the frozen C2 text does not name (RISK-26 occurred; mandate stop condition); goal r1 draft. mempool, block-sync, invariants and client-api depend on kv-app (directly or through mempool); the next tasks that can start are in M4 (vote-conflicts, then wal-signguard; retransmission after vote-conflicts). No sequence or dependency change.
- 2026-12-11 — chain-commit `done` (candidate a4fd09b, code review round 1 PASS, full regression pass; ratification OQ-47, deferred to the release by Q-088); no sequence or dependency change.
- 2026-12-11 — chain-commit `ready` (goal r4, issued under the mandate; contract review round 3 PASS; RAT-45..RAT-48); carried check chain-commit → kv-app (StateHash after execution, RAT-49; RISK-26); no sequence or dependency change.
- 2026-12-11 — checkpoint M2 answered: M3..M7 continue (Q-088); new task vote-conflicts in M4 before retransmission (Q-089; RISK-24); retransmission depends on it.
- 2026-12-11 — lock-properties `done` (candidate 6ca5207, code review round 3 PASS, full regression pass; goal r7 without material change, RAT-44; ratification OQ-45; RISK-25 new); M2 complete, checkpoint `stop` (owner core review, Q-065); no sequence or dependency change.
- 2026-12-11 — lock-properties `ready` (goal r6, issued under the mandate; contract review round 5 PASS; RAT-37..RAT-43); RISK-24 found in the contract review (owner question OQ-44, before the retransmission contract; it does not park lock-properties); no sequence or dependency change.
- 2026-12-11 — consensus-core `done` (candidate ddc37bd, last review round 3 PASS, full regression pass with profile r9 steps; RISK-22 closed; ratification OQ-43 for RAT-28..RAT-36); no sequence or dependency change.
- 2026-12-11 — consensus-core `ready` (goal r4, issued under the mandate; contract review round 3 PASS; RAT-28..RAT-34); carried check consensus-core → wal-signguard (RAT-35); no sequence or dependency change.
- 2026-12-11 — checkpoint M1 answered (Q-078); carried check for consensus-core (block-interval pause); no status change (M1 done, M2 planned).
- 2026-12-11 — sim-faults `done` (candidate 4fdff55, last review round 2 PASS, full regression pass; contracts r15 §C11 RAT-27; ratification row in the owner queue).
- 2026-12-10 — sim-faults `ready` (goal r5, issued under the mandate; RAT-18..RAT-25); S-06 added to its row as a reference (the contract cites S-06 through R-04); no scope, sequence or dependency change.
- 2026-12-10 — message-validation `done` (candidate 943ee54, last review PASS, full regression pass; ratification OQ-40).
- 2026-12-10 — message-validation `ready` (goal r4, issued under the mandate).
- 2026-12-10 — §Carried checks added (message-validation contract, RAT-17, mandate decision); no sequence or dependency change.
- 2026-12-10 — first plan (draft), from the task sequence of the profile and `proven/architecture/skeleton.md` §Proposed task sequence; approved with the mandate (owner Q-068, OQ-39; sha256 cffbf3e4032398906a89d445d4754e814da02d2a8fd6febce7bb72b0698bad86).
