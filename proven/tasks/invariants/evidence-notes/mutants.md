# Mutant run (AC-12, A-06)

Code: commit K = a848662b82 (repair of review round 1; oracles in `internal/sim/oracle.go`, `internal/sim/sim.go`). Temporary detached worktree `bin/inv-mut2` at K, one mutant at a time, never committed. For each mutant: the edit, the patch (`mutants/Mnn.patch`, `git diff` of the worktree), the run of its paired test with `go test -count=1 -run '<test>' ./internal/sim/` (log `mutants/Mnn.log`), the revert, and a check that `git diff --stat` of the worktree is empty. All logs end with FAIL and show a test failure (not a build error). Result: 19 of 19 killed, no survivor.

All paths are under `proven/tasks/invariants/evidence-notes/mutants/`.

| Mutant | AC | Edit | Paired test (regex of the run) | Patch | Log | Result |
|---|---|---|---|---|---|---|
| M1 | AC-02 (b) | Agreement skips heights above 2 | `TestINV_AC02_Agreement` (fails: b) | M01.patch | M01.log | killed |
| M2 | AC-02 (c) | Agreement compares the final store, not the commit record | `TestINV_AC02_Agreement` (fails: c) | M02.patch | M02.log | killed |
| M3 | AC-02 (d) | Agreement skips nodes that are down at the end | `TestINV_AC02_Agreement` (fails: d) | M03.patch | M03.log | killed |
| M4 | AC-03 (vii) | Integrity without VerifyCommit of the LastCommit | `TestINV_AC03_BlockFaults` (fails: vii) | M04.patch | M04.log | killed |
| M5 | AC-03 (xi) | Integrity skips sync commits | `TestINV_AC03_CertificateFaults` (fails: xi) | M05.patch | M05.log | killed |
| M6 | AC-03 (xiii) | Integrity without the end check of the stores | `TestINV_AC03_CertificateFaults\|TestINV_AC03_StoredCommitOfARun` (fails: xiii, StoredCommitOfARun) | M06.patch | M06.log | killed |
| M7 | AC-04 (b) | Validity without the StateHash compare | `TestINV_AC04_Validity` (fails: b) | M07.patch | M07.log | killed |
| M8 | AC-04 (c), (d) | Validity ignores the Execute and the Apply error | `TestINV_AC04_Validity` (fails: c, d) | M08.patch | M08.log | killed |
| M9 | AC-05 (c) | Equivocation key has the node instance of the validator (restarts with `RestartAt` <= the time of the frame) | `TestINV_AC05_ConflictAcrossARestart` | M09.patch | M09.log | killed |
| M10 | AC-05 (d) | Equivocation without the signature check | `TestINV_AC05_InvalidFramesGiveNoViolation` | M10.patch | M10.log | killed |
| M11 | AC-05 (b) | Equivocation compares Value only (no ValidRound) | `TestINV_AC05_ConflictingProposals` | M11.patch | M11.log | killed |
| M12 | AC-06 (c), (j) | No time bound (a gap never fails) | `TestINV_AC06_TimeBound\|TestINV_AC06_OpenGap` (both fail) | M12.patch | M12.log | killed |
| M13 | AC-06 (f) | T0 = GST only (crash and restart times ignored) | `TestINV_AC06f_RestartMovesT0` | M13.patch | M13.log | killed |
| M14 | AC-06 (e) | R0 = 0 always | `TestINV_AC06e_RoundsAboveZeroAtT0` | M14.patch | M14.log | killed |
| M15 | AC-06 (j) | No open-gap check | `TestINV_AC06_OpenGap` | M15.patch | M15.log | killed |
| M16 | AC-02 (e) | Agreement ignores the honest set | `TestINV_AC02_Agreement` (fails: e) | M16.patch | M16.log | killed |
| M17 | AC-07 | More than f non-honest validators accepted | `TestINV_AC07_HonestSet` | M17.patch | M17.log | killed |
| M18 | AC-08 (a) | liveness is first in the order of names | `TestINV_AC08_AgreementBeforeLiveness` | M18.patch | M18.log | killed |
| M19 | AC-06 (h) | The stop rule and R-06 (a) use all validators | `TestINV_AC06h_NodeDownFromStart` | M19.patch | M19.log | killed |

Notes.
- M1: the oracle has no target field (R-02 asks for all heights), so the mutant has the target 2 of the case written as a constant.
- M8: the mutant ignores both errors (ignoring only the Execute error survives, because the Apply step reports the same transaction error; the two checks are redundant for the rules of the application, the test keeps both).
- M9: the oracle has no instance field, so the mutant adds the time of the frame to the signed message and computes the instance from the restarts of the fault list.
- M11 keeps the import `bytes` in use with `bytes.Equal(nil, nil)`, so that the mutant builds.
- The mutant files are temporary and are not in the code tree. The worktrees `bin/inv-mut`, `bin/inv-mut2`, `bin/inv-base`, `bin/inv-base2`, `bin/inv-base3` stay in `bin/` (the driver does not permit their removal).
