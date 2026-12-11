# Mutant run (AC-15, goal A-08), run 2 after review round 1

Candidate code commit: 7300076506e7ebeec963543e84e63306a23541db (the repairs of VC-R1-01, -02, -06 on top of 1991146). Each mutant was
applied alone on the working tree, never committed, and reverted by an edit back before the next one. After the last mutant,
`git diff --exit-code -- internal/consensus` is clean (record C.mutants).

For each mutant `mutants/<Mn>.diff` is the real `git diff -- internal/consensus` with the mutant applied (the product code only), and
`mutants/<Mn>.log` is the output of
`go test -race -count=1 ./internal/consensus -run 'TestVC_|TestLP_AC03c|TestInv4_AC12b|TestInv1_AC12a'`
(the AC tests and the changed tests; the other tests of the package are not needed to kill a mutant). All mutants make the command exit 1.
M7 and M11 take about 125 s and 223 s, because `settle` runs up to 2000 timeouts before it fails when the retransmission cannot give a decision.

| Mutant | Mutation | Diff, log | Killing tests (`--- FAIL` in the log) |
|---|---|---|---|
| M1 no store condition | `consensus.go` acceptVote: the store condition becomes `if false {` | mutants/M1.diff, M1.log | TestInv4_AC12b_FirstVoteCountsOnly, TestVC_AC01g_Line55, TestVC_AC02ab_StoreCondition, TestVC_AC02c_StoreConditionN7, TestVC_AC03a_BoundN4, TestVC_AC03b_BoundN7, TestVC_AC03c_BoundProperty, TestVC_AC05_KnownVotesOrder, TestVC_AC09a_TwinCoresWithConflictingVotes |
| M2 support threshold 1 | same line: `< m.vs.F()+1` becomes `< 1` | mutants/M2.diff, M2.log | TestInv4_AC12b_FirstVoteCountsOnly, TestVC_AC02ab_StoreCondition, TestVC_AC02c_StoreConditionN7, TestVC_AC03a_BoundN4, TestVC_AC03c_BoundProperty, TestVC_AC05_KnownVotesOrder, TestVC_AC09a_TwinCoresWithConflictingVotes |
| M3 threshold 2f | same line: `< m.vs.F()+1` becomes `< 2*m.vs.F()` | mutants/M3.diff, M3.log | TestVC_AC01e_Line34, TestVC_AC02c_StoreConditionN7, TestVC_AC03b_BoundN7 (n = 7 only, as the goal says) |
| M4 any-value count counts entries | `consensus.go` countAny: `if len(...) > 0 { n++ }` becomes `n += len(...)` | mutants/M4.diff, M4.log | TestVC_AC01e_Line34, TestVC_AC01f_Line47 |
| M5 duplicates stored; value count counts entries | acceptVote: the duplicate loop body becomes `_ = s`; count: the `voteFor` test becomes a loop that counts each stored entry of the value | mutants/M5.diff, M5.log | TestLP_AC03c_ConflictingByzantinePrevoteSafety, TestInv1_AC12a_Property, TestVC_AC03c_BoundProperty, TestVC_AC04a_DuplicateIdentity, TestVC_AC04b_DuplicateDoesNotCountAgain, TestVC_AC07_RetransmissionCarriesConflictingVote, TestVC_AC09a_TwinCoresWithConflictingVotes, TestVC_AC10b_VerifyCommitOfRisk24 |
| M6a Commit takes the first stored vote | `rules.go` decideRule: the entry is the first stored precommit of the validator, any value | mutants/M6a.diff, M6a.log | TestInv4_AC12b_FirstVoteCountsOnly, TestVC_AC01b_Line49, TestVC_AC03c_BoundProperty, TestVC_AC09a_TwinCoresWithConflictingVotes |
| M6b Commit takes both entries | `rules.go` decideRule: one entry for each stored precommit of the validator (loop over the stored votes) | mutants/M6b.diff, M6b.log | TestInv4_AC12b_FirstVoteCountsOnly, TestVC_AC01b_Line49, TestVC_AC03c_BoundProperty, TestVC_AC09a_TwinCoresWithConflictingVotes |
| M7 KnownVotes without conflicting votes | `consensus.go` KnownVotes: `out = append(out, m.votes[k]...)` becomes `out = append(out, m.votes[k][0])` | mutants/M7.diff, M7.log | TestLP_AC03c_ConflictingByzantinePrevoteSafety, TestInv4_AC12b_FirstVoteCountsOnly, TestVC_AC01e_Line34, TestVC_AC02ab_StoreCondition, TestVC_AC05_KnownVotesOrder, TestVC_AC07_RetransmissionCarriesConflictingVote |
| M8 unstable order within a key | KnownVotes: the votes of one key are sorted by the hash of the value (`slices.SortFunc` on a clone) | mutants/M8.diff, M8.log | TestVC_AC05_KnownVotesOrder (alone) |
| M9 support = any-value count | store condition: `m.count(v.Round, v.Kind, v.Value)` becomes `m.countAny(v.Round, v.Kind)` | mutants/M9.diff, M9.log | TestInv4_AC12b_FirstVoteCountsOnly, TestVC_AC02ab_StoreCondition, TestVC_AC02c_StoreConditionN7, TestVC_AC03a_BoundN4, TestVC_AC03b_BoundN7, TestVC_AC03c_BoundProperty, TestVC_AC05_KnownVotesOrder, TestVC_AC09a_TwinCoresWithConflictingVotes |
| M10 a refused vote is kept without a count | acceptVote: a refused conflicting vote is appended to a new field `pend`; KnownVotes appends `pend` | mutants/M10.diff, M10.log | TestInv1_AC12a_Property, TestInv4_AC12b_FirstVoteCountsOnly, TestVC_AC02ab_StoreCondition, TestVC_AC03c_BoundProperty, TestVC_AC05_KnownVotesOrder, TestVC_AC09a_TwinCoresWithConflictingVotes |
| M11 old first-only rule | store condition becomes `if len(stored) > 0 {` (any other value is refused) | mutants/M11.diff, M11.log | TestLP_AC03c_ConflictingByzantinePrevoteSafety (RISK-24: no decision), TestInv4_AC12b_FirstVoteCountsOnly, TestVC_AC01a_Line36, TestVC_AC01b_Line49, TestVC_AC01c_Line44, TestVC_AC01d_Line28, TestVC_AC01e_Line34, TestVC_AC02ab_StoreCondition, TestVC_AC02c_StoreConditionN7, TestVC_AC03a_BoundN4, TestVC_AC03b_BoundN7, TestVC_AC03c_BoundProperty, TestVC_AC04a_DuplicateIdentity, TestVC_AC05_KnownVotesOrder, TestVC_AC08_CountsOnlyForOwnValue, TestVC_AC07_RetransmissionCarriesConflictingVote, TestVC_AC09a_TwinCoresWithConflictingVotes, TestVC_AC10b_VerifyCommitOfRisk24 |

Result: 12 of 12 mutants (M1..M11, M6 in two forms) are killed. The goal expectation of AC-07 (M7 fails the AC-07 test) holds.
The tests TestLP_AC01, TestLP_AC03 and TestLP_AC03b (the oracle model) are not in the regex of this run; run 1 showed that M1 also fails them.
