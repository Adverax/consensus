# Recorded checks of vote-conflicts (from proven/tasks/vote-conflicts/evidence.json)

Candidate: 1991146d5fc0532fae1fa9e10fff2d3b3ebeded7 (tree 656324be65527cd66dcfaec8c071577540f3b72c). Base: 55463b6e9d072aeb4caddaedb82d96b7a5b59542.
Regression items ran on ac694114cd1054d4aaa68a51a491c055799bd9a3 (HEAD; differs from the candidate only in `proven/`). Log paths are relative to the repository root.
All logs: proven/tasks/vote-conflicts/evidence/<ID>.log, or <ID>.<step>.log is not used: the file name is the ID plus `.log`.

| ID | Kind | Step | Commit | Exit | Duration ms | Command | Log |
|---|---|---|---|---|---|---|---|
| BASE | baseline | | 7b9824c (baseline run, recorded earlier) | 0 | 2048 | `go test -race ./...` | proven/tasks/vote-conflicts/evidence/BASE.log |
| BASE.sim | baseline | | 7b9824c | 0 | 1497 | `go run ./.demo/simdigest` | proven/tasks/vote-conflicts/evidence/BASE.sim.log |
| C.test-race | check | | 1991146 | 0 | 78361 | `go test -race -count=1 ./...` | proven/tasks/vote-conflicts/evidence/C.test-race.log |
| C.check | check | | 1991146 | 0 | 519 | `make check` | proven/tasks/vote-conflicts/evidence/C.check.log |
| C.ac12 | check | | 1991146 | 0 | 2052 | `go run ./.demo/simdigest` | proven/tasks/vote-conflicts/evidence/C.ac12.log |
| C.ac12.cmp | check | | 1991146 | 0 | 10 | `git diff --no-index --exit-code --stat bin/base-digests.txt bin/cand-digests.txt` | proven/tasks/vote-conflicts/evidence/C.ac12.cmp.log |
| C.ac12.s42a | check | | 1991146 | 0 | 538 | `go run -buildvcs=true ./cmd/sim -seed 42` | proven/tasks/vote-conflicts/evidence/C.ac12.s42a.log |
| C.ac12.s42b | check | | 1991146 | 0 | 266 | `go run -buildvcs=true ./cmd/sim -seed 42` | proven/tasks/vote-conflicts/evidence/C.ac12.s42b.log |
| C.ac12.s42cmp | check | | 1991146 | 0 | 8 | `git diff --no-index --exit-code --stat` of the two s42 logs | proven/tasks/vote-conflicts/evidence/C.ac12.s42cmp.log |
| C.fuzz | check | | 1991146 | 0 | 460359 | `make fuzz FUZZTIME=30s` | proven/tasks/vote-conflicts/evidence/C.fuzz.log |
| C.scope | check | | 1991146 | 0 | 10 | `git diff --exit-code --stat 55463b6 HEAD -- . ':!proven' ':!internal/consensus'` | proven/tasks/vote-conflicts/evidence/C.scope.log |
| C.mutants | check | | 1991146 | 0 | 9 | `git diff --exit-code -- internal/consensus` | proven/tasks/vote-conflicts/evidence/C.mutants.log |
| REG.static | full-regression | static | ac69411 | 0 | 820 | `make check` | proven/tasks/vote-conflicts/evidence/REG.static.log |
| REG.vuln | full-regression | vuln | ac69411 | 0 | 1863 | `make vuln` | proven/tasks/vote-conflicts/evidence/REG.vuln.log |
| REG.secrets | full-regression | secrets | ac69411 | 0 | 1267 | `make secrets` | proven/tasks/vote-conflicts/evidence/REG.secrets.log |
| REG.test-race | full-regression | test-race | ac69411 | 0 | 77160 | `go test -race ./...` | proven/tasks/vote-conflicts/evidence/REG.test-race.log |
| REG.test-linux | full-regression | test-linux | ac69411 | 0 | 81533 | `make test-linux` | proven/tasks/vote-conflicts/evidence/REG.test-linux.log |
| REG.sim-full | full-regression | sim-full | ac69411 | 0 | 2045 | `make sim-full` | proven/tasks/vote-conflicts/evidence/REG.sim-full.log |
| REG.fuzz | full-regression | fuzz | ac69411 | 0 | 459487 | `make fuzz FUZZTIME=30s` | proven/tasks/vote-conflicts/evidence/REG.fuzz.log |
| REG.demo-smoke | full-regression | demo-smoke | ac69411 | 0 | 8530 | the table command for demo-smoke (profile, Regression steps) | proven/tasks/vote-conflicts/evidence/REG.demo-smoke.log |
| REG.compose-smoke | full-regression | compose-smoke | ac69411 | 0 | 7974 | the table command for compose-smoke (profile, Regression steps) | proven/tasks/vote-conflicts/evidence/REG.compose-smoke.log |

Notes (facts):
- The BASE items record commit 7b9824c, not the base 55463b6. `proven-check task vote-conflicts --gate review` accepts them (exit 0).
- Other files in the evidence directory that evidence.json does not list: mutants.md, test-changes.md.
- Regression result: `proven-check regress vote-conflicts` finished with exit 0 (9 steps recorded above, all exit 0). The run was moved to the background by the tool after 600 s; it was not started a second time.
- The `proven-check task vote-conflicts --gate review` result before the commit of this package: `PASS (0 fail, 0 warn)`, exit 0.
