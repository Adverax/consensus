# Identity of the demo candidate (review round 1)

Written by proven:clerk. Facts only. No verdict.

## Commits

| Item | Value |
|---|---|
| Base | 7e35dbb20464dd26badc0f3c6c0ecf8cb3218636 (`git rev-parse 7e35dbb`) |
| Candidate (recorded) | 36735d7035d9b904d2dcf57af5635f19558c7535 (`git rev-parse 36735d7`), tree ddc56a769d99d77ea59a9faf47d0ee871a9bd86f |
| Code commit | cfac8b849780b6dd6ecc5376da4f133f55a44c41 (`git rev-parse cfac8b8`) |
| HEAD at the time of the run | 9f67797f5a650ee80b825a3b006c201a63ad5051 |

Commits after cfac8b8 change only `proven/` (excluded from the candidate identity). The regression run recorded its items on commit 9f67797.

## Files in this package

- `diff-code.patch`: `git diff 7e35dbb cfac8b8 -- . ':!proven'` (2867 lines).
- `diff-proven.patch`: `git diff 7e35dbb 9f67797 -- proven/architecture proven/ratification.md` (74 lines).

## Diff stat, `git diff --stat 7e35dbb cfac8b8 -- . ':!proven'`

```
 Dockerfile                       |  16 +-
 Makefile                         |  54 ++++-
 cmd/byznode/main.go              | 158 +++++++++++++
 cmd/byznode/main_test.go         | 195 ++++++++++++++++
 cmd/consensusctl/main.go         | 119 +++++++++-
 cmd/consensusctl/volumes_test.go | 121 ++++++++++
 cmd/node/http_test.go            | 117 ++++++++++
 docker-compose.yml               |  87 ++++---
 e2e/compose_test.go              | 476 ++++++++++++++++++++++++++++++++-------
 e2e/demo_test.go                 | 429 +++++++++++++++++++++++++++++++++++
 e2e/demomake_test.go             | 332 +++++++++++++++++++++++++++
 e2e/e2e_test.go                  | 116 ++--------
 e2e/restartsync_test.go          | 212 +++++++++++++++++
 internal/archtest/arch_test.go   |  46 ++++
 internal/runtime/runtime.go      |  13 +-
 internal/runtime/sync_test.go    |   2 +-
 internal/runtime/ws_test.go      |   6 +-
 17 files changed, 2257 insertions(+), 242 deletions(-)
```

## Changed paths, `git diff --name-status 7e35dbb cfac8b8 -- . ':!proven'`

```
M	Dockerfile
M	Makefile
A	cmd/byznode/main.go
A	cmd/byznode/main_test.go
M	cmd/consensusctl/main.go
A	cmd/consensusctl/volumes_test.go
A	cmd/node/http_test.go
M	docker-compose.yml
M	e2e/compose_test.go
A	e2e/demo_test.go
A	e2e/demomake_test.go
M	e2e/e2e_test.go
A	e2e/restartsync_test.go
M	internal/archtest/arch_test.go
M	internal/runtime/runtime.go
M	internal/runtime/sync_test.go
M	internal/runtime/ws_test.go
```

Added: 8 paths. Modified: 9 paths. Deleted: 0 paths.

## `git status --short` (before the commit of this package)

```
 M proven/factory/denials.md
 M proven/tasks/demo/evidence.json
 M proven/tasks/demo/runs.jsonl
?? proven/factory/sessions/a74fff7c-2626-4f41-a834-3d37b0c9a44f.json
?? proven/factory/sessions/eb104da2-57bc-4802-9308-ca0d96c0744a.json
?? proven/tasks/demo/evidence-notes/e2e_head.tmp
?? proven/tasks/demo/evidence/REG.*.log (9 files)
?? proven/tasks/demo/review-evidence/
```

Note: `proven/factory/*` and `proven/tasks/demo/evidence-notes/e2e_head.tmp` are not task files. They are not in the commit of this package.

## Accepted contracts

| Contract | Identity |
|---|---|
| Task contract | `proven/tasks/demo/goal.md` revision 3, section "Interface contracts". Status: ready. Approval line: "mandate r10, issue rule, contract review round 2 (PASS on r2; r3 = r2 plus the round 2 minor remedies and notes only; `review.md`). The owner approved the mandate, not this contract." |
| Interface contracts | `proven/architecture/contracts.md` revision 22, including the section "C7 note (revision 22)". Its Status line: accepted (mandate) by the coordinator, task demo, RAT-175, 2026-12-13, pending owner ratification. |
| Threat model | `proven/architecture/threat-model.md` revision 14 (T-17, T-18, T-27 text; task demo, RAT-178). Its Status line: draft revision 14. |

The text of both changes is in `diff-proven.patch`. RAT-175 to RAT-178 appear in it.

## Recorded base run

`evidence.json` item BASE (`go test -race ./...`, exit 0) has the commit 7ea9d7732a3b5ee606f4153cead056f514e9a5ce. The base of the task is 7e35dbb. This is a recorded fact. The gate `proven-check task demo --gate review` gives PASS (see `verification.md`).
