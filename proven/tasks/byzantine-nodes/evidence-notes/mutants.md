# Mutant run (AC-16, A-04)

Code under test: commit 99c19e8 (worktree `bin/bn-mut-1`, detached at 99c19e8, git-ignored, never committed; each mutant was applied with an edit, run, and removed before the next one). Command form: `go test -C bin/bn-mut-1 -race -count=1 -run '<pattern>' ./internal/sim/`. All ten mutants are killed by the paired test.

| Mutant | Edit (file:line at 99c19e8) | Pattern | Failing test and failure line |
|---|---|---|---|
| M1 | `internal/node/node.go:364` and `:376`: the signature check of ingress step 2 is skipped when the signed validator index is 1 (proposal and vote) | `TestSF_AC06a\|TestSF_AC06b` | `TestSF_AC06a_BadSignatures`, `TestSF_AC06b_DifferentialUndecodable`: `sf4-bad-signatures seed 3: integrity: node 0 height 1 (commit): the commit certificate is not valid` (every S-F4 seed fails, also those with b != 1, because the added frames that claim index 1 are accepted) |
| M2 | `internal/node/node.go:805`: `Valid` compares the StateHash with the header value, not with the `Execute` result | `TestBN_AC10` | `TestBN_AC10_InvalidProposal`: `seed 7: validity: node 0 height 8: StateHash is not the state hash after the transactions` (all seeds with a state-hash change) |
| M3 | `internal/node/node.go:441`: `detect` returns at once (no `Observe`) | `TestSF_AC04a\|TestSF_AC03` | `TestSF_AC04a_DoubleVote`: `sf2-double-vote seed 6: scenario: ... expected result missing: no honest node has Evidence for validator 2` |
| M4 | `internal/node/sync.go:270-273`: `check` without `VerifyCommit` and without `Valid` | `TestSF_AC08` | `TestSF_AC08_CrashRestart`: `seed 3: integrity: node 3 height 11 (sync commit): the commit certificate is not valid` (answer kind 0) and `seed 4: validity: node 0 height 10: TxsHash is not the hash of the transactions` (kind 1); the kind 2 seeds (2, 5) pass |
| M5 | `internal/sim/scenario.go:633`: the `f.Top > f.Hs+1` case removed | `TestSF_AC07e` | `TestSF_AC07e_NonVacuity`: `failure "" (), want "scenario"` |
| M6 | `internal/sim/scenario.go:106`: `p.nonHonest = nil` | `TestSF_AC01a` | `TestSF_AC01a_NamedScenariosPass`: `sf2-double-vote seed 7: equivocation: validator 3 signs two prevotes of height 1 round 0 ...` |
| M7 | `internal/byzantine/proposal.go:54`: `proposalsFor` returns the block of the node for each peer | `TestSF_AC03` | `TestSF_AC03_EquivocatingProposer`: `sf1-equivocating-proposer seed 3: scenario: ... no proposal Evidence for validator 3 on node 2, which receives both proposals` |
| M8 | `internal/byzantine/vote.go:77`: the `VotesToAll` branch sends only the first vote | `TestSF_AC04a` | `TestSF_AC04a_DoubleVote`: `sf2-double-vote seed 3: scenario: ... no honest node has Evidence for validator 3` |
| M9 | `internal/sim/scenario.go:692`: the `fromB > 0` case removed | `TestSF_AC11a` | `TestSF_AC11a_MissingResult/6-sf6-crash-restart`: `failure "" (), want "scenario"` (only that case fails) |
| M10 | `internal/sim/scenario.go:624`: the `got != c.BadDelivered[n]` case removed | `TestSF_AC11a` | `TestSF_AC11a_MissingResult/3-sf4-bad-signatures`: `failure "" (), want "scenario"` (only that case fails) |

Notes:
- M1 uses index 1 as "the index of b" (the node does not know b); AC-06 (a) and (b) fail on every test seed.
- M3, M7 and M8 are caught first by the expected-result check inside the run (`scenario` failure), and the AC test reports that failure on each seed.
- No mutant survived; no test was changed because of the mutant run.
