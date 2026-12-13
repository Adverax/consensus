# Review package r2 - task spec-map (draft by clerk, facts only)

## 1. Identity

- `git rev-parse f8be730 f8be730^{tree} HEAD`:
  - f8be7301e619d5b886a51205c55a9c69f0958efa
  - 45eff3a9aad9ab99bd9bad169b7e445edc6512fb
  - 2cf0ad08f57c3cd19c94e5a87770c2dd7377e50e
- `git diff --stat f8be730 HEAD -- . ':!proven'`: empty (no product change between candidate and HEAD).
- `git diff --name-status 652f82d f8be730 -- . ':!proven'`:
  - A docs/spec-map.md
  - A docs/specmap_test.go
  - A internal/consensus/specmap_facts_test.go
- `git diff --stat 652f82d f8be730 -- . ':!proven'`: 3 files, 976 insertions, 0 deletions.

## 2. AC-05 (a): .go files changed vs 652f82d

- docs/specmap_test.go (680 lines added)
- internal/consensus/specmap_facts_test.go (112 lines added)
- `git cat-file -e 652f82d:<path>` for both: exit 128 ("exists on disk, but not in '652f82d'"). Neither existed at 652f82d.
- docs/spec-map.md: also exit 128 at 652f82d (not a .go file).
- Both .go files are test files (`_test.go`). No other .go file changed.

## 3. Patches

- `proven/tasks/spec-map/evidence-notes/review-diff-r2.patch`: `git diff 652f82d f8be730 -- . ':!proven'`, 994 lines.
- `proven/tasks/spec-map/evidence-notes/review-repair-r1.patch`: `git diff 7f4bd34 f8be730 -- . ':!proven'`, 453 lines.

## 4. Evidence (proven/tasks/spec-map/evidence.json)

| id | kind | step | exit | commit |
|---|---|---|---|---|
| BASE | baseline | - | 0 | f966c28 (f966c2822d9ccb19e381add6e209e3b70369993b) |
| REG.static | full-regression | static | 0 | 56496d4 |
| REG.vuln | full-regression | vuln | 0 | 56496d4 |
| REG.secrets | full-regression | secrets | 0 | 56496d4 |
| REG.test-race | full-regression | test-race | 0 | 56496d4 |
| REG.test-linux | full-regression | test-linux | 0 | 56496d4 |
| REG.sim-full | full-regression | sim-full | 0 | 56496d4 |
| REG.fuzz | full-regression | fuzz | 0 | 56496d4 |
| REG.demo-smoke | full-regression | demo-smoke | 0 | 56496d4 |
| REG.compose-smoke | full-regression | compose-smoke | 0 | 56496d4 |

- Commit 56496d4 is 56496d412bf2d739fdd75002595e13762029f4ab. It is not the candidate commit f8be730. Fact from the recorded files: commit 56496d4 is a `proven:` commit made after f8be730 (git log); `git diff --stat f8be730 HEAD -- . ':!proven'` is empty.
- Other fields: base.commit 652f82d116d8b8ea855ebe5e3bc6deacbf5a799a; contract revision 3, approval "mandate r10"; candidate commit f8be7301e619d5b886a51205c55a9c69f0958efa, tree 45eff3a9aad9ab99bd9bad169b7e445edc6512fb.
- `review` field: verdict CHANGES_REQUIRED, commit 7f4bd340416e068c3e1b813beff428921d4d958c, round 1, open blocker 0, major 1.
- `proven-check task spec-map --gate review`: `proven-check task spec-map --gate review: PASS (0 fail, 0 warn)`

## 5. Pointers

- `proven/tasks/spec-map/evidence-notes/ac02d.md` (and `ac02d.json`)
- `proven/tasks/spec-map/evidence-notes/mutants.md`
- `proven/tasks/spec-map/review.md`: heading "Round 1 - candidate 7f4bd34 (tree 3dd1780) - CHANGES_REQUIRED" at line 43.
- Earlier files in the same directory: `review-package.md`, `review-diff.patch`.
