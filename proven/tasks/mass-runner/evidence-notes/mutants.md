# Mutants of A-05 (AC-10), candidate 8880c37

Each mutant was applied in the detached worktree `bin/mr-mut` (base 8880c37), run once, and reverted (`git -C bin/mr-mut diff --stat` empty before the next mutant). No mutant is committed. Logs are in this directory. Go: go1.27.5.

| ID | File:line | Change (one line) | Paired check | Result | Evidence |
|---|---|---|---|---|---|
| M1 | internal/sim/mix.go:172 | `switch seed % 10` to `switch seed * 0` (all seeds `fault-free`) | `go test -C bin/mr-mut ./internal/sim -run TestMR_AC03a -count=1` | killed | mut-M1.log: `no seed of sf6-crash-restart`, `FAIL` |
| M2 | cmd/sim/main.go:100 | repeat line prints `sim.ScenarioHappy` in place of `scenario` | `go test -C bin/mr-mut ./cmd/sim -run TestMR_AC01d -count=1` | killed | mut-M2.log: `repeat: ... -seed 15 -scenario happy`, `FAIL` |
| M3 | internal/sim/workload.go:119 | the `bad(...)` call for "eligible transaction in no committed block" removed | `go test -C bin/mr-mut ./internal/sim -run TestMR_AC05c -count=1` | killed | mut-M3.log: `failure "" (), want "workload"` |
| M4 | internal/sim/workload.go:132 | duplicate rule `< commitWindow` to `< 0` | `go test -C bin/mr-mut ./internal/sim -run TestMR_AC05d -count=1` | killed | mut-M4.log: `failure "" (), want "workload"` |
| M5 | internal/sim/sim.go:591 | `if s.workloadLate(...)` to `if false && s.workloadLate(...)` (time-limit result stays `liveness`) | `go test -C bin/mr-mut ./internal/sim -run TestMR_AC05g -count=1` | killed | mut-M5.log: `failure "liveness" ..., want "workload"` |
| M6 | cmd/sim/main.go:54 | mode default `sim.ScenarioMix` to `sim.ScenarioHappy` | `go test -C bin/mr-mut ./cmd/sim -run TestMR_AC01b -count=1` | killed | mut-M6.log: `FAIL` (run printed 4 seeds, 266 events per seed) |
| M7 | internal/sim/mix.go:170 | `rand.NewPCG(seed, mixTag)` to `rand.NewPCG(rand.Uint64(), mixTag)` (global source) | `go test -C bin/mr-mut ./internal/sim -run TestMR_AC02a` and `./internal/sim/runner -run TestMR_AC02b` | killed (both) | mut-M7a.log: `two runs differ`; mut-M7b.log: `seed 137: parallel and single runs differ` |
| M8 | internal/sim/mix.go:244 | scenario seed `uint64(j/len(Scenarios))+12*(mixHash(seed)>>24)` to `seed` | `go test -C bin/mr-mut ./internal/sim -run TestMR_AC03c -count=1` | killed (not equivalent) | mut-M8.log: `S-F6 variants ... want 4 crashed nodes, 3 answer kinds, 2 crash types, 3 offsets of b`; sf3, sf4 miss nodes |
| P1 | internal/node/node.go:284 | `retransmit()` returns at once (no resend of own proposals and known votes) | `go run -C bin/mr-mut -buildvcs=true ./cmd/sim -mode full` | killed | mut-P1.log: 331 `FAIL`, all `invariant=liveness`; last line `1000 seeds, 1653112 events, exit 1` |
| P1 happy | same | same | `... ./cmd/sim -mode full -scenario happy` | passes with P1 (as A-05 expects) | mut-P1-happy.log: 0 `FAIL`, `1000 seeds, 267317 events, exit 0` |
| P2 | internal/node/sync.go:133 | `startAttempt` returns at once (block sync never starts) | `go run -C bin/mr-mut -buildvcs=true ./cmd/sim -mode full` | killed | mut-P2.log: 564 `FAIL`, all `invariant=liveness`; last line `1000 seeds, 9282667 events, exit 1` |
| P3 | internal/evidence/evidence.go:147 | `Observe` does not append the Evidence to the list and returns `false` | `go run -C bin/mr-mut -buildvcs=true ./cmd/sim -mode full` | killed | mut-P3.log: 68 `FAIL`, all `invariant=scenario` (for example seed 8, `sf1-equivocating-proposer`: `no proposal Evidence for validator 0`); last line `1000 seeds, 2836713 events, exit 1` |

Counts: 8 of 8 runner mutants killed (M8 not equivalent: with s' = seed the S-F3, S-F4 and S-F6 variants of R-03 do not all occur); 3 of 3 product mutants killed with the failure name of A-05.
