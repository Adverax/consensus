# Verification records: pre-push-maint, review round 1

Written by `proven:clerk`. Source: `proven/tasks/pre-push-maint/evidence.json` (recorder `proven-check` for each item). The clerk did not run the checks again and did not interpret the results. Logs are under `proven/tasks/pre-push-maint/evidence/<ID>.log`; the raw output stays there.

Contract revision 2, approval `mandate r11`. Base commit c7f3841f602dc8a4ab310638d076d2b06468658b. Candidate commit 464512fad8657e9d65d4ffbaa0f2142d46fca47c, tree 60c656e6ba951721c00b5d11169e1626c7961339.

Short names in the Commit column: base = c7f3841; 251c206 = 251c206f7a601826dfaccb9d7c64bf8921a79097; cand = 464512fad8657e9d65d4ffbaa0f2142d46fca47c.

| ID | Kind | Step | Command | Commit | Exit | Duration |
|---|---|---|---|---|---|---|
| BASE | baseline | - | `go test -count=1 ./docs/` | base | 0 | 568 ms |
| AC09 | check | - | `go run bin/ppm/r06/main.go verify c7f3841 HEAD` | 251c206 | 0 | 3228 ms |
| AC10 | check | - | `git diff --name-status --no-renames c7f3841 HEAD -- . ':!proven'` | 251c206 | 0 | 26 ms |
| AC01 | check | - | `git diff --unified=0 c7f3841 HEAD -- CLAUDE.md` | 251c206 | 0 | 28 ms |
| AC07 | check | - | `go test -count=1 ./docs/` | 251c206 | 0 | 845 ms |
| VET | check | - | `go vet ./...` | 251c206 | 0 | 310 ms |
| AC03-1-nobound | check | - | `go test ./internal/consensus '-run=^$' '-fuzz=^FuzzCoreSequence$' -fuzztime=30s -args -test.fuzzcachedir=bin/ppm/r2c1.seed` | cand | 0 | 31980 ms |
| AC03-2-bound | check | - | `go test ./internal/consensus '-run=^$' '-fuzz=^FuzzCoreSequence$' -fuzztime=30s -fuzzminimizetime=10s -args -test.fuzzcachedir=bin/ppm/r2c2.seed` | cand | 0 | 31689 ms |
| AC03-3-nobound | check | - | as AC03-1-nobound, cache dir `bin/ppm/r2c3.seed` | cand | 0 | 31674 ms |
| AC03-4-bound | check | - | as AC03-2-bound, cache dir `bin/ppm/r2c4.seed` | cand | 0 | 31698 ms |
| AC03-5-nobound | check | - | as AC03-1-nobound, cache dir `bin/ppm/r2c5.seed` | cand | 0 | 31869 ms |
| AC03-6-bound | check | - | as AC03-2-bound, cache dir `bin/ppm/r2c6.seed` | cand | 0 | 31689 ms |
| AC06 | check | - | `git diff --unified=0 c7f3841 464512f -- proven/project.md` | cand | 0 | 16 ms |
| AC08a | check | - | `git grep -c -i -F -f bin/ppm/user.pat 464512f` | cand | 0 | 184 ms |
| AC08c | check | - | `git grep -l -i -E '[/-]Users[/-]' 464512f` | cand | 0 | 152 ms |
| REG.static | full-regression | static | `make check` | cand | 0 | 2868 ms |
| REG.vuln | full-regression | vuln | `make vuln` | cand | 0 | 1914 ms |
| REG.secrets | full-regression | secrets | `make secrets` | cand | 0 | 20466 ms |
| REG.test-race | full-regression | test-race | `go test -race ./...` | cand | 0 | 4310 ms |
| REG.test-linux | full-regression | test-linux | `make test-linux` | cand | 0 | 339413 ms |
| REG.sim-full | full-regression | sim-full | `make sim-full` | cand | 0 | 13783 ms |
| REG.fuzz | full-regression | fuzz | `make fuzz FUZZTIME=30s` | cand | 0 | 600290 ms |
| REG.demo-smoke | full-regression | demo-smoke | `make demo-smoke` | cand | 0 | 162866 ms |
| REG.compose-smoke | full-regression | compose-smoke | `make compose-smoke` | cand | 0 | 85983 ms |
| AC11-name | check | - | `git grep --no-index -L -i -F -f bin/ppm/user.pat -- proven/tasks/pre-push-maint/evidence/REG.test-linux.log` | cand | 0 | 18 ms |
| AC11-users | check | - | `git grep --no-index -L -E '[/-]Users[/-]' -- proven/tasks/pre-push-maint/evidence/REG.test-linux.log` | cand | 0 | 16 ms |

Total: 26 items. By kind: baseline 1; check 16; full-regression 9. All exit 0. No item has an accepted-failure mark.

## Facts that the reviewer can need

- AC09, AC10, AC01, AC07 and VET ran on commit 251c206. Between 251c206 and 464512f no file outside `proven/` changed (`git diff --name-only 251c206 464512f -- . ':!proven'` is empty). AC09, AC10 and AC01 name `HEAD` as the second revision; HEAD was 251c206 when they ran.
- The 53 R-06 files did not change between db32424 and 464512f.
- AC08a and AC08c use `git grep` with matches, so exit 0 means that matches exist; the logs list the matching files. AC08a log: 64 lines; 25 are the recorded Linux logs (`REG.test-linux.log` or `LINUX.log`), 39 are under `proven/factory/`; no other file. AC08c log: 74 lines; 39 under `proven/factory/`, 25 recorded Linux logs, 10 other files that match the generic form (for example `docs/readme_test.go`, `docs/designdoc_test.go`, and records of the tasks `design-doc` and `readme`).
- AC11-name and AC11-users use `git grep -L` (list files without a match); the log line `proven/tasks/pre-push-maint/evidence/REG.test-linux.log` means that this log has no match. The two items have the same `log_sha256`.
- AC09 log last line: `files=53 equal=53`. AC10 log: `M CLAUDE.md`, `M Makefile`, `M README.md`.
- BASE ran on the base commit c7f3841. The state also cites the recorded full regression run of spec-map-tla-fix on f95c7a4 as the base regression evidence.
- AC03: each of the six runs has its own empty cache directory `bin/ppm/r2c<n>.seed` (ignored). The state records: baseline 5/5 in all runs; longest stall with the bound 4, 6, 7 s (limit 16 s); median progress 18 s with the bound against 12 s without. These are the words of the state; the clerk did not recompute them.
- The nine regression steps of the profile have one item each, with exit 0 on the candidate.
- The state records `proven-check project` at the candidate: PASS, 0 fail, 61 warn (base 58). There is no `evidence.json` item for it. AC-05 (review only) and AC-13 (end of delivery) have no record.
- Environment named in the state: macOS host, Docker Desktop, pinned `golang` image; plugin 3.19.1.

## Evidence notes

| File | First line | Candidate named in the second line |
|---|---|---|
| `proven/tasks/pre-push-maint/evidence-notes/AC-03.md` | `# AC-03: fuzz stall measure for FuzzCoreSequence` | commit 464512f (second set of six runs, clean tree; it replaces the first set) |
| `proven/tasks/pre-push-maint/evidence-notes/AC-04.md` | `# AC-04: mutant F1 (never committed)` | commit 251c206; worktree (detached, outside the commit): `bin/ppm/mut-f1` |

The AC-04 note names commit 251c206. The files outside `proven/` are the same at 251c206 and at 464512f (see above). The mutant worktree is not part of the candidate.
