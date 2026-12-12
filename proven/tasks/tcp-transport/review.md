# Review: tcp-transport

## Contract review (issue rule, input contract section 5.4 item 5)

### Round 1 — goal r1 (2026-12-12)
Reviewer: new `proven:reviewer` (Opus), independent, read-only. Scope: trace of each R and AC to the cited clause (quote checks); A-01..A-08 against section 5.4 item 4; scope against item 3; falsifiability and flakiness against the code at `main` 533f71a; A-01 size arithmetic; mutant pairings.
Verdict: PASS (0 blocker, 0 major; 9 minor, 5 notes). The reviewer could not run Git; the coordinator checked `git diff --stat 9983be4 533f71a -- . ':!proven'` (empty).

| ID | Severity | Finding (short) | Disposition in r2 |
|---|---|---|---|
| TT-C-01 | minor | AC-03 timing: A's write deadline (5 s) against a 3 s window that starts late; a pause under `go test -race ./...` can break A's connection. | Fixed: the window starts at the first send, stops 1 s after the bound is reached and not later than 2 s; a no-reconnect check makes a timing failure visible. |
| TT-C-02 | minor | AC-02 (b) can dial before T handled the close. | Fixed: wait until the slot count view shows 5. |
| TT-C-03 | minor | AC-02 (c) slots of (a)/(b) still held; "1 s (until the Hello timeout)" contradicts 5 s. | Fixed: (c) on a new transport T′; "at least 1 s". |
| TT-C-04 | minor | AC-01 (d) needs a valid type byte, else `ErrFrameType`. | Fixed. |
| TT-C-05 | minor | A-05 differs from RAT-10 (owner ratified) and from the readiness sketch. | Fixed: A-05 and RAT-111 state that they replace the last sentence of RAT-10; RISK-17 history updated. |
| TT-C-06 | minor | R-04 (f) had no source and conflicts with R-03 at the close. | Fixed: moved into A-04 with alternatives; frames read before the close are still delivered. |
| TT-C-07 | minor | RISK-34 rated too low: a Byzantine validator can fill the slots of all honest nodes; reservation before allocation not considered. | Fixed: RISK-34 likelihood medium, impact high (decide-by point the release gate, not this task); A-03 reserves before the allocation; A-02 gives the new alternative. |
| TT-C-08 | minor | A-06 carried checks need TCP `Reply`, but block-sync does not depend on tcp-transport. | Fixed: plan dependency block-sync → tcp-transport (A-06, RAT-112). |
| TT-C-09 | minor | Memory bound too low (copy in `read`); a waiting reader keeps its slot after the peer closes. | Fixed: bound 2 × B; R-02 states the slot rule. |
| TT-C-10 | note | A-01 header 218 bytes, exact sizes. | Fixed: exact numbers. |
| TT-C-11 | note | Log rate counter not named. | Fixed: separate inbound-limit counter (R-02, mutant T12). |
| TT-C-12 | note | Requirements without a mutant. | Partly: mutants T11, T12 added; the other gaps recorded in A-07. |
| TT-C-13 | note | RAT-107..RAT-114 not yet in `ratification.md`. | Fixed: rows added. |
| TT-C-14 | note | R-02, R-03 correctly framed as assumptions. | No change. |

Result: r2 = r1 plus these minor remedies and notes only; `ready` under the mandate (goal §Approval).

## Code review

### Round 1 — candidate 6ef2295 (2026-12-12)
Two new `proven:reviewer` (Opus) agents, independent, read-only, in parallel: general (contract conformance, concurrency, test oracles, mutants, minimality) and security (TB-1, T-08, T-23, T-29). Inputs: goal r2, contracts r20, ADR-0002, ADR-0003, threat model r10, `review-evidence/` (diffs, manifest), `evidence.json` and logs; the full regression run (9 steps) passed on the same code before the review (factory mode).
Verdicts: general CHANGES_REQUIRED (1 major, 3 minor, 4 notes); security CHANGES_REQUIRED (1 major, 2 minor, 2 notes). Combined: CHANGES_REQUIRED, 0 blocker, 2 major.

| ID | Severity | Finding (short) | Disposition |
|---|---|---|---|
| TT-R1-01 | major | A frame that the reader read in full is released and not delivered when the connection `done` channel closes (reply write failure, outbound session end) — breaks R-04 (f) and R-03 "delivered once". | Accepted. Remedy: the reader waits only for the inbox or the transport stop after the full read; regression test. |
| TT-S1-01 | major | No deadline on the frame body read after the reservation: 16 connections that send a 2 MiB header and no body hold the whole 32 MiB budget for all time; for n ≥ 9 all reception stops; RISK-34 does not describe it. | Accepted. Remedy: body read deadline = write timeout (5 s); on timeout release and close (RAT-115); test with `ceil(B / MaxFrameSize)` partial frames, then an honest frame; RISK-34 history. |
| TT-R1-03 | minor | Same mechanism as TT-S1-01 (general reviewer). | Closed with TT-S1-01. |
| TT-S1-02 | minor | A reader that waits for budget does not see the peer close; the slot stays while the budget is full. | Bounded by the TT-S1-01 remedy (each reservation ends within 5 s, so the budget frees). R-02 text "until it gets the budget, its connection fails, or the transport stops": the reader sees the failure when it gets the budget. Recorded interpretation (also TT-R1-05). |
| TT-R1-05 | note | Same as TT-S1-02. | Recorded interpretation. |
| TT-S1-03 | minor | The TCP read path has its own length check; mutant T10 changed only `types.ReadFrameMax`; no test protects "check, reserve, allocate" on TCP. | Accepted: transport test with header 2^32−1 and an allocation bound; two more mutants (T10a allocate before the check, T10b allocate before the reservation). |
| TT-R1-02 | minor | Same as TT-S1-03 (general reviewer). | Closed with TT-S1-03. |
| TT-R1-04 | minor | AC-04 (d): the impostor is not checked again after `Reply` with an unknown `ConnID`. | Accepted: check again before the close. |
| TT-R1-06 | note | The r20 section has one more sentence (the largest frame length) than the A-01 text. | No change: the sentence is the A-01 arithmetic of goal r2, with no normative effect; recorded. |
| TT-R1-07 | note | Package comment: "never dropped" (false before TT-R1-01) and "no retransmission" (stale). | Accepted: correct the comment. |
| TT-R1-08 | note | T4 killed by a 4-byte margin (other checks also kill it); AC-04 (e) 50 ms limit can be flaky under load; mutant runs and base timing not in `evidence.json`; baseline at b741925 (same code as 8621673); AC-09 diff stat not stored. | Recorded. The mutant summary and logs stay in `evidence/`; the coordinator stores the diff stat in the state. |
| TT-S1-04 | note | Reply memory bound is (L + n − 1) × 4 × MaxFrameSize, not L × 4 × MaxFrameSize (outbound connections have reply queues too). | Recorded; carried to block-sync (the first `Reply` user) to correct the bound text. |
| TT-S1-05 | note | Pre-existing: an `Accept` error (for example EMFILE) stops the accept loop for all time. | Recorded as a pre-existing finding outside the scope; backlog note in the state. |

### Round 2 — candidate f28541a, full diff 9983be4..f28541a (2026-12-12, delivery session 3)
Two new `proven:reviewer` (Opus) agents, independent, read-only, in parallel: general and security (TB-1). Inputs: goal r2, contracts r20, ADR-0002, ADR-0003, ADR-0007, threat model r10, `review-evidence/session3/` (identity, full diff, changed paths, contract line ranges, evidence summary, AC-to-test map), `evidence.json` and logs, mutant records. No author rationale. Round 1 IDs given for a check again after the own pass. The full regression run (9 steps) had exit 0 on the same code before the review (factory mode).
Verdicts: general PASS (0 blocker, 0 major, 2 minor, 5 notes); security PASS (0 blocker, 0 major, 1 minor, 4 notes). Combined: PASS, 0 blocker, 0 major. Minimality: both reviewers found no added code without a requirement.
Identity after the review (coordinator): `git diff --stat f28541a <c> -- . ':!proven'` empty for 2e9d0e9, e4ae8a4 and HEAD; status clean.

| ID | Severity | Finding (short) | Disposition |
|---|---|---|---|
| TT-R2-01 | minor | `review-evidence/session3/identity.md` said the code of 6ef2295 = f28541a; false. | Fixed: the coordinator ran the diffs; 6ef2295 differs (round 1 candidate); the evidence commits 2e9d0e9, e4ae8a4 and HEAD equal f28541a. `identity.md` corrected. |
| TT-R2-02 | minor | `TestTT_S1_03` allocation bound 64 MiB: the `MaxFrameSize + 1` case cannot fail on allocation; only the 2^32−1 case checks it. | Recorded, no change: the 2^32−1 case carries the allocation check and kills T10a; the `+1` case checks the close (R-01, AC-01). A test change makes a new candidate for no new protection. Residual: the test name claims more than the `+1` case checks. |
| TT-S2-03 | note | Same as TT-R2-02. | As TT-R2-02. |
| TT-S2-01 | minor | The shared-budget and body-deadline residual (RAT-115) is not in RISK-34; T-08 mitigation text lists only the size check. | Fixed in the records: RISK-34 history line; threat model r11 T-08 mitigation and test text (RAT-116). |
| TT-R2-03 | note | An outbound session redials without a wait for its reader; during a runtime pause several old readers can wait with full frames; frames of an old connection can arrive after frames of the new one. | Recorded (memory bounded by B; fds closed; count bounded by the pause). Carried to block-sync: accept a response only on the current connection (C2 §Sync). |
| TT-S2-02 | note | Same mechanism as TT-R2-03 (goroutine bound not verified). | As TT-R2-03. |
| TT-R2-04 | note | `acquire` is not fair: a waiting 2 MiB frame can be starved by smaller frames. | Recorded in the RISK-34 history (liveness only, NG-06). |
| TT-R2-05 | note | `internal/runtime/runtime.go:20` comment says tcp-transport removes or keeps the barrier; A-05 moved this to block-sync. | Carried to block-sync with the barrier decision (A-05). |
| TT-R2-06 | note | `InboundRefused()`, `ReplyDropped()` exported without a production caller; `bodyReadTimeout` package variable for tests. | Accepted: the goal delegates the Go form; R-02 and R-04 name the counters; the cleanup order prevents a race. |
| TT-R2-07 | note | `CAND-test-race.log` is not verbose; `TestTT_*` names not visible. | Recorded: no `Skip` in the test files; package time 8.8 s against 1.7 s on the base; mutants killed by the named tests (`evidence/mutants/*.log`). |
| TT-S2-04 | note | TT-S1-04 bound correction "carried to block-sync" is not in the plan. | Fixed: plan carried row. |
| TT-S2-05 | note | Pre-existing: each Hello refusal writes an unthrottled log line. | Recorded as pre-existing, outside the scope (R-06); backlog note in the state. |

Round 1 check again: TT-R1-01, TT-R1-03, TT-R1-04, TT-R1-07, TT-S1-01, TT-S1-03 / TT-R1-02 resolved in f28541a (both reviewers, with tests and killed mutants T13, T14, T10a, T10b). TT-S1-02 / TT-R1-05 interpretation stands (correction: the wait is bounded by the runtime taking frames or by the body deadline). TT-R1-06, TT-R1-08 stand as recorded. TT-S1-04 now carried (TT-S2-04). TT-S1-05 stays in the backlog.
