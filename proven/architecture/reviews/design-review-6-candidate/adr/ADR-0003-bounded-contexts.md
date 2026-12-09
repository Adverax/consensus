# ADR-0003: Bounded contexts and package layout

Status: accepted (delegated)
Revision: 2 (package list extended after design review 2, R2-11)
Date: 2026-12-09
Task / contract revision: stage 2 skeleton check, profile r2; commit certificate wording per profile r3 (pending OQ-29)
Decision authority / approval: coordinator under the standing delegation (Q-024), 2026-12-09, after design reviews 1 and 2 (RAT-06, pending ratification)
Related requirements / constraints: PC-11, PC-14, T-27
Related ADRs / supersedes / superseded by: ADR-0002

## Context and problem
PC-14 requires DDD; PC-11 delegates the package layout to the architect.

## Considered alternatives
SAAM evaluation: Not necessary: a reversible layout choice.
- Context packages (selected).
- One flat package: weak boundaries for PC-14.

## Decision and rationale
`cmd/{node,byznode,consensusctl,sim}`, `internal/{types,consensus,chain,app,mempool,evidence,wal,node,transport,runtime,sim,sim/runner,byzantine,api}`, `e2e/`. Dependency direction: `types` ← domain packages ← `node` ← runtimes and `cmd`. `internal/byzantine` is imported only by `internal/sim` and `cmd/byznode`.

## Consequences and verification
- Verification: architecture test (import allowlist; `go list -deps ./cmd/node` does not contain `internal/byzantine`).

## Review and follow-up
Adversarial design review: recommended
Risks: —
POC: none.
Review record: `proven/architecture/reviews/design-review-1.md`, `design-review-2.md`. Review 1: PASS. Review 2: PASS (note R2-11, packages added).
