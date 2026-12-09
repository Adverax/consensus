# ADR-0002: Execution model: deterministic reactive node

Status: proposed
Revision: 1
Date: 2026-12-09
Task / contract revision: stage 2 skeleton check, profile r2
Decision authority / approval: pending — the owner, after the adversarial design review (Q-039)
Related requirements / constraints: NFR-03, NFR-05, PC-05, PC-06, S-04, S-06
Related ADRs / supersedes / superseded by: ADR-0003, ADR-0005, ADR-0007

## Context and problem
The TZ promises that one seed gives one run (NFR-03) and that the core knows no network and no timers (PC-05, PC-06). Go goroutines, map order and the wall clock are not deterministic (RISK-01).

## Considered alternatives
SAAM evaluation: `proven/architecture/saam-skeleton.md`, candidates A, B, C.
- A: pure core + single-threaded node + sim runtime on one goroutine with a virtual clock (selected).
- B: goroutine-per-node actors with an injected clock and a deterministic scheduler.
- C: reactor/service model with an event bus.

## Decision and rationale
Candidate A, contracts C1 and C2. Rules, enforced by an architecture test with `go/parser`: no `go` statements, `time.Now`, global random source or order-dependent map iteration in `consensus`, `node`, `app`, `sim`. The sim writes a canonical event log with a SHA-256 digest. The repeat guarantee covers the same Go version and the same commit.

## Consequences and verification
- One node code path for the sim and the demo. Seeds run in parallel; each seed is single-threaded (NFR-04 measured in the walking skeleton, RISK-12).
- Verification: architecture test; determinism test (same seed twice → same digest).

## Review and follow-up
Adversarial design review: required (high impact, hard to change)
Risks: RISK-01 (reduced when accepted), RISK-11, RISK-12
POC: none.
