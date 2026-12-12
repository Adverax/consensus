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

## Code review (final, candidate 9983be4)

### Round 1 — 2026-12-12
Reviewers: two new `proven:reviewer` (Opus), independent, read-only, in parallel: (1) general review (goal r3, contracts r19, ADRs, full diff, evidence); (2) security review (TB-1, TB-5; T-01, T-05..T-09, T-17, T-22, T-30, T-33). Inputs: `review-evidence/` (diff 0916b98..9983be4, identity, C-02 check), `evidence.json` and logs (baseline, candidate checks, nine regression steps exit 0 at 30af050 = code 9983be4), mutants 19 of 19 killed, `explanation.md`. Long checks: all done before the review (factory mode).
Verdict: general PASS (0 blocker, 0 major); security PASS (0 blocker, 0 major). Combined: PASS.

| ID | Severity | Finding (short) | Disposition |
|---|---|---|---|
| EV-R1-01 | minor | AC-05 (b): the recorded run is only the `diff` of the two digest files; the generator command and source commits are in `state.md` prose only. | Accepted as recorded: the files are kept in `evidence/`; the crash-free configurations are also covered by `TestWS_AC10_CrashFreeDigestsEqualBase` (REG test-race exit 0). A temporary test file changes the recorded identity, so `proven-check run` cannot record the generator (wal-signguard practice, WS-R1B-02). Method recorded in `state.md`. |
| EV-R1-02 | minor | contracts r19 does not give the number ranges (u16 validator, 0..MaxRound round, u64 height) or that they fail the `json` check. | Known item for the next C7 revision (consumer: client-api `evidence list`); recorded in `explanation.md`. No behavior change. |
| EV-R1-03 / EV-S1-01 | note / minor | The verifier compares raw sign bytes; this equals "different decoded values" (T-07, DR-4) only because the C3 decoder is canonical (`FuzzDecodeSignBytes` in `internal/types`). | Dependency recorded in `explanation.md` (R-06). Code comment deferred: a code change for a comment would make the review and the regression run stale. |
| EV-R1-04 / EV-S1-03 | note | Escaped key names are accepted; invalid UTF-8 in `chain_id` becomes U+FFFD. | Not refused by R-07; `fields` and `chain` checks stop forgery (ASCII genesis chain ID). Recorded. |
| EV-R1-05 | note | Second deep copy in `Runtime.Evidence`; exported `Conflict`; `Records` wrapper. | Safe; kept (small). |
| EV-R1-06 | note | AC-10 non-vacuity injects a validator-1 pair after a run, not the AC-01 (a) messages. | Intent met (same observer, same kind of equivocation). |
| EV-S1-02 | minor | No CLI case for a = proposal, b = prevote (same validator, H, R). | Not required by AC-08 (4); code refuses it at `same-key` (inspection by both reviewers). Carried to byzantine-nodes test work as an optional case. |
| EV-S1-04 | note | `LoadGenesis` (C9, not changed) has no size limit and accepts weak public keys; `--genesis` is the trust anchor. | Recorded in `explanation.md`: the genesis must come from a trusted source. C9 hardening is outside this task. |
| EV-S1-05 | note | E7 mutant covered the vote branch only. | AC-02 (h), (h2) cover the proposal branch by inspection; no change. |

Unresolved risks: RISK-32, RISK-33 (owner at the release gate).
