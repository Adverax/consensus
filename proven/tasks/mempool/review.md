# Review: mempool

## Contract review (input contract, section 5.4, item 5)

### Round 1 — goal r1 (draft), 2026-12-11
Reviewer: new `proven:reviewer` (Opus), read-only tools; candidate: working-tree `goal.md` r1 on `main` f431a9f.
Verdict: FAIL (3 major).

| ID | Severity | Finding (short) | Disposition (r2) |
|---|---|---|---|
| MP-CR-01 | major | AC-10 cited "generated fault schedules of the `-mode full` set", which do not exist (`-mode full` = happy, no faults; `cmd/sim/main.go:71`); with loss, partitions or crashes and no retransmission or block sync (RISK-21) the AC can fail for reasons outside the task. | Remedied: AC-10 makes exact lossless schedules from the seed (delay range, GST, Delta; no loss, partition or crash), with a base precondition and recorded replacements; the lossy workload carried to mass-runner (RAT-68); A-05 reason corrected. |
| MP-CR-02 | major | R-03 (`invalid_message` for an A-01-invalid transaction) breaks `internal/node/ingress_test.go:369–406` (the "abc" `Tx` frame is valid and must give no `invalid_message`), against C-02. | Remedied: R-03 discards an A-01-invalid transaction without `invalid_message`; C-02 names the test and keeps its assertions unchanged; the pool change is the use of `Tx` that message-validation R-02 and its non-goals left to this task; AC-04 (b) covers "abc". |
| MP-CR-03 | major | A committed duplicate returned `(hash, nil)` — a false "accepted" for a client (a=1, a=2, a=1 within 100 heights); outcome text claimed more than the behavior. | Remedied: `node.ErrAlreadyCommitted` (R-04, A-03, interface contract, AC-07 b, AC-12, mutant M14); outcome text states the restart and GST limits. |
| MP-CR-04 | minor | A-02 kept failed transactions (pool blocked forever); no rule when `Execute` of the empty list fails (current code proposes a zero StateHash). | Remedied: the error path drops the failed selection; fail-stop if the empty list fails; AC-06 (d), (e); mutants M15, M16. |
| MP-CR-05 | minor | Error names fixed in the interface but delegated in another section; package not given. | Remedied: package-qualified sentinels and the check order in the interface; removed from the delegated list. |
| MP-CR-06 | minor | A-05 adds a C8 digest record kind without a record. | Remedied: §Interface contracts names the C8 addition (only with the workload). |
| MP-CR-07 | minor | AC-09 frame cap, AC-13 timeout, AC-11 (a) one process and (b) method, AC-04 buffer and `SyncDiscards` not exact. | Remedied in each AC. |
| MP-CR-08 | minor | No AC for `SubmitTx` after a fail-stop or for a relayed duplicate when full; Security sentence false for AC-12 t1. | Remedied: AC-16; AC-03 (c); Security text. |
| MP-CR-09 | note | A-08 and the `SubmitTx` Go form are detail, not a change of the frozen C2; decide now. | Accepted: A-08 decided in the contract; the coupling note added to the delegated choices. |
| MP-CR-10 | note | RAT-59..RAT-68 and the carried-check row missing; A-06 reason; A-02 wording. | Remedied: A-06 and A-02 text; register rows written with the `ready` records. |

### Round 2 — goal r2 (draft), 2026-12-11
Reviewer: new `proven:reviewer` (Opus), read-only tools; candidate: working-tree `goal.md` r2 on `main` f431a9f.
Verdict: FAIL (2 major). Round 1 findings: MP-CR-01..09 verified; MP-CR-10 not verified (register rows not yet written).

| ID | Severity | Finding (short) | Disposition (r3) |
|---|---|---|---|
| MP-CR-11 | major | AC-10 workload at virtual times [GST, GST + 1 s] can come after the run ends (the sim stops at `TargetHeight`, `sim.go:297`; 10 heights take about 0.5–1.5 s); the precondition checks a different schedule; transactions not required distinct. | Remedied: A-05 and AC-10 with height triggers (after the validator commits h in 1..4), target height 14, `TimeLimit` 60 s, distinct transactions, the replacement rule on the workload run with the RISK-21 sign recorded (≤ 5); AC-11 (a) with processed submissions. |
| MP-CR-12 | major | AC-13 needs all four nodes; without the block-interval pause a node can fall behind (RISK-21; `runtime_test.go:432–443`). | Remedied: AC-13 runs with the 1 s pause, as consensus-core AC-16 (a). |
| MP-CR-13 | minor | A-03 user-visible residual (no nonce; `set a 1` again within 100 heights) not recorded; conflicts with the draft conventions. | Remedied: §Security residual, A-03 residual, carried check to client-api and readme (RAT-68). |
| MP-CR-14 | minor | Outcome "one time" too strong (window expiry; A-02 drop). | Remedied: outcome exceptions. |
| MP-CR-15 | minor | Frame baselines ambiguous (proposer at `Start`); AC-16 `Persist` trigger; "at the node height". | Remedied: AC-01 baseline (validator 1, frames counted from the action); AC-16 setup; text removed from AC-04. |
| MP-CR-16 | minor | No relayed over-limit cases; no copy check. | Remedied: AC-04 (b) cases; AC-01 copy check. |
| MP-CR-17 | minor | AC-06 (d), (e) results not exact. | Remedied: recorded `Execute` inputs, second `execute_failed`, r removed; no `Persist`/`Sign`, `Start` error. |
| MP-CR-18 | minor | AC-07, AC-08, AC-12, AC-14, AC-16 without a clause. | Remedied: clauses added. |
| MP-CR-19 | note | A-02 fail-stop fills a gap; alternative "skip the proposal" missing. | Remedied: alternative (needs a C1 change: `GetValue` has no "no value" result) and residual. |
| MP-CR-20 | note | Baseline source of the zero-StateHash path; R-08 circular source; register rows. | Remedied: baseline text, R-08 source; register rows with the `ready` records. |

### Round 3 — goal r3 (draft), 2026-12-11
Reviewer: new `proven:reviewer` (Opus), read-only tools; candidate: working-tree `goal.md` r3 on `main` f431a9f (untracked file; the coordinator records that this is the reviewed r3).
Verdict: PASS (0 blocker, 0 major; 3 minor, 2 notes). MP-CR-10..MP-CR-20 verified (RAT-59..RAT-68 in `ratification.md`; carried checks in `plan.md`). Feasibility of AC-10, AC-11 (a), AC-13, AC-16, AC-06 (e) and AC-01 confirmed by code reading (`sim.go:297–298`, `node.go:343–350`, `node.go:378–381`, `runtime_test.go:437–443`).

| ID | Severity | Finding (short) | Disposition (r4) |
|---|---|---|---|
| MP-CR-21 | minor | AC-06 (d): `Valid` of the own proposal also calls `Execute`, so "Execute got [p, q] then []" is not the full record. | Remedied: count only the `Execute` calls of `GetValue`. |
| MP-CR-22 | minor | AC-01: "exactly one frame" conflicts with the commit and the height-2 proposal; key holders not named. | Remedied: frame window from `SubmitTx` to the first delivered proposal; test-signed proposal and precommits of validators 0, 2, 3. |
| MP-CR-23 | minor | AC-12: no node index; validator 0 would propose at `Start`. | Remedied: validator 1; frames counted after `Start`. |
| MP-CR-24 | note | One event can commit more than one height (trigger "== h" can skip); chain range of "exactly one block" not given. | Remedied: A-05 trigger "`Height()` ≥ h"; AC-10 heights 1..14. |
| MP-CR-25 | note | "Commits one time" holds only with honest proposers (`Valid` does not check the window). | Remedied: outcome and §Security residual. |

Open risks named by the reviewer: RISK-21 (no base rate for the AC-10 schedules; more than 5 replacements fails AC-10 for a reason outside the task — the delivery records it as a blocker, not as a mempool defect, if the RISK-21 sign shows), RISK-23 (test time), A-02 residual.

## Code review (delivery)

### Round 1 — candidate 1641944 (tree daacd067d4), 2026-12-11
Two new `proven:reviewer` agents (Opus), read-only tools, at the same time: a general code review and a security review (TB-1 `Tx` frames, TB-4 `SubmitTx`). Inputs: goal r4, contracts.md r16, ADR-0002/0003/0006, threat model r9, `review-diff.patch` (233aef7..1641944, sha256 cfa05010…33ec3), `review-evidence.md`, `evidence/`. No author rationale given. Full regression (REG.*) passed on 1641944 before the review (factory mode: long checks in the foreground).
Verdicts: general review INSUFFICIENT_EVIDENCE (0 blocker, 1 major, 3 minor, 4 notes); security review PASS (0 blocker, 0 major, 3 minor, 4 notes). Recorded verdict of the round: INSUFFICIENT_EVIDENCE.

| ID | Severity | Finding (short) | Disposition |
|---|---|---|---|
| MP-CODE-01 | major | AC-14: `C.mutants` recorded only a hand-written table (`cat results.txt`); no test output; diffs only in ignored `bin/`. | Repaired in f7f91f3 evidence: each mutant M1..M17 applied in worktree `bin/mp-cand` at f7f91f3; diffs, real `go test` outputs (each with `--- FAIL`) and `index.txt` in `evidence/mutants/` (committed); `C.mutants` re-recorded on f7f91f3. Round 2 verifies. |
| MP-CODE-02 | minor | AC-10 checked block StateHash and final app state, not each validator state after each height. | Repaired: unexported sim hook `Config.onNew` (7 lines in `sim.go`); the test reads each validator app `StateHash()` at each decide and compares with the reference of the chain up to the previous height (≥ 56 readings per seed). |
| MP-CODE-03 / MP-SEC-01 | minor | Window rebuild edge (block 21 vs 20) not tested at node level; mutant `> h+1` survived. | Repaired: AC-12 test adds t21 (refused, `ErrAlreadyCommitted`) and t20 (added); new mutant M17 killed by AC-12. |
| MP-CODE-04 | minor | Generation of the two AC-11 (b) digest lists not tied to identities. | Repaired in part: generator file kept as `evidence/ac11b-generator.go.txt`; candidate list regenerated at f7f91f3; `C.ac11b` (diff, exit 0) and `C.ac11b.sha` re-recorded. The list runs themselves are not `proven-check` items (temporary test file in a detached worktree, AC-11 b method). Accepted as is: the base worktree `bin/mp-base` is at 233aef7 (reviewer read its HEAD). |
| MP-CODE-05 | note | Unused `recCore` wrap in `newMP`. | Removed in f7f91f3. |
| MP-CODE-06 | note | `SubmitTx` does not push to Q; behavior equals the C2 rule. | No change. |
| MP-CODE-07 | note | Sim `submitDue` can call `SubmitTx` on a crashed node and labels its error "usage". | Not in scope (AC-10 has no crashes); recorded for mass-runner in RISK-27 text. |
| MP-CODE-08 | note | `ErrStopped` comment does not name an App error. | Repaired in f7f91f3. |
| MP-SEC-02 | minor | T-31 residuals (late copy after the window, Byzantine re-inclusion, unauthenticated injection) only in goal §Security, not in the threat model. | Recorded as RISK-27 (refers to T-31). A threat model text revision is a change of an approved document: proposed for the next threat model revision, not done in this task. |
| MP-SEC-03 | note | Injected distinct-key transactions grow the KV state without a limit; `Execute` clones the full state. | Recorded in RISK-27 (NG-06 residual). No code change. |
| MP-SEC-04 | note | `Tx` broadcasts share the per-peer send queue (4096) with consensus frames; a burst through client-api can drop votes. | Recorded as RISK-28, carried to client-api. |
| MP-SEC-05 | minor | Same as MP-CODE-01 (mutant evidence not durable). | See MP-CODE-01. |
| MP-SEC-06 | note | No byte-limit test at exactly `MaxBytes`. | Repaired: `TestByteLimitExactBoundary`. |
| MP-SEC-07 | note | `Remove` hashes all pending transactions again at each commit. | Not changed: bounded cost (≤ 4 MiB SHA-256 per commit), no NFR target; optional later improvement. |

### Round 2 — candidate f7f91f3 (tree 559b82a2), 2026-12-11
Reviewer: new `proven:reviewer` (Opus), read-only tools. Inputs: round 1 findings and dispositions (to verify, not to trust), `review-diff-r2.patch` (1641944..f7f91f3, sha256 0b9718c3…e60b), `review-diff-full-r2.patch` (233aef7..f7f91f3, sha256 9e980da1…1f18), `review-evidence-r2.md`, `evidence/mutants/`. Full regression REG.* passed on f7f91f3 before the review.
Verdict: PASS (0 blocker, 0 major, 0 minor, 3 notes). All round 1 dispositions verified (MP-CODE-01: 17 real mutants from the f7f91f3 file versions, real failing outputs; MP-CODE-02: `onNew` hook has no effect when not set, per-height check non-vacuous; MP-CODE-03: t21/t20 at node level, M17 killed; MP-CODE-04 accepted; RISK-27, RISK-28 deferral acceptable). Fresh pass over the full diff: no new defect. Coordinator identity check after the review: `git diff --stat f7f91f3 HEAD -- . ':!proven'` empty.

| ID | Severity | Finding (short) | Disposition |
|---|---|---|---|
| MP-CODE-09 | note | Mutant runs cover `./internal/mempool ./internal/node` only, without `-race`. | No change: each mutant already fails ≥ 1 test; scope recorded in `evidence/mutants/index.txt`. |
| MP-CODE-10 | note | `onNew` is test-only code in a production file (7 lines, existing hook pattern). | Accepted by the reviewer; no change. |
| MP-CODE-11 | note | The RISK-28 mitigation is not in the carried-checks table of the plan. | Done: carried-check row to client-api in `proven/plan.md`, RAT-69, Q-100. |

Security areas judged not applicable by the round 1 security reviewer: injection, role/tenant authorization matrix, SSRF, LLM, path traversal and upload, cryptography and sessions, CSRF/CORS/headers (HTTP is client-api), ASVS (Q-022).
