# Review: design-doc

## Contract review (input contract section 5.4, item 5)

### Round 1 — contract r1 (2026-12-13; commit 72b88a0)
Reviewer: new `proven:reviewer` (Opus), independent; trace check of `goal.md` r1 against profile r11 (glossary, F-17, S-01, NFRs, PCs, mandate), answers Q-007, Q-019, Q-088, Q-138, the plan row, the redacted TZ §2, §8, §9.3, the readme contract, `docs/readme_test.go`, contracts C1 inv. 9 and C4, threat model T-01, T-12, the risk register, the lock-properties explanation note and the code (`internal/node`, `internal/consensus`, `internal/chain`, `internal/runtime`, `cmd/consensusctl`, `internal/sim/scenario.go`). Limit: read tools only; no Git.
Verdict: CHANGES_REQUIRED (0 blocker, 3 major, 6 minor, 2 notes).

| ID | Severity | Location | Finding | Disposition |
|---|---|---|---|---|
| DD-C-01 | major | R-02 (d) | The required lock statement ("an honest validator precommits a value and the next round decides a different one" is prevented) is false: a lock moves when no value was decided (`TestLP_AC04d_LockMoves`); the real guarantee is the lock lemma (`proven/tasks/lock-properties/explanation.md`). | fixed r2: R-02 (d) states the lock lemma, the lock move and the liveness role of validValue/validRound; it bans the false statement. |
| DD-C-02 | major | A-03; R-02 (b), (g) | The closed CFT list lacks the majority-intersection item that R-02 (b) needs, and the durable term and vote of Raft (so the crash-recovery comparison would mislead); leader and follower items loose. | fixed r2: A-03 items (3), (4), (5), (7); R-02 (g) states the BFT change as "signed, provable, counts against f; intent before the signature". |
| DD-C-03 | major | matching rules; AC-02 (b), (f); D9, D30 | `f+1` is found inside `2f+1`; `Evidence` is found inside `consensusctl evidence verify` (case-insensitive substring), so D9 and D30 cannot fail. | fixed r2: formula strings are tokens; `Evidence` case-sensitive whole word; mutant D34. |
| DD-C-04 | minor | A-08 | The reading of the stale mandate line is correct (Q-138 governs; no park), but an assumption about a reserved item breaks 5.4 item 4 by its form. | fixed r2: recorded as a profile contradiction that Q-138 resolves (§Baseline; register design-doc/X-01); A-09 (old A-08) withdrawn; text repair in OQ-84. |
| DD-C-05 | minor | A-09, AC-10 | Approval flow: the answer is recorded in `/proven:elicit factory` (5.3); the approval must bind to the document blob; AC-08 again at the merge if stale or `main` moved; separate rows for the README-link and the mandate-line questions. | fixed r2: A-08 (new numbering) and AC-10 (a)–(c); A-07 separate decision row; OQ-84. |
| DD-C-06 | minor | risks; assumptions | RISK-43, RISK-44 and RAT-193..RAT-201 only in `goal.md`; RISK-05 row stale. | fixed r2: `proven/risks.md` RISK-43, RISK-44, RISK-05 row reconciled; `proven/ratification.md` RAT-193..RAT-200; requirements register rows; answers log Q-139. |
| DD-C-07 | minor | R-02 (d) | Timeout = base + r × delta, delta can be 0 in a genesis (C1 inv. 9); increase only with the default. | fixed r2: R-02 (d) wording. |
| DD-C-08 | minor | R-02 (h) | S-F5 and S-F6 are partition and crash schedules, not Byzantine nodes. | fixed r2: R-02 (h) wording. |
| DD-C-09 | minor | R-02 (e), (f) | Block sync: a peer can still hold back blocks; Evidence: detection window h and h+1, in memory only, verify needs the genesis. | fixed r2: R-02 (e), (f) qualifiers; ADR-0006, RISK-32 in the header. |
| DD-C-10 | note | matching rules; AC-03 (b) | A file path or a placeholder `internal/…` fails the directory rule. | fixed r2: code paths can name existing non-test `.go` files; placeholders banned; mutants D32, D33. |
| DD-C-11 | note | AC-05 (f) | `ms` without a boundary; it also bans timeout values. | fixed r2: unit followed by a non-letter; the timeout ban is stated as intended. |

### Round 2 — contract r2 (2026-12-13; commit b8b10cb)
Reviewer: new `proven:reviewer` (Opus), independent; check of the round 1 dispositions and a full trace check of r2 (profile r11, answers Q-007, Q-019, Q-088, Q-138, Q-139, register rows, plan, RAT-193..RAT-200, RISK-43, RISK-44, OQ-84, TZ §9.3, contracts C1, C2 §Sync, C4, C7, ADR-0006, T-01, T-12, explanation notes, `docs/readme_test.go`, `.gitignore`, the code). All round 1 dispositions done, except DD-C-10 partly (A-06 count). Code facts of R-02 confirmed (timeout formula and genesis default; rotation; block sync checks; Evidence window and memory store; `evidence verify --genesis`; WAL `Persist` before `Sign`; unsigned frames; scenario kinds; lock lemma). Limit: read tools only; no Git.
Verdict: CHANGES_REQUIRED (0 blocker, 1 major, 7 minor, 5 notes).

| ID | Severity | Location | Finding | Disposition |
|---|---|---|---|---|
| DD-C2-01 | major | A-03; R-02 (a), (i) | No CFT statement about timing: the document would suggest that CFT is live without a timing bound (false: Raft needs election timeouts for liveness; its safety does not depend on timing). | fixed r3: A-03 item (9); R-02 (i) says that no liveness before GST is also true for CFT (a limit, not a difference). |
| DD-C2-02 | minor | A-03; R-01; R-02 (d), (h) | CFT parts of the introduction (replicated state machine), testing and locks have no A-03 item. | fixed r3: A-03 items (10), (11) and the direct-result rule (the reviewer names the item). |
| DD-C2-03 | minor | R-02 (a) | "signs only with its own keys" has no glossary source. | fixed r3: "cannot sign with the key of another validator" (T-01, asset A1, C3). |
| DD-C2-04 | minor | A-06 | A-06 said D1..D31. | fixed r3: D1..D40. |
| DD-C2-05 | minor | AC-05 (i) | `../README.md` given raw to `git ls-files` from the root is a false failure. | fixed r3: targets resolved to repository paths first. |
| DD-C2-06 | minor | AC-03; matching rules | Test files and test-only directories (`internal/archtest`) could not be named. | fixed r3: the scan includes directories with any `.go` file; test files permitted. |
| DD-C2-07 | minor | A-03 (2) | f used for the CFT crash count; the glossary gives f the Byzantine meaning. | fixed r3: 2c+1 nodes tolerate c stopped nodes; the writer names the meaning. |
| DD-C2-08 | minor | A-08 | Repeat checks: on which commit; AC-09 not repeated. | fixed r3: on the merge result; AC-03 and AC-09 for packages changed on `main`. |
| DD-C2-09 | note | R-02 (d), (g) | Unclear phrases (validValue; "count as Byzantine behavior"; lock move to the same value). | fixed r3: line 28 wording; "the safety argument counts that validator against f"; "the same value or a different value". |
| DD-C2-10 | note | R-02 (e) | Needs "with not more than f Byzantine validators". | fixed r3. |
| DD-C2-11 | note | header; AC-09 | Source lists incomplete. | fixed r3: header and AC-09 lists. |
| DD-C2-12 | note | AC-07 | Mutants missing for the README link, the empty introduction, `http://`, `www.`, `/home/`, `C:\`. | fixed r3: D35..D40. |
| DD-C2-13 | note | §Baseline; OQ-84 | The contradiction handling is correct; no park necessary. | no change. |

### Round 3 — contract r3 (2026-12-13; commit 23add29)
Reviewer: new `proven:reviewer` (Opus), independent; check of the round 2 dispositions (all done, DD-C2-02 partly) and a full trace check of r3 (profile r11, answers, registers, plan, RAT-193..RAT-200, RISK-05, RISK-16, RISK-31, RISK-32, RISK-43, RISK-44, OQ-84, TZ line 84, contracts C1 inv. 9–12, C2 ingress and §Sync, ADR-0006, threat model A1, A7, T-01, T-09, T-12, `.gitignore`, `docs/readme_test.go`, readme mutant evidence, the code). Code facts of R-02 confirmed again. Trace, scope, assumptions and the approval flow agree with 5.3, 5.4, 5.7, 5.8. Limit: read tools only; no Git.
Verdict: CHANGES_REQUIRED (0 blocker, 1 major, 2 minor, 4 notes).

| ID | Severity | Location | Finding | Disposition |
|---|---|---|---|---|
| DD-C3-01 | major | A-03 (3), (4); R-02 (d) | No CFT item for how a decided value survives a leader change (the Raft election vote rule); item (3) made overlap alone the cause; a derived "CFT needs no lock" would pass review. | fixed r4: A-03 item (12) (vote rule; a job like the BFT lock; the document must not say that CFT needs no such rule); item (3) tied to item (12); RAT-195 updated. |
| DD-C3-02 | minor | AC-07 D23 | `.demo/` does not exist in the clone, so D23 fails on "file exists" before the ignore rule. | fixed r4: D23 creates the ignored file in a temporary worktree first. |
| DD-C3-03 | minor | R-02 (c) | "height or round that is not valid" invites a false statement; C2 ingress discards only past heights, buffers h+1, starts block sync for later heights, keeps future rounds. | fixed r4: R-02 (c) states the ingress rule (C2 ingress, C1 inv. 12, T-09). |
| DD-C3-04 | note | registers | F-17 row said r2; RAT-195 wording of the CFT count. | fixed r4. |
| DD-C3-05 | note | R-02 (i); AC-02 (i) | `2f+1` for CFT needs the second branch of A-03 (2). | fixed r4: R-02 (i) says that f counts the same number of faults on both sides. |
| DD-C3-06 | note | A-08 | Where the merge result is. | fixed r4: merge `main` into the task branch and check there; `main` advances only after the checks pass. |
| DD-C3-07 | note | matching rules | Anchor rule for `#` links not defined. | fixed r4: GitHub-style anchor as `rdAnchor`. |

### Round 4 — contract r4 (2026-12-13; commit c24f709)
Reviewer: new `proven:reviewer` (Opus), independent; check of the round 3 dispositions (all done) and a full trace check of r4 (profile r11, register, plan (no carried check to design-doc), RAT-193..RAT-200, RISK-05, RISK-16, RISK-31, RISK-32, RISK-43, RISK-44, OQ-84, TZ §8 and line 84, contracts C1 inv. 9 and 12, C2 ingress, action processing and §Sync, C3, C4, ADR-0006, threat model A1, A7, T-01, T-05, T-09, T-12, the lock-properties note, `docs/readme_test.go`, `.gitignore`, `README.md`, input contract 2, 3, 5.3–5.9, the code). Code facts of R-02 confirmed again; the A-03 list covers each CFT part of R-01 and R-02 (a)–(i). Trace (5.4 item 2), scope (item 3), assumptions (item 4) and the approval flow (5.3, 5.7, 5.8) agree. Limit: read tools only; no Git.
Verdict: PASS (0 blocker, 0 major, 4 minor, 7 notes). r5 = r4 plus these remedies only.

| ID | Severity | Location | Finding | Disposition |
|---|---|---|---|---|
| DD-C4-01 | minor | matching rules; AC-02, AC-04 (a), AC-05 (a), (f) | White space and line breaks in multi-word strings not defined; a wrapped document can fail. | fixed r5: white space joined before each match (as `rdSection.flat`); mutant D45 and control C1. |
| DD-C4-02 | minor | AC-05 (e), (i); AC-07 | No criterion fails on a bad `#` anchor; anchor-only targets not excluded from the path and Git checks. | fixed r5: AC-05 (e), (i); mutant D41. |
| DD-C4-03 | minor | A-03 | No Raft commit rule; "decided when a majority stores it" is false (Raft §5.4.2). | fixed r5: A-03 item (13) with the ban; RAT-195. |
| DD-C4-04 | minor | AC-10 (c); A-08 | An owner change request that conflicts with an assumption needs a rejected RAT row, `reopened` and a new contract revision (5.5). | fixed r5: AC-10 (c). |
| DD-C4-05 | note | AC-07 | No mutant for a duplicate heading or for the `ms`/`TPS` units. | fixed r5: D42, D43, D44. |
| DD-C4-06 | note | header | C1 inv. 12, asset A1 missing; glossary column name. | fixed r5. |
| DD-C4-07 | note | A-03; R-01 | "names no other product" can ban "Tendermint". | fixed r5: Raft and Tendermint can be named. |
| DD-C4-08 | note | R-02 (a) | "in each run" unclear; use the README form. | fixed r5. |
| DD-C4-09 | note | R-02 (c) | "starts block sync" too strong (a trigger during an attempt does nothing). | fixed r5: "a block-sync trigger". |
| DD-C4-10 | note | OQ-84 | Source should be `proven/project.md` r11 §Factory mandate. | fixed r5. |
| DD-C4-11 | note | path token rule | `internal/consensus.Proposer` is a trap. | fixed r5: preference for Go identifiers. |

## Code review round 1 (delivery)
Reviewer: new `proven:reviewer` agent a67663e7abd7cb7f9 (model pending (driver)). Candidate 734378b (tree 5c7307e4cb32c273e7916a13848a03b35fb5e79f; document blob efa5b39eebff5121e8626ad0d8cc2132372f769d), base b87e5fc. Handoff `review-evidence/code-review-1.md`. Scope: the two new files, the AC-09 statement table against the profile r11, C1..C4, ADR-0006, ADR-0007, threat model, RISK-16/31/32, explanation notes and the code; the check against AC-01..AC-07. Verdict: CHANGES_REQUIRED (0 blocker, 1 major, 5 minor, 4 note). Minimality: minimal (two new files; small extras DD-R1-07). All CFT statements are in A-03; guarantees not stronger than NFR-01/NFR-02.

| ID | Severity | Related | Finding | Disposition |
|---|---|---|---|---|
| DD-R1-01 | minor | R-02 (d), R-04 | Rotation is given as the protection against different blocks (line 107); T-10 gives the locks; "leader" in a BFT paragraph. | accepted; repair in the next candidate. |
| DD-R1-02 | minor | C-05 | "Quorums": "not the same as a majority" (equal at n=4); "votes once for one value in a round" (once in each step); "one of them is honest" (one or more). | accepted; repair. |
| DD-R1-03 | minor | C-05, C3 | The signed fields leave out the proposal valid round (`internal/types/sign.go:48-50`). | accepted; repair. |
| DD-R1-04 | minor | R-02 (2) | "Costs and limits" has no failure that the BFT change prevents. | accepted; repair. |
| DD-R1-05 | minor | AC-01 (c), AC-07 | Fence rule `^ *` treats a 4-space-indented ``` as a fence; a heading inside such a block is hidden (proposed D46). Setext and 1–3-space headings are outside the contract rule. | accepted: fence rule `^ {0,3}` and mutant D46; setext and indented headings recorded as known limits of the contract rule. |
| DD-R1-06 | note | AC-03, AC-05 (e) | `os.Stat` ignores letter case on APFS; Linux run and `git ls-files` catch it. | no change (regression step test-linux and AC-05 (i) cover it). |
| DD-R1-07 | note | minimal code | `ddFlat(s.flat())` double join; `ddBannedWord` repeats `ddHas`; `<img` check; regexps compiled per call. | remove the double join and the duplicate function; keep `<img` (R-04 "no image"); compile cost not changed. |
| DD-R1-08 | note | R-04, STE | Long lines and a 36-word sentence; "the same rule is stronger here"; process text at lines 120-121; "follower" in a BFT paragraph. | accepted; repair with DD-R1-01. |
| DD-R1-09 | major | goal §Baseline; input contract §2 | The r11 mandate reserved line was changed (commit 38f179c) and OQ-84 withdrawn without an owner answer or a ratification row; X-01 still open. Not in the code candidate. | accepted: RAT-201 (revision without material change, pending), Q-141 (coordinator), X-01 resolved. Fixed in records. |
| DD-R1-10 | note | AC-07 evidence | No raw mutant logs; D11 count (4 occurrences on 3 lines); test-race used the cache. | accepted: rerun D11 with all occurrences and keep raw mutant output; test-linux ran fresh. |

## Code review round 2 (delivery)
Reviewer: new `proven:reviewer` agent a353a2a9bcebfb85c (model pending (driver)). Candidate 30e1c34 (tree a6e2af258cfe310f3ec28a59deb003a42ad92b1e; document blob c446b7157f1c4e56b85fc734a23287644ac21658). Handoff `review-evidence/code-review-2.md`. Scope: each round 1 repair; each added or changed sentence; a new read of the whole document against the code; the check changes. Verdict: PASS (0 blocker, 0 major, 2 minor, 2 note). Round 1: DD-R1-01..05, 07..10 closed; DD-R1-06 stays a note. Minimality: minimal (the repair removed code).

| ID | Severity | Related | Finding | Disposition |
|---|---|---|---|---|
| DD-R2-01 | minor | C-05, R-02 (b) | Lines 73-74 give one C1 inv. 4 (e) count ("for each round, kind and value"); C1 has three counts (value, any value, round skip; `consensus.go:416-424`). | accepted: repair before the owner approval request (the owner approves the exact blob). |
| DD-R2-02 | minor | R-02 (d), T-10 | Lines 116-117 "the locks and the quorums do this" reads as "stop the proposer from sending"; they prevent the commit of two blocks. | accepted: repair. |
| DD-R2-03 | note | records | Owner queue header still says OQ-84 open; no ratification queue row for RAT-193..RAT-201 yet. | accepted: header and OQ-84 status corrected; the ratification row is added when the task parks. |
| DD-R2-04 | note | STE | "keeps sending slowly" (line 110); short source line at 192-194; "within n rounds" correct but weak. | accepted for line 110 and the line wrap; "within n rounds" kept (correct). |

## Code review round 3 (delivery, final candidate)
Reviewer: new `proven:reviewer` agent a807b73380f62f9e6 (model pending (driver)). Candidate c2dec26 (tree d608df060b20b8c9ba5d414df060811e84e1f804; document blob e98089c550236e3c3a24421f3934e0176fd923fb). Handoff `review-evidence/code-review-3.md`. Scope: the wording diff 30e1c34..c2dec26 (one file), each changed paragraph in full, the evidence on c2dec26. Verdict: PASS (0 blocker, 0 major, 0 minor, 2 note). DD-R2-01, DD-R2-02 and DD-R2-04 (line 110 and the wrap) repaired. Minimality: minimal. Coordinator identity check after the review: tree and blob as above; code at HEAD equals c2dec26.

| ID | Severity | Related | Finding | Disposition |
|---|---|---|---|---|
| DD-R3-01 | note | DD-R2-02, NFR-01 | "prevent the commit of two different blocks" does not say "at one height"; the context (one height; line 38 gives Agreement) makes it clear. | no change (the owner can ask for it in the approval; a change is a new blob). |
| DD-R3-02 | note | DD-R2-04 | Two source lines are longer than 80 characters (110, 195); the rendered text is the same. | no change. |
