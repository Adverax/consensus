# AC-12: mutants of A-07

Candidate: a254fe2 (code). Each mutant was applied alone on the candidate and reverted; none is committed. Command for each: `go test -race -count=1 -run 'TestRT_AC0' ./internal/node/ ./internal/sim/ ./internal/runtime/` (output in `mutants/Mn.log`, diff in `mutants/Mn.diff`).

| Mutant | Change | Diff | AC tests that failed | Killed |
|---|---|---|---|---|
| M1 | the tick does not schedule the next tick | `mutants/M1.diff` | `TestRT_AC02_TickScheduling`, `TestRT_AC05_EventualDeliveryAfterGST`, `TestRT_AC06_ProgressAfterPartitionHeal` | yes |
| M2 | the tick sends only the last own proposal (the proposal of the current round) | `mutants/M2.diff` | `TestRT_AC01_TickSendsOwnProposalsThenKnownVotes` | yes |
| M3 | the tick relays the proposals of other validators (all received proposals of the height) | `mutants/M3.diff` | `TestRT_AC03_NoRelayOfForeignProposalOrOutOfRangeVotes`, `TestRT_AC07_Risk24SplitDecidesAtNodeLevel` | yes |
| M4 | the tick sends own votes only, not `KnownVotes()` | `mutants/M4.diff` | `TestRT_AC07_Risk24SplitDecidesAtNodeLevel` (no decision in 3 min of virtual time, past round 8), `TestRT_AC01_...`, `TestRT_AC02_...`, `TestRT_AC03_...`, `TestRT_AC04a_...` | yes |
| M5 | the own proposals are not dropped at the height change (the line `n.own = nil` in `commit`) | `mutants/M5.diff` | `TestRT_AC04a_NoOwnProposalAfterCommit` | yes |
| M6 | the sim test option does not turn retransmission off (the skip of the tick is disabled) | `mutants/M6.diff` | `TestRT_AC05_EventualDeliveryAfterGST` (b), `TestRT_AC06_ProgressAfterPartitionHeal` (b) | yes |
| M7 | the tick also sends the votes of the h+1 buffer | `mutants/M7.diff` | `TestRT_AC03_NoRelayOfForeignProposalOrOutOfRangeVotes` (c) | yes |
| M8 (extra, finding RT-R1-01, round 2) | `commit` also calls `n.scheduleTick()` (a second tick chain) | `mutants/M8.diff` | `TestRT_AC04a_NoOwnProposalAfterCommit` (3 ticks scheduled, 1 delivered, want one pending) | yes |

All 8 mutants are killed. M8 was applied once, on top of the round 2 tests, with the command `go test -race -count=1 -run TestRT_ ./internal/node/` (output in `mutants/M8.log`, exit 1). It was reverted: `git diff -- internal/node/node.go` is empty. `git status --short internal` is clean after the last revert.

Note on M2 and M5: the node has no filter by height in the tick. The drop at the commit is the only mechanism (A-04), so M5 changes behavior and `TestRT_AC04a` detects it.
