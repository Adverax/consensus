# Verification evidence (round 1, task byzantine-nodes)

Source: `proven/tasks/byzantine-nodes/evidence.json` (schema 1; base commit ca37c2386e57909d51ceee75c3f6bd4bdca7e2de; contract revision 6, approval "mandate r10, issue rule, contract review round 5"; candidate commit 99c19e8323f9269c5454b7cd4e68a6e23302f5e0, tree 8ba52fe0083db311f63739d05e0a69331b54c802). All recorder values are "proven-check". Log paths are under `proven/tasks/byzantine-nodes/`. No result in this file was run again by the clerk.

Commit column values: B = 9ff92eb (a `proven/`-only commit after the base; `git diff --stat ca37c23 9ff92eb -- . ':!proven'` is empty, so its code equals the base ca37c23); C = 99c19e8 (the candidate); R = bdd53b4 (HEAD; code equals the candidate, see identity.md); E = 2a99a5a (an earlier candidate commit, see note 1).

## Recorded items (evidence.json, 28 items)

| id | kind | command | commit | exit | duration_ms | log |
|---|---|---|---|---|---|---|
| BASE-test-race | baseline | `go test -race -count=1 ./...` | B (base) | 0 | 276437 | evidence/BASE-test-race.log |
| BASE-sim-test-race-1 | baseline | `go test -race -count=1 ./internal/sim/...` | B (base) | 0 | 231378 | evidence/BASE-sim-test-race-1.log |
| BASE-sim-test-race-2 | baseline | `go test -race -count=1 ./internal/sim/...` | B (base) | 0 | 204315 | evidence/BASE-sim-test-race-2.log |
| BASE-quick | baseline | `go test -race -count=1 -run TestQuickMode ./internal/sim/runner/` | B (base) | 0 | 3801 | evidence/BASE-quick.log |
| BASE-sim-full | baseline | `make sim-full` | B (base) | 0 | 2858 | evidence/BASE-sim-full.log |
| BASE-seed42 | baseline | `go run -buildvcs=true ./cmd/sim -seed 42` | B (base) | 0 | 291 | evidence/BASE-seed42.log |
| CAND-T27-golist | security | `go list -deps ./cmd/node` | E (see note 1) | 0 | 112 | evidence/CAND-T27-golist.log |
| CAND-test-race | check | `go test -race -count=1 ./...` | C | 0 | 195852 | evidence/CAND-test-race.log |
| CAND-sim-test-race-1 | check | `go test -race -count=1 ./internal/sim/...` | C | 0 | 191823 | evidence/CAND-sim-test-race-1.log |
| CAND-sim-test-race-2 | check | `go test -race -count=1 ./internal/sim/...` | C | 0 | 192493 | evidence/CAND-sim-test-race-2.log |
| CAND-quick | check | `go test -race -count=1 -run TestQuickMode ./internal/sim/runner/` | C | 0 | 3035 | evidence/CAND-quick.log |
| CAND-sim-full | check | `make sim-full` | C | 0 | 2147 | evidence/CAND-sim-full.log |
| CAND-seed42 | check | `go run -buildvcs=true ./cmd/sim -seed 42` | C | 0 | 258 | evidence/CAND-seed42.log |
| CAND-golden-diff | check | `git diff --exit-code ca37c23 HEAD -- internal/sim/testdata/ws_base_digests.txt` | C | 0 | 9 | evidence/CAND-golden-diff.log |
| CAND-sf1 | check | `go run -buildvcs=true ./cmd/sim -seed 42 -scenario sf1-equivocating-proposer` | C | 0 | 171 | evidence/CAND-sf1.log |
| CAND-sf2 | check | `go run -buildvcs=true ./cmd/sim -seed 42 -scenario sf2-double-vote` | C | 0 | 154 | evidence/CAND-sf2.log |
| CAND-sf3 | check | `go run -buildvcs=true ./cmd/sim -seed 42 -scenario sf3-silent` | C | 0 | 161 | evidence/CAND-sf3.log |
| CAND-sf4 | check | `go run -buildvcs=true ./cmd/sim -seed 42 -scenario sf4-bad-signatures` | C | 0 | 175 | evidence/CAND-sf4.log |
| CAND-sf5 | check | `go run -buildvcs=true ./cmd/sim -seed 42 -scenario sf5-partition` | C | 0 | 167 | evidence/CAND-sf5.log |
| CAND-sf6 | check | `go run -buildvcs=true ./cmd/sim -seed 42 -scenario sf6-crash-restart` | C | 0 | 301 | evidence/CAND-sf6.log |
| CAND-sf2-repeat | check | `go run -buildvcs=true ./cmd/sim -seed 42 -scenario sf2-double-vote` | C | 0 | 156 | evidence/CAND-sf2-repeat.log |
| CAND-quick-sf2 | check | `go run -buildvcs=true ./cmd/sim -mode quick -seeds 5 -scenario sf2-double-vote` | C | 0 | 166 | evidence/CAND-quick-sf2.log |
| CAND-quick-sf6 | check | `go run -buildvcs=true ./cmd/sim -mode quick -seeds 5 -scenario sf6-crash-restart` | C | 0 | 315 | evidence/CAND-quick-sf6.log |
| CAND-evidence-table | check | `go test -race -count=1 -v -run 'TestBN_ScenarioTable\|TestBN_AC04b\|TestBN_AC04c\|TestBN_AC09\|TestBN_AC10' ./internal/sim/` | C | 0 | 20026 | evidence/CAND-evidence-table.log |
| CAND-check | check | `make check` | C | 0 | 1006 | evidence/CAND-check.log |
| REG.static | full-regression (step static) | `make check` | R | 0 | 927 | evidence/REG.static.log |
| REG.vuln | full-regression (step vuln) | `make vuln` | R | 0 | 1665 | evidence/REG.vuln.log |
| REG.secrets | full-regression (step secrets) | `make secrets` | R | 0 | 3205 | evidence/REG.secrets.log |

Notes (facts):

1. `CAND-T27-golist` is recorded on commit 2a99a5a ("byzantine-nodes: stricter TestWS_AC09 failure rule and the AC-12 (b) test"), not on 99c19e8. `git diff --stat 2a99a5a 99c19e8 -- . ':!proven'` shows 7 changed files (2182 insertions, 10 deletions). No other recorded check is on 2a99a5a. The `go list -deps ./cmd/node` result is not recorded on 99c19e8 in evidence.json.
2. Items on the candidate code (99c19e8): CAND-test-race through CAND-check (22 items above). Items on the base (code equal to ca37c23): the six BASE-* items. Items on HEAD bdd53b4 (code equal to the candidate): the three REG.* items.
3. The log hashes of CAND-sim-full and BASE-sim-full are equal (`91a3647d...`); those of CAND-seed42 and BASE-seed42 are equal (`0c07e160...`); those of CAND-sf2 and CAND-sf2-repeat are equal (`6024c166...`); the log of CAND-golden-diff has the hash of an empty file (`e3b0c442...`). Full `log_sha256` values are in evidence.json.
4. AC-15 durations recorded (ms): base `./internal/sim/...` 231378 and 204315; candidate 191823 and 192493. Base `go test -race ./...` 276437; candidate 195852. Quick mode (TestQuickMode): base 3801, candidate 3035. `make sim-full`: base 2858, candidate 2147. No difference of medians is computed here.
5. The full regression run (`proven-check regress`) is running now. In evidence.json the steps static, vuln and secrets are recorded; the step `test-race` is not recorded yet. The log `evidence/REG.test-race.log` exists in the working tree (untracked, 13 lines at the time of this check, no `PASS`/final line for all packages yet: it ends with `internal/runtime`). The result of the full regression run will be added to this package later. Not part of this package: any step beyond those four.
6. Not recorded in evidence.json: `make fuzz`, `make demo-smoke`, `make compose-smoke`, `make test-linux`, `make fscheck` (goal.md §Verification lists the first four as obligations, line 107). The clerk records this as a fact only; the profile step table decides what the done gate needs.

## Mutant note (AC-16, A-04)

Path: `proven/tasks/byzantine-nodes/evidence-notes/mutants.md` (title "Mutant run (AC-16, A-04)"; code under test commit 99c19e8; worktree `bin/bn-mut-1`, git-ignored, never committed; the note states that all ten mutants are killed by the paired test).

## Evidence table (AC-04 (b), scenario table)

Log: `proven/tasks/byzantine-nodes/evidence/CAND-evidence-table.log` (623 lines; command and commit in the table above). The log has 60 `TABLE` lines (6 scenarios x 10 seeds) and 11 `AC04B` lines (10 seeds and one total line). The lines are copied word for word at the end of this file, section "Verbatim lines".

## Pre-review

Command: `/Users/romanmiakotin/go/src/github.com/adverax/proven/checks/bin/proven-check task byzantine-nodes --gate review` — the clerk was told to run this first. See the section "Gate result" at the end of this section.

### Map: AC to test names in the candidate (99c19e8)

Mapping only (a name appears when it claims the AC by name, by comment or by scope); no judgment of test quality. Line numbers are in the candidate files: `S` = `internal/sim/scenario_test.go`, `C` = `internal/sim/carried_test.go`, `W` = `internal/sim/ws_test.go`, `B` = `internal/byzantine/actor_test.go`, `A` = `internal/archtest/arch_test.go`, `M` = `cmd/sim/main_test.go`, `R` = `internal/sim/runner/runner_test.go`.

| AC | Tests found | Other evidence (recorded checks) |
|---|---|---|
| AC-01 | (a) `TestSF_AC01a_NamedScenariosPass` S:102, `TestSF_AC01_PlanValues` S:127; (c) `cmd/sim` exit 2 for an unknown scenario: `TestExitCodes` case "unknown scenario" M:27 (name `-scenario nope`) and a check with `sf9-nosuch` M:86; the sim test with `Scenario: "nosuch"` S:180 (`usage`); (d) `TestReportScenarioFailure` M:70; (e) `TestAC01e_NamedScenarios` R:52; (f) `TestSF_AC01f_CallerFields` S:165 | (b) CAND-sf1..CAND-sf6 (run `-seed 42 -scenario <name>`), (e) CAND-quick-sf2, CAND-quick-sf6; the exact `-scenario nosuch` command run is not recorded (see M:86 for a test with another unknown name) |
| AC-02 | (a) `TestArchitecture` A:265, `TestCheckerRules` A:329 (cases "time.Now in internal/byzantine" and "go statement in internal/byzantine" are added in the diff; the `internal/byzantine` entry is added to a package list in `arch_test.go`); (b) `internal/byzantine` unit tests: `TestDeterministic` B:214, `TestRetransmissionSameTreatment` B:243, `TestEquivocatingProposerGroups` B:310, `TestEquivocatingProposerSplitToX` B:380, `TestDoubleVotePairs` B:395, `TestDoubleVoteUsesSecondBlock` B:438, `TestSilent` B:463, `TestBadSignature` B:479, `TestSyncServer` B:547, `TestFarFuture` B:610, `TestConflictingPrevotes` B:628, `TestInvalidProposal` B:647, `TestPassThrough` B:688, `TestNeverToSelf` B:711 | |
| AC-03 | `TestSF_AC03_EquivocatingProposer` S:218; also `TestEquivocatingProposerGroups` B:310 | CAND-sf1; TABLE lines of sf1 |
| AC-04 | (a) `TestSF_AC04a_DoubleVote` S:269; (b) `TestBN_AC04b_SplitDelivery` C:202; (c) `TestBN_AC04c_R206` C:320; also `TestDoubleVotePairs` B:395, `TestDoubleVoteUsesSecondBlock` B:438 | CAND-sf2; CAND-evidence-table (AC04B lines) |
| AC-05 | `TestSF_AC05_Silent` S:303; also `TestSilent` B:463 | CAND-sf3 |
| AC-06 | (a) `TestSF_AC06a_BadSignatures` S:324; (b) `TestSF_AC06b_DifferentialUndecodable` S:415; also `TestBadSignature` B:479 | CAND-sf4; (c) mutant M1 in the mutant note |
| AC-07 | (a)–(d) `TestSF_AC07_Partition` S:459; (e) `TestSF_AC07e_NonVacuity` S:486 | CAND-sf5; mutant M5 in the mutant note |
| AC-08 | `TestSF_AC08_CrashRestart` S:509, `TestSF_AC08_KindsAndCrashTypes` S:552; also `TestSyncServer` B:547 | CAND-sf6; mutant M4 in the mutant note |
| AC-09 | `TestBN_AC09_FarFuture` C:424; also `TestFarFuture` B:610 | CAND-evidence-table |
| AC-10 | `TestBN_AC10_InvalidProposal` C:497; also `TestInvalidProposal` B:647 | CAND-evidence-table; mutant M2 in the mutant note |
| AC-11 | (a) `TestSF_AC11a_MissingResult` S:569; (b) `TestSF_AC11b_SafetyBeforeScenario` S:621; (c) `TestSF_AC11c_Counts` S:643; also `TestBN_ScenarioTable` C:595 | CAND-evidence-table (TABLE lines) |
| AC-12 | (a) `TestWS_AC12a_FailureRule` W:233 and the changed `TestWS_AC09_NoEquivocationAcrossRestarts` W:206 (calls `logLiveness`, W:257 and W:281); (b) `TestWS_AC12b_RestartAfterEnd` W:251 | |
| AC-13 | `TestNodeBinaryHasNoByzantine` A:309; `TestCheckerRules` cases "byzantine from transport" A:375, "byzantine from cmd/node" A:376, "byzantine from sim" A:377 (and "byzantine from cmd/byznode" A:378) | CAND-T27-golist (recorded on commit 2a99a5a, see note 1) |
| AC-14 | (a) `TestWS_AC10_CrashFreeDigestsEqualBase` W:58 (unchanged by name; the file `ws_test.go` is changed: +49 -1); (b) the full test run | CAND-golden-diff, CAND-seed42 against BASE-seed42, CAND-test-race |
| AC-15 | no test found (method: timed runs) | BASE-sim-test-race-1/2, CAND-sim-test-race-1/2, BASE-quick/CAND-quick, CAND-test-race (durations in note 4) |
| AC-16 | no test found (method: mutant run, never committed) | `evidence-notes/mutants.md` |

ACs with "no test found": AC-15 and AC-16 (the contract method for each is a timed run or a mutant run, not a committed test).

### Gate result (word for word)

Command: `/Users/romanmiakotin/go/src/github.com/adverax/proven/checks/bin/proven-check task byzantine-nodes --gate review` (run in `/Users/romanmiakotin/factory/consensus` at HEAD bdd53b4 with the working tree as in identity.md). Raw output with the exit code: `gate-review.txt` in this directory.

```
proven-check task byzantine-nodes --gate review: FAIL (1 fail, 0 warn)
  FAIL evidence.stale: evidence CAND-T27-golist ran on 2a99a5a5ec, not on the candidate
exit=1
```

### Required checks against the current candidate identity (facts)

| Check | Items | Ran on candidate 99c19e8 | Exit | Threshold / evidence |
|---|---|---|---|---|
| Acceptance (AC-01..AC-15) | CAND-test-race, CAND-sim-test-race-1/2, CAND-quick, CAND-sim-full, CAND-seed42, CAND-golden-diff, CAND-sf1..sf6, CAND-sf2-repeat, CAND-quick-sf2, CAND-quick-sf6, CAND-evidence-table | yes | 0 | AC-15 durations are in note 4; no computed medians or comparison against the 120 s limit are recorded in evidence.json |
| Contract (C8 CLI, C2 port use) | CAND-sf1..sf6 and the quick runs (command runs); tests in the map above | yes | 0 | `-scenario nosuch` exit 2 command run: not recorded (a test covers it, see AC-01 row) |
| Security (T-27 `go list -deps ./cmd/node`) | CAND-T27-golist | no: recorded on 2a99a5a | 0 | the gate fails on this item (see above) |
| End-to-end (`make demo-smoke`, `make compose-smoke`) | none | not recorded | n/a | missing from evidence.json (not required by the gate output above) |
| Tooling baseline: `make check` | CAND-check (C), REG.static (R) | yes | 0 | in threshold per exit 0 |
| Tooling baseline: `make vuln`, `make secrets` | REG.vuln, REG.secrets (on HEAD bdd53b4; code equals the candidate) | code-equal | 0 | in threshold per exit 0 |
| Tooling baseline: `go test -race ./...` full regression step | CAND-test-race (C); REG.test-race | yes (CAND-test-race); REG.test-race running | 0 / running | REG.test-race: running (see note 5) |
| Fuzz (`make fuzz FUZZTIME=30s`) | none | not recorded | n/a | goal.md line 110: "No new decoder, so no new fuzz target."; goal.md line 107 lists `make fuzz FUZZTIME=30s` |
| Mutant run (AC-16) | `evidence-notes/mutants.md` (a note, not a `proven-check` item) | commit 99c19e8 per the note | n/a | note only; no log path |


## Verbatim lines of CAND-evidence-table.log

The lines below are the output of `grep -E 'TABLE|AC04B' proven/tasks/byzantine-nodes/evidence/CAND-evidence-table.log` (71 lines), appended without change.

    carried_test.go:599: TABLE scenario=sf1-equivocating-proposer seed=1 result=pass bound="short" ratio=0.062 T0=0s highest_commit_round=1 actor{sent=103 dropped=0 changed=14 added=0 forged=0 answered=1} evidence{entries=3 nodes=1} invalid_message=0 bad_delivered=0 sync_discards=0 buffer_drops=0
    carried_test.go:599: TABLE scenario=sf1-equivocating-proposer seed=2 result=pass bound="short" ratio=0.062 T0=0s highest_commit_round=1 actor{sent=90 dropped=0 changed=14 added=0 forged=0 answered=1} evidence{entries=2 nodes=1} invalid_message=0 bad_delivered=0 sync_discards=0 buffer_drops=0
    carried_test.go:599: TABLE scenario=sf1-equivocating-proposer seed=3 result=pass bound="short" ratio=0.062 T0=0s highest_commit_round=1 actor{sent=71 dropped=0 changed=12 added=0 forged=0 answered=1} evidence{entries=2 nodes=1} invalid_message=0 bad_delivered=0 sync_discards=0 buffer_drops=0
    carried_test.go:599: TABLE scenario=sf1-equivocating-proposer seed=4 result=pass bound="short" ratio=0.062 T0=0s highest_commit_round=1 actor{sent=159 dropped=0 changed=30 added=0 forged=0 answered=0} evidence{entries=3 nodes=1} invalid_message=0 bad_delivered=0 sync_discards=0 buffer_drops=0
    carried_test.go:599: TABLE scenario=sf1-equivocating-proposer seed=5 result=pass bound="short" ratio=0.062 T0=0s highest_commit_round=1 actor{sent=105 dropped=0 changed=14 added=0 forged=0 answered=3} evidence{entries=3 nodes=1} invalid_message=0 bad_delivered=0 sync_discards=0 buffer_drops=0
    carried_test.go:599: TABLE scenario=sf1-equivocating-proposer seed=6 result=pass bound="short" ratio=0.062 T0=0s highest_commit_round=1 actor{sent=77 dropped=0 changed=14 added=0 forged=0 answered=2} evidence{entries=2 nodes=1} invalid_message=0 bad_delivered=0 sync_discards=6 buffer_drops=0
    carried_test.go:599: TABLE scenario=sf1-equivocating-proposer seed=7 result=pass bound="short" ratio=0.062 T0=0s highest_commit_round=1 actor{sent=85 dropped=0 changed=12 added=0 forged=0 answered=1} evidence{entries=2 nodes=1} invalid_message=0 bad_delivered=0 sync_discards=0 buffer_drops=0
    carried_test.go:599: TABLE scenario=sf1-equivocating-proposer seed=42 result=pass bound="short" ratio=0.062 T0=0s highest_commit_round=1 actor{sent=88 dropped=0 changed=12 added=0 forged=0 answered=1} evidence{entries=2 nodes=1} invalid_message=0 bad_delivered=0 sync_discards=1 buffer_drops=0
    carried_test.go:599: TABLE scenario=sf1-equivocating-proposer seed=1000 result=pass bound="short" ratio=0.062 T0=0s highest_commit_round=1 actor{sent=93 dropped=0 changed=14 added=0 forged=0 answered=1} evidence{entries=3 nodes=1} invalid_message=0 bad_delivered=0 sync_discards=0 buffer_drops=0
    carried_test.go:599: TABLE scenario=sf1-equivocating-proposer seed=1099511627776 result=pass bound="short" ratio=0.062 T0=0s highest_commit_round=1 actor{sent=117 dropped=0 changed=22 added=0 forged=0 answered=1} evidence{entries=3 nodes=1} invalid_message=0 bad_delivered=0 sync_discards=0 buffer_drops=0
    carried_test.go:206: AC04B seed=1 result=pass b=1 X=3 rounds_of_b_with_second_block=3 shape_rounds=2 evidence_nodes=3 highest_commit_round=0 bound=short ratio=0.074
    carried_test.go:206: AC04B seed=2 result=pass b=2 X=1 rounds_of_b_with_second_block=3 shape_rounds=3 evidence_nodes=3 highest_commit_round=1 bound=short ratio=0.151
    carried_test.go:206: AC04B seed=3 result=pass b=3 X=2 rounds_of_b_with_second_block=3 shape_rounds=3 evidence_nodes=3 highest_commit_round=1 bound=short ratio=0.181
    carried_test.go:206: AC04B seed=4 result=pass b=0 X=2 rounds_of_b_with_second_block=3 shape_rounds=3 evidence_nodes=3 highest_commit_round=1 bound=short ratio=0.074
    carried_test.go:206: AC04B seed=5 result=pass b=1 X=0 rounds_of_b_with_second_block=4 shape_rounds=4 evidence_nodes=3 highest_commit_round=1 bound=short ratio=0.123
    carried_test.go:206: AC04B seed=6 result=pass b=2 X=0 rounds_of_b_with_second_block=3 shape_rounds=2 evidence_nodes=3 highest_commit_round=1 bound=short ratio=0.075
    carried_test.go:206: AC04B seed=7 result=pass b=3 X=1 rounds_of_b_with_second_block=2 shape_rounds=2 evidence_nodes=3 highest_commit_round=0 bound=short ratio=0.076
    carried_test.go:206: AC04B seed=42 result=pass b=2 X=3 rounds_of_b_with_second_block=3 shape_rounds=2 evidence_nodes=3 highest_commit_round=1 bound=short ratio=0.123
    carried_test.go:206: AC04B seed=1000 result=pass b=0 X=3 rounds_of_b_with_second_block=3 shape_rounds=3 evidence_nodes=3 highest_commit_round=0 bound=short ratio=0.073
    carried_test.go:206: AC04B seed=1099511627776 result=pass b=0 X=3 rounds_of_b_with_second_block=3 shape_rounds=3 evidence_nodes=3 highest_commit_round=0 bound=short ratio=0.072
    carried_test.go:234: AC04B total shape_rounds=27 seeds_without_evidence=0
    carried_test.go:599: TABLE scenario=sf2-double-vote seed=1 result=pass bound="short" ratio=0.001 T0=0s highest_commit_round=0 actor{sent=123 dropped=0 changed=60 added=0 forged=0 answered=0} evidence{entries=38 nodes=3} invalid_message=0 bad_delivered=0 sync_discards=0 buffer_drops=0
    carried_test.go:599: TABLE scenario=sf2-double-vote seed=2 result=pass bound="short" ratio=0.001 T0=0s highest_commit_round=0 actor{sent=129 dropped=0 changed=63 added=0 forged=0 answered=0} evidence{entries=37 nodes=3} invalid_message=0 bad_delivered=0 sync_discards=0 buffer_drops=0
    carried_test.go:599: TABLE scenario=sf2-double-vote seed=3 result=pass bound="short" ratio=0.001 T0=0s highest_commit_round=0 actor{sent=122 dropped=0 changed=60 added=0 forged=0 answered=0} evidence{entries=39 nodes=3} invalid_message=0 bad_delivered=0 sync_discards=0 buffer_drops=0
    carried_test.go:599: TABLE scenario=sf2-double-vote seed=4 result=pass bound="short" ratio=0.002 T0=0s highest_commit_round=0 actor{sent=123 dropped=0 changed=60 added=0 forged=0 answered=0} evidence{entries=42 nodes=3} invalid_message=0 bad_delivered=0 sync_discards=0 buffer_drops=0
    carried_test.go:599: TABLE scenario=sf2-double-vote seed=5 result=pass bound="short" ratio=0.092 T0=0s highest_commit_round=1 actor{sent=191 dropped=0 changed=108 added=0 forged=0 answered=1} evidence{entries=42 nodes=3} invalid_message=0 bad_delivered=0 sync_discards=0 buffer_drops=0
    carried_test.go:599: TABLE scenario=sf2-double-vote seed=6 result=pass bound="short" ratio=0.001 T0=0s highest_commit_round=0 actor{sent=129 dropped=0 changed=63 added=0 forged=0 answered=0} evidence{entries=34 nodes=3} invalid_message=0 bad_delivered=0 sync_discards=0 buffer_drops=0
    carried_test.go:599: TABLE scenario=sf2-double-vote seed=7 result=pass bound="short" ratio=0.002 T0=0s highest_commit_round=0 actor{sent=122 dropped=0 changed=60 added=0 forged=0 answered=0} evidence{entries=34 nodes=3} invalid_message=0 bad_delivered=0 sync_discards=0 buffer_drops=0
    carried_test.go:599: TABLE scenario=sf2-double-vote seed=42 result=pass bound="short" ratio=0.002 T0=0s highest_commit_round=0 actor{sent=129 dropped=0 changed=63 added=0 forged=0 answered=0} evidence{entries=34 nodes=3} invalid_message=0 bad_delivered=0 sync_discards=0 buffer_drops=0
    carried_test.go:599: TABLE scenario=sf2-double-vote seed=1000 result=pass bound="short" ratio=0.002 T0=0s highest_commit_round=0 actor{sent=123 dropped=0 changed=60 added=0 forged=0 answered=0} evidence{entries=39 nodes=3} invalid_message=0 bad_delivered=0 sync_discards=0 buffer_drops=0
    carried_test.go:599: TABLE scenario=sf2-double-vote seed=1099511627776 result=pass bound="short" ratio=0.001 T0=0s highest_commit_round=0 actor{sent=117 dropped=0 changed=57 added=0 forged=0 answered=0} evidence{entries=32 nodes=3} invalid_message=0 bad_delivered=0 sync_discards=0 buffer_drops=0
    carried_test.go:599: TABLE scenario=sf3-silent seed=1 result=pass bound="short" ratio=0.063 T0=0s highest_commit_round=1 actor{sent=0 dropped=288 changed=0 added=0 forged=0 answered=0} evidence{entries=0 nodes=0} invalid_message=0 bad_delivered=0 sync_discards=0 buffer_drops=0
    carried_test.go:599: TABLE scenario=sf3-silent seed=2 result=pass bound="short" ratio=0.063 T0=0s highest_commit_round=1 actor{sent=0 dropped=216 changed=0 added=0 forged=0 answered=0} evidence{entries=0 nodes=0} invalid_message=0 bad_delivered=0 sync_discards=0 buffer_drops=0
    carried_test.go:599: TABLE scenario=sf3-silent seed=3 result=pass bound="short" ratio=0.063 T0=0s highest_commit_round=1 actor{sent=0 dropped=210 changed=0 added=0 forged=0 answered=0} evidence{entries=0 nodes=0} invalid_message=0 bad_delivered=0 sync_discards=0 buffer_drops=0
    carried_test.go:599: TABLE scenario=sf3-silent seed=4 result=pass bound="short" ratio=0.062 T0=0s highest_commit_round=1 actor{sent=0 dropped=288 changed=0 added=0 forged=0 answered=0} evidence{entries=0 nodes=0} invalid_message=0 bad_delivered=0 sync_discards=0 buffer_drops=0
    carried_test.go:599: TABLE scenario=sf3-silent seed=5 result=pass bound="short" ratio=0.063 T0=0s highest_commit_round=1 actor{sent=0 dropped=327 changed=0 added=0 forged=0 answered=0} evidence{entries=0 nodes=0} invalid_message=0 bad_delivered=0 sync_discards=0 buffer_drops=0
    carried_test.go:599: TABLE scenario=sf3-silent seed=6 result=pass bound="short" ratio=0.062 T0=0s highest_commit_round=1 actor{sent=0 dropped=216 changed=0 added=0 forged=0 answered=0} evidence{entries=0 nodes=0} invalid_message=0 bad_delivered=0 sync_discards=0 buffer_drops=0
    carried_test.go:599: TABLE scenario=sf3-silent seed=7 result=pass bound="short" ratio=0.062 T0=0s highest_commit_round=1 actor{sent=0 dropped=210 changed=0 added=0 forged=0 answered=0} evidence{entries=0 nodes=0} invalid_message=0 bad_delivered=0 sync_discards=0 buffer_drops=0
    carried_test.go:599: TABLE scenario=sf3-silent seed=42 result=pass bound="short" ratio=0.063 T0=0s highest_commit_round=1 actor{sent=0 dropped=216 changed=0 added=0 forged=0 answered=0} evidence{entries=0 nodes=0} invalid_message=0 bad_delivered=0 sync_discards=0 buffer_drops=0
    carried_test.go:599: TABLE scenario=sf3-silent seed=1000 result=pass bound="short" ratio=0.062 T0=0s highest_commit_round=1 actor{sent=0 dropped=285 changed=0 added=0 forged=0 answered=0} evidence{entries=0 nodes=0} invalid_message=0 bad_delivered=0 sync_discards=0 buffer_drops=0
    carried_test.go:599: TABLE scenario=sf3-silent seed=1099511627776 result=pass bound="short" ratio=0.062 T0=0s highest_commit_round=1 actor{sent=0 dropped=285 changed=0 added=0 forged=0 answered=0} evidence{entries=0 nodes=0} invalid_message=0 bad_delivered=0 sync_discards=0 buffer_drops=0
    carried_test.go:599: TABLE scenario=sf4-bad-signatures seed=1 result=pass bound="short" ratio=0.062 T0=0s highest_commit_round=1 actor{sent=477 dropped=0 changed=177 added=264 forged=0 answered=0} evidence{entries=0 nodes=0} invalid_message=441 bad_delivered=441 sync_discards=0 buffer_drops=0
    carried_test.go:599: TABLE scenario=sf4-bad-signatures seed=2 result=pass bound="short" ratio=0.062 T0=0s highest_commit_round=1 actor{sent=390 dropped=0 changed=144 added=222 forged=0 answered=0} evidence{entries=0 nodes=0} invalid_message=358 bad_delivered=358 sync_discards=0 buffer_drops=0
    carried_test.go:599: TABLE scenario=sf4-bad-signatures seed=3 result=pass bound="short" ratio=0.063 T0=0s highest_commit_round=1 actor{sent=378 dropped=0 changed=138 added=216 forged=0 answered=0} evidence{entries=0 nodes=0} invalid_message=354 bad_delivered=354 sync_discards=0 buffer_drops=0
    carried_test.go:599: TABLE scenario=sf4-bad-signatures seed=4 result=pass bound="short" ratio=0.062 T0=0s highest_commit_round=1 actor{sent=477 dropped=0 changed=177 added=264 forged=0 answered=0} evidence{entries=0 nodes=0} invalid_message=441 bad_delivered=441 sync_discards=0 buffer_drops=0
    carried_test.go:599: TABLE scenario=sf4-bad-signatures seed=5 result=pass bound="short" ratio=0.062 T0=0s highest_commit_round=1 actor{sent=477 dropped=0 changed=177 added=264 forged=0 answered=0} evidence{entries=0 nodes=0} invalid_message=441 bad_delivered=441 sync_discards=0 buffer_drops=0
    carried_test.go:599: TABLE scenario=sf4-bad-signatures seed=6 result=pass bound="short" ratio=0.063 T0=0s highest_commit_round=1 actor{sent=390 dropped=0 changed=144 added=222 forged=0 answered=0} evidence{entries=0 nodes=0} invalid_message=364 bad_delivered=364 sync_discards=0 buffer_drops=0
    carried_test.go:599: TABLE scenario=sf4-bad-signatures seed=7 result=pass bound="short" ratio=0.062 T0=0s highest_commit_round=1 actor{sent=378 dropped=0 changed=138 added=216 forged=0 answered=0} evidence{entries=0 nodes=0} invalid_message=354 bad_delivered=354 sync_discards=0 buffer_drops=0
    carried_test.go:599: TABLE scenario=sf4-bad-signatures seed=42 result=pass bound="short" ratio=0.062 T0=0s highest_commit_round=1 actor{sent=390 dropped=0 changed=144 added=222 forged=0 answered=0} evidence{entries=0 nodes=0} invalid_message=363 bad_delivered=363 sync_discards=0 buffer_drops=0
    carried_test.go:599: TABLE scenario=sf4-bad-signatures seed=1000 result=pass bound="short" ratio=0.062 T0=0s highest_commit_round=1 actor{sent=477 dropped=0 changed=177 added=264 forged=0 answered=0} evidence{entries=0 nodes=0} invalid_message=436 bad_delivered=436 sync_discards=0 buffer_drops=0
    carried_test.go:599: TABLE scenario=sf4-bad-signatures seed=1099511627776 result=pass bound="short" ratio=0.062 T0=0s highest_commit_round=1 actor{sent=486 dropped=0 changed=180 added=270 forged=0 answered=0} evidence{entries=0 nodes=0} invalid_message=441 bad_delivered=441 sync_discards=0 buffer_drops=0
    carried_test.go:599: TABLE scenario=sf5-partition seed=1 result=pass bound="short" ratio=0.031 T0=5s highest_commit_round=0 actor{sent=0 dropped=0 changed=0 added=0 forged=0 answered=0} evidence{entries=0 nodes=0} invalid_message=0 bad_delivered=0 sync_discards=0 buffer_drops=0 f5{hs=6 top=7}
    carried_test.go:599: TABLE scenario=sf5-partition seed=2 result=pass bound="short" ratio=0.001 T0=5s highest_commit_round=0 actor{sent=0 dropped=0 changed=0 added=0 forged=0 answered=0} evidence{entries=0 nodes=0} invalid_message=0 bad_delivered=0 sync_discards=0 buffer_drops=0 f5{hs=6 top=0}
    carried_test.go:599: TABLE scenario=sf5-partition seed=3 result=pass bound="short" ratio=0.093 T0=5s highest_commit_round=1 actor{sent=0 dropped=0 changed=0 added=0 forged=0 answered=0} evidence{entries=0 nodes=0} invalid_message=0 bad_delivered=0 sync_discards=0 buffer_drops=0 f5{hs=6 top=7}
    carried_test.go:599: TABLE scenario=sf5-partition seed=4 result=pass bound="short" ratio=0.001 T0=5s highest_commit_round=0 actor{sent=0 dropped=0 changed=0 added=0 forged=0 answered=0} evidence{entries=0 nodes=0} invalid_message=0 bad_delivered=0 sync_discards=0 buffer_drops=0 f5{hs=6 top=0}
    carried_test.go:599: TABLE scenario=sf5-partition seed=5 result=pass bound="short" ratio=0.062 T0=5s highest_commit_round=1 actor{sent=0 dropped=0 changed=0 added=0 forged=0 answered=0} evidence{entries=0 nodes=0} invalid_message=0 bad_delivered=0 sync_discards=0 buffer_drops=0 f5{hs=6 top=6}
    carried_test.go:599: TABLE scenario=sf5-partition seed=6 result=pass bound="short" ratio=0.001 T0=5s highest_commit_round=0 actor{sent=0 dropped=0 changed=0 added=0 forged=0 answered=0} evidence{entries=0 nodes=0} invalid_message=0 bad_delivered=0 sync_discards=0 buffer_drops=0 f5{hs=7 top=0}
    carried_test.go:599: TABLE scenario=sf5-partition seed=7 result=pass bound="short" ratio=0.001 T0=5s highest_commit_round=0 actor{sent=0 dropped=0 changed=0 added=0 forged=0 answered=0} evidence{entries=0 nodes=0} invalid_message=0 bad_delivered=0 sync_discards=0 buffer_drops=0 f5{hs=6 top=0}
    carried_test.go:599: TABLE scenario=sf5-partition seed=42 result=pass bound="short" ratio=0.031 T0=5s highest_commit_round=1 actor{sent=0 dropped=0 changed=0 added=0 forged=0 answered=0} evidence{entries=0 nodes=0} invalid_message=0 bad_delivered=0 sync_discards=0 buffer_drops=0 f5{hs=6 top=0}
    carried_test.go:599: TABLE scenario=sf5-partition seed=1000 result=pass bound="short" ratio=0.061 T0=5s highest_commit_round=1 actor{sent=0 dropped=0 changed=0 added=0 forged=0 answered=0} evidence{entries=0 nodes=0} invalid_message=0 bad_delivered=0 sync_discards=0 buffer_drops=0 f5{hs=7 top=0}
    carried_test.go:599: TABLE scenario=sf5-partition seed=1099511627776 result=pass bound="short" ratio=0.001 T0=5s highest_commit_round=0 actor{sent=0 dropped=0 changed=0 added=0 forged=0 answered=0} evidence{entries=0 nodes=0} invalid_message=0 bad_delivered=0 sync_discards=0 buffer_drops=0 f5{hs=7 top=0}
    carried_test.go:599: TABLE scenario=sf6-crash-restart seed=1 result=pass bound="short" ratio=0.050 T0=3s highest_commit_round=1 actor{sent=278 dropped=0 changed=1 added=0 forged=1 answered=2} evidence{entries=0 nodes=0} invalid_message=0 bad_delivered=0 sync_discards=5 buffer_drops=0 f6{sent_before=23 sent_after=203 first_sync_peer=2 requests_to_b=2 rejected_b=2 sync_commits=7 from_b=0 kind=1 crash=PC}
    carried_test.go:599: TABLE scenario=sf6-crash-restart seed=2 result=pass bound="short" ratio=0.051 T0=3s highest_commit_round=1 actor{sent=277 dropped=2 changed=0 added=0 forged=0 answered=0} evidence{entries=0 nodes=0} invalid_message=0 bad_delivered=0 sync_discards=22 buffer_drops=0 f6{sent_before=24 sent_after=202 first_sync_peer=3 requests_to_b=2 rejected_b=0 sync_commits=8 from_b=0 kind=2 crash=PC}
    carried_test.go:599: TABLE scenario=sf6-crash-restart seed=3 result=pass bound="short" ratio=0.049 T0=3s highest_commit_round=1 actor{sent=277 dropped=0 changed=1 added=0 forged=1 answered=2} evidence{entries=0 nodes=0} invalid_message=0 bad_delivered=0 sync_discards=4 buffer_drops=0 f6{sent_before=22 sent_after=208 first_sync_peer=0 requests_to_b=2 rejected_b=2 sync_commits=5 from_b=0 kind=0 crash=PL}
    carried_test.go:599: TABLE scenario=sf6-crash-restart seed=4 result=pass bound="short" ratio=0.049 T0=3s highest_commit_round=1 actor{sent=270 dropped=0 changed=1 added=0 forged=1 answered=2} evidence{entries=0 nodes=0} invalid_message=0 bad_delivered=0 sync_discards=3 buffer_drops=0 f6{sent_before=23 sent_after=204 first_sync_peer=2 requests_to_b=2 rejected_b=2 sync_commits=7 from_b=0 kind=1 crash=PL}
    carried_test.go:599: TABLE scenario=sf6-crash-restart seed=5 result=pass bound="short" ratio=0.050 T0=3s highest_commit_round=1 actor{sent=268 dropped=2 changed=0 added=0 forged=0 answered=0} evidence{entries=0 nodes=0} invalid_message=0 bad_delivered=0 sync_discards=21 buffer_drops=0 f6{sent_before=23 sent_after=207 first_sync_peer=3 requests_to_b=2 rejected_b=0 sync_commits=8 from_b=0 kind=2 crash=PL}
    carried_test.go:599: TABLE scenario=sf6-crash-restart seed=6 result=pass bound="short" ratio=0.051 T0=3s highest_commit_round=1 actor{sent=281 dropped=0 changed=1 added=0 forged=1 answered=2} evidence{entries=0 nodes=0} invalid_message=0 bad_delivered=0 sync_discards=4 buffer_drops=0 f6{sent_before=24 sent_after=203 first_sync_peer=0 requests_to_b=2 rejected_b=2 sync_commits=8 from_b=0 kind=0 crash=PC}
    carried_test.go:599: TABLE scenario=sf6-crash-restart seed=7 result=pass bound="short" ratio=0.049 T0=3s highest_commit_round=1 actor{sent=279 dropped=0 changed=1 added=0 forged=1 answered=2} evidence{entries=0 nodes=0} invalid_message=0 bad_delivered=0 sync_discards=4 buffer_drops=0 f6{sent_before=22 sent_after=206 first_sync_peer=1 requests_to_b=2 rejected_b=2 sync_commits=5 from_b=0 kind=1 crash=PC}
    carried_test.go:599: TABLE scenario=sf6-crash-restart seed=42 result=pass bound="short" ratio=0.047 T0=3s highest_commit_round=1 actor{sent=267 dropped=0 changed=1 added=0 forged=1 answered=2} evidence{entries=0 nodes=0} invalid_message=0 bad_delivered=0 sync_discards=4 buffer_drops=0 f6{sent_before=22 sent_after=213 first_sync_peer=0 requests_to_b=2 rejected_b=2 sync_commits=5 from_b=0 kind=0 crash=PC}
    carried_test.go:599: TABLE scenario=sf6-crash-restart seed=1000 result=pass bound="short" ratio=0.049 T0=3s highest_commit_round=1 actor{sent=264 dropped=0 changed=1 added=0 forged=1 answered=2} evidence{entries=0 nodes=0} invalid_message=0 bad_delivered=0 sync_discards=5 buffer_drops=0 f6{sent_before=25 sent_after=204 first_sync_peer=2 requests_to_b=2 rejected_b=2 sync_commits=5 from_b=0 kind=1 crash=PL}
    carried_test.go:599: TABLE scenario=sf6-crash-restart seed=1099511627776 result=pass bound="short" ratio=0.046 T0=3s highest_commit_round=1 actor{sent=270 dropped=0 changed=1 added=0 forged=1 answered=2} evidence{entries=0 nodes=0} invalid_message=0 bad_delivered=0 sync_discards=3 buffer_drops=0 f6{sent_before=26 sent_after=208 first_sync_peer=2 requests_to_b=2 rejected_b=2 sync_commits=5 from_b=0 kind=1 crash=PL}
