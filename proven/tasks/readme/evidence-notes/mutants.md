# Mutants K1..K48 (AC-10, A-07)

Candidate: 3363afa (the repair of code review round 1, RM-R1-01..07). All 48 mutants ran on this candidate. This replaces the earlier note for candidate ab41b4a (RM-R1-08).

Method: four detached worktrees `.claude/worktrees/readme-mut`, `readme-mut2`, `readme-mut3`, `readme-mut4`, each switched with `git switch --detach 3363afa`. `git status --short` was empty in each before the first mutant and after the last one. Each mutant was one Edit (or the stated Edits) of the worktree, then `go test -count=1 -run TestReadme ./docs/` from inside the worktree, then the reverse Edit. One `git diff --numstat` per run showed that only the mutant was present. Nothing was committed. In `readme-mut4` two ignored scratch files exist (`.demo/genesis.json`, `docs/description.md`) so that the .gitignore rule runs on paths that exist (K25, K34); Git ignores them. The README text of the candidate had no unmutated failure (`go test -count=1 -run TestReadme ./docs/` passes in each worktree after the last undo).

Result: 48 of 48 detected. No check was added because of a mutant on this candidate (K44..K48 were detected by the repairs of RM-R1-01, -02, -05; see `repro-r1.md`).

| ID | Edit | Failed test | Message (excerpt) | Candidate |
|---|---|---|---|---|
| K1 | remove `## Limits` | TestReadme_Sections, TestReadme_Limits | the level-2 section "Limits" is missing | 3363afa |
| K2 | swap the headings Limits and Out of scope (two edits) | TestReadme_Sections, TestReadme_Limits | the section "Out of scope" is out of order; "Limits": the text "not a goal" is missing | 3363afa |
| K3 | `sf2-double-vote` to `sf2-double-votes` (all places) | TestReadme_Scenarios | names the scenario "sf2-double-votes", which is not a scenario name constant in internal/sim | 3363afa |
| K4 | `-scenario sf3-silent` to `-scenario` | TestReadme_Scenarios | has -scenario with no name | 3363afa |
| K5 | remove the item "BLS aggregation" | TestReadme_Limits | "Out of scope": it has 6 list items, want 7; the text "BLS" is missing | 3363afa |
| K6 | add the word "teaching" | TestReadme_PublicText | the word "teaching", which a public document of this project must not have | 3363afa |
| K7 | add a Cyrillic word | TestReadme_PublicText | README line 5: a Cyrillic letter | 3363afa |
| K8 | add a 64-hex string | TestReadme_PublicText | a hex string of 64 characters | 3363afa |
| K9 | add a link to `docs/design.md` | TestReadme_Links | the link "docs/design.md" does not resolve to a file or a directory of the repository | 3363afa |
| K10 | add a badge image (`![b](badge.svg)`) | TestReadme_PublicText, TestReadme_Links | an image (![ ... or <img) or a badge | 3363afa |
| K11 | remove `internal/wal` from the diagram | TestReadme_Architecture | the diagram does not name internal/wal by its full path | 3363afa |
| K12 | `equivocation_detected` to `equivocation` (all places) | TestReadme_RunCluster, TestReadme_Commands | the string "equivocation_detected" is missing; the log search names the event "equivocation", which is not an event value in internal/node | 3363afa |
| K13 | remove the `docs/spec-map.md` link | TestReadme_Architecture | it has no link to docs/spec-map.md | 3363afa |
| K14 | exit text "2 usage or internal error" to "2 usage" | TestReadme_Scenarios | the exit-code text ... is missing | 3363afa |
| K15 | remove `100 committed heights` | TestReadme_Limits | the text "100 committed heights" is missing | 3363afa |
| K16 | add "about 500 tx/s" | TestReadme_NoPerformanceFigure | README line 227: a performance figure "500 tx/s" | 3363afa |
| K17 | remove the `LICENSE` link | TestReadme_PublicText | no link to LICENSE | 3363afa |
| K18 | `make demo` to `make demo-smoke` in the Run a cluster block | TestReadme_RunCluster | the command "make demo" is missing | 3363afa |
| K19 | remove `data directory` (Limits) | TestReadme_Limits | the text "data directory" is missing | 3363afa |
| K20 | remove `not a goal` | TestReadme_Limits | the text "not a goal" is missing | 3363afa |
| K21 | `docker compose up --build` to `docker compose up` | TestReadme_RunCluster | the command "docker compose up --build" is missing | 3363afa |
| K22 | remove `fsync` from "Fault model" | TestReadme_FaultModel | the word "fsync" is missing | 3363afa |
| K23 | add a second fenced block to "Architecture" | TestReadme_Architecture | it has 2 fenced code blocks, want exactly one | 3363afa |
| K24 | add `--genesis-file a.json` to `evidence verify` | TestReadme_Commands | the flag --genesis-file is not in the usage line | 3363afa |
| K25 | add a link to `.demo/genesis.json` (file present, ignored) | TestReadme_Links | the link ".demo/genesis.json" is an ignored path (.gitignore pattern "/.demo/") | 3363afa |
| K26 | add `/Users/x/` | TestReadme_PublicText | the local absolute path "/Users/" | 3363afa |
| K27 | add the word `CI` | TestReadme_PublicText | README line 274: the word CI | 3363afa |
| K28 | remove `Apache-2.0` | TestReadme_PublicText | the license name Apache-2.0 is missing | 3363afa |
| K29 | add the line `-----BEGIN PRIVATE KEY-----` | TestReadme_PublicText | a line that starts with -----BEGIN (a key) | 3363afa |
| K30 | real `## Limits` heading replaced by a copy in a fenced block | TestReadme_Sections, TestReadme_Limits | the level-2 section "Limits" is missing | 3363afa |
| K31 | `bin/consensusctl get` without a key | TestReadme_Commands | it has 0 positional arguments, the usage line ... has 1 | 3363afa |
| K32 | add `--rate 5` to `bin/consensusctl put` | TestReadme_Commands | the flag --rate is not in the usage line | 3363afa |
| K33 | remove `internal/sim` from the diagram (keep `internal/sim/runner`) | TestReadme_Architecture | the diagram does not name internal/sim by its full path | 3363afa |
| K34 | add a link to `docs/description.md` (file present, ignored) | TestReadme_Links | is an ignored path (.gitignore pattern "docs/description.md") | 3363afa |
| K35 | add the command `make tests` | TestReadme_Commands | names the make target "tests", which the Makefile does not declare | 3363afa |
| K36 | in a worktree, `"decided"` to `"decided_block"` in `internal/node/node.go` | TestReadme_RunCluster, TestReadme_Commands | "decided" is not a value of the event attribute of a log line in internal/node | 3363afa |
| K37 | add the path `internal/foo` to "Architecture" | TestReadme_Architecture | it names internal/foo, which is not a directory of the repository | 3363afa |
| K38 | remove the `bin/consensusctl evidence verify` command | TestReadme_RunCluster | no command starts with "bin/consensusctl evidence verify" | 3363afa |
| K39 | remove the two `curl` commands | TestReadme_RunCluster | no curl command to http://127.0.0.1:27000/status | 3363afa |
| K40 | remove `GST` (all places) | TestReadme_FaultModel | the word "GST" is missing | 3363afa |
| K41 | remove `demo interface` | TestReadme_Limits | the text "demo interface" is missing | 3363afa |
| K42 | add `--adress 127.0.0.1:27001` to `evidence list ... > file` | TestReadme_Commands | the flag --adress is not in the usage line | 3363afa |
| K43 | remove `inbound connections` (two places) | TestReadme_Limits | the text "inbound connections" is missing | 3363afa |
| K44 | remove `--genesis .demo/genesis.json` from the `evidence verify` command | TestReadme_Commands | the required flag --genesis of the usage line "consensusctl evidence verify --genesis <file> <evidence.json>" is missing | 3363afa |
| K45 | add `go run -buildvcs=true ./cmd/sim -seed 7 -scenario sf2-double-votes \| grep -E 'PASS\|FAIL'` to the scenario block | TestReadme_Scenarios | README line 204: names the scenario "sf2-double-votes", which is not a scenario name constant in internal/sim | 3363afa |
| K46 | a four-backtick block that holds a three-backtick line and a `## Limits` line, real heading removed | TestReadme_Sections, TestReadme_Limits | the level-2 section "Limits" is missing | 3363afa |
| K47 | add `[d](docs/design.md 'title')` | TestReadme_Links | the link "docs/design.md" does not resolve to a file or a directory of the repository | 3363afa |
| K48 | add `<img src="x.svg">` | TestReadme_PublicText | an image (![ ... or <img) or a badge | 3363afa |

Notes:
- Mutants that name a text with more than one place in the README (K3, K12, K40, K43) were applied to all places; one place alone is not found by the string checks (the other place stays). The log search rule (`"event":"..."` must be an event value in `internal/node`) finds a rename of one place only.
- K19 changes the "Limits" bullet; the sentence of "Fault model" keeps `data directory` (the check reads the section "Limits").
- K36 is found by the same two tests as K12, because the event values come from the non-test Go files of `internal/node`.
- K10 is found by two tests: the image rule, and the link rule (the target `badge.svg` does not exist).
- K46 is a block of four backticks that holds a line of three backticks. The earlier fence rule closed the block at the inner line, so the heading in the block counted as a real heading (see `repro-r1.md`).
