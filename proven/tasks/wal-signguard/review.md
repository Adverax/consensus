# Review: wal-signguard

## Contract review (issue rule, input contract section 5.4 item 5)

### Round 1 — goal r1 (2026-12-12)
Reviewer: new `proven:reviewer` (Opus), read-only; candidate: the working-tree `goal.md` r1 (untracked, no blob ID).
Verdict: FAIL (6 major, 0 blocker).
Trace check: each R and AC cites an approved clause; no scope creep (`-data` follows from F-09 and C11; the `kill -9` test is in the approved test strategy, profile §Test strategy "Process end-to-end"; C-06 is possible because the sim digest does not depend on the store type, `internal/sim/sim.go:579-582`). A-03 is not a C2 behavior change: C2 restart step 4 does not say that its refusal list is complete, the panic comes from consensus-core/A-01 (not the frozen C1 text), the observable result stays "no start, no signature", and the backend conventions forbid a panic on input (`backend-conventions.md:38`). No park.

| ID | Severity | Finding (short) | Disposition (goal r2) |
|---|---|---|---|
| WS-C-01 | major | File block store in `internal/chain` gives an import cycle (consensus [test] → chain → wal → consensus). | Fixed: the file block store goes into `internal/wal`; `internal/chain` unchanged (C-02, §Interface contracts). |
| WS-C-02 | major | AC-12 and AC-13 (b) pass with a broken WAL restore: `/status` comes from the block store before `Start`. | Fixed: stop after `wal/<B+1>.wal` exists; restart event with ≥ 1 loaded intent; re-signed frames equal to the frames before the stop; node started and no error. AC-13 (b) repeats the kill (≤ 3) until a restart loads ≥ 1 intent. |
| WS-C-03 | major | New data directories are not made durable (C5 "A directory cannot be new"); A-02 and C11 disagree on who creates them. | Fixed: the OS adapter constructor creates the directories and syncs each parent (R-05, A-02); AC-11 checks it; AC-15 checks mode 0700; mutant G12. |
| WS-C-04 | major | Block store errors after `Start` are discarded (`node.go:217`), against C2 "Any error stops the node"; `Height()` cost and test timing. | Fixed: R-02 fail-stop for each block store error; `Load` and `LastHash` get an error result; delegated in-memory height after the open check; AC-02 opens a new store per state; AC-04 (h). |
| WS-C-05 | major | AC-19 is weaker than ADR-0005 and T-15 (one mutant per test). | Fixed: AC-19 pairs each mutant with its test. |
| WS-C-06 | major | No AC for the commit-path boundary enumeration and the `t.TempDir()` file-store cases of skeleton.md "Crash/restart". | Fixed: AC-21 (commit path and restart step 1 boundaries; mutant G11), AC-22 (real-file restart cases). |
| WS-C-07 | minor | A-03: remove the `recover` alternative; snapshot rules not in the `Load` decoder. | Fixed in A-03 and A-01. |
| WS-C-08 | minor | AC-02 lacks magic, version, trailing byte and block-height variants. | Fixed: AC-02 (f)–(h). |
| WS-C-09 | minor | AC-01 and AC-02 are round trips through the code under test; A-01 lacks step values and the flag rule; A-01 lets the text follow the code. | Fixed: golden vectors in AC-01 and AC-02; A-01 step values, flag rule, no change without a contract revision. |
| WS-C-10 | minor | AC-04 (f) lacks step 1 `Remove`, `Dir.Close`, both RAT-24 modes; (b) lacks a lower step in the same round. | Fixed in AC-04. |
| WS-C-11 | minor | AC-03 wording for a first intent into a new segment. | Fixed. |
| WS-C-12 | minor | AC-06 (g) temp length; (d) own votes in the tick; no cases for damaged segment ≤ B, `DropBelow` error in the commit path, `Segments()` fault. | Fixed: AC-06 (g), (d), (j), (k), (l). |
| WS-C-13 | minor | AC-14 has no allocation measure. | Fixed: `TotalAlloc` difference < 1 MiB. |
| WS-C-14 | minor | Compose can reuse old volumes. | Fixed: AC-13 (c) `down -v` before `up`. |
| WS-C-15 | note | R-10 cites Q-065, replaced by Q-088. | Fixed. |
| WS-C-16 | note | Sim disk seeds must not draw from the run RNG; PL in the sim affects only unsynced removes. | Fixed in A-04; the PL note is already in A-04. |
| WS-C-17 | note | AC-12 must listen again on the same address; AC-13 must be in the demo-smoke `-run` set. | Fixed in AC-12 and AC-13. |

### Round 2 — goal r2 (2026-12-12)
Reviewer: new `proven:reviewer` (Opus), read-only; candidate: working-tree `goal.md` r2 (untracked).
Verdict: FAIL (2 major, 0 blocker). Round 1 dispositions: WS-C-01, 03, 05..08, 10..17 fixed; WS-C-02, WS-C-04, WS-C-09 partly fixed (see WS-C2-01, 04, 06, 07). AC-19 pairing confirmed (each paired test kills its mutant in the stated setup; G5 needs the Snap.H ≠ H case). AC-21 is possible with `sim.Boundaries` and `CrashStates` in `node_test`. A-01..A-06: no reserved item, no feature boundary, no frozen-contract behavior change.

| ID | Severity | Finding (short) | Disposition (goal r3) |
|---|---|---|---|
| WS-C2-01 | major | The runtime publishes the status from the block store before `node.Start` (`runtime.go:106-110, :182-185`); a store open scan can read entries before restart step 1; only node-level order is tested. | Fixed: R-04 "nothing reads a WAL or block store entry before step 1, also not the runtime status; the store check is part of step 2"; AC-23 (call log through `runtime.New` + `Run`); mutant G14. |
| WS-C2-02 | major | No check of loaded intents at restart (C3 decode, hasBlock vs kind, H, chain ID, validator, block hash); a crafted record can panic or be signed. | Fixed: A-07 (RAT-95), AC-07 (e), mutant G13. |
| WS-C2-03 | minor | AC-01 variants do not recompute CRCs, so the CRC check hides missing checks. | Fixed: recomputed CRCs; bad Snap record defined. |
| WS-C2-04 | minor | Block file layout missing for the golden vector. | Fixed: A-01 block file layout. |
| WS-C2-05 | minor | No check of canonical refusals; fuzz checks only "no panic". | Fixed: R-08, AC-14 round-trip; AC-01 flag = 2 and extra payload byte. |
| WS-C2-06 | minor | AC-12 timing race. | Fixed: directory read after the stop, signer hook, repeat rule (≤ 3). |
| WS-C2-07 | minor | Restart log event not listed. | Fixed: §Interface contracts. |
| WS-C2-08 | minor | The sim restart can keep memory objects from before the crash. | Fixed: R-06 new objects; AC-09 disk read check; mutant G15. |
| WS-C2-09 | minor | Directory sync only for created entries; ancestors not settled. | Fixed: A-02 always syncs the parent of `<dir>` and `<dir>`; absent parent → error; AC-11. |
| WS-C2-10 | minor | Non-canonical entries in `wal/` and `blocks/` not settled. | Fixed: A-08 (RAT-96), AC-07 (f), mutant G16. |
| WS-C2-11 | note | AC-21: "decide again" does not tell a restored lock from a lost one; segment h−1 raises the arrangements above 3; torn forms. | Fixed: same block hash, lock check; segment h−1 removed from the setup; torn forms named. |
| WS-C2-12 | note | AC-14 `TotalAlloc` is per process. | Fixed: not parallel. |
| WS-C2-13 | note | AC-15 (b) runtime cannot make a guard refusal. | Fixed: node-level logs through the same handler. |
| WS-C2-14 | note | A-03 adds an exported function outside the C1 Go block. | Fixed: recorded in §Interface contracts. |
| WS-C2-15 | note | RAT rows missing in `proven/ratification.md`. | Fixed: RAT-89..RAT-96 written (pending). |
| WS-C2-16 | note | Long sentences; AC-06 (i) unclear. | Partly fixed: R-02 split; AC-06 (i) names the port operations. |

### Round 3 — goal r3 (2026-12-12; commit bc2567c, blob 45084d4)
Reviewer: new `proven:reviewer` (Opus), read-only.
Verdict: FAIL (2 major, 0 blocker). Round 2 dispositions: fixed except WS-C2-02 and WS-C2-08 (partly, see WS-C3-01, WS-C3-02); WS-C2-16 note only. No scope creep; A-01..A-08 change no reserved item; AC-23 and G14 possible with `runtime.go` as it is.

| ID | Severity | Finding (short) | Disposition (goal r4) |
|---|---|---|---|
| WS-C3-01 | major | A crafted segment with prevotes (B+1, 0) for x and y passes all A-07 rules; step 6 signs both (equivocation from TB-3 input). | Fixed: A-07 order rule (strictly increasing (R, step)) and Snap-not-below rule; AC-07 (e) cases; mutant G17; RAT-95 updated. |
| WS-C3-02 | major | G15 → AC-09 disk-read check does not kill G15 (an old object without a cache still reads the file); G15 can be equivalent. | Fixed: AC-09 object-identity hook (`export_test.go`); G15 paired with it. |
| WS-C3-03 | minor | AC-23 status oracle not testable, stricter than R-04, against C6. | Fixed: A-09 (RAT-97) status = height 0 and genesis hash until `node.Start` returns, then B; AC-23 concrete. |
| WS-C3-04 | minor | Sim checks read the stores of a crashed node and discard errors (`sim.go:401, :417-431, :435, :442`). | Fixed: R-04 "the node object that starts"; R-06 sim checks use the last reported values between a crash and the restart; read errors are internal errors. |
| WS-C3-05 | minor | A-07 reason "not a C2 text change" not accurate (C2 step 0 alone would refuse one intent and continue). | Fixed: A-07 and RAT-95 restate the relation to C2. |
| WS-C3-06 | note | A-01: block file validation items; minimum record length; step and round ranges. | Fixed in A-01; AC-01 variants length 0, step 4, round 2^31. |
| WS-C3-07 | note | A-07 lacks the proposal block height rule. | Fixed. |

### Round 4 — goal r4 (2026-12-12; commit 41ca524, blob af5590c)
Reviewer: new `proven:reviewer` (Opus), read-only.
Verdict: PASS (0 blocker, 0 major; 4 minor, 4 notes). Round 3 dispositions: fixed, except WS-C3-05 partly (WS-C4-02). A-07 refuses no segment that an honest node can write (guard rules and core step and round order, `rules.go:62-235`; `stamp`, `consensus.go:438-451`); G17 is killable; A-01 ranges agree with `types.Round int32` and `checkSnapshot`; A-09 agrees with `runtime_test.go:383-388`. Trace: each R and AC cites an approved clause; no scope creep; A-01..A-09 touch no reserved item.

| ID | Severity | Finding (short) | Disposition (goal r5) |
|---|---|---|---|
| WS-C4-01 | minor | RAT-93 says G1–G16. | Fixed: G1–G17. |
| WS-C4-02 | minor | A-07 sentence on C2 wrong (step 0 checks only H and Snap.H; the other cases are signed or panic); "rules (2) and (3)" permit a duplicate. | Fixed in A-07; RAT-95 unchanged in meaning. |
| WS-C4-03 | minor | The A-09 status rule is not in C6. | Fixed: one C6 line in contracts r18 (C-01, §Interface contracts, AC-18, A-09). |
| WS-C4-04 | minor | No record of the deletion or rollback of a data directory (double signature by an operator action). | Fixed as a record: RISK-31 (owner decides the residual at the release gate); carried check to readme (RAT-98). No new requirement. |
| WS-C4-05 | note | AC-23 start barrier and wait. | Fixed: Hello-only or fresh peers; wait for status height 2. |
| WS-C4-06 | note | R-06 for a node that is down at the end; error class. | Fixed: last reported values; store read error → `node_alive` (exit 1). |
| WS-C4-07 | note | AC-01 lacks LockedRound −2, flag 2 on hasValid, minimum length − 1. | Fixed. |
| WS-C4-08 | note | G15 hook cannot see a guard inside the node. | Fixed: "or the new node object". |

Contract result: r5 = r4 plus these minor remedies and notes only; `ready` under the mandate (issue rule, section 5.4 item 6).
