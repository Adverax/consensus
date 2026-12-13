# AC-06: mutants of the specification map (round 2, after the code review repair)

Method: the worktree `bin/sm-mut` (detached at 25b04cb, which holds the check and the map). One mutant at a time was applied to `bin/sm-mut/docs/spec-map.md` with an edit, `go test -count=1 ./docs/` ran, and the edit was reverted by a reverse edit before the next mutant. Nothing was committed in `bin/sm-mut`. At the end `git diff` there is empty and the check passes. The one untracked file there, `internal/consensus/zz_tmp_linux_test.go` (K21), holds only the line `package consensus`; it is not in the repository.

Result: K1..K22 fail the check, each with a message that names the row or the reference (K8 and K22 name the word and the text near it). K23 in the form "remove the code reference" is not found by the check (see below); K23b is found.

| ID | Mutant | Failed test | Message (shortened) |
|---|---|---|---|
| K1 | remove the row of lines 36-43 | TestSpecMap_LineTable | line 36 of Algorithm 1 is in no row of the line table (also 37-43) |
| K2 | range 22-27 changed to 22-28 | TestSpecMap_LineTable | line 28 of Algorithm 1 is in more than one row: "22-28", "28-33" |
| K3 | test name `TestL36to43_AC06_LockRuleX` | TestSpecMap_References | map line 32: test reference ...: no top-level test function ... in package internal/consensus |
| K4 | identifier `Machine.lockRuleX` | TestSpecMap_References | map line 32: code reference ...: identifier "Machine.lockRuleX" is not declared in internal/consensus/rules.go |
| K5 | test of lines 44-46 named in package internal/node | TestSpecMap_References | map line 33: test reference "internal/node:TestL44to46_AC07_NilPrecommit": no top-level test function ... |
| K6 | TLA+ tag `main` | TestSpecMap_TLA | TLA+ link ".../blob/main/...": want ...blob/v<major>.<minor>.<patch>/... |
| K7 | kind of row 44-46 `other` | TestSpecMap_LineTable | line table row "44-46" (map line 33): unknown kind "other" |
| K8 | word "Teaching" added | TestSpecMap_PublicText | the map has the word "Teaching" (near: "...of that version. Teaching: Each line...") |
| K9 | sub-test reference `.../y` | TestSpecMap_References | map line 33: ...: is a sub-test reference; only a top-level test function can be named |
| K10 | TLA+ tag `v0.38.x` | TestSpecMap_TLA | TLA+ link ".../blob/v0.38.x/...": want ... |
| K11 | test `e2e:TestDemoSmoke` (file with `//go:build e2e`) | TestSpecMap_References | map line 33: ...: test TestDemoSmoke is in e2e/demo_test.go, which has a build constraint |
| K12 | kind of line 10 `state` | TestSpecMap_LineTable | line table row "10" (map line 27): kind "state" for line 10, want rule |
| K13 | remove the `valid` row of the external-function table | TestSpecMap_ExternalFunctions | the external function table has no row for "valid" |
| K14 | empty description of row 44-46 | TestSpecMap_LineTable | line table row "44-46" (map line 33): the description is empty |
| K15 | remove the test references of row 44-46 | TestSpecMap_LineTable | line table row "44-46" (map line 33): a rule row has no test reference |
| K16 | remove the code references of the state row 8-9 | TestSpecMap_LineTable | line table row "8-9" (map line 26): a state row has no code reference |
| K17 | add a 64-character hex string | TestSpecMap_PublicText | map line 9 has a hex string of 64 characters |
| K18 | remove the version of `arXiv:1807.04938v3` | TestSpecMap_ArxivVersion | the arXiv ID "1807.04938" has no version |
| K19 | TLA+ file name `Tendermint_004_draft.tla` | TestSpecMap_TLA | TLA+ link ".../Tendermint_004_draft.tla": want ...TendermintAcc_004_draft.tla |
| K20 | identifier `Machine.roundX` in the TLA+ name map | TestSpecMap_References | map line 159: code reference ...: identifier "Machine.roundX" is not declared |
| K21 | test reference to a test in a file `zz_tmp_linux_test.go` (file-name suffix `_linux`) | TestSpecMap_References | map line 33: test reference "internal/consensus:TestZZTmpLinuxOnly": ... which has a build constraint (... GOOS or GOARCH file-name suffix ...) |
| K22 | "study" at the end of a line and "project" at the start of the next | TestSpecMap_PublicText | the map has the word "study project" (near: ...) |
| K23 | remove the code references of the implementation-choice row "Messages of heights h+1 and h+2 or more (node)" | none (the check passes) | A-04 does not ask for a code reference in a row of the differences section; the check of this was removed under SM-R1-06 |
| K23b | rename one of these code references (`Node.bufferX`) | TestSpecMap_References | map line 142: code reference "internal/node/node.go:Node.bufferX": identifier "Node.bufferX" is not declared in internal/node/node.go |

K23 is the only mutant that the check does not find. The delivery did not add a check for it, because A-04 does not list it and the coordinator disposition of SM-R1-06 removes checks that A-04 does not ask for. The coordinator decides whether A-04 needs this check.
