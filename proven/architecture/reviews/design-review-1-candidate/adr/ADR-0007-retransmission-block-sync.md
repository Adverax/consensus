# ADR-0007: Retransmission and block sync trigger

Status: proposed
Revision: 1
Date: 2026-12-09
Task / contract revision: stage 2 skeleton check, profile r2
Decision authority / approval: pending — standing delegation (Q-024): the coordinator can accept as `accepted (delegated)` with a RAT row, after the review
Related requirements / constraints: F-20, F-22, NFR-02, T-09, T-13
Related ADRs / supersedes / superseded by: ADR-0002

## Context and problem
Losses can occur after GST (Q-008); a validator that is behind must catch up (F-20, also without a crash).

## Considered alternatives
SAAM evaluation: Not necessary: no candidate difference.
- Sync trigger on f+1 validators at a higher height: fails liveness (counterexample DR-1).
- Trigger on one verified message of a higher height (selected).

## Decision and rationale
- F-22: a `RetransmitTick` through the Timers port; each tick resends the own signed messages of the current height (also the own proposal) and `KnownVotes()`. The period is configured; the retransmission task sets the value. F-22 does not relay proposals of other validators.
- F-20: one verified message from a validator with a higher height triggers sync; restart uses the same rule. One outstanding request; timeout; rotate to the next validator.
- A proposal that a Byzantine proposer withholds: Algorithm 1 timeouts and the validValue re-proposal by a later honest proposer cover liveness; if others decide, block sync covers it.

## Consequences and verification
- Verification: sim scenarios (lost decision without crash; silent sync peer); T-12, T-13 tests.

## Review and follow-up
Adversarial design review: recommended (liveness reasoning)
Risks: RISK-02, RISK-12
POC: none.
