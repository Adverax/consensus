# Identity, review round 3 (task demo)

Draft evidence by the clerk. No verdict.

- Base: 7e35dbb20464dd26badc0f3c6c0ecf8cb3218636
- Previous code (round 2): dec73fdd05d0e783767ab4d95809432e1441c7c6
- Candidate (evidence.json): e4e078961b0d0b12b9f56325e2dc94300db7c0a3, tree 290b09af4d22b81769a3b12b02fa3e1917bfc3b4
- Code commit: 9728af82de75caf3a81a8766ba722893edb5c20b (later commits change only proven/)
- HEAD at regression run: 279c875b02af737d54ff6e14b0394876d673a81f

`git rev-parse HEAD e4e0789 9728af8 7e35dbb dec73fd` gave, in this order: 279c875b..., e4e07896..., 9728af82..., 7e35dbb2..., dec73fdd... (full IDs above).

## `git diff --name-status dec73fd 9728af8 -- . ':!proven'`

```
M	cmd/byznode/main_test.go
M	cmd/node/http_test.go
M	e2e/compose_test.go
M	e2e/demomake_test.go
M	e2e/restartsync_test.go
```

## `git status --short` (before the commit of this package)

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

All changes are under `proven/`. No code file is modified or untracked.

## Patches

- `diff-r2.patch`: `git diff dec73fd 9728af8 -- . ':!proven'`
- `diff-full.patch`: `git diff 7e35dbb 9728af8 -- . ':!proven'`
