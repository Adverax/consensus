# Review: pre-push-maint

## Contract review round 1 (goal r1, draft)
Reviewer: new `proven:reviewer` (Opus), factory issue session, 2026-12-14. Subject: `goal.md` r1 at `main` 36d949e plus the session records (OQ-103, RISK-45, X-01). Method: trace check of input contract 5.4 items 2–5; facts read in the working tree (the reviewer could not run Git).
Verdict: CHANGES_REQUIRED (PPM-C-01, PPM-C-02, PPM-C-03 major). The contract stays `draft`; the task is parked on OQ-103 in any case.
Park decision: confirmed. OQ-103 is an owner item (option (1) narrows Q-156 for personal data; option (2) needs a waiver; both reserved). Nothing else in the contract must park. Parking the whole task is correct, because Q-157 asks for one task.

| ID | Severity | Location | Finding | Remedy | Status |
|---|---|---|---|---|---|
| PPM-C-01 | major | §Interface contracts; OQ-103 | The contract gives the `test-linux` print change to part 2 option (b); OQ-103 gives it to (a) ((b) is "no `Makefile` change"). | Use the OQ-103 labels; make R-07, C-05 and the scope agree. | open → r2 |
| PPM-C-02 | major | AC-08; C-07 | The generic pattern `[/-]Users[/-]` also matches files without the user name (`docs/readme_test.go`, `docs/designdoc_test.go`, design-doc mutant notes, goal.md); a character class still spells the name in the record. | Separate oracles: the generic pattern against a fixed allow-list; the name through `sh -c 'git grep -c -i -F "$(id -un)" <candidate>'` (or a pattern file outside the repository), record counts only. | open → r2 |
| PPM-C-03 | major | R-02 ("most of its step"); AC-03 | No AC checks "most"; the fuzz cache confounds the order of runs; final `execs` is not the RISK-25 measure; 3 against 3 "higher" is weak. | Measure progress seconds (status lines where `execs` increases) with a stated minimum, or remove "most"; clear the fuzz cache before each run; alternate the runs. | open → r2 |
| PPM-C-04 | minor | AC-04, A-05 | A planted failure that the seed corpus hits writes no new file. | The failing input is not in `testdata/` or the seeds; record the minimization line and the new file. | open → r2 |
| PPM-C-05 | minor | R-03 (b), (c); A-02, A-03 | New rows lack boundary, check and status; T-26 (TB-7, local paths) is not listed as an alternative; the task does not do the NFR-08 check that it cites. | Give the values; add T-26; say who does the NFR-08 check. | open → r2 |
| PPM-C-06 | minor | R-03 last sentence | The RISK-33/RISK-34 exception is outside Q-157 (c); no such text at base. | Remove it or say "none at base". | open → r2 |
| PPM-C-07 | minor | R-01, AC-01 | No profile or `T-` item cited. | Also cite the accepted architecture baseline (profile line 209). | open → r2 |
| PPM-C-08 | minor | C-03; R-05 | The README has eight level-2 sections (six checked); "only the lines of R-05" forbids the rewrap that new words cause. | Correct the count; permit the change of the paragraph or bullet that holds each point. | open → r2 |
| PPM-C-09 | minor | AC-09 | A sample of 10 files is weak; a full mechanical check is easy. | For each changed file, base with the A-04 substitution equals the candidate; name through `$(id -un)`. | open → r2 |
| PPM-C-10 | minor | §Approval; R-03 | No RAT row for threat model r15 (earlier revisions have one). | Add a RAT row in r2. | open → r2 |
| PPM-C-11 | minor | Baseline; OQ-103 fact 1 | Other files with the path claim to be exact command output (for example `kv-app/review-diff.patch`, mutant logs, identity manifests); a replacement makes them differ from the named command (no recorded hash found). | List them in R-06, or tell the owner in OQ-103. | done in this session: OQ-103 names them |
| PPM-C-12 | note | R-06 against R-07 (2) | Unclear who changes the current `proven/factory/sessions/*.json` and `denials.md` now. | One owner in r2. | open → r2 |
| PPM-C-13 | note | AC-08 | No tree named. | `git grep … <candidate>`. | open → r2 |
| PPM-C-14 | note | Baseline | `fuzz` recipe at lines 85–90; C2 list leaves out `Signer`; give the command for "1500" (`git grep -o -i <name> \| wc -l` at 36d949e; the reviewer counted 1354 lines with ripgrep, REL-R1-06 about 1349: lines, not occurrences). | Correct the text. | open → r2 |
| PPM-C-15 | note | R-04 | Profile security baseline fuzzing row (line 146) will not show the new option. | State it as an accepted gap in R-04 (or a RAT revision row). | open → r2 |

Assumptions: A-01 inside the standing delegation for security-baseline thresholds, acceptable; A-02, A-03 acceptable (A-03 also needs PPM-C-05); A-04 acceptable (`~` can also expand in a shell; the reason against `$HOME` applies to it too); A-05 acceptable.
