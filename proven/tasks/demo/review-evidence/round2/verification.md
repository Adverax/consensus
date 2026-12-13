# Verification, review round 2 (task demo)

Draft evidence by the clerk. Facts from `proven/tasks/demo/evidence.json` and `runs.jsonl`. No interpretation.

Command: `proven-check regress demo --fresh`, exit 0 (all 9 steps run, none failed, none repeated).

## Items on the current candidate

| ID | Kind | Step | Exit | Commit | Duration (ms) | Duration (s) |
|---|---|---|---|---|---|---|
| BASE | baseline | - | 0 | 7ea9d7732a3b5ee606f4153cead056f514e9a5ce (base run) | 2492 | 2.5 |
| REG.static | full-regression | static | 0 | 72985979fb3c748ddb09b7b098b1deb631fccc34 | 1373 | 1.4 |
| REG.vuln | full-regression | vuln | 0 | 72985979fb3c748ddb09b7b098b1deb631fccc34 | 1823 | 1.8 |
| REG.secrets | full-regression | secrets | 0 | 72985979fb3c748ddb09b7b098b1deb631fccc34 | 6483 | 6.5 |
| REG.test-race | full-regression | test-race | 0 | 72985979fb3c748ddb09b7b098b1deb631fccc34 | 2793 | 2.8 |
| REG.test-linux | full-regression | test-linux | 0 | 72985979fb3c748ddb09b7b098b1deb631fccc34 | 283301 | 283.3 |
| REG.sim-full | full-regression | sim-full | 0 | 72985979fb3c748ddb09b7b098b1deb631fccc34 | 11648 | 11.6 |
| REG.fuzz | full-regression | fuzz | 0 | 72985979fb3c748ddb09b7b098b1deb631fccc34 | 588093 | 588.1 |
| REG.demo-smoke | full-regression | demo-smoke | 0 | 72985979fb3c748ddb09b7b098b1deb631fccc34 | 160191 | 160.2 |
| REG.compose-smoke | full-regression | compose-smoke | 0 | 72985979fb3c748ddb09b7b098b1deb631fccc34 | 76825 | 76.8 |

Commands of the steps: static `make check`; vuln `make vuln`; secrets `make secrets`; test-race `go test -race ./...`; test-linux `make test-linux`; sim-full `make sim-full`; fuzz `make fuzz FUZZTIME=30s`; demo-smoke `make demo-smoke`; compose-smoke `make compose-smoke`. Logs: `proven/tasks/demo/evidence/<ID>.log`.

The regression items were recorded by the `proven-check` tool on commit 72985979fb3c748ddb09b7b098b1deb631fccc34 (HEAD). `evidence.json` candidate: 452b7b09fd05a85c84bdcde9179d7e1a034ea328.

Fuzz log counts (grep): 19 lines `== fuzz`, 19 lines starting with `ok`, 0 lines with `FAIL`.

## Gate

`proven-check task demo --gate review`: `PASS (0 fail, 0 warn)`, exit 0.

## C-08 time sum (demo-smoke + compose-smoke + sim-full)

160191 ms + 76825 ms + 11648 ms = 248664 ms = 248.7 s = 4.14 min. The limit in C-08 is 15 minutes.

## AC-06 numbers (`proven/tasks/demo/evidence/REG.demo-smoke.log`)

Lines with H_k and H_r (step demo-smoke, run recorded 2026-12-13T08:30:02Z):

- line 39: `restartsync_test.go:97: H_k = 3, H_r = 13, D = 15.002s`
- line 40: `restartsync_test.go:171: H_k = 3, H_r = 13, D = 15s, (c) after 10.023s, (d) 13.22s after (c), decided in (H_k, H_r]: source=sync 6, source=decide 4`

## Mutant M14

`proven/tasks/demo/evidence-notes/mutants.md`, row M14: blank import of `internal/sim` in `cmd/consensusctl` (detached worktree at dec73fd, never committed; diff `mut-M14.diff`, log `mut-M14.log`); command `go test ./internal/archtest/`; result `killed`; messages: `TestByznodeAndRuntimeDeps: ./cmd/consensusctl depends on internal/byzantine (T-27)`; `./cmd/consensusctl depends on internal/sim (T-27)`.
