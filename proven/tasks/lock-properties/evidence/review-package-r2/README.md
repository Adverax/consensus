# lock-properties review package, round 2

Candidate: commit 9e602becf4a69f97847f258178d47310a7a24b84, tree f1abb2c44fa45b021046dd02d9d73c62e38648d6 (code = commit 7b7689b; later commits change only `proven/`). Base 8db0addd293a51520540d40031317dda321390ba. Earlier candidate (round 1): a77bc6c. See `identity.txt`.

## Files in this package

| File | Content | Lines |
|---|---|---|
| `diff-code.patch` | `git diff 8db0add 9e602be -- . ':(exclude)proven'` (full code patch from the base) | 2158 |
| `diff-code-since-r1.patch` | `git diff a77bc6c 9e602be -- . ':(exclude)proven'` (round 1 repairs) | 453 |
| `diff-proven-since-r1.patch` | `git diff a77bc6c 9e602be -- proven/tasks/lock-properties/explanation.md proven/tasks/lock-properties/evidence/mutants` | 596 |
| `paths.txt` | name-status lists (base to candidate, r1 to candidate) and untracked files in scope | see file |
| `identity.txt` | rev-parse lines, empty code diff 9e602be to HEAD, gate result | see file |

## Contracts and references

- Goal r7: `proven/tasks/lock-properties/goal.md`
- Contracts r15: `proven/architecture/contracts.md` section C1, C2 (retransmission rule)
- Threat model: `proven/architecture/threat-model.md` T-04, T-05, T-10
- ADR-0002, ADR-0003: `proven/architecture/adr/`
- consensus-core goal r4

## Round 1 findings

`proven/tasks/lock-properties/review.md`, section "Code review Round 1".

## Changed code paths (base to candidate; added/deleted lines)

| Path | Added | Deleted |
|---|---|---|
| internal/consensus/lockprops_named_test.go | 452 | 0 |
| internal/consensus/lockprops_net_test.go | 456 | 0 |
| internal/consensus/lockprops_oracle_test.go | 302 | 0 |
| internal/consensus/lockprops_sched_test.go | 245 | 0 |
| internal/consensus/lockprops_seq_test.go | 365 | 0 |
| internal/consensus/testdata/fuzz/FuzzCoreSequence/line29-101 | 2 | 0 |
| internal/consensus/testdata/fuzz/FuzzCoreSequence/lockmoved-26 | 2 | 0 |
| internal/consensus/testdata/fuzz/FuzzCoreSequence/lockset-1 | 2 | 0 |
| internal/consensus/testdata/fuzz/FuzzCoreSequence/newheight-1 | 2 | 0 |
| internal/consensus/testdata/fuzz/FuzzCoreSequence/nillock-3 | 2 | 0 |
| internal/sim/lockprops_sim_test.go | 199 | 0 |
| internal/sim/sim.go | 31 | 2 |

Changed code paths since round 1 (a77bc6c to 9e602be):

| Path | Added | Deleted |
|---|---|---|
| internal/consensus/lockprops_named_test.go | 59 | 0 |
| internal/consensus/lockprops_net_test.go | 32 | 2 |
| internal/consensus/lockprops_oracle_test.go | 15 | 2 |
| internal/consensus/lockprops_sched_test.go | 39 | 5 |
| internal/consensus/lockprops_seq_test.go | 1 | 1 |
| internal/sim/lockprops_sim_test.go | 58 | 19 |

## Items of `proven/tasks/lock-properties/evidence.json` (as of HEAD e6187fa)

Evidence record: base 8db0add, candidate 9e602be, previous candidate a77bc6c. The `commit` column is the recorded `commit` field of each item (baseline items: 52eebdf; check and regression items: b175085). Logs are in `proven/tasks/lock-properties/evidence/`.

| id | kind | command | commit | exit | log |
|---|---|---|---|---|---|
| BASE | baseline | `go test -race ./...` | 52eebdf | 0 | evidence/BASE.log |
| BASE.check | baseline | `make check` | 52eebdf | 0 | evidence/BASE.check.log |
| BASE.sim42 | baseline | `go run -buildvcs=true ./cmd/sim -seed 42` | 52eebdf | 0 | evidence/BASE.sim42.log |
| C.ac-tests | check | `go test -race -count=1 -v -run 'TestLP_\|FuzzCoreSequence' ./internal/consensus ./internal/sim` | b175085 | 0 | evidence/C.ac-tests.log |
| C.race | check | `go test -race -count=1 ./...` | b175085 | 0 | evidence/C.race.log |
| C.sim42a | check | `go run -buildvcs=true ./cmd/sim -seed 42` | b175085 | 0 | evidence/C.sim42a.log |
| C.sim42b | check | `go run -buildvcs=true ./cmd/sim -seed 42` | b175085 | 0 | evidence/C.sim42b.log |
| C.quick | check | `go run -buildvcs=true ./cmd/sim -mode quick` | b175085 | 0 | evidence/C.quick.log |
| C.diff-frozen | check | `git diff --stat 8db0add -- proven/architecture/contracts.md internal/types internal/node internal/runtime internal/wal internal/chain internal/app internal/api internal/transport cmd Makefile go.mod` | b175085 | 0 | evidence/C.diff-frozen.log |
| C.diff-core | check | `git diff --stat 8db0add -- internal/consensus ':(exclude)*_test.go' ':(exclude)internal/consensus/testdata'` | b175085 | 0 | evidence/C.diff-core.log |
| C.diff-sim | check | `git diff --stat 8db0add -- internal/sim ':(exclude)*_test.go'` | b175085 | 0 | evidence/C.diff-sim.log |
| C.diff-tree | check | `git diff --stat 8db0add -- . ':(exclude)proven'` | b175085 | 0 | evidence/C.diff-tree.log |
| C.status | check | `git status --short -- . ':(exclude)proven'` | b175085 | 0 | evidence/C.status.log |
| C.repeat-ac03 | check | `go test ./internal/consensus -run 'TestLP_AC03_RandomSchedules$' -lp.sched=168 -v -count=1` | b175085 | 0 | evidence/C.repeat-ac03.log |
| C.repeat-ac01 | check | `go test ./internal/consensus -run 'TestLP_AC01_LocalLockProperties$' -lp.seed=12345 -v -count=1` | b175085 | 0 | evidence/C.repeat-ac01.log |
| REG.static | full-regression | `make check` | b175085 | 0 | evidence/REG.static.log |
| REG.vuln | full-regression | `make vuln` | b175085 | 0 | evidence/REG.vuln.log |
| REG.secrets | full-regression | `make secrets` | b175085 | 0 | evidence/REG.secrets.log |
| REG.test-race | full-regression | `go test -race ./...` | b175085 | 0 | evidence/REG.test-race.log |
| REG.test-linux | full-regression | `make test-linux` | b175085 | 0 | evidence/REG.test-linux.log |
| REG.sim-full | full-regression | `make sim-full` | b175085 | 0 | evidence/REG.sim-full.log |
| REG.fuzz | full-regression | `make fuzz FUZZTIME=30s` | b175085 | 0 | evidence/REG.fuzz.log |
| REG.demo-smoke | full-regression | `make demo-smoke` | b175085 | 0 | evidence/REG.demo-smoke.log |
| REG.compose-smoke | full-regression | `make compose-smoke` | b175085 | 0 | evidence/REG.compose-smoke.log |

Note: `evidence/C.repeat-ac01.log` and `evidence/C.repeat-ac03.log` were committed in e6187fa (after 9e602be). They are in the evidence directory at HEAD but not in the `paths.txt` lists, which stop at 9e602be. The evidence items ran on b175085, not on 9e602be; the executable code of the two commits is the same only if `git diff b175085 9e602be -- . ':(exclude)proven'` is empty (not checked in this package).

## Mutant evidence

`proven/tasks/lock-properties/evidence/mutants/README.md` (logs M1..M6, `candidate.log`, diffs M1..M6.diff).

## Gate

`proven-check task lock-properties --gate review`: PASS (0 fail, 0 warn), exit 0 (see `identity.txt`).
