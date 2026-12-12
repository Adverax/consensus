# Normative inputs (review round 1, task block-sync)

Paths are relative to `/Users/romanmiakotin/factory/consensus`.

| Input | Path | Revision (as the file states it) |
|---|---|---|
| Task contract | `proven/tasks/block-sync/goal.md` | `Contract revision: 5`. `Approval: mandate r10, issue rule, contract review round 4 (PASS on r4; r5 = r4 plus the round 4 minor remedies and notes only; rounds 1-3 FAIL on r1-r3; review.md)`. `Project profile: proven/project.md revision 10`. |
| Interface contracts | `proven/architecture/contracts.md` | Line 3 `Status: accepted - revision 20 = revision 19 plus the section "C4 maximum frame size (revision 20)" ... RAT-107, 2026-12-12, pending owner ratification`. `git diff --stat fad2015 9ecfdaf -- proven/architecture/contracts.md`: empty (no output). |
| ADR-0002 | `proven/architecture/adr/ADR-0002-execution-model.md` | Line 4: `Revision: 4 (after design review 3, coordinator adjudication; earlier revisions in ../reviews/design-review-{1,2,3}-candidate/adr/)` |
| ADR-0003 | `proven/architecture/adr/ADR-0003-bounded-contexts.md` | Line 4: `Revision: 2 (package list extended after design review 2, R2-11)` |
| ADR-0007 | `proven/architecture/adr/ADR-0007-retransmission-block-sync.md` | Line 4: `Revision: 4 (after design review 3, coordinator adjudication; earlier revisions in ../reviews/design-review-{1,2,3}-candidate/adr/)` |
| Threat model | `proven/architecture/threat-model.md` | Line 3: `Status: draft revision 11 (revision 9 after design review 7; revision 10: T-04, T-05, T-09 mitigation text after C1 r17, task vote-conflicts, RAT-71; revision 11: T-08 TCP mitigation and test text, task tcp-transport, RAT-116)` |

## Threat model lines (`grep -n` on `proven/architecture/threat-model.md`)

| ID | Line | Boundary and subject |
|---|---|---|
| TB-2 | 24 | `TB-2 | Block sync peer -> syncing node | BlockResponse | C4` |
| T-12 | 46 | TB-2, spoofing/tampering, forged sync block, also a mixed-round certificate (DRV-01); status `open` |
| T-13 | 47 | TB-2, denial of service, a Byzantine peer stalls the sync or makes it loop; status `open` |
| T-29 | 63 | TB-1, spoofing/denial of service, Hello with a claimed index; BlockResponse only on the connection of its BlockRequest; status `open` |
| T-32 | 66 | TB-2, denial of service, a large BlockRequest range for amplification; status `open` |

Other matches of the same IDs are in the history lines 71-73 (revisions 2-4 of the model).

## Observations (facts)

- `goal.md` names ADR-0002 without a revision. The `Related ADRs` line of `contracts.md` (line 5) names ADR-0007 revision 4, ADR-0003 revision 2. The ADR files give the same numbers for ADR-0007 (4) and ADR-0003 (2); ADR-0002 is at revision 4.
- The threat model status is `draft revision 11`. The T-12, T-13, T-29, T-32 rows have the status `open`. `contracts.md` header line 3 says `pending owner ratification` for revision 20.
- The `Related ADRs` text of `contracts.md` line 5 refers to ADR revisions (for example ADR-0005 revision 9, ADR-0008 revision 2) and says "Profile revision: r2 (approved)". The clerk did not compare these with the current ADR files beyond ADR-0002, ADR-0003 and ADR-0007.
