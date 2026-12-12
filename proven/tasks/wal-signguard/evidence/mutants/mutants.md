# wal-signguard AC-19 mutant run

- Candidate: commit a090e2456958c48a5ccc27e066ed0db165e20706 (branch factory/wal-signguard), detached worktree `bin/ws-mut`.
- Date: 2026-12-12.
- Method: one mutant at a time, applied with a minimal edit, never committed. Each row has `<ID>.diff` (the mutant) and `<ID>.log` (the output of the paired test run) in this directory. After each mutant the edit was undone by hand; `git status --short` of `bin/ws-mut` was empty before the next mutant and is empty at the end.
- All commands: `go test -race -count=1 -run '<regexp>' ./internal/<pkg>/...` in `bin/ws-mut`.
- Result: 26 of 26 mutants KILLED, 0 SURVIVED.

| ID | Mutant | File:line edited (candidate lines) | Paired test (AC-19) | Command (-run, package) | Result | Failing tests |
|----|--------|------------------------------------|---------------------|--------------------------|--------|---------------|
| W1 | Persist returns before the `wal/` directory Sync (step 7 skipped for `wal`) | internal/wal/atomic.go:52 | AC-05 (d), AC-04 (g) | `TestWS_AC05_d_\|TestWS_AC04_g_`, node | KILLED | TestWS_AC04_g_NoSignatureBeforeDirectorySync (order, fault_mode_0, fault_mode_1); TestWS_AC05_d_PowerLossAfterRenameBeforeDirectorySync |
| W2 | no temp `Sync` before `Rename` (step 4 removed) | internal/wal/atomic.go:42-45 | AC-03 | `TestWS_AC03_`, wal | KILLED | TestWS_AC03_PersistSecondIntent, _PersistFirstIntentNewSegment, _PersistWithLeftoverTemp, _Append |
| W3 | write in place: `OpenWrite(final name, truncate)`, no temp, no `Rename` | internal/wal/atomic.go:34, 49-51 | AC-03 | `TestWS_AC03_`, wal | KILLED | TestWS_AC03_PersistSecondIntent, _PersistFirstIntentNewSegment, _PersistWithLeftoverTemp, _Append |
| W4 | the temp `Sync` error is ignored (`_ = f.Sync()`) | internal/wal/atomic.go:42-45 | AC-05 (b) | `TestWS_AC05_b_`, node | KILLED | TestWS_AC05_b_SyncErrorOnTheTempThenConflict |
| W5 | no step 1 (temp `Remove`), `OpenWrite(truncate)` instead of `O_EXCL`, `cleanTemps` does nothing | internal/wal/atomic.go:31-34, 112 | AC-06 (g) | `TestWS_AC06_g_`, node | KILLED | TestWS_AC06_g_LeftoverTempsOfThreeHeights |
| W6 | no `wal/` sync in restart step 1 | internal/node/restart.go:38 | AC-05 (e) | `TestWS_AC05_e_`, node | KILLED | TestWS_AC05_e_ProcessCrashRestartResignsThenPowerLoss |
| W7 | segment `Load` without the trailer CRC check | internal/wal/codec.go:351-354 | AC-01 (trailer) | `TestWS_AC01_`, wal | KILLED | TestWS_AC01_Corrupted/bad_trailer_CRC |
| W7b | segment `Load` without any trailer check: the decoder reads records to the end of the file (the first read error ends the loop), takes the last record as the Snap, and checks no count and no CRC (A-05 W7, stronger) | internal/wal/codec.go:350-383 | AC-01 (trailer) | `TestWS_AC01_`, wal | KILLED | TestWS_AC01_MinimumLength, TestWS_AC01_Corrupted/{trailer_count_below_the_number_of_records, trailer_count_above_the_number_of_records, count_0, count_2^32-1, bad_trailer_CRC, one_extra_byte_after_the_trailer, trailer_removed,_records_and_Snap_kept_(W7), intent_record_of_minimum_length_-_1_that_otherwise_parses} |
| B1 | `DropBelow(H+1)` before `Store.Append` in the commit path | internal/node/node.go:617 | AC-05 (f) | `TestWS_AC05_f_`, node | KILLED | TestWS_AC05_f_PowerLossAfterBlockRenameBeforeDirectorySync |
| B2 | block `Height()` = number of files (the gap check removed too) | internal/wal/blocks.go:57-60 | AC-02 (a) | `TestWS_AC02_`, wal | KILLED | TestWS_AC02_Damaged/(a)_block_2_removed, TestWS_AC02_Damaged/a_file_above_a_gap |
| G1 | guard after `Persist` (Persist first, then `guardIntent`) | internal/node/node.go:532-541 | AC-05 (a) | `TestWS_AC05_a_`, node | KILLED | TestWS_AC05_a_RefusedIntentLeavesNoRecordAndNoSecondSignature |
| G2 | restart without the loaded guard state (`guard.load` removed) | internal/node/restart.go:94 | AC-05 (c) | `TestWS_AC05_c_`, node | KILLED | TestWS_AC05_c_ConflictAfterRestartIsRefused (Start stops: "a loaded intent is not in the guard") |
| G3 | restart with `newCore(nil)` (no Snap restore) | internal/node/restart.go:104 | AC-08 | `TestWS_AC08_`, node | KILLED | TestWS_AC08_LockSurvivesARestart (PC, PL) |
| G4 | no `blocks/` directory sync at restart | internal/node/restart.go:37 | AC-05 (g) | `TestWS_AC05_g_`, node | KILLED | TestWS_AC05_g_ProcessCrashAfterBlockRenameRestartThenPowerLoss |
| G5 | step-0 check `i.H != Height()+1 \|\| Snap.H != H` removed | internal/node/node.go:497-500 | AC-04 (d) | `TestWS_AC04_d_`, node | KILLED | TestWS_AC04_d_StepZeroHeightChecks |
| G6 | strict equality of the Snap (R, step) with the last intent at `Load` | internal/node/restart.go:185 | AC-06 (h) | `TestWS_AC06_h_`, node | KILLED | TestWS_AC06_h_TwoSendsOfOneHandleThenCrashBetweenPersists |
| G7 | re-signature of a loaded intent calls `Persist` | internal/node/restart.go:137 | AC-06 (d) | `TestWS_AC06_d_`, node | KILLED | TestWS_AC06_d_RestartRestoresSnapAndResignsInSegmentOrder |
| G8 | restored own proposal not added to the retransmission set (`keepOwn` removed) | internal/node/restart.go:143 | AC-06 (d) | `TestWS_AC06_d_`, node | KILLED | TestWS_AC06_d_RestartRestoresSnapAndResignsInSegmentOrder |
| G9 | no refusal of a segment above B+1 (`if false && s > b+1`) | internal/node/restart.go:70 | AC-07 (a) | `TestWS_AC07_a_`, node | KILLED | TestWS_AC07_a_SegmentAboveTheNextHeight |
| G10 | A-03 `consensus.CheckSnapshot` check removed | internal/node/restart.go:88-90 | AC-07 (d) | `TestWS_AC07_d_`, node | KILLED | TestWS_AC07_d_SnapBreaksACoreRule/LockedRound_above_R (the core panics on the invalid Snap, so the test binary fails) |
| G11 | restart step 3 runs `DropBelow(B+2)` | internal/node/restart.go:74 | AC-21 | `TestWS_AC21_`, node | KILLED | TestWS_AC21_CommitPathAndRestartStepOneBoundaries |
| G12 | OS adapter constructor without the parent/root directory syncs | internal/wal/osdisk.go:~58 | AC-11 (constructor) | `TestWS_AC11_Constructor`, wal | KILLED | TestWS_AC11_Constructor/absent_dir, /present_dir, /a_missing_subdirectory_is_created, /sync_fault |
| G13 | A-07 intent check removed (`checkIntents` not called) | internal/node/restart.go:91 | AC-07 (e) | `TestWS_AC07_e_`, node | KILLED | TestWS_AC07_e_IntentBreaksAnA07Rule/sign_bytes_do_not_decode, /proposal_with_hasBlock_=_0 (then a panic of the test binary on a later case) |
| G14 | runtime `publish` reads the block store before restart step 1 (`started` check removed) | internal/runtime/runtime.go:219 | AC-23 | `TestWS_AC23_`, runtime | KILLED | TestWS_AC23_NoStoreReadBeforeRestartStep1, TestWS_AC23_NewReadsNothing |
| G15 | sim restart keeps the WAL and store objects of the crashed instance | internal/sim/sim.go:328-329 | AC-09 (object hook after the restart) | `TestWS_AC09_NoEquivocationAcrossRestarts`, sim | KILLED | TestWS_AC09_NoEquivocationAcrossRestarts/mixed, /all-PL, /all-PC |
| G16 | A-08 name check removed (`listHeights` skips a bad name) | internal/wal/atomic.go:102 | AC-07 (f) | `TestWS_AC07_f_`, node | KILLED | TestWS_AC07_f_NonCanonicalNames (all 6 subtests) |
| G17 | A-07 order rule and Snap-below-last-intent rule removed (other A-07 rules kept) | internal/node/restart.go:154, 180-181, 185-187 | AC-07 (e) | `TestWS_AC07_e_`, node | KILLED | TestWS_AC07_e_IntentBreaksAnA07Rule/two_prevotes_(1,_0)_for_x_and_y, /precommit_then_prevote_at_(1,_0), /Snap_(R,_step)_below_the_last_intent |

## Round 2 on the final code (WS-R1A-03)

- Final code: commit 1932023 on branch ws-fix2 (the repairs of code review round 1 on top of 752cd8f), worktree `bin/ws-mut`. Date 2026-12-12.
- Method as in round 1: each mutant of `<ID>.diff` was re-applied by hand with the Edit tool (the lines moved, so each edit was matched to the current code), the paired test was run, the output is saved as `<ID>.r2.log`, and the edit was undone; `git diff --stat` showed only the edit of that mutant before each run, and `git status --short` is empty at the end.
- Commands: as in the table, `go test -race -count=1 -run '<regexp>' ./internal/<pkg>/...`.
- New: G12b (`G12b.diff`): the real directory sync of the constructor is deleted and the injectable function stays (WS-R1A-01; since the repair, the test hook records the path and then calls the real `syncPath`, so a missing call fails the path lists). G18 (`G18.diff`): the runtime loop publishes the status after a refused start (WS-R1B-03), paired with `TestWS_AC23_RefusedStartReadsNoStoreEntry`.
- G14 (publish reads the store before the start) now also fails `TestWS_AC23_RefusedStartReadsNoStoreEntry`.
- Result: 29 of 29 mutants KILLED (27 of round 1, G12b, G18), 0 SURVIVED.

| ID | Round 2 | Failing tests (round 2) |
|----|---------|-------------------------|
| W1 | KILLED | TestWS_AC04_g_*, TestWS_AC05_d_* (package FAIL) |
| W2 | KILLED | TestWS_AC03_PersistSecondIntent, _PersistFirstIntentNewSegment, _PersistWithLeftoverTemp, _Append |
| W3 | KILLED | TestWS_AC03_PersistSecondIntent, _PersistFirstIntentNewSegment, _PersistWithLeftoverTemp, _Append |
| W4 | KILLED | TestWS_AC05_b_SyncErrorOnTheTempThenConflict |
| W5 | KILLED | TestWS_AC06_g_LeftoverTempsOfThreeHeights |
| W6 | KILLED | TestWS_AC05_e_ProcessCrashRestartResignsThenPowerLoss |
| W7 | KILLED | TestWS_AC01_Corrupted/bad_trailer_CRC |
| W7b | KILLED | TestWS_AC01_MinimumLength, TestWS_AC01_Corrupted (8 subtests) |
| B1 | KILLED | TestWS_AC05_f_PowerLossAfterBlockRenameBeforeDirectorySync |
| B2 | KILLED | TestWS_AC02_Damaged/(a)_block_2_removed, /a_file_above_a_gap |
| G1 | KILLED | TestWS_AC05_a_RefusedIntentLeavesNoRecordAndNoSecondSignature |
| G2 | KILLED | TestWS_AC05_c_ConflictAfterRestartIsRefused |
| G3 | KILLED | TestWS_AC08_LockSurvivesARestart (PC, PL) |
| G4 | KILLED | TestWS_AC05_g_ProcessCrashAfterBlockRenameRestartThenPowerLoss |
| G5 | KILLED | TestWS_AC04_d_StepZeroHeightChecks |
| G6 | KILLED | TestWS_AC06_h_TwoSendsOfOneHandleThenCrashBetweenPersists |
| G7 | KILLED | TestWS_AC06_d_RestartRestoresSnapAndResignsInSegmentOrder |
| G8 | KILLED | TestWS_AC06_d_RestartRestoresSnapAndResignsInSegmentOrder |
| G9 | KILLED | TestWS_AC07_a_SegmentAboveTheNextHeight |
| G10 | KILLED | TestWS_AC07_d_SnapBreaksACoreRule/LockedRound_above_R |
| G11 | KILLED | TestWS_AC21_CommitPathAndRestartStepOneBoundaries |
| G12 | KILLED | TestWS_AC11_Constructor/{absent_dir, present_dir, a_missing_subdirectory_is_created, sync_fault} |
| G12b | KILLED | TestWS_AC11_Constructor/{absent_dir, present_dir, a_missing_subdirectory_is_created, sync_fault} |
| G13 | KILLED | TestWS_AC07_e_IntentBreaksAnA07Rule/{sign_bytes_do_not_decode, proposal_with_hasBlock_=_0} |
| G14 | KILLED | TestWS_AC23_NoStoreReadBeforeRestartStep1, _NewReadsNothing, _RefusedStartReadsNoStoreEntry |
| G15 | KILLED | TestWS_AC09_NoEquivocationAcrossRestarts/{all-PL, mixed, all-PC} |
| G16 | KILLED | TestWS_AC07_f_NonCanonicalNames (6 subtests) |
| G17 | KILLED | TestWS_AC07_e_IntentBreaksAnA07Rule/{two_prevotes..., precommit_then_prevote..., Snap_(R,_step)_below_the_last_intent} |
| G18 | KILLED | TestWS_AC23_RefusedStartReadsNoStoreEntry/{blocks, wal} |

Limit of G12b: the paired hook calls the real `syncPath` itself, so the test shows that the constructor calls the sync function for the parent and for the root, in this order. It cannot show that the default function is the real one (a mutant `sync := func(string) error { return nil }` for the default is not killed by a hook that replaces it); the default is covered by the production use of `NewOSDisk` in the other tests.

## Notes

- Line numbers are the lines of the candidate (a090e24) that the edit changes; they are approximate for multi-line edits.
- W7: the paired test kills the mutant through the `bad trailer CRC` case of TestWS_AC01_Corrupted. No separate "trailer removed" case failed (the other cases still reject the file by length or structure).
- B2: the mutant also removes the gap check of `scan`, because that check alone would keep `Height()` correct.
- G10 and G13: the test binary panics after the first failing cases (the core panics on an invalid Snap, or the node uses a bad intent). The named subtests failed first; the package result is FAIL.
- G15 was only run against the AC-09 test, as the task asked. Run time about 12 s.
