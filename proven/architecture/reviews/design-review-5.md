# Design review 5: double-signature and recovery path

Reviewer: proven:reviewer (new, independent, read-only). Date: 2026-12-09.
Candidate: `design-review-5-manifest.txt`; copy `design-review-5-candidate/` (sha256 in `design-review-5-candidate-manifest.txt`).
Verdict: CHANGES_REQUIRED. R4-01 not resolved (new path R5-01); R4-04 partly resolved. The reviewer traced 12 further sequences with no defect, provided each loaded intent is durable.
Per ADR: ADR-0001..0004, 0007, 0008 PASS; ADR-0005 CHANGES_REQUIRED (R5-01; minors R5-02, 03, 04, 06); ADR-0006 CHANGES_REQUIRED (minor R5-05).

## Findings and dispositions
Coordinator (Opus) adjudication; corrections in contracts r6, ADR-0005 r6, ADR-0006 r4, threat model r6, RISK-16. Review 6 (new reviewer) examines R5-01 and R5-02.
| ID | Severity | Finding (short) | Disposition |
|---|---|---|---|
| R5-01 | major | Restart re-signs intents that are in the page cache but not durable; a later power loss loses them → equivocation | fixed: `Recover` always fsyncs; restart step 5 only after that fsync; crash row; two-crash-type sim disk; T-15 (d). Residual (fsync after a failed fsync) → RISK-16, owner OQ-31 |
| R5-02 | minor | Framing gaps: zero record, tail region start, zero header, bit-flipped `len` | fixed: `len` minimum; region from the last valid boundary; zero test first; zero header = short header; bit-flipped `len` residual → RISK-16 |
| R5-03 | minor | RISK-16 rated too low; correlated lockout of 4 nodes on one host; no runbook | fixed: impact high; runbook; owner acceptance OQ-31 |
| R5-04 | minor | Mutant rule impossible for some tests | fixed: one mutant per test (T-15) |
| R5-05 | minor | ADR-0006 and C2 disagree with C5 recovery | fixed: ADR-0006 r4; C2 wording |
| R5-06 | minor | Guard rule order; identical intent appended again with a regressed Snap | fixed: rule order; no second append, reuse of the signature |
| R5-07 | note | Buffer order for the first peer | fixed: sort order (round, kind, validator index) |
| R5-08 | note | Stale review lines; invariant order; trailing "; " | fixed |
