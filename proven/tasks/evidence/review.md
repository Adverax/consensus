# Review: evidence

## Contract review (issue rule, input contract section 5.4 item 5)

### Round 1 — goal r1 (2026-12-12)
Reviewer: new `proven:reviewer` (Opus), independent, read-only. Scope: trace of each R and AC to the cited clause; A-01..A-08 against section 5.4 item 4; scope against item 3; falsifiability against the code at `main` 0916b98.
Verdict: FAIL (2 major).

| ID | Severity | Finding (short) | Disposition in r2 |
|---|---|---|---|
| EV-C-01 | major | AC-04 oracle "core inputs the same as without the second message" is false for case (b), where C2 step 4 pushes the second message to the core. | Fixed: the oracle is given per case; (b) expects `StartHeight(h+1)`, replayed x, then y. |
| EV-C-02 | major | Go `encoding/json` accepts duplicate and case-folded keys and uppercase hex; a file can name one validator in JSON and be signed by another, and still verify. | Fixed: R-07, AC-08 (12), A-02 refuse duplicate keys, case-folded keys, `null`, uppercase hex, non-integer numbers; mutant E14. |
| EV-C-03 | minor | No test that the C7 limit holds after the height change. | Fixed: AC-04 (d), R-02 text, mutant E15. |
| EV-C-04 | minor | AC-02 (h) height case failed the hash check first. | Fixed: Value = hash(Z′), Z′.Height = h+1. |
| EV-C-05 | minor | AC-10 read lists after the run; a false detection before a crash is lost. | Fixed: count detections over the whole run with a sim observer; non-vacuity check. |
| EV-C-06 | minor | AC-07 flaky: the height moves before the pair arrives. | Fixed: send at h+1 read from `/status`, retry up to 3 times, "one or more" Evidence with the exact sent messages. |
| EV-C-07 | minor | ADR-0007 r3 R2-06 simulation not covered. | Fixed: carried to byzantine-nodes in A-07 (2); AC-04 covers it at node level now. |
| EV-C-08 | minor | Kept proposals with blocks grow memory faster than the T-09 residual. | Fixed: R-01 keeps only sign bytes and signatures. |
| EV-C-09 | minor | Log attribute names not fixed for later consumers. | Fixed: attributes `node` and `evidence` (R-04, §Interface contracts). |
| EV-C-10 | minor | AC-08 "names the failed check" not deterministic. | Fixed: check order in AC-08 and A-02. |
| EV-C-11 | note | Snapshot copy on each loop pass. | Preference added (§Delegated choices). |
| EV-C-12 | note | Usage text change; no test for two signatures over the same bytes. | C-04 (a) permits the usage text; verification limit recorded. |
| EV-C-13 | note | Long sentences; terms "oracle", "hook", "mutant". | Partly: new text uses shorter sentences; no change of meaning needed. |

### Round 2 — goal r2 (2026-12-12)
Reviewer: new `proven:reviewer` (Opus), independent, read-only; full trace check, not only the round 1 repairs.
Verdict: PASS (no blocker, no major). All round 1 remedies EV-C-01..EV-C-10 correct.

| ID | Severity | Finding (short) | Disposition in r3 |
|---|---|---|---|
| EV-C2-01 | minor | AC-04 (b) exact core-input order fails if the node is proposer(h+1, 0); (a) and (c) had no commit step. | Fixed: own index 0 and h with node 0 not proposer(h+1, 0); compare only validator-2 inputs; decide steps in (a), (c). |
| EV-C2-02 | minor | AC-02 (j) passes with a detector before step 3. | Fixed: y then z after the commit; mutant E16. |
| EV-C2-03 | minor | The A-03 removal can remove the "has Evidence" mark (second Evidence, breaks C7). | Fixed: R-02, A-03 text; AC-04 (e); mutant E17. |
| EV-C2-04 | minor | Detector-level test with another signature over the same sign bytes is possible. | Fixed: AC-15, mutant E18; verification text corrected. |
| EV-C2-05 | minor | PC-14 property test missing. | Fixed: R-10, AC-16. |
| EV-C2-06 | minor | AC-08 (13) cannot show the size check before the read. | Fixed: counting reader in AC-08 (13); mutant E19. |
| EV-C2-07 | minor | S-F1 cited for Evidence that it does not require; C2 does not relay proposals. | Fixed: header citation and carried check (proposal Evidence only where one node gets both proposals). |
| EV-C2-08 | minor | Residual stated wrongly: the Evidence list grows for the life of the process. | Fixed: Security text; RISK-33 recorded, owner decides at the release gate. |
| EV-C2-09 | note | R-03 copy vs shared list preference. | Fixed: R-03 read without a race; preference changed. |
| EV-C2-10 | note | `[]` with newline; `evidence` attribute form; check names. | Fixed: AC-06 trim; R-04 structured value; AC-08 check names. |
| EV-C2-11 | note | ADR-0007 is r4; RAT rows absent; note writer. | Fixed: r4 cited; RAT-99..RAT-106 written; coordinator writes the note. |
| EV-C2-12 | note | AC-07 can use the whole 30 s budget. | Fixed: A-05 limit 60 s. |
| EV-C2-13 | note | JSON "one form" unclear. | Fixed: key order and white space free; authority in the raw sign bytes. |

Result: goal r3 = r2 plus these minor remedies and notes only; `ready` under the issue rule (section 5.4 item 6).
