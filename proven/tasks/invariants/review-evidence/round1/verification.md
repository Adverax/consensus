# Verification: invariants, review round 1 (clerk draft)

Source: `proven/tasks/invariants/evidence.json`. Logs are in `proven/tasks/invariants/evidence/<id>.log`. Run times are also in `proven/tasks/invariants/runs.jsonl`. All items have exit 0. Short commit ids: C0 = c0619527b66c (baseline), R = 2687226 (26872269a5ac), E = 8ba631f4d339.

| id | kind | step | exit | duration_ms | ran on | log |
|---|---|---|---|---|---|---|
| BASE-test-race | baseline | | 0 | 162936 | C0 | `evidence/BASE-test-race.log` |
| BASE-sim-test-race | baseline | | 0 | 164421 | C0 | `evidence/BASE-sim-test-race.log` |
| BASE-quick | baseline | | 0 | 2914 | C0 | `evidence/BASE-quick.log` |
| BASE-sim-full | baseline | | 0 | 1956 | C0 | `evidence/BASE-sim-full.log` |
| CAND-liveness-attribution | check | | 0 | 133963 | R | `evidence/CAND-liveness-attribution.log` |
| CAND-fullmode-ratio | check | | 0 | 13660 | R | `evidence/CAND-fullmode-ratio.log` |
| CAND-test-race | check | | 0 | 181008 | E | `evidence/CAND-test-race.log` |
| CAND-sim-test-race | check | | 0 | 238527 | E | `evidence/CAND-sim-test-race.log` |
| CAND-quick | check | | 0 | 6451 | E | `evidence/CAND-quick.log` |
| CAND-check | check | | 0 | 1078 | E | `evidence/CAND-check.log` |
| CAND-seed42 | check | | 0 | 713 | E | `evidence/CAND-seed42.log` |
| CAND-golden-diff | check | | 0 | 21 | E | `evidence/CAND-golden-diff.log` |
| CAND-ac06a-table | check | | 0 | 931 | E | `evidence/CAND-ac06a-table.log` |
| CAND-sim-full | check | | 0 | 4378 | E | `evidence/CAND-sim-full.log` |
| REG.static | full-regression | static | 0 | 943 | E | `evidence/REG.static.log` |
| REG.vuln | full-regression | vuln | 0 | 1749 | E | `evidence/REG.vuln.log` |
| REG.secrets | full-regression | secrets | 0 | 6177 | E | `evidence/REG.secrets.log` |
| REG.test-race | full-regression | test-race | 0 | 442 | E | `evidence/REG.test-race.log` |
| REG.test-linux | full-regression | test-linux | 0 | 237881 | E | `evidence/REG.test-linux.log` |
| REG.sim-full | full-regression | sim-full | 0 | 1870 | E | `evidence/REG.sim-full.log` |
| REG.fuzz | full-regression | fuzz | 0 | 554704 | E | `evidence/REG.fuzz.log` |
| REG.demo-smoke | full-regression | demo-smoke | 0 | 32246 | E | `evidence/REG.demo-smoke.log` |
| REG.compose-smoke | full-regression | compose-smoke | 0 | 7278 | E | `evidence/REG.compose-smoke.log` |

## Observations of the recorder runs (facts, no interpretation)
- The code of E and of R is the same (diff outside `proven/` is empty), see `identity.md`.
- `CAND-test-race` and `REG.test-race` ran `go test -race ./...` with the Go test cache: in the log of `REG.test-race` (duration 442 ms) the packages can show `(cached)`; in `CAND-test-race` some packages show `(cached)` and `internal/sim` shows 180.396 s.
- `CAND-check` (1078 ms) and `REG.static` (943 ms) are `make check`; the log of `CAND-check` has the last lines `go vet -tags e2e ./...` and `staticcheck -tags e2e ./...`.
- `CAND-sim-test-race` is 238.5 s against 164.4 s for `BASE-sim-test-race` (difference 74.1 s; AC-11 limit 90 s).

## Evidence notes
- `proven/tasks/invariants/evidence-notes/ac-evidence.md`: test for each AC-01..AC-12, AC-06 (a) table, full-mode ratio, liveness attribution, AC-11 durations.
- `proven/tasks/invariants/evidence-notes/mutants.md`: mutant run M1..M19 (AC-12); it is on commit ca7ea65, not repeated on 2687226 (note 1 of that file).
