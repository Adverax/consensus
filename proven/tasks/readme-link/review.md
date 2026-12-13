# Review: readme-link

## Contract review (input contract section 5.4, item 5)

### Round 1 — contract r1 (2026-12-13; commit 433fa39)
Reviewer: new `proven:reviewer` (Opus), independent; trace check of `goal.md` r1 against profile r11 (S-01, F-16, F-17, PC-07, PC-08, mandate, change history), answers Q-142, Q-143, the register rows readme/A-01, A-03, A-04 and design-doc/A-07, OQ-86, the plan, the readme contract r4, the design-doc contract r5, `README.md`, `docs/readme_test.go`, `docs/designdoc_test.go`, `docs/specmap_test.go`, `docs/cft-vs-bft.md`, `.gitignore`, input contract §5.4, delivery policy lines 205–228. No tests and no Git commands run by the reviewer.
Verdict: CHANGES_REQUIRED (0 blocker, 1 major, 6 minor, 2 notes).

| ID | Severity | Location | Finding | Disposition |
|---|---|---|---|---|
| RL-C-01 | major | §Verification; AC-03 (b) | "or the gate that the delivery policy permits for a change of documents and test files only": no such gate exists (the only reduction needs CI; no CI, Q-038); in effect a waiver, which is reserved for the owner. | fixed r2: full regression run with all steps; no reduced gate. |
| RL-C-02 | minor | R-02; §Baseline | R-02 cites readme R-07, whose last clause bans a design-doc statement; "no text that the owner did not approve" conflicts with an agent sentence; register readme/A-03 not marked. | fixed r2: R-02 restates only the title and the first sentence of the approved document and names the readme R-07 clause that Q-143 replaces; §Baseline wording; register row readme/A-03-note. |
| RL-C-03 | minor | AC-07 L6, L7 | L6 is caught by the readme fenced-block count, not by the A-03 rule; L7 is caught by `TestDesignDoc_Structure` even when the A-03 check hard-codes the title. | fixed r2: L6 moves the link into the existing diagram block; the A-03 test must fail for L1..L4 and L6..L10; the check reads the title from the file. |
| RL-C-04 | minor | matching rules; AC-01 (b) | Link text over two lines is not covered. | fixed r2: the design link is on one line. |
| RL-C-05 | note | matching rules; AC-01 (a) | Reference definitions, `#fragment` and `./` targets. | fixed r2: exact target `docs/cft-vs-bft.md`, inline only; mutants L8..L10. |
| RL-C-06 | minor | A-02 | The strictest alternative (title link only) is missing; "more restrictive" is not accurate. | fixed r2: alternative added; reason given (S-01). |
| RL-C-07 | minor | header (profile r11) | The readme-link rows in profile r11 (task sequence row 22, M7 row) have no revision entry. | fixed r2: commit 62a410d checked; recorded as a revision without material change, RAT-206 (pending). |
| RL-C-08 | note | assumptions | RAT-202..RAT-205 not yet in `proven/ratification.md`. | fixed r2: rows written (pending). |
| RL-C-09 | note | header vs change history | Lists of readme items differ. | fixed r2. |

### Round 2 — contract r2 (2026-12-13; commit f52376b)
Reviewer: new `proven:reviewer` (Opus), independent; check of the round 1 dispositions and a full trace check of r2 (profile r11 S-01, F-16, F-17, PC-07, PC-08, Q-007, mandate; answers Q-142, Q-143; RAT-202..RAT-206; register rows readme-link/* and readme/A-03-note; plan; `README.md`, `docs/readme_test.go`, `docs/designdoc_test.go`, `docs/cft-vs-bft.md` lines 1–4, `.gitignore`). The reviewer ran no Git command and no test; mutant results by a read of the test code.
Verdict: PASS (0 blocker, 0 major, 4 minor, 3 notes). Round 1 dispositions confirmed (RL-C-02 partly; see RL-C2-01).

| ID | Severity | Location | Finding | Disposition |
|---|---|---|---|---|
| RL-C2-01 | minor | R-02; register readme/A-03-note | R-02 credits Q-143 with the restatement, but Q-143 permits only the link; the restatement is the mandate decision A-02. | fixed r3: R-02 and the register row separate Q-143 (link and title) from A-02 (RAT-203, restatement). |
| RL-C2-02 | minor | R-02 vs A-02, RAT-203 | Different wording of the permitted statement; paraphrase not settled. | fixed r3: one wording; same-meaning words that add no claim are permitted. |
| RL-C2-03 | minor | matching rules; AC-07 | A link inside a code span, an HTML comment or after `\` passes the check but shows no link. | fixed r3: matching rule excludes them; mutants L11..L13. |
| RL-C2-04 | minor | AC-05 (a) | `--name-only` with rename detection hides a renamed test file. | fixed r3: `--name-status --no-renames`; exactly `M README.md` and one `A docs/<name>_test.go` outside `proven/`. |
| RL-C2-05 | note | AC-02 (b) | `git ls-files` checks the checkout index, not the candidate. | fixed r3: `git ls-tree <candidate> -- docs/cft-vs-bft.md`. |
| RL-C2-06 | note | matching rules | Title rule does not name `\r`. | fixed r3. |
| RL-C2-07 | note | header | "Profile revision 11" names more than one text. | fixed r3: header names commit 62a410d and RAT-201, RAT-206. |

r3 = r2 plus these minor remedies and notes only; status `ready` (input contract §5.4 item 6).
