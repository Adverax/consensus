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

## Code review (delivery)

### Round 1 — candidate 193ff0579b (2026-12-12)
Reviewers: two new `proven:reviewer` (Opus), concern areas that do not overlap. Part A: `internal/wal`, `internal/consensus`, the contracts diff. Part B: `internal/node`, `internal/sim`, `internal/runtime`, `cmd/node`, `e2e/`, build files. Input: `review-evidence/` (full diff e9faf55..193ff0579b by concern, README with identities), goal r5, contracts r18, ADRs, threat model, evidence logs, mutants, changed tests, explanation note. No author rationale.
Part A verdict: INSUFFICIENT_EVIDENCE (only WS-R1A-03); else PASS. Part B verdict: CHANGES_REQUIRED. Consolidated verdict (coordinator): CHANGES_REQUIRED, blocker 0, major 2.

| ID | Severity | Finding | Disposition |
|---|---|---|---|
| WS-R1A-01 | minor | `osdisk.go:58-66`: the AC-11 test hook runs before the real `syncPath`, not around it; a mutant that removes only `syncPath` survives. | Open: route the real sync through the hook; add the mutant G12b. |
| WS-R1A-02 | minor | `atomic.go:56-65` `syncDir`: no `Close` of the directory handle after a `Sync` error. | Open: close on the error path; no second `Sync`. |
| WS-R1A-03 | minor | Mutants ran on a090e24, not on the candidate. | Coordinator check: `git diff --stat a090e24 193ff0579b -- . ':!proven'` lists only `internal/node/export_test.go`, `retransmit_test.go`, `ws_gap_test.go` (test files). Open until a recorded run (`proven-check run`) keeps it. |
| WS-R1A-04 | note | `REG.test-race` used cached results (no `-count=1`). | The profile command is `go test -race ./...`; the cache is keyed on the inputs. No change of the step table (profile revision). A `-count=1` run of `internal/runtime` and `internal/sim` is added as a check item. |
| WS-R1A-05 | note | Golden files come from test builders, not literal hex. | Accepted as is: the builders use only `encoding/binary`, `hash/crc32` and the frozen C3/C10 encoders; the reviewer compared them with r18. |
| WS-R1A-06 | note | `ReadFile` reads a whole file without a size limit (TB-3, write access needed). | Deferred: candidate for a later threat model revision; no C5 rule. |
| WS-R1A-07 | note | Block file validation does not check the commit against the block or the hash chain. | Deferred: C-01 does not permit more validation items; candidate for a later C5 revision. |
| WS-R1B-01 | major | `TestWS_AC12_RestartResignsLoadedIntents` is flaky (Linux failure, exit 2 in `runs.jsonl`; log overwritten by the passing re-run): node 3 can decide B+1 before its first retransmission tick, then the re-signed frames are never sent. Test at fault; code agrees with the contract. | Open: deterministic test; keep the failure evidence in `state.md`. |
| WS-R1B-02 | major | No evidence shows how the AC-10 (b) base digests in `internal/sim/testdata/ws_base_digests.txt` were made at e9faf55. | Open: recorded base run in a worktree at e9faf55 that prints the digests, and a diff against the file. |
| WS-R1B-03 | minor | After a start refused in step 1, the runtime status calls `Node.Height()`, which reads the block files (R-04 literal text). | Open: `Node.Height()` returns the last height when `n.err` is set, or the runtime publishes store values only after `Start` returned nil; runtime test with a step-1 fault. |
| WS-R1B-04 | minor | AC-12 compares the hash at B only when node 3 is at B. | Open: compare the hash of block file B after the final stop. |
| WS-R1B-05 | note | `runtime.go:224-227` discards a `LastHash` error. | Open: take the error (R-02 "no caller discards it"). |
| WS-R1B-06 | note | `node.go:615-619`: a `Height()` error in the commit path does not end the commit. | Open: return after the error. |
| WS-R1B-07 | note | `node.go:6-15` package comment is out of date. | Open: one sentence. |
| WS-R1B-08 | note | Evidence files name a090e24. | Fixed in the explanation note and changed-tests header (193ff0579b); mutants file: see WS-R1A-03. |

Minimality (both parts): no code without an approved item; the unexported test hooks in product files are nil in the product and each serves an AC test.

### Round 2 — candidate f97599a2f9 (2026-12-12)
Reviewer: a new `proven:reviewer` (Opus). Input: `review-evidence/diff-round2.patch` (193ff0579b..f97599a2f9), the round 1 findings, goal r5, contracts r18, the final regression logs on f97599a2f9, mutants round 2, AC10b logs, `state.md`. Verdict: PASS (blocker 0, major 0). Round 1 dispositions by the reviewer: WS-R1A-01..05, WS-R1B-01, 03..08 closed; WS-R1B-02 partly closed (see WS-R2-02); WS-R1A-06, 07 deferred.

| ID | Severity | Finding | Disposition |
|---|---|---|---|
| WS-R2-01 | minor | The `Node.Height()` early return after a stop is not necessary (the `Run` change closes WS-R1B-03; G18 shows it) and gives a wrong C6 pairing after an `Apply` failure (height H−1 with the hash of block H). | Fixed: early return removed (f577141). Added code without justification does not stay. |
| WS-R2-02 | minor | AC-10 (b) evidence keeps the equality (empty diff, exit 0) but not the base digest lines or the text of the temporary test. | Accepted as a recorded limit: the `AC10b-base-diff` record (exit 0, empty diff of 50 lines) and the byte-equal base and candidate `sim-quick` logs (26752 events) support the claim; the reviewer rates "digests wrong" as low. A later run can keep the lines. |
| WS-R2-03 | minor | AC-12 keeps a small race: frames queued in the peer transport before the mute can reach node 3 after it connects again. | Open (recorded): not seen; the final regression (macOS and Linux) passed; 20 of 20 macOS runs passed. Remedy for a later change: mute below the transport queue, or assert node 3 stays at B until the frames are seen. |
| WS-R2-04 | note | G12b cannot see the default `syncPath` on the production path. | Recorded in `mutants.md`; no change. |
| WS-R2-05 | note | The repairs of WS-R1B-05 and WS-R1B-06 have no test that fails without them (`FileBlocks` cannot fail after its check); `publish` does not check `Err()` after a `Height()` error. | Recorded; defensive code for R-02 "no caller discards it". |
| WS-R2-06 | note | `atomic.go:27-28` comment out of date. | Fixed (f577141). |

### Round 3 — candidate f5771411fe (delta of WS-R2-01 and WS-R2-06)
Reviewer: a new `proven:reviewer` (Opus). Input: `review-evidence/diff-round3.patch`, `node.go`, `runtime.go`, `atomic.go`, AC-23 test, goal r5, contracts r18, the regression logs on f5771411fe (run identity e0318d2). Verdict: PASS for the full candidate f5771411fe (rounds 1–2 cover the rest); blocker 0, major 0, minor 0. WS-R2-01 and WS-R2-06 closed. The `Run` guard alone keeps R-04 for a refused start; AC-23 covers it (by reasoning; mutant G18 ran on f97599a2f9).

| ID | Severity | Finding | Disposition |
|---|---|---|---|
| WS-R3-01 | note | No test injects an `Apply` error to check the C6 pairing after a stop. | Recorded; kv-app owns the `Apply` path. |
| WS-R3-02 | note | The round 3 `AC10b-base-diff` record shows only that `internal/sim` did not change after f97599a2f9; the AC-10 (b) guard is `TestWS_AC10_CrashFreeDigestsEqualBase` in the uncached run (exit 0). The base digest comparison record of round 2 is in commit 8d66f9a. | Recorded. |
| WS-R3-03 | note | The review block of `evidence.json` still showed round 1. | Fixed: `proven-check set --review PASS --round 3`. |

Residual items that stay open (not blocker or major): WS-R2-02 (AC-10 (b) evidence keeps the equality, not the lines), WS-R2-03 (small AC-12 race through peer queues), WS-R2-04, WS-R2-05, WS-R3-01, the sim end-of-run store read of a node whose start was refused (reviewer note; R-06 permits the read at the end of the run), WS-R1A-06, WS-R1A-07 (deferred).
