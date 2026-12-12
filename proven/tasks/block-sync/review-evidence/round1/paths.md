# Changed paths, base 4395f43 to candidate 9ecfdaf (outside `proven/`)

`git diff --name-status 4395f43 9ecfdaf -- . ':!proven'`

```
M	Makefile
A	e2e/threeofour_test.go
M	internal/node/node.go
A	internal/node/risk19_test.go
A	internal/node/sync.go
A	internal/node/sync_test.go
M	internal/runtime/runtime.go
M	internal/runtime/runtime_test.go
A	internal/runtime/sync_test.go
M	internal/sim/faults.go
M	internal/sim/sim.go
A	internal/sim/sync_test.go
M	internal/sim/testdata/ws_base_digests.txt
M	internal/sim/ws_test.go
M	internal/transport/transport.go
```

`git diff --stat 4395f43 9ecfdaf -- . ':!proven'`

```
 Makefile                                  |   2 +-
 e2e/threeofour_test.go                    |  73 +++
 internal/node/node.go                     | 117 +++--
 internal/node/risk19_test.go              |  77 +++
 internal/node/sync.go                     | 276 ++++++++++
 internal/node/sync_test.go                | 794 ++++++++++++++++++++++++++++
 internal/runtime/runtime.go               |  71 ++-
 internal/runtime/runtime_test.go          | 112 ++--
 internal/runtime/sync_test.go             | 579 +++++++++++++++++++++
 internal/sim/faults.go                    |   3 +
 internal/sim/sim.go                       | 125 ++++-
 internal/sim/sync_test.go                 | 838 ++++++++++++++++++++++++++++++
 internal/sim/testdata/ws_base_digests.txt |  94 ++--
 internal/sim/ws_test.go                   |  17 +-
 internal/transport/transport.go           |  47 +-
 15 files changed, 3025 insertions(+), 200 deletions(-)
```

## Split of the full diff (files in this directory)

| File | Command | Lines | Files in the diff (`diff --git` count) |
|---|---|---|---|
| `diff-node.patch` | `git diff 4395f43 9ecfdaf -- internal/node` | 1409 | 4 |
| `diff-sim.patch` | `git diff 4395f43 9ecfdaf -- internal/sim` | 1192 | 5 |
| `diff-runtime-transport-e2e.patch` | `git diff 4395f43 9ecfdaf -- internal/runtime internal/transport e2e Makefile` | 1067 | 6 |

Union check: 4 + 5 + 6 = 15 files; the name list has 15 entries. Node: node.go, risk19_test.go, sync.go, sync_test.go. Sim: faults.go, sim.go, sync_test.go, testdata/ws_base_digests.txt, ws_test.go. Runtime, transport, e2e, Makefile: Makefile, e2e/threeofour_test.go, runtime.go, runtime_test.go, runtime/sync_test.go, transport.go. Each name-list entry is in exactly one part. The count of files agrees; the per-file match was done by directory prefix, not by a path-by-path comparison tool.
