# ADR-0002: Execution model: deterministic reactive node

Status: accepted
Revision: 4 (after design review 3, coordinator adjudication; earlier revisions in `../reviews/design-review-{1,2,3}-candidate/adr/`)
Date: 2026-12-09
Task / contract revision: stage 2 skeleton check, profile r2; commit certificate wording per profile r3 (pending OQ-29)
Decision authority / approval: owner, Q-050 (OQ-28, 2026-12-09; content in `proven/architecture/reviews/owner-package-manifest.txt`)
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
Candidate A, contracts C1 and C2. The sim writes a canonical event log with a SHA-256 digest. The repeat guarantee covers the same Go version and the same commit.
- The architecture test (`go/parser`) bans these items in `consensus`, `node`, `app`, `chain`, `evidence`, `mempool`, `wal` and `sim` (except `sim/runner`): `go` statements; wall-clock and timer functions of `time` (`Now`, `Since`, `Until`, `After`, `AfterFunc`, `Sleep`, `NewTimer`, `NewTicker`, `Tick`); `crypto/rand` (also `ed25519.GenerateKey(nil)`); the global random source; the package-level `slog` default logger (a logger is injected per node and per seed); package-level `var` declarations other than error values and read-only tables (R2-11).
- `go` statements are permitted only in `internal/sim/runner` (one goroutine per seed) and in the real-runtime packages (`transport`, `runtime`, `api`, `cmd/*`).
- Go randomizes map order on each iteration. Thus the determinism test (the same seed two times in one process) is the oracle for map-order faults.
- The digest content is defined in contract C8.

## Consequences and verification
- One node code path for the sim and the demo. Seeds run in parallel; each seed is single-threaded (NFR-04 measured in the walking skeleton, RISK-12).
- Verification: architecture test; determinism test (same seed twice → same digest).
- A seed is reproducible only with the same commit and Go version. Quick mode uses random seeds (NFR-04); the fixed-seed subsets give a stable smoke set.

## Review and follow-up
Adversarial design review: required (high impact, hard to change)
Risks: RISK-01 (medium until the walking-skeleton determinism evidence), RISK-11, RISK-12
POC: none.
Review record: `proven/architecture/reviews/design-review-1.md`, `design-review-2.md`. Review 1: CHANGES_REQUIRED (DRV-14). Review 2: CHANGES_REQUIRED (minor). Reviews 3: CHANGES_REQUIRED (R3-01). Reviews 4 and 5: PASS.
- Revision 4: C1 inv. 7, 10, 11 — a core made by `New(nil)` accepts the first StartHeight for any H ≥ 1 (R3-01).
