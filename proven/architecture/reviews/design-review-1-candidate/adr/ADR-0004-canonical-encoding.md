# ADR-0004: Canonical encoding of signed messages and wire frames

Status: proposed
Revision: 1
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

## Decision and rationale
Custom binary sign bytes (contract C3) and frames (C4). JSON only for the HTTP API and the Evidence export, where the raw sign bytes travel inside.

## Consequences and verification
- Easy to fuzz and easy for third parties to verify.
- Verification: property tests (round trip, unique canonical encoding, bit-flip rejection); fuzz targets per decoder.

## Review and follow-up
Adversarial design review: required for C3
Risks: DR-4
POC: none.
