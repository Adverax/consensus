# Design review 7: persistence path after review 6 repairs

Reviewer: proven:reviewer (new, independent, read-only). Date: 2026-12-09.
Candidate: `design-review-7-manifest.txt`; copy `design-review-7-candidate/`. Change reviewed: `r7-to-r8.diff`.
Verdict: CHANGES_REQUIRED, with NO safety defect: no sequence found in which an honest node equivocates, signs lower, restores a lower lock, or cannot start after a crash that is not media corruption. R6-01 and R6-02 resolved.
Per ADR: ADR-0005 r8 CHANGES_REQUIRED (R7-01, R7-03); ADR-0006 r6 PASS; ADR-0008 PASS; others carried PASS.

## Findings and dispositions
| ID | Severity | Finding (short) | Disposition |
|---|---|---|---|
| R7-01 | major (test killability, redundancy) | Restart `Rewrite` and step-1 `wal/` sync do the same work; W6 cannot be killed | fixed: restart `Rewrite` removed; step 6 after step-1 syncs; W6 = no `wal/` sync in step 1 |
| R7-02 | minor | No height check of intent and Snap before `Persist` | fixed: step 0 refuses intent H ≠ B+1 or Snap.H ≠ H; test with mutant |
| R7-03 | minor | Stale text (T-15 (g), ADR revision citations, "last intent", SignIntent type, fault-model residual in the WAL row, ADR-0008 revision) | fixed |
| R7-04 | minor | W7 cut not pinned; count ≥ 1 and Snap agreement not validated | fixed |
Confirmation of revision 9: requested from the same reviewer (removal of a mechanism and text fixes; see `r8-to-r9.diff`).

## Confirmation of revision 9 (same reviewer)
Verdict on revision 9: CHANGES_REQUIRED (`design-review-7b-manifest.txt`; copy `design-review-7b-candidate/`). R7-01, R7-02, R7-03 resolved; W6 killable.
| ID | Severity | Finding (short) | Disposition |
|---|---|---|---|
| R7-05 | major | "Snap agrees with last intent" undefined; equality refuses start after an ordinary crash (one `Handle`, two sends) | fixed in revision 10: only Snap.H = header H; C1 inv. 5 wording; crash row; test with mutant |
| R7-06 | minor | Step-0 Snap check has no input during re-signature | fixed: uses intent H and segment Snap |
| R7-07 | minor | Stale crash row "segment B+1 rewritten" | fixed |

## Confirmation of revision 10 (same reviewer)
Verdict: PASS, bound to `design-review-7c-manifest.txt`. All ADRs PASS (ADR-0005 r10, ADR-0006 r6, ADR-0008 r2; others carried). R7-05, R7-06, R7-07 resolved. Every named mutant (W1–W7, B1, B2, T-15 (a)–(g), R7-02, R7-05) is killable in the stated model.
| ID | Severity | Finding (short) | Disposition |
|---|---|---|---|
| R7-08 | minor (text) | Explanation inserted inside the C5 validation list split it | fixed after the verdict: explanation moved after the complete list (text only; no normative change) |
Residual risks (named): RISK-16 (owner OQ-32); RISK-10, RISK-14 medium until crash evidence.
