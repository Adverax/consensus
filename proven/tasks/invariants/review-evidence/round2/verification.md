# Verification items, round 2

Source: `proven/tasks/invariants/evidence.json` and `proven/tasks/invariants/runs.jsonl`. All logs are in `proven/tasks/invariants/evidence/`. "Code identity" is the commit that the recorder wrote. For items on e9eb0c5, the executable code is the code of a848662 (`git diff a848662 HEAD -- . ':!proven'` is empty; see identity.md).

| ID | Kind | Step | Exit | duration_ms | Code identity | Log |
|---|---|---|---|---|---|---|
| BASE-test-race | baseline | - | 0 | 162936 | c0619527b66c | evidence/BASE-test-race.log |
| BASE-quick | baseline | - | 0 | 2914 | c0619527b66c | evidence/BASE-quick.log |
| BASE-sim-full | baseline | - | 0 | 1956 | c0619527b66c | evidence/BASE-sim-full.log |
| BASE-ac06b-third | baseline | - | 0 | 946 | manifest sha256:df5b50aca2be (not a commit) | evidence/BASE-ac06b-third.log |
| BASE-sim-test-race | baseline | - | 0 | 189687 | 970c7b093b80 | evidence/BASE-sim-test-race.log |
| CAND-sim-test-race | check | - | 0 | 203243 | e9eb0c5b286f | evidence/CAND-sim-test-race.log |
| CAND-test-race | check | - | 0 | 202727 | e9eb0c5b286f | evidence/CAND-test-race.log |
| CAND-quick | check | - | 0 | 3321 | e9eb0c5b286f | evidence/CAND-quick.log |
| CAND-check | check | - | 0 | 1126 | e9eb0c5b286f | evidence/CAND-check.log |
| CAND-seed42 | check | - | 0 | 468 | e9eb0c5b286f | evidence/CAND-seed42.log |
| CAND-golden-diff | check | - | 0 | 12 | e9eb0c5b286f | evidence/CAND-golden-diff.log |
| CAND-sim-full | check | - | 0 | 1788 | e9eb0c5b286f | evidence/CAND-sim-full.log |
| CAND-ac06a-table | check | - | 0 | 695 | e9eb0c5b286f | evidence/CAND-ac06a-table.log |
| CAND-liveness-attribution | check | - | 0 | 141390 | e9eb0c5b286f | evidence/CAND-liveness-attribution.log |
| CAND-fullmode-ratio | check | - | 0 | 15552 | e9eb0c5b286f | evidence/CAND-fullmode-ratio.log |
| CAND-ac06e | check | - | 0 | 918 | e9eb0c5b286f | evidence/CAND-ac06e.log |
| CAND-ac06i | check | - | 0 | 326 | e9eb0c5b286f | evidence/CAND-ac06i.log |
| REG.static | full-regression | static | 0 | 796 | e9eb0c5b286f | evidence/REG.static.log |
| REG.vuln | full-regression | vuln | 0 | 1643 | e9eb0c5b286f | evidence/REG.vuln.log |
| REG.secrets | full-regression | secrets | 0 | 4211 | e9eb0c5b286f | evidence/REG.secrets.log |
| REG.test-race | full-regression | test-race | 0 | 197989 | e9eb0c5b286f | evidence/REG.test-race.log |
| REG.test-linux | full-regression | test-linux | 0 | 243519 | e9eb0c5b286f | evidence/REG.test-linux.log |
| REG.sim-full | full-regression | sim-full | 0 | 4867 | e9eb0c5b286f | evidence/REG.sim-full.log |
| REG.fuzz | full-regression | fuzz | 0 | 560914 | e9eb0c5b286f | evidence/REG.fuzz.log |
| REG.demo-smoke | full-regression | demo-smoke | 0 | 21761 | e9eb0c5b286f | evidence/REG.demo-smoke.log |
| REG.compose-smoke | full-regression | compose-smoke | 0 | 10244 | e9eb0c5b286f | evidence/REG.compose-smoke.log |

## AC-11 paired timing (internal/sim, `go test -race -count=1 ./internal/sim/...`)

| Run | duration_ms (recorder) | `ok ... internal/sim` line in the log |
|---|---|---|
| BASE-sim-test-race (970c7b0) | 189687 | `ok  	github.com/adverax/consensus/internal/sim	189.222s` |
| CAND-sim-test-race (code a848662) | 203243 | `ok  	github.com/adverax/consensus/internal/sim	202.212s` |

Candidate minus base: 13556 ms by the recorder; 12.990 s by the `ok` lines. One pair was run. An earlier base run with the same ID (177541 ms) stays as a line in `runs.jsonl`.

## Regression steps
The nine steps ran one at a time with `proven-check regress invariants --step <name>`, in the order of the table. Each one has exit 0.

## Pointers
- `proven/tasks/invariants/evidence-notes/ac-evidence.md`
- `proven/tasks/invariants/evidence-notes/mutants.md`
- `proven/tasks/invariants/evidence-notes/mutants/` (38 files: logs and patches of the mutants)
- `proven/tasks/invariants/evidence-notes/base-ac06b-third_test.go.txt` (test source of BASE-ac06b-third)
- Round 1 notes: `proven/tasks/invariants/evidence-notes/round1`
