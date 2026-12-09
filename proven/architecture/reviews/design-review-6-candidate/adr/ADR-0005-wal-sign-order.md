# ADR-0005: WAL, sign order and durable consensus state

Status: proposed
Revision: 6 (after design review 5, coordinator adjudication; earlier revisions in `../reviews/design-review-{1,2,3,4,5}-candidate/adr/`)
Date: 2026-12-09
Task / contract revision: stage 2 skeleton check, profile r2; commit certificate wording per profile r3 (pending OQ-29)
Decision authority / approval: pending — the owner, after the adversarial design review (Q-039)
Related requirements / constraints: F-09, S-06, S-F6, T-14, T-15, T-16
Related ADRs / supersedes / superseded by: ADR-0004, ADR-0006

## Context and problem
An honest validator must not sign a conflicting message after a crash, and must keep its lock (RISK-10).

## Considered alternatives
SAAM evaluation: Not necessary: no candidate difference.
- (a) Sign guard only (last signed H/R/step): loses the lock (counterexample DR-2).
- (b) SignIntent with a consensus snapshot before each signature (selected).
- (c) Full input-replay WAL: more code and more replay time.
- (d) A `HeightDone` WAL record: rejected. It is a second height marker that can disagree with the block store. The block store height is the one marker (C5 crash table).

## Decision and rationale
- Option (b), contracts C5 and C2: one WAL segment per height; SignIntent{signBytes, Snap, ProposalBlock} is appended and synced before each signature; the snapshot is the one directly after the transition that made the action; the snapshot holds full blocks for the locked and valid values.
- Commit order: Decide → BlockStore.Append (durable) → App.Apply → WAL.Open(H+1) → StartHeight.
- Restart: start at B+1 (B = block store height); restore the snapshot of segment B+1 if it exists; a segment above B+1 refuses the start; `New(restored)` returns the timeout of the restored step and never calls `GetValue`; re-sign the own messages of segment B+1 (identical signatures) and feed them back to the core; no round is lost.
- The directory is fsynced when a segment or the block file is created.
- Revision 6: restart always fsyncs segment B+1 after `Recover` and before re-signature (R5-01); recovery order and framing rules (`len` minimum, zero region test first, zero header) (R5-02); guard rule order (1) before (2), (3), and no second append for an identical intent (R5-06). Fault model: process crashes covered and tested; power loss and OS crash handled with the same fsyncs but not provable by tests; residual RISK-16 for the owner (OQ-31).
- Revision 5: the guard records each intent when it passes, before `Append`; an error of `Append`, `Sync`, `Open` or `Recover` stops the node (fail-stop); at restart the loaded SignIntents are the guard state for all rules; restart re-signature goes through the guard without a new `Append`; `WAL.Recover(h)` truncates only an incomplete or zero-filled tail and fsyncs; a complete non-zero record with a bad CRC refuses the start (R4-01, R4-04; RISK-16).
- Revision 4: the sign guard runs before `WAL.Append`, so a refused intent is never logged and the restored snapshot is always a guarded one (R3-02); restart runs segment recovery (torn tail only) before the open for append (R3-03).
- Revision 3: restart opens segment B+1 if it is missing, and opens an existing segment for append without truncation; a short header with no records is created again (R2-04). The sign guard first permits sign bytes identical to any logged SignIntent of the segment; a refusal gives no signature, logs an error and continues (R2-05). `blocks.log` truncates a torn tail and refuses a bad CRC that is not at the tail; C5 has crash rows for Append, Open, DropBelow and a second crash (R2-10).

## Consequences and verification
- Crash at each point of the C5 crash table and at each write offset. After restart, check: no honest equivocation in the full run; lock and valid value restored, the next prevote obeys the lock (T-16); start height = B+1; a segment above B+1 refuses the start.
- Limit: a `kill -9` test does not show power-loss durability. The coordinator verifies `os.File.Sync` semantics on macOS and on Docker volumes, and records the limit.

## Review and follow-up
Adversarial design review: required (high impact)
Risks: RISK-10 (medium until the wal-signguard crash evidence), RISK-14
POC: none.
Review record: `proven/architecture/reviews/design-review-1.md`, `design-review-2.md`. Reviews 1–5: CHANGES_REQUIRED (DRV-02, 03; R2-04, 05, 10; R3-02, 03; R4-01, 04, 05; R5-01..06). Repairs in revision 6; review 6 pending.
