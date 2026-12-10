# Task: Walking skeleton: build, tools, sim and 4 TCP nodes reach height ≥ 1

Task ID: walking-skeleton
Contract revision: 1
Status: ready
Approval: owner, Q-059 (OQ-33, 2026-12-10), revision 1 (sha256 af726d912737967677c9b8d46854fc6ba65136ed390c714c44f7d01e686fdb79 before this status change)
Project profile: `proven/project.md` revision 3 (approved, Q-051)
Features / scenarios / NFRs / screens: F-01 (happy path only), F-04 (codec and signature only), F-10 (sim without faults), F-11 (minimal TCP), F-15 (`make demo` and compose stub), F-21 (`GET /status` only); S-02, S-04 (partial); NFR-03, NFR-04 (measure), NFR-05, NFR-08 (tools), NFR-09; PC-12, PC-13, PC-15; UI-01 (`decided` log event only)
Approved prototypes for UI changes: N/A (no user interface, Q-023)
Baseline waiver: none

## Desired outcome and rationale
A developer clones the repository and runs one command for each of these results:
- the build and all checks of the security tooling baseline pass;
- one simulation run of 4 honest validators decides blocks, and the same seed gives the same run;
- 4 validator processes on the local host, over real TCP, each commit height 1 or more (`make demo`, and docker-compose).

The skeleton proves the accepted stack (ADR-0001, ADR-0002, ADR-0004, ADR-0008) end to end before feature tasks use it. It freezes the shared contracts C1, C2, C3, C4 and C10 (`proven/architecture/contracts.md` r11). It measures the NFR-04 time limits and makes the file system checks that ADR-0005 gives to the walking skeleton.

## Baseline and sources
Greenfield. The repository has no Go code (commit `3aa7150`). The local folder and the `origin` URL are `consensus` (Q-004, Q-034; verified 2026-12-09, Q-054).
Sources:
- `proven/project.md` r3: §Verification (test strategy, smoke set, regression steps), §Security baseline, §Working boundaries.
- `proven/architecture/skeleton.md` §Proposed task sequence, row 1; §Test strategy.
- `proven/architecture/contracts.md` r11 (r10 reviewed, design review 7 PASS; r11 adds the C6 `height` clarification): C1, C2, C3, C4, C6, C7 (`keygen` only), C8, C9, C10. Accepted (delegated), RAT-08.
- ADR-0001 r1, ADR-0002 r4, ADR-0003 r2, ADR-0004 r4, ADR-0005 r10 (§Consequences, last item), ADR-0008 r2.
- `proven/architecture/threat-model.md` r9: T-01, T-02, T-03, T-08, T-18, T-24, T-25, T-26, T-27, T-28, T-33.
- `proven/architecture/backend-conventions.md` (draft): logs, configuration, code rules.

## Scope and non-goals
In scope:
- Go module, `go.mod`, LICENSE (Apache-2.0), Makefile with all targets of the regression steps.
- Codecs: C3 sign bytes; C4 frame header and the bodies of `Proposal`, `Vote` and `Hello`; C10 block, commit and genesis hash. ed25519 sign and verify.
- Core (`internal/consensus`): the C1 port, and the Algorithm 1 rules for the happy path (see R-04).
- Node (`internal/node`): the C2 ports, ingress steps 1–4, action processing, the commit path. Block store and WAL in memory (no files).
- Sim runtime without faults (C8 commands, event digest, quick and full mode).
- Real runtime: minimal TCP (C4), `cmd/node`, genesis and key files (C9), `consensusctl keygen` (C7), `GET /status` (C6).
- `make demo`, `make demo-smoke`, Dockerfile, `docker-compose.yml`, `make compose-smoke`, `make test-linux`.
- Architecture test, stdlib guard, security tools with pinned versions, fuzz targets for the decoders of this task.
- The file system checks of ADR-0005.

Non-goals (later tasks own them):
- Faults in the sim, GST, sim disk model, crashes (sim-faults).
- Algorithm 1 rules outside the happy path: the `validRound ≥ 0` proposal rule, nil votes, timeout handlers that change the state, round skip (consensus-core, lock-properties).
- `VerifyCommit` and the full `Valid` rules (chain-commit). The key-value application (kv-app). Mempool, `POST /tx`, `GET /kv`, `GET /evidence` (mempool, client-api).
- WAL files, sign guard, restart (wal-signguard). Retransmission (retransmission). Block sync (block-sync). Evidence (evidence).
- Strict validation and fuzz of the `Tx`, `BlockRequest` and `BlockResponse` bodies (message-validation, block-sync).
- Byzantine nodes, `cmd/byznode`, `kill -9` restart in demo-smoke (byzantine-nodes, demo).
- README content other than a placeholder (readme).

## Requirements
| ID | Requirement | Source / priority |
|---|---|---|
| R-01 | The module `github.com/adverax/consensus` builds with the latest stable Go release. The `go` directive is that release. There is no `go.sum`. The repository has an Apache-2.0 LICENSE file. | PC-12, PC-13, PC-15, ADR-0001 / must |
| R-02 | The Makefile has each target of the regression steps and of the test strategy: `check`, `vuln`, `secrets`, `fuzz`, `sim-full`, `demo`, `demo-smoke`, `compose-smoke`, `test-linux`. Tool versions are pinned in Makefile variables and installed with `go install <pkg>@<version>`, outside `go.mod`. | profile §Verification, §Security baseline / must |
| R-03 | The codecs encode and decode C3, C4 (frame header, `Proposal`, `Vote`, `Hello`) and C10 as `contracts.md` r11 specifies. Each value has exactly one encoding. Signatures use stdlib ed25519 over the C3 sign bytes. | F-04, PC-03, ADR-0004, C3, C4, C10 / must |
| R-04 | The core implements the C1 port and these Algorithm 1 rules: start of a round (proposer rotation by height and round, the proposal of the proposer with `validRound = −1`, the propose timeout of the other validators); prevote for a valid proposal with `validRound = −1`; lock and precommit on 2f+1 prevotes for the proposal; decide on the proposal and 2f+1 precommits of one round. The timeouts obey C1 inv. 9. | F-01, PC-02, PC-05, PC-06, C1 / must |
| R-05 | The node implements the C2 ports and methods on one goroutine: ingress steps 1–4, action processing, and the commit path. The block store and the WAL are in memory. | C2, ADR-0002, NFR-05 / must |
| R-06 | The sim runtime runs n = 4 honest validators on one goroutine with a virtual clock and a seeded event queue, without faults. It gives the C8 commands, the event digest and the exit codes. | F-10, NFR-03, ADR-0002, C8 / must |
| R-07 | The real runtime connects 4 node processes over TCP on the local host as C4 specifies (dial each peer, send only on outbound connections, Hello check). | F-11, C4, C9 / must |
| R-08 | Each node serves `GET /status` (C6 r11) on `127.0.0.1:<port>` by default. `height` is the last committed height. | F-21, C6, T-18, RAT-08 / must |
| R-09 | `make demo` makes fresh keys and a genesis file, and starts 4 node processes. Each node logs a `decided` event for each committed height. | F-15, S-02, NFR-07, UI-01, backend conventions §Observability / must |
| R-10 | A Dockerfile (pinned `golang` builder image, `scratch` runtime image, static binary) and a `docker-compose.yml` start the same 4 nodes. Each node has one named volume. Ports are published only to `127.0.0.1`. | ADR-0001, ADR-0008, RAT-05, T-18 / must |
| R-11 | An architecture test enforces the ADR-0002 ban list and `go` statement rule, and the ADR-0003 import directions. A stdlib guard enforces PC-13. | ADR-0002, ADR-0003, PC-13, T-27 / must |
| R-12 | The security tooling baseline of the profile runs with its blocking thresholds: gofmt, `go vet`, staticcheck, govulncheck, gitleaks, stdlib guard, fuzz targets for each decoder of this task. | NFR-08, profile §Security baseline / must |
| R-13 | The file system checks of ADR-0005 run: directory `Sync` on APFS and on a Docker named volume; `F_FULLFSYNC` on a directory descriptor on APFS; `os.Rename` over an existing target. | ADR-0005 r10 §Consequences, RISK-18 / must |
| R-14 | The task measures NFR-04 on the skeleton: quick mode (100 random seeds with `-race`, in `go test`) and full mode (1000 seeds without `-race`, `make sim-full`). Each seed of the two modes runs until each node commits height 10. | NFR-04, RISK-08, RISK-12 / must |
| R-16 | An integration test runs 4 nodes of the real runtime in one test process, over real TCP on `127.0.0.1:0`, under the race detector. | RISK-11 response, profile §Test strategy (backend integration), NFR-05 / must |
| R-15 | The owner reads and accepts the core part (`internal/consensus`) before `done`. | Q-019, RISK-05 / must |

## Constraints and invariants
The project constraints PC-01..PC-16 and the accepted ADRs apply. These limits apply to this task:
| ID | Constraint or invariant | Source |
|---|---|---|
| C-01 | After this task, C1, C2, C3, C4 and C10 are frozen. A later change needs a new contract revision of the task that changes them. Golden test vectors (R-03) make a change visible. | contracts.md line 6, ADR-0004 |
| C-02 | The start barrier (RAT-10) is only in the real runtime packages (`internal/runtime`, `internal/transport`, `cmd/node`). It does not change C1 or C2. The tcp-transport task removes it or keeps it as an option. | RAT-10, PC-05 |
| C-03 | No feature from the non-goals goes into this task. Stubs are permitted only where a frozen interface needs a value: an app stub with a fixed `StateHash`, an empty transaction list, a minimal `Valid`. The skeleton does not claim T-11, T-12, F-03 or F-06. | skeleton.md row 1 |
| C-04 | Key files: mode 0600, made at demo start, never committed. The demo data directory is in `.gitignore`. Keys are never logged. | C9, T-17, PC-16 |
| C-05 | The verbatim TZ stays out of Git (`.gitignore`). No push: only the owner pushes. | PC-16, Q-024 |
| C-06 | A limit of NFR-04 does not change in this task. If a measurement is above a limit, the task stops and the coordinator reports to the owner. | NFR-04 |
| C-07 | If a file system check of R-13 fails, the task stops before `done` and the coordinator reports to the owner (ADR-0005: the design changes before code continues). | ADR-0005 |

## Interface contracts
- Frozen by this task: C1, C2, C3, C4 (frame header, `Proposal`, `Vote`, `Hello`), C10 (`contracts.md` r11, accepted (delegated), RAT-08). The `Tx`, `BlockRequest` and `BlockResponse` bodies keep the C4 text; their tasks implement them without a layout change.
- Used in part: C6 (`GET /status` only), C7 (`consensusctl keygen` only), C8, C9.
- Clarification (contracts r11, C6; RAT-08): `GET /status` field `height` is the last committed height (`BlockStore.Height()`), so that it matches `last_block_hash`.
- Consumers: all later tasks (C1–C4, C10); `make demo-smoke` and `make compose-smoke` (C6).
- Reconciliation: ADR-0004 (accepted) says that the walking skeleton freezes C3, C4 and C10. `skeleton.md` (draft) says that task 2 owns "wire v1". The accepted ADR applies: this task freezes the layouts; message-validation adds the strict validation and the fuzz work for all bodies (Q-056).

## Security
- Assets: A1 test keys, A4 agreement, A7 repository content, A8 node binaries.
- Trust boundaries: TB-1 (frames from peers), TB-3 (key file), TB-4 (`GET /status`), TB-6 (genesis), TB-7 (tools), TB-8 (build graph).
- Threat model entries: T-01 (AC-07), T-02 and T-03 (AC-04), T-08 (AC-04, AC-05), T-18 (AC-12, AC-13), T-24 (AC-02), T-25 and T-26 (AC-03), T-27 (AC-10), T-28 (AC-06), T-33 (AC-07).
- Negative scenarios: a frame with a bad signature, an unknown sender, a proposal from a validator that is not the proposer, or a block that does not match the signed hash gives no core input and no state change (AC-06, AC-07). A malformed frame gives no panic (AC-05).
- ASVS: not applicable (Q-022).

## Acceptance criteria
| ID | R/C IDs | Setup and action | Expected observable result | Verification / oracle |
|---|---|---|---|---|
| AC-01 | R-01 | Clean checkout. Run `go build ./...` and `go mod verify`. Read `go.mod` and LICENSE. Compare the `go` directive with the latest stable release on go.dev at task start. | Exit 0. Module path `github.com/adverax/consensus`. The `go` directive equals the latest stable release. No `go.sum`. LICENSE is the Apache License 2.0 text. | automated (commands) + coordinator check of go.dev |
| AC-02 | R-02, R-11, R-12 | Run `make check`. Then, in a scratch copy (not committed): (a) add an import of a non-stdlib module; (b) add a `go.sum` file. | `make check` exit 0 on the candidate. (a) and (b) each make `make check` fail. | automated + mutation check |
| AC-03 | R-12, C-04, C-05 | Run `make vuln` and `make secrets`. In a scratch copy, plant a fake private key in a file. | `make vuln`: no reachable known vulnerability. `make secrets`: no finding on history and working tree; the planted key is found. `git ls-files` shows no key file, no demo data and no verbatim TZ. | automated + mutation check |
| AC-04 | R-03, C-01 | Run `go test ./...`. | Property tests pass: round trip and unique canonical encoding for C3, C4 frames (`Proposal`, `Vote`, `Hello`) and C10 block and commit; each single-bit flip of sign bytes or signature fails verification (T-02); a signature replayed as another kind or chain fails (T-03); the C3 decoder rejects trailing bytes, flags other than 0 or 1, unknown kinds and values out of range; the frame decoder checks the size before allocation (T-08). Golden vectors (sign bytes, block hash, commit encoding, genesis hash) in `testdata/` match. | automated unit + property (`testing/quick`, printed seed) |
| AC-05 | R-12 | Run each decoder fuzz target for 30 s; on the last candidate, `make fuzz FUZZTIME=5m`. | No crash. | automated (Go native fuzzing) |
| AC-06 | R-04 | Core unit tests, no network and no timers, n = 4, height 1 and height 2. | The proposer of (H, 0) returns `SendProposal`; others return `ScheduleTimeout` for propose. On a valid proposal, each validator returns a prevote for it. On 2f+1 prevotes for it, a precommit and the lock. On 2f+1 precommits of round R, `Decide` with a commit that holds only precommits of round R from 2f+1 or more different validators. Negative: a proposal from a validator that is not proposer(H, R) gives no action (T-28); a duplicate vote counts one time (C1 inv. 4); an input with H ≠ `Height()` gives no action (inv. 10); 2f prevotes give no precommit. Property: the same input sequence gives the same action sequence (inv. 1). Test names carry the Algorithm 1 line IDs. | automated unit + property |
| AC-07 | R-05 | Node tests with a test-double core that records its inputs. Send: a frame with a bad signature; a frame from an index outside the validator set; a proposal with hash(block) ≠ Value; a proposal with block height ≠ H; a vote of a lower height. | The core gets no input for each frame (T-01, T-33). A valid frame of height h reaches the core. | automated unit |
| AC-08 | R-06 | Run `go run ./cmd/sim -seed 42`. Run `go run ./cmd/sim` with a bad flag. Run one seed two times in one test process. | Exit 0; each of the 4 nodes commits 3 heights or more, with equal block hashes at each height. Bad flag: exit 2. Two runs of one seed give the same event digest (NFR-03). | automated (sim test + command) |
| AC-09 | R-14, C-06 | On the owner laptop (macOS, Apple silicon), run `go test -race ./...` (includes quick mode) and `make sim-full`. Each seed runs until each node commits height 10. Repeat a quick-mode run with the printed `-base` value. | Quick mode prints its base seed, and `-base` repeats it. Quick mode ≤ 2 min; full mode ≤ 10 min. `state.md` records each duration, the run length (10 heights) and the mean events per seed (RISK-12 baseline). | automated + recorded duration |
| AC-10 | R-11 | Run the architecture test. In a scratch copy, add `time.Now()` in `internal/consensus`, and a `go` statement in `internal/node`. | The test passes on the candidate and fails on each scratch change. `go list -deps ./cmd/node` does not contain `internal/byzantine` (T-27). | automated + mutation check |
| AC-11 | R-07, R-09, C-02 | Run `make demo-smoke`. It builds the binaries, makes keys and genesis, and starts the 4 processes in a random order with random delays of 0–3 s. | Within 60 s after the last process starts, `GET /status` on each node shows `height` ≥ 1. The `decided` log events of height 1 on the 4 nodes have the same block hash. The script stops the processes; exit 0. `make demo` starts the same cluster for a person. | automated process end-to-end |
| AC-12 | R-08 | API tests with httptest and the default configuration. | `GET /status` returns 200 with exactly the fields `validator_index`, `height`, `last_block_hash`, `state_hash`. The default listen address is `127.0.0.1` (T-18). | automated (httptest, config test) |
| AC-13 | R-10 | Run `make compose-smoke`. | The image builds from the pinned `golang` image to a `scratch` image. `docker compose up` starts 4 nodes; within 120 s each node `GET /status` from the host on `127.0.0.1` shows `height` ≥ 1. Each published port has the form `127.0.0.1:<port>:<port>`; each node has one named volume. `docker compose down -v` ends the run; exit 0. | automated compose end-to-end |
| AC-14 | R-13, C-07 | Run the file system check on APFS (macOS temp directory) and in a `golang` container on a Docker named volume: create `x.tmp` with `O_EXCL`, write, `Sync`, close, rename over an existing `x`, open the directory, `Sync`, close. On macOS, also call `fcntl(F_FULLFSYNC)` directly on a directory descriptor. In the container, read and record the file system type of the volume mount. | Each call returns nil (0), and `x` has the new content. `state.md` records the file system type of each environment. Direct `F_FULLFSYNC` on the directory returns 0, so Go 1.27 does not use its silent `fsync` fallback on `ENOTSUP` (`internal/poll/fd_fsync_darwin.go`). A failure stops the task (C-07). | automated test (darwin and container) |
| AC-15 | R-01, NFR-05, NFR-09 | Run `go test -race ./...` on macOS and `make test-linux`. | Exit 0 on the two platforms, with no data race. | automated |
| AC-17 | R-16, R-05, R-07, C-02 | `go test -race ./...` runs 4 nodes of the real runtime in one process on `127.0.0.1:0` with real TCP. Case (a): all links up; while the nodes run, call `GET /status` on each node from several goroutines. Case (b): start the nodes in a fixed order, and hold back the listener of one node for a fixed time before it accepts connections. | (a) Each node commits height 3 or more with equal block hashes; no data race; each `/status` call returns 200. (b) No node starts height 1 before its outbound connections to all peers are up; then each node commits height 1 or more with equal block hashes. The test waits for conditions, not for fixed sleeps, with a limit of 30 s. | automated integration, `-race` |
| AC-16 | R-15 | The coordinator gives the owner the core diff with the Algorithm 1 line IDs of the tests. | The owner accepts the core part, or gives changes. The answer is in the answers log. | manual owner review |

## Verification and regression obligations
- Regression steps of the profile, all on the last candidate: `make check`, `make vuln`, `make secrets`, `go test -race ./...`, `make test-linux`, `make sim-full`, `make fuzz FUZZTIME=5m`, `make demo-smoke`, `make compose-smoke`.
- Smoke set for this task: build, `go vet`, one fixed sim seed, one determinism pair, demo-smoke. The sim scenarios S-F1..S-F6 do not exist yet; the smoke set adds them in their tasks.
- Full end-to-end limit before `done`: 15 min (demo-smoke, compose-smoke, sim commands). `state.md` records the first durations.
- Without CI (Q-038): the coordinator runs govulncheck and the full end-to-end run at the start of delivery.
- Not available: a native Linux host. AC-14 covers APFS and a Docker Desktop named volume (its file system type is recorded); ADR-0005 also names Linux ext4, and a native Linux ext4 host is not covered; power-loss tests on real hardware (RISK-16, accepted residual); a syscall trace on macOS (SIP). The direct `fcntl` call of AC-14 replaces the trace.

## Delegated choices and preferences
Delegated to the implementer, in the limits of the contracts and ADRs:
- the proposer rotation formula (C1 needs proposer(H, R); consensus-core keeps it);
- the timeout base and delta values for the sim and the demo;
- the number of heights per sim run (AC-08: 3 or more);
- the app stub `StateHash` value and the minimal `Valid` checks (C-03);
- the start barrier design (RAT-10, C-02);
- the tool versions and pins (standing delegation: versions and pins; RAT row at delivery);
- file names, test names and helper code.
Preference: small packages that follow ADR-0003 from the start, so later tasks do not move code.

## Risks, assumptions and open questions
Risks:
- RISK-01 (determinism): AC-08 gives the first evidence; open.
- RISK-08, RISK-12 (sim time): AC-09 gives the baseline; open.
- RISK-11 (sim and real runtime differ): AC-11, AC-13, AC-17; open.
- RISK-17 (TCP start order without retransmission or sync): reduced by RAT-10; AC-11 tests random start order.
- RISK-18 (file system API on APFS and Docker volumes; Go falls back to `fsync` on `ENOTSUP`): AC-14; stops the task if it fails (C-07).
Open questions: none. Delegated decisions in this contract: RAT-08, RAT-09, RAT-10 (ratified by the owner, Q-060).
Scope additions to `skeleton.md` row 1, each with its source: Dockerfile, `docker-compose.yml` and `make compose-smoke` (input contract §2 "a local run"; ADR-0005 named volume check; regression step compose-smoke); `make test-linux` (regression step; NFR-09); `consensusctl keygen` (C9 key files for `make demo`); the in-process TCP test (RISK-11 response). RAT-09 records them.

## Stop and resource limits
- Local processes, local ports, local Docker only. Pulls of the pinned `golang` image from Docker Hub are permitted (ADR-0001).
- Stop and report to the owner: an NFR-04 limit is exceeded (C-06); a check of AC-14 fails (C-07); a new dependency seems necessary (PC-13, reserved).

## Change history
- r1 — draft (2026-12-09) from profile r3, skeleton.md row 1, contracts r10 and ADR-0001..ADR-0008.
