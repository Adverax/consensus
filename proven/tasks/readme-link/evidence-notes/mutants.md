# readme-link: mutants of AC-07

Candidate: d034b0e7f359d5e76987acaf42270e041a1edda6 (temporary worktree `.claude/worktrees/readme-link-mut`, detached, never committed; each mutant restored before the next one, `git status --short` empty).
Command in the worktree: `go test -count=1 ./docs/`.

A = `TestReadme_DesignDocLink`. Messages: N = `README section "Architecture": no design link, that is an inline link [text](docs/cft-vs-bft.md) on one line`; T = `README section "Architecture": the text of the link to docs/cft-vs-bft.md is [...], want the title "CFT vs BFT: ..." (line 1 of the file)`.

| Mutant | Change | Failed tests | Message | Result |
|---|---|---|---|---|
| L1 | link removed, title text kept as plain text | A | N | found |
| L2 | paragraph with the link moved into "Limits" | A | N | found |
| L3 | link text `the design doc` | A | T (`["the design doc"]`) | found |
| L4 | link text in lower case | A | T (`["cft vs bft: ..."]`) | found |
| L5 | target `docs/cft_vs_bft.md` | TestReadme_Links, A | `README line 109: the link "docs/cft_vs_bft.md" does not resolve ...`; N | found |
| L6 | link line moved into the diagram block | A | N | found |
| L7 | line 1 of `docs/cft-vs-bft.md` changed (worktree only) | TestDesignDoc_Structure, A | `the first line is "# Another title ..."`; T (want `Another title for the design doc`) | found |
| L8 | target `./docs/cft-vs-bft.md` | A | N | found |
| L9 | target `docs/cft-vs-bft.md#costs` | A | N | found |
| L10 | reference link `[title][d]` and definition `[d]: docs/cft-vs-bft.md` | A | N | found |
| L11 | link inside backticks | A | N | found |
| L12 | link inside an HTML comment | A | N | found |
| L13 | `\` before the `[` | A | N | found |

Result: 13 of 13 found; A is among the failed tests for each mutant. No gap.
