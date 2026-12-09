# Backend conventions: consensus

Status: draft
Profile revision / stack ADR: r2 / ADR-0001 (proposed)
Decision authority: the architect, in the limits of the standing delegation (Q-024); items that are expensive to change are in ADRs.

## API
- Contract C6 (`contracts.md`). Plain HTTP + JSON with `net/http` patterns.
- No version prefix: all consumers are in this repository and change together.
- Errors: RFC 9457 problem details. No pagination (Evidence lists are small).
- Transaction submission is idempotent: the mempool removes duplicates by transaction hash; a KV set is idempotent.
- No authentication: the API is reachable only from the local host (Q-022); the README marks it as a demo API.

## Data
- No database. Migrations: not applicable; a version byte in each file header gives fail-fast.
- Time: no wall-clock time in blocks; durations are `time.Duration`; the sim uses virtual time.
- Money, decimals, tenants: not applicable.
- Deletion: delete the data directory.

## Asynchronous work
- No queues. One event loop per node.
- Goroutines only in the real-runtime packages (`transport`, `runtime`, `api`, `cmd/*`) and in `internal/sim/runner` (one goroutine per seed). Channels are bounded; outbound sends drop on overflow (the fault model permits loss).

## Configuration and secrets
- Flags plus `genesis.json` (C9), validated at start (fail fast).
- Key file mode 0600. No secret environment variables. No keys in the repository.

## Observability
- `log/slog` JSON to stderr. Fixed keys: `node`, `height`, `round`, `step`, `event`, `validator`.
- Named events: `decided`, `equivocation_detected`, `invalid_message`, `sync_started`, `sync_done`, `partition_stall`.
- Never log keys. Sim logs carry virtual time. The logger is injected per node and per seed; no package-level default logger. Metrics and tracing: not applicable. `/status` is the health check.

## Integrations
- None. Adapters: transport, storage, clock.

## Code rules
- The ban list of ADR-0002 (revision 3) applies; ADR-0002 is the authority. The determinism test is the oracle for map-order faults.
- Wrap errors with `%w`. Panic only on programmer invariants, never on input.

## Change history
- 2026-12-09 — draft from the stage 2 skeleton check.
- 2026-12-09 — aligned with ADR-0002 r3 (R2-11).
