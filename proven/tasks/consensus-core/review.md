# Adversarial review: consensus-core

## Contract review (factory issue rule, input contract 5.4 item 5)

### Round 1
Type: design (contract trace check)
Reviewer/profile and confirmed model: new `proven:reviewer` (Opus by definition), agent a75160612d8f123c2; driver confirmation in the session record
Contract revision and source identity: goal.md r1 (working tree, uncommitted)
Baseline / candidate identity: `main` 73ed226 (code outside `proven/` = 4fdff55)
Scope and inspected evidence: goal r1; input contract 5.4, §2; profile r7 (F-01, F-02, S-F1, S-F3, S-F5, NFR-01..NFR-06, PC rows, mandate, regression steps); contracts r15 (C1, C2, C5 Load validation); threat model T-04, T-05, T-09, T-10; skeleton.md (task sequence, test strategy); readiness.md; plan.md §Carried checks; ratification.md RAT-12, RAT-17..RAT-19; risks.md RISK-21; sim-faults goal terms; walking-skeleton non-goals; `internal/consensus/consensus.go`, `consensus_test.go`, `internal/runtime/runtime.go`, `config.go`, `internal/sim/sim.go`, `faults.go`, `internal/node/node.go`, `internal/wal/mem.go`, `internal/transport/transport.go`
Verdict: CHANGES_REQUIRED (4 major)
Trace: R-01 and R-04 agree with Algorithm 1 lines 11–67 condition by condition. Items 2–4: each R and AC cites a profile, threat-model or frozen-contract clause; no requirement outside the profile apart from the R-09 wording; A-02, A-03, A-04, A-06 acceptable; A-01 acceptable after CC-C-09; A-05 needs alternatives; A-07 major.

| Finding ID | Severity | Criterion / invariant | Location and evidence | Counterexample / reproduction and impact | Smallest remedy / uncertainty | Disposition / verification |
|---|---|---|---|---|---|---|
| CC-C-01 | major | Item 2; Algorithm 1 lines 21, 47, 55 | AC-05 (d) | 2f+1 precommits of a round r' > r give a round skip (line 55) and a precommit timeout (line 47); the AC said "no timeout" | Limit (d) to r' < r | fixed r2 (AC-05 (d) r' < r; round 2 closed) |
| CC-C-02 | major | Item 2 (falsifiable) | Terms, AC-06 (a), AC-07 (a), AC-08 (a), AC-09, AC-10 (d) | Co-enabled rules (34/44, 34/36, 49/55) have no fixed order; full action lists depend on an unstated choice; AC-10 (d) "or" wrong | Fixed rule order or compare only sends | fixed r2 ("Sends" and "Rule order" terms; AC-10 (d) rewritten; round 2 closed with remainder CC-C-16) |
| CC-C-03 | major | Item 2 (possible for a correct core) | AC-14 | A state-changing prevote timeout cannot occur with 3 honest equal prevotes | Propose and precommit only | fixed r2 (round 2 closed) |
| CC-C-04 | major | Item 4 (risk acceptance reserved); oracle can fail | A-07, AC-16, R-12 | `runtime.go`: the propose timer starts in the commit call before `time.After(BlockInterval)`; almost each height can lose round 0, and "height ≥ 5 in 60 s" still passes | Round condition with a control run, or park | fixed r2 (round 0 per height, control without pause; RISK-22; round 2 closed) |
| CC-C-05 | minor | Possible setup | AC-06 (b), AC-04 (c) | 3 nil + 3 id(v) prevotes need 6 validators; lockedRound = vr with w ≠ v not reachable by `Handle` | Timeout path; lockedRound < vr | fixed r2 |
| CC-C-06 | minor | False-positive oracle | AC-15 (b) | "Timeouts fire" passes on the base core | Observe nil prevotes of nodes 2 and 3 | fixed r2 |
| CC-C-07 | minor | Item 3 / wording | R-09 | A partition from 0.5 s permits a commit inside the partition | Limit to a partition from time 0 | fixed r2 |
| CC-C-08 | minor | Contradiction | C-04 | Wrong AC reference; missing permitted paths | Correct and add paths | fixed r2 |
| CC-C-09 | minor | Item 4 reason | A-01 | C5 `Load` does not validate the Snap content; rule ValidRound ≥ LockedRound missing | Remove the claim; carried check; add the rule | fixed r2 (carried check reworded in r3, CC-C-18) |
| CC-C-10 | minor | Item 4 | A-05 | "Highest round" without alternative | Add alternative and reason | fixed r2 (reason shortened r4, CC-C-25) |
| CC-C-11 | minor | Coverage | AC-06, AC-09, AC-10, AC-12 | Invalid proposal with 2f+1 prevotes; timeout at `MaxRound`; non-proposer proposal in a skip; `MaxRound` storage; `KnownVotes` | Add cases | fixed r2 (AC-06 (e), AC-09 (h), AC-10 (e), (f), AC-12 (e)) |
| CC-C-12 | minor | False positive | AC-15 (a) | A core that never commits passes | Need a commit | fixed r2; superseded by CC-C-15 |
| CC-C-13 | minor | Trace and records | header, AC-14, risks | F-15, NFR-09 missing; duplicate cell; RISK-22 not in the register | Correct | fixed r2 (RISK-22 added to `proven/risks.md`; RAT rows at issue) |

Residual risks and unverified checks: RISK-22 proposed (added). Timing statements from code reading only.

### Round 2
Type: design (contract trace check)
Reviewer/profile and confirmed model: new `proven:reviewer` (Opus by definition), agent a27a47a051d9e7d5c
Contract revision and source identity: goal.md r2 (working tree, uncommitted)
Baseline / candidate identity: `main` 73ed226
Scope and inspected evidence: goal r2; input contract 5.4, §2; profile r7; contracts r15 C1, C2; threat model; risks.md; plan.md; ratification.md; requirements.md; readiness.md; skeleton.md; sim-faults goal; `consensus.go`, `consensus_test.go`, `node.go`, `runtime.go`, `runtime_test.go`, `sim.go`, `faults.go`
Verdict: CHANGES_REQUIRED (2 major)
Round 1 findings: CC-C-01..CC-C-11 and CC-C-13 closed; CC-C-12 closed in text only (CC-C-15). A-07 judged a permitted assumption (no profile round number; RAT-12 "Known limit for later tasks"; runtime-only remedy). "Rule order" keeps the ACs falsifiable.

| Finding ID | Severity | Criterion / invariant | Location and evidence | Counterexample / reproduction and impact | Smallest remedy / uncertainty | Disposition / verification |
|---|---|---|---|---|---|---|
| CC-C-14 | major | Possible setup; line 55 | AC-10 (d) | 2f+1 prevotes of round r' cannot be stored before a skip that fires at f+1 validators | Skip by the second validator; lock in a later call | fixed r3 (round 3 closed) |
| CC-C-15 | major | R-09, NFR-01, T-10 coverage; false positive | AC-15 (a) | With loss and partition and no retransmission, lost votes stop all nodes; rounds ≥ 1 and locks not exercised; the base core passes | No loss, delays > timeouts, non-vacuity condition | fixed r3 (round 3 closed: progress to a commit within 20 s, base core fails non-vacuity) |
| CC-C-16 | minor | Rule order | AC-08 | Co-enabled 22/49, 55/49, 36/49 | "Sends end with one Decide" | fixed r3 |
| CC-C-17 | minor | A-07 robustness | AC-16, §Delegated choices | Control failure not handled; example misses the timer of the commit call; `-count`; RISK-21 in control | As named | fixed r3 |
| CC-C-18 | minor | Item 4 (frozen C2) | A-01 | Carried check asked for a new C2 refusal reason | Examination that parks on a C2 change | fixed r3 |
| CC-C-19 | note | AC-01 (a) | `consensus.go:182` | `Proposer` wraps in uint64 for n = 7 | None; the AC detects it | noted in AC-01 (a) r3 |
| CC-C-20 | minor | Clarity | AC-13, AC-11 (c), AC-18 | Target, crash type, step, place of M | Add values | fixed r3 |

### Round 3
Type: design (contract trace check)
Reviewer/profile and confirmed model: new `proven:reviewer` (Opus by definition), agent a82af4e1256673f31
Contract revision and source identity: goal.md r3 (working tree, uncommitted)
Baseline / candidate identity: `main` 73ed226
Scope and inspected evidence: goal r3; input contract; contracts r15 C1, C2; profile r7; threat model; skeleton.md; plan.md; ratification.md RAT-12; risks.md; sim-faults goal terms; `consensus.go`, `node.go`, `sim.go`, `faults.go`, `wal/mem.go`, `runtime.go`, `runtime_test.go`, `sim/runner/runner_test.go`, `cmd/sim/main.go`
Verdict: PASS
Round 2 findings: CC-C-14..CC-C-20 closed. AC-01..AC-12 agree with Algorithm 1 lines 11–67, C1 inv. 1–14 and the "Sends" and "Rule order" terms. Items 2–4 pass; no reserved item. AC-13 (about 4.7 s to height 10) and AC-15 (a) (worst case for height 1 about 13–16 s, inside 20 s) possible by code reading. AC-16 (a) expected to fail first and lead to the delegated runtime remedy (RISK-22).

| Finding ID | Severity | Criterion / invariant | Location and evidence | Counterexample / reproduction and impact | Smallest remedy / uncertainty | Disposition / verification |
|---|---|---|---|---|---|---|
| CC-C-21 | minor | Algorithm 1 lines 22, 49, 55 | AC-01 (b), AC-05 (d) | A skip by "proposal + prevote" gives a line-22 prevote; 2f+1 precommits with a kept proposal of r' decide | Skip by votes only; mixed values, no kept proposal | fixed r4 |
| CC-C-22 | minor | C-04 vs AC-18, AC-19 | C-04 | M constant in `internal/node` not permitted by C-04 text | Permit it | fixed r4 |
| CC-C-23 | note | R-09 / AC-15 (a) | AC-15 (a) | Restarted node 2 has `New(nil)`, no lock, no guard: it is the f = 1 fault; "inside the run" term; nil precommits not in the observer | State them | fixed r4 |
| CC-C-24 | note | RISK-21 vs C-05, AC-19 | §Verification; risks.md RISK-21 | A random quick-mode seed can fail by the h+2 discard; no disposition; register response said consensus-core removes the cause | Disposition; update the register | fixed r4 (§Verification disposition; RISK-21 history entry) |
| CC-C-25 | note | A-05 reason | A-05 | "Highest round" case cannot occur with a check after each input; "same end state" not correct in general | Shorten | fixed r4 |
| CC-C-26 | note (outside the contract) | Traceability | `threat-model.md` header "draft revision 9"; profile §Security baseline "not made" vs §Architecture baseline accepted (Q-050) | Header text does not agree with the accepted status | The coordinator aligns the headers (no contract change) | open: coordinator item, recorded in `state.md` §Blockers and next action; no effect on this contract |

r4 = r3 plus the round 3 remedies only (no requirement, AC selection, constraint or assumption selection changed). Contract sha256 at issue (r4): db3a9564b15fee25a6a47d0cd7fabc81aaa9e7e5220567f4846bd03fb5ef3526.
Residual risks and unverified checks: RISK-22 (AC-16 (a) likely fails first); RISK-21 (h+2 discard stays); RISK-09 (lock changes in AC-15 only a diagnostic). All timing statements are from code reading; no run at contract stage.

## Code review

### Round 1
Type: code (integrated candidate, not the last review: the long regression steps run before the last review)
Reviewer/profile and confirmed model: new `proven:reviewer` (Opus by definition), agent a635542032b076cc0; model confirmation pending (driver)
Contract revision: goal.md r4 (sha256 db3a9564…3526); contracts.md r15 (sha256 df05a9d3…b8e9), unchanged by the candidate
Baseline / candidate identity: base 906e990a199e2fe89fab032ffc78699471143998; candidate eb4a13a23eccdde0b8b68d0f4f364ec8facc5a98 (HEAD 1451b9f differs only in `proven/`)
Scope and inspected evidence: `evidence/review-r1.diff` (2870 lines, all code changes), `evidence/review-r1-package.md`, the source of `internal/consensus/*`, `internal/runtime/runtime.go` and `runtime_test.go`, `internal/sim/safety_test.go`, `internal/sim/sim.go`, `internal/node/node.go`, `ingress_test.go`; logs C.*; explanation.md; ratification RAT-36; goal r4; C1, C2; ADR-0002, ADR-0003; T-04, T-05, T-09, T-10
Gate before the review: `proven-check task consensus-core --gate review` FAIL only on `C.seed1328081` (exit 1): the RISK-21 diagnostic of goal §Verification ("Diagnostic, not an AC"), recorded by error with `--kind check`. The coordinator started the round with this known item; all checks of the contract passed (CR1-01).
Verdict: CHANGES_REQUIRED (0 blocker, 1 major, 2 minor, 3 notes). No defect found in the core against Algorithm 1 lines 11–67, C1 inv. 1–14 or the RAT-36 runtime change. Minimality: all changed paths are in C-04 and C-06; no code without need found.

| ID | Severity | Area | Location | Finding | Remedy | Disposition |
|---|---|---|---|---|---|---|
| CR1-01 | major | Evidence record | `evidence.json` item `C.seed1328081` | The diagnostic is a failing check record; the review and done gates fail; the goal rule for a seed that fails by the h+2 discard needs `SyncDiscards` > 0 on the node that stays behind, and the log does not show it | Remove the item from the check records at the next candidate (`--drop`); record the diagnostic result and `SyncDiscards` in `state.md` | open |
| CR1-02 | minor | C-04 / RAT-36 condition | `internal/runtime/runtime.go`; ratification RAT-36 | The AC-16 (a) failure that permits the pause change is not in the evidence (no fail-before log) | Run AC-16 on the candidate core with the base `runtime.go` and keep the log | open |
| CR1-03 | minor | AC-04 test oracle (R-01 line 28; T-10) | `rules.go:93`; `prevote_test.go:49-127` | No case with 2f+1 prevotes of round vr that are not all for id(v); a mutation `count` → `countAny` passes all tests | Add an AC-04 sub-case: 2f+1 mixed prevotes in vr → no action, step propose | open |
| CR1-04 | note | AC-15 diagnostic wording | `safety_test.go:192-198, 209` | The lock count is a lower bound (only locks on committed blocks); the label "one per receiver" is wrong | Make the log wording exact | open |
| CR1-05 | note | Checks not run | — | vuln, secrets, test-linux, sim-full, fuzz 5m, compose-smoke not run on the candidate | Run the regression steps in the foreground before the last review | open (planned) |
| CR1-06 | note | Baseline identity | `evidence.json` BASE* on 32ce2ee | Baseline runs are on 32ce2ee, not 906e990 | `git diff --stat 906e990 32ce2ee -- . ':(exclude)proven'` is empty (coordinator, 2026-12-11): same code | closed |

Round 1 dispositions after round 2 (reviewer round 2, from code and evidence): CR1-01 closed (C.risk21: node 0 at height 3, SyncDiscards 58572; base also fails, pre-existing by goal §Verification; the repair caused CR2-01); CR1-02 closed (PRE log: (a) fails only by the round condition in 3 runs, (b) passes; provenance note CR2-03); CR1-03 closed (sub-cases i and j in `prevote_test.go` kill the `count` → `countAny` mutation); CR1-04 closed; CR1-05 closed (all regression steps ran on 1228ebc, exit 0); CR1-06 closed.

### Round 2 (last review)
Type: code, last review of the integrated candidate (factory mode: all long checks ran in the foreground before the review)
Reviewer/profile and confirmed model: new `proven:reviewer` (Opus by definition), agent ad5b0f4e222a97f78; model confirmation pending (driver)
Contract revision: goal.md r4 (sha256 db3a9564…3526); contracts.md r15 (sha256 df05a9d3…c8b8e9), unchanged by the candidate
Baseline / candidate identity: base 906e990a199e2fe89fab032ffc78699471143998; candidate 2a2ad219c87c2b255fb78c5d24e684d1eba0988f (evidence on 1228ebc, HEAD f2563da; both differ only in `proven/`)
Scope and inspected evidence: `evidence/review-r2.diff` (2930 lines, all code changes), `evidence/review-r2-package.md`; source of `consensus.go`, `rules.go`, `runtime.go` 105–214, `runtime_test.go`, `risk21_test.go`, `safety_test.go`; logs PRE.ac16, C.*, BASE.*, REG.*; goal r4, C1 r15, RAT-36, explanation.md, ADR-0002, ADR-0003, T-04, T-05, T-09, T-10
Gate before the review: `proven-check task consensus-core --gate review` PASS (0 fail, 0 warn)
Verdict: CHANGES_REQUIRED (0 blocker, 1 major, 1 minor, 4 notes). No defect in the core against Algorithm 1 lines 11–67 or C1 inv. 1–14; none in RAT-36. Minimality: all other code is necessary; `risk21_test.go` is not.

| ID | Severity | Area | Location | Finding | Remedy | Disposition |
|---|---|---|---|---|---|---|
| CR2-01 | major | C-04; policy §7 (added code without justification); goal §Verification 113–114 | `internal/sim/risk21_test.go` | C-04 permits new `internal/sim` tests only for AC-13 and AC-15; the goal asks to run the seed and record the result, not for a permanent test. Cost: 293 s under `-race` on macOS, 210 s for the package in test-linux, in each later run | Delete the file; record the result in `state.md`; keep `C.risk21.log` as the diagnostic record (core code unchanged) | accepted by the coordinator (the brief of the CR1-01 repair did not apply C-04); repair: remove the file |
| CR2-02 | minor | AC-19 evidence (macOS race run) | `evidence/REG.test-race.log` | All packages but `internal/archtest` show `(cached)`; the run that made the cached results is not recorded | Run `go test -race -count=1 ./...` on macOS after the repair and keep the log | accepted; repair: item `C.race-fresh` |
| CR2-03 | note | Records | `state.md`; `PRE.ac16-base-runtime.log` | State text out of date (SyncDiscards "to be recorded", "not run yet on cc9cb27"); the PRE log has no command or commit line | Update `state.md`; record the PRE provenance | accepted; `state.md` updated in session 3 |
| CR2-04 | note | AC-15 (a) RISK-09 diagnostic | `internal/sim/safety_test.go` (lockedOffRound) | The diagnostic counts only precommits for blocks that committed later; locks on blocks that never committed are not visible | Optional: count non-nil precommits from `wal.Mem` | known limit, not a pass condition; no change (the adversarial lock schedules stay with lock-properties, RISK-09) |
| CR2-05 | note | AC-17 wording | `explanation.md:5` | "Each named test exists and passes" includes §6 old names | "Each test that §1 and §4 name …" | fixed (explanation.md line 5) |
| CR2-06 | note | C-05 | `C.sim42a.log`; explanation §7 | Seed 42 digest did not change; plausible (happy path adds no timer actions) | none | closed (no action) |

Round 2 dispositions after round 3 (reviewer round 3, from code and evidence): CR2-01 closed (file gone; no other code change; the RISK-21 result stays in `state.md` with `C.risk21.log`); CR2-02 closed (C.race-fresh: 14 packages `ok`, none cached); CR2-03 closed in substance (two record notes CR3-01, CR3-02); CR2-04 accepted as a known limit (lock-properties, RISK-09); CR2-05 closed; CR2-06 closed.

### Round 3 (last review, repair of round 2)
Type: code, last review of the integrated candidate after the round 2 repair (factory mode: all long checks ran in the foreground before the review)
Reviewer/profile and confirmed model: new `proven:reviewer` (Opus by definition), agent a7d4c47b933f9f3b8; model confirmation pending (driver)
Contract revision: goal.md r4 (sha256 db3a9564…3526); contracts.md r15 (sha256 df05a9d3…c8b8e9), unchanged by the candidate
Baseline / candidate identity: base 906e990a199e2fe89fab032ffc78699471143998; candidate ddc37bd6d1d4ccce881245e767ba28312436dfc2 (code = cc9cb27; = 2a2ad21 without `internal/sim/risk21_test.go`); evidence recorded on 5a58bd3, HEAD at the review 8d3a713. Coordinator identity check before and after the review: `git diff --stat ddc37bd 5a58bd3 -- . ':(exclude)proven'` and `git diff --stat ddc37bd HEAD -- . ':(exclude)proven'` empty; `git status --short` empty.
Scope and inspected evidence: `evidence/review-r2.diff` without the `risk21_test.go` hunk; Glob of `internal/sim/`; `runtime.go` RAT-36 lines; goal r4, `state.md`, `explanation.md`, `evidence.json`; logs C.ac-verbose, C.ac16, C.sim42a/b, C.quick, C.diffstat, C.race-fresh, all nine REG.*, C.risk21, PRE.ac16
Gate before the review: `proven-check task consensus-core --gate review` PASS (0 fail, 0 warn)
Verdict: PASS (0 blocker, 0 major, 0 minor, 3 notes). Minimality: 16 changed code files, all in C-04 or C-06; no code without need; no `t.Skip`, `nolint` or `lint:ignore` in the diff.

| ID | Severity | Area | Location | Finding | Remedy | Disposition |
|---|---|---|---|---|---|---|
| CR3-01 | note | Records | `state.md` §Evidence, §Blockers | The evidence heading names cc9cb27; no paragraph for the ddc37bd runs; C.race-fresh not in the table; next action out of date | Update `state.md` | fixed (state.md, session 3 done record) |
| CR3-02 | note | PRE provenance | `state.md` §Diagnostics | The PRE log has 3 iterations, thus `-count=3`; `-race` unknown | "with `-count=3`, `-race` unknown" | fixed (state.md) |
| CR3-03 | note | AC-18 evidence map | `state.md` §Evidence | The `internal/node` buffer tests run in C.race-fresh and REG.test-linux, not in C.ac-verbose | Map AC-18 to C.race-fresh and REG.test-linux | fixed (state.md) |
