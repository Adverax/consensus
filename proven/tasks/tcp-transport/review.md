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
