# Reviews: vote-conflicts

## Design and contract review

### Round 1 (2026-12-11, factory issue session)
Reviewer: new `proven:reviewer` (Opus), independent of the architect and the coordinator; read-only; no code run (no candidate). Inputs: contracts.md C1 r17 text, `design-note.md`, goal r1, Q-089, RISK-24, profile r10, threat model r10, plan, code at 55463b6.

Design review verdict: PASS. Safety: no counterexample for n = 4 and n = 7 (two quorums of one (R, kind) need an honest double vote; nil and a value cannot both reach a quorum). Bound proof correct, also when supporters are stored conflicting votes. RISK-24 trace confirmed against the code (Byzantine index 0; proposers of rounds 1, 2 are cores 1, 2; `settleSafety` retransmits before each timeout; decision of w in round 2). Transfer argument sound. Determinism, duplicates, Commit (C10) and the honest-only sim digest claim hold; the crash-restart claim holds. No change of C2, C3, C4 or C10; inside Q-089.

| ID | Severity | Location | Finding | Remedy | Status |
|---|---|---|---|---|---|
| VC-D-01 | minor | contracts.md status line | r17 marked accepted with references to goal r2 and `review.md` before they existed; RAT rows missing | Record the review, the goal revision and the RAT rows | fixed (r2; this file; RAT-70..RAT-80) |
| VC-D-02 | minor | design-note §7; `lockprops_net_test.go:136-147`, `lockprops_sched_test.go:224` | After r17 one core that stores both Byzantine values sets `accEquivocated`: the AC-06 setup check and the `decAfterAccEqui` non-vacuity check become easier to pass (a weaker assertion, not listed) | List it; compare first votes of different cores | fixed (design-note §7 item 5; goal C-02, AC-06, AC-13) |
| VC-D-03 | note | design-note §7 sim digests | Wrong reason cited (`node.go:431-437`); the reasons are step gating and no crash in `cmd/sim` | Fix the reason | fixed |
| VC-D-04 | note | design-note §5 transfer | Premises not stated (honest single vote, false after a restart before wal-signguard, RISK-29; quorum holder in round ≥ r) | State them | fixed |

Contract review verdict (goal r1): FAIL.

| ID | Severity | Location | Finding | Remedy | Status |
|---|---|---|---|---|---|
| VC-C-01 | major | AC-07 | Setup not possible as written (prevote w needs the proposal first); ambiguous order lets every core refuse id(w), so M7 survives | Proposal w only to cores 2, 3; id(v) first to all; id(w) after both honest prevotes w at 2, 3; assert different first votes | fixed (r2) |
| VC-C-02 | major | A-08 M5, AC-15 | "Value count counts entries" cannot be killed: storage is keyed by value | One mutant (duplicates stored and entries counted), killed by AC-04; fix AC-08 reason | fixed (r2: M5, AC-04 (b), AC-08 text) |
| VC-C-03 | minor | AC-01 | Core index, own-vote feedback and proposal presence not fixed; a proposal in (e), (f) makes another rule fire | State them | fixed (r2) |
| VC-C-04 | minor | AC-05 vs M8 | M8 can survive with some value choices | Conflicting value sorts before the first value | fixed (r2) |
| VC-C-05 | minor | R-02; AC-02, AC-04, AC-05, AC-15 | No direct profile or threat-model item cited | Add F-01, T-05, T-04, NFR-02, NFR-08 | fixed (r2) |
| VC-C-06 | minor | header, A-01..A-08 | RAT rows not written | Write them before `ready` | fixed (RAT-70..RAT-80) |
| VC-C-07 | minor | AC-06 | Setup check relies on the weaker `accEquivocated`; `KnownVotes` read time unclear | Compare first votes; give the read time | fixed (r2) |
| VC-C-08 | note | Q-089 vs A-01, A-03 | Refusal rule and larger `KnownVotes` are refinements of the "memory bound": record that they stay inside Q-089 | Say so in RAT-72, RAT-74 | fixed |

### Round 2 (2026-12-11, factory issue session)
Reviewer: a second new `proven:reviewer` (Opus), independent; read-only; hand trace against the code at 55463b6, no test run. Input: goal r2, round 1 findings, RAT-70..RAT-80, profile r10, contracts.md C1 r17, threat model r10, plan, design note.

Contract review verdict (goal r2): PASS. Traced AC-01 (a)–(g), AC-04 (b), AC-07 (decides w in round 2 with correct code; with M7, core 1 never gets the Byzantine id(w) and no honest core decides), AC-08. Mutants: M1 AC-02 (a); M2 AC-02 (a), AC-03 (a); M3 AC-02 (c), AC-03 (b), AC-01 (e); M4 AC-01 (e), (f); M5 AC-04 (a), (b); M6 AC-10 (a); M7 AC-07, AC-02 (b), AC-05, AC-06; M8 AC-05; M9 AC-03 (a); M10 AC-02 (a); M11 AC-01 (a), AC-06, AC-08. Round 1 findings closed: VC-C-01..VC-C-04, VC-C-06..VC-C-08, VC-D-02; VC-C-05 closed in part (see VC-C2-02).

| ID | Severity | Location | Finding | Remedy | Status |
|---|---|---|---|---|---|
| VC-C2-01 | minor | goal §Risks, C-05; `risks.md` | RISK-29 not in the register; `internal/sim/runner/runner_test.go:21-23` restarts two nodes (2 and 3) at n = 4: two re-signing nodes are more than f equivocators (not shown, not checked) | Add RISK-29 with the two-restart case | fixed (r3; RISK-29) |
| VC-C2-02 | minor | AC-08, AC-10, AC-13 | No profile item cited | Cite F-01/PC-02, NFR-01, NFR-05 | fixed (r3) |
| VC-C2-03 | minor | AC-07 | Wrong loop named for the A-04 limit; extra table cell; R-07 reference | Name `settle` + `wantDecisionIn` (limit round 8); remove the cell; cite R-06, NFR-02 | fixed (r3) |
| VC-C2-04 | minor | `requirements.md`, `plan.md` | No `assumed` rows for A-01..A-08; RAT-80 carried checks not in the plan | Write them before `ready` | fixed (registers updated in this session) |
| VC-C2-05 | note | goal §Approval | Contradicts the header (design review PASS) | Correct | fixed (r3) |
| VC-C2-06 | note | AC-02 (b) | "It counts for x" has no observable | Remove | fixed (r3) |
| VC-C2-07 | note | AC-01 (d), (g) | Route to round 1 not stated; "refused or stored" weaker than R-02 | Make exact | fixed (r3) |
| VC-C2-08 | note | R-07 | S-F2 is context, not the liveness source | Mark as context | fixed (r3) |

r3 = r2 plus these minor remedies only; no new requirement, AC or assumption. Status `ready` under the mandate (input contract 5.4 item 6).

## Code review

### Round 1 (2026-12-11, factory delivery session)
Reviewer: new `proven:reviewer` (Opus), independent; no author rationale given. Candidate 1991146d5fc0532fae1fa9e10fff2d3b3ebeded7 (tree 656324be…); base 55463b6; goal r3; C1 r17; evidence package `evidence/review-package/` (commit 49d1077); all 9 regression steps had exit 0 before the review (factory: long checks in the foreground).
Verdict: CHANGES_REQUIRED (0 blocker, 1 major). No defect in the product code. Minimality: small (one helper `voteFor` and a few changed lines); no dead code.

| ID | Severity | Ref | Finding | Remedy | Disposition |
|---|---|---|---|---|---|
| VC-R1-01 | major | AC-10 (b), R-05, C1 r17 inv. 6, C10 | `TestVC_AC10b_VerifyCommitOfRisk24` (`voteconflicts_test.go` ~648–676) signs each Commit entry again before `VerifyCommit`, because the lock-properties net inputs have no signatures. A Commit entry for a nil or other-block precommit would pass. The criterion "Run `VerifyCommit` on the Decide Commit" is not checked on the core output. | Sign the AC-06 run (an opt-in signer in the test net: own votes with `key(core)`, Byzantine inputs with `key(0)`), and call `VerifyCommit` on the unchanged `Decide.Commit` | accepted; to Sonnet (keeps the criterion, no contract revision) |
| VC-R1-02 | minor | AC-03 (c), A-07 | The `FuzzCoreSequence` part only logs `fuzzMost`; nothing asserts that a conflicting vote was stored | Assert `fuzzMost ≥ 2` | accepted; to Sonnet |
| VC-R1-03 | minor | AC-15, A-08 | `mutants.md` has no raw run logs; M8 and M10 are described in words, not as diffs | Keep the diff and the `go test` output of each mutant in `evidence/` | accepted; to Sonnet |
| VC-R1-04 | minor | AC-12, A-07 | The digest helper is only in git-ignored `.demo/simdigest/`; the base time 30.7 s is not in a raw log (`BASE.log` cached); BASE ran on 7b9824c (code equal to 55463b6) | Copy the helper source into `evidence/`; record an uncached base timing | accepted; to Sonnet (7b9824c = 55463b6 outside `proven/`, recorded in `state.md`) |
| VC-R1-05 | note | AC-09 (a) | The twin property compares zero signatures; signature checks of the Commit are in the unit tests only | none | recorded |
| VC-R1-06 | note | AC-06 | The setup check reads the oracle model `accFirst`, not the core storage | Read the core storage (as AC-07) | accepted; to Sonnet (stronger, small) |
| VC-R1-07 | note | AC-13 | `TestInv4_AC12b_FirstVoteCountsOnly` keeps the old name (permitted); nil precommit refusal is checked for prevotes only, AC-05 covers a refused precommit | none | recorded |

Checked and holding (reviewer): inv. 4 (a)–(f), inv. 6, `KnownVotes` order independent of map order; bound proof; refused vote leaves no state (`noteSender` after store); C-02 changes only design-note §7 items 1–5, `accEquivocated`/`decAfterAccEqui` not easier; `settleSafety` had no caller; the oracle model is not permissive (M1 fails LP tests); T-04, T-09, T-05, T-10; AC-12 digests equal.

### Round 2 (2026-12-11, factory delivery session)
Reviewer: new `proven:reviewer` (Opus), independent. Candidate 7300076506e7ebeec963543e84e63306a23541db (tree a6bccbff…); repair diff 1991146→7300076 changes three test files only (`consensus.go`, `rules.go` unchanged; reviewer confirmed by blob IDs). Full regression (9 steps) exit 0 on 6b96667 (same code) before the review. Package commit 3ea98be.
Verdict: PASS (0 blocker, 0 major). Minimality: the repair is about 60 lines in three test files; the opt-in signer is the smallest change that runs `VerifyCommit` on the real core output.

Round 1 findings: VC-R1-01 resolved (`voteconflicts_test.go:664-665` calls `VerifyCommit` on the unchanged `d.Commit`; own votes, proposals and Byzantine inputs signed; signer off by default, other tests unchanged; non-vacuity: a flipped signature bit gives false); VC-R1-02 resolved (`:453-455`); VC-R1-03 resolved (12 real mutant diffs, logs end in FAIL); VC-R1-04 resolved (helper copy byte-identical; BASE.time 28.8 s uncached; +9.1 s); VC-R1-06 resolved and stronger. VC-R1-05, VC-R1-07: notes, no action.

| ID | Severity | Ref | Finding | Disposition |
|---|---|---|---|---|
| VC-R2-01 | note | AC-10 (b) | The test signer signs own sends with `key(vote.Validator)`, not `key(core)`; a core that sends a wrong `Validator` would still get a valid signature in this test | recorded, no change: the own-vote validator index is a consensus-core behavior covered by its own tests; not in this task's scope |
| VC-R2-02 | note | — | `lockprops_net_test.go:14-15` comment says messages carry no signatures; not true with `sign` on | recorded, no change (comment only; a change would void the regression run of the last candidate) |
| VC-R2-03 | note | minimality | Count, order and signature checks in `TestVC_AC10b` repeat `VerifyCommit` | recorded; kept for exact error messages |
| VC-R2-04 | note | AC-06, AC-10 (b) | `vcRisk24` copies the AC-06 schedule; the copies can drift | recorded; the copies are identical at 7300076 |

## Contract review notes

Round 1 — checked and holding: numbers of AC-02, AC-03 (a), (b), AC-06 round 2, AC-08 counts; mutants M1, M2, M3, M4, M6, M7, M9, M10, M11 killed as written; the carried check lock-properties → vote-conflicts covered by AC-06, AC-11 and the design review; C-04/AC-12 and C-05/AC-14 consistent; no assumption touches money, personal data, legal items or a feature boundary.
