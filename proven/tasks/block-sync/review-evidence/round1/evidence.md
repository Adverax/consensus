# Recorded runs (`proven/tasks/block-sync/evidence.json`)

Source: `proven/tasks/block-sync/evidence.json` (schema 1). Candidate: 9ecfdaf, tree 27772d676a3b53d0ae12728482e05fd3345d67c3. Base: 4395f43. Contract r5, approval "mandate r10". All runs have exit 0. No accepted failure is recorded. Raw logs stay in `proven/tasks/block-sync/evidence/`. The "ran on" column is the commit that the recorder wrote. The code of 8368f8b and ec0f4c5 is the same as 9ecfdaf (`git diff --stat 9ecfdaf <commit> -- . ':!proven'` is empty for both).

| ID | Kind | Step | Command | Exit | Duration (ms) | Ran on | Log |
|---|---|---|---|---|---|---|---|
| BASE-test-race | baseline | | `go test -race ./...` | 0 | 199587 | f28541a (base code) | `evidence/BASE-test-race.log` |
| BASE-sim-full | baseline | | `make sim-full` | 0 | 2049 | f28541a | `evidence/BASE-sim-full.log` |
| BASE-quick-mode | baseline | | `go test -race -count=1 -run TestQuickMode -v ./internal/sim/runner/` | 0 | 2931 | f28541a | `evidence/BASE-quick-mode.log` |
| CAND-unit-acceptance | check | | `go test -race -count=1 ./internal/node/... ./internal/sim/... ./internal/runtime/... ./internal/transport/... ./internal/archtest/...` | 0 | 163479 | 8368f8b | `evidence/CAND-unit-acceptance.log` |
| CAND-quick-mode | check | | `go test -race -count=1 -run TestQuickMode -v ./internal/sim/runner/` | 0 | 2761 | 8368f8b | `evidence/CAND-quick-mode.log` |
| CAND-seed-1328081 | check | | `go run -buildvcs=true ./cmd/sim -seed 1328081` | 0 | 465 | 8368f8b | `evidence/CAND-seed-1328081.log` |
| CAND-e2e-demo-smoke | check | | `make demo-smoke` | 0 | 23663 | 8368f8b | `evidence/CAND-e2e-demo-smoke.log` |
| REG.static | full-regression | static | `make check` | 0 | 736 | ec0f4c5 | `evidence/REG.static.log` |
| REG.vuln | full-regression | vuln | `make vuln` | 0 | 1599 | ec0f4c5 | `evidence/REG.vuln.log` |
| REG.secrets | full-regression | secrets | `make secrets` | 0 | 1583 | ec0f4c5 | `evidence/REG.secrets.log` |
| REG.test-race | full-regression | test-race | `go test -race ./...` | 0 | 2201 | ec0f4c5 | `evidence/REG.test-race.log` |
| REG.test-linux | full-regression | test-linux | `make test-linux` | 0 | 173227 | ec0f4c5 | `evidence/REG.test-linux.log` |
| REG.sim-full | full-regression | sim-full | `make sim-full` | 0 | 2199 | ec0f4c5 | `evidence/REG.sim-full.log` |
| REG.fuzz | full-regression | fuzz | `make fuzz FUZZTIME=30s` | 0 | 554243 | ec0f4c5 | `evidence/REG.fuzz.log` |
| REG.demo-smoke | full-regression | demo-smoke | `make demo-smoke` | 0 | 28286 | ec0f4c5 | `evidence/REG.demo-smoke.log` |
| REG.compose-smoke | full-regression | compose-smoke | `make compose-smoke` | 0 | 7317 | ec0f4c5 | `evidence/REG.compose-smoke.log` |

Commit trees (identity of the code is the same as 9ecfdaf outside `proven/`): 8368f8b tree 845068e2753ccb1b4b4b4e1446398a78a880f6ec; ec0f4c5 tree c0ef3ca918a7cbf215bd09f9c9bcb0c0737e7167; 9ecfdaf tree 27772d676a3b53d0ae12728482e05fd3345d67c3. The recorder wrote commits, not trees, for the runs. The trees differ because of files under `proven/`.

`runs.jsonl`: `proven/tasks/block-sync/runs.jsonl` (history of each run, including replaced runs).

## Notes on cache and counts

- `REG.test-race` (`go test -race ./...`, duration 2201 ms) used the Go test cache for 12 packages: `grep -c "(cached)" proven/tasks/block-sync/evidence/REG.test-race.log` gives `12`. The command has no `-count=1`.
- `CAND-unit-acceptance` ran the five package groups (node, sim, runtime, transport, archtest) with `-count=1`. Packages outside these groups (for example `internal/sim/runner` as a group beyond `./internal/sim/...` is included; other packages such as `types`, `consensus`, `chain`, `wal`) have no `-count=1` run on this candidate in `evidence.json`; they are covered by `REG.test-race` (with cache) and `REG.test-linux`.
- `REG.test-linux` (`make test-linux`, 173227 ms) is the pinned golang container run; its log is `evidence/REG.test-linux.log`. Whether it used the cache was not examined.

## Pointers

- AC-16 mutants: `proven/tasks/block-sync/evidence/mutants.md` (158 lines; last changed in commit ec0f4c5).
- Coordinator step notes: `proven/tasks/block-sync/state.md`, section "Work and checks" (lines 28-34). It has:
  - Golden-file row changes (Step 2, line 31): "Golden file: 47 of 50 rows changed; 13 rows `liveness` -> pass; no row regressed (C-04 (b) row rule holds; list in the integrator report, to the evidence package)". The list of rows is not in `state.md`. It is in the integrator report. The diff of the golden file is in `diff-sim.patch` (`internal/sim/testdata/ws_base_digests.txt`, 94 lines changed).
  - AC-13 numbers (Step 3, line 32): "(a) H0 = 6, catch-up 0.97 s, logs 1980/1979/2245/3005 B; (b) H0 = 8, catch-up 1.07 s, logs 3039/3304/3305/3619 B".
  - RISK-19 numbers (Step 1, line 30): "largest permitted response 1 231 324 B decodes with 1 324 107 B (1.08x), 1004 allocs; 2 MiB response with 524 222 empty txs: 12 582 929 B (6.00x), 1 alloc (`TestRISK19_DecodeBlockResponseMemory`)".
- `state.md` section "Next" (line 37) still says "AC-16 mutants, AC-15 and AC-17 measurements, candidate checks, full regression run ... then review round 1". It was not updated after the commits ec0f4c5 and dd55e11. The `state.md` section "Work and checks" has no entry for the AC-16 mutants, AC-15 or AC-17 measurements, the candidate checks, or the full regression run. The clerk did not find AC-15 and AC-17 measurement logs in `evidence/` (the directory has `mutants.md` and the logs listed above only).
