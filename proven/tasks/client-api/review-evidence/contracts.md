# Review evidence: accepted interface contracts (task client-api)

Draft by the clerk. Facts only.

| Contract | Path | Revision | Blob at HEAD (`bdf3d8f`) |
|---|---|---|---|
| Task contract, section "Interface contracts" | `proven/tasks/client-api/goal.md` | 5 | `8ce16dc8c92ac3d7936bb52d624b6ac405a3fff3` |
| Project contracts | `proven/architecture/contracts.md` | 21 | `479d8a5ad252501a90a6c8d170c3240779691422` |

Commands: `git rev-parse HEAD:proven/tasks/client-api/goal.md`, `git rev-parse HEAD:proven/architecture/contracts.md`.

Revision lines that the clerk read:

- `goal.md` line 4: `Contract revision: 5`.
- `contracts.md` line 3 starts: `Status: accepted — revision 21 = revision 20 plus the sections "C2 node method `Query` (revision 21)", "C6 clarifications (revision 21)" and "C7 note (revision 21)"`. It says: "accepted (mandate) by the coordinator ... RAT-166 ... pending owner ratification; no change of the C1, C2, C3, C4 or C10 text".

Diff of `contracts.md` from the base to HEAD: `diff-contracts.patch` (57 lines, 1 file). One commit in that range changes the file: `f66c320 proven: client-api delivery start; contracts.md r21 (C2 Query, C6 clarifications, C7 note)`.
