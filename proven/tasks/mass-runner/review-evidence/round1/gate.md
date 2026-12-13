# Gate and pre-review check (round 1)

## proven-check task mass-runner --gate review

Command: `/Users/romanmiakotin/go/src/github.com/adverax/proven/checks/bin/proven-check task mass-runner --gate review` (run in the checkout root). Raw copy: `gate-raw.txt`.

Full output:
```
proven-check task mass-runner --gate review: PASS (0 fail, 0 warn)
```
Exit status: 0.

## Pre-review check (not a review verdict)

Candidate identity of the recorded checks: 8880c373e67aa6ba044c2f9684b4b64d8e1a9851 (tree 6b9624a0e7050e322f5c25fd0039700d747a14aa). The three `REG.*` items record cdc0e593b418fad53c2fcd7cec45b98a8a4214d0 (HEAD); `git diff --stat 8880c37 HEAD -- . ':!proven'` is empty, so the code is the same. Regression steps table: `proven/project.md` lines 272-285.

### Obligations of goal.md §Verification and regression obligations (line 97 onward)

| Obligation | Status | Evidence IDs / note |
|---|---|---|
| `go test -race ./...` | recorded (CAND-test-race-1, CAND-test-race-2; exit 0, 18 `ok`, 0 `FAIL` each); regression step `test-race` pending (long check) | `REG.test-race.log` has 2 lines and no item in `evidence.json` |
| `make check` | recorded (CAND-check; REG.static) | exit 0 |
| `make vuln` | recorded (REG.vuln) | exit 0 |
| `make secrets` | recorded (REG.secrets) | exit 0 |
| `make fuzz FUZZTIME=30s` | pending (long check) | regression step `fuzz`; no item recorded; goal.md line 100: no new fuzz target |
| `make sim-full` | recorded (CAND-sim-full-1, CAND-sim-full-2; exit 0); regression step `sim-full` pending | same log hash in both runs |
| `make demo-smoke` | pending (long check) | no item recorded |
| `make compose-smoke` | pending (long check) | no item recorded; needs Docker |
| `make test-linux` | pending (long check) | no item recorded |
| `proven-check regress mass-runner` with the profile step table | pending (long check) | steps static, vuln, secrets recorded; test-race, test-linux, sim-full, fuzz, demo-smoke, compose-smoke not recorded as `REG.*` |
| Mutant run of A-05 (AC-10) | pending (long check) | no item recorded |
| Base durations of AC-08 from a worktree at the base | recorded (BASE-test-race-1/2, BASE-quick-1/2, BASE-sim-full-1/2; commit b1f0707) | base has no `mix`; base `sim-full` log hash 91a3647d... |
| First slice timing (A-06) | recorded in `state.md` line 41 (not in `evidence.json`) | no evidence item; text record only |
| Evidence: AC-04 (c) status table and ratio | recorded for the full-mode run (CAND-sim-full-1 summary, ratio 0.124 seed 227); AC-09 run part pending | |
| Evidence: AC-05 (b) counts | recorded (CAND-ac-tests line 449: 100 runs; submitted 2000, eligible 1924, not eligible 76) | |
| Evidence: AC-08 durations, events and virtual time per category | candidate recorded (durations in `evidence.json`; per-category mean events and virtual time in CAND-sim-full-1); base per-category: missing (base has no category; base `sim-full` and `quick` durations only) | |
| Evidence: AC-09 summaries | pending (long check) | |
| No new fuzz target | no item needed | |

### Acceptance criteria (AC table) against recorded checks

| AC | Status | Evidence |
|---|---|---|
| AC-01 (a)-(e) | recorded | CAND-ac-tests: TestMR_AC01a..AC01e (cmd/sim), all PASS |
| AC-01 (f) | recorded | TestMR_AC01f_MixRefusesCallerFields (internal/sim), PASS |
| AC-02 (a) | recorded | TestMR_AC02a_TwoRunsEqual PASS |
| AC-02 (b) | recorded | TestMR_AC02b_RunnerEqualsSingleRuns PASS (internal/sim/runner) |
| AC-02 (c) | recorded | TestMR_AC02c_CommandPrintsTheDigest PASS |
| AC-03 (a)-(c) | recorded | TestMR_AC03a, AC03b, AC03c PASS |
| AC-03 (d) | recorded | CAND-sim-full-1 exit 0 (no `usage`/`internal` line was searched for beyond the exit status) |
| AC-04 (a) | recorded for the full-mode run | all 1000 seeds exit 0; checked 200 (20.0%); delay 100.0%, loss-partition 100.0%; checked seeds with R0 >= 1: 14 |
| AC-04 (b) | recorded | CAND-quick-1: checked 20 of 100 seeds (`TestQuickMode` PASS) |
| AC-04 (c) | partly recorded | full-mode run recorded; AC-09 run pending |
| AC-05 (a)-(b) | recorded | TestMR_AC05ab_WorkloadSeeds PASS; counts above |
| AC-05 (c)-(h) | recorded | TestMR_AC05c, d, e, f, g, h PASS |
| AC-06 (a) configuration | recorded | TestMR_AC06a_ByzantineNonHonest PASS; passing seeds from CAND-sim-full-1 exit 0 |
| AC-06 (b) | recorded | TestMR_AC06b_NamedSeedGivesTheScenarioRun PASS |
| AC-07 (a)-(b) | recorded | TestMR_AC07_Summary PASS |
| AC-08 | recorded | quick 14476 ms and 31324 ms (limit 2 min); sim-full 9910 ms and 9797 ms (limit 10 min); `go test -race ./...` exit 0 twice. `go test -race ./...` duration: base 195164 / 195571 ms, candidate 254845 / 253553 ms (difference of medians about 59 s; limit +120 s). Per-category base values: missing |
| AC-09 | pending (long check) | no item recorded |
| AC-10 | pending (long check) | no item recorded |
| AC-11 (a) | recorded | TestWS_AC10_CrashFreeDigestsEqualBase PASS; CAND-golden-diff exit 0 |
| AC-11 (b) | missing as a recorded check | needs the review of `git diff` for removed or weaker assertions (diff-sim-tests.patch, diff-cmd.patch); a list of changed tests with reasons is not in `evidence.json` |
| AC-11 (c) | recorded | TestMR_AC11c_NonMixRunsEqualBase PASS |

### Missing items (facts)

- Missing: per-category base events and virtual time (AC-08); a recorded list of changed existing tests with reasons (AC-11 (b)).
- Pending long checks: test-race, test-linux, sim-full, fuzz, demo-smoke, compose-smoke as `REG.*` regression steps; AC-09; AC-10.
