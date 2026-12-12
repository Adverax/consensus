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
