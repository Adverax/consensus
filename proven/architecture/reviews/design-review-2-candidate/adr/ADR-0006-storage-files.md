# ADR-0006: Storage files

Status: proposed
Revision: 2 (after design review 1; revision 1 is in `../reviews/design-review-1-candidate/adr/`)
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
Per node: `wal/<H>.wal` segments (C5); `blocks.log` (C5 framing, version header, fsync on each Append, directory fsync at creation); no `evidence.log`: Evidence is kept in memory, emitted in full in the `equivocation_detected` log event, and given through `GET /evidence`. The application state is rebuilt at start by replay from genesis. No migrations: a version mismatch refuses start.

## Consequences and verification
- Verification: file-store truncation tests; restart tests.
- Evidence is not kept after a restart. F-05 needs "keeps, logs, gives"; it does not need durability.

## Review and follow-up
Adversarial design review: recommended
Risks: —
POC: none.
