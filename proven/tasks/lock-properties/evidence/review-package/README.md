# Review package: lock-properties

Base: 8db0addd293a51520540d40031317dda321390ba
Candidate: a77bc6c0c18edbe4781e38c9ed765b3ff70f5dfc, tree 14e6b730f438e64672b12e6556391d791d13e9b1
HEAD when the package was made: 66a8b4ce727eecf951cff14a33125a91580e0f97 (commits after the candidate change only `proven/`; see `identity.txt`).

## Files in this package

| File | Content | Lines |
|---|---|---|
| `diff-code.patch` | `git diff 8db0add a77bc6c -- . ':(exclude)proven'` (full patch, not split: under 2500 lines) | 1983 |
| `diff-proven.patch` | `git diff 8db0add a77bc6c -- proven/tasks/lock-properties/explanation.md proven/tasks/lock-properties/goal.md` (the note and the r7 contract change; goal r7 was committed in 2271c4b, before a77bc6c) | 126 |
| `paths.txt` | `git diff --name-status 8db0add a77bc6c`, then the untracked files in scope at HEAD | see file |
| `identity.txt` | rev-parse lines, the stat of code between candidate and HEAD, the result of `proven-check task lock-properties --gate review` | see file |

## Accepted contracts the reviewer must use

- `proven/tasks/lock-properties/goal.md` r7
- `proven/architecture/contracts.md` r15, section C1 (frozen) and the C2 retransmission rule
- `proven/architecture/threat-model.md` r9: T-04, T-05, T-10
- `proven/architecture/adr/` ADR-0002 and ADR-0003
- `proven/tasks/consensus-core/goal.md` r4

## Changed paths (added/deleted lines, `git diff --numstat 8db0add a77bc6c`)

Code and tests:

| Path | + | - |
|---|---|---|
| `internal/consensus/lockprops_named_test.go` | 393 | 0 |
| `internal/consensus/lockprops_net_test.go` | 426 | 0 |
| `internal/consensus/lockprops_oracle_test.go` | 289 | 0 |
| `internal/consensus/lockprops_sched_test.go` | 211 | 0 |
| `internal/consensus/lockprops_seq_test.go` | 365 | 0 |
| `internal/consensus/testdata/fuzz/FuzzCoreSequence/line29-101` | 2 | 0 |
| `internal/consensus/testdata/fuzz/FuzzCoreSequence/lockmoved-26` | 2 | 0 |
| `internal/consensus/testdata/fuzz/FuzzCoreSequence/lockset-1` | 2 | 0 |
| `internal/consensus/testdata/fuzz/FuzzCoreSequence/newheight-1` | 2 | 0 |
| `internal/consensus/testdata/fuzz/FuzzCoreSequence/nillock-3` | 2 | 0 |
| `internal/sim/lockprops_sim_test.go` | 160 | 0 |
| `internal/sim/sim.go` | 31 | 2 |

Records in `proven/` (all paths are in `paths.txt`):

| Path | + | - |
|---|---|---|
| `proven/plan.md` | 1 | 1 |
| `proven/project.md` | 1 | 1 |
| `proven/ratification.md` | 2 | 1 |
| `proven/requirements.md` | 3 | 2 |
| `proven/tasks/lock-properties/evidence.json` | 49 | 0 |
| `proven/tasks/lock-properties/evidence/BASE.check.log` | 2 | 0 |
| `proven/tasks/lock-properties/evidence/BASE.log` | 15 | 0 |
| `proven/tasks/lock-properties/evidence/BASE.sim42.log` | 1 | 0 |
| `proven/tasks/lock-properties/evidence/mutants/M1.diff` | 13 | 0 |
| `proven/tasks/lock-properties/evidence/mutants/M1.log` | 58 | 0 |
| `proven/tasks/lock-properties/evidence/mutants/M2.diff` | 13 | 0 |
| `proven/tasks/lock-properties/evidence/mutants/M2.log` | 49 | 0 |
| `proven/tasks/lock-properties/evidence/mutants/M3.diff` | 13 | 0 |
| `proven/tasks/lock-properties/evidence/mutants/M3.log` | 62 | 0 |
| `proven/tasks/lock-properties/evidence/mutants/M4.diff` | 14 | 0 |
| `proven/tasks/lock-properties/evidence/mutants/M4.log` | 67 | 0 |
| `proven/tasks/lock-properties/evidence/mutants/M5.diff` | 13 | 0 |
| `proven/tasks/lock-properties/evidence/mutants/M5.log` | 63 | 0 |
| `proven/tasks/lock-properties/evidence/mutants/M6.diff` | 13 | 0 |
| `proven/tasks/lock-properties/evidence/mutants/M6.log` | 56 | 0 |
| `proven/tasks/lock-properties/evidence/mutants/README.md` | 27 | 0 |
| `proven/tasks/lock-properties/evidence/mutants/candidate.log` | 47 | 0 |
| `proven/tasks/lock-properties/explanation.md` | 85 | 0 |
| `proven/tasks/lock-properties/goal.md` | 6 | 5 |
| `proven/tasks/lock-properties/runs.jsonl` | 3 | 0 |
| `proven/tasks/lock-properties/state.md` | 26 | 15 |

## Recorded evidence (`proven/tasks/lock-properties/evidence.json`)

Log paths are under `proven/tasks/lock-properties/evidence/`. The `commit` column is the commit that the record names.

| ID | Kind | Command | Exit | Commit | Log |
|---|---|---|---|---|---|
| BASE | baseline | `go test -race ./...` | 0 | 52eebdf | `BASE.log` |
| BASE.check | baseline | `make check` | 0 | 52eebdf | `BASE.check.log` |
| BASE.sim42 | baseline | `go run -buildvcs=true ./cmd/sim -seed 42` | 0 | 52eebdf | `BASE.sim42.log` |
| C.ac-tests | check | `go test -race -count=1 -v -run 'TestLP_\|FuzzCoreSequence' ./internal/consensus ./internal/sim` | 0 | 890de74 | `C.ac-tests.log` |
| C.race | check | `go test -race -count=1 ./...` | 0 | 890de74 | `C.race.log` |
| C.sim42a | check | `go run -buildvcs=true ./cmd/sim -seed 42` | 0 | 890de74 | `C.sim42a.log` |
| C.sim42b | check | `go run -buildvcs=true ./cmd/sim -seed 42` | 0 | 890de74 | `C.sim42b.log` |
| C.quick | check | `go run -buildvcs=true ./cmd/sim -mode quick` | 0 | 890de74 | `C.quick.log` |
| C.diff-frozen | check | `git diff --stat 8db0add -- proven/architecture/contracts.md internal/types internal/node internal/runtime internal/wal internal/chain internal/app internal/api internal/transport cmd Makefile go.mod` | 0 | 890de74 | `C.diff-frozen.log` |
| C.diff-core | check | `git diff --stat 8db0add -- internal/consensus ':(exclude)*_test.go' ':(exclude)internal/consensus/testdata'` | 0 | 890de74 | `C.diff-core.log` |
| C.diff-sim | check | `git diff --stat 8db0add -- internal/sim ':(exclude)*_test.go'` | 0 | 890de74 | `C.diff-sim.log` |
| C.diff-tree | check | `git diff --stat 8db0add -- . ':(exclude)proven'` | 0 | 890de74 | `C.diff-tree.log` |
| C.status | check | `git status --short -- . ':(exclude)proven'` | 0 | 890de74 | `C.status.log` |
| REG.static | full-regression | `make check` | 0 | 890de74 | `REG.static.log` |
| REG.vuln | full-regression | `make vuln` | 0 | 890de74 | `REG.vuln.log` |
| REG.secrets | full-regression | `make secrets` | 0 | 890de74 | `REG.secrets.log` |
| REG.test-race | full-regression | `go test -race ./...` | 0 | 890de74 | `REG.test-race.log` |
| REG.test-linux | full-regression | `make test-linux` | 0 | 890de74 | `REG.test-linux.log` |
| REG.sim-full | full-regression | `make sim-full` | 0 | 890de74 | `REG.sim-full.log` |
| REG.fuzz | full-regression | `make fuzz FUZZTIME=30s` | 0 | 890de74 | `REG.fuzz.log` |
| REG.demo-smoke | full-regression | `make demo-smoke` | 0 | 890de74 | `REG.demo-smoke.log` |
| REG.compose-smoke | full-regression | `make compose-smoke` | 0 | 890de74 | `REG.compose-smoke.log` |

Other recorded data in `evidence.json`: base 8db0addd293a51520540d40031317dda321390ba; contract revision 7, approval "mandate r9"; candidate a77bc6c0c18edbe4781e38c9ed765b3ff70f5dfc, tree 14e6b730f438e64672b12e6556391d791d13e9b1.

Mutant evidence (AC-06): `proven/tasks/lock-properties/evidence/mutants/README.md` (M1 to M6 with diffs and logs, and `candidate.log`).
