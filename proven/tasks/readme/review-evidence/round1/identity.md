# Identity (task readme, review round 1)

Draft by the clerk. Facts only.

| Item | Value | Command |
|---|---|---|
| Base | 1d7e553bfd030d48f0054f4f99d971e5cc2a3c98 | `git rev-parse 1d7e553` |
| Candidate (code) | ab41b4a9ea3471818ed088ed9dd745904ff49424 | `git rev-parse ab41b4a` |
| Candidate tree | 2fa7305e5b66e11dc93997173218c7019de75efb | `git rev-parse ab41b4a^{tree}` |
| HEAD | 3ca7554525a5bf08bb6e77fda27751e09adafa1f | `git rev-parse HEAD` |
| Code diff, candidate to HEAD | empty (no output) | `git diff --stat ab41b4a HEAD -- . ':!proven'` |
| sha256 of `diff.patch` | 8244e9abb60f215fae9176d6059129d8e63e1c3617590a70f10394e8673fdad1 | `shasum -a 256 proven/tasks/readme/review-evidence/round1/diff.patch` |

`evidence.json` candidate: commit ab41b4a9ea3471818ed088ed9dd745904ff49424, tree 2fa7305e5b66e11dc93997173218c7019de75efb (same as above).
`evidence.json` base: 1d7e553bfd030d48f0054f4f99d971e5cc2a3c98.

## Files in this package

- `diff.patch`: `git diff 1d7e553 ab41b4a -- . ':!proven'` (1261 lines). It has the code changes only (`README.md`, `docs/readme_test.go`).
- `paths.txt`: `git diff --name-status 1d7e553 ab41b4a` (13 paths, including `proven/`).

Paths in `paths.txt`:
- code: `M README.md`, `A docs/readme_test.go`
- proven/: `proven/owner-queue.md`, `proven/plan.md`, `proven/project.md`, `proven/ratification.md`, `proven/requirements.md`, `proven/risks.md` (all M); `proven/tasks/readme/{evidence.json,goal.md,outcome.json,review.md,state.md}` (all A)

## Commits after the base

```
3ca7554 proven: readme candidate ab41b4a recorded
772dda3 readme: records of the checks, the regression run and the mutants K1..K43 (candidate ab41b4a)
ab41b4a readme: reword the goroutine rule, one report for a performance figure
bcd7944 readme: public README and its check (docs/readme_test.go)
cf0173c proven: readme delivery started (base 1d7e553, contract r4)
```

Commits 3ca7554, 772dda3 and cf0173c: the `git diff --stat ab41b4a HEAD -- . ':!proven'` result is empty, so they change no code outside `proven/`.

## `git status --short` at the time of this package

These are driver files and this package. They are not task files.

```
 M proven/factory/denials.md
?? proven/factory/sessions/0e5bf1a6-8330-4d64-828d-01da6eeca40f.json
?? proven/factory/sessions/45ea4756-fb86-4c67-b11d-86ee3018c746.json
?? proven/factory/sessions/a74fff7c-2626-4f41-a834-3d37b0c9a44f.json
?? proven/factory/sessions/dd1ddb19-9ecb-48d1-ae5d-65de7fc25525.json
?? proven/factory/sessions/ea13c853-700e-4172-b072-2f8f0d2a9967.json
?? proven/factory/sessions/eb104da2-57bc-4802-9308-ca0d96c0744a.json
?? proven/tasks/demo/evidence-notes/e2e_head.tmp
?? proven/tasks/readme/review-evidence/
```

`proven/tasks/demo/evidence-notes/e2e_head.tmp` belongs to the task `demo`, not to `readme`. No dirty or untracked path is outside `proven/`.
