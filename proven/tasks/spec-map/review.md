# Review: spec-map

## Contract review (factory issue session, input contract §5.4 item 5)

### Round 1 — goal r1 — FAIL
Reviewer: new `proven:reviewer` (agent aee00fc6207ff1913), 2026-12-13. Read-only; no network; working-tree file.
Passed: each quoted clause matches its source (F-19, S-07, S-01, PC-02, PC-07, PC-08, Q-007, Q-011, C1 inv. 13 and 14, skeleton row 19, plan RAT-80 row); the baseline identifiers exist; Algorithm 1 has lines 1–67 (1–10 initialization and `upon start`, 11–21 StartRound, 22–56 upon rules, 57–67 timeout functions), as the reviewer knows it; the TLA+ target is correctly identified as the reviewer knows it; C-01 and C-04 agree with the mandate; the network gap is explicit; A-01..A-05 obey item 4; no scope added.

| ID | Severity | Finding | Remedy in r2 |
|---|---|---|---|
| SM-C-01 | major | R-03 is a closed, incomplete list: C1 inv. 8 at the restored precommit and propose steps (same kind as inv. 13; `consensus.go:216`), one proposal per round (`acceptProposal`, `m.proposals[p.Round] != nil`; lock-properties goal r7 "Accepted input"), the height change of lines 52–54 (inv. 6, 11), the retransmission premise of the inv. 4 liveness argument. | R-03 "at least these" with the four items; AC-03 (a)–(e); coordinator checked the evidence in the code. |
| SM-C-02 | minor | Line 10 (`upon start`) can be marked without code or test; kind `function` applies to no line. | Line 10 is `rule`; `function` removed; external-function table (R-01, AC-01 (c), (d)); K12, K13. |
| SM-C-03 | minor | AC-02 (d) does not detect one missing name among several; sub-test references cannot be checked; tests with build tags do not run. | Top-level tests only, no `//go:build` files, `go test -json` pass event per test (AC-02 (c), (d)); K9, K11. |
| SM-C-04 | minor | Branch forms such as `v0.38.x` pass the URL check; a commit written offline is probably invented; the owner check does not cover completeness. | Release tag `v<major>.<minor>.<patch>` only, no commit (A-03, AC-04 (a)); completeness in the owner row (AC-04 (d)); K10. |
| SM-C-05 | minor | A-03 "or the file that the delivery knows as its successor" has no oracle. | File fixed to `TendermintAcc_004_draft.tla`; another file needs a contract revision. |
| SM-C-06 | minor | `TestInv4_AC12b_FirstVoteCountsOnly` name says the opposite of r17; C-02 forbids a rename. | R-02: the row says that the name is historical and what the test checks now. |
| SM-C-07 | minor | arXiv version not named; line numbers can change between versions. | R-05, AC-05 (b): arXiv ID with version; the check requires `1807.04938v<k>`. |
| SM-C-08 | note | The commit-hash exception of the 64-hex rule is empty. | Exception removed. |
| SM-C-09 | note | RISK-41 not in the register. | Added to `proven/risks.md` with history. |

### Round 2 — goal r2 — PASS
Reviewer: new `proven:reviewer` (agent aaef18fddf4e7fab7), 2026-12-13. Read-only; no network; working-tree file. Round 1 findings SM-C-01..SM-C-09: all resolved. No blocker, no major. Passed: quotes match the sources; the R-03 deviations exist in the code (`consensus.go:216`, `:338`, `:369`); each mutant K1..K13 breaks a rule that A-04 checks; C-01, C-04 and the stop conditions agree with the mandate; A-01..A-05 obey item 4; no added scope. Limit: Algorithm 1 compared from the reviewer's knowledge only.

| ID | Severity | Finding | Remedy in r3 |
|---|---|---|---|
| SM-C2-01 | minor | A behavioral line marked `structure` passes A-04; AC-07 sampled only 15 rows; `end` is not in Algorithm 1 (the lines without behavior are `else` lines). | Each `structure` row gives its reason (AC-01 (c)); AC-07 checks each row; example `else`. |
| SM-C2-02 | minor | External functions incomplete: `id`, `timeoutPropose/Prevote/Precommit`; `decision_p` is defined on line 5. | Added to R-01 and AC-01 (d); `decision_p` a `state` row. |
| SM-C2-03 | minor | No mutant for several A-04 checks. | K14..K20. |
| SM-C2-04 | minor | Field references (`Machine.lockedRound`) have no format. | `Type.Field` in A-04. |
| SM-C2-05 | minor | Height change: the sync path (StartHeight without a decision) and the first height are not named. | Added to R-03 (C1 inv. 7, 11). |
| SM-C2-06 | minor | "Accepted decision" not defined; the valid-round refusal (vr ∉ −1..R−1) not named; "difference" vs "deviation" in AC-03 (e)/(f). | Definition in R-03; refusal added to the invalid-input item; one term "difference" in (e), (f). |
| SM-C2-07 | minor | Proposer formula (consensus-core R-02) not listed; `Valid` kept per proposal and the "first time" conditions after a restore not checked. | Proposer formula added (eight choices); the two code facts named for the delivery under the R-03 rule (record if a difference; §Stop if no accepted decision gives it). |
| SM-C2-08 | note | The inv. 8 case "proposer restored at propose" has no direct test. | R-03 example "no direct test"; C-02 permits a new test file for a deviation. |
| SM-C2-09 | note | A-03: archived copies not in the alternatives; "maintainer" not clear. | Both added to A-03. |
| SM-C2-10 | note | R-05 arXiv version and base commit come from F-19. | F-19 in the R-05 source. |
| SM-C2-11 | note | The arXiv version cannot be checked offline. | Owner row of AC-04 (d) also covers the line numbers against the version. |
| SM-C2-12 | note | "a test in `internal/archtest`" can conflict with AC-05 (a). | Delegated choices: a new test file only. |

Result: goal r3 = r2 plus these minor remedies and notes only; no new requirement, scope or assumption; `ready` under the issue rule (input contract §5.4 item 6).
