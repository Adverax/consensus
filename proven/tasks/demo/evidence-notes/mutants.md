# AC-10 mutant evidence (assumption A-07)

Base: code commit cfac8b8. Each mutant was made in a detached worktree and never committed. Diffs: `mut-M<n>.diff`. Logs: `mut-M<n>.log`.
Worktrees: `.claude/worktrees/demo-mut-1` (M9, M6), `.claude/worktrees/demo-mut-2` (all other mutants, one at a time; the diff was empty before each next mutant).
Result: 13 of 13 mutants killed. No survivor.

| Mutant | Change | Test run | Result | Failing test and message |
|---|---|---|---|---|
| M1 | `cmd/byznode`: `WrapNetwork` returns the inner network (no actor) | `go test -tags e2e -count=1 -timeout 600s -run TestDemoSmoke ./e2e/` | killed | TestDemoSmoke: `timeout (1m0s) waiting for (a) an equivocation_detected line for validator 3 in an honest log: no line yet` |
| M2 | `internal/byzantine/vote.go`: `routeVote` sends only the first vote of each pair | `go test -tags e2e -count=1 -timeout 600s -run TestDemoSmoke ./e2e/` | killed | TestDemoSmoke: `timeout (1m0s) waiting for (a) an equivocation_detected line for validator 3 in an honest log: no line yet` |
| M3 | `Makefile` demo: index 3 starts `bin/node` | `go test -tags e2e -count=1 -timeout 600s -run TestDemo_AC01_MakeDemo ./e2e/` | killed | TestDemo_AC01_MakeDemo: `(b) process "bin/node ... -index 3 ...", want a command that starts with "bin/byznode "`; also no `byzantine_start`, no detection |
| M4 | `keygenVolumes` also writes `node<j>.key` of the other 3 validators into each volume | `go test -tags e2e -count=1 -timeout 600s -run TestComposeSmoke ./e2e/` | killed | TestComposeSmoke: `(e) volume 0: key files [/v/node2.key /v/node1.key /v/node3.key /v/node.key], want only /v/node.key` |
| M5 | `docker-compose.yml`: node1 publishes `0.0.0.0:27001:27001` | `go test -tags e2e -count=1 -timeout 600s -run TestComposeSmoke ./e2e/` | killed | TestComposeSmoke: `(d) node1: ports [{HostIP:0.0.0.0 Published:27001 Target:27001}], want one HTTP port of the form 127.0.0.1:27001:27001` |
| M6 | `internal/runtime/mut6.go`: blank import of `internal/byzantine` | `go test -count=1 ./internal/archtest` | killed | TestArchitecture: `import of internal/byzantine: internal/byzantine is imported only by internal/sim and cmd/byznode`; TestNodeBinaryHasNoByzantine: `cmd/node depends on .../internal/byzantine`; TestByznodeAndRuntimeDeps: `./internal/runtime depends on internal/byzantine (T-27)` |
| M7 | `cmd/node`: `os.RemoveAll(*dataDir)` before `runtime.New` (restart with an empty data folder) | `go test -tags e2e -count=1 -timeout 600s -run TestDemoAC06_KillRestartCatchUp ./e2e/` | killed | TestDemoAC06_KillRestartCatchUp: `(b) restart_done height 0 is below H_k 3` |
| M8 | `Makefile` demo: `consensusctl load >/dev/null` (no load line) | `go test -tags e2e -count=1 -timeout 600s -run TestDemo_AC01_MakeDemo ./e2e/` | killed | TestDemo_AC01_MakeDemo: `timeout (3m0s) waiting for (d) the load line in the make output: no load line yet` |
| M9 | `cmd/byznode` `resolveHTTP`: loopback check disabled | `go test -count=1 -timeout 60s -run TestResolveHTTP ./cmd/byznode` (TestHTTPAddressRule also fails: the process starts, the test hangs until the timeout) | killed | TestResolveHTTP: `resolveHTTP("0.0.0.0:27000", "") = "0.0.0.0:27000", <nil>` (also for 192.168.1.5 and node0) |
| M10 | `keygenVolumes`: a complete set is regenerated (`O_TRUNC`, early return removed) | `go test -tags e2e -count=1 -timeout 600s -run TestComposeSmoke ./e2e/` | killed | TestComposeSmoke: `(g) volume 0: genesis.json or node.key changed after stop and up` (volumes 0..3) and `(g) the last line of the key service log ... want a line that says it wrote nothing` |
| M11 | `Dockerfile` honest stage: `COPY /out/byznode /byznode` | `go test -tags e2e -count=1 -timeout 600s -run TestComposeSmoke ./e2e/` | killed | TestComposeSmoke: `(d) image consensus-node:local has the file byznode` |
| M12 | `Makefile` demo: `-block-interval 100ms` for indexes 0..2 | `go test -tags e2e -count=1 -timeout 600s -run TestDemo_AC01_MakeDemo ./e2e/` | killed | TestDemo_AC01_MakeDemo: `(i) the command line has -block-interval: bin/node ... -block-interval 100ms` (nodes 0, 1, 2) |
| M13 | `keygenVolumes`: the partial-set error removed; `writeNew` skips an existing file (the missing key is written) | `go test -tags e2e -count=1 -timeout 600s -run TestComposeSmoke ./e2e/` | killed | TestComposeSmoke: `(j) docker compose up -d succeeded with a partial set of key files`; `(j) the key service exit code is "0", want non-zero` |

Notes:
- M9: the unit test `TestResolveHTTP` gives the clean message. `TestHTTPAddressRule` (AC-11) also kills it, but the failure shows as a test timeout (the node starts and `run` does not return). A check that gives a clean message would need a context with a deadline in that test; this is a test-quality remark, not a survivor.
- M6 is killed by the archtest (AC-08); the e2e tests are not needed for it.
- Each e2e run used the default ports only for AC-01 (M3, M8, M12) and no other demo ran at the time. The compose runs used the project name `consensus`; the test runs `down -v` itself.
