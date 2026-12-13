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
