# Adversarial review: lock-properties

## Contract review (factory issue rule, input contract 5.4 item 5)

### Round 1
Type: design (contract trace check)
Reviewer/profile and confirmed model: new `proven:reviewer` (Opus by definition), agent aaea235d00c5a5e2b; driver confirmation in the session record
Contract revision and source identity: goal.md r1 (working tree, uncommitted; sha256 1a669554fad842f466f75863730a39add528a04cd6ca658c33aaab316899656c)
Baseline / candidate identity: `main` 0b497e1 (code outside `proven/` = consensus-core candidate ddc37bd)
Scope and inspected evidence: goal r1; input contract 5.4, §2; profile r9 (§Factory mandate, §Test strategy, F-02, S-F1, S-F5, NFR-02); contracts r15 C1; threat model T-04, T-05, T-10; consensus-core goal r4 non-goals; readiness sketch; `internal/consensus/rules.go`, `consensus.go`; `internal/sim/sim.go`, `faults.go`; `internal/wal/mem.go`; `internal/node/node.go`; `Makefile` (fuzz discovery). Read-only tools; no tests run; counterexamples are code traces.
Verdict: CHANGES_REQUIRED (3 major, 5 minor, 2 notes); no item parks
Trace: Item 2: R-01..R-06 trace to F-02, S-F1, S-F5, NFR-01, NFR-08, PC-14, T-10 and the profile test strategy; AC-06 and AC-07 cited RISK-09 and Q-065 only (LP-C-10). Item 3: no product requirement added; R-07 is a verification method; the core-level S-F5 progress is a different level from the sim S-F5 of byzantine-nodes. Item 4: A-01..A-07 have alternatives and reasons; none changes a feature boundary, money, personal data, a legal obligation or a reserved item; A-02 and A-03 select the more restrictive choice; the lock lemma of A-03 is sound for n = 3f+1; M1–M6 are each killable (M1 LP-4, AC-04 (b); M2 LP-4; M3 LP-4; M4 LP-5; M5 LP-6, AC-04 (e); M6 LP-7).

| Finding ID | Severity | Criterion / invariant | Location and evidence | Counterexample / reproduction and impact | Smallest remedy / uncertainty | Disposition / verification |
|---|---|---|---|---|---|---|
| LP-C-01 | major | AC possible for a correct core | LP-3; AC-01..AC-03 | `startHeight` (consensus.go:308) clears the lock without a precommit; LP-3 fails while LP-7 requires the reset | LP-3 not in a `StartHeight` call | fixed r2 |
| LP-C-02 | major | Sound oracle | Terms "Model count", "Holds a proposal" | The model counted inputs that the core drops (other height, after Decide, second proposal); an h+1 Byzantine prevote nil, then prevote v, gives a model count that a correct core does not have; LP-5 fails; a wrong A-07 "repair" can follow | Count only accepted inputs (C1 inv. 3, 4, 10) | fixed r2 ("Accepted input" term; AC-03 (a) adds h+1 messages) |
| LP-C-03 | major | Setup reachable under C-04 | AC-05; C-04 | `Observation` gives frame hashes only; the observer callback cannot reach `s.wals`; `DropBelow` at each commit (node.go:435) | Permit one unexported test hook in `sim.go` without digest or C8 change, listed in AC-08 | fixed r2 (C-04 hook; AC-05; AC-08 third diff) |
| LP-C-04 | minor | Clear, non-vacuous oracle | A-04 limit; AC-04 (f) | "Round at which all held messages arrived" names no core; in (f) a 2–2 group cannot reach round 2 by timeouts, so the hidden lock may not occur | Highest round R_h; at the heal a core above the lock round | fixed r2 |
| LP-C-05 | minor | Mutant definition | A-05 M2, M5 | M2 has two readings; the M5 reason omits LP-6 | Write the M2 expression; correct the reason | fixed r2 |
| LP-C-06 | minor | C-04, A-07 verification | AC-08 | Digest must equal base although an A-07 repair can change it; diffs miss `internal/sim`, `wal`, `chain`, `app` non-test files | Add paths; recorded digest change after a repair | fixed r2 |
| LP-C-07 | minor | Input contract §2 (risks first) | Risks (RISK-23) | No RISK-23 row in `proven/risks.md` | Add the row before `ready` | fixed (RISK-23 added to the register) |
| LP-C-08 | minor | Consistency | A-07 vs C-02 | A-07 cited R-01..R-07, C-02 R-01..R-12 | Use R-01..R-12 | fixed r2 |
| LP-C-09 | note | Clarity | "Schedule" term; AC-03; LP-6 | 4 honest cores in AC-04 (f); AC-03 "(c)" without (a), (b); LP-6 without id(block) | Correct the text | fixed r2 |
| LP-C-10 | note | Item 2 form; oracle strength | AC-06, AC-07; A-03 | Clauses not S/F/NFR/PC/T; the lemma checked only after the decision | Cite F-02 and profile §Budget and schedule; check the lemma at the end over all sends | fixed r2 |

Residual risks and unverified checks: RISK-09 (until delivery), RISK-21 (AC-05 permits a `liveness` end), RISK-23. Proposed delivery checks: a fixed AC-03 test with an h+1 Byzantine equivocation before `StartHeight` (must pass on the unchanged core); one AC-05 seed with the `Snap` count through the hook, run two times with the same digest.

### Round 2
Type: design (contract trace check)
Reviewer/profile and confirmed model: new `proven:reviewer` (Opus by definition), agent a637760eacaaa5cf7; driver confirmation in the session record
Contract revision and source identity: goal.md r2 (working tree; sha256 701fde1c7608f8ef42400457edfb011ceb4259563684e5cbe3f99678c05d8e90)
Baseline / candidate identity: `main` 0b497e1
Scope and inspected evidence: goal r2; round 1 findings; profile r9; C1; `consensus.go`, `rules.go`, `sim.go`, `wal/mem.go`, `node.go` (Persist and commit paths), `Makefile`, `risks.md`. Read-only; code traces, no runs.
Verdict: CHANGES_REQUIRED (2 major, 2 minor, 2 notes); no item parks
Round 1 closure: LP-C-01..LP-C-10 closed (LP-C-03 hook feasible: `node.WAL` is an interface of two methods, `sim.go` can wrap `s.wals[i]` as it wraps `recStore`; event order and digest do not change).
Trace: Item 2 holds for each R and AC. Item 3: no product requirement added; R-05 needs the NFR-02 delivery model (LP-C-12). Item 4: A-01..A-07 acceptable; lock lemma sound; M1–M6 killable.

| Finding ID | Severity | Criterion / invariant | Location and evidence | Counterexample / reproduction and impact | Smallest remedy / uncertainty | Disposition / verification |
|---|---|---|---|---|---|---|
| LP-C-11 | major | AC possible for a correct core | LP-6; AC-01..AC-03 | Validator 1 has validRound 0 at h = 1, decides; `StartHeight(2)` resets it and, as proposer(2, 0), proposes with ValidRound −1; LP-6 compared with "validRound before the call" and fails | In a `StartHeight` call compare with −1 | fixed r3 |
| LP-C-12 | major | R-05, AC-04 (a) possible; NFR-02 | R-05, AC-04 (a), (e), A-04 | Byzantine prevote w only to Y and Z (they lock w); X precommits nil; after the Byzantine validator is silent, X never gets 2f+1 prevotes w in round 0 (no relay), and Y, Z prevote nil for X's value: no decision ever. Algorithm 1 assumes gossip; NFR-02 gives delivery to F-22 | At "all messages arrive", relay each vote that an honest core holds to each honest core (F-22 `KnownVotes` model) | fixed r3 (term "All messages arrive"; R-05; A-02) |
| LP-C-13 | minor | Sound oracle (LP-C-02 residual) | "Accepted input" | `acceptProposal` also rejects vr outside −1..R−1, hash ≠ value, block height ≠ H, round outside 0..`MaxRound`; `acceptVote` rejects a bad kind and validator ≥ n; a dropped first proposal with vr = R, then a second accepted proposal, makes LP-4 fail on a correct core | List all input checks | fixed r3 |
| LP-C-14 | minor | C-04 verification | AC-08 | Diffs miss `internal/archtest`, `e2e/`, `Dockerfile`, `docker-compose.yml` and new directories (`internal/byzantine`) | Whole-tree diff and new files | fixed r3 |
| LP-C-15 | note | Clarity | "Lock in effect at a send" | "A lock change always comes with a precommit" is false in a `StartHeight` call | Except `StartHeight` | fixed r3 |
| LP-C-16 | note | Setup clarity | AC-04 (f) | If only A's messages are held and validator 3 prevotes v, B locks too; A must not be proposer(1, 0) | Hold the proposal from one core; A ≠ proposer(1, 0) | fixed r3 |

Residual risks and unverified checks: RISK-09, RISK-21, RISK-23 open. Proposed delivery checks: a fixed AC-03 schedule to height 2 with an honest proposer(2, 0) that had a valid value at height 1 (LP-6 passes on the unchanged core); the LP-C-12 trace with the relay model (decision within R_h + 2n).

### Round 3
Type: design (contract trace check)
Reviewer/profile and confirmed model: new `proven:reviewer` (Opus by definition), agent a14cb6eb297f05750; driver confirmation in the session record
Contract revision and source identity: goal.md r3 (working tree; sha256 5392009369db41bdffebffa14326faeb09f023b7495141a77ed77be5f9c00829)
Baseline / candidate identity: `main` 0b497e1
Scope and inspected evidence: goal r3; rounds 1–2; contracts C1, C2 (retransmission, line 95); profile r9 (F-02, F-22, NFR-02, S-F1, S-F5); `consensus.go`, `rules.go`, `sim.go`, `wal/mem.go`, `node.go`. Read-only; code traces, no runs.
Verdict: CHANGES_REQUIRED (1 major, 2 minor, 2 notes); no item parks
Round 2 closure: LP-C-11..LP-C-16 closed (LP-C-12 closed for its counterexample; residual LP-C-17).
Trace: Items 2 and 3 hold; item 4 holds with the LP-C-18 gap. Reachability: (b), (c), (d), (f) reachable; under M1 (b) gives a fork; progress in (e), (f) is enough with the relay (line 28 needs only the relayed prevotes of round vr).

| Finding ID | Severity | Criterion / invariant | Location and evidence | Counterexample / reproduction and impact | Smallest remedy / uncertainty | Disposition / verification |
|---|---|---|---|---|---|---|
| LP-C-17 | major | AC possible for a correct core; R-05 | AC-04 (a); R-05; contracts.md:95 | Byzantine proposer 0 sends v to X, w to Y and Z, prevote and precommit w to Y and Z: Y and Z decide w in round 0; X holds only proposal v, cannot decide (no proposal relay, block sync non-goal) | No honest decision in a Byzantine-proposer round before the silence, or change the expected result | fixed r4 (AC-04 (a) only nil Byzantine precommits; R-05 condition) |
| LP-C-18 | minor | Item 4 alternatives; model accuracy | A-02; "All messages arrive" | The relay of all accepted votes is wider than F-22 (`KnownVotes` only rounds ≤ the sender's round); no alternatives | Exact F-22 form or reason; add alternatives | fixed r4 (exact C2 form; three alternatives) |
| LP-C-19 | minor | Clarity | AC-08 row | 6 cells in a 5-column table | Move the duration sentence | fixed r4 |
| LP-C-20 | note | C-04 check precision | AC-08 `git status` | Coordinator files in `proven/` appear | Limit to outside `proven/`; check the note path alone | fixed r4 |
| LP-C-21 | note | Setup clarity | AC-04 (e); A-04 | (e) does not say that the Byzantine validator is silent; the limit names only (a), (f) | Add silence and the limit | fixed r4 |

Residual risks and unverified checks: RISK-09, RISK-21, RISK-23 open. Delivery checks: keep the LP-C-17 schedule out of AC-04 (a); a fixed AC-03 schedule to height 2 with an honest proposer(2, 0).

### Round 4
Type: design (contract trace check)
Reviewer/profile and confirmed model: new `proven:reviewer` (Opus by definition), agent a4ae8ddc3f3ab6ab7; driver confirmation in the session record
Contract revision and source identity: goal.md r4 (working tree; sha256 e4386880765d98fa1ef5d0a17df5c928910e12769450f5d749f8959c44b8f11f)
Baseline / candidate identity: `main` 0b497e1
Scope and inspected evidence: goal r4; rounds 1–3; `consensus.go`, `rules.go`; contracts.md lines 32, 39, 95; profile F-02, F-22, NFR-02, S-F1, S-F5; threat model T-05; `risks.md`. Read-only; code traces, no runs.
Verdict: CHANGES_REQUIRED (1 major, 0 minor, 3 notes)
Round 3 closure: LP-C-17 closed for its counterexample (new defect LP-C-22); LP-C-18, LP-C-19, LP-C-20 closed; LP-C-21 partly open (A-04 named only (a) and (f)).
Trace: Items 2 and 3 hold; item 4 holds for A-01..A-07, except that the A-02 reason claimed progress with the C2 form also for equivocating prevotes (LP-C-22). (b)–(f) possible; (e), (f) progress within R_h + 2n; no schedule needs a relay of another validator's proposal.

| Finding ID | Severity | Criterion / invariant | Location and evidence | Counterexample / reproduction and impact | Smallest remedy / uncertainty | Disposition / verification |
|---|---|---|---|---|---|---|
| LP-C-22 | major | AC possible for a correct core; R-05 | AC-04 (a); R-05; A-02; `consensus.go:351-354`; C1 inv. 4 | Byzantine prevote id(v) to X and id(w) to Y, Z: Y and Z lock w; X keeps id(v) and drops the relayed id(w); X never holds 2f+1 prevotes id(w) of round 0; Y, Z prevote nil for other values; no round gets a quorum | In (a), the Byzantine prevote id(w) only to Y and Z, none to X; exclude such kept conflicting votes from the progress checks | fixed r5 (AC-04 (a); A-02) |
| LP-C-23 | note (risk, owner) | NFR-02; C1 inv. 4 (frozen) | `risks.md` | Product-level form of LP-C-22: one equivocating prevote can stop a height for all time with F-22; only the owner can change C1 | Risk row and owner question; does not block this contract after LP-C-22 | done: RISK-24, OQ-44 (owner); not in the scope of this task |
| LP-C-21 | note | Consistency | A-04 | The limit named only (a) and (f) | "(a), (e) and (f)" | fixed r5 |
| LP-C-24 | note | Setup clarity | AC-04 (e) | A Byzantine proposer(h, r) must send the round-r proposal, against "silent from round r" | proposer(h, r) honest | fixed r5 |

Residual risks and unverified checks: RISK-09, RISK-21, RISK-23, RISK-24 open. Delivery check: the LP-C-22 schedule as a fixed AC-03 safety schedule (Agreement holds; no progress required).

### Round 5
Type: design (contract trace check)
Reviewer/profile and confirmed model: new `proven:reviewer` (Opus by definition), agent a0248f9bca3086da7; driver confirmation in the session record
Contract revision and source identity: goal.md r5 (working tree; sha256 a01ec900bf5d8246fef6971e536f5fe4e5df0dfb4bbd1052d7b1deb7de9804da)
Baseline / candidate identity: `main` 0b497e1
Scope and inspected evidence: goal r5; rounds 1–4; `risks.md` (RISK-24), `owner-queue.md` (OQ-44); `consensus.go`, `rules.go`. Read-only; code traces, no runs.
Verdict: PASS (0 blocker, 0 major, 1 minor, 1 note)
Round 4 closure: LP-C-21, LP-C-22, LP-C-24 closed; LP-C-23 recorded (RISK-24, OQ-44).
Trace: Items 2, 3 and 4 hold. AC-04 (a) traced for each proposer rotation: worst case X = B+1, decision in round 2, within R_h + 2n = 8. No AC depends on RISK-24. RISK-24 is not a blocking risk for this task (its decide-by point is a later contract; input contract §3).

| Finding ID | Severity | Criterion / invariant | Location and evidence | Counterexample / reproduction and impact | Smallest remedy / uncertainty | Disposition / verification |
|---|---|---|---|---|---|---|
| LP-C-25 | minor | Consistency R-05 / A-02 | R-05; A-02 alternatives column | The RISK-24 exclusion was only in the alternatives column; a second S-F1 schedule with a kept conflicting prevote would make R-05 require impossible progress; "conflicts with a quorum" names no (h, r, kind) | Put the exclusion in R-05 and in the A-02 assumption text, per (h, r, kind) | fixed r6 |
| LP-C-26 | note | Register accuracy | `risks.md` RISK-24; OQ-44 | Alternative (2) changes the relay of the retransmission task (M4), so a decide-by at M5/M6 is late | Decide-by before the retransmission contract (M4) | done (RISK-24 decide-by and OQ-44 "Blocks" changed) |

Residual risks and unverified checks: RISK-09, RISK-21, RISK-23, RISK-24 (owner, OQ-44). Delivery checks: the LP-C-22 schedule as a fixed AC-03 safety test (no progress required); AC-04 (a) with X = proposer(h, 1) decides in round 2.

Contract status: r6 = r5 plus the LP-C-25 remedy only (no requirement, AC selection, constraint or assumption selection changed); `ready` under the issue rule (input contract 5.4 item 6).

## Code review (delivery)

### Round 1
Reviewer: new `proven:reviewer` (Opus by definition; model confirmation pending (driver)). Candidate a77bc6c0c18edbe4781e38c9ed765b3ff70f5dfc (tree 14e6b730f438e64672b12e6556391d791d13e9b1), base 8db0add. Inputs: goal r7, contracts r15 C1/C2, threat model T-04/T-05/T-10, ADR-0002/0003, consensus-core goal r4, `evidence/review-package/`, `evidence.json` and logs, `evidence/mutants/`, `explanation.md`. Verdict: CHANGES_REQUIRED (0 blocker, 1 major, 4 minor, 3 notes).

| ID | Severity | Requirement | Location | Finding | Remedy | Disposition |
|---|---|---|---|---|---|---|
| LP-R1-01 | major | R-06, AC-05 | `internal/sim/lockprops_sim_test.go:17-27, 39-51` | 60 runs give 4 commits in total and all end `liveness`; runs stall in the first 2–2 window, so the later partitions and GST probably never occur; the Agreement check covers about one height; the non-vacuity count is trivially true | Change the delegated fault parameters (for example the 1–3 partition first, or the first 2–2 after height 1); log the last virtual time and the number of runs that reach each partition start and GST; assert that one or more runs reach GST | open → repair round 1 |
| LP-R1-02 | minor | AC-06 | `evidence/mutants/*.log` | Mutant logs show line numbers of a different `lockprops_sim_test.go` version than the candidate; no identity recorded | Run M1–M6 and the unmutated run again on the new candidate, with the identity in the logs | open → repair round 1 |
| LP-R1-03 | minor | C-03 | `lockprops_sched_test.go:44,48`; `lockprops_seq_test.go:275` | Printed repeat commands put the custom flag before the package path; probably do not repeat the seed | Print `go test ./internal/consensus -run … -lp.sched=N`; run the printed commands as evidence | open → repair round 1 |
| LP-R1-04 | minor | R-03, A-02 | `lockprops_sched_test.go:87-101` | The adversary fires only scheduled timeouts; A-02 permits a `TimeoutIn` of the current height, round and step at any step | Coordinator decision: follow the A-02 text; add an unscheduled current-step timeout as an adversary choice | open → repair round 1 |
| LP-R1-05 | minor | AC-07 | `explanation.md:8`; `lockprops_oracle_test.go:10, 39` | Note says three tests use the oracle (AC-04 also does); comment cites goal r6; a self-contradicting comment | Correct the texts | open → repair round 1 |
| LP-R1-06 | note | AC-03, T-05 | `lockprops_net_test.go:261-266` | The equivocation count also counts Byzantine messages that no honest core accepted | Coordinator decision: add a stricter logged count (decision after two honest cores accepted different Byzantine messages of one (h, r, kind)) and require ≥ 1 | open → repair round 1 |
| LP-R1-07 | note | goal r7 | `goal.md` change history | Reviewer checked r6 (e) independently: not possible; r7 keeps the meaning; not material | none | closed (agrees with RAT-44) |
| LP-R1-08 | note | LP oracle | `lockprops_oracle_test.go:132,141` | `accept` does not check round ≤ `MaxRound`; not reachable (`MaxRound` = 2³¹−1) | none | closed (not reachable) |

Contract review delivery checks (round 4 and 5 residuals) added to repair round 1: the LP-C-22 schedule as a fixed AC-03 safety test (no progress required); AC-04 (a) with X = proposer(h, 1) decides in round 2.

### Round 1 closure (from round 2)
LP-R1-01..LP-R1-06 closed by the round 2 reviewer (repairs in 7b7689b, mutant evidence on 7b7689b); the LP-C-22 safety schedule (`TestLP_AC03c_ConflictingByzantinePrevoteSafety`) and the AC-04 (a) X = proposer(1, 1) check are done.

### Round 2
Reviewer: new `proven:reviewer` (Opus by definition; model confirmation pending (driver)). Candidate 9e602becf4a69f97847f258178d47310a7a24b84 (tree f1abb2c44fa45b021046dd02d9d73c62e38648d6; code = 7b7689b). Inputs: as round 1, plus `evidence/review-package-r2/`. Verdict: CHANGES_REQUIRED (0 blocker, 1 major, 1 minor, 3 notes).

| ID | Severity | Requirement | Location | Finding | Remedy | Disposition |
|---|---|---|---|---|---|---|
| LP-R2-01 | major | C-03 | `internal/sim/lockprops_sim_test.go:149`; `internal/sim/faults_test.go:228` | An AC-05 Agreement failure (`agree`) does not print the seed or a repeat command | Print the seed with each failure (subtest per seed) and add a repeat flag for one seed | open → repair round 2 |
| LP-R2-02 | note | A-02 text, AC-07 | `lockprops_sched_test.go:12-17, 57-63`; `explanation.md:47` | The unscheduled timeout has a random kind, not the current step; legal input (line 65 has no step guard), but the texts say "current step" | Correct the comment, the file header and the note | open → repair round 2 |
| LP-R2-03 | minor | NFR-08 (AC-02 (b) met) | `REG.fuzz.log`; Makefile (outside C-04) | `FuzzCoreSequence` makes progress in about 9 s of 30 s; the Go engine minimizes new inputs (default cap 60 s) | Do not change the Makefile in this task; record the limit in the note and the risk register; later change of `make fuzz` | accepted as a limit: RISK-25 (new), note §limits |
| LP-R2-04 | note | §4 regression | `REG.test-race.log` | `(cached)` results; C.race (`-count=1`) is the uncached full run on the same code; grouped `--step` runs are permitted | none | closed |
| LP-R2-05 | note | clarity | `TestLP_AC03c_…` | The name suggests an AC-03 clause (c); it is the LP-C-22 delivery check | Keep; the note explains it | closed (no change) |

### Round 2 closure (from round 3)
LP-R2-01 closed (per-seed subtests with the seed and a repeat command in each failure; `-lp.simseed=N`; set-level assertions active in the full run; C.repeat-ac05). LP-R2-02 closed (texts say "of any kind (step)"). LP-R2-03 accepted as a limit (note §7, RISK-25). Mutant evidence on 7b7689b stays valid: the code change after it is the AC-05 output form and comments only (`evidence/review-package-r3/diff-code-since-mutants.patch`, C.mutant-diff).

### Round 3
Reviewer: new `proven:reviewer` (Opus by definition; model confirmation pending (driver)). Candidate 6ca52074bffdf8a397763c8e38a262831d2d8d90 (tree d8d0735a472ee04ac97387ddf3b8f25795ad9689). Scope: the round 2 repairs and related areas, the mutant evidence validity, all C.* and REG.* logs on the candidate code (recorded on 57622ea, code equal to 6ca5207). Verdict: PASS (0 blocker, 0 major, 0 minor, 2 notes). Minimality: good; the only duplicate is `lpAgreeErrors` (about 20 lines, a copy of `agree` that returns the errors so that the test can print the repeat command; justified).

| ID | Severity | Requirement | Location | Finding | Remedy | Disposition |
|---|---|---|---|---|---|---|
| LP-R3-01 | note | AC-07 / A-02 text | `lockprops_sched_test.go:59-60`; `explanation.md:47` | "line 65 has no step guard" is true for the precommit timeout only; the propose and prevote timeouts (lines 57, 61) have step guards, and the core ignores them at a different step ("fires it … or ignores it" covers it) | Optional text addition | recorded, not changed (text only; a change would make a new candidate) |
| LP-R3-02 | note | evidence freshness | `REG.test-race.log:12` | `(cached)` package; C.race (`-count=1`) ran it on the same code | none | closed |

Residual risks: RISK-21 (44 of 60 AC-05 runs end `liveness`, permitted), RISK-24 (owner, OQ-44), RISK-25 (`make fuzz` minimization).
