# Evidence summary (from `proven/tasks/tcp-transport/evidence.json`)

Candidate in the record: commit `f28541a16c10bf31e9c8de8f016d8f9ae7c194df`, tree `ad93d9faa8725d31d19be3a84829ddc95dd46138`. Base `8621673ff3c208719678bb18b35533f5b59b04e1`. Contract revision 2.

Column "Code = candidate" is "yes" when `git diff <commit> f28541a -- . ':!proven'` is empty (checked for `2e9d0e9` and `e4ae8a4`, and for the base `8621673` against `9983be4`). No item records the literal commit `f28541a`; each item records `2e9d0e9`, `e4ae8a4` or the base `8621673`.

Logs are in `proven/tasks/tcp-transport/evidence/`. All exits are the recorded exit codes. Time is `duration_ms` converted to seconds.

| ID | Kind | Step | Command | Exit | Ran on commit | Code = candidate | Duration | Log |
|---|---|---|---|---|---|---|---|---|
| BASE-test-race | baseline | | `go test -race -count=1 ./...` | 0 | 8621673 | no (base; code identical to baseline 9983be4) | 213.7 s | `evidence/BASE-test-race.log` |
| CAND-test-race | check | | `go test -race -count=1 ./...` | 0 | 2e9d0e9 | yes | 203.5 s | `evidence/CAND-test-race.log` |
| CAND-check | check | | `make check` | 0 | 2e9d0e9 | yes | 0.9 s | `evidence/CAND-check.log` |
| AC09-time-cand | check | | `go test -race -count=1 ./internal/transport/ ./internal/types/ ./internal/runtime/` | 0 | 2e9d0e9 | yes | 13.1 s | `evidence/AC09-time-cand.log` |
| AC09-digest-compare | check | | `diff .../AC09-base-digests.txt .../AC09-cand-digests.txt` | 0 | 2e9d0e9 | yes | 0.001 s | `evidence/AC09-digest-compare.log` |
| REG.static | full-regression | static | `make check` | 0 | 2e9d0e9 | yes | 0.6 s | `evidence/REG.static.log` |
| REG.vuln | full-regression | vuln | `make vuln` | 0 | 2e9d0e9 | yes | 1.6 s | `evidence/REG.vuln.log` |
| REG.secrets | full-regression | secrets | `make secrets` | 0 | 2e9d0e9 | yes | 1.7 s | `evidence/REG.secrets.log` |
| REG.test-race | full-regression | test-race | `go test -race ./...` | 0 | 2e9d0e9 | yes | 13.7 s | `evidence/REG.test-race.log` |
| REG.sim-full | full-regression | sim-full | `make sim-full` | 0 | 2e9d0e9 | yes | 1.9 s | `evidence/REG.sim-full.log` |
| REG.fuzz | full-regression | fuzz | `make fuzz FUZZTIME=30s` | 0 | 2e9d0e9 | yes | 552.5 s | `evidence/REG.fuzz.log` |
| REG.demo-smoke | full-regression | demo-smoke | `make demo-smoke` | 0 | 2e9d0e9 | yes | 15.6 s | `evidence/REG.demo-smoke.log` |
| REG.test-linux | full-regression | test-linux | `make test-linux` | 0 | e4ae8a4 | yes | 211.8 s | `evidence/REG.test-linux.log` |
| REG.compose-smoke | full-regression | compose-smoke | `make compose-smoke` | 0 | e4ae8a4 | yes | 4.7 s | `evidence/REG.compose-smoke.log` |

Count: 14 items. All have exit 0. 0 accepted failures recorded.

Other artifacts in `evidence/`: `AC09-base-digests.txt`, `AC09-cand-digests.txt`, `AC09-diff-stat.txt`, `AC09-time-base.log`, `AC09-time-cand.log`, `AC08-mutants.md`, `mutants/` (34 files).

Review record in `evidence.json`: verdict `CHANGES_REQUIRED`, commit `6ef2295bd940f4090b60d1c75c5b8227d8cdf693`, round 1, open blocker 0, major 2. This is an earlier review record; no verdict exists yet for the review of this package.

## Facts about duration and a possible gap

- Durations in the record of the first four items (e.g. `REG.fuzz` 552.5 s, `REG.demo-smoke` 15.6 s) are values as recorded. The clerk did not run any check again.
- `REG.static` has the same `log_sha256` as `CAND-check` (same command, same output).
- `REG.test-race` (13.7 s) is much shorter than `CAND-test-race` (203.5 s) for a similar command (`go test -race ./...` with and without `-count=1`). The clerk does not interpret the difference (the test cache can explain it; the clerk did not examine the log).

## AC-08 mutants

Path: `proven/tasks/tcp-transport/evidence/AC08-mutants.md`.

Session 2 section (lines 62-86), summary line (line 64), word for word: "Candidate code f28541a16c10bf31e9c8de8f016d8f9ae7c194df (checkout HEAD 2e9d0e9). Worktree `bin/tt-mut` (detached at f28541a, clean before and after each mutant). Each mutant was applied alone with the Edit tool (same change as `mutants/<T>.diff`), run with `go test -race -count=1 -run <test> <package>`, and reverted with the Edit tool. Nothing was committed. All 17 mutants fail their paired test, and no build failure occurred."

Mutant IDs in the session 2 table (lines 68-84): T1, T2, T3, T4, T5, T6, T7, T8, T9, T10, T10a, T10b, T11, T12, T13, T14, T15 (17 rows). Killed: 17 (all rows "killed"). Survived: 0.

Inconsistency in the file: line 59 ("With these two mutants all 14 mutants (T1..T15 without T9 changes) are killed on the current tests") and line 21 ("All 12 mutants are killed") are from earlier sessions; session 2 table has 17 rows. The goal A-07 lists the mutants; the clerk did not compare the A-07 list with the 17 rows (goal line 120).
