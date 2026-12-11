# Review package: chain-commit, code review round 1

This file is a handoff for the reviewer. It is not a verdict.

## Identity

| Item | Value |
|---|---|
| Base | 11deb06ed4b1dee900eee055b5a7e9e7dcb0b4ab |
| Candidate commit | a4fd09bbcdfea4c38339df74d4653d3ed0aecc2f |
| Candidate tree | 419e0ce4fb33df812068d6efd2394bc48678b18d |
| Branch | factory/chain-commit |
| Code diff (base to candidate, without `proven/`) | `proven/tasks/chain-commit/evidence/review-r1-diff.patch` (1496 lines, sha256 02c7f9b25bd0405eec09e17dafde16de0a0f1c07393e2203f042376c7211d070) |

Command for the diff: `git diff 11deb06ed4b1dee900eee055b5a7e9e7dcb0b4ab a4fd09b -- . ':(exclude)proven'`.

`git diff --stat a4fd09b HEAD -- . ':(exclude)proven'` gives no output. HEAD has no code change after the candidate.

`git status --short` shows only `proven/factory/denials.md` (modified) and `proven/factory/sessions/925e1641-8c9d-4462-9111-3aa3d7a09b9d.json` (untracked). Both are in `proven/factory/` and are out of scope. No untracked file is in scope.

## Changed paths (added / removed lines)

| Path | + | - |
|---|---|---|
| internal/chain/chain.go | 42 | 10 |
| internal/chain/chain_test.go | 4 | 2 |
| internal/chain/valid_test.go | 182 | 0 |
| internal/chain/verifycommit_test.go | 662 | 0 |
| internal/consensus/chaincommit_test.go | 129 | 0 |
| internal/node/chaincommit_test.go | 125 | 0 |
| internal/node/node.go | 2 | 1 |
| internal/runtime/chaincommit_test.go | 97 | 0 |
| internal/sim/chaincommit_test.go | 149 | 0 |
| Total (9 files) | 1392 | 13 |

## Inputs for the reviewer

- Goal: `proven/tasks/chain-commit/goal.md`, contract revision 4. Approval: mandate r10, issue rule, contract review round 3 (PASS on r3).
- Interface contracts: `proven/architecture/contracts.md`, revision 15. C1, C3 and C10 are frozen. Last commit that changed the file: 73ed226. Assumption A-01 is in `goal.md`.
- Threat model: `proven/architecture/threat-model.md`, T-11 and T-12.
- ADRs:
  - `proven/architecture/adr/ADR-0002-execution-model.md`
  - `proven/architecture/adr/ADR-0003-bounded-contexts.md`
  - `proven/architecture/adr/ADR-0004-canonical-encoding.md`
- Mutant results (AC-10): `proven/tasks/chain-commit/evidence/mutants/results.md`. It lists V1..V7 with their diffs and logs in the same folder.

## Verification evidence

Source: `proven/tasks/chain-commit/evidence.json`. Logs are in `proven/tasks/chain-commit/evidence/<id>.log`. The candidate commit is a4fd09b. The baseline commit is 11deb06. All exit codes are 0.

| id | kind | command | commit | exit | duration |
|---|---|---|---|---|---|
| BASE | baseline | `go test -race ./...` | 11deb06 | 0 | 28961 ms |
| BASE.check | baseline | `make check` | 11deb06 | 0 | 507 ms |
| BASE.sim1..BASE.sim20, BASE.sim42 (21 items) | baseline | `go run -buildvcs=true ./cmd/sim -seed <k>` | 11deb06 | 0 | 134-645 ms each |
| C.race | check | `go test -race -count=1 ./...` | a4fd09b | 0 | 64801 ms |
| C.check | check | `make check` | a4fd09b | 0 | 408 ms |
| C.sim1..C.sim20, C.sim42 (21 items) | check | `go run -buildvcs=true ./cmd/sim -seed <k>` | a4fd09b | 0 | 136-451 ms each |
| C.diff-frozen | check | `git diff --stat 11deb06ed4b1dee900eee055b5a7e9e7dcb0b4ab HEAD -- proven/architecture/contracts.md` | a4fd09b | 0 | 8 ms |
| C.diff-tests | check | `git diff 11deb06ed4b1dee900eee055b5a7e9e7dcb0b4ab HEAD -- '*_test.go'` | a4fd09b | 0 | 9 ms |
| C.ac-tests | check | `go test -race -count=1 -v -run TestCC_ ./internal/...` | a4fd09b | 0 | 49184 ms |
| REG.static | full-regression | `make check` | a4fd09b | 0 | 529 ms |
| REG.vuln | full-regression | `make vuln` | a4fd09b | 0 | 1751 ms |
| REG.secrets | full-regression | `make secrets` | a4fd09b | 0 | 540 ms |
| REG.test-race | full-regression | `go test -race ./...` | a4fd09b | 0 | 64899 ms |
| REG.test-linux | full-regression | `make test-linux` | a4fd09b | 0 | 67950 ms |
| REG.sim-full | full-regression | `make sim-full` | a4fd09b | 0 | 1564 ms |
| REG.fuzz | full-regression | `make fuzz FUZZTIME=30s` | a4fd09b | 0 | 428897 ms |
| REG.demo-smoke | full-regression | `make demo-smoke` | a4fd09b | 0 | 6886 ms |
| REG.compose-smoke | full-regression | `make compose-smoke` | a4fd09b | 0 | 8186 ms |

For each seed k, the log hash of BASE.sim<k> equals the log hash of C.sim<k> in `evidence.json`. Examples: seed 1 d27c8334..., seed 42 9809ca6d....

## Gate result

Command: `/Users/romanmiakotin/go/src/github.com/adverax/proven/checks/bin/proven-check task chain-commit --gate review`

Output: `proven-check task chain-commit --gate review: PASS (0 fail, 0 warn)`. Exit code 0.

## Pre-review check: acceptance criteria and test names

The map comes from `TestCC_` names that the diff adds. Names are in the diff file, with the line of the function.

| AC | Test names in the diff | Other evidence |
|---|---|---|
| AC-01 | TestCC_AC01_ValidCommitsAreAccepted | C.ac-tests |
| AC-02 | TestCC_AC02_ForgedCommitsAreRefused, TestCC_AC02n_OnlyTheRoundRangeRefuses, TestCC_AC02_DegenerateInputsDoNotPanic | C.ac-tests |
| AC-03 | TestCC_AC03a_RandomValidCommitsAreAccepted, TestCC_AC03b_EverySingleBitFlipIsRefused, TestCC_AC03c_MixedGeneratorMatchesTheOracle, TestCC_AC03_OracleRefusesTheForgeries | C.ac-tests |
| AC-04 | TestCC_AC04_ValidRulesPerField, TestCC_AC04_LastCommitCountIsTheCertificateRule | C.ac-tests |
| AC-05 | TestCC_AC05_NodePrevotesNilForAForgedLastCommit | C.ac-tests |
| AC-06 | TestCC_AC06_DecideCommitPassesVerifyCommit | C.ac-tests |
| AC-07 | TestCC_AC07_FaultFreeRunStoresVerifiableChains, TestCC_AC07_FaultRunsStoreVerifiableChains | C.ac-tests |
| AC-08 | TestCC_AC08_ClusterStoresVerifiableChains | C.ac-tests |
| AC-09 | no `TestCC_` test (not required by the AC) | (a) BASE.sim*/C.sim* for k = 1..20 and 42; (b) REG.* steps; (c) C.diff-frozen, C.diff-tests |
| AC-10 | no `TestCC_` test (mutant runs, not committed) | `evidence/mutants/results.md`, V1..V7 diffs and logs |

AC without coverage: none.

Facts that this check did not examine:

- It did not compare the content of the test assertions to the AC text. This is for the reviewer.
- It did not check the non-vacuity counts of AC-07 (A-03) in the test output.
- It did not compare the `.log` content of C.ac-tests with the test names above. It only used the names in the diff.
- `internal/chain/chain_test.go` is an existing test file that the diff changes (helper `valid2`, comment "C-02"). AC-09 (c) needs a reason in the evidence for each changed existing test file. The reason is in the code comment of the diff. This check did not find a separate evidence file for it.
