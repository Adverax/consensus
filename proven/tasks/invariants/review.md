# Reviews: invariants

## Contract review (issue rule, input contract section 5.4 item 5)

### Round 1 — goal r1 (draft)
Reviewer: new `proven:reviewer` (Opus), factory issue session 2026-12-12, read-only tools (it did not run Git or tests; it checked the baseline line numbers in the working tree).
Scope: trace check of each R and AC against the cited clause; each assumption against item 4; scope against item 3; the carried check of `proven/plan.md` (block-sync → invariants, RAT-126); the A-05 liveness bound against the code; consistency of R, AC, A and mutants.
Verdict: FAIL (0 blocker, 7 major, 7 minor, 1 note). Each R and AC cites an approved clause; no owner-reserved item; the numeric bound is inside the profile delegation (not a threshold deviation); R-05 and R-07 stay inside DRV-23 and the F-12 dependency.

| ID | Severity | Location | Finding (short) | Disposition in r2 |
|---|---|---|---|---|
| IN-C-01 | major | AC-03 (vii), (viii); AC-04 (b)–(f); A-01 | A changed header changes the block hash, so Agreement (first in A-01) or the PrevHash link of the next block fails before the named oracle; "only Validity is broken" was false. | Fixed: synthetic chain with a changed last block that is the same for each honest node, with a new certificate (AC common setup). |
| IN-C-02 | major | AC-03 (vii); M4; C10 R2-12 | No case tests `VerifyCommit` of the LastCommit with a correct PrevHash; M4 survived. | Fixed: AC-03 (vii) LastCommit with 2f entries and matching LastCommitHash; M4 paired with it; the PrevHash link case is (viii). |
| IN-C-03 | major | M15; AC-06 (b) | With retransmission off the run fails by the target rule, so the open-gap mutant survives. | Fixed: AC-06 (j) input seam with an open gap and all nodes at the target; M15 paired with it. |
| IN-C-04 | major | AC-05 (b); M11 | At R = 0 only ValidRound −1 is valid (C3), and validator 2 is not the proposer of (2, 0). | Fixed: (H = 2, R = 1), validator 2 the proposer, ValidRound −1 and 0, both injected. |
| IN-C-05 | major | R-06 (a); R-07; C-03; AC-06 (h), (i); DRV-23 | R-06 (a) for each validator contradicts R-07; a silent node always forces `liveness`, so the R2-03 stall is never judged by the bound; AC-06 (h) not falsifiable. | Fixed: R-06 (a) and the stop rule for honest validators (zero value = today); AC-06 (h) expected results; AC-06 (i) R2-03 stall with node 3 not honest. |
| IN-C-06 | major | A-05 (8); A-08; AC-06 (a); RISK-13 | With K > 1 the bound (≈ 58 s) exceeds the run window (10 s), so it cannot fail, but it was reported as "checked". | Fixed: status `checked` only when end − T0 > B0 and ≥ 3 commits after T0; else `short`; `not applicable` for loss after T0; mass-runner carried check for `checked` seeds. |
| IN-C-07 | major | A-05 (5), (7) | The derivation leaves out "large enough timeouts", the new `SyncDelay` of a second attempt, and one more round after a missed decision. | Fixed: r_D (t(r) ≥ 2D), two attempts in Y, rounds up to r_D + f + 1 in B0 and B1; no bound with loss after T0 (the K form gives ≈ 400 s, recorded as a rejected alternative); B1 = 33.32 s. |
| IN-C-08 | minor | R-10; AC-06 (b) | The `retransmit_test.go` configurations lose messages before GST or heal a partition; they are not "loss after GST". | Fixed: text corrected; a PostLoss 0.1 configuration added. |
| IN-C-09 | minor | M13, M14 | M13 does not die in AC-06 (c); M14 needs an explicit R0 ≥ 1 assertion. | Fixed: M13 → AC-06 (f) with a T0 assertion; AC-06 (e) asserts R0 ≥ 1. |
| IN-C-10 | minor | A-05 (6) | A proposer schedules no propose timeout, so ScheduleTimeout alone can miss its round. | Fixed: R0 also from SendProposal and SendVote records (A-03, A-05 (5)). |
| IN-C-11 | minor | §Risks; A-01..A-08 | RISK-37 and the ratification rows are not in the registers. | Fixed: RISK-37 in `proven/risks.md` (this session); ratification rows written before `ready`. |
| IN-C-12 | minor | C-02 | `types.VerifyCommit` does not exist; it is `chain.VerifyCommit` (`internal/chain/chain.go:21`). | Fixed. |
| IN-C-13 | minor | AC common setup | "A seam changes what the oracle sees, not the run" conflicts with `inject` and `filter`. | Fixed: input seams and run seams. |
| IN-C-14 | minor | A-05 (8); A-01 | Self-contradictory "not checked, a gap still fails"; mid-run `usage` and the end-check store read error not ordered. | Fixed: A-05 (8) status wording; A-01 rules for both. |
| IN-C-15 | note | R-05 | No false-failure path for honest equivocation found (sign guard, one proposal per round); R-05 is supported by DRV-23, S-06, S-F6, F-09. | No change. |

### Round 2 — goal r2 (draft)
Reviewer: new `proven:reviewer` (Opus), factory issue session 2026-12-12, read-only tools (it did not run Git or tests; all cited line numbers match the working tree; the golden file has 50 rows with result "").
Scope: full trace check of r2 (not only the round 1 dispositions); the A-05 arithmetic and soundness; set-up of each AC with the existing seams; existing tests against the bound; R, C, AC, A and mutants M1–M19.
Verdict: PASS (0 blocker, 0 major, 9 minor, 5 notes). A-05 arithmetic verified (D = 0.52 s, r_D = 1, Y = 5.56 s, B1 = 33.32 s, B0 = 33.32 + 6·R0 s); no existing test or golden row can exceed the bound (lockprops and partition rows are `short`, loss and allfaults rows `not applicable (loss)`, happy rows end in about 0.5 s); A-05 (2) is a valid delegated threshold choice (NFR-02 has no number; R-06 (a) still checks progress under loss); the R-07 stop-rule change is inside scope (zero value = today). Round 1: IN-C-01..IN-C-07, IN-C-09, IN-C-10, IN-C-12..IN-C-14 fixed; IN-C-08 and IN-C-11 partly fixed (see IN-C2-01; ratification rows written with `ready`).

| ID | Severity | Location | Finding (short) | Disposition in r3 |
|---|---|---|---|---|
| IN-C2-01 | minor | AC-06 (b) third configuration | "PostLoss 0.1, retransmission off: `liveness` on 10 seeds" is not verified; sync can recover a one-node stall. | Fixed: the delivery calibrates PreLoss, GST and the target so that each seed fails with retransmission off and passes with it on, at the base and the candidate (A-07). |
| IN-C2-02 | minor | R-06; A-05 (2); RISK-13 | The bound skips the DRV-23 lossy fault model; closing RISK-13 with that gap is a risk acceptance (owner). | Fixed: R-06 states the coverage; §Risks: closing RISK-13 needs mass-runner `checked` evidence or the owner. |
| IN-C2-03 | minor | C-02, C-05 | A new subpackage is refused by `internal/archtest` (`arch_test.go:112-115`). | Fixed: no new package. |
| IN-C2-04 | minor | A-05 (5) | "Height at T0" is ambiguous (committed vs consensus height). | Fixed: consensus height (committed + 1). |
| IN-C2-05 | minor | M5, AC-03 (xi) | The end check also finds the bad sync commit, so M5 survives. | Fixed: the final store holds a correct commit. |
| IN-C2-06 | minor | M8, A-04 | The transaction rules are inside `Execute`; M8 had no defined form. | Fixed: M8 = an ignored `Execute`/`Apply` error. |
| IN-C2-07 | minor | AC-06 (e), M14 | A 2 + 2 partition before GST stays in round 0; R0 ≥ 1 is not certain. | Fixed: pre-GST delays longer than the timeouts or a calibrated partition; the delivery calibrates until R0 ≥ 1. |
| IN-C2-08 | minor | R-10, PC-14 | No property-based test. | Fixed: AC-03 (xiv) `testing/quick` property. |
| IN-C2-09 | minor | §Verification, C-04 | Tests that accept `liveness` can hide a false bound failure. | Fixed: the evidence lists the failed part for each such run. |
| IN-C2-10 | minor | RISK-13, A-05 | The long bound does not find a defect that adds less than B1 per height. | Fixed: recorded in RISK-13 (§Risks) and RISK-37. |
| IN-C2-11 | note | A-06 | Carried checks inside the mutant assumption. | Fixed: own row A-09 (RAT-139). |
| IN-C2-12 | note | R-01, A-01 | The workload-error exemption was only in A-01. | Fixed: in R-01. |
| IN-C2-13 | note | R-03, R-04 | C10 `b.Height = H` missing; the header domain is not observable on a decoded block. | Fixed: R-03 (0); domain checked by the decoder. |
| IN-C2-14 | note | AC-02 (e), R-07 | Expected result "no agreement" only; `node-alive` of a non-honest node not stated. | Fixed: AC-02 (e) pass; `node-alive` for each node as today. |
| IN-C2-15 | note | A-05, AC-06 | Long sentences. | Partly: A-05 is in numbered items; no other change. |

Result: r3 = r2 plus these minor remedies and notes only; status `ready` under the mandate (input contract 5.4 item 6).

## Code review

### Round 1 — candidate 8ba631f (code 2687226)
Reviewer: new `proven:reviewer` (Opus), delivery session 1, 2026-12-12, read-only tools; package `review-evidence/round1/` (240a45d). The coordinator confirmed after the review: `git diff 2687226 HEAD -- . ':!proven'` is empty.
Scope: goal r3; C3, C7, C8, C10 (contracts r20); ADR-0002, ADR-0003, ADR-0007; T-01, T-09; the full code diff; `sim.go` in full; the changed existing tests; the evidence logs and notes.
Verdict: INSUFFICIENT_EVIDENCE (0 blocker, 1 major, 6 minor, 5 notes). No code defect at major or blocker level. C-01..C-05, A-01, A-05 (numbers), R-07 agree. Minimality: close to minimal.

| ID | Severity | Location | Finding (short) | Disposition |
|---|---|---|---|---|
| INV-R1-01 | major | `evidence-notes/mutants.md` | AC-12 mutant run on ca7ea65, before the repair 2687226 that changed `oracle.go` and `sim.go`; no raw log, no record. | Accepted. Repair: mutant run on the new candidate with a patch and a recorded log for each mutant. |
| INV-R1-02 | minor | `oracle_run_test.go` AC-06 (i) | Status and largest gap not in a recorded log; the setup (time limit 30 s < B0) checks only R-06 (a). | Accepted: recorded run; the note states that only (a) applies. |
| INV-R1-03 | minor | AC-06 (e) | R0 and B0 of the candidate test not recorded. | Accepted: recorded run. |
| INV-R1-04 | minor | `ac-evidence.md` AC-11 | Note says +23.7 s; recorded runs give +74.1 s (limit 90 s). | Accepted: base and candidate timed runs one after the other; note corrected. |
| INV-R1-05 | minor | `faults_test.go:434` | Restart run of TestAC07_CrashRestart accepts `liveness` without the attribution log. | Accepted: add the log line. |
| INV-R1-06 | minor | `oracle_test.go` AC-02, AC-03 (v), (viii) | Changed certificates are round-0 precommits that also set `equivocation`; the tests check only the first name. | Accepted: sign the changed certificates in another round and assert the other slots are empty. |
| INV-R1-07 | minor | AC-06 (b) | Base calibration of the third configuration not recorded. | Accepted: recorded base run. |
| INV-R1-08 | note | `oracle.go:33-40` | P, S, Q copy node defaults; no check that they stay equal. | Accepted: smallest tie (test or config). |
| INV-R1-09 | note | `sim.go:438` | Duplicate rule cannot decide for n = 4. | Kept as defensive input check (A-02 names it); no change. |
| INV-R1-10 | note | `oracle.go:457-462` | T0 includes crash/restart times after the end of the run. | Accepted: use only times ≤ end. |
| INV-R1-11 | note | AC-09 (b) | Assertion `n.Integrity < n.Commits` cannot fail. | Accepted: count sync commits in the Integrity check and assert it. |
| INV-R1-12 | note | REG.test-race | Regression step used the Go test cache. | No change: CAND-test-race ran without the cache on the same code; the next regression run uses the same table command. |

### Round 2 — candidate 1af7cf3 (code a848662)
Reviewer: new `proven:reviewer` (Opus), delivery session 1, 2026-12-12, read-only tools; package `review-evidence/round2/` (1fcb404; `diff-code.patch` base→candidate, `diff-repair.patch` 2687226→a848662). The coordinator confirmed: `git diff a848662 HEAD -- . ':!proven'` is empty before and after the review.
Scope: the whole integrated candidate against goal r3, C3/C7/C8/C10, ADR-0002/0003/0007, T-01/T-09; each round 1 finding; each mutant patch and log; every gate item and regression step. The long checks (full regression, all nine steps) ended with exit 0 on the candidate before the review (factory mode).
Verdict: PASS (0 blocker, 0 major, 2 minor, 3 notes). No code defect. Minimality: close to minimal (`goldenCfgs()` is a one-line alias). Round 1: INV-R1-01..08, -10, -11, -12 closed; INV-R1-09 kept (agreed).

| ID | Severity | Location | Finding (short) | Disposition |
|---|---|---|---|---|
| INV-R2-01 | minor | `internal/sim/ws_test.go:234` (existing test, not changed) | `TestWS_AC09_NoEquivocationAcrossRestarts` accepts the new names `integrity`, `validity`, `equivocation`; no `logLiveness` call; the note claimed that each such test has one. | Open (low risk; recorded). The test keeps its base assertion (C-04 holds); its own conflict check on sent frames still covers equivocation; its runs have PostLoss 0.05, so no bound failure can hide. The note is corrected. Carried to byzantine-nodes, which changes the sim tests: make the test refuse each failure except `liveness`, with a `logLiveness` call (plan §Carried checks). |
| INV-R2-02 | minor | `ac-evidence.md` AC-11 | The AC-11 note did not cite the recorded pair. | Fixed in the note (base 189.7 s, candidate 203.2 s, +13.6 s; all recorded runs listed). |
| INV-R2-03 | note | `ac-evidence.md` | Old commit names; base calibration commit; the R0 = 0 seed. | Fixed in the note. |
| INV-R2-04 | note | `oracle.go:464-468` | No test of a restart after the end of the run. | Open (note); carried to byzantine-nodes with INV-R2-01. |
| INV-R2-05 | note | `sim.go:403-406` | The sim owns P, S, Q; a later change of the node defaults is not detected. | Open (note): design choice; the bound and the sim nodes use the same values. RISK-37 monitor covers a bound error. |
