# Identity, review round 2 (task demo)

Draft evidence by the clerk. Facts only.

## Commits (`git rev-parse`)

| Name | Short | Full |
|---|---|---|
| base | 7e35dbb | 7e35dbb20464dd26badc0f3c6c0ecf8cb3218636 |
| previous code | cfac8b8 | cfac8b849780b6dd6ecc5376da4f133f55a44c41 |
| candidate (recorded) | 452b7b0 | 452b7b09fd05a85c84bdcde9179d7e1a034ea328 |
| candidate code commit | dec73fd | dec73fdd05d0e783767ab4d95809432e1441c7c6 |
| HEAD at the regression run | 7298597 | 72985979fb3c748ddb09b7b098b1deb631fccc34 |

`evidence.json` candidate: commit 452b7b09fd05a85c84bdcde9179d7e1a034ea328, tree c439fc5ddc321c73733f92342045293e5236aae1.
The regression items record commit 72985979fb3c748ddb09b7b098b1deb631fccc34 (HEAD; later commits than dec73fd change only `proven/`, as the coordinator states).

## Diffs in this folder

- `diff-r1.patch`: `git diff cfac8b8 dec73fd -- . ':!proven'` (242 lines; 7 files changed, 69 insertions, 20 deletions).
- `diff-full.patch`: `git diff 7e35dbb dec73fd -- . ':!proven'` (2916 lines; 17 files changed, 2306 insertions, 242 deletions).

## `git diff --name-status cfac8b8 dec73fd -- . ':!proven'`

```
M	cmd/byznode/main_test.go
M	cmd/node/http_test.go
M	e2e/compose_test.go
M	e2e/demo_test.go
M	e2e/demomake_test.go
M	e2e/restartsync_test.go
M	internal/archtest/arch_test.go
```

## `git status --short` (before the folder `review-evidence/round2/` was written and before the commit)

```
 M proven/factory/denials.md
 M proven/tasks/demo/evidence.json
 M proven/tasks/demo/evidence/REG.compose-smoke.log
 M proven/tasks/demo/evidence/REG.demo-smoke.log
 M proven/tasks/demo/evidence/REG.fuzz.log
 M proven/tasks/demo/evidence/REG.secrets.log
 M proven/tasks/demo/evidence/REG.test-linux.log
 M proven/tasks/demo/evidence/REG.test-race.log
 M proven/tasks/demo/runs.jsonl
?? proven/factory/sessions/a74fff7c-2626-4f41-a834-3d37b0c9a44f.json
?? proven/factory/sessions/eb104da2-57bc-4802-9308-ca0d96c0744a.json
?? proven/tasks/demo/evidence-notes/e2e_head.tmp
```

All dirty paths are under `proven/`. No dirty path is outside `proven/`.
