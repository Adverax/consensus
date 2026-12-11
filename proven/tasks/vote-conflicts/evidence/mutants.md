# Mutant run (AC-15, goal A-08)

Candidate code commit: 1991146d5fc0532fae1fa9e10fff2d3b3ebeded7. Each mutant was applied alone on the working tree, never committed, and
reverted by an edit back. After the last mutant, `git diff --exit-code -- internal/consensus` is clean (record C.mutants).

Command for each mutant (the AC tests and the changed tests; the other tests of the package are not needed to kill a mutant):
`go test -race -count=1 -run 'TestVC_|TestLP_AC03c|TestInv4_AC12b|TestInv1_AC12a' ./internal/consensus`
All mutants make the command exit 1. The list of failing tests is below. Time of a mutant run: 20 to 60 s; M7, M11 about 100 to 220 s,
because `settle` runs up to 2000 timeouts before it fails when the retransmission cannot give a decision.

| Mutant | Diff (only the changed lines of `internal/consensus`) | Failing tests |
|---|---|---|
| M1 no store condition | `consensus.go` acceptVote: `-if len(stored) > 0 && m.count(v.Round, v.Kind, v.Value) < m.vs.F()+1 {` `+if false {` | TestInv4_AC12b_FirstVoteCountsOnly, TestVC_AC01g_Line55, TestVC_AC02ab_StoreCondition, TestVC_AC02c_StoreConditionN7, TestVC_AC03a_BoundN4, TestVC_AC03b_BoundN7, TestVC_AC03c_BoundProperty, TestVC_AC05_KnownVotesOrder, TestVC_AC09a_TwinCoresWithConflictingVotes (also TestLP_AC01, TestLP_AC03, TestLP_AC03b: the oracle model) |
| M2 support threshold 1 | same line: `< m.vs.F()+1` becomes `< 1` | TestInv4_AC12b_FirstVoteCountsOnly, TestVC_AC02ab_StoreCondition, TestVC_AC02c_StoreConditionN7, TestVC_AC03a_BoundN4, TestVC_AC03c_BoundProperty, TestVC_AC05_KnownVotesOrder, TestVC_AC09a_TwinCoresWithConflictingVotes |
| M3 threshold 2f | same line: `< m.vs.F()+1` becomes `< 2*m.vs.F()` | TestVC_AC01e_Line34, TestVC_AC02c_StoreConditionN7, TestVC_AC03b_BoundN7 (n = 7 only, as the goal says) |
| M4 any-value count counts entries | `consensus.go` countAny: `-if len(m.votes[key]) > 0 { n++ }` `+n += len(m.votes[key])` | TestVC_AC01e_Line34, TestVC_AC01f_Line47 |
| M5 duplicates stored; value count counts entries | acceptVote: the duplicate loop body `if s.Vote.Value == v.Value { return false }` becomes `_ = s`; count: `if _, ok := m.voteFor(...); ok { n++ }` becomes `for _, s := range m.votes[key] { if s.Vote.Value == val { n++ } }` | TestLP_AC03c_ConflictingByzantinePrevoteSafety, TestInv1_AC12a_Property, TestVC_AC03c_BoundProperty, TestVC_AC04a_DuplicateIdentity, TestVC_AC04b_DuplicateDoesNotCountAgain, TestVC_AC07_RetransmissionCarriesConflictingVote, TestVC_AC09a_TwinCoresWithConflictingVotes, TestVC_AC10b_VerifyCommitOfRisk24 |
| M6a Commit takes the first stored vote | `rules.go` decideRule: the entry is `m.votes[key][0]` (first stored precommit, any value) | TestInv4_AC12b_FirstVoteCountsOnly, TestVC_AC01b_Line49 |
| M6b Commit takes both entries | `rules.go` decideRule: one entry for each stored precommit of the validator (loop over `m.votes[key]`) | TestInv4_AC12b_FirstVoteCountsOnly, TestVC_AC01b_Line49, TestVC_AC03c_BoundProperty, TestVC_AC09a_TwinCoresWithConflictingVotes |
| M7 KnownVotes without conflicting votes | `consensus.go` KnownVotes: `-out = append(out, m.votes[k]...)` `+out = append(out, m.votes[k][0])` | TestLP_AC03c_ConflictingByzantinePrevoteSafety, TestInv4_AC12b_FirstVoteCountsOnly, TestVC_AC01e_Line34, TestVC_AC02ab_StoreCondition, TestVC_AC05_KnownVotesOrder, TestVC_AC07_RetransmissionCarriesConflictingVote |
| M8 unstable order within a key | KnownVotes: the votes of one key are sorted by the hash of the value (`slices.SortFunc` on a clone) | TestVC_AC05_KnownVotesOrder (alone) |
| M9 support = any-value count | store condition: `m.count(v.Round, v.Kind, v.Value)` becomes `m.countAny(v.Round, v.Kind)` | TestInv4_AC12b_FirstVoteCountsOnly, TestVC_AC02ab_StoreCondition, TestVC_AC02c_StoreConditionN7, TestVC_AC03a_BoundN4, TestVC_AC03b_BoundN7, TestVC_AC03c_BoundProperty, TestVC_AC05_KnownVotesOrder, TestVC_AC09a_TwinCoresWithConflictingVotes |
| M10 a refused vote is kept without a count | acceptVote: a refused conflicting vote is appended to a new field `pend`; KnownVotes appends `pend` | TestInv1_AC12a_Property, TestInv4_AC12b_FirstVoteCountsOnly, TestVC_AC02ab_StoreCondition, TestVC_AC03c_BoundProperty, TestVC_AC05_KnownVotesOrder, TestVC_AC09a_TwinCoresWithConflictingVotes |
| M11 old first-only rule | store condition becomes `if len(stored) > 0 {` (any other value is refused) | TestLP_AC03c_ConflictingByzantinePrevoteSafety (RISK-24: no decision), TestInv4_AC12b_FirstVoteCountsOnly, TestVC_AC01a_Line36, TestVC_AC01b_Line49, TestVC_AC01c_Line44, TestVC_AC01d_Line28, TestVC_AC01e_Line34, TestVC_AC02ab_StoreCondition, TestVC_AC02c_StoreConditionN7, TestVC_AC03a_BoundN4, TestVC_AC03b_BoundN7, TestVC_AC03c_BoundProperty, TestVC_AC04a_DuplicateIdentity, TestVC_AC05_KnownVotesOrder, TestVC_AC08_CountsOnlyForOwnValue, TestVC_AC07_RetransmissionCarriesConflictingVote, TestVC_AC09a_TwinCoresWithConflictingVotes, TestVC_AC10b_VerifyCommitOfRisk24 |

Result: 12 of 12 mutants (M1..M11, M6 in two forms) are killed. The goal expectation of AC-07 (M7 fails the AC-07 test) holds.
