# Review evidence: identity (task client-api)

Draft by the clerk. Facts only. No verdict.

## Commits

- Base: `100c7bc0aaaa5b8b8c1cb202dedf2176be4fab96`
- Candidate (code): `8f29322ef4a4b2c5e6c037530023b1ba78669fcc`
- HEAD at the time of the package: `bdf3d8f29f2f394eff15853c7976c5fe5d724f05`
- Branch: `factory/client-api`

Command: `git rev-parse 100c7bc 8f29322`

## Code difference between the candidate and HEAD

Command: `git diff --stat 8f29322 HEAD -- . ':!proven'`
Result: empty (0 lines). HEAD differs from the candidate only in `proven/`.

## Untracked files outside `proven/` and `.claude/`

Command: `git status --short --untracked-files=all -- . ':!proven' ':!.claude'`
Result: empty (none).

## Changed paths outside `proven/` (base to candidate)

Command: `git diff --name-status 100c7bc 8f29322 -- . ':!proven'` (21 paths: 11 added, 10 modified)

```
A	cmd/consensusctl/client.go
A	cmd/consensusctl/client_test.go
M	cmd/consensusctl/evidence.go
M	cmd/consensusctl/evidence_test.go
A	cmd/consensusctl/load.go
A	cmd/consensusctl/load_test.go
M	cmd/consensusctl/main.go
M	cmd/node/main.go
A	cmd/node/server_test.go
M	internal/api/api.go
M	internal/api/api_test.go
A	internal/api/client_test.go
A	internal/api/decode.go
M	internal/node/node.go
A	internal/node/query_test.go
A	internal/runtime/client.go
A	internal/runtime/client_test.go
M	internal/runtime/runtime.go
M	internal/runtime/ws_test.go
M	internal/transport/transport.go
A	internal/transport/txqueue_test.go
```

## Line counts per file (added, deleted)

Command: `git diff --numstat 100c7bc 8f29322 -- . ':!proven'`

```
126	0	cmd/consensusctl/client.go
263	0	cmd/consensusctl/client_test.go
4	2	cmd/consensusctl/evidence.go
1	1	cmd/consensusctl/evidence_test.go
259	0	cmd/consensusctl/load.go
286	0	cmd/consensusctl/load_test.go
15	1	cmd/consensusctl/main.go
5	1	cmd/node/main.go
28	0	cmd/node/server_test.go
188	32	internal/api/api.go
7	0	internal/api/api_test.go
590	0	internal/api/client_test.go
172	0	internal/api/decode.go
20	0	internal/node/node.go
159	0	internal/node/query_test.go
82	0	internal/runtime/client.go
750	0	internal/runtime/client_test.go
15	1	internal/runtime/runtime.go
3	1	internal/runtime/ws_test.go
38	6	internal/transport/transport.go
155	0	internal/transport/txqueue_test.go
```

## Patch files (all in `proven/tasks/client-api/review-evidence/`)

Each made with `git diff 100c7bc 8f29322 -- <paths>`, run from the repository root.

| File | Paths | Size (lines) | Files in patch (`diff --git` count) |
|---|---|---|---|
| `diff-api.patch` | `internal/api`, `cmd/node` | 1111 | 6 |
| `diff-runtime-node.patch` | `internal/runtime`, `internal/node` | 1103 | 6 |
| `diff-transport.patch` | `internal/transport` | 269 | 2 |
| `diff-cli.patch` | `cmd/consensusctl` | 1034 | 7 |
| `diff-other.patch` | all other paths outside `proven/` (pathspec excludes the four groups above and `proven`) | 0 | 0 |
| `diff-contracts.patch` | `git diff 100c7bc HEAD -- proven/architecture/contracts.md` | 57 | 1 |

Code patches total: 3517 lines, 21 files.

### Files per patch (from the name-status list)

- `diff-api.patch`: `internal/api/api.go`, `internal/api/api_test.go`, `internal/api/client_test.go`, `internal/api/decode.go`, `cmd/node/main.go`, `cmd/node/server_test.go`
- `diff-runtime-node.patch`: `internal/runtime/client.go`, `internal/runtime/client_test.go`, `internal/runtime/runtime.go`, `internal/runtime/ws_test.go`, `internal/node/node.go`, `internal/node/query_test.go`
- `diff-transport.patch`: `internal/transport/transport.go`, `internal/transport/txqueue_test.go`
- `diff-cli.patch`: `cmd/consensusctl/client.go`, `client_test.go`, `evidence.go`, `evidence_test.go`, `load.go`, `load_test.go`, `main.go`
- `diff-other.patch`: none

### Union check

Union of the files in the four code patches plus `diff-other.patch`: 6 + 6 + 2 + 7 + 0 = 21 files. The name-status list has 21 paths. Each path of the name-status list appears in exactly one patch (compared by the lists above). The union equals the name-status list.

## Accepted interface contracts

See `contracts.md` in this folder.
