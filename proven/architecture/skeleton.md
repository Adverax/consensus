# Architecture skeleton

Status: draft revision 3 (after design review 2; waits for owner decisions)
Date: 2026-12-09
Profile revision checked: r2. Author: proven:architect; recorded by the coordinator.
Related: `saam-skeleton.md`, `contracts.md`, `threat-model.md`, `backend-conventions.md`, ADR-0001..ADR-0008.

## Recommended candidate
Candidate A (SAAM): pure consensus core; single-threaded node behind synchronous and asynchronous ports; one sim runtime (one goroutine, virtual clock, seeded event queue) and one real runtime (event loop per process, TCP, HTTP). Bounded contexts: see `saam-skeleton.md`.

## NFR and constraint coverage (candidate A)
| Item | Decision that satisfies it | Feasibility | Residual |
|---|---|---|---|
| S-01, F-16, F-17, PC-09 | README and design doc tasks; diagram from the candidate | yes | — |
| S-02, F-11, F-15, NFR-07 | Real runtime, C4, `make demo`, compose, separate `cmd/byznode`, slog detection events | yes | RISK-11 |
| S-03, F-12, S-F1..S-F6 | Byzantine actors on the Network port; named sim scenarios; F-13 invariants | yes | — |
| S-04, F-10, F-14, NFR-03 | ADR-0002 r2, C8 digest, architecture test | yes by analysis | RISK-01 (medium until the walking-skeleton determinism evidence) |
| S-05, F-07, F-08, F-21 | C1 Ports, C6, C7, mempool relay as a C4 frame | yes | Block validity rules not defined (OQ: task kv-app) |
| S-06, S-F6, F-09 | C5 segments, snapshot with blocks, crash table; ADR-0005 r2 | yes by analysis | RISK-10 (medium until the wal-signguard crash evidence), RISK-14 |
| S-07, F-19 | One core handler per Algorithm 1 rule; test names carry line IDs | yes | — |
| F-01, F-02 | C1 pure core; unit and property tests | yes | RISK-09 |
| F-03, F-06 | C10 header, commit, `VerifyCommit` (same round) | yes | — |
| F-04 | C2 ingress rule, C3 | yes | — |
| F-05 | Evidence context, C7 dedupe, kept in memory | yes | — |
| F-18 | Deferred; the Network port stays (CS-01) | — | — |
| F-20 | ADR-0007 r2: triggers (a) and (b), rotation attempt, single commit path | yes by analysis | T-13, RISK-15 |
| F-22 | C2 retransmission: own messages of all rounds; votes of rounds ≤ own round | yes | RISK-12 |
| NFR-01 | Invariant checker; Integrity with `VerifyCommit`; no honest equivocation | yes | profile r3 wording (owner) |
| NFR-02 | L1–L4 (ADR-0007 r2); numeric bound in the invariants contract | yes by analysis | RISK-02, RISK-13 |
| NFR-04 | Seeds in parallel, each seed single-threaded; the skeleton measures time | unproven until measured | RISK-08, RISK-12 |
| NFR-05 | Node state on one goroutine; runtimes use channels; `-race` in all tests | yes | — |
| NFR-06 | Genesis n and f; check n = 3f+1 at start | yes | — |
| NFR-08 | Threat model, security tooling baseline, local-only API (T-18, T-19) | yes | — |
| NFR-09 | Stdlib only, Make; no CI (Q-038); Linux runs: proposed `make test-linux` in a `golang` container | yes | owner item (profile r3) |
| NFR-10 | `consensusctl load` prints tx/s and mean time to commit | yes | — |
| PC-01..PC-04, PC-13 | ADR-0001; stdlib guard check | yes | — |
| PC-05, PC-06 | C1, C2; architecture test with `go/parser` (import allowlist; no `go` statements in core, node, sim) | yes | — |
| PC-07, PC-08, PC-16 | gitleaks; `.gitignore`; public documents describe only this project | yes | — |
| PC-10 | Fixed genesis | yes | — |
| PC-11 | ADR-0003, ADR-0004, ADR-0006 | yes | — |
| PC-12 | Module path after the folder rename | owner action | — |
| PC-14 | DDD contexts; `testing/quick` and native fuzzing are sufficient | yes | — |
| PC-15 | LICENSE file in the skeleton | yes | — |

## Security tooling baseline (proposal; owner approves in the profile)
Install tools outside `go.mod` with `go install <pkg>@<pinned version>`; pins in Makefile variables. The coordinator verifies CLI syntax and exit codes on the pinned versions.
| Check | Command | Blocks on |
|---|---|---|
| Format | `test -z "$(gofmt -l .)"` | any file listed |
| Vet | `go vet ./...` | any finding |
| Static analysis | `staticcheck ./...` | any finding (staticcheck has no severity levels; stricter than "high and critical") |
| Vulnerabilities | `govulncheck ./...` | reachable known vulnerability, also in the stdlib (remedy: Go update) |
| Secrets | gitleaks on history and working tree (subcommand per pinned version) | one or more findings |
| Stdlib guard (PC-13) | `go list -deps` filter for non-standard, non-module packages; no `go.sum` | any output, or a `go.sum` file |
| Race | `go test -race ./...` | any race or failure |
| Fuzz | `go test -run='^$' -fuzz='^<Target>$' -fuzztime=<T> <pkg>` per target | any crash (crash input goes to `testdata/fuzz`) |
Fuzz times (proposed): 30 s per target between candidates; 5 min per target on the last candidate and daily.
Not applicable: dynamic scan (local API, behavioral tests T-18..T-22); container scan (`scratch` runtime image).

## Test strategy (proposal; owner approves in the profile)
| Level | Content | Command |
|---|---|---|
| Unit | Core: one test group per Algorithm 1 rule (F-19 line IDs in names); vote set, quorum, rotation, timeouts; codec, chain, app, mempool, Evidence, sign guard | `go test ./...` |
| Property | `testing/quick`: codec round trip and canonical encoding; bit-flip rejection; quorum intersection f = 1..3; core idempotency; local lock rules under random inputs; app determinism | same |
| Fuzz | Decoders (frame, proposal, vote, block, sync, WAL, Evidence, HTTP tx); `FuzzCoreSequence` | security baseline |
| Sim scenarios | Happy path, S-F1..S-F6, fixed seeds, F-13 invariants | in `go test` |
| Quick mode | 100 random seeds with `-race`; base seed printed and settable; ≤ 2 min (NFR-04) | in `go test -race ./...` |
| Determinism | Same seed twice → same event digest (fixed subset; each failure repeat) | in `go test` |
| Crash/restart | Sim disk model (`internal/sim`, deterministic): inodes with synced and current content; directories with synced entries and an ordered list of unsynced operations; rename is one atomic directory operation; process crash keeps the current state; power loss returns inodes to synced content (seeded torn part: prefix, zero region or garbage) and the directory to synced entries plus a subset of unsynced operations in some order — named tests pin the subset or enumerate all subsets (at most 3 unsynced operations) (R6-04); fault injection on any operation; fsync-error mode for file `Sync` only (a later `Sync` returns nil without durability); directory fsync-after-error is a named residual (RISK-16, R6-02); corruption injection (bit flip; cut at a record boundary; removal of a middle block file); enumeration of each operation boundary of `WriteAtomic` and the commit path for both crash types. Tests W1–W7, B1, B2 and T-15 (a)–(g), each with its mutant and a test-double core where a conflicting action is needed; file-store tests in `t.TempDir()`: leftover temp, no segment B+1, gap and damaged files | in `go test` |
| Review-driven sims | DRV-01 trace with a Byzantine sync server; S-F3 with one silent node; Byzantine vote at h+10^9; Decide and sync at the same height; R2-03 stall; R2-02 forged sync block with a real commit; R2-04 double crash; R2-05 multi-round re-signature; R2-06 equivocation through the h+1 buffer; R2-01 impostor inbound connection (TCP); R3-01 restart with B > 0 and no segment B+1 decides B+1; R3-02 refused conflicting intent, crash, restart: no second signature; leftover temp, restart, next intent: segment valid; R3-05 impostor gets only a BlockResponse to its own request; R4-01 Sync error then conflicting intent (fail-stop, no second signature); R4-02 restore with intents, then decide B+1 and B+2; durability tests W1–W7, B1, B2, T-15 (a)–(g) with mutants (Q-046, R6-01); R7-02 step-0 height check with a test-double core (mutant: check removed); R7-05 one `Handle` with two sends, crash between their `Persist` calls, start succeeds (mutant: strict Snap step equality) | in `go test` |
| Architecture test | Import allowlist; `go` statements only in permitted packages; package-level `var` ban | in `go test` |
| Liveness non-vacuity | A sim run with retransmission off must fail the liveness oracle in a loss scenario (RISK-13) | in `go test` |
| TCP integration | 4 nodes in one test process, real TCP on `127.0.0.1:0`, real files; wait for conditions | in `go test -race` |
| Full mode | 1000 seeds without `-race`, ≤ 10 min | `make sim-full` |
| E2E (processes) | Build binaries; 4 nodes + byznode; CLI tx; wait for height, detection log line, equal honest state hashes; `kill -9` one honest node and restart | `make demo-smoke` (build tag `e2e`) |
| Compose | `docker compose up`, poll from host on 127.0.0.1, `down -v` | `make compose-smoke` |
- Browser layer: not applicable (no GUI, Q-023; httptest and CLI e2e cover the API).
- Data and environment: synthetic only; sim keys from the seed (`ed25519.NewKeyFromSeed`); ephemeral ports; temp directory per test.
- E2E scenarios: S-02, S-05, S-06/S-F6 (demo-smoke); S-03, S-04 (`cmd/sim` repeat).
- Smoke set: build; `go vet`; sim S-F1..S-F6 one seed each plus one determinism pair; demo-smoke on Linux.
- Full e2e time limit: 15 min (default) for demo-smoke, compose-smoke and sim scenario commands. Full mode keeps its NFR-04 limit.

Regression steps (proposal; a profile change):
| Step | Command | Run |
|---|---|---|
| static | `make check` (gofmt, vet, staticcheck, stdlib guard) | parallel |
| vuln | `make vuln` | parallel |
| secrets | `make secrets` | parallel |
| test-race | `go test -race ./...` | alone |
| sim-full | `make sim-full` | alone |
| fuzz-long | `make fuzz FUZZTIME=5m` | alone |
| demo-smoke | `make demo-smoke` | alone |
| compose-smoke | `make compose-smoke` | alone |
| test-linux | `make test-linux` (`go test -race ./...` in a `golang` container) | alone |

## CI — not enabled (owner Q-038)
- No limited final gate: delivery policy §4 needs a daily CI run, so the full e2e run is always necessary before `done`.
- The "Without CI" rule applies: at the start of each delivery, run govulncheck and the full e2e if the last run is unknown or more than one day old.
- Linux coverage without CI: `make test-linux` (regression step, proposed).
- The earlier CI proposal (GitHub Actions push/PR and daily jobs) stays in `reviews/design-review-1-candidate/skeleton.md` for a later decision.
## Deployment and operations
| Item | Proposal |
|---|---|
| Environments | Local only (Linux through Docker, macOS). Staging and production: N/A (NG-07, Q-015). |
| Hosting | None (ADR-0008). |
| Infrastructure as code | N/A; `docker-compose.yml` and `Dockerfile` are reviewed as code. |
| Pipeline | `make` targets; no CI (Q-038); no promotion. |
| Rollout, rollback | N/A; demo rollback is `docker compose down -v`. |
| SLO, alerts | N/A: no operated service, no users, no on-call. |
| Backups | N/A: demo data is disposable; recovery is F-09 and F-20. |
| Dependency updates | No module dependencies. Update Go on a govulncheck stdlib finding or a new release: at the start of each delivery, the coordinator compares `go version` with the latest stable release. Review tool pins each month (proposed). |
| Cost alerts | N/A (no spend). |
| Frontend stack | N/A (no UI, Q-023). |

## Proposed task sequence
| # | Task ID | F / NFR | T- IDs | Depends on |
|---|---|---|---|---|
| 1 | walking-skeleton | C10 block format; owner review of the core part (Q-019); block store and WAL in memory in this task; F-01 happy path (proposal, prevote, precommit, decide; real code), F-04 codec + signature, F-10 sim without faults + digest check, F-11 minimal TCP, F-21 `GET /status`, F-15 `make demo` stub (4 processes reach height ≥ 1), LICENSE; NFR-03, NFR-04 (measure), NFR-05, NFR-08 tools, NFR-09; no CI (Q-038); architecture test; stdlib guard | T-01..T-03, T-08, T-18, T-24..T-28, T-33 | folder rename; ADR-0001, ADR-0002, ADR-0004, ADR-0008 accepted |
| 2 | message-validation | F-04 | T-01..T-04, T-08, T-09, T-28, T-33 | 1 |
| 3 | sim-faults | F-10 faults, GST, sim disk, crash hooks | T-14 | 1 |
| 4 | consensus-core | F-01, F-02 (owner review, Q-019) | T-04, T-05, T-10 | 2 |
| 5 | lock-properties | F-02 properties, adversarial schedules (RISK-09) | T-10 | 3, 4 |
| 6 | chain-commit | F-03 + F-06; `VerifyCommit` (DRV-01) | T-11, T-12 | 4 |
| 7 | kv-app | F-07 (block validity rules) | T-11 | 6 |
| 8 | mempool | F-08 | T-21, T-31 | 7 |
| 9 | retransmission | F-22; L1, L2 | T-09 | 3, 4 |
| 10 | wal-signguard | F-09 (ADR-0005 r2); C5 crash table; RISK-14 | T-14..T-17 | 3, 6 |
| 11 | evidence | F-05 | T-05..T-07, T-30 | 2, 4 |
| 12 | tcp-transport | F-11 | T-08, T-23, T-29 | 2 |
| 13 | block-sync | F-20 (ADR-0007 r2); L3, L4; RISK-15; DRV-01 trace test | T-12, T-13, T-32 | 7, 9, 10 |
| 14 | invariants | F-13, NFR-02 bound; RISK-13 | — | 3, 7 |
| 15 | byzantine-nodes | F-12 | T-11, T-27 | 11, 13, 14 |
| 16 | mass-runner | F-14, NFR-04 | — | 14, 15 |
| 17 | client-api | F-21, NFR-10 | T-18..T-22 | 8, 11 |
| 18 | demo | F-15, NFR-07 | T-18 | 12, 15, 17 |
| 19 | spec-map | F-19; records the intended deviations of C1 inv. 13 (R2-14) and inv. 14 (R4-09) | — | 4, 5 |
| 20 | readme | F-16, PC-09 | — | 18, 19 |
| 21 | design-doc | F-17 (owner writes) | — | 4 |
The `invariants` contract must define (DRV-23): run length in virtual time; GST placement (inside the run, not at its end); fault model after GST (losses permitted, partitions healed); liveness oracle (height increase after GST within a bound from the timeouts and P); non-vacuity check (retransmission off → the oracle fails); Byzantine count ≤ f; Validity oracle from the kv-app rules; Integrity oracle with `VerifyCommit` on each stored commit and each LastCommit; Agreement compares block hashes, not stored commits (R2-12); the R2-03 stall scenario as a liveness scenario; no honest equivocation across restarts.
Parallel work: not more than 2 workers. Task 1 is sequential (owner review). Core tasks 4, 5, 10, 11 stay sequential for owner review (Q-019). Single writers: `internal/types` and the codec ("wire v1" = C3 + C4, owned by task 2, then frozen); `go.mod`, Makefile and CI (integrator).

## Design risks for the review (counterexamples)
- DR-1 (ADR-0007): a trigger of f+1 validators fails: n = 4, D silent, A decides h, B and C miss the precommits; B and C see only A (1 < f+1) and never sync.
- DR-2 (ADR-0005): WAL without lock: A crashes after its precommit for v, restarts without the lock, prevotes v′ in round 1; C decides v′ ≠ v while B decided v.
- DR-3 (C2): a runtime that calls node methods from two goroutines gives a data race.
- DR-4 (C3): a second encoding of the same vote gives false Evidence; the verifier compares decoded values.
