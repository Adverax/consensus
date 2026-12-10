# sim-faults: review evidence package, round 2 (draft by clerk)

This file lists facts. It is not a review verdict and not an approval.

## Identities

| Item | Value |
|---|---|
| Base commit | 6707574356cb30e373993d677c6eb1cee517acaa |
| Candidate (evidence.json) | 4fdff5525805720dbe30971c42f8886bdac43fd2, tree 04ff0021bbe68a256b6c1df6a671db10bec8a3e7 |
| Candidate code commit | 5156e6c0bf78c130a0fe0bc37be01b87b5d4009a |
| Round 1 reviewed candidate | 777e48c (code commit 6b34af19cc36ca0c94a19fb8a4098cd78a9a4e0a) |
| HEAD at check time | a153f666c7bd4c11f73053d8c61667ce989ec2fb (branch factory/sim-faults) |
| Identity exclusion | only `proven/` |
| Code diff 4fdff55..HEAD outside `proven/` | empty (no output of `git diff --stat 4fdff55 HEAD -- . ':!proven'`) |
| Code diff 5156e6c..4fdff55 outside `proven/` | empty |

## 1. Gate

Command: `/Users/romanmiakotin/go/src/github.com/adverax/proven/checks/bin/proven-check task sim-faults --gate review`

Exit status: 0. Output, word for word: `proven-check task sim-faults --gate review: PASS (0 fail, 0 warn)`

## 2. Patches (outside `proven/`)

| Path | Command | Lines | sha256 |
|---|---|---|---|
| `proven/tasks/sim-faults/evidence/review-diff-r2-repair.patch` | `git diff 6b34af1 5156e6c -- . ':!proven'` | 931 | 86d0220908cdcbf4bdb66f5ebfa6afb1bfe6e36559b65e86d66aab3a27e08f54 |
| `proven/tasks/sim-faults/evidence/review-diff-r2-full.patch` | `git diff 6707574 HEAD -- . ':!proven'` | 3667 | 00732eae80c3801c18da91a5259df57c2bf47eff0538eee624d684d186b806ed |

Round 1 patch (earlier package): `proven/tasks/sim-faults/evidence/review-diff.patch`.

## 3. Working tree

| Check | Result |
|---|---|
| `git status --short` | Two untracked files, both in `proven/`: the two patches above |
| `git ls-files --others --exclude-standard` | The same two files |
| Untracked files in scope (outside `proven/`) | none |

## 4. Changed paths

Base 6707574 to HEAD, outside `proven/` (`git diff --name-status 6707574 HEAD -- . ':!proven'`):

| Status | Path |
|---|---|
| M | internal/archtest/arch_test.go |
| A | internal/sim/disk.go |
| A | internal/sim/disk_enum_test.go |
| A | internal/sim/disk_test.go |
| A | internal/sim/faults.go |
| A | internal/sim/faults_test.go |
| M | internal/sim/runner/runner_test.go |
| M | internal/sim/sim.go |
| A | internal/wal/disk.go |

Repair delta 6b34af1..5156e6c (`--name-status` and `--numstat`):

| Status | Path | Added | Removed |
|---|---|---|---|
| M | internal/sim/disk.go | 124 | 66 |
| M | internal/sim/disk_test.go | 248 | 0 |
| M | internal/sim/faults.go | 20 | 6 |
| M | internal/sim/faults_test.go | 146 | 2 |
| M | internal/sim/runner/runner_test.go | 15 | 0 |
| M | internal/sim/sim.go | 36 | 8 |

## 5. Items of evidence.json

Source: `proven/tasks/sim-faults/evidence.json`. All logs are in `proven/tasks/sim-faults/evidence/<id>.log` (the step items use `REG.<step>.log`). All exits are 0.

| id | kind | step | command | exit | recorded commit | duration_ms |
|---|---|---|---|---|---|---|
| BASE | baseline | - | go test -race ./... | 0 | 7db2f87 | 3420 |
| BASE.check | baseline | - | make check | 0 | 7db2f87 | 533 |
| C.test | check | - | go test -race -count=1 ./... | 0 | 5156e6c | 10756 |
| C.check | check | - | make check | 0 | 5156e6c | 398 |
| C.sim42 | check | - | go run -buildvcs=true ./cmd/sim -seed 42 | 0 | 5156e6c | 488 |
| C.quick | check | - | go run -buildvcs=true ./cmd/sim -mode quick | 0 | 5156e6c | 394 |
| C.deps | check | - | go list -deps ./cmd/node | 0 | 5156e6c | 104 |
| REG.static | full-regression | static | make check | 0 | ff8580e | 478 |
| REG.vuln | full-regression | vuln | make vuln | 0 | ff8580e | 1708 |
| REG.secrets | full-regression | secrets | make secrets | 0 | ff8580e | 380 |
| REG.test-race | full-regression | test-race | go test -race ./... | 0 | ff8580e | 10439 |
| REG.test-linux | full-regression | test-linux | make test-linux | 0 | ff8580e | 11552 |
| REG.sim-full | full-regression | sim-full | make sim-full | 0 | ff8580e | 1785 |
| REG.fuzz-long | full-regression | fuzz-long | make fuzz FUZZTIME=5m | 0 | e750f4f | 3912676 |
| REG.demo-smoke | full-regression | demo-smoke | make demo-smoke | 0 | e750f4f | 9209 |
| REG.compose-smoke | full-regression | compose-smoke | make compose-smoke | 0 | e750f4f | 8176 |

Identity of the recorded commits against the candidate code 5156e6c (command: `git diff --stat <commit> -- . ':!proven'`, compared to 5156e6c):

| Recorded commit | Code diff to 5156e6c outside `proven/` | Ancestor of HEAD | Items |
|---|---|---|---|
| 5156e6c | same commit | n/a | C.* |
| ff8580e | empty | yes | REG.static, vuln, secrets, test-race, test-linux, sim-full |
| e750f4f | empty | yes | REG.fuzz-long, demo-smoke, compose-smoke |
| 7db2f87 (BASE*) | empty to base 6707574 | yes | BASE, BASE.check |

Result: every check item ran on code that is identical (outside `proven/`) to candidate code 5156e6c. The BASE items ran on code identical to base 6707574 outside `proven/`. No item is on an earlier code candidate such as 6b34af1. Note: the item commits differ in name from 5156e6c because the commits only change `proven/`; `evidence.json` records the commit where each run started.

Logs `AC13.sim42.log`, `AC13.quick.log` and `AC13.deps.log`, `A.*`, `B.*` exist in `evidence/` but have no item in `evidence.json` (earlier candidates, dropped). They are not part of this gate.

## 6. Pre-review check: set of checks

| Required check | Item | On candidate code | Exit |
|---|---|---|---|
| unit and race tests | C.test | yes | 0 |
| make check (gofmt, vet, staticcheck, stdlib guard) | C.check | yes | 0 |
| sim seed 42 digest | C.sim42 | yes | 0 |
| quick sim | C.quick | yes | 0 |
| cmd/node dependency check | C.deps | yes | 0 |
| regression static | REG.static | yes | 0 |
| regression vuln | REG.vuln | yes | 0 |
| regression secrets | REG.secrets | yes | 0 |
| regression test-race | REG.test-race | yes | 0 |
| regression test-linux | REG.test-linux | yes | 0 |
| regression sim-full | REG.sim-full | yes | 0 |
| regression fuzz-long | REG.fuzz-long | yes | 0 |
| regression demo-smoke | REG.demo-smoke | yes | 0 |
| regression compose-smoke | REG.compose-smoke | yes | 0 |
| baseline | BASE, BASE.check | base code | 0 |

Missing items: none found in the set above. Not interpreted by the clerk: the content of the logs (digest values, counts). The clerk did not read the logs for this file.

Facts that the coordinator can need:

- `evidence.json` still holds the round 1 review record (`CHANGES_REQUIRED`, commit 777e48c, round 1, 0 blocker, 2 major). No round 2 record exists yet.
- The two new patches are untracked until the coordinator commits them.
- Regression steps ran on the candidate code before the review (no long check is `running`).

## 7. Accepted interface contract and task inputs

| File | `git hash-object` | Revision (from the file) |
|---|---|---|
| `proven/architecture/contracts.md` | 098a049958d55708548ce168b86c8b76a0936549 | Status line: accepted (mandate), revision 15 = revision 14 plus section "C11. Disk port (revision 15)"; RAT-27 (first written as RAT-26); pending owner ratification |
| `proven/tasks/sim-faults/goal.md` | e18f9795b46c360e4bb542d9762200a7fcf48c05 | line 4: `Contract revision: 5` (approval `mandate r6`, project profile revision 6) |
| `proven/tasks/sim-faults/design.md` | 655e225f9b07cd2278031e3ad792394ff2a91357 | not read for a revision number |

The goal C-06 line says that the Go form of the disk port is recorded in `contracts.md` as revision 15 with its own `RAT-` row.

## 8. Not done

- No test or check was run again.
- No log content was interpreted.
- No file was committed.
