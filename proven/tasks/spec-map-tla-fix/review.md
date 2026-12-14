# Review: spec-map-tla-fix

## Contract review round 1 (goal r1, draft)
Reviewer: new `proven:reviewer` (Opus, agent a5f6ac51891fdfd70), factory issue session, 2026-12-14. Subject: `goal.md` r1 (untracked) at `main` 2f0021e. Method: trace check of input contract 5.4 items 1–5; facts read in `docs/spec-map.md`, `docs/specmap_test.go`, the check record `proven/releases/v1.0.0/evidence/oq77-tla-check.md`, the profile, the plan and the answers log. Limit: read-only tools; no Git commands (the reviewer read the current profile lines 242 and 322 in place of `git show 2f0021e`).
Verdict: CHANGES_REQUIRED (SMT-C-01 major). Items 1–4: OK. Question of the `action` row: A-01 is an acceptable assumption, no park, on the condition that RAT-209 states the 10-against-11 count difference. Other public files: no wrong statement outside the map (`README.md:105`, `docs/cft-vs-bft.md:15` only link to it).

| ID | Severity | Location | Finding | Remedy | Status |
|---|---|---|---|---|---|
| SMT-C-01 | major | R-06; AC-03 (a); AC-04 (b); AC-07 | R-06 fails on a missing `evidence…` row, but not on a missing `StartRound` or `OnTimeoutPropose` row, and it does not check their Go identifier cells; a deleted row or a removed `Machine.startRound` reference passes all checks (`TestSpecMap_References` resolves only references that are present). | R-06: both rows present; exact cells; mutants T12..T14. | fixed in r2 (R-06 (c), (d); T12..T15) |
| SMT-C-02 | minor | AC-07 T11; delegated choices | Identifier resolution is in `TestSpecMap_References`; T11 on a no-counterpart row is caught by the kind rule first; AC-07 names only `TestSpecMap_TLA`. | T11 on a code row with `TestSpecMap_References` as detector; detector wording. | fixed in r2 |
| SMT-C-03 | minor | R-06 against AC-03 (c), A-05 | "`operator` only for `StartRound`" not in R-06. | Add to R-06. | fixed in r2 (R-06 (e)) |
| SMT-C-04 | minor | Baseline | 14 action rows, not 15. | Correct. | fixed in r2 |
| SMT-C-05 | minor | Header; assumptions table | RAT-208..RAT-214 and register rows `assumed` do not exist yet. | Write them before `ready`; RAT-209 states the count difference. | fixed in the same session (`proven/ratification.md`, `proven/requirements.md`) |
| SMT-C-06 | minor | A-03 | A-03 does not cite line 11 of the check record ("commit of the file at tag v0.38.0"), from which it departs. | Cite it; reading "the tag identifies the commit". | fixed in r2 |
| SMT-C-07 | note | `proven/releases/v1.0.0.md`, `proven/requirements.md` | Records still say that the TLA+ part waits for OQ-77. | Coordinator updates them with RISK-41 after `done`. | accepted (goal r2 §Risks; for the delivery) |
| SMT-C-08 | note | R-06 | The text rule covers only "Nothing here is verified". | Add "MessageProcessing" and "release gate". | fixed in r2 (R-06 (f); T16, T17) |
| SMT-C-09 | note | R-01; `specmap_test.go:647-657` | A backtick span in a reason makes the row a code row. | Tell the delivery. | fixed in r2 (delegated choices note) |
| SMT-C-10 | note | R-02 | A kept "approximate" bullet about `Next` is weaker than the record. | The delivery can drop it. | fixed in r2 (preference) |

## Contract review round 2 (goal r2, draft)
Reviewer: new `proven:reviewer` (Opus, agent a6ad78433b78db800), factory issue session, 2026-12-14. Subject: `goal.md` r2 (uncommitted) at `main` 2f0021e, RAT-208..RAT-214, the register rows `spec-map-tla-fix/…`. Method: the round 1 remedies, then a new trace check (input contract 5.4 items 2–5, 5.5); each mutant T1..T17 against the R-06 checks and the current checks. Limit: read-only tools, no Git.
Verdict: PASS. All round 1 remedies confirmed. Each R and AC traces to F-19, S-07, Q-011 or Q-160; each AC is falsifiable and agrees with the current check code; each mutant T1..T17 fails under an R-06 or a current check; A-01..A-06 obey item 4 and match RAT-209..RAT-214. The contract can leave `draft`.

| ID | Severity | Location | Finding | Remedy | Status |
|---|---|---|---|---|---|
| SMT-C2-01 | minor | RAT-209 | The record gives only a count; RAT-209 named only `action` as the possible wrong row. | Say that the count does not identify the row; list the 11 names. | fixed in RAT-209 |
| SMT-C2-02 | minor | RAT-210 against A-02 | RAT-210 left out the scope sentence of A-02. | Add it. | fixed in RAT-210 |
| SMT-C2-03 | note | R-06 last sentence | "All current checks stay" is ambiguous: the kind check must accept `operator`. | Reword. | fixed in r3 |
| SMT-C2-04 | note | R-02, R-05; `spec-map.md:155` | The "release gate" sentence of the line-155 bullet changes only through R-02. | Say so in R-02. | fixed in r3 |
| SMT-C2-05 | minor | `spec-map.md:5` (introduction, C-03) | The introduction's list of test failures is incomplete after R-06, but not wrong. | No change; record as accepted. | accepted (r3 R-02 text) |
| SMT-C2-06 | minor | Baseline line 17 | The baseline diff claim was not checked with Git by the reviewer. | Attach the command output. | fixed: the coordinator ran `git diff --name-only 652f82d 2f0021e -- . ':!proven'` in this session; output: `README.md`, `docs/cft-vs-bft.md`, `docs/designdoc_test.go`, `docs/readme_test.go`, `docs/readmelink_test.go`, `docs/spec-map.md`, `docs/specmap_test.go`, `internal/consensus/specmap_facts_test.go` (no non-test `.go` file) |

Contract status: r3 = r2 plus these minor remedies and notes only; `ready` under mandate r11, issue rule, contract review round 2.

## Code review round 1 (candidate 2e52cac, tree d5a4ff7b8bd9, code commit 43e8567)
Reviewer: new `proven:reviewer` (Opus, agent af43fe78902fdab4b), factory delivery session, 2026-12-14. Inputs: goal r3, the check record of Q-160, `evidence/review-package.md` (full `docs/` diff from 2f0021e, changed paths, identity, check items, AC-07 table), the actual files `docs/spec-map.md`, `docs/specmap_test.go`, `internal/consensus/rules.go`, the logs. Limit: read-only tools, no Git. No author rationale given.
Verdict: PASS (0 blocker, 0 major). AC-01..AC-09 satisfied; the AC-07 table agrees with the test code; minimal (about 40 test lines in `TestSpecMap_TLA`, no helper, file or dependency). Identity condition of SMT-D6: the coordinator ran `git diff --name-only 43e8567 df38910 -- . ':!proven'` and `git diff --name-only 2e52cac df38910 -- . ':!proven'`: both empty; review gate exit 0 before the review.

| ID | Severity | Location | Finding | Remedy | Status |
|---|---|---|---|---|---|
| SMT-D1 | minor | `docs/specmap_test.go:702-706` | Text rule R-06 (f) is case- and line-break-sensitive: "Release gate", "nothing here is verified" or a wrapped "release\ngate" pass. | Lowercase and join white space before the comparison; one more mutant. | repair in round 2 |
| SMT-D2 | note | `docs/specmap_test.go:674-678`, `findTable` | Name checks need an exact match; a backticked `` `evidence` `` row or a second table with the same header is not seen. | Optional. | accepted: no name cell uses backticks; one name map; not required by R-06 |
| SMT-D3 | minor | `docs/spec-map.md:154` | "the other operators (the fault model)" can read as "all other operators are of the fault model" — beyond the record. | Remove the parenthesis or say "also those of the fault model". | repair in round 2 |
| SMT-D4 | note | `docs/spec-map.md:153` | "The rows below agree with that check." is a derived claim (the record's count "10 variables" against 11 rows, RAT-209). | "The rows below include the corrections of that check." | repair in round 2 (cheap; keeps the text inside the record, A-01) |
| SMT-D5 | note | `evidence/ac07-mutants.md` | Mutant evidence is a summary without raw output. | None for this task. | accepted: reviewer confirmed each line against the test code; AC-08a shows a clean candidate |
| SMT-D6 | note | identity | Checks ran on e85e727/ff88bb0, candidate 2e52cac; test-race cached. | Confirm code identity. | closed: diffs empty (above); test-linux ran fresh with `-count=1` |

Round 1 dispositions after the repair: SMT-D1, SMT-D3, SMT-D4 fixed in f95c7a4 (confirmed in round 2).

## Code review round 2 (candidate f95c7a4, tree 94d2298cb1c4)
Reviewer: new `proven:reviewer` (Opus, agent adee0997033ee4ae5), 2026-12-14. Inputs: the round 2 diff 43e8567..f95c7a4 (2 map lines, 1 test line; checked by the reviewer against the round 1 package and the actual files), goal r3, the check record, `evidence.json`, the logs, `evidence/ac07-mutants-round2.md` (raw output). Coordinator before the review: `git diff --name-only f95c7a4 HEAD -- . ':!proven'` empty; review gate exit 0 on f95c7a4.
Verdict: PASS (0 blocker, 0 major, 0 minor). SMT-D1, SMT-D3, SMT-D4 closed; no false positive of the lowercase rule on the current section; lines 609–702 of the test unchanged, so the round 1 mutant results stay valid; all checks and all 9 regression steps on f95c7a4 with exit 0; AC-01..AC-09 hold.

| ID | Severity | Location | Finding | Remedy | Status |
|---|---|---|---|---|---|
| SMT-E1 | note | `state.md` | The state said "3 lines in `docs/spec-map.md`"; the repair changes 2 map lines and 1 test line. | Correct the state. | fixed in `state.md` |
| SMT-E2 | note | `docs/specmap_test.go:702-705` | Markup or punctuation inside a phrase (`release **gate**`, `release-gate`) passes the text rule. | None required (R-06 (f) does not ask for it). | accepted: low impact; R-06 (f) satisfied |
| SMT-E3 | note | records | The round 2 gate run and verdict were not yet recorded. | Record them. | fixed: gate exit 0 recorded above; `proven-check set --review PASS --round 2` |
