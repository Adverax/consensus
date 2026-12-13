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

## Code review (delivery, AC-07)

### Round 1 — candidate 7f4bd34 (tree 3dd1780) — CHANGES_REQUIRED
Reviewer: new `proven:reviewer` (agent a83da9cd12a4507b1), 2026-12-13. Read-only; no network; Algorithm 1 and the TLA+ file from the reviewer's knowledge. Inputs: goal r3, `evidence-notes/review-package.md`, `review-diff.patch`, C1 r22, design note §5–§6, consensus-core goal r4, lock-properties goal r7, code and cited tests, evidence logs. AC-07 row table: all line rows OK except 61-64 (SM-R1-02); external-function table correct. AC-01, AC-02, AC-03 (a), (b), (d), AC-04, AC-05 (b), C-01..C-04 met; security N/A (no new trust boundary; secret scan passed).

| ID | Severity | Finding | Disposition (coordinator) |
|---|---|---|---|
| SM-R1-01 | major | AC-03 (e): the node H+1 buffer (C2 ingress rule 5, M = 4 by consensus-core A-02) and the discard of height ≥ h+2 with a sync start (C2 ingress rule 6) are differences from Algorithm 1 (future messages stay in the message log) that accepted decisions give; the map does not record them. | Accepted. Add an implementation-choice row with C2 ingress 5–6, consensus-core A-02, design-note §6, the retransmission premise, and the node tests or "no direct test". |
| SM-R1-02 | minor | Row 61-64 cites `TestL57to67_AC14_SilentValidator`, which never fires the timeoutPrevote handler. | Accepted. Remove the citation. |
| SM-R1-03 | minor | D-5: line 66 checks only height and round (text says step too); the D-5 reasoning is not C1 text but the map says it makes no other claim; restart of the 34/47 flags is a code choice. | Accepted as minor. Coordinator ruling: the restart is given by accepted decisions — C1 Snapshot defines the whole restored state (no flags, no messages) and C1 inv. 8 defines the one restore timeout; from that state the code applies lines 34, 36, 47 of Algorithm 1 unchanged, and C1 inv. 8 states the timeout handlers are safe at any time. No park. Remedy: correct the line-66 text; mark the D-5 safety and liveness text as derived from C1 inv. 8 and the Snapshot. |
| SM-R1-04 | minor | D-7: lines 22 and 28 for a second proposal have no test and no "no direct test"; the liveness sentence has no source. | Accepted. "No direct test" with reason for 22 and 28; liveness sentence marked derived or removed. |
| SM-R1-05 | minor | Rule order: `TestL36_LockAndPrecommit` checks the 4-before-6 pair; the map says no direct test. | Accepted. Cite it. |
| SM-R1-06 | minor | A-04 check: key "valid" vacuous; file-name build constraints (`_GOOS`/`_GOARCH` suffix) not refused; word rule per line only. | Accepted. Remove the choice-key, title and fixed-phrase checks that A-04 does not ask for (also minimality); refuse GOOS/GOARCH file suffixes; run the word rule on joined text. |
| SM-R1-07 | minor | TLA+ name map: `evidence` reason wrong (it is the messages used by correct processes); line lists of `msgsPrevote`/`msgsPrecommit` inconsistent; `MessageProcessing` and `Next` have no rows. | Accepted. Correct; OQ-77 owner check stays. |
| SM-R1-08 | minor | `TestSM_ValidIsCalledOnceForEachProposal` is not permitted by C-02 (Valid caching is recorded as not a difference). | Accepted. Remove the test; the code fact stays recorded from the code reading (`consensus.go:426-431`). |
| SM-R1-09 | note | D-6 omits line 19; D-1 omits two premises of design-note §5; rows 10 and 49-54 name no node StartHeight identifier; row 49-54 omits the "no decision yet" condition. | Accepted; apply. |
| SM-R1-10 | note | `specmap_facts_test.go:26` reads `out[0]` before the length check. | Accepted; fix in the kept test. |

Minimality: map short; A-04 check mostly necessary, parts beyond A-04 removed under SM-R1-06; one test removed under SM-R1-08.

### Round 2 — candidate f8be730 (tree 45eff3a) — PASS
Reviewer: new `proven:reviewer` (agent a48806a34fbf59635), 2026-12-13. Read-only; no network. Inputs: goal r3, round 1 table and rulings, `evidence-notes/review-package-r2.md`, `review-diff-r2.patch`, `review-repair-r1.patch`, evidence, C1, C2 ingress 3–6, design note §4–§6, consensus-core A-02, A-04, code and cited tests. SM-R1-01..SM-R1-10: all resolved. The reviewer agrees with the SM-R1-03 ruling and the K23 ruling. AC-07: each line row agrees with Algorithm 1 v3; AC-03 (a)–(f), AC-04 (a)–(c), AC-05 (b) met; §Stop: no difference without an accepted decision. Security N/A. Minimality: 3 remaining tests permitted by C-02 (D-4, D-5, D-7) and non-vacuous.

| ID | Severity | Finding | Disposition (coordinator) |
|---|---|---|---|
| SM-R2-01 | minor | The repair removed the `len(ids)==0` check: a map without any `1807.04938v<k>` passes `TestSpecMap_ArxivVersion` (AC-05 (b) automation). | Accepted. Restore the check; mutant K18b. |
| SM-R2-02 | minor | (a) liveness sentences of D-2, D-3, D-4 not in C1 and not marked "derived"; (b) D-5 "(lines 58, 62, 66)" attached to the step check; (c) D-4 ignores the C2 restart step 6 (a loaded proposal intent is signed again and retransmitted, `restart.go:139-145`). | Accepted. Mark derived; move "66"; mention the re-signed intent. |
| SM-R2-03 | minor | TLA+ `MessageProcessing` / `Next` line lists probably incomplete (from memory); the OQ-77 owner check does not cover the "Algorithm 1 lines" column. | Accepted. The map says the line lists of composite actions are approximate; OQ-77 also asks the owner to check the "Algorithm 1 lines" column. |
| SM-R2-04 | note | Three small checks beyond A-04 remain (lines 1, 2–9 kinds; "no behavior" text; reason length); `Test\w*` accepts `TestMain`, files with `_`/`.` prefix not ignored (AC-02 (d) catches these). | Recorded; no change (they agree with R-01; AC-02 (d) pass events cover the false-pass cases). |
| SM-R2-05 | note | `specmap_facts_test.go:85` line-36 sub-test discriminates only through the internal flag `lockRuleRun`. | Recorded; no change (non-vacuous). |
| SM-R2-06 | note | `state.md` Evidence section stale (d54b4ea, K1..K20); mutant and AC-02 (d) runs not tied to the candidate by a recorded diff. | Accepted; coordinator corrects `state.md`; the repair records the diff. |

### Round 3 — candidate 56599c9 (tree 8097fc7) — PASS
Reviewer: new `proven:reviewer` (agent a23ccef4fe5f88a5b), 2026-12-13. Read-only; no network. Inputs: goal r3, rounds 1–2, the exact repair diff `evidence-notes/review-repair-r2.patch` (`git diff f8be730 56599c9`, written by `git diff --output`, sha256 66296e63…; the first clerk copy did not agree and was replaced), `review-package-r3.md`, `docs/spec-map.md`, `docs/specmap_test.go`, `internal/node/restart.go`, C1 inv. 8, 13, C2 restart step 6, the regression logs, `mutants.md`. SM-R2-01, SM-R2-02 (a)–(c), SM-R2-03: resolved. No new error. Evidence sufficient: full regression run on a31f459 (same code); `docs` test ran fresh; AC-02 (d) set of named tests unchanged by the repair; mutant evidence holds (see SM-R3-03). Minimality: 12 map lines and one 4-line presence check, each for one finding. Security N/A.

| ID | Severity | Finding | Disposition (coordinator) |
|---|---|---|---|
| SM-R3-01 | note | D-4 Clause line names only C1 inv. 8; the derived liveness sentence also uses C2 restart step 6. | Recorded; no change (the derived sentence names its source). |
| SM-R3-02 | note | D-2 wording "leave the round" for a nil precommit is not exact (it goes to step precommit). | Recorded; no change (wording; no wrong safety claim). |
| SM-R3-03 | note | Mutants on f872b16 ran in groups; the one-at-a-time run is on 25b04cb; the check changed only by one added failure path. | Recorded; evidence accepted (reviewer and coordinator agree). |

Result: no open blocker or major finding at candidate 56599c9. Notes SM-R2-04, SM-R2-05, SM-R3-01..03 stay recorded as lower-risk items.
