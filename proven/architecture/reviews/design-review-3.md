# Design review 3: repairs of review 2

Reviewer: proven:reviewer (new, independent, read-only). Date: 2026-12-09.
Candidate: `design-review-3-manifest.txt` (the reviewer checked the files against `r2-to-r3.diff`; no difference). Copy: `design-review-3-candidate/` (sha256 in `design-review-3-candidate-manifest.txt`; saam-skeleton.md and risks.md were not changed after round 2).
Verdict: CHANGES_REQUIRED. R2-01, R2-02, R2-03 resolved; R2-04 not resolved; repairs of R2-05 and R2-08 introduced new major defects.
Per ADR: ADR-0001 PASS; ADR-0002 CHANGES_REQUIRED (R3-01); ADR-0003 PASS; ADR-0004 CHANGES_REQUIRED (minor R3-04, 06, 07); ADR-0005 CHANGES_REQUIRED (R3-02, R3-03); ADR-0006 PASS; ADR-0007 CHANGES_REQUIRED (minor R3-05, R3-08); ADR-0008 PASS.

## Findings and dispositions
Coordinator (Opus) adjudication; reviewer's corrections applied in contracts r4, ADR-0002/0004/0005/0007 r4, threat model r4. Review 4 (new reviewer) examines R3-01..R3-03.
| ID | Severity | Finding (short) | Disposition |
|---|---|---|---|
| R3-01 | major | After restart the core ignores StartHeight (New takes no height; inv. 10, 11) and stops | fixed: C1 inv. 7, 10, 11 |
| R3-02 | major | Guard ran after WAL.Append: refused intents were logged, restored and re-signed → equivocation | fixed: guard before Append (C2 step 0, C5); restored Snap = last logged (guarded) intent; crash row; T-15 test |
| R3-03 | major | "Never truncate" conflicts with torn-tail recovery → node locked out after second crash | fixed: C2 restart step 2 runs recovery first; crash row |
| R3-04 | minor | No port for a reply on `conn` | fixed: `Network.Reply(conn, frame)` |
| R3-05 | minor | T-29 test conflicts with the C4 exception | fixed: T-29 text |
| R3-06 | minor | Height-1 LastCommit rule ambiguous | fixed: explicit rule; decoder rule |
| R3-07 | minor | `Valid` does not check ChainID | fixed |
| R3-08 | minor | "Peer that the node asked" ambiguous | fixed: peer of the current outstanding request |
| R3-09 | note | First peer of trigger (b) undefined | fixed |
| R3-10 | note | Byzantine h+1 message repeats attempts | recorded in T-13 (NG-06) |
| R3-11 | note | Stale header; buffer not cleared; ADR-0003 status | fixed (header, "then clear the buffer"); ADR-0003 accepted (delegated) under RAT-06 |
