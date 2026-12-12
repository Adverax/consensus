# Mutant run (AC-12, A-06)

Code: commit ca7ea65 (oracles 9aa63af, tests ca7ea65). Temporary detached worktree `bin/inv-mut` at ca7ea65, one mutant at a time, never committed. Each mutant was run with `go test -count=1 -run <paired test> ./internal/sim/`. All 19 mutants were killed.

| Mutant | Edit in the worktree | Paired test that failed |
|---|---|---|
| M1 | Agreement skips heights above 2 (the target of the case) | TestINV_AC02_Agreement/b (also c) |
| M2 | Agreement compares the final store, not the commit record | TestINV_AC02_Agreement/c |
| M3 | Agreement skips nodes that are down at the end | TestINV_AC02_Agreement/d |
| M4 | Integrity without VerifyCommit of the LastCommit | TestINV_AC03_BlockFaults/vii |
| M5 | Integrity skips sync commits | TestINV_AC03_CertificateFaults/xi |
| M6 | Integrity without the end check of the stores | TestINV_AC03_CertificateFaults/xiii, TestINV_AC03_StoredCommitOfARun |
| M7 | Validity without the StateHash compare | TestINV_AC04_Validity/b |
| M8 | Validity ignores the Execute and the Apply error | TestINV_AC04_Validity/c and /d |
| M9 | Equivocation key has the node instance of the validator | TestINV_AC05_ConflictAcrossARestart |
| M10 | Equivocation without the signature check | TestINV_AC05_InvalidFramesGiveNoViolation |
| M11 | Equivocation compares Value only (no ValidRound) | TestINV_AC05_ConflictingProposals |
| M12 | No time bound (a gap never fails) | TestINV_AC06_TimeBound, TestINV_AC06_OpenGap |
| M13 | T0 = GST only (crash and restart times ignored) | TestINV_AC06f_RestartMovesT0 |
| M14 | R0 = 0 always | TestINV_AC06e_RoundsAboveZeroAtT0 |
| M15 | No open-gap check | TestINV_AC06_OpenGap |
| M16 | Agreement ignores the honest set | TestINV_AC02_Agreement/e |
| M17 | More than f non-honest validators accepted | TestINV_AC07_HonestSet |
| M18 | liveness is reported before the other names | TestINV_AC08_AgreementBeforeLiveness |
| M19 | The stop rule and R-06 (a) use all validators | TestINV_AC06h_NodeDownFromStart |

Notes.
- Repair commit 2687226 changed only the seed counts of AC-06 (c)-(d), (e) and AC-07 (b) (no assertion changed), removed the unused `noTimeBound` option, and added log lines. The mutant run is not repeated: the paired tests of M12, M14 and M17 keep their assertions and now run more seeds, which cannot make a killed mutant live.
- M1: the oracle has no target field (R-02 asks for all heights), so the mutant has the target 2 of the case written as a constant.
- M8: ignoring only the Execute error survived the first try, because the Apply step reports the same transaction error. The mutant that ignores both errors is killed by /c and /d. The two checks are redundant for the rules of the application; the test keeps both.
- M9: the mutant adds the instance of the validator at the time of the frame to the key of the conflict.
