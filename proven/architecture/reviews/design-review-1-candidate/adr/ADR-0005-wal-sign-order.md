# ADR-0005: WAL, sign order and durable consensus state

Status: proposed
Revision: 1
Date: 2026-12-09
Task / contract revision: stage 2 skeleton check, profile r2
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

## Decision and rationale
Option (b), contract C5: append SignIntent{signBytes, Snapshot}, sync, sign, send. Recovery restores the last snapshot; a torn tail is truncated; a bad CRC not at the tail refuses start. The sign guard refuses lower (H, R, step) and different bytes for the same (H, R, step).

## Consequences and verification
- Verification: sim crash at each effect boundary and each write offset; invariant "no honest equivocation"; lock restored after restart (T-15, T-16).
- Limit: a `kill -9` test does not show power-loss durability. The coordinator verifies `os.File.Sync` semantics on macOS and Docker volumes and records the limit.

## Review and follow-up
Adversarial design review: required (high impact)
Risks: RISK-10 (reduced when accepted)
POC: none.
