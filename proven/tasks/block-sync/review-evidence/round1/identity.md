# Identity (review round 1, task block-sync)

Branch `factory/block-sync`. Written by the clerk. Facts only.

## Commands and output

`git rev-parse 9ecfdaf HEAD 4395f43`

```
9ecfdaf077c0e90cbfcac67af4b430a41abc796e
dd55e119e75a46b26399b1e9fc24cfafe5c690b0
4395f4308ea43e3a949c12cd1b1b3334d347a052
```

Tree hashes (`git rev-parse <rev>^{tree}`):

| Revision | Tree |
|---|---|
| 9ecfdaf (candidate code) | 27772d676a3b53d0ae12728482e05fd3345d67c3 |
| HEAD dd55e11 | 4c54897fe5ec286f67332f9e8e90ebf2273eebf0 |
| 4395f43 (base) | f0a6627ebee67b1edabfa4f8a2d905a5a5fcd0f5 |

`evidence.json` candidate: commit 9ecfdaf077c0e90cbfcac67af4b430a41abc796e, tree 27772d676a3b53d0ae12728482e05fd3345d67c3 (agrees). Base: 4395f4308ea43e3a949c12cd1b1b3334d347a052.

`git diff --stat 9ecfdaf HEAD -- . ':!proven'`: empty (no output). Same command for 9ecfdaf..8368f8b and 9ecfdaf..ec0f4c5 (the commits on which recorded runs started): empty.

`git status --short` (at the time of writing, before this package was added):

```
 M proven/factory/denials.md
?? proven/factory/sessions/7310077a-8095-4b1a-b12e-0d76e2313294.json
?? proven/factory/sessions/feb3a0fc-a335-4b7a-bf44-f02b6e554699.json
```

All three are under `proven/factory/`. No code path is dirty. The files of this package (`proven/tasks/block-sync/review-evidence/round1/`) are also untracked.

`git log --oneline 4395f43..HEAD`:

```
dd55e11 proven: block-sync full regression run on 9ecfdaf
ec0f4c5 proven: block-sync AC-16 mutants and candidate checks on 9ecfdaf
8368f8b proven: block-sync candidate 9ecfdaf recorded; steps 1-3 results
9ecfdaf block-sync: current-connection filter, start barrier removed, TCP catch-up tests (R-06, R-09, R-12 (g))
256c3d6 block-sync: BufferDrops view and AC-14 (d) check of the buffer drop before the catch-up
d829e7b block-sync: sim Reply, connection values, sync record and catch-up tests (R-07, R-08, R-12)
97cb115 proven: block-sync baseline run
d646b76 block-sync: node sync (R-01..R-05, R-11)
866b41d proven: block-sync delivery started (base 4395f43, branch factory/block-sync)
```

## Gate

Command: `/Users/romanmiakotin/go/src/github.com/adverax/proven/checks/bin/proven-check task block-sync --gate review`

Output (word for word):

```
proven-check task block-sync --gate review: PASS (0 fail, 0 warn)
```

Exit code: 0.

## Notes (facts)

- Base commit for the diff is 4395f43. The baseline runs in `evidence.json` ran on f28541a (the base code, per the coordinator: "code = f28541a"). Both `BASE-*` runs are recorded with commit f28541a16c10bf31e9c8de8f016d8f9ae7c194df.
- Tree of 8368f8b: 845068e2753ccb1b4b4b4e1446398a78a880f6ec. Tree of ec0f4c5: c0ef3ca918a7cbf215bd09f9c9bcb0c0737e7167. Both differ from the 9ecfdaf tree only under `proven/` (empty non-proven diff above).
