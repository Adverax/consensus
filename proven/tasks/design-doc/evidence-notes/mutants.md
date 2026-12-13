# Mutants of the design doc check (AC-07, A-06)

Candidate: commit 734378b6a13c90f3cc7cd9d7e114b98135cefb33 (`docs/cft-vs-bft.md` blob efa5b39eebff5121e8626ad0d8cc2132372f769d).
Method: a detached worktree of the candidate at `bin/dd-mut` (ignored path, never committed). Each mutant is one edit of `bin/dd-mut/docs/cft-vs-bft.md`;
the command is `go test -count=1 -run TestDesignDoc ./docs/` in the worktree; the document is restored with `cp` from the main checkout after each run.
Result: 45 of 45 mutants detected; control C1 passes. Only the first failure lines are shown.

## Round 2 (candidate 30e1c3423107b4d88d7826d19bc13558357ba695, after the repairs DD-R1-01..05, 07, 08)

Document blob c446b7157f1c4e56b85fc734a23287644ac21658. Worktree `bin/dd-mut` moved to the new commit (detached). Each mutant is one edit (or a few edits of one kind) of the document in the worktree; command `go test -count=1 -run TestDesignDoc ./docs/` (C1: `go test -count=1 ./docs/`); the document is restored with `cp` from the main checkout after each run.
Raw output of each run: `mutants-r2/<ID>.txt` (DD-R1-10). Result: 46 of 46 mutants detected (each output has a FAIL line that names the section or the defect); control C1 passes (`ok`).
Changes from round 1: D11 removes all four `GST` occurrences in "Fault model" (3 lines); D2 swaps the two heading names "Quorums" and "Signed messages" (not the section bodies); D12 replaces each of the four code-path tokens of "Crash recovery" by plain words; D26 uses 3001 words by `wc -w`. New mutant D46: the three lines `    ```` / `## Summary` / `    ```` (four leading spaces on the fence lines) placed before "## References": TestDesignDoc_Structure fails with "the level-2 heading "Summary" is not one of the ten sections" (the fence rule `^ {0,3}` does not treat the indented line as a fence). The messages of D1..D45 are the same as in the table below, with the new line numbers of the check.

Round 1 table:

| Mutant | Failed test (file `docs/designdoc_test.go`) | First message |
|---|---|---|
| D1 remove heading "Quorums" | TestDesignDoc_Structure | the level-2 heading "Quorums" is missing |
| D2 swap "Quorums" and "Signed messages" | TestDesignDoc_Structure | the heading "Quorums" is out of order |
| D3 title word changed | TestDesignDoc_Structure | design doc title: the first line is "...what changed..." |
| D4 add "## Summary" | TestDesignDoc_Structure | the level-2 heading "Summary" is not one of the ten sections |
| D5 remove link to spec-map.md | TestDesignDoc_Structure | design doc introduction: no link to spec-map.md |
| D6 remove lockedRound | TestDesignDoc_RequiredWords | section "Proposer rotation and locks": the required string (case-sensitive) "lockedRound" is missing |
| D7 lockedvalue | TestDesignDoc_RequiredWords | section "Proposer rotation and locks": ... "lockedValue" is missing |
| D8 remove fsync | TestDesignDoc_RequiredWords | section "Crash recovery": the required string "fsync" is missing |
| D9 remove f+1 from "Quorums" | TestDesignDoc_RequiredWords | section "Quorums": the required formula token "f+1" is missing |
| D10 remove consensusctl evidence verify | TestDesignDoc_RequiredWords | section "Equivocation and Evidence": ... "consensusctl evidence verify" is missing |
| D11 remove GST from "Fault model" (3 places) | TestDesignDoc_RequiredWords | section "Fault model": the required string "GST" is missing |
| D12 remove each package path from "Crash recovery" | TestDesignDoc_CodePaths | section "Crash recovery": no code path |
| D13 add `internal/foo` | TestDesignDoc_CodePaths | the code path "internal/foo" is not a directory with Go files ... |
| D14 remove 1807.04938 | TestDesignDoc_References | section "References": the reference text "1807.04938" is missing |
| D15 remove the Raft paper title | TestDesignDoc_References | the reference text "In Search of an Understandable Consensus Algorithm" is missing |
| D16 add https://raft.github.io | TestDesignDoc_References | the external URL form "https://" |
| D17 add "teaching" | TestDesignDoc_PublicText | the word "teaching" ... |
| D18 add a Cyrillic word | TestDesignDoc_PublicText | a Cyrillic letter |
| D19 add a 64-hex string | TestDesignDoc_PublicText | a hex string of 64 characters |
| D20 add `-----BEGIN PRIVATE KEY-----` | TestDesignDoc_PublicText | a line that starts with -----BEGIN (a key) |
| D21 add `![x](x.png)` | TestDesignDoc_PublicText, TestDesignDoc_Links | an image; the link "x.png" does not resolve |
| D22 link to design.md | TestDesignDoc_Links | the link "design.md" (docs/design.md) does not resolve to a file or a directory |
| D23 file `.demo/genesis.json` present, link `../.demo/genesis.json` | TestDesignDoc_Links | is an ignored path (.gitignore pattern "/.demo/") |
| D24 add `/Users/x/` | TestDesignDoc_PublicText | the local absolute path "/Users/" |
| D25 add "about 500 tx/s" | TestDesignDoc_PublicText | a performance figure or a timeout value "500 tx/s." |
| D26 3001 words (wc -w: 3001) | TestDesignDoc_Length | 3001 words outside fenced blocks, the limit is 3000 |
| D27 `## Testing` in a fence, real heading removed | TestDesignDoc_Structure, RequiredWords, CodePaths | the level-2 heading "Testing" is missing |
| D28 body of "Costs and limits" removed | TestDesignDoc_Structure, RequiredWords | section "Costs and limits": the body is empty |
| D29 remove "not a goal" | TestDesignDoc_RequiredWords | section "Costs and limits": the required string "not a goal" is missing |
| D30 remove the word Evidence from the body (6 places) | TestDesignDoc_RequiredWords | section "Equivocation and Evidence": the required word (case-sensitive, whole word) "Evidence" is missing |
| D31 delete the document | TestDesignDoc_Structure and 6 more | the design doc docs/cft-vs-bft.md cannot be read (it must exist) |
| D32 add `internal/node/nosuch.go` | TestDesignDoc_CodePaths | the code path "internal/node/nosuch.go" is not a directory ... |
| D33 add `internal/…` | TestDesignDoc_CodePaths | the code path "internal/" is not a directory ... |
| D34 `evidence` in place of each `Evidence` (6 places) | TestDesignDoc_RequiredWords | the required word (case-sensitive, whole word) "Evidence" is missing |
| D35 remove link to ../README.md | TestDesignDoc_Structure | design doc introduction: no link to ../README.md |
| D36 remove the introduction text | TestDesignDoc_Structure | no text between the title and the first level-2 heading (and both links missing) |
| D37 add http://example.org | TestDesignDoc_References | the external URL form "http://" |
| D38 add www.example.org | TestDesignDoc_References | the external URL form "www." |
| D39 add /home/x/ | TestDesignDoc_PublicText | the local absolute path "/home/" |
| D40 add C:\x | TestDesignDoc_PublicText | the local absolute path "C:\\" |
| D41 add `[x](#no-such-heading)` | TestDesignDoc_Links | the link "#no-such-heading" names no heading of the document |
| D42 second `## Quorums` | TestDesignDoc_Structure | the level-2 heading "Quorums" is present 2 times, want one |
| D43 add "a timeout of 500 ms" | TestDesignDoc_PublicText | a performance figure or a timeout value "500 ms" |
| D44 add "1000 TPS" | TestDesignDoc_PublicText | a performance figure or a timeout value "1000 TPS" |
| D45 `study` and `project` with a line break | TestDesignDoc_PublicText | the words "study project" |

Control C1 (Raft title wrapped over three lines, `consensusctl evidence verify` wrapped over two lines): `go test -count=1 ./docs/` gives `ok`.

Notes: D11 and D30 needed several edits because the word occurs several times in the section. D31 used `rm` of the file in the worktree. No mutant survived; the check did not change after the candidate commit.

## Round 3 (candidate c2dec262c5dc49f81c8584f999fc61bbfe727715, wording repairs DD-R2-01, 02, 04)

Document blob e98089c550236e3c3a24421f3934e0176fd923fb (2573 words by `wc -w`). The check code did not change, so only the mutants whose target text is in a changed passage were run again, in `bin/dd-mut` (the document copied in with `cp`, restored with `cp`). Raw output: `mutants-r3/<ID>.txt`. Result: control C1 `ok`; D6, D7, D9 and D26 detected (4 of 4) with the same messages as in round 2. D6 `lockedRound` became `lockround`, D7 `lockedValue` became `lockedvalue`, D9 `f+1` removed from "Quorums", D26 428 words added (3001). D11 (GST in "Fault model") was not run: its text did not change.
