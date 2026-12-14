# CLAUDE.md

This file guides Claude Code (claude.ai/code) in this repository.

## Project

A BFT consensus node in Go (module `github.com/adverax/consensus`), standard library only (no `go.sum`, no `require` line; `make stdlib-guard` enforces this). Design, contracts and decisions are in `proven/architecture/` (`contracts.md`, `adr/`, `backend-conventions.md`, `threat-model.md`). The contracts C1-C4 and C10 are frozen: do not change them without a new contract revision. `proven/` belongs to the coordinator; `docs/description.md` is a private owner file.

## Commands

- Build: `make build` (or `go build ./...`).
- Tests: `go test -race ./...` (`make test`); on Linux in the pinned golang container: `make test-linux`.
- Static checks and security baseline: `make check` (gofmt, vet, staticcheck, stdlib guard), `make vuln`, `make secrets`. `make tools` installs the pinned tool versions.
- Fuzz: `make fuzz FUZZTIME=30s`.
- Simulation: `go run -buildvcs=true ./cmd/sim -seed 42`, `go run -buildvcs=true ./cmd/sim -mode quick|full [-seeds k] [-base n]` (`-buildvcs=true` stamps the commit into the repeat line) (`make sim-full`). `-seed` runs `happy` by default; a mode run without `-scenario` runs the scenario `mix` (each seed selects a fault category) and prints a summary before its last line. Exit codes: 0 pass, 1 invariant failure, 2 usage or internal error.
- Local cluster: `make demo` (4 processes on 127.0.0.1, keys in the ignored `.demo/`, status on `127.0.0.1:27000..27003/status`). End-to-end checks: `make demo-smoke`, `make compose-smoke` (needs Docker; the e2e tests have the build tag `e2e`).
- File system check (ADR-0005) on a Docker named volume: `make fscheck`.
- Keys and genesis: `consensusctl keygen --n <n> --out <dir>`. Never commit keys or demo data.

## Architecture

Layering (ADR-0003, enforced by `internal/archtest`): `types` <- domain packages (`consensus`, `chain`, `app`, `wal`, ...) <- `node` <- runtimes (`runtime`, `transport`, `api`, `sim`) <- `cmd/*`. The core has no goroutines, no time and no I/O (C1 inv. 1). The node has no goroutines and no wall-clock time, and it reaches the clock, the network, the timers, the WAL and the other C2 dependencies only through its ports (C2, ADR-0002); `go` statements are only in `transport`, `runtime`, `api`, `cmd/*` and `sim/runner`. `cmd/node` must not depend on `internal/byzantine`.
