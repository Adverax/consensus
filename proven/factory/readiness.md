# Factory readiness: dry run of the issue rule

Date: 2026-12-10. Profile: r4 draft (mandate draft). Plan: `proven/plan.md` (draft).
These sketches are not task contracts. They get no approval and do not go into `goal.md`. The factory writes each contract again before its task, from the current code (input contract, section 5.3).

Classification of each decision (input contract, section 5.4):
- `settled` — the profile, the contracts, an accepted ADR or the threat model gives it;
- `assumable` — an assumption that item 4 permits (reversible; for security and data the more restrictive alternative; ratified after the work);
- `parks` — only the owner can give it.

Result: 19 tasks in scope; 0 tasks park with the current answers. Expected assumptions: listed per task (A-…). Outside scope: `design-doc` (F-17, the owner writes it).

## M1
### message-validation (F-04; T-01..T-04, T-08, T-09, T-28, T-33)
Sketch ACs: strict decode and validation of every C4 body including `Tx`, `BlockRequest`, `BlockResponse` (C4, C3); ingress steps 1–2 for every frame type (C2); round-trip, canonical-encoding and bit-flip properties for the new bodies (ADR-0004); fuzz target per new decoder (security baseline); replay of an old or duplicate message gives no extra action (T-04).
Decisions: body layouts — settled (C4 r13, frozen header and types); max frame size — assumable (A: keep 4 MiB until tcp-transport; reversible).

### sim-faults (F-10; T-14)
Sketch ACs: seeded delays, losses, reorders and partitions; GST inside the run; same seed → same digest with faults (NFR-03); sim disk model with process crash and power loss, fault injection, fsync-error mode, corruption injection, enumeration of operation boundaries (skeleton.md §Test strategy, crash row); crash and restart hooks.
Decisions: disk model semantics — settled (skeleton.md, ADR-0005 r10); default fault parameters (loss rate, delay range) — assumable (A: profile-free test parameters, reversible).

## M2 (checkpoint: owner core review, Q-065)
### consensus-core (F-01, F-02; T-04, T-05, T-10)
Sketch ACs: Algorithm 1 lines 22–27 nil prevote, 28–33, 34–35, 44–46, 47–48, 55–56, 57–67 with one test group per rule (F-19 line IDs); proposer rotation kept (`(h−1+r) mod n`); timeouts `base + r·delta` (C1 inv. 9); C1 invariants 1–14; restore from a snapshot (C1 inv. 7, 8, 13); explanation note (Q-065).
Decisions: timeout base and delta for the sim — assumable (A: test values; C9 sets the demo values); h+1 buffer M — assumable (A: keep 4); restore behavior — settled (C1 inv. 8, 13, 14).

### lock-properties (F-02; RISK-09; T-10)
Sketch ACs: adversarial schedules that exercise each lock rule (S-F1, S-F5 shapes); `testing/quick` local lock properties; `FuzzCoreSequence` (test strategy); Agreement holds in every schedule (NFR-01); explanation note (Q-065).
Decisions: schedule set — assumable (A: the DRV/R2 review-driven scenarios of skeleton.md plus generated schedules).

## M3
### chain-commit (F-03, F-06; T-11, T-12)
Sketch ACs: `VerifyCommit` exactly as C10 (same H, R and hash; ascending distinct indexes; 2f+1; signature over C3 precommit bytes); full `Valid` of C10; DRV-01 mixed-round negative; Decide output accepted by `VerifyCommit` (C1 inv. 6).
Decisions: all settled (C10, T-11, T-12).

### kv-app (F-07; T-11)
Sketch ACs: deterministic KV state machine; state hash in the block (C10 StateHash: execute before propose, `Valid` executes again); app validates blocks; replay from the block store rebuilds the state (ADR-0006); determinism property.
Decisions: transaction content and limits — C10 says "the kv-app task defines content and limits"; profile and contracts give no values → assumable, restrictive (A: canonical binary `set key value`, key 1..64 bytes, value 0..1024 bytes, at most N transactions per block, invalid transaction → invalid block; reversible before the first release, no compatibility applies (ADR-0004)). State hash construction — assumable (A: SHA-256 over sorted key/value pairs, canonical). Neither changes a feature boundary, money, personal data or a frozen contract (C10 leaves content opaque).

### mempool (F-08; T-21, T-31)
Sketch ACs: accept, dedupe by hash, relay once (C4 `Tx`), include in blocks, remove committed; size and count limits; full mempool rejects new transactions (T-31).
Decisions: limits — assumable, restrictive (A: small fixed count and byte limits; DoS beyond them is NG-06).

## M4
### retransmission (F-22; L1, L2; T-09; RISK-12)
Sketch ACs: periodic resend of own proposals of all rounds and `KnownVotes()` (C2 retransmission); after GST all honest messages arrive (NFR-02 support); event volume measured against NFR-04 (RISK-12).
Decisions: period P — assumable (A: configured, chosen so NFR-04 holds; reversible).

### wal-signguard (F-09; T-14..T-17; RISK-10, RISK-14)
Sketch ACs: C5 exactly (WriteAtomic, segments, block files, restart steps 1–6, sign guard rules and order); crash table rows; tests W1–W7, B1, B2, T-15 (a)–(g) each with its mutant (ADR-0005 r10); explanation note (Q-065). Owner review at the end (Q-065).
Decisions: all settled (ADR-0005, ADR-0006, C2, C5).

## M5
### evidence (F-05; T-05..T-07, T-30)
Sketch ACs: detector for double prevote, precommit, proposal (C7); ≤ 1 Evidence per (validator, H, R, kind); kept in memory (ADR-0006, owner Q-050); logged; `consensusctl evidence verify` offline (C7) with negative cases (T-07); explanation note (Q-065).
Decisions: settled (C7, ADR-0006, Q-010 as narrowed by Q-050).

### tcp-transport (F-11; T-08, T-23, T-29; WS-R1-04, WS-R2-07)
Sketch ACs: final max frame size (holds the largest permitted block, C4); inbound connection limit and inbox memory bound (review notes WS-R1-04, WS-R2-07); impostor inbound connection gets only a BlockResponse to its own request (T-29, R2-01, R3-05); reconnect; start barrier removed or kept as an option (RAT-10).
Decisions: limits — assumable, restrictive; barrier: keep as an option or remove — assumable (A: keep as an off-by-default option until the demo task; reversible).

### block-sync (F-20; L3, L4; T-12, T-13, T-32; RISK-15)
Sketch ACs: triggers (a) and (b), rotation, attempt IDs, acceptance rules (C2 Sync, ADR-0007); single commit path with Decide and sync at one height (RISK-15); DRV-01 trace; record Decide at the node action, not at `Append` (WS-R2-06).
Decisions: `SyncDelay` and request timeout values — assumable; all behavior settled (ADR-0007, C2).

## M6
### invariants (F-13; NFR-01, NFR-02; RISK-13)
Sketch ACs: the DRV-23 list of skeleton.md (run length, GST inside the run, fault model after GST, liveness oracle with a bound, non-vacuity check, Byzantine count ≤ f, Validity from kv-app rules, Integrity with `VerifyCommit`, Agreement by block hash, R2-03 stall, no honest equivocation across restarts).
Decisions: numeric liveness bound (NFR-02 deferred topic) — the profile delegates it to the coordinator and the architect at task level → assumable (A: bound derived from the timeouts and P; recorded for ratification). Not a threshold deviation: the profile has no number.

### byzantine-nodes (F-12; T-11, T-27)
Sketch ACs: Byzantine actors for S-F1..S-F6 on the Network port (`internal/byzantine`, only sim and `cmd/byznode`, ADR-0003); each named scenario gives the expected result of TZ §5 and passes the invariants.
Decisions: settled (profile S-F1..S-F6, ADR-0003).

### mass-runner (F-14; NFR-04)
Sketch ACs: quick mode 100 random seeds with `-race` ≤ 2 min; full mode 1000 seeds ≤ 10 min; failed seed prints the repeat command (C8); all named scenarios in the seed mix.
Decisions: scenario mix per seed — assumable.

### client-api (F-21, NFR-10; T-18..T-22)
Sketch ACs: C6 endpoints with RFC 9457 errors, 415, 421 (non-loopback Host), 413 (T-19, T-20, WS-R1-11); strict JSON (T-21); public data only (T-22); `consensusctl put/get/status/evidence list/load` (C7); load generator prints tx/s and mean time to commit (NFR-10).
Decisions: body size limit — assumable, restrictive.

### demo (F-15, NFR-07)
Sketch ACs: `make demo` and compose with 4 validators, one Byzantine (`cmd/byznode`); logs show detection (`equivocation_detected`) and height increase; demo-smoke with CLI tx, equal honest state hashes, `kill -9` and restart (test strategy); compose-smoke.
Decisions: which Byzantine behavior the demo shows — assumable (A: double vote, S-F2, because detection is visible in the logs; reversible). `-block-interval` default kept (RAT-12).

## M7
### spec-map (F-19, S-07)
Sketch ACs: each line of Algorithm 1 → code and tests; intended deviations of C1 inv. 13 and inv. 14 recorded; link to the official Tendermint TLA+ specification with a name map (Q-011).
Decisions: which official specification to link — assumable (A: the TLA+ specification of Tendermint consensus maintained by Informal Systems / CometBFT; verify the URL at task time).

### readme (F-16, PC-08, PC-09)
Sketch ACs: fault model, architecture with a diagram, one-command cluster start, how to repeat a Byzantine scenario, limits, the non-goals of TZ §8, performance not a goal (NFR-10), API is a demo interface (Q-022); English (Q-007); describes only this project (PC-08); no CI badge (Q-038). Also correct the `CLAUDE.md` exit-code text (WS-R3-07).
Decisions: wording — assumable; the owner sees the README at the M7 checkpoint before any push (push is reserved).

## Items for the owner (not parks)
- Mandate fields the sources do not give: budget, time limits, release version (OQ-38).
- Approval of profile r4 with the mandate and of the plan (OQ-39, after OQ-38).
- Ratification batch of the walking skeleton (OQ-35, open).
