# client-api review evidence, round 2: identity

Checkout: `/Users/romanmiakotin/factory/consensus`. Read-only Git only. No tests were run.

## 1. Commit hashes (`git rev-parse 100c7bc 8f29322 36924ed HEAD`)

| Name | Hash |
|---|---|
| base | 100c7bc0aaaa5b8b8c1cb202dedf2176be4fab96 |
| candidate 1 | 8f29322ef4a4b2c5e6c037530023b1ba78669fcc |
| candidate 2 (code) | 36924ed3ee0f21993a7a3bf9affb95802d7efa23 |
| HEAD | 8f03b3ff4df9d4c9925be87b1dba77735e93fe85 |

## 2. Code difference between candidate 2 and HEAD

Command: `git diff --stat 36924ed HEAD -- . ':!proven'`
Result: empty (0 lines of output). HEAD differs from candidate 2 only in `proven/`.

## 3. Untracked files outside `proven/` and `.claude/`

Command: `git ls-files --others --exclude-standard -- . ':!proven' ':!.claude'`
Result: none (0 lines of output).

## 4. Changed paths, base to candidate 2

Command: `git diff --name-status 100c7bc 36924ed -- . ':!proven'`

21 paths (13 added, 8 modified). Line counts are from `git diff --numstat 100c7bc 36924ed -- . ':!proven'`.

| Status | Path | Added | Deleted | Patch file |
|---|---|---|---|---|
| A | cmd/consensusctl/client.go | 126 | 0 | diff-cli.patch |
| A | cmd/consensusctl/client_test.go | 277 | 0 | diff-cli.patch |
| M | cmd/consensusctl/evidence.go | 4 | 2 | diff-cli.patch |
| M | cmd/consensusctl/evidence_test.go | 1 | 1 | diff-cli.patch |
| A | cmd/consensusctl/load.go | 259 | 0 | diff-cli.patch |
| A | cmd/consensusctl/load_test.go | 286 | 0 | diff-cli.patch |
| M | cmd/consensusctl/main.go | 15 | 1 | diff-cli.patch |
| M | cmd/node/main.go | 5 | 1 | diff-api.patch |
| A | cmd/node/server_test.go | 28 | 0 | diff-api.patch |
| M | internal/api/api.go | 192 | 31 | diff-api.patch |
| M | internal/api/api_test.go | 7 | 0 | diff-api.patch |
| A | internal/api/client_test.go | 686 | 0 | diff-api.patch |
| A | internal/api/decode.go | 190 | 0 | diff-api.patch |
| M | internal/node/node.go | 20 | 0 | diff-runtime-node.patch |
| A | internal/node/query_test.go | 159 | 0 | diff-runtime-node.patch |
| A | internal/runtime/client.go | 82 | 0 | diff-runtime-node.patch |
| A | internal/runtime/client_test.go | 761 | 0 | diff-runtime-node.patch |
| M | internal/runtime/runtime.go | 15 | 1 | diff-runtime-node.patch |
| M | internal/runtime/ws_test.go | 3 | 1 | diff-runtime-node.patch |
| M | internal/transport/transport.go | 53 | 19 | diff-transport.patch |
| A | internal/transport/txqueue_test.go | 196 | 0 | diff-transport.patch |

Totals: 3,365 added lines and 57 deleted lines (sum of the columns).

## 5. Repair round, candidate 1 to candidate 2

Command: `git diff --numstat 8f29322 36924ed -- . ':!proven'`

7 paths changed. All 7 are among the 21 paths above.

| Path | Added | Deleted |
|---|---|---|
| cmd/consensusctl/client_test.go | 43 | 29 |
| internal/api/api.go | 6 | 1 |
| internal/api/client_test.go | 102 | 6 |
| internal/api/decode.go | 19 | 1 |
| internal/runtime/client_test.go | 14 | 3 |
| internal/transport/transport.go | 25 | 23 |
| internal/transport/txqueue_test.go | 41 | 0 |

## 6. Patch files (all in this directory)

| File | Command | Lines | Bytes | Files (`diff --git` headers) | SHA-256 |
|---|---|---|---|---|---|
| diff-r1.patch | `git diff 8f29322 36924ed -- . ':!proven'` | 492 | 20427 | 7 | 7055b06e9a3a5bf8f83c1303402f14271348bc63633d00e6865b328ad90291b5 |
| diff-api.patch | `git diff 100c7bc 36924ed -- internal/api cmd/node` | 1229 | 45008 | 6 | 574093da2bab69b67d8d12696c6c13d3cc763b8cd724182edcf2ef69a48f33fc |
| diff-runtime-node.patch | `git diff 100c7bc 36924ed -- internal/runtime internal/node` | 1114 | 37217 | 6 | 93f9fd37be88d27f0d9c58b4f3f7dd2f656090a6c073a554b84d737814ed611a |
| diff-transport.patch | `git diff 100c7bc 36924ed -- internal/transport` | 338 | 12424 | 2 | 1a93e4c861f38bb44c3106c3635b137066b47c2bead50ff3c332a4cd6a5dc177 |
| diff-cli.patch | `git diff 100c7bc 36924ed -- cmd/consensusctl` | 1048 | 34135 | 7 | f622b3b0cae8b6e10c99a303babf93f67780f06a7baf608493a4e11e4aa92978 |
| diff-other.patch | `git diff 100c7bc 36924ed -- . ':!proven' ':!internal/api' ':!cmd/node' ':!internal/runtime' ':!internal/node' ':!internal/transport' ':!cmd/consensusctl'` | 0 | 0 | 0 | e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855 (empty file) |

The five concern patches have 6 + 6 + 2 + 7 + 0 = 21 `diff --git` headers, and 1229 + 1114 + 338 + 1048 = 3,729 lines in total.

## 7. Union check

The sorted list of `git diff --name-only 100c7bc 36924ed -- internal/api cmd/node internal/runtime internal/node internal/transport cmd/consensusctl` (21 paths) is equal to the sorted list of `git diff --name-only 100c7bc 36924ed -- . ':!proven'` (21 paths), and to the paths of the name-status list in section 4. `diff-other.patch` is empty. No path is in two concern patches (6 + 6 + 2 + 7 = 21).
