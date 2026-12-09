# ADR-0006: Storage files

Status: proposed
Revision: 1
Date: 2026-12-09
Task / contract revision: stage 2 skeleton check, profile r2
Decision authority / approval: pending — standing delegation (Q-024): the coordinator can accept as `accepted (delegated)` with a RAT row, after the review
Related requirements / constraints: PC-11, NG-07
Related ADRs / supersedes / superseded by: ADR-0001, ADR-0005

## Context and problem
Nodes keep WAL, blocks and Evidence on disk. Data is small (NG-07).

## Considered alternatives
SAAM evaluation: Not necessary: reversible.
- Framed files per node, app state rebuilt by replay (selected).
- Application state snapshots: more code, no requirement.

## Decision and rationale
Per node: `wal.log`, `blocks.log`, `evidence.log` with C5 framing and a version header. The application state is rebuilt at start by replay from genesis. No migrations: a version mismatch refuses start.

## Consequences and verification
- Verification: file-store truncation tests; restart tests.

## Review and follow-up
Adversarial design review: recommended
Risks: —
POC: none.
