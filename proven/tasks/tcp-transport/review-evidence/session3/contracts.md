# Contracts, ADRs, threat model and goal (paths and line ranges)

Line numbers are for the files at HEAD `95b2548` (the same as at the candidate for all files named here, as far as the clerk read them).

## Interface contracts

| Item | Path | Revision | Lines |
|---|---|---|---|
| Contracts file | `proven/architecture/contracts.md` | revision 20 (Status line 3: "accepted — revision 20 = revision 19 plus the section "C4 maximum frame size (revision 20)" ... RAT-107 ... pending owner ratification") | 337 lines |
| C4 maximum frame size (revision 20) | `proven/architecture/contracts.md` | 20 | 173-175 (heading at 173; next heading `C5` at 176) |
| C4 Wire format (whole section) | same | frozen | 141-175 |
| C2 Node section | same | frozen | 57-69 (next heading `C2 App port` at 70) |
| C2 `Network.Reply` row | same | frozen | 61 |
| C2 BlockRequest answer with `Network.Reply` | same | frozen | 125 |

## ADRs

| ADR | Path | Revision (Revision line) |
|---|---|---|
| ADR-0002 | `proven/architecture/adr/ADR-0002-execution-model.md` | 4 |
| ADR-0003 | `proven/architecture/adr/ADR-0003-bounded-contexts.md` | 2 |
| ADR-0007 | `proven/architecture/adr/ADR-0007-retransmission-block-sync.md` | 4 |

## Threat model

Path: `proven/architecture/threat-model.md` (79 lines).

| ID | Line |
|---|---|
| TB-1 | 23 (table of boundaries starts at 20) |
| T-08 | 42 |
| T-23 | 57 |
| T-29 | 63 |

## Task goal

Path: `proven/tasks/tcp-transport/goal.md` (131 lines). Revision line (line 4): `Contract revision: 2`. Approval (line 6): "mandate r10, issue rule, contract review round 1 (PASS on r1; r2 = r1 plus the round 1 minor remedies and notes only; `review.md`). The owner approved the mandate, not this contract." Profile revision (line 7): `proven/project.md` revision 10.

| Group | IDs | Lines |
|---|---|---|
| Requirements (section at 48) | R-01..R-08 | 51-58 |
| Constraints and invariants (section at 60) | C-01..C-05 | 64-68 |
| Acceptance criteria (section at 84) | AC-01..AC-09 | 89-97 |
| Risks, assumptions and open questions (section at 107) | A-01..A-08 | 114-121 |

Other sections: Interface contracts 70-74, Security 76-82, Verification 99-101, Stop and resource limits 123, Approval 126, Change history 129.
