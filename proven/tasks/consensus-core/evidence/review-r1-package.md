# Review package r1 — consensus-core (clerk, facts only)

## 1. Identity

- Base: `906e990a199e2fe89fab032ffc78699471143998`
- Candidate: `eb4a13a23eccdde0b8b68d0f4f364ec8facc5a98` (tree `a0f7861be535ab77500531540555f0df8faf6540`, from evidence.json)
- HEAD at package time: `1451b9f5d695d1adf91730def9761a8db2a5b704`
- Branch: factory/consensus-core
- `git status --short` at package time:

```
 M proven/factory/denials.md
 M proven/tasks/consensus-core/state.md
?? proven/factory/sessions/314be601-3be3-4cb4-bec9-bb7c6d1b1888.json
?? proven/tasks/consensus-core/evidence/review-r1.diff
```

All dirty or untracked paths are under `proven/`. No code path outside `proven/` is dirty.

## 2. Diff files

- Code and tests: `proven/tasks/consensus-core/evidence/review-r1.diff` (2870 lines). Command: `git diff 906e990 eb4a13a -- . ':(exclude)proven'`. It is one file; no split.

## 3. `git diff --stat 906e990 eb4a13a` (all paths)

```
 internal/consensus/consensus.go                    | 265 ++++++++--------
 internal/consensus/consensus_test.go               |  24 +-
 internal/consensus/helpers_test.go                 | 259 ++++++++++++++++
 internal/consensus/lock_test.go                    | 229 ++++++++++++++
 internal/consensus/loop_test.go                    | 174 +++++++++++
 internal/consensus/prevote_test.go                 | 176 +++++++++++
 internal/consensus/property_test.go                | 307 +++++++++++++++++++
 internal/consensus/restore_test.go                 | 148 +++++++++
 internal/consensus/round_test.go                   | 336 +++++++++++++++++++++
 internal/consensus/rules.go                        | 236 +++++++++++++++
 internal/node/ingress_test.go                      |   2 +-
 internal/node/node.go                              |   4 +
 internal/runtime/runtime.go                        |  46 ++-
 internal/runtime/runtime_test.go                   |  82 ++++-
 internal/sim/safety_test.go                        | 242 +++++++++++++++++
 internal/sim/sim.go                                |   2 +-
 proven/tasks/consensus-core/evidence.json          |  61 ++++
 .../tasks/consensus-core/evidence/BASE.check.log   |   2 +
 proven/tasks/consensus-core/evidence/BASE.log      |  15 +
 .../consensus-core/evidence/BASE.seed1328081.log   |   4 +
 .../tasks/consensus-core/evidence/BASE.sim42.log   |   1 +
 proven/tasks/consensus-core/explanation.md         |  81 +++++
 proven/tasks/consensus-core/runs.jsonl             |   4 +
 proven/tasks/consensus-core/state.md               |  44 +--
 24 files changed, 2581 insertions(+), 163 deletions(-)
```

## 4. Changed code paths (outside proven/), 16 files

- internal/consensus/consensus.go
- internal/consensus/consensus_test.go
- internal/consensus/helpers_test.go (new)
- internal/consensus/lock_test.go (new)
- internal/consensus/loop_test.go (new)
- internal/consensus/prevote_test.go (new)
- internal/consensus/property_test.go (new)
- internal/consensus/restore_test.go (new)
- internal/consensus/round_test.go (new)
- internal/consensus/rules.go (new)
- internal/node/ingress_test.go
- internal/node/node.go
- internal/runtime/runtime.go
- internal/runtime/runtime_test.go
- internal/sim/safety_test.go (new)
- internal/sim/sim.go

## 5. Accepted interface contracts

- File: `proven/architecture/contracts.md`
- Revision line (the Status line, word for word start): "Status: accepted — revision 15 = revision 14 plus the new section "C11. Disk port (revision 15)"; no change of C1–C10; ..." The file has no separate `Revision:` line.
- sha256: `df05a9d3dc94b834a2577e97cb77ba79942edcadcc4ce3c3f967edce17c8b8e9`
- Sections: `## C1. Core port (package internal/consensus)` (line 9) and `## C2. Node (package internal/node)` (line 51).
- `git diff --stat 906e990 eb4a13a -- proven/architecture/contracts.md`: empty output (0 lines). The candidate does not change contracts.md. `git diff --name-only 906e990 eb4a13a -- proven/architecture` also gives 0 paths, so the ADRs are unchanged too.
- goal.md "Contract revision: 4" (task contract), see section 7.

## 6. ADRs

- `proven/architecture/adr/ADR-0002-execution-model.md`
- `proven/architecture/adr/ADR-0003-bounded-contexts.md`

## 7. Goal and note

- Goal: `proven/tasks/consensus-core/goal.md`; revision line "Contract revision: 4"; Approval line starts "mandate r7, issue rule, contract review round 3 (PASS on r3; r4 = r3 plus the round 3 minor remedies only; ...". sha256 `db3a9564b15fee25a6a47d0cd7fabc81aaa9e7e5220567f4846bd03fb5ef3526`. Project profile: `proven/project.md` revision 7.
- Explanation note: `proven/tasks/consensus-core/explanation.md` (81 lines, added by the candidate range).

## 8. Verification evidence (`proven/tasks/consensus-core/evidence.json`)

Evidence dir: `proven/tasks/consensus-core/evidence/`. Base in evidence.json: 906e990a199e2fe89fab032ffc78699471143998; candidate commit eb4a13a23eccdde0b8b68d0f4f364ec8facc5a98. Short commits: 32ce2ee (baseline runs), eb4a13a (candidate runs). Fact: the baseline runs recorded commit 32ce2ee, not the base 906e990.

| id | kind | command | commit | exit | duration_ms | log |
|---|---|---|---|---|---|---|
| BASE | baseline | `go test -race ./...` | 32ce2ee | 0 | 2278 | proven/tasks/consensus-core/evidence/BASE.log |
| BASE.check | baseline | `make check` | 32ce2ee | 0 | 547 | proven/tasks/consensus-core/evidence/BASE.check.log |
| BASE.sim42 | baseline | `go run -buildvcs=true ./cmd/sim -seed 42` | 32ce2ee | 0 | 730 | proven/tasks/consensus-core/evidence/BASE.sim42.log |
| BASE.seed1328081 | baseline | `go run -buildvcs=true ./cmd/sim -seed 1328081` | 32ce2ee | 1 | 249 | proven/tasks/consensus-core/evidence/BASE.seed1328081.log |
| C.test | check | `go test -race -count=1 ./...` | eb4a13a | 0 | 36686 | proven/tasks/consensus-core/evidence/C.test.log |
| C.check | check | `make check` | eb4a13a | 0 | 616 | proven/tasks/consensus-core/evidence/C.check.log |
| C.ac16 | check | `go test -race -count=3 -v -run TestAC16 ./internal/runtime/` | eb4a13a | 0 | 14098 | proven/tasks/consensus-core/evidence/C.ac16.log |
| C.sim42a | check | `go run -buildvcs=true ./cmd/sim -seed 42` | eb4a13a | 0 | 644 | proven/tasks/consensus-core/evidence/C.sim42a.log |
| C.sim42b | check | `go run -buildvcs=true ./cmd/sim -seed 42` | eb4a13a | 0 | 264 | proven/tasks/consensus-core/evidence/C.sim42b.log |
| C.quick | check | `go run -buildvcs=true ./cmd/sim -mode quick` | eb4a13a | 0 | 292 | proven/tasks/consensus-core/evidence/C.quick.log |
| C.seed1328081 | check | `go run -buildvcs=true ./cmd/sim -seed 1328081` | eb4a13a | 1 | 5275 | proven/tasks/consensus-core/evidence/C.seed1328081.log |
| C.diffstat | check | `git diff --stat 906e990 -- proven/architecture/contracts.md internal/types internal/node` | eb4a13a | 0 | 12 | proven/tasks/consensus-core/evidence/C.diffstat.log |
| C.ac-verbose | check | `go test -count=1 -v ./internal/consensus/ ./internal/sim/ ./internal/runtime/` | eb4a13a | 0 | 5648 | proven/tasks/consensus-core/evidence/C.ac-verbose.log |
| C.demo | check | `make demo-smoke` | eb4a13a | 0 | 9090 | proven/tasks/consensus-core/evidence/C.demo.log |

Note (as the coordinator told): BASE.seed1328081 and C.seed1328081 are a RISK-21 diagnostic (goal section Verification), not a check. Both have exit 1. Neither item has `accepted_failure` in evidence.json (see the gate output).

Other facts: `evidence.json` has no item of kind `security` or `full-regression`. `runs.jsonl` has 4 lines in the range diff.

## 9. Gate output (`proven-check task consensus-core --gate review`), word for word

Command: `/Users/romanmiakotin/go/src/github.com/adverax/proven/checks/bin/proven-check task consensus-core --gate review`

```
proven-check task consensus-core --gate review: FAIL (1 fail, 0 warn)
  FAIL evidence.exit: evidence C.seed1328081 has exit 1 and no accepted_failure
```

Exit code: 1.
