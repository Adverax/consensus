# ADR-0006: Storage files

Status: proposed
Revision: 6 (repairs of design review 6; earlier revisions in `../reviews/` candidates)
Date: 2026-12-09
Task / contract revision: stage 2 skeleton check, profile r2
Decision authority / approval: pending — the owner (OQ-28), because "Evidence in memory only" narrows Q-010
Related requirements / constraints: PC-11, NG-07
Related ADRs / supersedes / superseded by: ADR-0001, ADR-0005

## Context and problem
Nodes keep WAL, blocks and Evidence on disk. Data is small (NG-07).

## Considered alternatives
SAAM evaluation: Not necessary: reversible.
- Framed files per node, app state rebuilt by replay (selected).
- Application state snapshots: more code, no requirement.
- `blocks.log` append + fsync with torn-tail truncation (revision 4): rejected — a torn tail after a power loss can look like a complete bad record (lockout); truncation of any damaged tail is safe only for a block whose `Append` never returned, not for a confirmed block damaged later (segment h already removed); the node cannot tell the cases apart.
- Rewrite all of `blocks.log` for each block: rejected — cost grows with the chain.
- One block per file with `WriteAtomic`: selected.

## Decision and rationale
Per node: `wal/<H>.wal` segments (C5); `blocks/<H>.blk` block files (C5, atomic, trailer CRC); no `evidence.log`: Evidence is kept in memory, emitted in full in the `equivocation_detected` log event, and given through `GET /evidence`. Application state is rebuilt by replay of blocks 1..B. A version mismatch refuses the start.

## Consequences and verification
- Evidence is not kept after a restart. F-05 needs "keeps, logs, gives"; durability across restarts is an owner decision (OQ-28).
- Block recovery: delete temps; sync the `blocks/` directory before B is computed (R6-01); B = the contiguous valid files; any damaged file, or a file after a gap, makes `Height()` return an error and refuses the start (R6-06; RISK-16 runbook). One file per block; the count is small (NG-07).

## Review and follow-up
Adversarial design review: recommended
Risks: —
POC: none.
Review record: `design-review-1.md` … `design-review-6.md`. Review 6: CHANGES_REQUIRED (R6-01, R6-06). Revision 6: review 7 pending.
