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
