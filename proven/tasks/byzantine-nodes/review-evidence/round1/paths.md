# Changed paths (base ca37c23 to candidate 99c19e8, outside `proven/`)

Command: `git diff --name-status ca37c23 99c19e8 -- . ':!proven'`

```
M	cmd/sim/main_test.go
M	internal/archtest/arch_test.go
A	internal/byzantine/actor.go
A	internal/byzantine/actor_test.go
A	internal/byzantine/proposal.go
A	internal/byzantine/sync.go
A	internal/byzantine/vote.go
A	internal/sim/carried_test.go
M	internal/sim/oracle.go
M	internal/sim/runner/runner_test.go
A	internal/sim/scenario.go
A	internal/sim/scenario_test.go
M	internal/sim/sim.go
M	internal/sim/ws_test.go
```

Command: `git diff --stat ca37c23 99c19e8 -- . ':!proven'`

```
 cmd/sim/main_test.go               |  24 ++
 internal/archtest/arch_test.go     |   3 +
 internal/byzantine/actor.go        | 369 +++++++++++++++++++
 internal/byzantine/actor_test.go   | 726 +++++++++++++++++++++++++++++++++++++
 internal/byzantine/proposal.go     | 157 ++++++++
 internal/byzantine/sync.go         |  65 ++++
 internal/byzantine/vote.go         | 162 +++++++++
 internal/sim/carried_test.go       | 613 +++++++++++++++++++++++++++++++
 internal/sim/oracle.go             |   4 +
 internal/sim/runner/runner_test.go |  36 ++
 internal/sim/scenario.go           | 717 ++++++++++++++++++++++++++++++++++++
 internal/sim/scenario_test.go      | 706 ++++++++++++++++++++++++++++++++++++
 internal/sim/sim.go                |  92 ++++-
 internal/sim/ws_test.go            |  50 ++-
 14 files changed, 3713 insertions(+), 11 deletions(-)
```

The deletions are 10 lines in `internal/sim/sim.go` and 1 line in `internal/sim/ws_test.go` (`git diff --numstat`). `internal/sim/testdata/ws_base_digests.txt` is not changed (see `CAND-golden-diff` in verification.md).

## Diff files in this directory

All diffs: `git diff ca37c23 99c19e8 -- <paths>`.

| File | Paths | Lines |
|---|---|---|
| `diff-byzantine.patch` | `internal/byzantine` (5 files) | 1509 |
| `diff-sim-code.patch` | `internal/sim/oracle.go`, `internal/sim/scenario.go`, `internal/sim/sim.go` | 949 |
| `diff-sim-tests-carried.patch` | `internal/sim/carried_test.go` | 619 |
| `diff-sim-tests-scenario.patch` | `internal/sim/scenario_test.go` | 712 |
| `diff-sim-tests-ws.patch` | `internal/sim/ws_test.go` | 68 |
| `diff-other.patch` | `cmd/sim/main_test.go`, `internal/archtest/arch_test.go`, `internal/sim/runner/runner_test.go` | 103 |

## Coverage check

Check: the sorted unique set of `a/<path>` names from the `diff --git` headers of all six `diff-*.patch` files is compared with the sorted output of `git diff --name-only ca37c23 99c19e8 -- . ':!proven'`.
Result: 14 paths in each set; the two sets are equal. No changed path outside `proven/` is missing from the diff files, and no path appears in two files (14 `diff --git` headers in total).
