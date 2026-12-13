# AC-06: mutants K1..K20 of the specification map

Method: the worktree `bin/sm-mut` (detached at the commit d54b4ea) holds the check and the map. One mutant at a time was applied to `bin/sm-mut/docs/spec-map.md` with an edit, `go test -count=1 ./docs/` ran, and the edit was reverted before the next mutant. Nothing was committed in `bin/sm-mut`; at the end `git status` there is clean and the check passes. Result: 20 of 20 mutants fail the check, each with a message that names the row or the reference. No check was added after the mutants.

| ID | Mutant | Failed test | Message (shortened) |
|---|---|---|---|
| K1 | remove the row of lines 36-43 | TestSpecMap_LineTable | line 36 of Algorithm 1 is in no row of the line table (also lines 37-43) |
| K2 | range 22-27 changed to 22-28 | TestSpecMap_LineTable | line 28 of Algorithm 1 is in more than one row of the line table: "22-28", "28-33" |
| K3 | test name `TestL36to43_AC06_LockRuleX` | TestSpecMap_References | map line 32: test reference ...: no top-level test function TestL36to43_AC06_LockRuleX in a _test.go file of package internal/consensus |
| K4 | identifier `Machine.lockRuleX` | TestSpecMap_References | map line 32: code reference ...rules.go:Machine.lockRuleX: identifier "Machine.lockRuleX" is not declared in internal/consensus/rules.go |
| K5 | test of lines 44-46 named in package internal/node | TestSpecMap_References | map line 33: test reference "internal/node:TestL44to46_AC07_NilPrecommit": no top-level test function ... in package internal/node |
| K6 | TLA+ tag replaced with `main` | TestSpecMap_TLA | TLA+ link ".../blob/main/spec/...": want ...blob/v<major>.<minor>.<patch>/... |
| K7 | kind of row 44-46 changed to `other` | TestSpecMap_LineTable | line table row "44-46" (map line 33): unknown kind "other" |
| K8 | word "teaching" added | TestSpecMap_PublicText | map line 10 has the word "teaching" |
| K9 | sub-test reference `...NilPrecommit/y` | TestSpecMap_References | map line 33: test reference ...: is a sub-test reference; only a top-level test function can be named |
| K10 | TLA+ tag `v0.38.x` | TestSpecMap_TLA | TLA+ link ".../blob/v0.38.x/...": want ...v<major>.<minor>.<patch>... |
| K11 | test `e2e:TestDemoSmoke` (file with `//go:build e2e`) | TestSpecMap_References | map line 33: test reference "e2e:TestDemoSmoke": test TestDemoSmoke is in e2e/demo_test.go, which has a build constraint |
| K12 | kind of line 10 changed to `state` | TestSpecMap_LineTable | line table row "10" (map line 27): kind "state" for line 10, want rule |
| K13 | remove the `valid` row of the external function table | TestSpecMap_ExternalFunctions | the external function table has no row for "valid" |
| K14 | empty description of row 44-46 | TestSpecMap_LineTable | line table row "44-46" (map line 33): the description is empty |
| K15 | remove the test references of row 44-46 | TestSpecMap_LineTable | line table row "44-46" (map line 33): a rule row has no test reference |
| K16 | remove the code references of the state row 8-9 | TestSpecMap_LineTable | line table row "8-9" (map line 26): a state row has no code reference |
| K17 | add a 64-character hex string | TestSpecMap_PublicText | map line 10 has a hex string of 64 characters |
| K18 | remove the version from `arXiv:1807.04938v3` in Sources | TestSpecMap_Sources | the arXiv ID "1807.04938" has no version (write 1807.04938v<k>) |
| K19 | TLA+ file name `Tendermint_004_draft.tla` | TestSpecMap_TLA | TLA+ link ".../Tendermint_004_draft.tla": want ...TendermintAcc_004_draft.tla |
| K20 | identifier `Machine.roundX` in the TLA+ name map | TestSpecMap_References | map line 158: code reference ...consensus.go:Machine.roundX: identifier "Machine.roundX" is not declared |
