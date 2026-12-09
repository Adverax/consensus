# Design review 4: repairs of review 3

Reviewer: proven:reviewer (new, independent, read-only). Date: 2026-12-09.
Candidate: `design-review-4-manifest.txt`; copy `design-review-4-candidate/` (sha256 in `design-review-4-candidate-manifest.txt`). The reviewer checked the files against `r3-to-r4.diff`.
Verdict: CHANGES_REQUIRED. R3-01 and R3-03 resolved; R3-02 counterexample resolved, repair incomplete (R4-01).
Per ADR: ADR-0001 PASS; ADR-0002 PASS (minor R4-02, R4-03); ADR-0003 PASS; ADR-0004 PASS (minor R4-07); ADR-0005 CHANGES_REQUIRED (R4-01, R4-04, R4-05); ADR-0006 PASS; ADR-0007 PASS (minor R4-06, R4-07); ADR-0008 PASS.

## Findings and dispositions
Coordinator (Opus) adjudication; corrections in contracts r5, ADR-0005 r5, threat model r5, RISK-16. Review 5 (new reviewer) examines R4-01 and R4-04 in ADR-0005 and C2/C5.
| ID | Severity | Finding (short) | Disposition |
|---|---|---|---|
| R4-01 | major | Guard state timing, WAL Append/Sync errors and restart guard state undefined → double signature path | fixed: guard records at pass before Append; fail-stop on WAL errors; loaded intents are the guard state; restart re-sign through the guard without Append; crash row; T-15 tests |
| R4-02 | minor | Inv. 11 could exclude a restored core | fixed: inv. 11 wording; sim test B+1 and B+2 |
| R4-03 | minor | Height before the first StartHeight; restored.H vs B+1 | fixed: inv. 7; restart step 3 refuses if restored.H ≠ B+1 |
| R4-04 | minor | No WAL port for recovery; fsync of truncation | fixed: `WAL.Recover(h)`; truncate only incomplete or zero-filled tail, fsync; complete non-zero bad record refuses start (review residual "bit rot", RISK-16) |
| R4-05 | minor | Guard test can pass vacuously | fixed: test-double core, fault-injection WAL, mutant run (T-15) |
| R4-06 | minor | First peer after SyncDelay restart | fixed: signer of the first message in the h+1 buffer |
| R4-07 | minor | Two sentences misreadable | fixed |
| R4-08 | minor | Profile revision citations disagree (r2 vs r3 draft) | fixed: contracts and ADRs cite r2 and state that the "same round" wording comes with r3 (owner OQ-29); acceptance of the contract is bound to r3 approval |
| R4-09 | note | Core not rolled back after a refusal | recorded: C1 inv. 14; spec-map task |
