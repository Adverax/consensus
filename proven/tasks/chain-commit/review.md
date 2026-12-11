# Adversarial review: chain-commit

## Contract review (factory issue rule, input contract 5.4 item 5)

### Round 1
Type: design (contract trace check)
Reviewer/profile and confirmed model: new `proven:reviewer` (Opus by definition), agent a786641cb01de35ff; driver confirmation in the session record
Contract revision and source identity: goal.md r1 (working tree, uncommitted; no hash recorded)
Baseline / candidate identity: `main` 95379a9 (code outside `proven/` = lock-properties merge 1dbef56)
Scope and inspected evidence: goal r1; input contract 5.4, §2, §3; profile r10 (F-03, F-06, NFR-01..NFR-06, §Factory mandate, §Test strategy, §Regression steps); contracts r15 C1, C2, C3, C10; threat model T-11, T-12; skeleton.md rows 6, 7, 13; design review 1 DRV-01; plan; readiness sketch; `internal/chain`, `internal/node`, `internal/consensus/rules.go`, `internal/types`, `internal/sim/sim.go`, `cmd/sim/main.go`, `internal/runtime`, `internal/app/stub.go`, `internal/archtest`
Verdict: CHANGES_REQUIRED (2 major, 4 minor, 3 notes); no item parks
Trace: Item 1 holds (M3, `planned`; consensus-core `done`). Item 2 holds with gaps (R-02 omitted the header-domain rule; AC-09, AC-10 named no profile or threat clause). Item 3 holds (no new requirement; non-goals agree with skeleton rows 7, 13 and the plan; no commit-path step). Item 4: A-01..A-04 permitted; A-02 needs no owner (stub state hash is constant, so the C10 result is the same; skeleton row 7 gives the block validity rules to kv-app); residual for kv-app: the C10 execution against the C2 `App` port (recorded as RISK-26).

| Finding ID | Severity | Criterion / invariant | Location and evidence | Counterexample / reproduction and impact | Smallest remedy / uncertainty | Disposition / verification |
|---|---|---|---|---|---|---|
| CC-C-01 | major | AC-03 / A-03 feasible; NFR-05; RISK-23 | AC-03 (b) all flips × ≥ 1000 commits per set | Estimate: about 10 min without `-race` for n = 7 and n = 4; past the `go test` timeout with `-race`; AC-10 runs it 7 times more | Separate counts; few commits for (b); time budget | fixed r2 (A-03) |
| CC-C-02 | major | AC setup possible | AC-02 (n) "c.round above 2^31−1"; `types.Round` is `int32` (`types.go:14`) | Case cannot be built | Remove; control with `MaxRound` | fixed r2 |
| CC-C-03 | minor | R-02 vs C10 `Valid` | C10 lists "the header domain"; `types.Header` has no domain field; the decoder checks it (`block.go:164`) | "All rules" and the list do not agree | One sentence in R-02 | fixed r2 |
| CC-C-04 | minor | AC-06 setup | nil precommits in round R take the first-vote slot (C1 inv. 4) | No Decide; AC fails for a correct core | Rounds other than R | fixed r2 |
| CC-C-05 | minor | Item 2 clause per AC | AC-09, AC-10 | No profile or threat clause | Add NFR-03/04/05/09, §Regression steps; T-12 | fixed r2 |
| CC-C-06 | minor | Non-vacuous oracle | AC-03 (c) random commits almost never valid | Cannot find a too-strict `VerifyCommit` | Generator with changes of valid commits; count both results | fixed r2 |
| CC-C-07 | note | Items 4, 6 records | No RAT-45..RAT-49; no kv-app carried check | Records missing for `ready` | Write them before `ready` | fixed (ratification.md RAT-45..RAT-49; plan §Carried checks; RISK-26) |
| CC-C-08 | note | AC-07 wording | `Observer` does not see Decide (`sim.go:24-33`) | Misleads the implementer | Name the record hook | fixed r2 (then CC-C-11) |
| CC-C-09 | note | AC-08 under `-race` | runtime store on the node goroutine (`runtime.go:57,104`) | Data race if read while running | Read after stop | fixed r2 |

### Round 2
Type: design (contract trace check)
Reviewer/profile and confirmed model: new `proven:reviewer` (Opus by definition), agent a8da1a7f34a1682f7; driver confirmation in the session record
Contract revision and source identity: goal.md r2 (working tree, uncommitted; sha256 84c58e38e8799ac4e59911fe549a954eb465dca19a7982c81757db12445650e1)
Baseline / candidate identity: `main` 95379a9
Scope and inspected evidence: as round 1, plus `internal/runtime/runtime_test.go`, `internal/sim/sim.go` record hook
Verdict: CHANGES_REQUIRED (1 major, 7 minor, 3 notes); no item parks
Trace: Items 2, 3, 4 hold (each cited clause checked; n = 7 is inside NFR-06; A-02 correct and more restrictive). Round 1: CC-C-01..CC-C-06, CC-C-09 fixed; CC-C-07 coordinator records (written after this round); CC-C-08 partly fixed (CC-C-11).

| Finding ID | Severity | Criterion / invariant | Location and evidence | Counterexample / reproduction and impact | Smallest remedy / uncertainty | Disposition / verification |
|---|---|---|---|---|---|---|
| CC-C-10 | major | AC-09 (a) possible; C-04 | `cmd/sim/main.go:81-82` prints `digest=` only for one seed | A mode run prints no digest; the AC cannot be done without a C8 change | Single-seed runs k = 1..20 | fixed r3 (k = 1..20, 42) |
| CC-C-11 | minor | AC-07 oracle | record hook at `Append` sees `c.Round`, not Decide.R (`sim.go:430-436,511-514`) | "Commit.round = R" compares a value with itself | Remove from AC-07 (AC-06 covers it) | fixed r3 |
| CC-C-12 | minor | AC-02 (n) tests the range rule | signatures over the old round fail anyway | A `VerifyCommit` without a range check passes | Sign raw sign bytes with the u32 form of the negative round | fixed r3 |
| CC-C-13 | minor | C-05 vs AC-08 | `runtime_test.go:133` random keys | C-05 conflict or a duplicate helper | Permit reuse; C-05 not for AC-08 | fixed r3 |
| CC-C-14 | minor | C-02 clarity | `chain_test.go:25,70` build `Expect` without a validator set | Implementer cannot tell if the adaptation is permitted | Permit adaptation to the delegated form | fixed r3 |
| CC-C-15 | minor | AC-05 (c) | non-validator entry with only 2f others equals case (a) | V4 survives at node level | 2f+1 other valid entries | fixed r3 |
| CC-C-16 | minor | R-05 accuracy | nil prevote is not always the result (validRound ≥ 0, round skip, timeout) | Requirement false for a correct core in some states | "No prevote for that block"; nil prevote under the line 22 condition | fixed r3 |
| CC-C-17 | minor | A-03 floor | no rule if 4 commits exceed 60 s | Implementer lowers counts without permission | Floor → `blocked`, RISK-23 | fixed r3 |
| CC-C-18 | note | Risk record | RISK-23 response is reduce; chain-commit not in its IDs | Records disagree | Correct word; add IDs | fixed r3 and `proven/risks.md` |
| CC-C-19 | note | C-04 with faults | `cmd/sim` has no fault flags | Digest equality with faults not verified | Optional | accepted as note: an honest block always passes the new `Valid`; AC-07 runs the fault seeds |
| CC-C-20 | note | AC-06 | the fourth precommit after the quorum has no effect in shape (a) | Weak step | Name shape (b) | fixed r3 |

### Round 3
Type: design (contract trace check)
Reviewer/profile and confirmed model: new `proven:reviewer` (Opus by definition), agent a315e6942cb2f3b49; driver confirmation in the session record
Contract revision and source identity: goal.md r3 (working tree, uncommitted; sha256 4fe9eb7826f7fffd4eb5335b3d7e09fb81e64bb2c757f09c8a0ee21bf7fb7ef1)
Baseline / candidate identity: `main` 95379a9
Scope and inspected evidence: as round 2, plus the records `proven/ratification.md` RAT-45..RAT-49, `proven/plan.md` §Carried checks, `proven/risks.md` RISK-23, RISK-26
Verdict: PASS (0 blocker, 0 major; 3 minor, 4 notes); no item parks
Trace: Items 2, 3, 4 hold (each cited clause checked; R-05 agrees with `rules.go:98-101`; A-02 gives the same result as C10 with the stub). CC-C-10..CC-C-18, CC-C-20 fixed; CC-C-19 stays an accepted note. Records RAT-45..RAT-49, the carried check and RISK-26 agree with the goal. Reviewer estimate of AC-03 (b) under `-race`: about 35 s (not measured).

| Finding ID | Severity | Criterion / invariant | Location and evidence | Counterexample / reproduction and impact | Smallest remedy / uncertainty | Disposition / verification |
|---|---|---|---|---|---|---|
| CC-C-21 | minor | AC-07 passable | RISK-21: a node 2 heights behind stops without retransmission and sync | A test that asserts no failure fails for correct code, or seeds are selected | Permit a `liveness` end; R-04 checks on each run | fixed r4 |
| CC-C-22 | minor | §5.5 records | no `requirements.md` rows for chain-commit/A-01..A-04 | Assumptions not in the register | Add rows `assumed` | fixed (requirements.md rows; Q-091, Q-092) |
| CC-C-23 | minor | §5.6 plan records | plan "Last updated" and history not updated | Plan change not traceable | History line, last-updated line | fixed (plan.md) |
| CC-C-24 | note | Risk and goal agree | RISK-23 response and decide-by stale | Two overrun procedures | Add the A-03 rule; decide-by chain-commit delivery | fixed (risks.md) |
| CC-C-25 | minor | R-01 clarity | R-01 had no round range; AC-02 (n) depends on it | `uint32(c.round)` without a check | State the C3 range in R-01 | fixed r4 |
| CC-C-26 | note | Clarity | PC lists differ; history order r1, r3, r2 | Small inconsistency | Same lists; order | fixed r4 |
| CC-C-27 | note | Item 2 "approved" T- items | `threat-model.md:3` "Status: draft revision 9" | Source status unclear | Confirm the approval record | fixed r4 by reference: the profile §Architecture baseline lists `threat-model.md` in the accepted baseline (owner Q-050..Q-053); the stale header status existed before this task |

Result: r4 = r3 plus the round 3 minor remedies only (sha256 60d145607214a019b10b48954ef4c5241a98c743822a35abd9bba7936b67628a before the status record of `state.md`). Contract `ready` under the mandate (input contract 5.4 item 6).

## Code review

### Round 1
Type: last review of the integrated candidate (delivery policy section 7)
Reviewer/profile and confirmed model: new `proven:reviewer` (Opus by definition), agent ac1c1759cd085c186; model confirmation pending (driver)
Contract revision: goal.md r4 (approval mandate r10, issue rule)
Baseline / candidate identity: base 11deb06ed4b1dee900eee055b5a7e9e7dcb0b4ab → candidate a4fd09bbcdfea4c38339df74d4653d3ed0aecc2f (tree 419e0ce4fb33df812068d6efd2394bc48678b18d). The coordinator examined the identity before and after the review: `git diff --stat a4fd09b HEAD -- . ':(exclude)proven'` is empty.
Handoff: `review-package.md`; `evidence/review-r1-diff.patch` (sha256 02c7f9b25bd0405eec09e17dafde16de0a0f1c07393e2203f042376c7211d070); `evidence.json` and logs; `evidence/mutants/`. Gate `proven-check task chain-commit --gate review` exit 0 before the review. Factory mode: all long checks (full regression run) ran in the foreground before the review, all exit 0.
Scope: goal r4; contracts C1, C10; threat model T-11, T-12; ADR-0002, ADR-0003; `chain.go`, `node.go`, all seven new or changed test files and their helpers; `types` sign bytes and block codec; `sim` record hook; all evidence logs, the 21 digest pairs and the mutant diffs.
Verdict: PASS (0 blocker, 0 major, 2 minor, 5 notes). Minimality: the production change is one function of about 20 lines, one `Expect` field, one call in `CheckBlock` and one line in `node.go`; no new dependency; no dead production code.

| Finding ID | Severity | Criterion / invariant | Location and evidence | Counterexample / reproduction and impact | Smallest remedy / uncertainty | Disposition / verification |
|---|---|---|---|---|---|---|
| CC-R1-01 | minor | AC-03 (b), A-03 count rule, RISK-23 | `internal/chain/verifycommit_test.go:453-457` (`ac03bCount = 6`); the 8- and 16-commit times are not recorded; the comment says about 90 s for 16, `state.md` said about 100 s | 8 commits (claimed 54 s) can fit the 60 s budget, so 6 can be lower than necessary; linear scale of the logged 37 s for 6 gives about 99 s for 16, so a reduction from 16 is necessary | Record the times, or set 8, or record the margin reason. Uncertainty: A-03 does not require the largest count that fits | accepted as a recorded residual (coordinator): A-03 permits a lower count when 16 exceeds the budget (the logged C.ac-tests time confirms it); 6 is in the range 4..16; each commit still gets each single-bit flip. The 8- and 16-commit times stay unrecorded claims; `state.md` now says so. No code change |
| CC-R1-02 | minor | R-01 round range; AC-02 (n) oracle text | `verifycommit_test.go:327-344` comment names a round-0 control that the test does not have; `chain.go:22` `c.Round < 0` is also enforced by `Vote.SignBytes` (`types/sign.go:21`); `c.Round > MaxRound` cannot be true for `int32` | Remove `c.Round < 0 ||`: all tests still pass and the result stays false (read, not run) | Correct the comment or add the control. Uncertainty: low | open, accepted as a recorded residual (coordinator): the behavior is correct (two layers refuse a negative round); only the test comment and name claim more isolation than the test has. No change to this candidate; the next task that edits `internal/chain` tests can correct the comment |
| CC-R1-03 | note | minimality | `chain.go:81-83` LastCommit height and hash checks from the base repeat `VerifyCommit` | Mutants V1, V2 are not visible through the `Valid` tests (AC-02, AC-03 kill them) | Optional removal | no change (base code; C-02 keeps earlier behavior) |
| CC-R1-04 | note | minimality (test code) | `checkChainR04` (sim) and `checkStoredChain` (runtime) are almost the same | Go cannot share test helpers across packages without an export | none | no change (delegated test layout) |
| CC-R1-05 | note | evidence freshness | BASE and REG.test-race show `(cached)` packages | Go cache is keyed on content; C.race used `-count=1` | Use `-count=1` for future baselines | no change |
| CC-R1-06 | note | C10 "f from n" | `VerifyCommit` quorum 2f+1 with f = (n−1)/3 is safe only for n = 3f+1; `runtime/config.go:71` refuses other n | A consumer with n ≠ 3f+1 gets weaker certificates | none for this task | no change; carried as a fact for block-sync and invariants (they use the same validator set check) |
| CC-R1-07 | note | resource use (T-12) | the index loop stops at the first bad index, so at most n+1 entries before signature work and at most n signature checks | — | none | no change |
