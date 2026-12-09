# Design review 6: atomic file replacement (owner Q-046)

Reviewer: proven:reviewer (new, independent, read-only). Date: 2026-12-09. (An earlier review 6 of the append design, revision 6, was stopped after Q-046; its candidate copy is `design-review-6-candidate/`.)
Candidate: `design-review-6b-manifest.txt`; copy `design-review-6b-candidate/`. Change reviewed: `r6-to-r7.diff`.
Verdict: CHANGES_REQUIRED (1 blocker, 1 major). ADR-0005 r7 and ADR-0006 r5: CHANGES_REQUIRED; other ADRs PASS (carried). The reviewer traced 10 further sequences with no defect.

## Findings and dispositions
Coordinator (Opus) adjudication; corrections in contracts r8, ADR-0005 r8, ADR-0006 r6, ADR-0008 (volumes), threat model r8, skeleton, RISK-16. Review 7 (new reviewer) examines R6-01, R6-02.
| ID | Severity | Finding (short) | Disposition |
|---|---|---|---|
| R6-01 | blocker | Restart trusts block files whose directory entry is not durable, deletes segment h → double signature or lockout after a later power loss | fixed: restart step 1 syncs `blocks/` and `wal/` before any read or action; crash row; T-15 (g) with mutant |
| R6-02 | major | "No dependency on a second fsync" is false for directories | fixed: claim narrowed to files; directory fsync-after-error named residual (RISK-16, OQ-32); model scope stated |
| R6-03 | minor | Mutant W5 cannot be killed | fixed: W5 = no step 1, no O_EXCL, no CleanTemps |
| R6-04 | minor | Mutants depend on seeds; test-double core wording lost | fixed: pinned or enumerated subsets; test-double core; rename atomic; corruption forms |
| R6-05 | minor | Persist content ambiguous | fixed |
| R6-06 | minor | Height() definition vs refusal | fixed: Height() returns an error |
| R6-07 | minor | Stale test text | fixed |
| R6-08 | note | Walking-skeleton checks prove API only | fixed: wording |
| R6-09 | note | Full Snap per intent | fixed: Snap of the last intent only |
| R6-10 | note | Named volumes not in ADR-0008 | fixed: ADR-0008 text (owner accepts with OQ-28) |
