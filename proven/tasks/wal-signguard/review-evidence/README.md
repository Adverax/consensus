# Review evidence package: wal-signguard

## Identity

- Base: e9faf55eead0c77d7b5b9b2f760c05b9b31fe154
- Candidate: 193ff0579b106a9fb0edfeb3c5d84101524e2d10 (branch `factory/wal-signguard`)
- Candidate tree: 05826d4e9b677224eccebd1ac1480ca963237f2b
- Diff command: `git diff e9faf55 193ff0579b -- <paths>`, with `proven/` excluded (except `diff-contracts.patch`).
- Untracked files outside `proven/` and `bin/`: none.
- Coverage: the union of the six code patches covers every path of `git diff --name-only e9faf55 193ff0579b -- . ':!proven'`. No path is uncovered.

## Patch files (all in this directory)

| File | Paths | Bytes |
|---|---|---|
| `diff-wal.patch` | `internal/wal` | 94284 |
| `diff-node.patch` | `internal/node` | 110762 |
| `diff-consensus.patch` | `internal/consensus` | 2915 |
| `diff-sim.patch` | `internal/sim` | 34351 |
| `diff-runtime.patch` | `internal/runtime` | 28368 |
| `diff-cmd-e2e-build.patch` | `cmd/`, `e2e/`, `Makefile`, `docker-compose.yml` (no other path changed) | 17376 |
| `diff-contracts.patch` | `proven/architecture/contracts.md` (12 insertions, 2 deletions) | 9112 |

## Changed paths (added / deleted lines)

### diff-wal.patch
- internal/wal/atomic.go +125 -0
- internal/wal/blocks.go +134 -0
- internal/wal/blocks_test.go +295 -0
- internal/wal/codec.go +450 -0
- internal/wal/crash_test.go +294 -0
- internal/wal/disk_test.go +444 -0
- internal/wal/export_test.go +17 -0
- internal/wal/file.go +119 -0
- internal/wal/fixtures_test.go +282 -0
- internal/wal/fuzz_test.go +98 -0
- internal/wal/mem.go +63 -4
- internal/wal/osdisk.go +214 -0
- internal/wal/segment_test.go +383 -0

### diff-node.patch
- internal/node/export_test.go +32 -0
- internal/node/guard.go +106 -0
- internal/node/ingress_test.go +1 -1
- internal/node/kvapp_test.go +1 -1
- internal/node/mempool_test.go +1 -1
- internal/node/node.go +118 -61
- internal/node/node_test.go +1 -1
- internal/node/restart.go +189 -0
- internal/node/retransmit_split_test.go +1 -1
- internal/node/retransmit_test.go +27 -4
- internal/node/ws_crash_test.go +93 -0
- internal/node/ws_gap_test.go +166 -0
- internal/node/ws_guard_test.go +571 -0
- internal/node/ws_helpers_test.go +604 -0
- internal/node/ws_log_test.go +72 -0
- internal/node/ws_os_test.go +139 -0
- internal/node/ws_restart_test.go +681 -0

### diff-consensus.patch
- internal/consensus/consensus.go +6 -4
- internal/consensus/restore_test.go +19 -0

### diff-sim.patch
- internal/sim/chaincommit_test.go +4 -4
- internal/sim/faults_test.go +35 -5
- internal/sim/helpers_test.go +14 -0
- internal/sim/sim.go +188 -36
- internal/sim/testdata/ws_base_digests.txt +50 -0
- internal/sim/ws_test.go +305 -0

### diff-runtime.patch
- internal/runtime/chaincommit_test.go +10 -6
- internal/runtime/runtime.go +62 -9
- internal/runtime/runtime_test.go +18 -3
- internal/runtime/ws_test.go +572 -0

### diff-cmd-e2e-build.patch
- Makefile +3 -2
- cmd/node/main.go +10 -4
- cmd/node/main_test.go +20 -5
- docker-compose.yml +6 -6
- e2e/compose_test.go +15 -1
- e2e/e2e_test.go +4 -1
- e2e/restart_test.go +184 -0

## Pointers (repository-relative)

- Task contract: `proven/tasks/wal-signguard/goal.md` (r5)
- Interface contracts: `proven/architecture/contracts.md` (r18); the change from base is `diff-contracts.patch`
- ADRs in `proven/architecture/adr/`: `ADR-0005-wal-sign-order.md`, `ADR-0006-storage-files.md`, `ADR-0008-deployment-shape.md`
- Threat model: `proven/architecture/threat-model.md` (T-08, T-14..T-17)
- Machine record: `proven/tasks/wal-signguard/evidence.json`
- Evidence logs in `proven/tasks/wal-signguard/evidence/`: `BASE-*`, `REG.*`, `AC16-*`, `AC18-*`
- Mutants: `proven/tasks/wal-signguard/evidence/mutants/mutants.md`
- Changed tests: `proven/tasks/wal-signguard/evidence/changed-tests.md`
- Explanation: `proven/tasks/wal-signguard/explanation.md`
