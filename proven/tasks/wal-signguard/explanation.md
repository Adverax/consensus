# Explanation note: wal-signguard

Task: wal-signguard. Requirement: R-10. Acceptance: AC-20.
Status: written by the coordinator from a clerk draft (2026-12-12). The independent review examines it against the code (AC-20).
Candidate: commit 193ff0579b on branch `factory/wal-signguard`. Base: e9faf55.
Sources: `goal.md` revision 5. `proven/architecture/contracts.md` revision 18 (C2, C5, "C5 record layouts (revision 18)").
All line numbers are the line numbers at a090e24. The commits after a090e24 (4f4a7b5, merge 193ff0579b) change only test files of `internal/node`, so the product line numbers are the same at the candidate.

## 1. How to read this note

- "Code" cells give `file:function:lines`. Paths are relative to the repository root.
- "Tests" cells give test function names. Each name exists at a090e24 (checked with `git grep -n "func TestName"`).
- A test name with a subtest word after a slash means a subtest of that test.
- MISSING means: no code, or no test, was found. The note does not invent a reference.
- A test of the wal package is in `internal/wal`. A test of the node is in `internal/node`. Other packages are named in the cell.
- Tests named `TestWS_...` are new in this task. Other names are tests of the base.

## 2. C2 Action processing (0) to (5)

| Step | Rule (C2) | Code | Tests |
|---|---|---|---|
| (0) | Refuse an intent with H not equal to `BlockStore.Height()+1`, or with Snap.H not equal to H. Log, write nothing, sign nothing. | `internal/node/node.go:guardIntent:492-515` (height rule 497-500; sign-bytes rule 501-504). `logRefusal:519-525`. Called by `persistAndSign:531-535` and by `resign` (`internal/node/restart.go:129-149`). | `TestStep0RefusesWrongHeight` (node_test.go), `TestWS_AC04_d_StepZeroHeightChecks` |
| (0) guard | The sign guard check (C5) on the sign bytes. A refusal writes nothing, signs nothing, logs an error, and the node continues. A passed intent is recorded at once, before `Persist`. | `internal/node/node.go:guardIntent:506-514`; `internal/node/guard.go:check:72-84`, `record:86-94`. | `TestWS_AC04_b_LowerIntentRefused`, `TestWS_AC04_c_ConflictingIntentRefused`, `TestWS_AC05_a_RefusedIntentLeavesNoRecordAndNoSecondSignature` |
| (1) | `WAL.Persist(intent)`. It writes the whole segment of `intent.H` with the recorded intents (this intent last). Durable only when it returns nil. | `internal/node/node.go:persistAndSign:536-541`; `internal/wal/file.go:Persist:31-46`; `priorIntents:51-64`; `internal/wal/atomic.go:writeAtomic:29-53`. | `TestWS_AC01_PersistKeepsFileIntents`, `TestWS_AC01_GoldenSegment`, `TestWS_AC04_a_IdenticalIntentNotPersistedAgain`, `TestSendVoteSignsPersistsBroadcastsAndFeedsBack` |
| (2) | An error in (1) stops the node. No signature and no other action until a restart. | `internal/node/node.go:persistAndSign:537-540`; `fail:449-456` (log event `node_stopped`); `sendProposal:551-554` and `sendVote:579-582` return at once; `drain:459-471` stops at `n.err`. | `TestWALErrorStopsNodeWithoutSigning`, `TestWS_AC04_f_FaultOnEachWriteAtomicStep`, `TestWS_AC05_b_SyncErrorOnTheTempThenConflict` |
| (3) | Sign only after the directory sync of (1) returned nil. | `internal/node/node.go:persistAndSign:542` (the `Sign` call follows the `Persist` check). | `TestWS_AC04_g_NoSignatureBeforeDirectorySync` (subtest `order` and the two fault modes), `TestWS_AC04_f_FaultOnEachWriteAtomicStep` |
| (4) | Push the own signed message to the back of Q. | `internal/node/node.go:sendProposal:556`; `sendVote:584`. | `TestSendVoteSignsPersistsBroadcastsAndFeedsBack` (vote path). Proposal path: indirect only, `TestWS_AC06_f_RestoredNodeDecidesTwoHeights`. |
| (5) | `Network.Broadcast`. | `internal/node/node.go:sendProposal:557`; `sendVote:585`; `broadcast:591-597`. | `TestSendVoteSignsPersistsBroadcastsAndFeedsBack`, `TestWS_AC04_a_IdenticalIntentNotPersistedAgain` (equal frames), `TestRT_AC01_TickSendsOwnProposalsThenKnownVotes` |

The refusal at `node.go:501-504` for sign bytes that do not decode: the node builds its own sign bytes with the C3 encoder, so no core action can reach it. The test `TestWS_AC04_i_UndecodableSignBytesRefused` reaches it through the test hook `PersistAndSign` (`internal/node/export_test.go`): no disk operation, no `Sign` call, no frame, one Error line; the next valid vote is persisted, signed and sent.

## 3. C2 Commit path (1) to (6)

The task does not change the order of the commit path (goal, "Not changed"). The rows are here because restart and the crash table depend on them.

| Step | Rule (C2) | Code | Tests |
|---|---|---|---|
| 1 | If H is not `Height()+1`, ignore. | `internal/node/node.go:commit:614-617` | `TestCommitPath` (the second Decide of height 1 gives no change) |
| 2 | `BlockStore.Append(block, commit)`. | `internal/node/node.go:commit:618-621`; `internal/wal/blocks.go:Append:112-128` | `TestCommitPath`, `TestWS_AC04_h_BlockStoreErrorStopsTheNode` (subtest `Append of a Decide`), `TestWS_AC02_AppendOrder` |
| 3 | `App.Apply(block)`. | `internal/node/node.go:commit:622-625` | MISSING (no test makes `Apply` fail in the commit path). The success path runs in `TestWS_AC06_f_RestoredNodeDecidesTwoHeights`. |
| 4 | `WAL.DropBelow(H+1)`. An error is logged and the node continues. | `internal/node/node.go:commit:628-631` (log event `wal_drop_below_failed`); `internal/wal/file.go:DropBelow:100-119` | `TestWS_AC06_k_DropBelowErrorInTheCommitPath`, `TestWS_AC01_CleanTempsAndDropBelow` |
| 5 | Stop `SyncDelay`. | MISSING. The node has no `SyncDelay` timer; the comment at `internal/node/node.go:195-200` assigns it to the block-sync task (goal C-03). | MISSING |
| 6 | Push `StartHeight{H+1}`, then the h+1 buffer, to the front of Q. Clear the buffer. | `internal/node/node.go:commit:632`; `replay:637-659` | `TestCommitPath` (last input is `StartHeight{2}`), `TestFutureMessagesReplayAfterCommit` |

## 4. C2 Restart steps 1 to 6

All steps are in `internal/node/restart.go:Start:26-123`. Each refusal calls `refuseStart:17-21` (one Error line, event `start_refused`, result `ErrStopped`).

| Step | Rule (C2) | Code | Tests |
|---|---|---|---|
| 1 | Both `CleanTemps`, then `Sync` of `blocks/` and `wal/`. Read and act on no entry before. An error stops the node. | `restart.go:Start:30-43` (order: wal temps, blocks temps, blocks sync, wal sync). `internal/wal/file.go:CleanTemps:93`, `SyncDir:96`; `internal/wal/blocks.go:CleanTemps:131`, `SyncDir:134`; `internal/wal/atomic.go:cleanTemps:112-125`, `syncDir:56-65`. | `TestWS_AC06_i_FaultsOnRestartStepOne` (fault on each port call of step 1; no `ReadFile` before the syncs), `TestWS_AC06_g_LeftoverTempsOfThreeHeights`, `TestWS_AC22_a_LeftoverTempsAreRemoved`, `TestWS_AC23_NoStoreReadBeforeRestartStep1` (runtime package), `TestWS_AC21_CommitPathAndRestartStepOneBoundaries` |
| 2 | B = `BlockStore.Height()`. An error refuses the start. Replay blocks 1..B into App. | `restart.go:Start:44-63` (height 47-50; replay 52-63). The file check of 1..B: `internal/wal/blocks.go:check:33-40`, `scan:42-62`. | `TestWS_AC06_a_NoSegmentAboveTheLastBlock`, `TestWS_AC07_c_DamagedBlockFileAndGap`, `TestWS_AC22_c_GapInTheBlockFiles`, `TestWS_AC22_d_DamagedFiles`, `TestKV_AC07b_AC11b_ReplayThenPropose`, `TestKV_AC11a_EmptyStore`, `TestKV_AC11c_ReplayFailureStopsTheStart`, `TestWS_AC12_RestartResignsLoadedIntents` (runtime package) |
| 3 | A segment above B+1 refuses the start. `DropBelow(B+1)`; an error is logged and the start continues. | `restart.go:Start:64-76` (`Segments` 65-68; above B+1 69-73; `DropBelow` 74-76, event `wal_drop_below_failed`). `internal/wal/file.go:Segments:90`, `DropBelow:100-119`. | `TestWS_AC07_a_SegmentAboveTheNextHeight`, `TestWS_AC06_b_SegmentsAtOrBelowTheLastBlockGo`, `TestWS_AC06_c_DropBelowErrorIsLoggedAndTheStartContinues`, `TestWS_AC06_l_FaultOnSegmentsStopsTheNode`, `TestWS_AC06_j_DamagedSegmentAtOrBelowTheLastBlockIsIgnored` |
| 4 | If segment B+1 exists: `Load(B+1)` (damage refuses the start, no truncation). Restored = the segment Snap. If restored.H is not B+1, refuse. The guard loads all intents. | `restart.go:Start:77-100` (`Load` 80-84; Snap height 85-87; A-03 check 88-90; A-07 check 91-93; guard load 94; Snap copied to intents 96-98). `internal/wal/file.go:Load:71-85`; `internal/wal/codec.go:decodeSegment:343-392`; `internal/node/guard.go:load:98-103`; `internal/node/restart.go:checkIntents:153-189`. | `TestWS_AC07_b_DamagedSegmentIsNeverTruncated`, `TestWS_AC07_d_SnapBreaksACoreRule`, `TestWS_AC07_e_IntentBreaksAnA07Rule`, `TestWS_AC07_f_NonCanonicalNames`, `TestWS_AC05_c_ConflictAfterRestartIsRefused`, `TestWS_AC06_d_RestartRestoresSnapAndResignsInSegmentOrder`, `TestWS_AC01_Corrupted`. For the check of A-03 only: `TestInv7_A03_CheckSnapshotGivesTheRuleWithoutPanic` (consensus package). The refusal for `snap.H` not equal to B+1 (`restart.go:85-87`): `TestWS_AC07_g_SegmentSnapHeightIsNotBPlusOneWithMemWAL` (with the `wal.Mem` test double, because the file WAL refuses such a Snap first: `codec.go:388-390`, `file.go:80-82`). |
| 5 | `New(restored)`. If restored is nil, push `StartHeight(B+1)`. | `restart.go:Start:101-110` (`newCore` seam: `internal/node/node.go:186, 217-220`). | `TestWS_AC06_a_NoSegmentAboveTheLastBlock` (`StartHeight`), `TestStartSendsStartHeightAfterLastBlock`, `TestWS_AC06_d_RestartRestoresSnapAndResignsInSegmentOrder` (restored Snap), `TestWS_AC08_LockSurvivesARestart` |
| 6 | Only after the step-1 syncs: sign each loaded intent again through step 0 and guard rule (1), without `Persist`. Push the signed messages to Q in segment order. Add the proposals to the retransmission set. | `restart.go:Start:111-116`; `resign:129-149` (`guardIntent` 130; same signature 137; `ProposalIn` and `keepOwn` 141-143; `VoteIn` 147). `internal/node/node.go:keepOwn:564-571`. | `TestWS_AC06_d_RestartRestoresSnapAndResignsInSegmentOrder` (equal signatures, segment order, no WAL write, first tick sends the own proposal), `TestWS_AC06_e_SecondCrashAndRestart`, `TestWS_AC06_h_TwoSendsOfOneHandleThenCrashBetweenPersists`, `TestWS_AC12_RestartResignsLoadedIntents` (runtime package) |

After step 6, `Start` drains Q (`restart.go:117-119`), schedules the first retransmission tick (120) and logs `restart_done` (121).

## 5. C5 WriteAtomic steps 1 to 7

All steps are in `internal/wal/atomic.go:writeAtomic:29-53`. The port calls are `Disk` methods (C11). `FileWAL.Persist` and `FileBlocks.Append` are the callers.

| Step | Rule (C5) | Code | Tests |
|---|---|---|---|
| 1 | If `name.tmp` exists, remove it. | `atomic.go:31-33` (an absent temp is not an error) | `TestWS_AC03_PersistWithLeftoverTemp`, `TestWS_AC04_f_FaultOnEachWriteAtomicStep` (subtest `1 Remove of the temp`) |
| 2 | Create `name.tmp` with `O_CREATE\|O_EXCL\|O_WRONLY`, mode 0600. | `atomic.go:34-37`; `internal/wal/osdisk.go:CreateExcl:135-137`, `open:123-133` (mode 0600 at 128) | `TestWS_AC04_f_FaultOnEachWriteAtomicStep` (subtest `2 create`), `TestWS_AC15a_FileModes`, `TestWS_AC11_Conformance` |
| 3 | Write all content. | `atomic.go:38-41` | `TestWS_AC04_f_FaultOnEachWriteAtomicStep` (subtest `3 write`) |
| 4 | `Sync` the file. After an error: no second `Sync` on that file. | `atomic.go:42-45` (the file is closed and the error returns at once) | `TestWS_AC04_f_FaultOnEachWriteAtomicStep` (subtest `4 file Sync`), `TestWS_AC05_b_SyncErrorOnTheTempThenConflict`. `TestWS_AC04_j_NoSecondSyncOnAFailedFile` (the disk operation log shows no second `Sync` on the failed handle, then `Remove` and `CreateExcl` of a new temp). |
| 5 | `Close` the file. | `atomic.go:46-48` | `TestWS_AC04_f_FaultOnEachWriteAtomicStep` (subtest `5 Close`) |
| 6 | `Rename(name.tmp, name)`. | `atomic.go:49-51` | `TestWS_AC04_f_FaultOnEachWriteAtomicStep` (subtest `6 Rename`), `TestWS_AC03_PersistSecondIntent` |
| 7 | Open the directory, `Sync` it, close it. | `atomic.go:52`; `syncDir:56-65` | `TestWS_AC04_f_FaultOnEachWriteAtomicStep` (subtests `7 OpenDir`, `7 directory Sync`, `7 Dir.Close`), `TestWS_AC04_g_NoSignatureBeforeDirectorySync` |

The enumeration of each operation boundary of the whole procedure, for PC and PL: `TestWS_AC03_PersistSecondIntent`, `TestWS_AC03_PersistFirstIntentNewSegment`, `TestWS_AC03_PersistWithLeftoverTemp`, `TestWS_AC03_Append`.

## 6. C5 Validation at Load

| Item (C5) | Code | Tests |
|---|---|---|
| Wrong magic | `internal/wal/codec.go:readHeader:143-145` | `TestWS_AC01_Corrupted` (variant "wrong magic") |
| Wrong version | `codec.go:readHeader:146-148` | `TestWS_AC01_Corrupted` (variants "wrong version", "version 0") |
| Header H not equal to the H of the file name | `internal/wal/file.go:Load:80-82` | `TestWS_AC01_Corrupted` (variant "header H differs from the file name") |
| A record or the Snap record with a bad length | `codec.go:readRecord:289-298`; `take:59-70` | `TestWS_AC01_Corrupted` (variants "record of length 0", "record length past the end of the file", "record length 2^32-1", "Snap record length past the end of the file"), `TestWS_AC01_MinimumLength`, `TestWS_AC14_HugeLengthNoAllocation` |
| A record or the Snap record with a bad CRC | `codec.go:readRecord:303-306` | `TestWS_AC01_Corrupted` (variants "record with a bad CRC", "Snap record with a bad CRC") |
| Trailer count not equal to the number of records | `codec.go:decodeSegment:364-366, 379-383` | `TestWS_AC01_Corrupted` (variants "trailer count below the number of records", "trailer count above the number of records", "count 2^32-1") |
| Count = 0 | `codec.go:decodeSegment:360-362` | `TestWS_AC01_Corrupted` (variant "count 0") |
| Snap.H not equal to header H | `codec.go:decodeSegment:388-390` | `TestWS_AC01_Corrupted` (variant "Snap.H differs from the header H") |
| Bad trailer CRC | `codec.go:decodeSegment:352-354` | `TestWS_AC01_Corrupted` (variants "bad trailer CRC", "trailer removed, records and Snap kept (W7)") |
| Bytes after the trailer | No separate check. The decoder reads the trailer from the last 8 bytes, so an extra byte changes the trailer and gives a bad trailer CRC (`codec.go:350-354`). | `TestWS_AC01_Corrupted` (variant "one extra byte after the trailer"), `TestWS_AC07_b_DamagedSegmentIsNeverTruncated` |
| The file is never changed by `Load` | `internal/wal/file.go:Load:71-85` (only `ReadFile`) | `TestWS_AC01_Corrupted` (file bytes equal after the call), `TestWS_AC07_b_DamagedSegmentIsNeverTruncated` |

The byte forms of the layout (flags, step, round ranges) are in section 9.

## 7. C5 Sign order and sign guard rules

Sign order: (1) guard, (2) `Persist`, (3) sign, (4) send. The order is in `internal/node/node.go:persistAndSign:531-543`, then `sendProposal:545-560` and `sendVote:573-586`.

| Item | Rule (C5) | Code | Tests |
|---|---|---|---|
| Sign order | guard, `Persist`, sign, send | `internal/node/node.go:persistAndSign:531-543` | `TestWS_AC04_g_NoSignatureBeforeDirectorySync`, `TestWS_AC04_f_FaultOnEachWriteAtomicStep`, `TestSendVoteSignsPersistsBroadcastsAndFeedsBack` |
| Guard state | The recorded intents of the current height, and the highest recorded (H, R, step). The guard records a passed intent before `Persist`. | `internal/node/guard.go:guard:65-69`, `record:86-94`, `check:82` | `TestWS_AC05_a_RefusedIntentLeavesNoRecordAndNoSecondSignature`, `TestWS_AC05_c_ConflictAfterRestartIsRefused` |
| Guard state at restart | The intents of segment B+1 are the recorded state. | `internal/node/guard.go:load:98-103`; `internal/node/restart.go:Start:94` | `TestWS_AC05_c_ConflictAfterRestartIsRefused`, `TestWS_AC06_d_RestartRestoresSnapAndResignsInSegmentOrder` |
| Guard state at the end of a height | The recorded intents of H end with the height. | `internal/node/guard.go:reset:106`; `internal/node/node.go:commit:628` | `TestWS_AC05_g_ProcessCrashAfterBlockRenameRestartThenPowerLoss` (the first intent of h+1 passes), `TestWS_AC06_f_RestoredNodeDecidesTwoHeights` |
| Rule (1) | Sign bytes identical to a recorded intent pass. They are not persisted again. The same signature is used. | `internal/node/guard.go:check:75-76` (checked first); `internal/node/node.go:guardIntent:507-508` (`verdictKnown`: `fresh` is false, so no `Persist` at 536) | `TestWS_AC04_a_IdenticalIntentNotPersistedAgain`, `TestWS_AC06_d_RestartRestoresSnapAndResignsInSegmentOrder` (a lower round passes by rule 1 after a higher round is loaded) |
| Rule (2) | Refuse a lower (H, R, step) than the highest recorded one. Step order: proposal, prevote, precommit. | `internal/node/guard.go:check:77-78`; `less:22-30` | `TestWS_AC04_b_LowerIntentRefused` (lower round; lower step in the same round) |
| Rule (3) | Refuse the same (H, R, step) with different sign bytes. | `internal/node/guard.go:check:79-80` | `TestWS_AC04_c_ConflictingIntentRefused`, `TestWS_AC05_a_RefusedIntentLeavesNoRecordAndNoSecondSignature`, `TestWS_AC05_c_ConflictAfterRestartIsRefused` |
| Rule order (1) before (2) | The `switch` tests rule 1 first. | `internal/node/guard.go:check:75-81` | `TestWS_AC06_d_RestartRestoresSnapAndResignsInSegmentOrder` |
| A refusal | No signature. The node logs an error and continues. | `internal/node/node.go:guardIntent:512-513`; `logRefusal:519-525` (event `intent_refused`, with H, R and step) | `TestWS_AC04_b_LowerIntentRefused`, `TestWS_AC04_c_ConflictingIntentRefused`, `TestWS_AC04_d_StepZeroHeightChecks`, `TestWS_AC15b_NodeLogsHaveNoKeyMaterial` |

## 8. C5 Crash table (17 rows, in the order of the contract)

The tests of AC-03, AC-05 and AC-21 enumerate each operation boundary of the sim disk with PC and with PL (each directory arrangement and each torn form).

| # | Row (C5) | Code | Tests |
|---|---|---|---|
| 1 | PC or PL during the temp write, or before the temp `Sync` | `atomic.go:writeAtomic:31-45`; restart step 1 removes the temp: `restart.go:Start:35-36`, `atomic.go:cleanTemps:112-125` | `TestWS_AC03_PersistSecondIntent`, `TestWS_AC03_PersistFirstIntentNewSegment`, `TestWS_AC03_Append`, `TestWS_AC05_d_PowerLossAfterRenameBeforeDirectorySync`, `TestWS_AC06_g_LeftoverTempsOfThreeHeights` |
| 2 | PC or PL after the temp `Sync`, before `Rename` | `atomic.go:writeAtomic:42-51`; `restart.go:Start:35-36` | `TestWS_AC03_PersistSecondIntent`, `TestWS_AC03_PersistFirstIntentNewSegment`, `TestWS_AC03_PersistWithLeftoverTemp` |
| 3 | PC after `Rename`, before the directory `Sync` | `restart.go:Start:37-38` (the `wal/` sync makes the rename durable); `restart.go:Start:111-116` (re-sign only after it) | `TestWS_AC05_e_ProcessCrashRestartResignsThenPowerLoss`, `TestWS_AC03_PersistSecondIntent` |
| 4 | PL after `Rename`, before the directory `Sync` | `atomic.go:writeAtomic:49-52`; the guard keeps the file free of conflicting intents (`guard.go:check:72-84`) | `TestWS_AC05_d_PowerLossAfterRenameBeforeDirectorySync`, `TestWS_AC03_PersistSecondIntent` |
| 5 | PC or PL after the directory `Sync` (before Sign, after Sign, after Send) | `restart.go:Start:77-116`; `node.go:persistAndSign:531-543`; `retransmit:272-279` | `TestWS_AC06_d_RestartRestoresSnapAndResignsInSegmentOrder`, `TestWS_AC06_e_SecondCrashAndRestart`, `TestWS_AC08_LockSurvivesARestart`, `TestWS_AC09_NoEquivocationAcrossRestarts` (sim package), `TestWS_AC12_RestartResignsLoadedIntents` (runtime package) |
| 6 | PC or PL during restart step 1 | `restart.go:Start:30-43` | `TestWS_AC06_i_FaultsOnRestartStepOne`, `TestWS_AC21_CommitPathAndRestartStepOneBoundaries`, `TestWS_AC05_e_ProcessCrashRestartResignsThenPowerLoss` |
| 7 | Error from create, write, `Sync`, `Close`, `Rename` or directory `Sync` | `atomic.go:writeAtomic:29-53`; `node.go:persistAndSign:537-540` | `TestWS_AC04_f_FaultOnEachWriteAtomicStep`, `TestWS_AC04_g_NoSignatureBeforeDirectorySync`, `TestWS_AC05_b_SyncErrorOnTheTempThenConflict` |
| 8 | Leftover temp of any height | `atomic.go:cleanTemps:112-125`; `atomic.go:listHeights:98-100` (a temp is skipped, not an error); `atomic.go:writeAtomic:31-33` | `TestWS_AC06_g_LeftoverTempsOfThreeHeights`, `TestWS_AC22_a_LeftoverTempsAreRemoved`, `TestWS_AC03_PersistWithLeftoverTemp`, `TestWS_AC01_CleanTempsAndDropBelow`, `TestWS_AC02_TempsIgnored` |
| 9 | Damaged `<H>.wal` or `<H>.blk`: refuse the start | `codec.go:decodeSegment:343-392`, `decodeBlockFile:419-450`; `blocks.go:read:65-79`; `restart.go:Start:47-50, 80-84` | `TestWS_AC01_Corrupted`, `TestWS_AC02_Damaged`, `TestWS_AC07_b_DamagedSegmentIsNeverTruncated`, `TestWS_AC07_c_DamagedBlockFileAndGap`, `TestWS_AC22_d_DamagedFiles`, `FuzzSegmentDecode`, `FuzzBlockFileDecode` |
| 10 | Decide, before or during the block write | `node.go:commit:614-621`; `restart.go:Start:80-100` (segment h is restored) | `TestWS_AC21_CommitPathAndRestartStepOneBoundaries`, `TestWS_AC04_h_BlockStoreErrorStopsTheNode` (subtest `Append of a Decide`), `TestWS_AC05_f_PowerLossAfterBlockRenameBeforeDirectorySync` |
| 11 | PC after the block `Rename`, before the directory `Sync` | `restart.go:Start:37 (blocks sync), 47 (B after the sync), 74 (DropBelow after)` | `TestWS_AC05_g_ProcessCrashAfterBlockRenameRestartThenPowerLoss`, `TestWS_AC21_CommitPathAndRestartStepOneBoundaries` |
| 12 | PL after the block `Rename`, before the directory `Sync` | `blocks.go:Append:112-128`; `restart.go:Start:44-110` | `TestWS_AC05_f_PowerLossAfterBlockRenameBeforeDirectorySync`, `TestWS_AC21_CommitPathAndRestartStepOneBoundaries` |
| 13 | Block h durable, before or during `DropBelow` | `file.go:DropBelow:100-119`; `node.go:commit:629-631`; `restart.go:Start:64-76` | `TestWS_AC06_b_SegmentsAtOrBelowTheLastBlockGo`, `TestWS_AC06_c_DropBelowErrorIsLoggedAndTheStartContinues`, `TestWS_AC06_j_DamagedSegmentAtOrBelowTheLastBlockIsIgnored`, `TestWS_AC06_k_DropBelowErrorInTheCommitPath`, `TestWS_AC21_CommitPathAndRestartStepOneBoundaries` |
| 14 | Block h durable, before the first intent of h+1 | `restart.go:Start:101-110` (segment B+1 absent, `StartHeight(B+1)`) | `TestWS_AC06_a_NoSegmentAboveTheLastBlock`, `TestWS_AC21_CommitPathAndRestartStepOneBoundaries`, `TestWS_AC05_g_ProcessCrashAfterBlockRenameRestartThenPowerLoss` |
| 15 | One `Handle` returned two sends; crash between their `Persist` calls | `restart.go:Start:85-100` (Snap ahead of the last intent is valid: `restart.go:185` allows Snap at or above the last intent); `codec.go:decodeSegment:388-390` | `TestWS_AC06_h_TwoSendsOfOneHandleThenCrashBetweenPersists` |
| 16 | Guard refused an intent, then a crash | `node.go:guardIntent:506-514` (a refusal returns before `Persist`) | `TestWS_AC05_a_RefusedIntentLeavesNoRecordAndNoSecondSignature`, `TestWS_AC05_c_ConflictAfterRestartIsRefused` |
| 17 | Second crash after a restart with restored intents | `restart.go:Start:111-116` and `resign:129-149` (no `Persist`, so the segment is unchanged) | `TestWS_AC06_e_SecondCrashAndRestart`, `TestWS_AC05_e_ProcessCrashRestartResignsThenPowerLoss` |

## 9. C5 record layouts (revision 18), items 1 to 7

| Item | Rule | Code | Tests |
|---|---|---|---|
| 1 | Intent payload: `u32 len + sign bytes`, `u8 hasBlock`, block only if hasBlock is 1. The writer sets hasBlock for a proposal. | `internal/wal/codec.go:intentPayload:207-219`, `decodeIntentPayload:221-230`, `appendOptBlock:180-189`, `optBlock:191-205` | `TestWS_AC01_GoldenSegment`, `TestWS_AC01_GoldenLoad`, `TestWS_AC01_Corrupted` (variants "hasBlock 2", "intent payload with one extra byte") |
| 2 | Snap payload layout and step values. | `codec.go:snapPayload:232-252`, `decodeSnapPayload:254-279` | `TestWS_AC01_GoldenSegment`, `TestWS_AC01_Corrupted` (variants "Snap step 4", "Snap step 0", "Snap R of 2^31", "Snap LockedRound -2", "Snap ValidRound -2", "Snap hasLocked 2", "Snap hasValid 2") |
| 3 | Minimum intent record length 40. | `codec.go:minIntentLen:30`; `intentPayload:215-217`; `readRecord:295-298` | `TestWS_AC01_MinimumLength`, `TestWS_AC01_Corrupted` (variant "intent record of minimum length - 1 that otherwise parses") |
| 4 | Block file layout. | `codec.go:encodeBlockFile:396-416`, `decodeBlockFile:419-450` | `TestWS_AC02_GoldenAppend`, `TestWS_AC02_GoldenLoad` |
| 5 | Block file validation items. | `codec.go:decodeBlockFile:419-450`; `internal/wal/blocks.go:read:65-79` | `TestWS_AC02_Damaged` |
| 6 | The decoders refuse each byte form that the layout does not permit. | `codec.go:flag:93-103`, `round:117-123`, `end:105-109`, `decodeSnapPayload:258-268`, `take:59-70` | `TestWS_AC01_Corrupted`, `TestWS_AC02_Damaged`, `FuzzSegmentDecode`, `FuzzBlockFileDecode`, `TestWS_AC14_HugeLengthNoAllocation` |
| 7 | A change of the layouts needs a new contract revision. | MISSING (process rule; no code or test applies) | MISSING |

## 10. Other requirements of the task (short map)

| Item | Code | Tests |
|---|---|---|
| R-02 file block store: `Height()`, `LastHash()`, `Load`, `Append` | `internal/wal/blocks.go:14-135` | `TestWS_AC02_GoldenAppend`, `TestWS_AC02_GoldenLoad`, `TestWS_AC02_Empty`, `TestWS_AC02_Damaged`, `TestWS_AC02_NoReadAfterOpen`, `TestWS_AC04_h_BlockStoreErrorStopsTheNode` |
| R-05 OS adapter and data directory | `internal/wal/osdisk.go:NewOSDisk:35-69`; `internal/runtime/runtime.go:New:118-127`; `cmd/node/main.go` (flag `-data`, line 52) | `TestWS_AC11_Conformance`, `TestWS_AC11_OSAdapterOnly`, `TestWS_AC11_Constructor`, `TestWS_AC11_OSStores`, `TestWS_NoDataFlagUsage` (cmd/node), `TestWS_AC13a_NoDataFlag`, `TestWS_AC13b_KillRestart`, `TestComposeSmoke`, `TestDemoSmoke` (e2e) |
| R-04 A-09: status before the start | `internal/runtime/runtime.go:publish:218-229` | `TestWS_AC23_NoStoreReadBeforeRestartStep1`, `TestWS_AC23_NewReadsNothing` (runtime package) |
| R-06 sim on the sim disk | `internal/sim/sim.go:build:326-336`, disk set-up `384-392`, crash `452-461`, restart `462-472` | `TestWS_AC09_NoEquivocationAcrossRestarts`, `TestWS_AC09_StoreReadErrorFailsRun`, `TestWS_AC10_CrashFreeDigestsEqualBase`, `TestWS_AC10_CrashRunsDeterministic`, `TestAC07_CrashRestart` (sim package) |
| R-07 no double signature after a restart | guard and restart code of sections 4 and 7 | `TestWS_AC05_a_...` to `TestWS_AC05_g_...`, `TestWS_AC06_d_...`, `TestWS_AC08_LockSurvivesARestart`, `TestWS_AC21_CommitPathAndRestartStepOneBoundaries`, `TestWS_AC09_NoEquivocationAcrossRestarts` |
| R-08 fuzz of the two decoders | `internal/wal/codec.go:decodeSegment:343`, `decodeBlockFile:419` | `FuzzSegmentDecode`, `FuzzBlockFileDecode`, `TestWS_AC14_HugeLengthNoAllocation` |
| R-09 file modes and log redaction | `internal/wal/osdisk.go:open:123-133` | `TestWS_AC15a_FileModes`, `TestWS_AC15b_NodeLogsHaveNoKeyMaterial`, `TestWS_AC15b_RuntimeLogsHaveNoKeyMaterial` (runtime package), `TestKeyNotLogged` (cmd/node) |

## 11. Decisions and interpretations

1. A-03: the check of the restored Snap is the exported function `consensus.CheckSnapshot` (`internal/consensus/consensus.go:219-222`). `consensus.New` calls it and still panics on a broken Snap (`consensus.go:202-204`). The node calls it before `New` and refuses the start (`restart.go:88-90`). This is an API addition outside the C1 Go block. It is not a change of behavior. Test: `TestInv7_A03_CheckSnapshotGivesTheRuleWithoutPanic`, `TestInv7_AC11_BrokenSnapshotPanics`, `TestWS_AC07_d_SnapBreaksACoreRule`.
2. Guard placement: the guard is in `internal/node/guard.go`. It does no I/O (ADR-0002). The file WAL does not hold it. Goal: this place is a delegated choice.
3. The record CRC covers the payload only (`internal/wal/codec.go:appendRecord:281-285`, `readRecord:303-306`). The length is not in the CRC.
4. The trailer CRC covers the header, all records and the Snap record. It does not cover the count (`codec.go:encodeSegment:337-338`, `decodeSegment:350-354`). The contract text says "over the header, all records and the Snap record". A bit flip in the count gives a count mismatch, not a CRC error (`TestWS_AC01_Corrupted`, variants "trailer count below/above the number of records").
5. The decoders refuse a C10 block or a C10 commit that is not the canonical encoding of the decoded value (`codec.go:decodeBlockCanon:154-164`, `decodeCommitCanon:166-176`). This gives one encoding for each accepted input (R-08). The fuzz targets check the round trip.
6. R-02 delegation: `FileBlocks` checks the files 1..B one time, on the first call that needs the height (`internal/wal/blocks.go:check:33-40`, `scan:42-62`). It keeps the height and the last hash in memory. Only `Append` changes them (`blocks.go:126`). Thus `Height()` and `LastHash()` read no file after the first check (`TestWS_AC04_h_BlockStoreErrorStopsTheNode`, subtest `Height and LastHash read nothing`; `TestWS_AC02_NoReadAfterOpen`). The read case of AC-04 (h) for these two calls is recorded as not applicable (goal AC-04).
7. A-08: the name check is in `internal/wal/atomic.go:listHeights:91-109` and `parseName:72-87`. `FileWAL.Segments()` (`file.go:90`) and the block scan (`blocks.go:43`, reached by `Height()`) return an error that wraps `ErrBadName` (`atomic.go:16`). Both are used at restart: `restart.go:65` (`Segments`) and `restart.go:47` (`Height`). Tests: `TestWS_AC07_f_NonCanonicalNames`, `TestWS_AC01_SegmentsAndNames`.
8. A-07: the intent check is `internal/node/restart.go:checkIntents:153-189`. It is in the node, not in the `Load` decoder, so the C5 validation list does not change. Test: `TestWS_AC07_e_IntentBreaksAnA07Rule`.
9. Log event names (the names are delegated; the node uses these):
   - `intent_refused`: Error line, `internal/node/node.go:logRefusal:520`. Two more Error lines use the same name when the node cannot build the sign bytes (`node.go:548`, `node.go:576`).
   - `start_refused`: Error line, `internal/node/restart.go:refuseStart:19`.
   - `node_stopped`: Error line, `internal/node/node.go:fail:454`. Only a fail-stop after the start uses it. A refused start logs `start_refused` and not `node_stopped`.
   - `wal_drop_below_failed`: Warn line, `internal/node/node.go:630` (commit path) and `internal/node/restart.go:75` (restart step 3).
   - `restart_done`: Info line, `internal/node/restart.go:121`, with `height` (B) and `intents` (the number of loaded intents).
10. A refused start returns `ErrStopped` and sets `n.err` (`restart.go:17-21`). A node that refused the start stays stopped: `Start` returns the same error at once (`restart.go:27-29`).

## 12. Test-only hooks in product files

Each hook is nil in the product. Each is used by tests only.

| Hook | Place | Use in the product file | Used by |
|---|---|---|---|
| `Config.wrapDisk` | `internal/runtime/runtime.go:58` | `runtime.go:123-125` | `TestWS_AC23_NoStoreReadBeforeRestartStep1` |
| `Config.signHook` | `internal/runtime/runtime.go:61` | `runtime.go:140` and `signer.hook:263-269` | `TestWS_AC12_RestartResignsLoadedIntents` |
| `Config.wrapNet` | `internal/runtime/runtime.go:62` | `runtime.go:134-136` | `TestWS_AC12_RestartResignsLoadedIntents` |
| `sim.onBuild` | `internal/sim/sim.go:231` | `sim.go:331-333` (in `build`) | `TestWS_AC09_NoEquivocationAcrossRestarts` (object identity after a restart) |
| `sim.onRestart` | `internal/sim/sim.go:232` | `sim.go:465-467` | `TestAC07_CrashRestart` |
| `sim.onFrame` | `internal/sim/sim.go:233` | `sim.go:606-608` (in `recordSend`) | `TestWS_AC09_NoEquivocationAcrossRestarts` |
| `Config.onNew` (in the base; used again) | `internal/sim/sim.go:114` | `sim.go:367-369` | `TestAC07_CrashRestart`, `TestWS_AC09_NoEquivocationAcrossRestarts` |
| `Node.newCore` (seam for the core of restart step 5) | `internal/node/node.go:186` | `node.go:217-220`; `restart.go:104` | `internal/node/export_test.go` (`WrapCore`), the node tests with a restored core |
| `osHooks.syncDir` (constructor hook) | `internal/wal/osdisk.go:23-27` | `osdisk.go:59-63` | `internal/wal/export_test.go:NewOSDiskHook`, `TestWS_AC11_Constructor` |

## 13. Items without a test in this task

1. C2 commit path step 3: no test makes `App.Apply` fail in the commit path (`node.go:622-625`). This task did not change this code (kv-app owns it).
2. C2 commit path step 5 (`SyncDelay`): no code in the node. It belongs to the block-sync task (goal C-03).
3. C5 record layouts item 7: a process rule. No code or test applies.

The draft marked three more items MISSING. The tests `TestWS_AC04_i_UndecodableSignBytesRefused`, `TestWS_AC07_g_SegmentSnapHeightIsNotBPlusOneWithMemWAL` and `TestWS_AC04_j_NoSecondSyncOnAFailedFile` (commit 4f4a7b5) now cover them.
