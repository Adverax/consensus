# tcp-transport: smoke set on main

Date: 2026-12-12. Merge commit: 96da45770b815d528e1f629d9f22e49447f9a4da (`git merge --no-ff factory/tcp-transport` into `main`, no conflict, not pushed).

Identity check: `git diff --stat f28541a HEAD -- . ':!proven'` after the merge: empty (no output). The merged code equals the candidate.

| Command | Exit | Duration |
|---|---|---|
| `go build ./...` | 0 | under 1 s (cached) |
| `go vet ./...` | 0 | 2 s |
| `go run -buildvcs=true ./cmd/sim -seed 42` (run 1) | 0 | about 1 s |
| `go run -buildvcs=true ./cmd/sim -seed 42` (run 2, determinism pair) | 0 | about 1 s |
| `go test -race -count=1 -run 'TestSmokeSeed42\|TestDeterminismPair\|TestAC06_FaultRunDeterminism\|TestAC13\|TestAC15\|TestAC04a\|TestAC04b\|TestAC07_CrashRestart\|TestRT_AC06\|TestCC_AC07' ./internal/sim/` | 0 (ok) | 81 s |
| `make demo-smoke` | PASS (final line `ok .../e2e 17.251s`; exit seen through a pipe) | 17 s |

Sim runs: both `PASS seed=42 scenario=happy heights=[10 10 10 10] events=267`, equal digest 8f389c50d35ff7005e9ed5e8d07b8ecca285f6f0b7f19064ae8b6a9b855152d7.

Note: the sim CLI has no S-F1..S-F6 names. The sim tests above are the same stand-in as in earlier merges (S-F3 silent validator, S-F5 partition, S-F6 crash and restart, fault-run determinism).
