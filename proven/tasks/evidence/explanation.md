# Explanation note: evidence (R-09, AC-13)

Writer: coordinator (Q-088, A-08). Candidate: code commit 9983be4. Contract: goal r3; contracts.md r19 (C2 steps 4 and 5, C6, C7).

This note maps each rule of R-01..R-07 to the code and to the tests. Test names start with `TestEV_`. Mutant IDs (E1..E19) refer to goal A-06 and to `evidence/mutants/mutants.md`.

## R-01 Detection at ingress (C2 steps 2–5)
- Placement. `internal/node/node.go:385-398`: the node calls `detect` after step 3 (`key.h < cur` returns) and after step 6 (`key.h > cur+1` returns). Steps 1 and 2 (frame decode, chain ID, signature, block hash and height) return earlier in `ingress`. Thus a message that fails steps 1–3 or 6 never reaches the detector.
- Observation. `node.go:405-430` (`detect`): the node gives the detector the validator, kind, height, round, the C3 sign bytes and the signature. It gives no proposal block.
- Rule. `internal/evidence/evidence.go:120-150` (`Observe`): the key is (validator, H, R, kind). The first message of a key is kept. A later message with other sign bytes makes Evidence with a = kept and b = new. `Conflict` (`evidence.go:58`) is the one comparison: canonical sign bytes not equal. The verifier uses the same function.
- Tests: `TestEV_AC01_EquivocationAtTheCurrentHeightMakesOneEvidence` (cases a–d: prevote, precommit nil, proposal Value, proposal ValidRound); `TestEV_AC02_NoEvidenceCases` (cases a–k: same frame, other kind, round, height, validator, bad signature, foreign key, T-33 block mismatch, block height, chain ID, H < h, H ≥ h+2); `TestEV_AC15_SameSignBytesOtherSignatureMakeNoEvidence`. Mutants E1, E2, E7, E16, E18.

## R-02 One Evidence per key
- Code: `evidence.go:126-128` and `:147`. The `marks` set is checked before each comparison. The set is never reduced: `Advance` (`:104-115`) and `keepBounded` (`:154-176`) do not touch it.
- Tests: `TestEV_AC03_OneEvidencePerKey`; `TestEV_AC04_EquivocationAtHeightPlusOne` cases (d) and (e). Mutants E3, E15, E17.

## R-03 Memory list, read without a race, `GET /evidence`
- Node: `evidence.go:182-188` (`List`, deep copy); `node.go:436` (`Evidence`) and `:439` (`EvidenceCount`).
- Runtime: `internal/runtime/runtime.go:249-257` (`publishEvidence`) stores a new immutable snapshot only when the count changes. `runtime.go:259-268` gives a copy to the API goroutine (ADR-0002).
- API: `internal/api/api.go:57-70`: `GET /evidence` gives the C7 array from `evidence.EncodeList`; `[]` for an empty list.
- Tests: `TestEV_AC06a_EmptyList`, `TestEV_AC06b_TwoObjectsInSourceOrder`, `TestEV_AC06_SourceErrorGivesProblem` (`internal/api`); `TestEV_AC07_RuntimeMakesVerifiableEvidenceOverTCP` (`internal/runtime`, real TCP, under `-race`).

## R-04 Log line `equivocation_detected`
- Code: `node.go:429`: one Warn line per new Evidence, with the attributes `event` = `equivocation_detected`, `node` and `evidence`. `Evidence.MarshalJSON` (`internal/evidence/codec.go:70-95`) makes the attribute a JSON object in the JSON handler.
- Tests: `TestEV_AC11_LogLineThroughTheJSONHandler` (fields, hex values, no key material); `TestEV_AC01_…` (one line per case); `TestEV_AC07_…` (log line and key scan).

## R-05 Detection only observes; state removal and h+1 bound
- Code: `detect` writes only to the detector and the log. `Advance` (`evidence.go:104-115`), called from the commit path (`node.go:672`), removes the state below the new height and moves the h+1 messages to the current height. `keepBounded` (`evidence.go:154-176`) keeps not more than M lowest rounds per validator at h+1 and removes the highest round first (A-03).
- Tests: `TestEV_AC05a_DetectionChangesNothingElse` (core inputs, actions, frames and timers equal with the `noDetect` hook); `TestEV_AC05c_CommitRemovesTheRecordsOfTheOldHeight`; `TestEV_AC04_…` cases (a)–(c); `TestEV_AC16_PropertyRandomSequences` (200 sequences, equal core inputs and buffer contents); `TestEV_AC10_NoFalseDetectionInRuns` (sim, 0 Evidence, also across crashes). AC-05 (b): the event digests of 6 configurations × 10 fixed seeds are equal at the base f577141 and at the candidate (`evidence/AC05b-*.txt`, run AC05b-digest-compare). Mutants E4, E5, E6, E12.

## R-06 Offline verifier
- Code: `internal/evidence/verify.go:38-70` (`Verify`): checks in the AC-08 order `sign-bytes`, `same-key`, `fields`, `chain`, `validator`, `equal`, `signature-a`, `signature-b`. `cmd/consensusctl/evidence.go`: argument parse, genesis load (exit 2), `size` and `json` checks through `evidence.Read`, result line and exit code (A-02).
- Tests: `TestEV_AC08_VerifyFiles` (valid files of each kind; variants 1–14 with the expected check names); `TestEV_AC08_UsageAndFileErrors` (exit 2 cases). Mutants E8, E9, E10, E11.

## R-07 Strict decoder
- Code: `internal/evidence/codec.go:114-122` (`Read`: reads not more than `MaxSize` + 1 bytes, 64 KiB); `:142-182` (`object`: unknown, missing, duplicate and case-folded keys refused); `:184-222` (strings, plain non-negative integers, `null` refused); `:224-231` (lowercase hex only); `:233-255` (64-byte signature); `:257-311` (`decodeObject`: one value only).
- Tests: `TestEV_Codec_StrictDecoder`; `TestEV_AC08_DecoderReadsNotMoreThanLimitPlusOne` (counting reader of 1 GiB); `TestEV_AC08_VerifyFiles` variants 12–14; fuzz target `FuzzEvidenceFile` (`cmd/consensusctl`, R-08, round trip). Mutants E13, E14, E19.

## Known limits (review round 1)
- T-07 and DR-4: the verifier and the detector compare raw C3 sign bytes. This equals a comparison of decoded values because the C3 decoder accepts one encoding only (fixed widths, flag 0 or 1, no trailing bytes). `FuzzDecodeSignBytes` (`internal/types/fuzz_test.go`) asserts encode(decode(b)) = b. A change of C3 must keep this property (EV-S1-01, EV-R1-03).
- Number ranges: the decoder refuses `validator_index` above 65535 and `round` above `types.MaxRound` with the `json` check. The next C7 revision states this (EV-R1-02).
- The `--genesis` file is the trust anchor of the verifier. Use a genesis file from a trusted source (EV-S1-04).
