# Accepted interfaces for the reviewer (task readme, round 1)

Draft by the clerk. Paths are relative to `/Users/romanmiakotin/factory/consensus`. Line numbers are at HEAD 3ca7554 (the same as at the candidate for `proven/` files that did not change after it; the code did not change).

| Item | Path | Revision or identity | Line |
|---|---|---|---|
| Task contract | `proven/tasks/readme/goal.md` | `Contract revision: 4`. Approval: mandate r10, issue rule, contract review round 3 (PASS on r3, commit dd9d7ad, blob 8653a25276c50167be65dfa5f9bb0d6b455e4a95; r4 = r3 plus the round 3 minor remedies and notes only). | 4 (revision), 6 (approval) |
| Interface contracts | `proven/architecture/contracts.md` | Status line: accepted, revision 22 (accepted (mandate), task demo, RAT-175, pending owner ratification) | 3 |
| C1 invariant 1 | same file | section C1 starts at line 9; invariant 1 "The same input sequence gives the same action sequence. The core has no goroutines, no time and no I/O." | 36 |
| C2 Node | same file | section starts | 57 (also "C2 node method `Query` (revision 21)" at 127) |
| C3 Sign bytes | same file | section starts | 134 |
| C4 Wire format | same file | section starts | 148 (also "C4 maximum frame size (revision 20)" at 180) |
| C6 HTTP API | same file | section starts | 248 (also "C6 clarifications (revision 21)" at 258) |
| C7 CLI and Evidence | same file | section starts | 270 (also notes at 276, 286, 291) |
| C8 Sim runner | same file | section starts | 300 |
| ADR-0002 | `proven/architecture/adr/ADR-0002-execution-model.md` | Status: accepted; Revision: 4 | 3, 4 |
| ADR-0003 | `proven/architecture/adr/ADR-0003-bounded-contexts.md` | Status: accepted; Revision: 2 | 3, 4 |
| Threat model | `proven/architecture/threat-model.md` | Status line: draft revision 14 (word for word: "Status: draft revision 14 (revision 14: T-17, T-18, T-27 text, task demo, RAT-178; ..."). The goal of task readme names the threat model as not changed (C-01). | 3 (status) |
| T-18 | same file | row | 52 |
| T-27 | same file | row | 61 |
| RISK-16 | `proven/risks.md` | register row; history rows at 78..84 and 199 | 27 |
| RISK-31 | `proven/risks.md` | register row; history 145, 149, 198 | 43 |
| RISK-34 | `proven/risks.md` | register row; history 153, 157, 165 | 46 |
| RISK-42 | `proven/risks.md` | register row (README fact-claims risk); history 197 | 54 |
| Project profile | `proven/project.md` | `Revision: 10` (r10 approved by the owner, Q-088/Q-089 answers of 2026-12-11) | 4 |
| Regression steps table | `proven/project.md` | profile r10, section "Regression steps" | 272..285 |
| Carried checks | `proven/plan.md` | section "Carried checks": mempool to readme (RAT-68), wal-signguard to readme (RAT-98, RISK-31) | not located by the clerk |

Other inputs named by goal.md AC-11 (paths only): `README.md`, `internal/archtest/arch_test.go`, `Makefile`, `docker-compose.yml`, `cmd/sim`, `cmd/consensusctl`, `e2e/demo_test.go`, `e2e/demomake_test.go`, `docs/readme_test.go`, `docs/spec-map.md`.

Facts to note:
- The `contracts.md` header names "Profile revision: r2 (approved)" (line 5); the goal.md names profile r10.
- The threat model status is `draft revision 14`, not `accepted`.
- `proven/requirements.md`, `proven/ratification.md` and `proven/owner-queue.md` changed in the diff range (see `paths.txt`).
