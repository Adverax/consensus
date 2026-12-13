# Pre-review check, round 2 (task readme)

Candidate 3363afaeecc23723b2256d8eb7887b0fa54133de. This is not a review verdict.

## Gate command

Command: `/Users/romanmiakotin/go/src/github.com/adverax/proven/checks/bin/proven-check task readme --gate review`

Output (word for word): `proven-check task readme --gate review: PASS (0 fail, 0 warn)`

Exit code: 0

## SIM commands in README.md (grep `go run -buildvcs=true ./cmd/sim -seed`)

| README line | README command | Record | Record command equal | Record commit | exit |
|---|---|---|---|---|---|
| 198 | `go run -buildvcs=true ./cmd/sim -seed 42 -scenario sf1-equivocating-proposer` | SIM-1 | yes | 3363afa | 0 |
| 199 | `go run -buildvcs=true ./cmd/sim -seed 42 -scenario sf2-double-vote` | SIM-2 | yes | 3363afa | 0 |
| 200 | `go run -buildvcs=true ./cmd/sim -seed 42 -scenario sf3-silent` | SIM-3 | yes | 3363afa | 0 |
| 201 | `go run -buildvcs=true ./cmd/sim -seed 42 -scenario sf4-bad-signatures` | SIM-4 | yes | 3363afa | 0 |
| 202 | `go run -buildvcs=true ./cmd/sim -seed 42 -scenario sf5-partition` | SIM-5 | yes | 3363afa | 0 |
| 203 | `go run -buildvcs=true ./cmd/sim -seed 42 -scenario sf6-crash-restart` | SIM-6 | yes | 3363afa | 0 |

6 README lines, 6 records, no README line without a record, no record without a README line.

## Relative link targets in README.md

Search: `](...)` and `^[label]:` forms.

| README line | Target |
|---|---|
| 105 | docs/spec-map.md |
| 107 | proven/architecture |
| 274 | LICENSE |

No `[label]: ...` reference definitions found. LINKS record command: `git ls-files --error-unmatch docs/spec-map.md proven/architecture LICENSE`. It contains all 3 targets. Exit 0, commit 3363afa.

## Regression steps

9 records of kind full-regression, all on commit 3363afa, all exit 0: static, vuln, secrets, test-race, test-linux, sim-full, fuzz, demo-smoke, compose-smoke. (I did not compare them with the table "Regression steps" of the profile.)

## Other

- `git diff --stat 3363afa HEAD -- . ':!proven'` is empty.
- Baseline BASE ran on cf0173c. `git diff --stat 1d7e553 cf0173c -- . ':!proven'` is empty (same code as the base).
- Mutant note: 48 of 48 rows name 3363afa. `repro-r1.md` exists.

## Missing items

none
