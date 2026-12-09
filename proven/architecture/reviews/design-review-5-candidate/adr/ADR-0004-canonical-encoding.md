# ADR-0004: Canonical encoding of signed messages and wire frames

Status: proposed
Revision: 4 (after design review 3, coordinator adjudication; earlier revisions in `../reviews/design-review-{1,2,3}-candidate/adr/`)
Date: 2026-12-09
Task / contract revision: stage 2 skeleton check, profile r2; commit certificate wording per profile r3 (pending OQ-29)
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
- Revision 3: the C10 header has no `Proposer` field (not used, R2-09); `Valid` binds the body to the header (TxsHash, LastCommitHash) and checks LastCommit of H−1 against PrevHash; the height-1 LastCommit has one empty encoding (R2-02); C4 permits a BlockResponse on the inbound connection that carried the request (R2-01).

## Review and follow-up
Adversarial design review: required for C3
Risks: DR-4
POC: none.
Review record: `proven/architecture/reviews/design-review-1.md`, `design-review-2.md`. Review 1: CHANGES_REQUIRED (DRV-07, 08, 12, 13). Review 2: CHANGES_REQUIRED (R2-01, R2-02, R2-09). Repairs in revision 3; review 3 pending.
- Revision 4: `Network.Reply(conn, frame)` port (R3-04); explicit height-1 LastCommit rule and decoder rule (R3-06); ChainID check in `Valid` (R3-07).
