# ADR-0007: Retransmission and block sync trigger

Status: proposed
Revision: 4 (after design review 3, coordinator adjudication; earlier revisions in `../reviews/design-review-{1,2,3}-candidate/adr/`)
Date: 2026-12-09
Task / contract revision: stage 2 skeleton check, profile r2; commit certificate wording per profile r3 (pending OQ-29)
Decision authority / approval: pending — the owner (coordinator recommendation: the decision is safety-relevant; OQ-28)
Related requirements / constraints: F-20, F-22, NFR-02, T-09, T-13
Related ADRs / supersedes / superseded by: ADR-0002

## Context and problem
Losses can occur after GST (Q-008); a validator that is behind must catch up (F-20, also without a crash).

## Considered alternatives
SAAM evaluation: not necessary (no candidate difference).
- Trigger after f+1 validators at a higher height: rejected (DR-1).
- Immediate sync on any h+1 message: rejected; sync at almost each height and two competing commit paths (DRV-04).
- Push catch-up (answer a lower-height message with block + commit, CometBFT style): rejected; a replayed old message makes the node send a full block each time, which needs a rate limit. F-20 says "fetches".
- Relay of the proposals of other validators: not required; F-22 does not include it, and L1–L4 are sufficient.
- Selected: the C2 retransmission, the h+1 buffer, triggers (a) and (b), and the rotation attempt.

## Decision and rationale
- Retransmission (F-22), the h+1 buffer, the sync triggers, the attempt protocol and the single commit path are as written in C2. Periods P and `SyncDelay` are configured; the retransmission and block-sync tasks set and measure them against NFR-04.
- Liveness conditions:
  - L1: `KnownVotes` contains the signed votes of all rounds ≤ the current round of the current height, own votes included (Algorithm 1 rules for prevotes at the valid round, precommits at the decision round, round skip).
  - L2: the own proposals of all rounds of the current height are sent again.
  - L3: each decided honest node answers BlockRequest for each stored height.
  - L4: h+1 messages are kept, so a node that commits late does not lose them.
- Proof sketch. After GST, each message between honest nodes arrives within Δ + P (L1, L2).
  - All honest nodes at one height: Algorithm 1 needs eventual delivery of honest messages plus the votes that support a valid round (L1). A round with an honest proposer and large enough timeouts decides.
  - A Byzantine proposer gives its proposal to only some honest nodes: rounds rotate to an honest proposer. If other honest nodes decide, the node that is behind gets h+1 messages, trigger (b) occurs, and L3 lets it fetch the block.
  - Honest nodes at different heights: lower nodes receive h+1 or higher messages through retransmission; trigger (a) or (b) occurs; one rotation reaches a decided honest node (L3).
- Safety of sync: `VerifyCommit` with the same-round rule (C10, DRV-01).
- Revision 3: a BlockResponse goes back on the connection that carried the request; the requester accepts it only on its outbound connection to the asked peer (R2-01, makes L3 work over TCP). Each authenticated h+1 message (also a duplicate or a dropped one) starts SyncDelay; a failed attempt starts it again while the buffer is not empty (R2-03). h+1 messages go to the Evidence detector at ingress (R2-06). Request timeouts carry the attempt ID and the height (R2-15).

## Consequences and verification
Sim tests: a lost decision without a crash; S-F3 with one silent node; a silent sync peer; a Byzantine vote at height h+10^9 (consensus continues; the attempt ends after one rotation); a Byzantine sync server with a mixed-round certificate (DRV-01 trace: rejected); Decide and sync responses at the same height (one apply only); T-12, T-13, T-32.
Additional sim tests (R2): the stall scenario (n = 4, one silent node, the first attempt loses all requests, more than M rounds at h+1) — the node catches up; a forged sync block with the real commit of a different block — rejected; equivocation through the h+1 buffer — Evidence made; TCP BlockRequest/BlockResponse with an impostor inbound connection — the attempt does not move.

## Review and follow-up
Adversarial design review: required (safety-relevant block acceptance and liveness reasoning)
Risks: RISK-02, RISK-12, RISK-13, RISK-15
POC: none.
Review record: `proven/architecture/reviews/design-review-1.md`, `design-review-2.md`. Review 1: CHANGES_REQUIRED (DRV-01, 04, 05, 09, 20). Review 2: CHANGES_REQUIRED (R2-01, R2-03, R2-06, R2-15). Repairs in revision 3; review 3 pending.
- Revision 4: responses only from the peer of the current outstanding request count (R3-08); first peer of trigger (b) defined (R3-09); BlockResponse through `Network.Reply` (R3-04); T-29 test text (R3-05).
