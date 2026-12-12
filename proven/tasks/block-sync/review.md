# Reviews: block-sync

## Contract review (issue rule, input contract section 5.4 item 5)

### Round 1 — goal r1 (draft)
Reviewer: new `proven:reviewer` (Opus), factory issue session 2026-12-12, read-only tools (it did not run Git or tests; it checked the baseline line numbers in the working tree).
Scope: trace check of each R and AC against the cited clause; each assumption against item 4; scope against item 3; carried checks of `proven/plan.md`; consistency of R, AC, A and mutants.
Verdict: FAIL (0 blocker, 6 major, 9 minor, 5 notes). No hidden change of a frozen contract and no owner-reserved decision; all five carried checks to block-sync are taken.

| ID | Severity | Location | Finding (short) | Disposition in r2 |
|---|---|---|---|---|
| BS-C-01 | major | AC-14 (c), (d) | With node 3 silent for the whole run, the sim fails `liveness` (all nodes must reach the target; `safety_test.go:86-93` expects `InvLiveness` for this setup); the AC expected no failure. | Fixed: (c), (d), (i) expect `liveness` at the time limit, with nodes 0..2 at the target height, Agreement, and the sync commit record. |
| BS-C-02 | major | A-07, R-08, C-04 | A `synced` line in place of `decided`, and a sync record in place of the commit record, break the existing oracles (`e2e_test.go` TestDemoSmoke, the runtime `agree` helper, TestAC16; sim tests that read `recDecide`). | Fixed: `decided` stays for both sources with the attribute `source`; the commit record stays, plus a new source record (A-07, A-08, R-08, R-11). |
| BS-C-03 | major | R-03, AC-06 | A timeout event with only (attempt, height) cannot tell a stale timeout of an earlier request of the same height from the current one. | Fixed: request number in the event; AC-06 (e); mutant S4. |
| BS-C-04 | major | AC-14 (d) | With one silent node and node 2 behind, nodes 0 and 1 stay in round 0 (`rules.go:139`), so the R2-03 premise (more than M rounds) does not occur. | Fixed: injected signed h+1 messages of rounds 0..M+1; oracle: a buffer drop before the catch-up. |
| BS-C-05 | major | A-01, A-06, R-10, AC-13 | The answering runtime reads no frame during its 1 s pause, so requests wait and the catch-up can be no faster than the cluster. | Fixed: R-10 (b), A-06 (2): `BlockRequest` frames reach the node during the pause; other frames are held with a bound; AC-13 (c); mutant S18. |
| BS-C-06 | major | AC-14, AC-08; RISK-15; T-13 | The ADR-0007 sim tests "Decide and sync at the same height" and "silent sync peer" were not in the sim. | Fixed: AC-14 (h), (i). |
| BS-C-07 | minor | A-06, C-02 | A-06 changes RAT-12 (2) without saying so; the `cmd/node` help text becomes wrong. | Fixed: A-06 names it; the help text is in C-02. |
| BS-C-08 | minor | A-04 | The drop covers all frame types; the contract did not say why that is safe, nor that current-connection frames are never dropped. | Fixed: A-04 text; AC-10 (a) second case. |
| BS-C-09 | minor | R-02 (b) | No rule for a `SyncDelay` that runs at the end of an attempt; the event must carry h. | Fixed: R-02 (b); AC-03 (e); mutant S22. |
| BS-C-10 | minor | A-03 (3) | The "late" reading was wrong when the rotation comes back to the same peer. | Fixed: A-03 (3) corrected (literal C2 kept; liveness only). |
| BS-C-11 | minor | R-01 | The quote was a code comment, not C2. | Fixed: cites `contracts.md:65`. |
| BS-C-12 | minor | AC-06 (b) | Height of the stale event not given; mutant could survive. | Fixed. |
| BS-C-13 | minor | R-07, A-08 | Closed-connection check time not given. | Fixed: at the delivery time. |
| BS-C-14 | minor | R-12 (e) | "after one rotation" wrong when peers hold blocks. | Fixed: "each attempt … ends". |
| BS-C-15 | minor | AC-11 | T-29 text: the impostor gets no other frame. | Fixed. |
| BS-C-16 | note | A-09 | Mutants missing for step 6 of a sync commit, the sim closed connection, the source record. | Fixed: S19..S21. |
| BS-C-17 | note | R-11 | NFR-07 does not cover sync. | Fixed: removed. |
| BS-C-18 | note | A-05, C-02 | Transport `Ready()` unused after the barrier removal. | Recorded in C-02 (kept, unused). |
| BS-C-19 | note | A-02 | Trigger signer = self only with a restored data directory. | Fixed: self skipped. |
| BS-C-20 | note | §Verification, A-10 | RISK-19 measurement location; demo-smoke 5 min timeout. | Fixed: `internal/node` test file; timeout can go to 10 min. |

### Round 2 — goal r2 (draft)
Reviewer: a new `proven:reviewer` (Opus), factory issue session 2026-12-12, read-only tools (no Git, no test runs; baseline line references matched the working tree).
Verdict: FAIL (1 blocker, 2 major, 10 minor, 2 notes). Trace otherwise holds: no hidden behavior change of a frozen contract; all five carried checks to block-sync taken; peer orders and counts correct under A-02; A-04 and A-08 permitted.

| ID | Severity | Location | Finding (short) | Disposition in r3 |
|---|---|---|---|---|
| BS-C2-01 | blocker | A-06, R-10, AC-13 (c) | A-06 changes RAT-12 (2), a ratified (accepted) decision ("after each commit the node waits … before it reads frames again"); the mandate delegates only decisions that change no accepted decision. | Fixed: the pause is not changed; R-10 removed; A-06 rewritten (no change, alternatives recorded); AC-13 with `BlockInterval` = 0 (RAT-12 "0 in tests"); RISK-35 (new) and a carried check to demo, where a needed change of RAT-12 parks for the owner. |
| BS-C2-02 | major | AC-14 (d) | Injected h+1 messages from honest validators 0 and 1 put 3 of 4 validators out of the fault model and can make a round skip and a stall or Evidence against honest validators. | Fixed: nil votes of validator 3 only (fewer than f+1, no round skip). |
| BS-C2-03 | major | R-10 (b) | The hold bound had no AC and no mutant; frames taken from the transport leave its budget. | Removed with R-10 (BS-C2-01). |
| BS-C2-04 | minor | AC-03 (e) | Message kind of validator 1 not given; 3 timeouts cannot end the attempt while a 1 s `SyncDelay` runs. | Fixed: round-0 precommit; the attempt ends by three `found` = 0 answers. |
| BS-C2-05 | minor | R-02 (b) | "keeps its time" is a reading without alternatives. | Fixed: A-03 (6). |
| BS-C2-06 | minor | AC-03 (c) | Commit path step 5 had no test that can fail. | Fixed: AC-03 (c) new h+1 message schedules a new `SyncDelay`; mutant S18. |
| BS-C2-07 | minor | C-02 | Transport comments `transport.go:16`, `:193-194` become false. | Fixed: permitted in C-02. |
| BS-C2-08 | minor | C-04 | WS-R1-07 check of `TestStartBarrier`; `SyncDiscards`; the decode preference breaks `TestAC05`. | Fixed: the check is kept; `SyncDiscards` stays; preference removed. |
| BS-C2-09 | minor | A-05 | The reason "frames are lost" is wrong (per-peer send queue). | Fixed. |
| BS-C2-10 | minor | A-04, R-06 | When the filter is checked; R-06 narrower than TT-R2-03. | Fixed: R-06 at the time the runtime gives the frame, also frames read before the redial. |
| BS-C2-11 | minor | A-08 | Digest records of a sim `Reply` and of the source record. | Fixed. |
| BS-C2-12 | minor | AC-14 | Time limit value; injection time of (i). | Fixed: 10 s, up to 30 s; (i) after nodes 0 and 1 commit height 2 and before the first `SyncDelay` fires. |
| BS-C2-13 | minor | AC-04 (vi) | The decoder refuses `BlockResponse{1}` with a block of height 2. | Fixed: x = 2. |
| BS-C2-14 | note | R-10 (b) | A request timeout can fire during a pause before the response is read. | Recorded in A-03 as a liveness limit. |
| BS-C2-15 | note | AC-14 (e) | Overlap with the T-09 carried check to byzantine-nodes; acceptable (ADR-0007 lists it for block-sync). | No change. |

### Round 3 — goal r3 (draft)
Reviewer: a new `proven:reviewer` (Opus), factory issue session 2026-12-12, read-only tools (no Git, no test runs; baseline line references matched the working tree at fad2015).
Verdict: FAIL (0 blocker, 1 major, 7 minor, 5 notes). Holds: r3 does not change RAT-12; no hidden behavior change of C1–C4, C10; all five carried checks taken; peer orders correct; each mutant killable; RISK-35 with a carried check to demo is a legitimate handling (monitor, not acceptance), and its register and plan rows must exist before `ready`.

| ID | Severity | Location | Finding (short) | Disposition in r4 |
|---|---|---|---|---|
| BS-C3-01 | major | C-04 (b), AC-15 | "Each run of the file still passes" is false: the base golden file has 13 rows with `liveness` (configs `loss`, `allfaults-nocrash`); as an obligation it adds a liveness requirement that belongs to invariants. | Fixed: oracle "each row keeps its base result or changes from `liveness` to pass; no new failure"; the test comment (`ws_test.go:47-48`) permits the new file. The reviewer's remedy "equal block hashes at heights both runs committed" is not taken: the sync frames change the seeded delays, so the commit signatures in later blocks, and so the block hashes, can differ from the base without any fault. |
| BS-C3-02 | minor | R-12 (g) | Not qualified with `BlockInterval` = 0. | Fixed. |
| BS-C3-03 | minor | R-03 | "a late response … moves" contradicts R-04 / A-03 (3). | Fixed. |
| BS-C3-04 | minor | AC-14 (d) | Injection time not given. | Fixed. |
| BS-C3-05 | minor | AC-14 (e) | An attempt cut off at the end of the run. | Fixed: injection times; a running attempt at the end counts as a failure. |
| BS-C3-06 | minor | AC-11 (b) | The 400 ms bound needs R's outbound connections up. | Fixed. |
| BS-C3-07 | minor | AC-12 (a) | The status cannot show the start at height 0. | Fixed. |
| BS-C3-08 | minor | A-01 | Missing alternative "timeout > BlockInterval". | Fixed (alternative recorded, not selected). |
| BS-C3-09 | note | R-01 | The `Load` error reading has no A-row. | Fixed: A-03 (7). |
| BS-C3-10 | note | A-09 | S18 reused with another meaning. | Fixed: S23. |
| BS-C3-11 | note | A-05 | The move of the barrier decision depends on RAT-111 (pending); removal is an option RAT-10 permits. | No change. |
| BS-C3-12 | note | §Risks | RISK-35 row and the demo carried-check row must exist before `ready`. | Written with the registers of this session. |
| BS-C3-13 | note | AC-13 | Achievable by analysis, not verified. | §Verification records H0, catch-up time and log size. |

### Round 4 — goal r4 (draft)
Reviewer: a new `proven:reviewer` (Opus), factory issue session 2026-12-12, read-only tools (no Git, no test or mutant runs; BS-C4-01 and BS-C4-06 are unverified risks).
Verdict: PASS (0 blocker, 0 major, 5 minor, 4 notes). All ten r4 changes hold; each R and AC traces; no hidden behavior change of C1–C4, C10; RAT-12 not changed; A-05 permitted (RAT-10, RAT-111); all five carried checks taken; the three new plan rows match A-06 and A-09; RISK-35 is monitor, not acceptance; peer orders, buffer order and mutants S1–S15, S17, S19–S23 killable.

| ID | Severity | Location | Finding (short) | Disposition in r5 |
|---|---|---|---|---|
| BS-C4-01 | minor | C-04, AC-15 | The retransmission-off runs expect `liveness` (`retransmit_test.go:51-53`); sync can make them pass. | Fixed: C-04 (d) (sync also off in that run through a sim test option); AC-15 runs them. |
| BS-C4-02 | minor | AC-14 refs | Case (g) needs R-04, T-12, DRV-01; letter collision with R-12 (g). | Fixed. |
| BS-C4-03 | minor | §Security | Two bullets merged. | Fixed. |
| BS-C4-04 | minor | AC-03 (c) | How the sync commit case starts. | Fixed. |
| BS-C4-05 | minor | AC-15 | The golden row rule only in C-04. | Fixed: in the AC-15 result. |
| BS-C4-06 | note | C-04 (b) | One RNG stream: a pass row can become `liveness` only from a moved schedule. | Fixed: the evidence diagnoses each pass → `liveness` row before a fix or `blocked`; the rule stays strict. |
| BS-C4-07 | note | §Assumptions | RAT-118..RAT-127 not yet in `ratification.md`. | Written in this session before `ready`. |
| BS-C4-08 | note | AC-04 (v) | R2-02 is covered only in a node test; acceptable (skeleton row "in `go test`"). | No change. |
| BS-C4-09 | note | AC-14 (d) | Retransmitted h+1 messages restart `SyncDelay` anyway; AC-03 (d) and S10 cover the restart rule. | No change. |

Result: contract `ready` at r5 under the issue rule (input contract §5.4 item 6).

## Code review

### Round 1 — candidate 9ecfdaf (delivery session 1)
Two new `proven:reviewer` agents (Opus) in parallel, with no author rationale: a general review (IDs `BS-R1-`) and a security review for TB-1, TB-2 (IDs `BS-S1-`). Package: `review-evidence/round1/`. Long checks: the full regression run passed on the same code before the review (factory rule).
- General review: PASS, 0 blocker, 0 major, 5 minor, 2 notes.
- Security review: CHANGES_REQUIRED, 0 blocker, 1 major, 4 minor, 3 notes. No path commits a block that the honest validators did not decide (T-12 check order safe).
- Consolidated verdict: CHANGES_REQUIRED (1 major).

| ID | Severity | Ref | Finding | Disposition |
|---|---|---|---|---|
| BS-S1-01 | major | T-29, R-04 | The guard "a frame that the decoder refuses is an invalid response only from the current peer" (`sync.go:220-225`) has no test: no test sends a malformed `BlockResponse` from `Unknown` or another peer during an attempt; a mutant that drops the `from` check survives by reading. An impostor could end each attempt with n − 1 malformed frames. | Accepted: node test + mutant S24 paired with it. |
| BS-S1-02 | minor | R-06, A-04 | No test calls the transport `CurrentConn` after a redial; a mutant that keeps the first connection current survives by reading. | Accepted: real TCP redial test (with BS-R1-03). |
| BS-S1-03 | minor | §Security memory, AC-17 | The reply bound is (L + n − 1) × (4 + 1) × MaxFrameSize: a writer holds one dequeued frame for up to 5 s while the queue fills again. The goal text "× 4" is wrong. | Accepted: comment corrected; goal r6 corrects the fact (no requirement change; ratification row). |
| BS-S1-04 | minor | T-32, NG-06 | Each `BlockRequest{top}` from any Hello process costs a block load and encode on the node loop before `Reply` drops it on a full queue; the CPU and I/O cost is not recorded. | Accepted as a record: threat model r12 T-32 residual and RISK-34 history (NG-06; no code change; owner sees it in the ratification batch). |
| BS-S1-05 | minor | T-13, A-07 | A replayed far-future vote starts attempts with no delay at any rate; each writes about n + 1 log lines; volume not bounded. | Accepted as a record: threat model r12 T-13 residual and RISK-34 history (NG-06). |
| BS-S1-06 | note | R-01, A-03 (7) | A `BlockRequest` for a damaged height stops the node (literal C2). | Recorded in the RAT-120 row for the owner. |
| BS-S1-07 | note | T-12 | No AC-04 case with another chain ID (blocked twice by `VerifyCommit` and `CheckBlock`). | No change (coverage note). |
| BS-S1-08 | note | evidence | REG.test-race used the Go test cache; AC-15/AC-17 raw outputs missing. | With BS-R1-05. |
| BS-R1-01 | minor | C-02 | `transport.go:495-501`: `markUp` and the `up` decrement moved relative to `open`; not a view or a comment. | Accepted: restore the old order, or keep only the part that the view needs, with a recorded reason. |
| BS-R1-02 | minor | AC-11 (d) | The test waits 30 s, the AC says 2 s. | Accepted: 2 s limit. |
| BS-R1-03 | minor | AC-10 (a), A-04 | The "frame of the new connection is never dropped" guarantee rests on `cur` being set before the reader starts; no test fails if it moves. | Accepted: transport test that `CurrentConn(p)` equals the `Conn` of the first frame read on a new outbound connection; mutant S25. |
| BS-R1-04 | minor | AC-14 (h) | "Decide first" does not show that the sync answer of height 2 reached node 3. | Accepted: assert the `sync_rejected` line with `height` 2. |
| BS-R1-05 | minor | AC-15, AC-17 | No raw output of the contracts.md diff and of the base code equality f28541a = 4395f43. | Accepted: recorded runs. |
| BS-R1-06 | note | R-02 | `startDelay` uses cached `n.height+1`; correct now but fragile. | Accepted: use `Height()+1`. |
| BS-R1-07 | note | AC-02 (d) | The height-1 vote arrives before any answer, not between requests. | Accepted: deliver it after the first `found` = 0 answer. |

Repairs: code 2a36dd5 (all accepted findings), then 42d4bdc (AC-13 (b) flaky test: test sink, see `state.md`).

### Round 2 — candidate 051b84a (code 42d4bdc; last review)
One new `proven:reviewer` (Opus): the repairs (`review-evidence/round2/diff-repairs.patch`) and a final pass over the full candidate. Long checks: all nine regression steps passed on code 42d4bdc before the review (factory rule).
Verdict: PASS, 0 blocker, 0 major, 3 minor, 2 notes. All round 1 findings closed (BS-R1-03 closed for S25a; the S25b weak kill stays recorded). No regression from the repairs; no new blocker or major in the full candidate. Recorded with `proven-check set --review PASS --blocker 0 --major 0 --round 2`.

| ID | Severity | Ref | Finding | Disposition |
|---|---|---|---|---|
| BS-R2-01 | minor | AC-13 (b), R-12 (g) | The test sink adds a setup step that the goal does not state; the AC as written is timing-dependent because of the tcp-transport send queue. | Fixed in the goal: r7 states the setup (RAT-130, revision without material change, for the owner); RISK-36. |
| BS-R2-02 | minor | AC-13 (a) | The same backlog race exists; the test passes by timing (40 of 40 runs). | Recorded as RISK-36 (monitor; the test sink is the response if it fails once). Not reproduced. |
| BS-R2-03 | minor | goal §Verification, AC-16 | AC-13 numbers and the mutants S1–S23 were from 9ecfdaf, before the last code changes. | Accepted: `CAND-ac13-measure` and a mutant rerun (S10, S13, S15, S22, S23, S25a) on 42d4bdc; results in `state.md` and `evidence/mutants.md`. |
| BS-R2-04 | note | BS-R1-03 | The S25b test kill is weak (1 of 10); the code is correct by reading. | Accepted as recorded (weak kill); no change. |
| BS-R2-05 | note | R-02 | `startDelay` checks `n.err` before `Height()`; `startAttempt` logs the cached height. | No change: no effect (`onSyncDelay` checks `n.err`; the cached value equals `Height()` at each call site). |
