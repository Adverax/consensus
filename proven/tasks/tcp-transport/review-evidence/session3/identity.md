# Identity (review package session 3, task tcp-transport)

Written by the clerk. Facts only. No verdict.

## Commits and trees

| Item | Value |
|---|---|
| Checkout | `/Users/romanmiakotin/factory/consensus`, branch `factory/tcp-transport` |
| HEAD (when the package was made) | `95b2548923b6c02a0fdc0b3de8e72dbc235688bf` |
| HEAD tree | `16cbb95c086a9a2e4da6cc66e04076d9e18314af` |
| Candidate code commit | `f28541a16c10bf31e9c8de8f016d8f9ae7c194df` |
| Candidate tree (`git rev-parse f28541a^{tree}`) | `ad93d9faa8725d31d19be3a84829ddc95dd46138` (equal to `candidate.tree` in `evidence.json`) |
| Baseline code commit | `9983be4f9fd370ac098efb360af9eda06d19e9be` (tree `5119ba76ad4bdd6b43d973b84ec5358051fb0e90`) |
| Base commit of `evidence.json` | `8621673ff3c208719678bb18b35533f5b59b04e1` |

Exclusion from the candidate identity: only `proven/`.

## Code identity checks (read-only Git)

| Command | Result |
|---|---|
| `git diff --stat f28541a HEAD -- . ':!proven'` | empty (0 bytes of output): the code at HEAD is identical to the candidate code |
| `git diff --stat 8621673 9983be4 -- . ':!proven'` | empty (0 bytes of output): base commit and baseline code are identical outside `proven/` |
| `git diff f28541a 2e9d0e9 -- . ':!proven'` | empty |
| `git diff f28541a e4ae8a4 -- . ':!proven'` | empty |
| `git diff f28541a 6ef2295 -- . ':!proven'` | NOT empty (coordinator correction after review round 2, TT-R2-01): `transport.go` 32 lines, `tt_test.go` 323 lines; 6ef2295 is the round 1 candidate, before the round 1 and round 2 repairs |
| `git diff --stat 9983be4 f28541a -- . ':!proven'` | 4 files changed, 1270 insertions(+), 44 deletions(-) (see `changed-paths.txt`) |
| `git status --short --untracked-files=all` (before this package was written) | empty (clean) |
| `git ls-files --others --exclude-standard` (before this package was written) | empty: no untracked files in scope |

Commits that `evidence.json` names for the runs (`2e9d0e9`, `e4ae8a4`) have the same code as `f28541a` outside `proven/` (the diff commands above). The commit of the earlier review verdict (`6ef2295`) has different code (correction, TT-R2-01). Coordinator check after the review, at HEAD fb219bb plus records: `git diff --stat f28541a 2e9d0e9|e4ae8a4|HEAD -- . ':!proven'` empty for each; `git status --short` clean.

## Worktrees (`git worktree list`)

```
/Users/romanmiakotin/factory/consensus               95b2548 [factory/tcp-transport]
/Users/romanmiakotin/factory/consensus/bin/tt-base   9983be4 (detached HEAD)
/Users/romanmiakotin/factory/consensus/bin/tt-base2  8621673 (detached HEAD)
/Users/romanmiakotin/factory/consensus/bin/tt-cand   f28541a (detached HEAD)
/Users/romanmiakotin/factory/consensus/bin/tt-mut    f28541a (detached HEAD)
```

I did not examine the state of the files inside the four extra worktrees.

## Pre-review check

Command: `/Users/romanmiakotin/go/src/github.com/adverax/proven/checks/bin/proven-check task tcp-transport --gate review`

Result (word for word): `proven-check task tcp-transport --gate review: PASS (0 fail, 0 warn)`. Exit status 0.

## Facts to know before the review

- `evidence.json` field `review` holds the earlier verdict `CHANGES_REQUIRED` (round 1, commit `6ef2295`, open: blocker 0, major 2). This is the record of an earlier review. The gate accepts it.
- `evidence.json` has no item with commit `f28541a`. Items ran on `2e9d0e9` and `e4ae8a4`; their code is identical to `f28541a` (see above). See `evidence-summary.md`.
- The text of `evidence/AC08-mutants.md` line 59 says "all 14 mutants"; its session 2 section (line 64) says "All 17 mutants". See `evidence-summary.md`.
- Tests that cite no TT-/AC ID in `internal/transport/tt_test.go` or `internal/types/tt_frame_test.go`: AC-05, AC-07, AC-08, AC-09 (existing tests and runs). See `mapping.md`.
