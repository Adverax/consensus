# ADR-0004: Canonical encoding of signed messages and wire frames

Status: proposed
Revision: 2 (after design review 1; revision 1 is in `../reviews/design-review-1-candidate/adr/`)
Date: 2026-12-09
Task / contract revision: stage 2 skeleton check, profile r2
Decision authority / approval: pending — the owner, after the adversarial design review (Q-039)
Related requirements / constraints: PC-11, F-04, F-05, T-02, T-03, T-07, T-08
Related ADRs / supersedes / superseded by: ADR-0005

## Context and problem
Signatures and Evidence need one byte encoding per value. A change of the sign bytes makes old Evidence and WAL files invalid.

## Considered alternatives
SAAM evaluation: Not necessary: no candidate difference.
- `encoding/json`: not canonical by specification.
- `encoding/gob`: stateful, not canonical.
- Custom fixed binary (selected).
- Move the wire freeze after chain-commit: rejected. The walking skeleton decides a block, so it needs a block hash. A later freeze makes tasks 2 and 6 do the work again.

## Decision and rationale
Custom binary encodings: sign bytes (C3), frames (C4), block, commit and genesis hash (C10). Round is u32 with the value ≤ 2^31−1; ValidRound is i32. Transactions are opaque at the chain level. JSON only for the HTTP API and the Evidence export, where the raw sign bytes travel inside.

## Consequences and verification
- Easy to fuzz and easy for third parties to verify.
- Verification: property tests (round trip, unique canonical encoding, bit-flip rejection); fuzz targets per decoder.
- The walking skeleton freezes C3, C4 and C10.
- A change of C3 or C10 makes old Evidence, WAL and block files invalid. No compatibility applies before the first release.
- Verification: round-trip, canonical-encoding and bit-flip properties for C3 and C10; fuzz targets for the block and commit decoders.

## Review and follow-up
Adversarial design review: required for C3
Risks: DR-4
POC: none.
