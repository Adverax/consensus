# AC-07 mutants, repair round 2

Base: code commit f95c7a4, temporary detached worktree `bin/smtf-mut2`. Each mutant was made with an Edit on `docs/spec-map.md`, tested with `go test -count=1 ./docs/`, and restored with a reverse Edit. `git diff --stat` was empty after each restore. Nothing was committed there.

| Mutant | Change | Result | Detector |
|---|---|---|---|
| T18 | bullet `- Release gate: the owner checks the names.` | FAIL | TestSpecMap_TLA, "release gate" |
| T19 | sentence `nothing here is verified against the file.` (lower case) | FAIL | TestSpecMap_TLA, "Nothing here is verified" |
| T20 | `The owner checks it at the release` + newline + `  gate.` (continuation line) | FAIL | TestSpecMap_TLA, "release gate" |
| T8 | `Nothing here is verified against the file.` | FAIL | TestSpecMap_TLA, "Nothing here is verified" |
| T16 | `The owner checks them at the release gate.` | FAIL | TestSpecMap_TLA, "release gate" |
| T17 | `See MessageProcessing.` in a bullet | FAIL | TestSpecMap_TLA, "MessageProcessing" |
| Control | candidate, no change | PASS | `ok github.com/adverax/consensus/docs` |

## Raw output

T18:
```
--- FAIL: TestSpecMap_TLA (0.00s)
    specmap_test.go:704: the TLA+ section has the text "release gate", which the check of 2026-12-14 removed
FAIL
FAIL	github.com/adverax/consensus/docs	0.216s
FAIL
```

T19:
```
--- FAIL: TestSpecMap_TLA (0.00s)
    specmap_test.go:704: the TLA+ section has the text "Nothing here is verified", which the check of 2026-12-14 removed
FAIL
FAIL	github.com/adverax/consensus/docs	0.099s
FAIL
```

T20:
```
--- FAIL: TestSpecMap_TLA (0.00s)
    specmap_test.go:704: the TLA+ section has the text "release gate", which the check of 2026-12-14 removed
FAIL
FAIL	github.com/adverax/consensus/docs	0.101s
FAIL
```

T8:
```
--- FAIL: TestSpecMap_TLA (0.00s)
    specmap_test.go:704: the TLA+ section has the text "Nothing here is verified", which the check of 2026-12-14 removed
FAIL
FAIL	github.com/adverax/consensus/docs	0.101s
FAIL
```

T16:
```
--- FAIL: TestSpecMap_TLA (0.00s)
    specmap_test.go:704: the TLA+ section has the text "release gate", which the check of 2026-12-14 removed
FAIL
FAIL	github.com/adverax/consensus/docs	0.098s
FAIL
```

T17:
```
--- FAIL: TestSpecMap_TLA (0.00s)
    specmap_test.go:704: the TLA+ section has the text "MessageProcessing", which the check of 2026-12-14 removed
FAIL
FAIL	github.com/adverax/consensus/docs	0.101s
FAIL
```

Control:
```
ok  	github.com/adverax/consensus/docs	0.117s
```
