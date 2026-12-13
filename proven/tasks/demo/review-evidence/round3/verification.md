# Verification, review round 3 (task demo)

Draft evidence by the clerk. No verdict. Source: `proven/tasks/demo/evidence.json`, `runs.jsonl`, `evidence/*.log`.

Candidate in evidence.json: e4e078961b0d0b12b9f56325e2dc94300db7c0a3. The items record commit 279c875b02af737d54ff6e14b0394876d673a81f (HEAD at run time; only proven/ differs from code commit 9728af8).

## Items on the current candidate

| ID | Kind | Step | Exit | Commit | Duration (ms) |
|---|---|---|---|---|---|
| REG.static | full-regression | static (`make check`) | 0 | 279c875 | 1539 |
| REG.vuln | full-regression | vuln (`make vuln`) | 0 | 279c875 | 1875 |
| REG.secrets | full-regression | secrets (`make secrets`) | 0 | 279c875 | 7955 |
| REG.test-race | full-regression | test-race (`go test -race ./...`) | 0 | 279c875 | 2868 |
| REG.test-linux | full-regression | test-linux (`make test-linux`) | 0 | 279c875 | 288590 |
| REG.sim-full | full-regression | sim-full (`make sim-full`) | 0 | 279c875 | 11882 |
| REG.fuzz | full-regression | fuzz (`make fuzz FUZZTIME=30s`) | 0 | 279c875 | 587394 |
| REG.demo-smoke | full-regression | demo-smoke (`make demo-smoke`) | 0 | 279c875 | 155581 |
| REG.compose-smoke | full-regression | compose-smoke (`make compose-smoke`) | 0 | 279c875 | 74456 |

Baseline item BASE (`go test -race ./...`, exit 0, commit 7ea9d77, 2492 ms) is unchanged.

## Gate

`proven-check task demo --gate review`: `PASS (0 fail, 0 warn)`, exit 0.
Before the last three steps ended, the same command gave 4 FAIL lines (evidence.log for REG.fuzz while its log was being written, and evidence.stale for REG.fuzz, REG.demo-smoke, REG.compose-smoke). These were intermediate states of the run.

`proven-check regress demo`: exit 0. `proven-check stats demo`: 28 runs, 0 failed, 0 not run again.

## C-08 sum (demo-smoke + compose-smoke + sim-full)

155581 + 74456 + 11882 = 241919 ms (241.9 s, 4.03 min).

## AC-06 lines (evidence/REG.demo-smoke.log)

- line 39: `restartsync_test.go:97: H_k = 4, H_r = 14, D = 15.001s`
- line 40: `restartsync_test.go:175: H_k = 4, H_r = 14, D = 15s, (c) after 9.935s, (d) 12.238s after (c), decided in (H_k, H_r]: source=sync 9, source=decide 1`
