# Review round 2 evidence package: consensus-core

Written by the clerk. This is a list of facts. It is not a review verdict.

## 1. Gate result

Command: `proven-check task consensus-core --gate review`
Output (word for word): `proven-check task consensus-core --gate review: PASS (0 fail, 0 warn)`
Exit status: 0.

## 2. Candidate identity

| Item | Value |
|---|---|
| Base | 906e990a199e2fe89fab032ffc78699471143998 |
| Code candidate | 2a2ad219c87c2b255fb78c5d24e684d1eba0988f |
| HEAD | f2563da928707c5605584ded0371b5746065a455 |
| Round 1 reviewed commit | eb4a13a23eccdde0b8b68d0f4f364ec8facc5a98 |
| Tree of candidate (`git rev-parse 2a2ad21^{tree}`) | f1b83f744c236ec73c86d2fb162455b7f1db639a (same as `candidate.tree` in evidence.json) |
| Identity exclusion | only `proven/` |

Identity commands and output:

- `git status --short`: empty (0 lines). No untracked files in scope.
- `git diff --stat 2a2ad21 HEAD -- . ':(exclude)proven'`: empty (0 lines).
- `git diff --stat 2a2ad21 1228ebc -- . ':(exclude)proven'`: empty (0 lines). 1228ebc is the commit on which the recorded checks ran.
- `git log --oneline 2a2ad21..HEAD`: `f2563da proven: consensus-core checks on candidate 2a2ad21`, `1228ebc proven: consensus-core candidate 2a2ad21` (only `proven/` changes).

## 3. Full diff and changed paths

Full diff (base to candidate): `proven/tasks/consensus-core/evidence/review-r2.diff`
Command: `git diff 906e990 2a2ad21 -- . ':(exclude)proven'`. The file has 2930 lines.

`git diff --stat 906e990 2a2ad21 -- . ':(exclude)proven'` (17 paths, 2440 insertions, 146 deletions):

| Path | Change |
|---|---|
| internal/consensus/consensus.go | 265 lines (rewritten core) |
| internal/consensus/consensus_test.go | 24 |
| internal/consensus/helpers_test.go | +259 |
| internal/consensus/lock_test.go | +229 |
| internal/consensus/loop_test.go | +174 |
| internal/consensus/prevote_test.go | +194 |
| internal/consensus/property_test.go | +307 |
| internal/consensus/restore_test.go | +148 |
| internal/consensus/round_test.go | +336 |
| internal/consensus/rules.go | +236 |
| internal/node/ingress_test.go | 2 (1+, 1-) |
| internal/node/node.go | +4 |
| internal/runtime/runtime.go | 46 |
| internal/runtime/runtime_test.go | 82 |
| internal/sim/risk21_test.go | +35 |
| internal/sim/safety_test.go | +243 |
| internal/sim/sim.go | 2 (1+, 1-) |

## 4. Delta since round 1

`git diff --stat eb4a13a 2a2ad21 -- . ':(exclude)proven'` (3 paths, 56 insertions, 2 deletions):

- internal/consensus/prevote_test.go: +18
- internal/sim/risk21_test.go: +35
- internal/sim/safety_test.go: 5 lines (3+, 2-)

`git log --oneline eb4a13a..2a2ad21 -- . ':(exclude)proven'`:

- 2a2ad21 consensus-core: RISK-21 seed 1328081 diagnostic test (CR1-01)
- cc9cb27 consensus-core: review round 1 repairs (AC-04 mixed-prevote case, AC-15 diagnostic wording)

## 5. Accepted interface contracts

- File: `proven/architecture/contracts.md`
- Revision line (Status, word for word start): "Status: accepted — revision 15 = revision 14 plus the new section "C11. Disk port (revision 15)"; ..." and the same line ends "revisions 12–15 ratified by the owner (Q-078, 2026-12-11)".
- sha256: `df05a9d3dc94b834a2577e97cb77ba79942edcadcc4ce3c3f967edce17c8b8e9`
- `git diff 906e990 2a2ad21 -- proven/architecture/contracts.md`: empty (0 lines).
- Recorded check `C.diffstat` (`git diff --stat 906e990 -- proven/architecture/contracts.md internal/types internal/node`): shows only `internal/node/ingress_test.go` (1+, 1-) and `internal/node/node.go` (+4, the constant `BufferRounds = 4`). No change in contracts.md or `internal/types`.

## 6. Goal

- File: `proven/tasks/consensus-core/goal.md`
- Revision line: "Contract revision: 4"; "Project profile: `proven/project.md` revision 7". evidence.json: `contract.revision` 4, `contract.approval` "mandate r7".
- sha256: `db3a9564b15fee25a6a47d0cd7fabc81aaa9e7e5220567f4846bd03fb5ef3526`

## 7. Verification evidence (read from `evidence.json`)

Review record in evidence.json: verdict CHANGES_REQUIRED, commit eb4a13a, round 1, open blocker 0, open major 1.
All logs are in `proven/tasks/consensus-core/evidence/`. "Commit" is the commit on which the item ran.

| ID | Kind | Step | Exit | Commit | Log |
|---|---|---|---|---|---|
| BASE | baseline | - | 0 | 32ce2ee | BASE.log |
| BASE.check | baseline | - | 0 | 32ce2ee | BASE.check.log |
| BASE.sim42 | baseline | - | 0 | 32ce2ee | BASE.sim42.log |
| BASE.seed1328081 | baseline | - | 1 | 32ce2ee | BASE.seed1328081.log |
| C.ac-verbose | check | - | 0 | 1228ebc | C.ac-verbose.log |
| C.ac16 | check | - | 0 | 1228ebc | C.ac16.log |
| C.sim42a | check | - | 0 | 1228ebc | C.sim42a.log |
| C.sim42b | check | - | 0 | 1228ebc | C.sim42b.log |
| C.quick | check | - | 0 | 1228ebc | C.quick.log |
| C.diffstat | check | - | 0 | 1228ebc | C.diffstat.log |
| C.risk21 | check | - | 0 | 1228ebc | C.risk21.log |
| REG.static | full-regression | static | 0 | 1228ebc | REG.static.log |
| REG.vuln | full-regression | vuln | 0 | 1228ebc | REG.vuln.log |
| REG.secrets | full-regression | secrets | 0 | 1228ebc | REG.secrets.log |
| REG.test-race | full-regression | test-race | 0 | 1228ebc | REG.test-race.log |
| REG.test-linux | full-regression | test-linux | 0 | 1228ebc | REG.test-linux.log |
| REG.sim-full | full-regression | sim-full | 0 | 1228ebc | REG.sim-full.log |
| REG.fuzz | full-regression | fuzz | 0 | 1228ebc | REG.fuzz.log |
| REG.demo-smoke | full-regression | demo-smoke | 0 | 1228ebc | REG.demo-smoke.log |
| REG.compose-smoke | full-regression | compose-smoke | 0 | 1228ebc | REG.compose-smoke.log |

Commands (from evidence.json):

- BASE: `go test -race ./...`; BASE.check: `make check`; BASE.sim42: `go run -buildvcs=true ./cmd/sim -seed 42`; BASE.seed1328081: `go run -buildvcs=true ./cmd/sim -seed 1328081` (exit 1 on the base; this is the RISK-21 diagnostic).
- C.ac-verbose: `go test -count=1 -v ./internal/consensus/ ./internal/sim/ ./internal/runtime/`
- C.ac16: `go test -race -count=3 -v -run TestAC16 ./internal/runtime/`
- C.sim42a, C.sim42b: `go run -buildvcs=true ./cmd/sim -seed 42` (both logs have the same sha256 as BASE.sim42.log; digest `e251557a1284266bef11137f4a94a4a639ce275e522968de83a80f8319756a8a`)
- C.quick: `go run -buildvcs=true ./cmd/sim -mode quick` (100 seeds, exit 0, 2922 ms)
- C.risk21: `go test -race -count=1 -v -run TestRisk21Seed1328081LivenessFromSyncDiscard ./internal/sim/` (296578 ms)
- REG.*: `make check`, `make vuln`, `make secrets`, `go test -race ./...`, `make test-linux`, `make sim-full` (1000 seeds, 3542 ms), `make fuzz FUZZTIME=30s`, `make demo-smoke`, `make compose-smoke`.

Facts about identity of the items:

- All C.* and REG.* items name commit 1228ebc. The code diff 2a2ad21..1228ebc outside `proven/` is empty, so the code is the same as the candidate 2a2ad21.
- BASE* items ran on 32ce2ee. CR1-06 of review.md says `git diff --stat 906e990 32ce2ee -- . ':(exclude)proven'` is empty (coordinator record, not re-run by the clerk).
- No item in evidence.json is an accepted failure. The only exit 1 item is BASE.seed1328081 (baseline).

## 8. Pre-review check

Gate: PASS (section 1). The gate examines the record; the items below are the clerk's coverage check of goal.md §Acceptance.

C.ac-verbose log: 96 lines `--- PASS` at column 0 (top-level tests), 0 lines `--- FAIL`; packages `internal/consensus` ok, `internal/sim` ok, `internal/runtime` ok.

Mapping (test names are `--- PASS` lines in C.ac-verbose.log unless stated):

| AC | Named test(s) found | Note |
|---|---|---|
| AC-01 | TestL11to21_AC01a_ProposerRotation, TestL11to21_AC01b_StartRoundBySkip | |
| AC-02 | TestInv9_AC02_TimeoutOfEachStepAndRound, TestInv9_AC02_TimeoutOverflowSaturates | |
| AC-03 | TestL22to27_AC03_PrevoteRule | |
| AC-04 | TestL28to33_AC04_PrevoteRuleWithValidRound, TestL28to33_AC04c_RestoredLockAtValidRound | |
| AC-05 | TestL34to35_AC05_PrevoteTimeout, TestL47to48_AC05_PrecommitTimeout | |
| AC-06 | TestL36to43_AC06_LockRule | |
| AC-07 | TestL44to46_AC07_NilPrecommit | |
| AC-08 | TestL49to54_AC08_Decide | |
| AC-09 | TestL57to67_AC09_TimeoutHandlers | |
| AC-10 | TestL55to56_AC10_RoundSkip | |
| AC-11 | TestInv7and8_AC11_RestoreSchedulesOneTimeout, TestL22to27_AC11_RestoredLockGivesNilPrevote, TestInv7_AC11_NewNil, TestInv7_AC11_BrokenSnapshotPanics | |
| AC-12 | TestInv1_AC12a_Property, TestInv4_AC12b_FirstVoteCountsOnly, TestInv4_AC12c_InvalidInputs, TestInv5_AC12d_SendsShareSnap, TestInv12_AC12e_KnownVotes | |
| AC-13 | TestAC13_OneSilentValidatorKeepsProgress | |
| AC-14 | TestL57to67_AC14_SilentValidator | |
| AC-15 | TestAC15a_AgreementWithDelaysCrashAndRestart, TestAC15b_PartitionGivesNoCommitAndNilPrevotes | (c) two runs per seed: `safety_test.go:148` has a loop of 2 runs; no separate test name for (c) |
| AC-16 | TestAC16_BlockIntervalKeepsRoundZero (C.ac-verbose; C.ac16 with `-race -count=3`) | C.ac16 log shows commit rounds `[0 0 0 0]` for heights 1..5 in the lines the clerk read |
| AC-17 | `proven/tasks/consensus-core/explanation.md` exists; it names tests, for example TestL11to21_StartRound, TestL36_LockAndPrecommit, TestAC16_BlockIntervalKeepsRoundZero | Manual check by the reviewer (per goal). No recorded item. The clerk did not run `go test -run` for each named test. The explanation names `TestAC06_BadSignaturesDoNotChangeTheState` and `TestL23_InvalidProposalGivesNoPrevote`; neither is a `--- PASS` line in C.ac-verbose.log (the first is probably in `internal/node`, which that log does not cover; the clerk did not check) |
| AC-18 | `internal/node/node.go` constant `BufferRounds = 4`; used in `internal/runtime/runtime.go:103` and `internal/sim/sim.go:214` | The h+1 buffer tests of `internal/node` are covered by REG.test-race (`go test -race ./...`), not by a named log in the clerk's AC map |
| AC-19 | REG.static (`make check`), REG.test-race, REG.test-linux, C.sim42a and C.sim42b (same digest), C.quick, REG.sim-full, C.diffstat | See section 5 for the diff-stat fact. `internal/archtest` runs inside `go test -race ./...` |

AC with no named test found by the clerk: none. AC-17 is manual; AC-18 and AC-19 are covered by commands.

Missing or open items (facts):

- No evidence item for CR1-02 (round 1 review.md: "Run AC-16 on the candidate core with the base `runtime.go` and keep the log"; marked open there). The clerk found none in evidence.json.
- `review.md` marks CR1-01 (major) as open; the repair is the item C.risk21 (exit 0) and the removal of `C.seed1328081`. `evidence.json` has no `C.seed1328081` item now. The clerk did not check `state.md` for the recorded `SyncDiscards` value.
- CR1-05 items (vuln, secrets, test-linux, sim-full, fuzz 5m, compose-smoke) have recorded items on 1228ebc. The fuzz item uses `FUZZTIME=30s`.
- No long check is running.
- The goal says to record the "new seed 42 digest (C-05) and the list of changed walking-skeleton tests (C-06)". The clerk did not check where that is recorded.
