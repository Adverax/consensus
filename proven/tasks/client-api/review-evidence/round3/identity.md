# client-api review evidence, round 3: identity

Checkout: `/Users/romanmiakotin/factory/consensus`. Read-only Git only. No tests were run.

## 1. Commit hashes (`git rev-parse 100c7bc 36924ed cebecbe HEAD`)

| Name | Hash |
|---|---|
| base | 100c7bc0aaaa5b8b8c1cb202dedf2176be4fab96 |
| candidate 2 (code) | 36924ed3ee0f21993a7a3bf9affb95802d7efa23 |
| candidate 3 (code) | cebecbe65c0e984f3c118511a30525d31f4b765c |
| HEAD | b59759df385f084bb6899995fbac79cc72ff9593 |

## 2. Code difference between candidate 3 and HEAD

Command: `git diff --stat cebecbe HEAD -- . ':!proven'`
Result: empty (0 lines of output). HEAD differs from candidate 3 only in `proven/`.

## 3. Untracked files outside `proven/` and `.claude/`

Command: `git ls-files --others --exclude-standard -- . ':!proven' ':!.claude'`
Result: none (0 lines of output).

## 4. Name-status, repair round R2 (36924ed to cebecbe)

Command: `git diff --name-status 36924ed cebecbe -- . ':!proven'`

2 lines:

```
M	cmd/consensusctl/main.go
M	internal/api/client_test.go
```

## 5. Name-status, full (100c7bc to cebecbe)

Command: `git diff --name-status 100c7bc cebecbe -- . ':!proven'`

21 lines (13 A, 8 M):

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

## 6. Patch files (this directory)

| File | Command | Lines | `diff --git` headers | SHA-256 |
|---|---|---|---|---|
| diff-r2.patch | `git diff 36924ed cebecbe -- . ':!proven'` | 72 | 2 | 89e1d890ff3acbc71bb3d950d7f5e88e925132dfd8802a747900b1e3c4b37fcb |
| diff-full.patch | `git diff 100c7bc cebecbe -- . ':!proven'` | 3759 | 21 | 1c5eab33a4a78e9227b21d0eaab25bdf6b6b8e7a5769c23905c7dddee6ac0fb6 |

## 7. Path check against `round2/identity.md` section 4

- `diff-full.patch` has 21 `diff --git` headers and the name-status list in section 5 has 21 paths.
- Each of the 21 paths in `round2/identity.md` section 4 (extracted with `grep -E '^\| [AM] \|'`) is in the section 5 list, and each of the 21 section 5 paths is in the round 2 list (`grep -cxFf` in both directions: 21 and 21). The status letters (13 A, 8 M) agree with the round 2 table.
- Result: the two path lists are equal. The 2 paths of R2 (section 4) are in the 21.
