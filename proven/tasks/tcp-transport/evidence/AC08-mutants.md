# AC-08 mutants (A-07)

Candidate 6ef2295bd940f4090b60d1c75c5b8227d8cdf693, worktree `bin/tt-mut` (detached). Each mutant was applied alone, run with `go test -race -count=1 -run <test>`, saved as `mutants/Tn.diff` with the output in `mutants/Tn.log`, and then reverted with the Edit tool. Nothing was committed.

| Mutant | Change | Paired test | Result | First failing message |
|---|---|---|---|---|
| T1 | no inbound limit (`takeSlot` never refuses) | `TestTT_AC02_InboundLimitBeforeHello` | FAIL (killed) | the 7th connection is not closed within 1 s |
| T2 | the limit counts only after Hello (slot taken after the Hello check) | `TestTT_AC02_InboundLimitBeforeHello` | FAIL (killed) | timeout waiting for 6 slots (silent connections hold no slot) |
| T3 | no byte bound (`acquire` always true, `release` no-op) | `TestTT_AC03_ReceivedBytesBound` | FAIL (killed) | B took 45088944 bytes from its sockets, more than B plus headers |
| T4 | a frame that does not fit is not waited for (`acquire` returns false, the connection ends) | `TestTT_AC03_ReceivedBytesBound` | FAIL (killed) | B took 33554696 bytes from its sockets (reconnect traffic) |
| T5 | `Reply` writes any frame type | `TestTT_AC04_Reply` | FAIL (killed) | the impostor read 150 bytes, want exactly the BlockResponse (14 bytes) |
| T6 | `Broadcast` also queues on every open connection (inbound too) | `TestTT_AC04_Reply` | FAIL (killed) | B frame 0: from 0 (a Vote on B's outbound connection) |
| T7 | `Reply` blocks when the reply queue is full | `TestTT_AC04_Reply` | FAIL (killed) | Reply 6 took 5.0 s |
| T8 | `Reply` is a no-op | `TestTT_AC04_Reply` | FAIL (killed) | timeout waiting for the impostor to read the reply |
| T9 | `MaxFrameSize` = 1 MiB | `TestTT_AC01_LargestFrames` | FAIL (killed) | MaxFrameSize = 1048576, want 2097152 |
| T10 | length check after the read of the payload (`types.ReadFrameMax`) | `TestTT_AC01_ReadFrameBound` (`./internal/types`) | FAIL (killed) | the reader gave 2097157 bytes for an oversize length, want at most 4 |
| T11 | reservation after the payload allocation and read | `TestTT_AC03_ReceivedBytesBound` | FAIL (killed) | B took 34603140 bytes from its sockets, more than B plus headers |
| T12 | inbound-limit refusals counted in the Hello-refusal counter | `TestTT_AC02_InboundLimitBeforeHello` | FAIL (killed) | inbound-limit counter 0, want 1; Hello-refusal counter 1, want 0 |

Notes:
- All 12 mutants are killed. No test was strengthened.
- T3, T4 and T11 fail on the "bytes taken from the sockets" bound of AC-03. This oracle counts a frame that is in the read, which the held-bytes view alone cannot show (the view counts reservations).
- T6: the mutant writes also on outbound connections, so the first failure is B's frame with `from` = 0. The write on the inbound impostor connection is covered by the exact-bytes check on the impostor (the same check that kills T5).
- Recorded gaps (A-07, TT-C-12): `ConnID` uniqueness, reply order, R-04 (f), and the close on an oversize frame on TCP have no mutant; the direct checks are in AC-04 (g), (f) and AC-01 (c).

## Candidate 9daa0276c7f9936465000d7adfc7df5fd6e3fe13 (round 1 repairs)

Worktree `bin/tt-mut` (detached at 9daa027, clean before and after). Same method as above. T1, T2, T9, T12 were not run again (their code regions did not change). The diffs of T3..T8, T11 are the same changes as in `mutants/Tn.diff` of the 6ef2295 run (line numbers differ); the logs below are the first failing lines of this run. New mutants (round 1): T10a, T10b (TT-S1-03), T13, T14 (the two repairs).

| Mutant | Change | Paired test | Result | First failing message |
|---|---|---|---|---|
| T3 | no byte bound | `TestTT_AC03_ReceivedBytesBound` | FAIL (killed) | B took 39846044 bytes from its sockets, more than B plus headers |
| T4 | a frame that does not fit ends the connection | `TestTT_AC03_ReceivedBytesBound` | FAIL (killed) | B took 33554696 bytes from its sockets |
| T5 | `Reply` writes any frame type | `TestTT_AC04_Reply` | FAIL (killed) | the impostor read 150 bytes, want exactly the BlockResponse (14 bytes) |
| T6 | `Broadcast` also queues on every open connection | `TestTT_AC04_Reply` | FAIL (killed) | B frame 1: from 0 (a Vote on B's outbound connection) |
| T7 | `Reply` blocks when the queue is full | `TestTT_AC04_Reply` | FAIL (killed) | Reply 6 took 5.0 s |
| T8 | `Reply` is a no-op | `TestTT_AC04_Reply` | FAIL (killed) | timeout waiting for the impostor to read the reply |
| T10 | length check after the read of the payload (`types.ReadFrameMax`) | `TestTT_AC01_ReadFrameBound` | FAIL (killed) | the reader gave 2097157 bytes for an oversize length, want at most 4 |
| T10a | `transport.read` allocates the payload buffer before the length check | `TestTT_S1_03_OversizeHeaderAllocatesNothing` | FAIL (killed) | length 4294967295: the process allocated 4295026776 bytes |
| T10b | `transport.read` allocates the payload buffer after the check and before the reservation | none | SURVIVES (all tests of `internal/transport` and `internal/types` pass) | - |
| T11 | reservation after the payload allocation and read | `TestTT_AC03_ReceivedBytesBound` (also `TestTT_S1_01_StalledBodyReleasesBudget`) | FAIL (killed) | B took 34603140 bytes from its sockets, more than B plus headers |
| T13 | no body read deadline | `TestTT_S1_01_StalledBodyReleasesBudget` | FAIL (killed) | timeout (5s) waiting for the budget to return to the honest frame |
| T14 | the reader gives up a fully read frame when its connection ends | `TestTT_R1_01_FullFrameDeliveredAfterConnectionFails` | FAIL (killed) | delivered 4097 Vote frames, but A read 557381 bytes = 4098 whole frames |

Notes:
- T10b survives. The allocation of the buffer before the reservation lets a connection that waits for the budget hold one frame buffer (at most 2 MiB each, at most L connections, so at most L × MaxFrameSize in total) outside the byte bound B. No test measures it; AC-03 counts bytes taken from the sockets and the reservation, not allocation. Nothing was weakened. The finding goes to the coordinator (candidate for a new check or a recorded gap).
- T10a was run only with `TestTT_S1_03` (the mutant writes one shared variable from several readers, so other tests would report a data race of the mutant).

## Candidate f28541a16c10bf31e9c8de8f016d8f9ae7c194df (round 2, tests only)

Worktree `bin/tt-mut` (detached at f28541a, clean before and after). The product code is the same as at 9daa027. Two new tests; the mutants were applied alone with Edit, the diff saved, and reverted with Edit.

| Mutant | Change | Paired test | Result | First failing message |
|---|---|---|---|---|
| T10b | `transport.read` allocates the payload buffer after the check and before the reservation (diff `mutants/T10b.diff`, log `mutants/T10b.log`) | `TestTT_S1_03b_NoAllocationWhileWaitingForBudget` | FAIL (killed) | 2 readers wait for the budget and the process allocated 4218480 bytes |
| T15 | the session exit waits for the reader (`defer func() { cn.close(); <-broken }()`, the code that round 1 removed) (diff `mutants/T15.diff`, log `mutants/T15.log`) | `TestTT_R2_RedialWithFullInbox` | FAIL (killed) | A's session did not end after the connection broke (timeout 5 s) |

Notes:
- With these two mutants all 14 mutants (T1..T15 without T9 changes) are killed on the current tests. T10b is no longer a gap.
- The T10b test counts readers that wait in `budget.acquire` from the goroutine stacks (no change to product code), and bounds `TotalAlloc` growth to 1 MiB for 2 waiting readers (a mutant allocates 4 MiB).

## Session 2 re-run (2026-12-12)

Candidate code f28541a16c10bf31e9c8de8f016d8f9ae7c194df (checkout HEAD 2e9d0e9). Worktree `bin/tt-mut` (detached at f28541a, clean before and after each mutant). Each mutant was applied alone with the Edit tool (same change as `mutants/<T>.diff`), run with `go test -race -count=1 -run <test> <package>`, and reverted with the Edit tool. Nothing was committed. All 17 mutants fail their paired test, and no build failure occurred.

| Mutant | Paired test | Result | Log |
|---|---|---|---|
| T1 | `TestTT_AC02_InboundLimitBeforeHello` | killed | `mutants/T1.log` |
| T2 | `TestTT_AC02_InboundLimitBeforeHello` | killed | `mutants/T2.log` |
| T3 | `TestTT_AC03_ReceivedBytesBound` | killed | `mutants/T3.log` |
| T4 | `TestTT_AC03_ReceivedBytesBound` | killed | `mutants/T4.log` |
| T5 | `TestTT_AC04_Reply` | killed | `mutants/T5.log` |
| T6 | `TestTT_AC04_Reply` | killed | `mutants/T6.log` |
| T7 | `TestTT_AC04_Reply` | killed | `mutants/T7.log` |
| T8 | `TestTT_AC04_Reply` | killed | `mutants/T8.log` |
| T9 | `TestTT_AC01_LargestFrames` | killed | `mutants/T9.log` |
| T10 | `TestTT_AC01_ReadFrameBound` (`./internal/types`) | killed | `mutants/T10.log` |
| T10a | `TestTT_S1_03_OversizeHeaderAllocatesNothing` | killed | `mutants/T10a.log` |
| T10b | `TestTT_S1_03b_NoAllocationWhileWaitingForBudget` | killed | `mutants/T10b.log` |
| T11 | `TestTT_AC03_ReceivedBytesBound`, `TestTT_S1_01_StalledBodyReleasesBudget` | killed (both fail) | `mutants/T11.log` |
| T12 | `TestTT_AC02_InboundLimitBeforeHello` | killed | `mutants/T12.log` |
| T13 | `TestTT_S1_01_StalledBodyReleasesBudget` | killed | `mutants/T13.log` |
| T14 | `TestTT_R1_01_FullFrameDeliveredAfterConnectionFails` | killed | `mutants/T14.log` |
| T15 | `TestTT_R2_RedialWithFullInbox` | killed | `mutants/T15.log` |

Notes: T10a was run with its paired test only (the mutant writes one shared variable). The T6 first failing message is B frame 0 from 0 (a frame on an outbound connection). No test was changed.
