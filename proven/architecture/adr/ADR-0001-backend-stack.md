# ADR-0001: Backend stack: Go standard library only, file storage

Status: accepted
Revision: 1
Date: 2026-12-09
Task / contract revision: stage 2 skeleton check, profile r2
Decision authority / approval: owner, Q-050 (OQ-28, 2026-12-09; content in `proven/architecture/reviews/owner-package-manifest.txt`)
Related requirements / constraints: PC-01, PC-03, PC-04, PC-13, NFR-09
Related ADRs / supersedes / superseded by: ADR-0006, ADR-0008

## Context and problem
The profile fixes Go (PC-01), stdlib ed25519 (PC-03), no consensus libraries (PC-04) and stdlib-only product code (PC-13). The project needs storage for WAL, blocks and Evidence, an HTTP API, structured logs and a container image for the demo.

## Considered alternatives
SAAM evaluation: `proven/architecture/saam-skeleton.md` (all candidates use the same stack).
- Stdlib only with append-only framed files (selected).
- Stdlib plus an embedded database: a new dependency (reserved for the owner); gives nothing that the demo needs.
- Stdlib with gob or JSON storage: not canonical, weak crash framing.

## Decision and rationale
- Go, latest stable release; the `go` directive equals the release at the walking skeleton (the coordinator verifies with `go version`).
- Standard library only: `net/http`, `log/slog`, `crypto/ed25519`, `crypto/sha256`, `hash/crc32`, `math/rand/v2`.
- No database (ADR-0006), no framework. Make for commands.
- Docker: pinned `golang` builder image, `scratch` runtime image with a static binary. The owner confirms these base images with this ADR.

## Consequences and verification
- No dependency vulnerabilities except the stdlib; govulncheck covers the stdlib.
- The project writes its own codec and storage (more code; easy to fuzz).
- Verification: stdlib guard check in `make check`; no `go.sum` file.

## Review and follow-up
Adversarial design review: required (high impact, owner ADR)
Risks: —
POC: none.
Review record: `proven/architecture/reviews/design-review-1.md`, `design-review-2.md`. Review 1: PASS. Review 2: PASS (not changed).
