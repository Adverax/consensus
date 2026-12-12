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
