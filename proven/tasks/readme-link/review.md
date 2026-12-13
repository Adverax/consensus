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
