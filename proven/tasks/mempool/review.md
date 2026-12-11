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
