# Explanation check (explanation.md against code commit 9983be4)

Method: the working tree code equals 9983be4 (`git diff --stat 9983be4 HEAD -- . ':!proven'` is empty). Lines read with Read and `sed -n`. Test names checked with `git grep` on 9983be4.

## File:line references

| Reference | Result |
|---|---|
| `internal/node/node.go:385-398` (placement; `key.h < cur` at 387, `key.h > cur+1` at 389, `n.detect` at 393) | OK |
| `node.go:405-430` (`detect`) | OK (the function ends at 431) |
| `internal/evidence/evidence.go:120-150` (`Observe`) | OK |
| `evidence.go:58` (`Conflict`) | OK |
| `evidence.go:126-128` and `:147` (`marks` check and set) | OK |
| `evidence.go:104-115` (`Advance`) | OK |
| `evidence.go:154-176` (`keepBounded`) | OK |
| `evidence.go:182-188` (`List`) | OK |
| `node.go:436` (`Evidence`), `:439` (`EvidenceCount`) | OK |
| `internal/runtime/runtime.go:249-257` (`publishEvidence`, with its comment) | OK |
| `runtime.go:259-265` (`Evidence` copy for the API) | OK (function ends at 268) |
| `internal/api/api.go:57-68` (`GET /evidence`) | OK (handler starts at 57; it ends at 70, the `Write` call is at 69) |
| `node.go:429` (Warn `equivocation_detected`) | OK |
| `internal/evidence/codec.go:70-95` (`MarshalJSON`) | OK (starts at 70; `EncodeList` comment at 96) |
| `node.go:672` (`n.det.Advance(d.H + 1)`) | OK |
| `internal/evidence/verify.go:38-70` (`Verify`) | OK (starts at 38; file has 70 lines) |
| `codec.go:114-122` (`Read`, `MaxSize+1`; `MaxSize` is 64 << 10 at line 16) | OK |
| `codec.go:142-182` (`object`) | OK |
| `codec.go:184-222` (`str`, `uint`) | OK |
| `codec.go:224-231` (`lowerHex`) | OK |
| `codec.go:233-255` (`message`, 64-byte signature) | OK |
| `codec.go:257-311` (`decodeObject`) | OK |
| `cmd/consensusctl/evidence.go` (no line numbers; `evidenceCmd` at 22, `invalid` at 66) | OK |

WRONG references: none.

## Test and fuzz names (all found in 9983be4)

TestEV_AC01_EquivocationAtTheCurrentHeightMakesOneEvidence, TestEV_AC02_NoEvidenceCases, TestEV_AC15_SameSignBytesOtherSignatureMakeNoEvidence, TestEV_AC03_OneEvidencePerKey, TestEV_AC04_EquivocationAtHeightPlusOne, TestEV_AC06a_EmptyList, TestEV_AC06b_TwoObjectsInSourceOrder, TestEV_AC06_SourceErrorGivesProblem, TestEV_AC07_RuntimeMakesVerifiableEvidenceOverTCP, TestEV_AC11_LogLineThroughTheJSONHandler, TestEV_AC05a_DetectionChangesNothingElse, TestEV_AC05c_CommitRemovesTheRecordsOfTheOldHeight, TestEV_AC16_PropertyRandomSequences, TestEV_AC10_NoFalseDetectionInRuns, TestEV_AC08_VerifyFiles, TestEV_AC08_UsageAndFileErrors, TestEV_Codec_StrictDecoder, TestEV_AC08_DecoderReadsNotMoreThanLimitPlusOne: all OK.
FuzzEvidenceFile: OK (`cmd/consensusctl/evidence_test.go:295`).

Not checked by this note: the mutant IDs E1..E19 and the files `evidence/mutants/mutants.md`, `evidence/AC05b-*.txt` (not a file:line or test-name reference); the statements of behavior (for example "null refused").
