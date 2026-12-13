# Mutants K1..K43 (AC-10, A-07)

Method: four detached worktrees `.claude/worktrees/readme-mut`, `readme-mut2`, `readme-mut3`, `readme-mut4` at the first candidate bcd7944 (the work is parallel across worktrees; each worktree held one mutant at a time). Each mutant was one Edit of the worktree, then `go test -count=1 -run TestReadme ./docs/`, then the reverse Edit. After each round `git status --short` was empty in each worktree. Nothing was committed. In `readme-mut4` two ignored scratch files exist (`.demo/genesis.json`, `docs/description.md`) so that the .gitignore rule runs on paths that exist (K25, K34); Git ignores them.

Candidates: bcd7944 (first; all 43 mutants), ab41b4a (final; the later commit changed one bullet of the README and the message logic of `TestReadme_NoPerformanceFigure`; K16 was run again on it). Result: 43 of 43 detected; no check was added because of a mutant.

| ID | Edit | Failed test | Message (excerpt) | Candidate |
|---|---|---|---|---|
| K1 | remove `## Limits` | TestReadme_Sections, TestReadme_Limits | the level-2 section "Limits" is missing | bcd7944 |
| K2 | swap the headings Limits and Out of scope (two edits) | TestReadme_Sections, TestReadme_Limits | the section "Out of scope" is out of order; "Limits": the text "not a goal" is missing | bcd7944 |
| K3 | `sf2-double-vote` to `sf2-double-votes` (all places) | TestReadme_Scenarios | names the scenario "sf2-double-votes", which is not a scenario name constant in internal/sim | bcd7944 |
| K4 | `-scenario sf3-silent` to `-scenario` | TestReadme_Scenarios | has -scenario with no name; no command of the form ... sf3-silent | bcd7944 |
| K5 | remove the item "BLS aggregation" | TestReadme_Limits | "Out of scope": it has 6 list items, want 7; the text "BLS" is missing | bcd7944 |
| K6 | add the word "teaching" | TestReadme_PublicText | the word "teaching", which a public document of this project must not have | bcd7944 |
| K7 | add a Cyrillic word | TestReadme_PublicText | README line 5: a Cyrillic letter | bcd7944 |
| K8 | add a 64-hex string | TestReadme_PublicText | a hex string of 64 characters | bcd7944 |
| K9 | add a link to `docs/design.md` | TestReadme_Links | the link "docs/design.md" does not resolve to a file or a directory of the repository | bcd7944 |
| K10 | add a badge image | TestReadme_PublicText | an image (![ ...) or a badge | bcd7944 |
| K11 | remove `internal/wal` from the diagram | TestReadme_Architecture | the diagram does not name internal/wal by its full path | bcd7944 |
| K12 | `equivocation_detected` to `equivocation` (all places) | TestReadme_RunCluster, TestReadme_Commands | the string "equivocation_detected" is missing; the log search names the event "equivocation", which is not an event value in internal/node | bcd7944 |
| K13 | remove the `docs/spec-map.md` link | TestReadme_Architecture | it has no link to docs/spec-map.md | bcd7944 |
| K14 | exit text "2 usage or internal error" to "2 usage" | TestReadme_Scenarios | the exit-code text ... is missing | bcd7944 |
| K15 | remove `100 committed heights` | TestReadme_Limits | the text "100 committed heights" is missing | bcd7944 |
| K16 | add "about 500 tx/s" | TestReadme_NoPerformanceFigure | README line 5: a performance figure "500 tx/s" | bcd7944, again ab41b4a |
| K17 | remove the `LICENSE` link | TestReadme_PublicText | no link to LICENSE | bcd7944 |
| K18 | `make demo` to `make demo-smoke` in the Run a cluster block | TestReadme_RunCluster | the command "make demo" is missing | bcd7944 |
| K19 | remove `data directory` | TestReadme_Limits | the text "data directory" is missing | bcd7944 |
| K20 | remove `not a goal` | TestReadme_Limits | the text "not a goal" is missing | bcd7944 |
| K21 | `docker compose up --build` to `docker compose up` | TestReadme_RunCluster | the command "docker compose up --build" is missing | bcd7944 |
| K22 | remove `fsync` from "Fault model" | TestReadme_FaultModel | the word "fsync" is missing | bcd7944 |
| K23 | add a second fenced block to "Architecture" | TestReadme_Architecture | it has 2 fenced code blocks, want exactly one | bcd7944 |
| K24 | add `--genesis-file` to `evidence verify` | TestReadme_Commands | the flag --genesis-file is not in the usage line | bcd7944 |
| K25 | add a link to `.demo/genesis.json` (file present, ignored) | TestReadme_Links | the link ".demo/genesis.json" is an ignored path (.gitignore pattern "/.demo/") | bcd7944 |
| K26 | add `/Users/x/` | TestReadme_PublicText | the local absolute path "/Users/" | bcd7944 |
| K27 | add the word `CI` | TestReadme_PublicText | README line 5: the word CI | bcd7944 |
| K28 | remove `Apache-2.0` | TestReadme_PublicText | the license name Apache-2.0 is missing | bcd7944 |
| K29 | add the line `-----BEGIN PRIVATE KEY-----` | TestReadme_PublicText | a line that starts with -----BEGIN (a key) | bcd7944 |
| K30 | real `## Limits` heading replaced by a copy in a fenced block | TestReadme_Sections, TestReadme_Limits | the level-2 section "Limits" is missing | bcd7944 |
| K31 | `bin/consensusctl get` without a key | TestReadme_Commands | it has 0 positional arguments, the usage line ... has 1 | bcd7944 |
| K32 | add `--rate 5` to `bin/consensusctl put` | TestReadme_Commands | the flag --rate is not in the usage line | bcd7944 |
| K33 | remove `internal/sim` from the diagram (keep `internal/sim/runner`) | TestReadme_Architecture | the diagram does not name internal/sim by its full path | bcd7944 |
| K34 | add a link to `docs/description.md` (file present, ignored) | TestReadme_Links | is an ignored path (.gitignore pattern "docs/description.md") | bcd7944 |
| K35 | add the command `make tests` | TestReadme_Commands | names the make target "tests", which the Makefile does not declare | bcd7944 |
| K36 | in a worktree, `"decided"` to `"decided_block"` in `internal/node/node.go` | TestReadme_RunCluster, TestReadme_Commands | "decided" is not a value of the event attribute of a log line in internal/node | bcd7944 |
| K37 | add the path `internal/foo` to "Architecture" | TestReadme_Architecture | it names internal/foo, which is not a directory of the repository | bcd7944 |
| K38 | remove the `evidence verify` command | TestReadme_RunCluster | no command starts with "bin/consensusctl evidence verify" | bcd7944 |
| K39 | remove the two `curl` commands | TestReadme_RunCluster | no curl command to http://127.0.0.1:27000/status | bcd7944 |
| K40 | remove `GST` (all places) | TestReadme_FaultModel | the word "GST" is missing | bcd7944 |
| K41 | remove `demo interface` | TestReadme_Limits | the text "demo interface" is missing | bcd7944 |
| K42 | add `--adress 127.0.0.1:27001` to `evidence list ... > file` | TestReadme_Commands | the flag --adress is not in the usage line | bcd7944 |
| K43 | remove `inbound connections` (two places) | TestReadme_Limits | the text "inbound connections" is missing | bcd7944 |

Notes:
- Mutants that name a text with more than one place in the README (K3, K12, K40, K43) were applied to all places; one place alone is not found by the string checks (the other place stays). The log search rule (`"event":"..."` must be an event value in `internal/node`) finds a rename of one place only.
- K36 is found by the same two tests as K12, because the event values come from the non-test Go files of `internal/node`.
