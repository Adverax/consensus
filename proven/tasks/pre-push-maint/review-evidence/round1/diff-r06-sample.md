# R-06 mechanical change: db32424

Written by `proven:clerk`. The command output below is quoted. The removed tokens are not copied (they hold the user name).

## Counts

| Item | Result |
|---|---|
| `git diff --stat c7f3841 db32424` summary line | `63 files changed, 1058 insertions(+), 989 deletions(-)` |
| `git diff --name-only c7f3841 db32424 \| wc -l` | 63 |
| Files of db32424 outside `proven/` | 0 |
| Files of db32424 that are not in the 53-file R-06 list | 10 (see below) |
| Over the 53 R-06 files only: summary line | `53 files changed, 897 insertions(+), 897 deletions(-)` |
| Changed lines over the 53 files (insertions + deletions) | 1794 (897 + 897; the numbers are equal, so each changed line is replaced by one line) |
| Helper check record `AC09` (`go run bin/ppm/r06/main.go verify c7f3841 HEAD`, exit 0, recorded on commit 251c206) | last line: `files=53 equal=53` |
| Files of the 53 changed after db32424 (`git diff --name-only db32424 464512f` against the list) | 0 |

The task text says "the 53 R-06 files of commit db32424". The commit holds 63 files: the 53 R-06 files plus these 10 coordinator or task records, which are not marker replacements:

```
proven/owner-queue.md
proven/plan.md
proven/project.md
proven/ratification.md
proven/requirements.md
proven/risks.md
proven/tasks/pre-push-maint/goal.md
proven/tasks/pre-push-maint/outcome.json
proven/tasks/pre-push-maint/review.md
proven/tasks/pre-push-maint/state.md
```

The list of the 53 is in `identity.md`, section (b). `git diff c7f3841 db32424 --name-only` gives these 63 paths; removing the 10 above gives that list of 53. The sorted list of the 53 is the same set as the `M` paths of (b) in `identity.md` (the 53 names were taken from the 63 by removing the 10; the helper record `files=53` agrees with the count).

## Added tokens

Command: `git diff --word-diff=porcelain c7f3841 db32424 -- proven <10 files excluded by pathspec> | grep '^+[^+]' | sort -u`, limited to lines that start with `+` (added tokens only).

Result over the 53 files:

- Distinct added tokens that start with `~/` or with a backtick followed by `~/`: 136 (all other added tokens listed next are not counted in this number).
- Distinct added tokens that do not start with `~/` (3), all with the `~/` marker inside, after a quote or an option prefix:
  - `"~/factory/consensus":/src:ro` (a quote before the marker)
  - `-c04out=~/factory/consensus/bin/kvapp-c04/base2.txt","exit":0,"duration_ms":11010,"manifest":"sha256:2c34e11c3ea3b9cf4e7c370924376a4cfa76e38bfd025bcd4133795ca5f644bd"}` (kv-app `runs.jsonl`: a JSON text of the line; the part after the marker is the original text of the token)
  - `-c04out=~/factory/consensus/bin/kvapp-c04/cand2.txt","exit":0,"duration_ms":10909,"manifest":"sha256:6e87f910dab666cf116b8bb0c46dfe5643461aec7a27ba0c110cd988bcd36f62"}` (same file)
- Every one of the 139 distinct added tokens contains the marker `~/`. No added token without it.
- Distinct added token prefixes (the part up to the second `/`, after an optional quote, backtick or `-c04out=`): 2 — `~/factory` and `~/go`.
  - Count of distinct added tokens by prefix: `~/factory` 104 + 2 (`-c04out=`) + 5 (backtick) + 1 (quote) = 112; `~/go` 26 + 1 (backtick) = 27. Total 139.

No marker `-HOME` occurs among the added tokens of the 53 files in this word-diff (the tokens shown start with `~/`).

## Whole commit (63 files), for comparison

Over all 63 files, the added tokens also include ordinary words from the added prose of the 10 coordinator or task files (for example `ready`, `c7f3841`, `(A-01)`). This is expected for those 10 files; the 53-file figure above is the R-06 result.

## Note on tokens

The shown tokens start with `~/`; the Git word-diff splits at white space, so the long tokens are paths with a line suffix such as `:197`. The removed tokens are not copied.
