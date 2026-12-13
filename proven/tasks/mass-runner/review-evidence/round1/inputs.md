# Normative inputs (round 1)

Paths are relative to the checkout. Line numbers are from the working tree at HEAD cdc0e59 (no change in these files is listed in git status).

| Input | Path | Line facts |
|---|---|---|
| Task goal | proven/tasks/mass-runner/goal.md | line 4: `Contract revision: 3`; §Interface contracts at line 70; §Acceptance criteria at line 79; §Verification and regression obligations at line 96 |
| Contracts | proven/architecture/contracts.md | line 3: `Status: accepted — revision 20 = revision 19 plus the section "C4 maximum frame size (revision 20)" ...`; C8 section heading `## C8. Sim runner` at line 267 (no change in scope) |
| ADR-0002 | proven/architecture/adr/ADR-0002-execution-model.md | line 3 `Status: accepted`; line 4 `Revision: 4 (after design review 3, coordinator adjudication; ...)` |
| ADR-0003 | proven/architecture/adr/ADR-0003-bounded-contexts.md | line 3 `Status: accepted`; line 4 `Revision: 2 (package list extended after design review 2, R2-11)` |
| Skeleton | proven/architecture/skeleton.md | DRV-23 at line 139; "Quick mode" row at line 67; "Full mode" row at line 74 (line 81 also names the full-mode NFR-04 limit) |
| Invariants goal | proven/tasks/invariants/goal.md | line 4: `Contract revision: 3`; A-05 (liveness time bound) at line 114; A-08 (check counts) at line 118; A-09 (carried checks to mass-runner) at line 116 |
| Byzantine-nodes goal | proven/tasks/byzantine-nodes/goal.md | line 4: `Contract revision: 6`; A-01 (scenario names and configurations) at line 122; A-03 (actor behaviors) at line 124; C-07 (fault model) at line 73 |
| Mempool goal | proven/tasks/mempool/goal.md | line 4: `Contract revision: 4`; A-03 (committed window) at line 136; A-04 (pool not durable) at line 137; A-05 (sim workload) at line 138 |

## Interface contracts in scope

- `proven/tasks/mass-runner/goal.md` §Interface contracts (line 70): accepted together with the contract under the mandate (as the task brief states).
- C8 in `proven/architecture/contracts.md` (line 267): no change.
