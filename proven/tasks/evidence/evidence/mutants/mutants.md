# AC-12 mutant run (A-06 E1..E19)

Candidate code commit 9983be4, worktree `bin/ev-mut` (detached at 9983be4). Each mutant was applied alone, then reverted (`git status --short` clean after each). Line numbers are the lines of 9983be4. A test failure is an assertion failure; each mutant built.

| ID | A-06 description | File:line changed | Paired test | Result | Log / diff |
|---|---|---|---|---|---|
| E1 | detector key without the kind | internal/evidence/evidence.go:125 (`key{..., 0}`) | `TestEV_AC02_NoEvidenceCases` (b) | killed | E1.log / E1.diff |
| E2 | comparison of decoded Value only (ValidRound ignored) | internal/evidence/evidence.go:58 (`Conflict` decodes proposals and compares Value only) | `TestEV_AC01_EquivocationAtTheCurrentHeightMakesOneEvidence` (d) | killed | E2.log / E2.diff |
| E3 | no C7 limit | internal/evidence/evidence.go:126-128 (marks check removed) | `TestEV_AC03_OneEvidencePerKey` (a) | killed | E3.log / E3.diff |
| E4 | no detection at h+1 | internal/evidence/evidence.go:122 (only `o.Height == cur`) | `TestEV_AC04_EquivocationAtHeightPlusOne` (a) | killed ((a) to (e) all fail) | E4.log / E4.diff |
| E5 | kept h+1 messages not moved to the new height | internal/evidence/evidence.go:109 (`d.kept = map...` instead of `d.next`) | `TestEV_AC04_...` (b) | killed | E5.log / E5.diff |
| E6 | no h+1 bound | internal/evidence/evidence.go:137 (`d.next[k] = msg` instead of `keepBounded`) | `TestEV_AC04_...` (c) | killed ((c) and (e) fail) | E6.log / E6.diff |
| E7 | detector before step 2 | internal/node/node.go:359 (call `n.detect` in the vote check failure branch, before `invalid`) | `TestEV_AC02_NoEvidenceCases` (f) | killed ((f), (g), (i) fail) | E7.log / E7.diff |
| E8 | verifier skips the signature of b | internal/evidence/verify.go:66 (`false &&`) | `TestEV_AC08_VerifyFiles` (6) | killed (6b, 7b) | E8.log / E8.diff |
| E9 | verifier accepts equal sign bytes | internal/evidence/verify.go:60 (`false &&`) | `TestEV_AC08_VerifyFiles` (5) | killed (5, 5b) | E9.log / E9.diff |
| E10 | verifier skips the JSON field equality | internal/evidence/verify.go:50 (`false && (...)`) | `TestEV_AC08_VerifyFiles` (10) | killed (10a..10e) | E10.log / E10.diff |
| E11 | verifier skips the genesis chain ID check | internal/evidence/verify.go:53 (`false &&`) | `TestEV_AC08_VerifyFiles` (8) | killed | E11.log / E11.diff |
| E12 | no record removal at the height change | internal/evidence/evidence.go:109 (merge `d.next` into `d.kept`, old records stay) | `TestEV_AC05c_CommitRemovesTheRecordsOfTheOldHeight` | killed | E12.log / E12.diff |
| E13 | decoder accepts unknown fields | internal/evidence/codec.go:164-166 (unknown key: skip its value) | `TestEV_AC08_VerifyFiles` (12) | killed | E13.log / E13.diff |
| E14 | decoder accepts a duplicate key | internal/evidence/codec.go:167 (`false &&`) | `TestEV_AC08_VerifyFiles` (12) | killed | E14.log / E14.diff |
| E14b | decoder accepts a case-folded key (second form of E14) | internal/evidence/codec.go:160-163 (`strings.EqualFold`, name normalized) | `TestEV_AC08_VerifyFiles` (12) | killed | E14b.log / E14b.diff |
| E15 | the "has Evidence" mark is not moved at the height change | internal/evidence/evidence.go:113 (marks cleared in `Advance`) | `TestEV_AC04_...` (d) | killed ((d) and (e) fail) | E15.log / E15.diff |
| E16 | detector runs before step 3 | internal/node/node.go:385 (`n.detect` before the height switch) and internal/evidence/evidence.go:122 (height filter of `Observe` removed) | `TestEV_AC02_NoEvidenceCases` (j) | killed ((j) and (k) fail) | E16.log / E16.diff |
| E17 | A-03 removal also removes the mark | internal/evidence/evidence.go:170 (`delete(d.marks, o)` in `keepBounded`) | `TestEV_AC04_...` (e) | killed | E17.log / E17.diff |
| E18 | detector compares the signature, not the sign bytes | internal/evidence/evidence.go:143 (`prev.Sig == msg.Sig`) | `TestEV_AC15_SameSignBytesOtherSignatureMakeNoEvidence` | killed | E18.log / E18.diff |
| E19 | size check after a full read | internal/evidence/codec.go:115 (`io.ReadAll(r)` without `LimitReader`) | `TestEV_AC08_DecoderReadsNotMoreThanLimitPlusOne` (AC-08 (13), counting reader) | killed (read 1073741824 bytes) | E19.log / E19.diff |

Result: 19 of 19 killed (plus the extra form E14b killed). No survivor.

Notes on the mapping:
- E15: the code has one `marks` set that is never reduced; "not moved at the height change" is expressed as the closest equivalent, a reset of `marks` in `Advance` (then the mark of a key is lost at the height change).
- E16: the detector has its own height filter in `Observe` in addition to the node placement after step 3. A placement before step 3 alone is caught by that filter, so the mutant moves the call and removes the filter.
- E2 also gets caught by `TestEV_Detector_ProposalValidRoundDiffers` in the evidence package (not run; not needed).
