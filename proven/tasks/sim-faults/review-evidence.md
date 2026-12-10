# sim-faults: review evidence (bookkeeping, not normative)

Written by `proven:clerk`. The file gives facts only. It gives no verdict and no approval.

## Identity

- Candidate commit (evidence.json): 777e48ccba56c083fedd72cef4562c0cfc821172
- Candidate tree (evidence.json): 2407e8ef7c349b3023af0e0e9adeeaef89e64891
- Base: 6707574356cb30e373993d677c6eb1cee517acaa
- `git rev-parse HEAD`: a1a26d80e5be5ad12a4937cfb6292b2b73db9fa9
- Code commit: 6b34af1. `git diff --name-only 6b34af1 HEAD -- . ':!proven'` and `git diff --name-only 3512fcb 777e48c -- . ':!proven'` give no path. Commits after 6b34af1 change only `proven/`.
- Branch: factory/sim-faults. Contract revision 5, approval "mandate r6" (evidence.json).

## Diff stat (`git diff --stat 6707574 HEAD -- . ':!proven'`)

```
 internal/archtest/arch_test.go     |   2 +-
 internal/sim/disk.go               | 858 +++++++++++++++++++++++++++++++++++++
 internal/sim/disk_enum_test.go     | 226 ++++++++++
 internal/sim/disk_test.go          | 792 ++++++++++++++++++++++++++++++++++
 internal/sim/faults.go             | 258 +++++++++++
 internal/sim/faults_test.go        | 577 +++++++++++++++++++++++++
 internal/sim/runner/runner_test.go |  29 ++
 internal/sim/sim.go                | 179 ++++++--
 internal/wal/disk.go               |  35 ++
 9 files changed, 2923 insertions(+), 33 deletions(-)
```

## Changed code paths (`git diff --name-status 6707574 HEAD -- . ':!proven'`)

```
M	internal/archtest/arch_test.go
A	internal/sim/disk.go
A	internal/sim/disk_enum_test.go
A	internal/sim/disk_test.go
A	internal/sim/faults.go
A	internal/sim/faults_test.go
M	internal/sim/runner/runner_test.go
M	internal/sim/sim.go
A	internal/wal/disk.go
```

## Untracked files (`git status --short --untracked-files=all`)

```
 M proven/factory/denials.md
?? proven/factory/sessions/3f2064d4-ba44-486e-b811-207800dbbdc9.json
?? proven/factory/sessions/5b3cf3aa-e309-4b03-9f1f-662b6259caa1.json
```

No untracked file is outside `proven/`. No modified file is outside `proven/`. All three entries are in `proven/factory/`.

## Accepted interface contract and inputs (`git hash-object`)

| Item | Path | Revision | Blob |
|---|---|---|---|
| Interface contract | `proven/architecture/contracts.md` (section C11) | 15 (accepted (mandate), RAT-26, pending ratification) | 502e9c5d9f7163609c2339fd50937c01129cdefa |
| Task contract | `proven/tasks/sim-faults/goal.md` | 5 | e18f9795b46c360e4bb542d9762200a7fcf48c05 |
| Design | `proven/tasks/sim-faults/design.md` | not stated here | a64134b86dde15c9296a6a1e8f91097f818e0015 |

## Verification table (from evidence.json)

All items: exit 0, recorder proven-check. The Commit column gives what evidence.json records. A.test and A.check have a manifest, not a commit.

| ID | Command | Commit or manifest | Exit | Duration (ms) |
|---|---|---|---|---|
| BASE | `go test -race ./...` | 7db2f874f49a0efce62345b4bfbaa1a269af12ba | 0 | 3420 |
| BASE.check | `make check` | 7db2f874f49a0efce62345b4bfbaa1a269af12ba | 0 | 533 |
| A.test | `go test -race -count=1 ./...` | manifest sha256:c54344f0ad66c703d7a085f60086ea1dcd989b2e855576c427b33699f43ca4e6 | 0 | 10794 |
| A.check | `make check` | manifest sha256:c54344f0ad66c703d7a085f60086ea1dcd989b2e855576c427b33699f43ca4e6 | 0 | 449 |
| B.test | `go test -race -count=1 ./...` | 6b34af19cc36ca0c94a19fb8a4098cd78a9a4e0a | 0 | 10818 |
| B.check | `make check` | 6b34af19cc36ca0c94a19fb8a4098cd78a9a4e0a | 0 | 394 |
| AC13.sim42 | `go run -buildvcs=true ./cmd/sim -seed 42` | 3512fcb320e177a0dafb7111cc3084b759e7f226 | 0 | 502 |
| AC13.quick | `go run -buildvcs=true ./cmd/sim -mode quick` | 3512fcb320e177a0dafb7111cc3084b759e7f226 | 0 | 435 |
| AC13.deps | `go list -deps ./cmd/node` | 3512fcb320e177a0dafb7111cc3084b759e7f226 | 0 | 107 |
| REG.static | `make check` | 3512fcb320e177a0dafb7111cc3084b759e7f226 | 0 | 487 |
| REG.vuln | `make vuln` | 3512fcb320e177a0dafb7111cc3084b759e7f226 | 0 | 1683 |
| REG.secrets | `make secrets` | 3512fcb320e177a0dafb7111cc3084b759e7f226 | 0 | 388 |
| REG.test-race | `go test -race ./...` | 3512fcb320e177a0dafb7111cc3084b759e7f226 | 0 | 10678 |
| REG.test-linux | `make test-linux` | 3512fcb320e177a0dafb7111cc3084b759e7f226 | 0 | 12293 |
| REG.sim-full | `make sim-full` | 3512fcb320e177a0dafb7111cc3084b759e7f226 | 0 | 1503 |
| REG.fuzz-long | `make fuzz FUZZTIME=5m` | 3512fcb320e177a0dafb7111cc3084b759e7f226 | 0 | 3915531 |
| REG.demo-smoke | `make demo-smoke` | 3512fcb320e177a0dafb7111cc3084b759e7f226 | 0 | 6908 |
| REG.compose-smoke | `make compose-smoke` | 3512fcb320e177a0dafb7111cc3084b759e7f226 | 0 | 19048 |

Logs: `proven/tasks/sim-faults/evidence/<ID>.log` (REG items: `REG.<step>.log`).

## Gate result

`proven-check task sim-faults --gate review` gives exit 1: FAIL (2 fail, 0 warn).

- evidence.stale: evidence A.test ran on sha256:c54344f0ad66c703d7a085f60086ea1dcd989b2e855576c427b33699f43ca4e6, not on the candidate
- evidence.stale: evidence A.check ran on sha256:c54344f0ad66c703d7a085f60086ea1dcd989b2e855576c427b33699f43ca4e6, not on the candidate

## Diagnostic note (not recorded evidence)

Seed 1328081 in profile `happy` fails `liveness` with heights [3 4 4 4] after 117 events. The result is identical on base 6707574 and on the candidate. The failure was there before the task. The profile full mode runs seeds 1..1000, so this seed is outside it.

## Full code diff

- Path: `proven/tasks/sim-faults/evidence/review-diff.patch`
- Command: `git diff 6707574 HEAD -- . ':!proven'`
- Lines: 3159
- SHA-256: 22accd522b1d1b78dbec9f3205de85cd9af3c3345c4943ff5bf1bd1d5667c442
