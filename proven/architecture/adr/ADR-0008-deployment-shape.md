# ADR-0008: Deployment shape: local processes and docker-compose, no hosting

Status: accepted
Revision: 2 (named volumes per node, design review 6 R6-10)
Date: 2026-12-09
Task / contract revision: stage 2 skeleton check, profile r2
Decision authority / approval: owner, Q-050 (OQ-28, 2026-12-09; content in `proven/architecture/reviews/owner-package-manifest.txt`)
Related requirements / constraints: Q-015, NG-07, NFR-09
Related ADRs / supersedes / superseded by: ADR-0001

## Context and problem
The product is not operated as a service. The demo must run with one command (TZ §9.4).

## Considered alternatives
SAAM evaluation: Not necessary: there are no hosting candidates.
- Local processes and docker-compose, no hosting (selected).
- Any hosting: no requirement, costs money and operations.

## Decision and rationale
`make demo` (4 local processes) and docker-compose with one named volume per node (not bind mounts) (R6-10); no hosting; no staging or production. CI only if the owner enables it.

## Consequences and verification
- Verification: demo-smoke and compose-smoke.

## Review and follow-up
Adversarial design review: recommended (owner ADR)
Risks: —
POC: none.
Review record: `proven/architecture/reviews/design-review-1.md`, `design-review-2.md`. Review 1: PASS. Review 2: PASS (not changed).
Review record update: design review 6 (R6-10 note) and review 7: PASS.
