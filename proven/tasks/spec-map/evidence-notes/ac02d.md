# AC-02 (d): the named tests pass

Round 2 (repair of SM-R1-01..SM-R1-10). Candidate: the tree of the commit that holds this file (code outside `proven/` and `docs/` equals the base 652f82d, plus the new test file `internal/consensus/specmap_facts_test.go` and `docs/`).

The command comes from `go test -v -run TestSpecMap_References ./docs/` (the test prints it from the map):

```
go test -count=1 -race -json -run '^(TestAC09b_BufferKeepsTheFourLowestRounds|TestAC09c_VoteOfAFarHeightIsCountedOnly|TestAC09d_ReplayOrderIsRoundKindValidator|TestBufferLimits|TestCC_AC06_DecideCommitPassesVerifyCommit|TestFutureMessagesReplayAfterCommit|TestInv10_WrongHeightGivesNoAction|TestInv4_AC12b_FirstVoteCountsOnly|TestInv4_AC12c_InvalidInputs|TestInv4_DuplicateVoteCountsOnce|TestInv7and11_StartHeight|TestInv7and8_AC11_RestoreSchedulesOneTimeout|TestInv9_AC02_TimeoutOfEachStepAndRound|TestInv9_AC02_TimeoutOverflowSaturates|TestL11to21_AC01a_ProposerRotation|TestL11to21_AC01b_StartRoundBySkip|TestL11to21_StartRound|TestL22_ProposalFromNonProposerIgnored|TestL22to27_AC03_PrevoteRule|TestL26_InvalidProposalGivesNilPrevote|TestL28to33_AC04_PrevoteRuleWithValidRound|TestL28to33_AC04c_RestoredLockAtValidRound|TestL34to35_AC05_PrevoteTimeout|TestL36_LockAndPrecommit|TestL36_TwoFPrevotesGiveNoPrecommit|TestL36to43_AC06_LockRule|TestL44to46_AC07_NilPrecommit|TestL47to48_AC05_PrecommitTimeout|TestL49_Decide|TestL49_DecideWhenProposalComesLast|TestL49to54_AC08_Decide|TestL55to56_AC10_RoundSkip|TestL57to67_AC09_TimeoutHandlers|TestL57to67_AC14_SilentValidator|TestProposalChecksBlockBinding|TestSM_RestoreStartsFirstTimeConditionsAgain|TestSM_RestoredProposerSchedulesTimeoutPropose|TestSM_SecondProposalOfRoundCannotFireLines36And49|TestSyncAC02_TriggerAAndTheRotation|TestVC_AC01a_Line36|TestVC_AC01b_Line49|TestVC_AC01c_Line44|TestVC_AC01d_Line28|TestVC_AC01e_Line34|TestVC_AC01f_Line47|TestVC_AC01g_Line55|TestVC_AC02ab_StoreCondition|TestVC_AC02c_StoreConditionN7|TestVC_AC03a_BoundN4|TestVC_AC03b_BoundN7|TestVC_AC03c_BoundProperty|TestVC_AC07_RetransmissionCarriesConflictingVote|TestVC_AC08_CountsOnlyForOwnValue|TestWS_AC05_a_RefusedIntentLeavesNoRecordAndNoSecondSignature)$' ./internal/consensus ./internal/node > proven/tasks/spec-map/evidence-notes/ac02d.json
```

Exit status 0. Output: `ac02d.json`.

Counts (grep on `ac02d.json`):
- 54 different tests named in the map; 54 events `"Action":"pass"` with a top-level `Test` (one for each named test, by `Package` and `Test`).
- 70 further pass events of sub-tests of these tests (not named in the map).
- 0 events `"Action":"fail"`, 0 events `"Action":"skip"`.
- Package events: `internal/node` pass, `internal/consensus` pass.
