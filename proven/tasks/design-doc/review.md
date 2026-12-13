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
