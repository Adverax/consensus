# Evidence summary, round 2 (task readme)

Source: `proven/tasks/readme/evidence.json`. Logs are in `proven/tasks/readme/evidence/`. Candidate in the record: 3363afaeecc23723b2256d8eb7887b0fa54133de. Base in the record: 1d7e553.

"Same code" = `git diff --stat <commit> 3363afa -- . ':!proven'` is empty.

| id | kind | step | command | commit | exit | log | duration_ms | same code as 3363afa |
|---|---|---|---|---|---|---|---|---|
| BASE | baseline | - | `go test -race ./...` | cf0173c | 0 | evidence/BASE.log | 6008 | no (diff: README.md, docs/readme_test.go; this is the baseline run. `git diff --stat 1d7e553 cf0173c -- . ':!proven'` is empty, so cf0173c has the same code as the base) |
| SIM-1 | check | - | `go run -buildvcs=true ./cmd/sim -seed 42 -scenario sf1-equivocating-proposer` | 3363afa | 0 | evidence/SIM-1.log | 488 | yes (same commit) |
| SIM-2 | check | - | `go run -buildvcs=true ./cmd/sim -seed 42 -scenario sf2-double-vote` | 3363afa | 0 | evidence/SIM-2.log | 386 | yes |
| SIM-3 | check | - | `go run -buildvcs=true ./cmd/sim -seed 42 -scenario sf3-silent` | 3363afa | 0 | evidence/SIM-3.log | 161 | yes |
| SIM-4 | check | - | `go run -buildvcs=true ./cmd/sim -seed 42 -scenario sf4-bad-signatures` | 3363afa | 0 | evidence/SIM-4.log | 177 | yes |
| SIM-5 | check | - | `go run -buildvcs=true ./cmd/sim -seed 42 -scenario sf5-partition` | 3363afa | 0 | evidence/SIM-5.log | 164 | yes |
| SIM-6 | check | - | `go run -buildvcs=true ./cmd/sim -seed 42 -scenario sf6-crash-restart` | 3363afa | 0 | evidence/SIM-6.log | 298 | yes |
| LINKS | check | - | `git ls-files --error-unmatch docs/spec-map.md proven/architecture LICENSE` | 3363afa | 0 | evidence/LINKS.log | 8 | yes |
| SCOPE | check | - | `git diff --name-only 1d7e553 3363afa` | 3363afa | 0 | evidence/SCOPE.log | 9 | yes |
| DOCS | check | - | `go test -race -count=1 ./docs/` | 3363afa | 0 | evidence/DOCS.log | 1630 | yes |
| REG.static | full-regression | static | `make check` | 3363afa | 0 | evidence/REG.static.log | 967 | yes |
| REG.vuln | full-regression | vuln | `make vuln` | 3363afa | 0 | evidence/REG.vuln.log | 1581 | yes |
| REG.secrets | full-regression | secrets | `make secrets` | 3363afa | 0 | evidence/REG.secrets.log | 7506 | yes |
| REG.test-race | full-regression | test-race | `go test -race ./...` | 3363afa | 0 | evidence/REG.test-race.log | 2414 | yes |
| REG.test-linux | full-regression | test-linux | `make test-linux` | 3363afa | 0 | evidence/REG.test-linux.log | 264962 | yes |
| REG.sim-full | full-regression | sim-full | `make sim-full` | 3363afa | 0 | evidence/REG.sim-full.log | 10044 | yes |
| REG.fuzz | full-regression | fuzz | `make fuzz FUZZTIME=30s` | 3363afa | 0 | evidence/REG.fuzz.log | 585625 | yes |
| REG.demo-smoke | full-regression | demo-smoke | `make demo-smoke` | 3363afa | 0 | evidence/REG.demo-smoke.log | 154300 | yes |
| REG.compose-smoke | full-regression | compose-smoke | `make compose-smoke` | 3363afa | 0 | evidence/REG.compose-smoke.log | 74446 | yes |

Items: 19 (1 baseline, 9 check, 9 full-regression). All exit 0. Commit of every item except BASE is 3363afaeecc23723b2256d8eb7887b0fa54133de.

## Record fields

- review: verdict CHANGES_REQUIRED, commit ab41b4a9ea3471818ed088ed9dd745904ff49424, round 1, open blocker 0, major 1.
- contract revision 4, approval "mandate r10".

## evidence-notes

- `proven/tasks/readme/evidence-notes/mutants.md`: 48 mutant rows (K1..K48); line 7 says "48 of 48 detected". All 48 rows name candidate 3363afa (0 rows name ab41b4a). Rows that say not detected: 0.
- `proven/tasks/readme/evidence-notes/repro-r1.md`: exists (2671 bytes).
