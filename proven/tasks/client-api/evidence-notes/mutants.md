# Mutants of A-10 (AC-14), integrated candidate 8f29322

Each mutant was applied alone in the detached worktree `.claude/worktrees/client-api-mut` (8f29322), its diff was saved as `mut-<ID>.diff`, the tests ran once with `-race -count=1 -timeout 300s` (output in `mut-<ID>.log`, last line `exit status: ...`), and the change was reverted. `git diff` was empty after the last revert and `git status --short` of the worktree is empty. No mutant is committed. Go: see `go version` of the host.

Control run (no mutant, same commands, same worktree): `unmutated-api.log`, `unmutated-node.log`, `unmutated-cli.log`, `unmutated-transport.log`, `unmutated-runtime.log` — all `ok`.

Commands (A = api, N = node, T = transport, R = runtime, C = CLI):
- A: `go test -race -count=1 -timeout 300s -run 'TestCA_|FuzzTxRequest' ./internal/api/`
- N: `go test -race -count=1 -timeout 300s -run 'TestCA_' ./internal/node/`
- T: `go test -race -count=1 -timeout 300s -run 'TestTxQueue_' ./internal/transport/`
- R: `go test -race -count=1 -timeout 300s -run 'TestCA_AC(07|09|18)' ./internal/runtime/`
- C: `go test -race -count=1 -timeout 300s -run 'TestAC10_|TestAC11_' ./cmd/consensusctl/`

| ID | Change (one line) | Cmd | Exit | Failing tests | Killed |
|---|---|---|---|---|---|
| M1 | `internal/api/api.go`: `if false && !loopbackHost(r.Host)` (no Host check) | A | 1 | TestCA_AC04_Host | yes |
| M2 | `internal/api/decode.go` `loopbackHost`: returns true for any name that starts with `localhost` or `127.` | A | 1 | TestCA_AC04_Host | yes |
| M3 | `api.go` `tx`: `if false && !jsonMediaType(...)` (no content-type check) | A | 1 | TestCA_AC03_RejectedRequests | yes |
| M4 | `api.go` `tx`: `io.ReadAll(r.Body)` (no `MaxBytesReader`) | A | 1 | TestCA_AC03_RejectedRequests | yes |
| M5 | `decode.go`: an unknown member is skipped, not rejected (the token decoder has no `DisallowUnknownFields`; this is its equivalent) | A | 1 | TestCA_AC03_RejectedRequests, FuzzTxRequest (seeds) | yes |
| M6 | `decode.go`: `if false && *seen` (duplicate member accepted) | A | 1 | TestCA_AC03_RejectedRequests | yes |
| M7 | `decode.go`: trailing-data check disabled (`false && err != io.EOF`) | A | 1 | TestCA_AC03_RejectedRequests, FuzzTxRequest (seeds) | yes |
| M8 | `api.go`: `case err == nil \|\| errors.Is(err, node.ErrAlreadyCommitted)` gives 202 | A | 1 | TestCA_AC02_SubmitResults | yes |
| M9 | `api.go`: `case err == nil \|\| errors.Is(err, node.ErrMempoolFull)` gives 202 | A | 1 | TestCA_AC02_SubmitResults | yes |
| M10 | `api.go`: the 405 answer uses `http.Error` (plain text) in place of `problem` (404 variant not run) | A | 1 | TestCA_AC03_RejectedRequests, TestCA_AC04_Host, TestCA_AC06_Problems | yes |
| M11 | `internal/runtime/client.go`: `Query` calls `r.node.Query(key)` on the caller goroutine (no loop) | R | 1 | TestCA_AC07a_FixedMembersAndNoKeyMaterial, TestCA_AC18a_NotRunYet, TestCA_AC18b_AfterRun, TestCA_AC18c_GoneCallerDoesNotBlockTheLoop; 19 `DATA RACE` reports | yes |
| M12 | `internal/node/node.go` `Query`: `return v, true, height, nil` (no copy) | N | 1 | TestCA_AC08_Query | yes |
| M13 | `internal/transport/transport.go` `Send`: Tx frames go to the shared queue `q` | T | 1 | TestTxQueue_AC12a_OtherFramesKeepFullQueue, TestTxQueue_AC12c_StalledPeer, TestTxQueue_ClassificationOfBadHeader | yes |
| M13 info | same mutant, `go test -race -count=1 -timeout 500s -run 'TestCA_AC12b_BurstWithOneNodeDown' -v ./internal/runtime/` (`mut-M13-ac12b.log`) | R | 0 | none: AC-12 (b) passes with M13 (information only; AC-12 (a), (c) kill M13) | n/a |
| M14 | `transport.go` `Send`, Tx branch: a full queue starts `go func() { t.txOut[to] <- frame }()` and counts no drop (no bound) | T | 1 | TestTxQueue_AC12a_OtherFramesKeepFullQueue, TestTxQueue_AC12c_StalledPeer | yes |
| M15 | `cmd/consensusctl/load.go`: an accepted transaction is also counted as committed (`l.comm++`, `k.done = true`) | C | 1 | TestAC11_HeldAnswers, TestAC11_NotCommitted, TestAC11_Rate, TestAC11_ReadsAfterHeightIncrease, TestAC11_Rejected | yes |
| M16 | `cmd/consensusctl/client.go`: output keeps the final newline (`TrimRight(..., "\r")`), so `evidence list` prints an extra empty line | C | 1 | TestAC10_DefaultAddress, TestAC10_Success | yes |
| M17 | `api.go` `kv`: the `!utf8.Valid(value)` case removed (value written with U+FFFD, status 200) | A | 1 | TestCA_AC05_Kv (`/kv/bin: status 200, want 422`) | yes |
| M18 | `decode.go`: `switch strings.ToLower(name)` (member names case-insensitive) | A | 1 | TestCA_AC03_RejectedRequests, FuzzTxRequest (seeds) | yes |
| M19 | `decode.go`: `if false && !surrogatesPaired(body)` (lone surrogate accepted) | A | 1 | TestCA_AC03_RejectedRequests | yes |
| M20 | `api.go` `NewServer`: `ReadTimeout` line removed | A | 1 | TestCA_AC17_ServerLimits | yes |
| M21 | `api.go` `NewServer`: `MaxHeaderBytes` line removed (default) | A | 1 | TestCA_AC17_ServerLimits | yes |
| M22 | `client.go` `put`: `if false && (!utf8.ValidString(k) \|\| ...)` (no UTF-8 check of the arguments) | C | 1 | TestAC10_Usage | yes |
| M23 | `runtime/client.go` `call`: the first `select` has no `<-ctx.Done()` case | R | 1 | TestCA_AC18a_NotRunYet (10.01 s) | yes |
| M24 | `runtime/client.go` `call`: `reply: make(chan clientRes)` (no room for the answer; blocking send in the loop) | R | 1 | `panic: test timed out after 5m0s`, running test TestCA_AC18c_GoneCallerDoesNotBlockTheLoop (killed by the deadlock; no `--- FAIL` line) | yes |
| M25 | `load.go`: `acquire` and `release` do nothing (no limit of requests in flight) | C | 1 | TestAC11_HeldAnswers | yes |
| M26 | `load.go` `round`: `case h >= k.ref:` (a read without a height increase) | C | 1 | TestAC11_ReadsAfterHeightIncrease | yes |

Notes:
- Two first drafts did not compile (M14 with `txQueue = 1 << 22`: the test uses the constant and overflows; M16 with `Fprintln(stdout, string(data))`: unused import `strings`). They are not counted: the mutants above replace them, and `mut-M14.diff` and `mut-M16.diff` hold the final form. The M17 diff also has the line `var _ = utf8.Valid`, which keeps the import in use (the mutant would not compile without it).
- M24 is killed by the 300 s test time limit, which is a hang of TestCA_AC18c, not by an assertion.
- Count: 26 of 26 killed, 0 survivors.

## Round 1 repairs

Code after repair: 36924ed (HEAD of `factory/client-api`; commits a98824a api, c5eb126 transport, d7e0643 CLI tests, 36924ed runtime tests). The mutants ran in the worktree `.claude/worktrees/client-api-mut`, which was moved to 36924ed with `git checkout --detach`. Each mutant was applied alone, its diff saved as `mut-<ID>-r1.diff` (M27: `mut-M27.diff`), the tests ran once with `-race -count=1 -timeout 300s` (log `mut-<ID>-r1.log`, last line `exit status`), and the change was reverted. After the last revert `git status --short` and `git diff` of the worktree are empty. No mutant is committed. Commands A, T, C, R are the commands of the table above.

| ID | Change | Cmd | Exit | Failing tests | Killed |
|---|---|---|---|---|---|
| M1 | `api.go`: `if false && !loopbackHost(r.Host)` | A | 1 | TestCA_AC04_Host, TestCA_HeadIsGetWithoutBody | yes |
| M2 | `decode.go` `loopbackHost`: true for any name that starts with `localhost` or `127.` | A | 1 | TestCA_AC04_Host, TestCA_LoopbackHostLocalhostASCII | yes |
| M3 | `api.go` `tx`: `if false && !jsonMediaType(...)` | A | 1 | TestCA_AC03_RejectedRequests | yes |
| M4 | `api.go` `tx`: `io.ReadAll(r.Body)` (no `MaxBytesReader`) | A | 1 | TestCA_AC03_RejectedRequests | yes |
| M10 | `api.go`: the 405 answer uses `http.Error` | A | 1 | TestCA_AC03_RejectedRequests, TestCA_AC04_Host, TestCA_AC06_Problems | yes |
| M13 | `transport.go` `Send`: Tx frames go to the shared queue `q` | T | 1 | TestTxQueue_AC12a_OtherFramesKeepFullQueue, TestTxQueue_AC12c_StalledPeer, TestTxQueue_ClassificationOfBadHeader, TestTxQueue_OtherDropLogStepsIgnoreTxDrops | yes |
| M13 AC-12 (b) | same mutant, `go test -race -count=1 -timeout 500s -run TestCA_AC12b ./internal/runtime/` (`mut-M13-ac12b-r1.log`) | R | 1 | TestCA_AC12b_BurstWithOneNodeDown: `node 0 dropped 4 frames that are not Tx frames` (the round 0 run passed; CA-CODE-02 is closed) | yes |
| M14 | `transport.go` `Send`, Tx branch: no bound (goroutine waits for room), no drop count | T | 1 | TestTxQueue_AC12a_OtherFramesKeepFullQueue, TestTxQueue_AC12c_StalledPeer, TestTxQueue_OtherDropLogStepsIgnoreTxDrops | yes |
| M16 | `cmd/consensusctl/client.go`: output keeps the final newline | C | 1 | TestAC10_Success, TestAC10_DefaultAddress | yes |
| M27 | `decode.go` `surrogatesPaired`: return false for a high-surrogate escape and for the default `\u` case (rejects each valid escape) | `-run TestCA_AC01 ./internal/api/` | 1 | TestCA_AC01_ValidBodies/c, /e1_pair, /e2_escape_fffd | yes |
| M28 (new) | `decode.go`: `strings.EqualFold(host, "localhost")` in place of the ASCII compare | A | 1 | TestCA_LoopbackHostLocalhostASCII | yes |
| M29 (new) | `api.go`: `head := false && ...` (HEAD gives 405 again) | A | 1 | TestCA_HeadIsGetWithoutBody | yes |

Notes:
- M27 was run first on the working tree before the commit (`TestCA_AC01_ValidBodies/c, e1, e2` failed, the same result); the saved log and diff come from the run on the committed tree in the worktree.
- M28 and M29 are new mutants for the tests of CA-SEC-04 and CA-CODE-06. M13, M14 and M16 change files that the repair touched (`transport.go`) or tests that it changed (`client_test.go` of the CLI).
- Count: 12 of 12 killed, 0 survivors.

## Round 2 repairs

- CA-R2-01: the AC-17 (b) slow body is a valid request body (`{"key":"a","value":"1"}` plus spaces to 30 bytes), sent at 1 byte per second (commit 1ae87e1). Commit cebecbe changes the test design only (AC-17 (b) is not changed): the client sends until the server closes the connection or all 30 bytes are sent, then reads the answer with a read deadline of 5 s. Two `Errorf` assertions: (1) close or error answer within 12 s of the first byte; (2) the fake source got no call. On the correct code the test ends in about 10 s.
- M20 (no `ReadTimeout` in `NewServer`), worktree at cebecbe, diff `mut-M20-r2.diff`, log `mut-M20-r2.log` (command `go test -race -count=1 -timeout 300s -run TestCA_AC17 -v ./internal/api/`, exit 1). The server limit check `t.Fatalf("server limits ...")` stops the test before part (b) and (b) is not a separate test run, so that line was changed to `t.Logf` in the worktree only (the diff holds both edits; reverted). Result: `b slow body` fails (`the connection was not closed ... within 12 s of the first byte: it lived 30.004149041s`) and the parent fails on the no-call check (`SubmitTx got 1 calls, want none`). M20 is killed by both assertions.
- The worktree `client-api-mut` was reverted by hand (the factory driver denies `git checkout -- .`); `git status --short` is empty.

## Candidate 3 (cebecbe), all mutants

The worktree `.claude/worktrees/client-api-mut` was moved to cebecbe (`git checkout --detach`). Each of M1..M29 was applied alone by hand (latest diff form: `-r1` where it exists, M20 as `mut-M20-r2.diff` with the worktree-only `Logf` edit, M27 as `mut-M27.diff`; M5..M9, M11, M12, M15, M17..M19, M21..M26 from the first-round diffs), the kill command ran once with `-race -count=1 -timeout 300s` (log `mut-<ID>-r3.log`, last line `exit status: N`), and the change was reverted by hand. Commands A, N, T, R, C are the commands at the top of this file. After the last revert `git status --short` and `git diff --stat` of the worktree are empty. No mutant is committed. The extra information run "M13 AC-12 (b)" (`TestCA_AC12b`) was not repeated: the instruction was one run of the kill command for each mutant.

| ID | Cmd | Exit | Killing test or failure line | Killed |
|---|---|---|---|---|
| M1 | A | 1 | TestCA_AC04_Host, TestCA_HeadIsGetWithoutBody | yes |
| M2 | A | 1 | TestCA_AC04_Host, TestCA_LoopbackHostLocalhostASCII | yes |
| M3 | A | 1 | TestCA_AC03_RejectedRequests | yes |
| M4 | A | 1 | TestCA_AC03_RejectedRequests | yes |
| M5 | A | 1 | TestCA_AC03_RejectedRequests, FuzzTxRequest (seeds) | yes |
| M6 | A | 1 | TestCA_AC03_RejectedRequests | yes |
| M7 | A | 1 | TestCA_AC03_RejectedRequests, FuzzTxRequest (seeds) | yes |
| M8 | A | 1 | TestCA_AC02_SubmitResults | yes |
| M9 | A | 1 | TestCA_AC02_SubmitResults | yes |
| M10 | A | 1 | TestCA_AC03_RejectedRequests, TestCA_AC04_Host, TestCA_AC06_Problems | yes |
| M11 | R | 1 | TestCA_AC07a_FixedMembersAndNoKeyMaterial, TestCA_AC09_TransactionCommitsOnAllNodes, TestCA_AC18a_NotRunYet, TestCA_AC18b_AfterRun, TestCA_AC18c_GoneCallerDoesNotBlockTheLoop; 16 `DATA RACE` lines | yes |
| M12 | N | 1 | TestCA_AC08_Query | yes |
| M13 | T | 1 | TestTxQueue_AC12a_OtherFramesKeepFullQueue, TestTxQueue_AC12c_StalledPeer, TestTxQueue_ClassificationOfBadHeader, TestTxQueue_OtherDropLogStepsIgnoreTxDrops | yes |
| M14 | T | 1 | TestTxQueue_AC12a_OtherFramesKeepFullQueue, TestTxQueue_AC12c_StalledPeer, TestTxQueue_OtherDropLogStepsIgnoreTxDrops | yes |
| M15 | C | 1 | TestAC11_Rate, TestAC11_NotCommitted, TestAC11_Rejected, TestAC11_HeldAnswers, TestAC11_ReadsAfterHeightIncrease | yes |
| M16 | C | 1 | TestAC10_Success, TestAC10_DefaultAddress | yes |
| M17 | A | 1 | TestCA_AC05_Kv: `/kv/bin: status 200, want 422` | yes |
| M18 | A | 1 | TestCA_AC03_RejectedRequests, FuzzTxRequest (seeds) | yes |
| M19 | A | 1 | TestCA_AC03_RejectedRequests | yes |
| M20 (r2 form) | A | 1 | TestCA_AC17_ServerLimits/b_slow_body (`it lived 30.002757959s`) and `SubmitTx got 1 calls, want none` | yes |
| M21 | A | 1 | TestCA_AC17_ServerLimits | yes |
| M22 | C | 1 | TestAC10_Usage | yes |
| M23 | R | 1 | TestCA_AC18a_NotRunYet (10.01 s) | yes |
| M24 | R | 1 | `panic: test timed out after 5m0s`, running test TestCA_AC18c_GoneCallerDoesNotBlockTheLoop (hang; no `--- FAIL` line) | yes |
| M25 | C | 1 | TestAC11_HeldAnswers | yes |
| M26 | C | 1 | TestAC11_ReadsAfterHeightIncrease | yes |
| M27 | `-run TestCA_AC01 ./internal/api/` | 1 | TestCA_AC01_ValidBodies/c, /e1_pair, /e2_escape_fffd | yes |
| M28 | A | 1 | TestCA_LoopbackHostLocalhostASCII | yes |
| M29 | A | 1 | TestCA_HeadIsGetWithoutBody | yes |

Control runs (no mutant, same worktree at cebecbe, one run each): A `unmutated-api-r3.log` exit 0 (`ok`, 21.9 s); N `unmutated-node-r3.log` exit 0; T `unmutated-transport-r3.log` exit 0; R `unmutated-runtime-r3.log` exit 0; C `unmutated-cli-r3.log` exit 0.

Count: 29 of 29 killed, 0 survivors. M24 is killed by the 300 s limit (a hang), not by an assertion.
