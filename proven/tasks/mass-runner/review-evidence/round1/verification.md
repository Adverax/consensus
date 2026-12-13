# Recorded verification (round 1)

Source: `proven/tasks/mass-runner/evidence.json` (recorder `proven-check` for each item). Candidate commit 8880c373e67aa6ba044c2f9684b4b64d8e1a9851, tree 6b9624a0e7050e322f5c25fd0039700d747a14aa. Base b1f070717eab0ac99e166cee7aa9b2391f80aa4f. Log paths are under `proven/tasks/mass-runner/evidence/`.

| id | kind | command | code identity | exit | duration_ms | log |
|---|---|---|---|---|---|---|
| BASE-test-race-1 | baseline | `go test -race -count=1 ./...` | b1f0707 (full) | 0 | 195164 | BASE-test-race-1.log |
| BASE-test-race-2 | baseline | `go test -race -count=1 ./...` | b1f0707 | 0 | 195571 | BASE-test-race-2.log |
| BASE-quick-1 | baseline | `go test -race -count=1 -run TestQuickMode ./internal/sim/runner` | b1f0707 | 0 | 3150 | BASE-quick-1.log |
| BASE-quick-2 | baseline | same | b1f0707 | 0 | 2999 | BASE-quick-2.log |
| BASE-sim-full-1 | baseline | `make sim-full` | b1f0707 | 0 | 2051 | BASE-sim-full-1.log |
| BASE-sim-full-2 | baseline | `make sim-full` | b1f0707 | 0 | 1835 | BASE-sim-full-2.log |
| CAND-test-race-1 | check | `go test -race -count=1 ./...` | 8880c37 | 0 | 254845 | CAND-test-race-1.log |
| CAND-test-race-2 | check | `go test -race -count=1 ./...` | 8880c37 | 0 | 253553 | CAND-test-race-2.log |
| CAND-quick-1 | check | `go test -race -count=1 -run TestQuickMode -v ./internal/sim/runner` | 8880c37 | 0 | 14476 | CAND-quick-1.log |
| CAND-quick-2 | check | same | 8880c37 | 0 | 31324 | CAND-quick-2.log |
| CAND-sim-full-1 | check | `make sim-full` | 8880c37 | 0 | 9910 | CAND-sim-full-1.log |
| CAND-sim-full-2 | check | `make sim-full` | 8880c37 | 0 | 9797 | CAND-sim-full-2.log |
| CAND-check | check | `make check` | 8880c37 | 0 | 752 | CAND-check.log |
| CAND-seed42 | check | `go run -buildvcs=true ./cmd/sim -seed 42` | 8880c37 | 0 | 151 | CAND-seed42.log |
| CAND-golden-diff | check | `git diff --exit-code b1f0707 HEAD -- internal/sim/testdata/ws_base_digests.txt` | 8880c37 (recorded commit) | 0 | 13 | CAND-golden-diff.log (empty; sha256 of empty input) |
| CAND-ac-tests | check | `go test -race -count=1 -v -run 'TestMR_\|TestWS_AC10_CrashFreeDigestsEqualBase' ./internal/sim/... ./cmd/sim/...` | 8880c37 | 0 | 72569 | CAND-ac-tests.log |
| REG.static | full-regression (step static) | `make check` | cdc0e593b418fad53c2fcd7cec45b98a8a4214d0 (HEAD; record commit) | 0 | 870 | REG.static.log |
| REG.vuln | full-regression (step vuln) | `make vuln` | cdc0e59 | 0 | 1634 | REG.vuln.log |
| REG.secrets | full-regression (step secrets) | `make secrets` | cdc0e59 | 0 | 3384 | REG.secrets.log |

Notes (facts): `evidence.json` `candidate.commit` = 8880c373e67aa6ba044c2f9684b4b64d8e1a9851, `candidate.tree` = 6b9624a0e7050e322f5c25fd0039700d747a14aa; `contract.revision` = 3, `approval` = "mandate r10". The `git diff --stat 8880c37 HEAD -- . ':!proven'` is empty (see identity.md). The log `REG.test-race.log` exists (2 lines, `ok ... (cached)` for cmd/consensusctl and cmd/node) and has no item in `evidence.json` yet.

## CAND-sim-full-1.log (16 lines; `make sim-full`)

Summary lines (word for word, shortened only by the removal of the repeated zero columns is NOT done; text as in the log):
- `mode=full base=1 seeds=1000 (repeat: -mode full -base 1 -seeds 1000)`
- `summary: 1000 seeds`
- `  fault-free: 100 seeds, checked 0 (0.0%), short 100 (100.0%), not applicable (loss) 0 (0.0%), not applicable (faulty > f) 0 (0.0%); mean 266 events, 301ms virtual time`
- `  delay: 100 seeds, checked 100 (100.0%), short 0 (0.0%), not applicable (loss) 0 (0.0%), not applicable (faulty > f) 0 (0.0%); mean 10347 events, 41.125s virtual time`
- `  loss-partition: 100 seeds, checked 100 (100.0%), short 0 (0.0%), not applicable (loss) 0 (0.0%), not applicable (faulty > f) 0 (0.0%); mean 9573 events, 41.453s virtual time`
- `  post-loss: 100 seeds, checked 0 (0.0%), short 0 (0.0%), not applicable (loss) 100 (100.0%), not applicable (faulty > f) 0 (0.0%); mean 795 events, 6.391s virtual time`
- `  crash: 100 seeds, checked 0 (0.0%), short 100 (100.0%), not applicable (loss) 0 (0.0%), not applicable (faulty > f) 0 (0.0%); mean 1104 events, 7.75s virtual time`
- `  workload: 100 seeds, checked 0 (0.0%), short 8 (8.0%), not applicable (loss) 92 (92.0%), not applicable (faulty > f) 0 (0.0%); mean 1049 events, 8.219s virtual time`
- `  byzantine: 200 seeds, checked 0 (0.0%), short 23 (11.5%), not applicable (loss) 177 (88.5%), not applicable (faulty > f) 0 (0.0%); mean 1438 events, 9.905s virtual time`
- `  named: 200 seeds, checked 0 (0.0%), short 200 (100.0%), not applicable (loss) 0 (0.0%), not applicable (faulty > f) 0 (0.0%); mean 1176 events, 4.816s virtual time`
- `  all: 1000 seeds, checked 200 (20.0%), short 431 (43.1%), not applicable (loss) 369 (36.9%), not applicable (faulty > f) 0 (0.0%); mean 2836 events, 13.468s virtual time`
- `  checked seeds with R0 >= 1: 14`
- `  check counts: commits 222756, sync commits 1676, integrity checks 445512, executed blocks 222756, non-empty blocks 2984, signed messages 510100`
- `  largest gap/bound ratio: 0.124 (seed 227)`

Last line: `1000 seeds, 2836713 events (mean 2836 per seed), exit 0`

CAND-sim-full-2.log has the same sha256 as CAND-sim-full-1.log (a9dad9b4...).

## CAND-seed42.log

`PASS seed=42 scenario=happy heights=[10 10 10 10] events=267 digest=bb372b415adc9286eaae82695ec6930feb72b1c557e30fc6cf789767b3cc8a89`

## CAND-ac-tests.log (590 lines)

Package lines:
- `ok  	github.com/adverax/consensus/internal/sim	72.378s`
- `ok  	github.com/adverax/consensus/internal/sim/runner	32.808s`
- `ok  	github.com/adverax/consensus/cmd/sim	17.265s`

Top-level `--- PASS` lines: 26. `--- FAIL`: 0 (also 0 for indented subtests). Indented plus top-level `--- PASS`: 158 (includes subtests). `--- SKIP`: 0. Test names (all PASS):
internal/sim: TestMR_AC03a_CategoryShares, TestMR_AC03b_ConfigurationsObeyC06AndA02, TestMR_AC03c_VariantsOccur, TestMR_AC06a_ByzantineNonHonest, TestMR_AC01f_MixRefusesCallerFields, TestMR_R01_TargetIsTheLarger, TestMR_AC02a_TwoRunsEqual, TestMR_AC06b_NamedSeedGivesTheScenarioRun, TestMR_AC04_StopRules, TestMR_AC11c_NonMixRunsEqualBase (10.04s), TestMR_AC05ab_WorkloadSeeds, TestMR_AC05c_MissingEligibleTransaction, TestMR_AC05d_Duplicate, TestMR_AC05e_NotEligibleNotCommitted, TestMR_AC05f_SubmissionWaitsForTheRestart, TestMR_AC05g_TransactionOnlyInItsPool, TestMR_AC05h_SafetyBeforeWorkload, TestWS_AC10_CrashFreeDigestsEqualBase (14.56s).
internal/sim/runner: TestMR_AC02b_RunnerEqualsSingleRuns (31.68s).
cmd/sim: TestMR_AC01a_PassLine, TestMR_AC01b_ModeRunRunsTheMix, TestMR_AC01c_ModeRunHappy, TestMR_AC01d_FailLineForEachName, TestMR_AC01e_Seed42IsTheBase, TestMR_AC02c_CommandPrintsTheDigest, TestMR_AC07_Summary.

## CAND-quick-1.log (6 lines)

- `runner_test.go:101: quick mode base seed 96745896175 (repeat: go test ./internal/sim/runner -run TestQuickMode -base 96745896175)`
- `runner_test.go:116: mean events per seed: 2577; time bound status checked: 20 of 100 seeds`
- `--- PASS: TestQuickMode (12.77s)`
- last lines: `PASS` / `ok  	github.com/adverax/consensus/internal/sim/runner	14.107s`

The log has no line with the word "checked" other than the `runner_test.go:116` line above. CAND-quick-2 was not read for its content (duration_ms 31324 in the record).

## CAND-test-race-1.log (18 lines)

Last 5 lines:
```
ok  	github.com/adverax/consensus/internal/sim	253.965s
ok  	github.com/adverax/consensus/internal/sim/runner	86.845s
ok  	github.com/adverax/consensus/internal/transport	9.693s
ok  	github.com/adverax/consensus/internal/types	2.789s
ok  	github.com/adverax/consensus/internal/wal	1.766s
```
Package lines: `ok` 18, `FAIL` 0, "no test files" 0. CAND-test-race-2.log: `ok` 18, `FAIL` 0 (last lines: sim 253.030s, runner 82.123s, transport 9.626s, types 2.768s, wal 1.746s).

## Pending

The full regression run (the `go test -race` step of the profile table, in progress: `REG.test-race.log` has 2 lines and no `evidence.json` item), the AC-09 results (`-mode full -seeds 5000 -base 1001` or five runs) and the AC-10 mutant results are added after the integrator ends. Also not recorded now: `make fuzz`, `make demo-smoke`, `make compose-smoke`, `make test-linux` (see gate.md).
