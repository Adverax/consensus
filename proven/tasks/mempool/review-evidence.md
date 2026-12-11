# Review evidence package: task mempool, round 1 (DRAFT by clerk, facts only)

## 1. Identity

- Base: 233aef7 (evidence.json base.commit 233aef7b2c59f376dbb03e1cd8015b486f9d265e).
- Candidate commit (`git rev-parse 1641944`): 1641944e78815b880d7f7fb09042a1c95a861998
- Candidate tree (`git rev-parse 1641944^{tree}`): daacd067d4749b863288524014a97f896cd73aa5
- evidence.json candidate: commit 1641944e78815b880d7f7fb09042a1c95a861998, tree daacd067d4749b863288524014a97f896cd73aa5 (same).
- `git diff --stat 1641944 HEAD -- . ':!proven'`: empty (no output). HEAD = 9a22b28 changes only `proven/`.
- `git status --short --untracked-files=all -- . ':!proven' ':!bin'`: empty (no untracked or modified file in scope).
- Diff file: `proven/tasks/mempool/review-diff.patch` = `git diff 233aef7 1641944 -- . ':!proven'`; 1832 lines; SHA-256 cfa05010cb22f94d0f3a796397c2c64d9b34aa31e987522eff0f568aa6233ec3.

## 2. Changed paths (git diff --numstat 233aef7 1641944 -- . ':!proven')

| Status | Added | Deleted | Path |
|---|---|---|---|
| A | 132 | 0 | internal/mempool/mempool.go |
| A | 151 | 0 | internal/mempool/mempool_test.go |
| A | 925 | 0 | internal/node/mempool_test.go |
| M | 97 | 14 | internal/node/node.go |
| A | 93 | 0 | internal/runtime/mempool_test.go |
| A | 185 | 0 | internal/sim/mempool_test.go |
| M | 50 | 1 | internal/sim/sim.go |

7 paths. 4 `_test.go` files, all status A (new). 3 non-test files (1 A, 2 M).

Pre-existing test files: `git diff --name-only` lists no pre-existing `_test.go` file. `internal/node/ingress_test.go` exists in the tree (`git ls-files`) and is NOT in the diff (`git diff 233aef7 1641944 --stat -- internal/node/ingress_test.go` is empty; grep of the changed-path list for `ingress_test` gives no line). Its last commit is 943ee54 / 1253b92 (before the base).

## 3. Accepted interface contracts and identity

- Task contract: `proven/tasks/mempool/goal.md`, revision 4, approval "mandate r10, issue rule, contract review round 3 (PASS on r3; r4 = round 3 minor remedies only)". `git hash-object proven/tasks/mempool/goal.md` = 5d1d23c90405040c4573b6e91ca2c219b21375f8 (working tree at HEAD 9a22b28). Section "Interface contracts" gives: node method `SubmitTx` (`func (n *Node) SubmitTx(tx []byte) (types.Hash, error)`, results nil / ErrAlreadyCommitted / ErrInvalidTx / ErrMempoolFull / ErrStopped), transaction hash A-06 (SHA-256), C8 digest addition with the A-05 workload option only, sim workload option (test interface of `internal/sim`), no wire frame, storage, C1, C6 or C7 change. Mandate decisions RAT-59..RAT-68 (pending ratification, per goal.md).
- Architecture contracts: `proven/architecture/contracts.md`, revision 16 (header line 3: "revision 16 = revision 15 plus the C2 `App` port change ..."). `git hash-object proven/architecture/contracts.md` = bcb455e12d46524e7b077f044601de35476dde4e (working tree at HEAD 9a22b28).

## 4. Recorded evidence (proven/tasks/mempool/evidence.json)

All items: recorder proven-check, contract revision 4. Candidate items ran on commit 1641944e78815b880d7f7fb09042a1c95a861998; baseline items ran on 2ce4617ce32c0289d0f2af77b6632db391b97ef6.

| ID | Kind / step | Command | Commit | Exit | Log | ms |
|---|---|---|---|---|---|---|
| BASE | baseline | `go test -race ./...` | 2ce4617 | 0 | proven/tasks/mempool/evidence/BASE.log | 1875 |
| BASE.check | baseline | `make check` | 2ce4617 | 0 | proven/tasks/mempool/evidence/BASE.check.log | 517 |
| C.test-race | check | `go test -race -count=1 ./...` | 1641944 | 0 | proven/tasks/mempool/evidence/C.test-race.log | 77942 |
| C.check | check | `make check` | 1641944 | 0 | proven/tasks/mempool/evidence/C.check.log | 537 |
| C.timing | check | `go test -race -count=1 -v -run 'TestMP_\|TestHashIsSHA256\|TestAddOrderDedupeAndCopy\|TestCountLimitHasNoEviction\|TestByteLimit\|TestRemoveKeepsTheOrder\|TestWindowBoundary\|TestCommitRemovesFromThePoolAndDedupesBeforeTheLimit\|TestWindowCountsRepeats' ./internal/mempool ./internal/node ./internal/sim ./internal/runtime` | 1641944 | 0 | proven/tasks/mempool/evidence/C.timing.log | 6646 |
| C.sim42 | check | `go run -buildvcs=true ./cmd/sim -seed 42` | 1641944 | 0 | proven/tasks/mempool/evidence/C.sim42.log | 587 |
| C.ac11b | check | `diff bin/mp-c04/base.txt bin/mp-c04/cand.txt` | 1641944 | 0 | proven/tasks/mempool/evidence/C.ac11b.log | 4 |
| C.ac11b.sha | check | `shasum -a 256 bin/mp-c04/base.txt bin/mp-c04/cand.txt` | 1641944 | 0 | proven/tasks/mempool/evidence/C.ac11b.sha.log | 29 |
| C.mutants | check | `cat bin/mp-mut/results.txt` | 1641944 | 0 | proven/tasks/mempool/evidence/C.mutants.log | 2 |
| REG.static | full-regression / static | `make check` | 1641944 | 0 | proven/tasks/mempool/evidence/REG.static.log | 955 |
| REG.vuln | full-regression / vuln | `make vuln` | 1641944 | 0 | proven/tasks/mempool/evidence/REG.vuln.log | 2059 |
| REG.secrets | full-regression / secrets | `make secrets` | 1641944 | 0 | proven/tasks/mempool/evidence/REG.secrets.log | 1493 |
| REG.test-race | full-regression / test-race | `go test -race ./...` | 1641944 | 0 | proven/tasks/mempool/evidence/REG.test-race.log | 79463 |
| REG.test-linux | full-regression / test-linux | `make test-linux` | 1641944 | 0 | proven/tasks/mempool/evidence/REG.test-linux.log | 83020 |
| REG.sim-full | full-regression / sim-full | `make sim-full` | 1641944 | 0 | proven/tasks/mempool/evidence/REG.sim-full.log | 2017 |
| REG.fuzz | full-regression / fuzz | `make fuzz FUZZTIME=30s` | 1641944 | 0 | proven/tasks/mempool/evidence/REG.fuzz.log | 461345 |
| REG.demo-smoke | full-regression / demo-smoke | `make demo-smoke` | 1641944 | 0 | proven/tasks/mempool/evidence/REG.demo-smoke.log | 10420 |
| REG.compose-smoke | full-regression / compose-smoke | `make compose-smoke` | 1641944 | 0 | proven/tasks/mempool/evidence/REG.compose-smoke.log | 8078 |

19 items; all exit 0; no accepted-failure marks. The C.check, REG.static and BASE.check logs have the same log_sha256 (37665a48...).

## 5. Excerpts

### C.timing.log (proven/tasks/mempool/evidence/C.timing.log; test lines and package results)

```
--- PASS: TestMP_AC01_SubmitTxAddsBroadcastsAndCopies (0.01s)
--- PASS: TestMP_AC05a_CountLimit (0.03s)
--- PASS: TestMP_AC05b_ByteLimit (0.06s)
--- PASS: TestMP_AC09_FourNodesCommitTheSubmittedTransactions (0.10s)
--- PASS: TestMP_AC12_StartRebuildsTheWindow (0.16s)
ok  	github.com/adverax/consensus/internal/mempool	1.258s
ok  	github.com/adverax/consensus/internal/node	1.686s
    mempool_test.go:167: 20 seeds, 0 replacements, 4.766s
--- PASS: TestMP_AC10_WorkloadCommitsOnceInEqualChains (4.77s)
--- PASS: TestMP_AC11a_WorkloadDigestIsStable (0.46s)
ok  	github.com/adverax/consensus/internal/sim	6.448s
--- PASS: TestMP_AC13_InjectedTransactionReachesAllNodes (1.05s)
ok  	github.com/adverax/consensus/internal/runtime	2.253s
```

AC-10 replacements: "20 seeds, 0 replacements" (limit in goal.md AC-10: not more than 5).

### C.mutants.log (full, 16 lines)

```
M1 relayed tx broadcast: killed by TestMP_AC04, AC06e, AC09, AC12 (node)
M2 no dedupe in the pool: TestMP_AC03 (node); TestAddOrderDedupeAndCopy, TestCountLimitHasNoEviction (mempool)
M3 count limit 5001: TestMP_AC05a (node); TestCountLimitHasNoEviction (mempool)
M4 no byte limit: TestMP_AC05b (node); TestByteLimit (mempool)
M5 GetValue takes 1001: TestMP_AC06c, AC05a, AC05b (node)
M6 GetValue orders by hash: TestMP_AC06b, AC06c, AC06d, AC09 (node)
M7 commit does not remove: TestMP_AC05a, AC05b, AC07, AC09 (node); TestCommitRemovesFromThePool... (mempool)
M8 no committed window: TestMP_AC07, AC12 (node); TestWindowBoundary, TestCommitRemoves..., TestWindowCountsRepeats (mempool)
M9 no window rebuild at start: TestMP_AC12 (node)
M10 SubmitTx broadcasts a rejected tx: TestMP_AC02 (node)
M11 duplicate SubmitTx broadcasts again: TestMP_AC03 (node)
M12 full pool evicts the oldest: TestMP_AC05a, AC05b (node); TestCountLimitHasNoEviction, TestByteLimit (mempool)
M13 proposal removes its txs: TestMP_AC05a, AC05b, AC06b, AC06c, AC07, AC08 (node)
M14 committed duplicate gives nil: TestMP_AC07, AC12 (node)
M15 error path keeps the failed txs: TestMP_AC06d (node)
M16 zero StateHash instead of fail-stop: TestMP_AC06e (node)
```

Mutant diffs are in `bin/mp-mut/M*.diff` (untracked path `bin/`, outside the evidence logs; the evidence log keeps only the table). The goal.md A-09 mutant list was not compared line by line by the clerk (see section 7).

### C.ac11b.sha.log (full) and C.ac11b.log

```
6075ad80a038450c1a2273fff99819bf1377f1f710e1e5e16d25847b60276bc5  bin/mp-c04/base.txt
6075ad80a038450c1a2273fff99819bf1377f1f710e1e5e16d25847b60276bc5  bin/mp-c04/cand.txt
```

C.ac11b.log is empty (0 lines; `diff` exit 0; log_sha256 e3b0c442... = SHA-256 of empty content). The files `bin/mp-c04/base.txt` and `bin/mp-c04/cand.txt` exist in the checkout; the clerk did not read them (no count of seeds in them is given here).

## 6. Pre-review check: AC to test or recorded check

| AC | Test function(s) / recorded check | Ran on candidate (evidence) |
|---|---|---|
| AC-01 | internal/node/mempool_test.go: TestMP_AC01_SubmitTxAddsBroadcastsAndCopies | C.timing PASS; C.test-race |
| AC-02 | TestMP_AC02_InvalidTransactionIsRejected | C.timing PASS |
| AC-03 | TestMP_AC03_DedupeByHash | C.timing PASS |
| AC-04 | TestMP_AC04_RelayedTransactionsAreNotRelayed | C.timing PASS |
| AC-05 | TestMP_AC05a_CountLimit, TestMP_AC05b_ByteLimit | C.timing PASS |
| AC-06 | TestMP_AC06a_EmptyPoolGivesTheEmptyBlock, AC06b_PendingTransactionsInArrivalOrder, AC06c_NotMoreThan1000, AC06d_ExecuteErrorProposesTheEmptyList, AC06e_ExecuteErrorOfTheEmptyListStopsTheNode | C.timing PASS (all five) |
| AC-07 | TestMP_AC07_CommitRemovesAndTheWindowRefusesLateCopies | C.timing PASS |
| AC-08 | TestMP_AC08_FailedRoundKeepsThePool | C.timing PASS |
| AC-09 | TestMP_AC09_FourNodesCommitTheSubmittedTransactions | C.timing PASS |
| AC-10 | internal/sim/mempool_test.go: TestMP_AC10_WorkloadCommitsOnceInEqualChains | C.timing PASS; "20 seeds, 0 replacements" |
| AC-11 (a) | internal/sim/mempool_test.go: TestMP_AC11a_WorkloadDigestIsStable | C.timing PASS |
| AC-11 (b) | C.ac11b (`diff` exit 0), C.ac11b.sha (equal SHA-256 6075ad80...), C.sim42 (`go run -buildvcs=true ./cmd/sim -seed 42` exit 0) | recorded on candidate |
| AC-12 | TestMP_AC12_StartRebuildsTheWindow | C.timing PASS |
| AC-13 | internal/runtime/mempool_test.go: TestMP_AC13_InjectedTransactionReachesAllNodes | C.timing PASS (1.05s) |
| AC-14 | C.mutants (16 mutants M1..M16, each with at least one named killing test) | recorded on candidate |
| AC-15 | REG.static, REG.vuln, REG.secrets, REG.test-race, REG.test-linux, REG.sim-full, REG.fuzz, REG.demo-smoke, REG.compose-smoke (9 steps = r10 step table in goal.md AC-15); `internal/archtest` runs inside `go test ./...` (C.test-race, REG.test-race) | recorded on candidate; all exit 0 |
| AC-16 | TestMP_AC16_NoSubmissionAfterFailStop | C.timing PASS |

Result: every AC-01..AC-16 has a test function or a recorded check. No AC without a test. Package-level unit tests in `internal/mempool/mempool_test.go` (8 functions, all PASS in C.timing) cover R-04/R-05 pool and window logic and are cited by the mutants.

## 7. Items the clerk did not examine or that are open

- Whether the 16 mutants M1..M16 are the full set that goal.md A-09 names: not compared by the clerk.
- Contents of `bin/mp-c04/*.txt` and `bin/mp-mut/*.diff` (outside the committed logs; `bin/` is not part of the candidate identity or the evidence record).
- AC-15 clause "no existing test removed, changed in its assertions or weaker": diff shows only new test files (A) and no change to a pre-existing `_test.go`; the assertion review is for the code review.
- C-02 mentions `internal/node/ingress_test.go` (Tx frame with body "abc"): that file is unchanged in the diff.
- RAT-59..RAT-68 are pending ratification (per goal.md).
- No long check is `running`; all 19 items are recorded with exit 0.

## 8. Gate result

`/Users/romanmiakotin/go/src/github.com/adverax/proven/checks/bin/proven-check task mempool --gate review`, output word for word:

```
proven-check task mempool --gate review: PASS (0 fail, 0 warn)
```

Exit code: 0.
