# Reproduction of the code review round 1 findings (K44..K48)

Command in each worktree: `go test -count=1 -run TestReadme ./docs/`. Old candidate: ab41b4a (worktree `.claude/worktrees/readme-mut3` at ab41b4a, one mutant at a time, undone after each run; the worktree was clean after the last undo). New candidate: 3363afa (worktrees `readme-mut`..`readme-mut4`; see `mutants.md`).

A result "pass" on ab41b4a shows that the finding is real: the check does not find the defect.

| Mutant | Finding | ab41b4a | 3363afa (failed test and message) |
|---|---|---|---|
| K44 remove `--genesis .demo/genesis.json` from `bin/consensusctl evidence verify` | RM-R1-01 | pass (`ok`): finding reproduced | fail: TestReadme_Commands, "the required flag --genesis of the usage line ... is missing" |
| K45 add `go run -buildvcs=true ./cmd/sim -seed 7 -scenario sf2-double-votes \| grep -E 'PASS\|FAIL'` to the scenario block | RM-R1-02 | pass (`ok`): finding reproduced | fail: TestReadme_Scenarios, "names the scenario "sf2-double-votes", which is not a scenario name constant in internal/sim" |
| K46 a four-backtick block with a three-backtick line and a `## Limits` line, real `## Limits` heading removed | RM-R1-05 (fence) | pass (`ok`): finding reproduced | fail: TestReadme_Sections, TestReadme_Limits, "the level-2 section "Limits" is missing" |
| K47 add `[d](docs/design.md 'title')` | RM-R1-05 (link title) | pass (`ok`): finding reproduced | fail: TestReadme_Links, "the link "docs/design.md" does not resolve to a file or a directory of the repository" |
| K48 add `<img src="x.svg">` | RM-R1-05 (HTML image) | pass (`ok`): finding reproduced | fail: TestReadme_PublicText, "an image (![ ... or <img) or a badge" |

Other findings:
- RM-R1-03 (archtest statements), RM-R1-04 (crash-and-restart bullet), RM-R1-06 (Docker API wording): README text. Repaired in `README.md`; the text of each statement is checked by the reviewer (AC-11), no check can find a wrong sentence.
- RM-R1-07 (reuse of `spanRe` and `hexRe`, regexps compiled once, no `?query` strip): test code. `rdSpanRe` and `rdHexRe` are removed; the other regexps in loops are package-level variables.
- RM-R1-08: all of K1..K48 ran on 3363afa (`mutants.md`).

Note on K46: in the first try on ab41b4a the mutant had a shape that the old fence rule did not accept as a real heading (the README text after the block became one fenced block), so the test failed for another reason. The mutant was changed so that the block is closed by the inner line of three backticks and the heading line is then outside a block for the old rule. The result in the table is for that second form. The first try is not evidence.
