# OQ-77 check (coordinator, 2026-12-14, with network access)
Sources: https://github.com/cometbft/cometbft/blob/v0.38.0/spec/light-client/accountability/TendermintAcc_004_draft.tla (HTTP 200; raw file 601 lines); arXiv:1807.04938v3 PDF (Algorithm 1, lines 1-67).
(1) Link opens at tag v0.38.0: PASS.
(4) Algorithm 1 line numbers of docs/spec-map.md (line table and external functions) agree with arXiv v3: PASS.
(2)/(3) TLA+ table: FAIL, corrections:
- F1: variable `evidence` does not exist; the file has three: evidencePropose, evidencePrevote, evidencePrecommit (file lines 113-117). Replace the row by three rows (no counterpart).
- F2: `MessageProcessing` does not exist in the file. Remove the row and its note.
- F3: `StartRound` is an operator (helper, not a disjunct of Next); the file comment says "lines 12-13" and it sets only round and step. Map says action, 11-21. Change kind to operator, lines 11-13 (or 12-13).
- F4: `OnTimeoutPropose`: file comment "lines 20-21 + 57-60" (timeouts are non-deterministic). Map says 57-60. Add 20-21.
- Note: `UponProposalInPrevoteOrCommitAndPrevote` file comment says "lines 36-46", but the body does 36-43 (44-46 is OnQuorumOfNilPrevotes, file comment "lines 44-46"). Map 36-43 agrees with the body; optional note.
- Remove the sentence "Nothing here is verified against the file" and record the check (date, commit of the file at tag v0.38.0).
All 10 disjuncts of Next, Init and Next have rows; the other 10 variables exist.
