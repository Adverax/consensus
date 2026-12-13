# Evidence summary (task readme, review round 1)

Draft by the clerk. Source: `proven/tasks/readme/evidence.json` (schema 1, recorder `proven-check` for each item). No check was run again. Environment of each run: the checkout `/Users/romanmiakotin/factory/consensus`, as recorded by `proven-check`; `evidence.json` has no more environment fields. Log paths are relative to the checkout. Candidate in the record: commit ab41b4a9ea3471818ed088ed9dd745904ff49424, tree 2fa7305e5b66e11dc93997173218c7019de75efb. Base: 1d7e553bfd030d48f0054f4f99d971e5cc2a3c98.

"Code = ab41b4a" means: the item commit is ab41b4a, or `git diff --stat <commit> ab41b4a -- . ':!proven'` is empty.

| ID | Kind | Step | Command | Commit | Exit | Log | Duration (ms) | Code = ab41b4a |
|---|---|---|---|---|---|---|---|---|
| BASE | baseline | | `go test -race ./...` | cf0173c | 0 | `proven/tasks/readme/evidence/BASE.log` | 6008 | No. The item is a baseline: cf0173c has the same code as the base 1d7e553 (`git diff --stat cf0173c 1d7e553 -- . ':!proven'` is empty; the trees differ only in `proven/`) |
| SIM-1 | check | | `go run -buildvcs=true ./cmd/sim -seed 42 -scenario sf1-equivocating-proposer` | ab41b4a | 0 | `proven/tasks/readme/evidence/SIM-1.log` | 647 | Yes |
| SIM-2 | check | | `go run -buildvcs=true ./cmd/sim -seed 42 -scenario sf2-double-vote` | ab41b4a | 0 | `proven/tasks/readme/evidence/SIM-2.log` | 342 | Yes |
| SIM-3 | check | | `go run -buildvcs=true ./cmd/sim -seed 42 -scenario sf3-silent` | ab41b4a | 0 | `proven/tasks/readme/evidence/SIM-3.log` | 264 | Yes |
| SIM-4 | check | | `go run -buildvcs=true ./cmd/sim -seed 42 -scenario sf4-bad-signatures` | ab41b4a | 0 | `proven/tasks/readme/evidence/SIM-4.log` | 301 | Yes |
| SIM-5 | check | | `go run -buildvcs=true ./cmd/sim -seed 42 -scenario sf5-partition` | ab41b4a | 0 | `proven/tasks/readme/evidence/SIM-5.log` | 268 | Yes |
| SIM-6 | check | | `go run -buildvcs=true ./cmd/sim -seed 42 -scenario sf6-crash-restart` | ab41b4a | 0 | `proven/tasks/readme/evidence/SIM-6.log` | 477 | Yes |
| LINKS | check | | `git ls-files --error-unmatch docs/spec-map.md proven/architecture LICENSE` | ab41b4a | 0 | `proven/tasks/readme/evidence/LINKS.log` | 14 | Yes |
| SCOPE | check | | `git diff --name-only 1d7e553 ab41b4a` | ab41b4a | 0 | `proven/tasks/readme/evidence/SCOPE.log` | 20 | Yes |
| DOCS | check | | `go test -race -count=1 ./docs/` | ab41b4a | 0 | `proven/tasks/readme/evidence/DOCS.log` | 1687 | Yes |
| REG.static | full-regression | static | `make check` | ab41b4a | 0 | `proven/tasks/readme/evidence/REG.static.log` | 1523 | Yes |
| REG.vuln | full-regression | vuln | `make vuln` | ab41b4a | 0 | `proven/tasks/readme/evidence/REG.vuln.log` | 1769 | Yes |
| REG.secrets | full-regression | secrets | `make secrets` | ab41b4a | 0 | `proven/tasks/readme/evidence/REG.secrets.log` | 17208 | Yes |
| REG.test-race | full-regression | test-race | `go test -race ./...` | ab41b4a | 0 | `proven/tasks/readme/evidence/REG.test-race.log` | 3239 | Yes |
| REG.test-linux | full-regression | test-linux | `make test-linux` | ab41b4a | 0 | `proven/tasks/readme/evidence/REG.test-linux.log` | 303918 | Yes |
| REG.sim-full | full-regression | sim-full | `make sim-full` | ab41b4a | 0 | `proven/tasks/readme/evidence/REG.sim-full.log` | 10926 | Yes |
| REG.fuzz | full-regression | fuzz | `make fuzz FUZZTIME=30s` | ab41b4a | 0 | `proven/tasks/readme/evidence/REG.fuzz.log` | 597007 | Yes |
| REG.demo-smoke | full-regression | demo-smoke | `make demo-smoke` | ab41b4a | 0 | `proven/tasks/readme/evidence/REG.demo-smoke.log` | 163191 | Yes |
| REG.compose-smoke | full-regression | compose-smoke | `make compose-smoke` | ab41b4a | 0 | `proven/tasks/readme/evidence/REG.compose-smoke.log` | 79100 | Yes |

Counts: 19 items; 1 baseline, 9 check, 9 full-regression; exit 0 for each; no accepted failure. `proven/tasks/readme/runs.jsonl` has 19 lines. Log sha256 values are in `evidence.json` (field `log_sha256`).

Observed values in the logs (from the recorded text, not interpreted):
- SIM-1..SIM-6 each have one line `PASS seed=42 scenario=<name> heights=[...] events=<n> digest=<hex>`; SIM-1 shows `heights=[10 10 9 10]`; SIM-6 shows `heights=[100 100 100 100]`; the others show `heights=[10 10 10 10]`.
- REG.sim-full last line: `1000 seeds, 2836713 events (mean 2836 per seed), exit 0`.

## Mutants

Path: `proven/tasks/readme/evidence-notes/mutants.md` (51 lines).
- Rows `K1`..`K43`: 43 rows. Each row names a failed test and a message; no row is without a failed test. Result line of the file (word for word): "Result: 43 of 43 detected; no check was added because of a mutant."
- Candidate column: 43 rows name `bcd7944`; the row K16 reads "bcd7944, again ab41b4a". The file says: "ab41b4a (final; the later commit changed one bullet of the README and the message logic of `TestReadme_NoPerformanceFigure`; K16 was run again on it)".
- `git diff --stat bcd7944 ab41b4a -- . ':!proven'`: `README.md` (5 lines changed), `docs/readme_test.go` (5 lines changed).
