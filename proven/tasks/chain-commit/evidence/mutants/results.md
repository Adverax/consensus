# Mutant runs (AC-10, A-04)

Candidate: commit `a4fd09bbcd` (`factory/chain-commit`). Each mutant V1..V7 was applied alone to `internal/chain/chain.go` (function `VerifyCommit`) with the Edit tool, then reverted. After each revert, `git diff --stat internal/chain` was empty. No mutant is committed. Each `Vn.diff` is the mutant change (hand-copied from `git diff`); each `Vn.log` is the test output.

Command (run from the checkout root, for each mutant; plain `go test`, not recorded with `proven-check run`, because the tree differs from the candidate):

    go test -count=1 -v -run 'TestCC_AC0[1-4]|TestCheckBlock' ./internal/chain/

The candidate without a mutant passes all these tests (`C.ac-tests`, `C.race`).

| Mutant | Change | Failing tests |
|---|---|---|
| V1 | no `c.Height != h` check | `TestCC_AC02_ForgedCommitsAreRefused` (form "e height field only"), `TestCC_AC03b_EverySingleBitFlipIsRefused`, `TestCC_AC03c_MixedGeneratorMatchesTheOracle` |
| V2 | no `c.BlockHash != blockHash` check | `TestCC_AC02_ForgedCommitsAreRefused` (form "f block hash field only"), `TestCC_AC03b_EverySingleBitFlipIsRefused`, `TestCC_AC03c_MixedGeneratorMatchesTheOracle` |
| V3 | no ascending-index check (`i > 0` becomes `i < 0`) | `TestCC_AC02_ForgedCommitsAreRefused` (forms b, c), `TestCC_AC03c_MixedGeneratorMatchesTheOracle` |
| V4 | an entry with an index outside the set is skipped (not counted, not rejected) | `TestCC_AC04_ValidRulesPerField`, `TestCC_AC02_ForgedCommitsAreRefused` (form d), `TestCC_AC03b_EverySingleBitFlipIsRefused`, `TestCC_AC03c_MixedGeneratorMatchesTheOracle` |
| V5 | no signature check | `TestCC_AC04_ValidRulesPerField`, `TestCC_AC02_ForgedCommitsAreRefused`, `TestCC_AC03b_EverySingleBitFlipIsRefused`, `TestCC_AC03c_MixedGeneratorMatchesTheOracle` |
| V6 | count at least 2f (`Quorum()-1`) | `TestCC_AC04_ValidRulesPerField`, `TestCC_AC04_LastCommitCountIsTheCertificateRule`, `TestCC_AC02_ForgedCommitsAreRefused` (form a), `TestCC_AC03c_MixedGeneratorMatchesTheOracle` |
| V7 | sign bytes with round 0 in place of `c.Round` | `TestCC_AC04_ValidRulesPerField`, `TestCC_AC01_ValidCommitsAreAccepted`, `TestCC_AC02_ForgedCommitsAreRefused`, `TestCC_AC03a_RandomValidCommitsAreAccepted`, `TestCC_AC03b_EverySingleBitFlipIsRefused`, `TestCC_AC03c_MixedGeneratorMatchesTheOracle` |

All seven mutants are killed (each makes at least two tests fail).

Notes:

- V3 is not found by `TestCC_AC03b` (a flip of an index bit also breaks the signature) and not by `TestCC_AC04` (the forms b and c cannot be bound to `LastCommitHash`: the C10 encoding refuses them). The named forms (b, c) of AC-02 and the generator of AC-03 (c) find it.
- V1 and V2 are not found by `TestCC_AC04`: the earlier rules of `CheckBlock` (LastCommit height = H-1, LastCommit block hash = PrevHash) refuse these blocks before `VerifyCommit`.
