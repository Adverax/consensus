# Architecture overview

Last updated: 2026-12-14, made by migration in the demo-smoke-wait factory issue session from the accepted records and the code at `main` 8d6cbeb (25 tasks done; no new decision)
Reflects: ADR-0001 r1, ADR-0002 r4, ADR-0003 r2, ADR-0004 r4, ADR-0005 r10, ADR-0006 r6, ADR-0007 r4, ADR-0008 r2; tasks: walking-skeleton, message-validation, sim-faults, kv-app, vote-conflicts, wal-signguard, evidence, tcp-transport, client-api, demo

Keep the key `Reflects:`, the word `tasks:` and the State values in English, also in a project with documents in a different language: `proven-check` reads them.

This document tells how the system is made at this time. It is the picture that the accepted ADRs make together. It is not a source of approval. If it and an accepted ADR do not agree, the ADR is correct: correct the overview (input contract, section 2, architecture overview).

Migration notes (facts of the code that no ADR records; for the owner, no decision here): (1) ADR-0006 says that `chain` holds the block store; in the code, the block files are in `internal/wal` (`FileBlocks`), and `chain` has only `VerifyCommit` and `Valid`. This overview describes the code. (2) `internal/archtest` also treats `internal/byzantine` as deterministic, which is stricter than ADR-0002; `internal/archtest` and `e2e/` are not in the ADR-0003 package list. (3) The `tasks:` list names only the tasks that made a contract revision.

## Purpose
The system is a Byzantine fault tolerant (BFT) consensus node in Go, based on Algorithm 1 of Tendermint. Honest validators decide the same blocks when up to f of n = 3f+1 validators lie (NFR-01, NFR-06). Engineers who evaluate the implementation are the readers and users. They start a local cluster with one Byzantine validator, run Byzantine scenarios in a deterministic simulation, repeat failed seeds and send transactions to a key-value application (profile r11, S-01..S-07, S-F1..S-F6).

## Context
The system has no external systems (profile, "Integrations and operations"). All interfaces are local. The HTTP API accepts only loopback requests (NFR-08, C6).

```mermaid
flowchart LR
  reader["Reader / reviewer"] -->|"reads README, design doc, spec map"| repo["Public repository"]
  dev["Developer"] -->|"make demo, docker compose, make sim-full"| cluster
  dev -->|"go run ./cmd/sim -seed n"| sim["Simulator (cmd/sim)"]
  client["Client: consensusctl or curl on 127.0.0.1"] -->|"HTTP C6, loopback only"| cluster["Validator cluster: 3 honest nodes + 1 byznode"]
  cluster -->|"slog logs: progress, equivocation_detected"| dev
  docker["Local Docker (optional)"] -.->|"runs compose images"| cluster
```

## Containers
Each validator is one process with its own data directory. The processes connect over TCP with C4 frames. Message authenticity comes from C3 signatures, not from the connection (C4). The simulator is a separate process. It runs the same node code in memory, with no TCP and no real files (ADR-0002).

```mermaid
flowchart LR
  ctl["consensusctl (CLI, load, keygen, evidence verify)"] -->|"HTTP JSON, 127.0.0.1"| n0
  subgraph cluster["Cluster: make demo (4 local processes) or docker-compose (ADR-0008)"]
    n0["node 0 (cmd/node)"]
    n1["node 1 (cmd/node)"]
    n2["node 2 (cmd/node)"]
    n3["node 3 (cmd/byznode, Byzantine)"]
    n0 <-->|"TCP C4 frames"| n1
    n0 <-->|"TCP C4 frames"| n2
    n1 <-->|"TCP C4 frames"| n2
    n3 <-->|"TCP C4 frames"| n0
    n3 <-->|"TCP C4 frames"| n1
    n3 <-->|"TCP C4 frames"| n2
  end
  n0 --> d0[("data 0: wal/, blocks/")]
  n1 --> d1[("data 1: wal/, blocks/")]
  n2 --> d2[("data 2: wal/, blocks/")]
  n3 --> d3[("data 3: wal/, blocks/")]
  keys["keys (one-shot keygen service, compose only)"] -->|"genesis.json, node.key"| d0
  simp["cmd/sim: seeds in parallel, in-memory network, sim disk"]
```

## Components
State: stable | changing (the task that changes it) | designing (the `DQ-` rows or the proposed ADRs).
| Component | Responsibility | Owns data | Depends on | State | Decisions |
|---|---|---|---|---|---|
| `internal/types` | Domain types; canonical codecs of the sign bytes (C3), the wire frames (C4), the block, the commit and the genesis hash (C10). | None (encodings only) | Standard library only | stable | ADR-0004, ADR-0003 |
| `internal/consensus` (core) | Pure Algorithm 1 state machine: rounds, locks, valid values, proposer rotation, timeouts, vote store by value (C1, inv. 4 r17). Inputs in, actions out. No goroutines, no time, no I/O. | Round state and the votes and proposals of the current height (memory) | `types` | stable | ADR-0002, C1 |
| `internal/chain` | `VerifyCommit` and the `Valid` block checks of C10. | None | `types` | stable | ADR-0004, ADR-0007, C10 |
| `internal/app` | Deterministic key-value application: `Execute`, `Apply`, `Get`, `StateHash` (C2 App port r16); transaction format. A test stub. | Key-value state (memory; rebuilt by replay of blocks 1..B at start) | `types` | stable | ADR-0006, C2 |
| `internal/mempool` | Pending transactions in arrival order, with count and byte limits, and a window of committed transaction hashes. | Pending transactions (memory) | `types` | stable | ADR-0002 |
| `internal/evidence` | Equivocation detector (one Evidence for each validator, H, R, kind), Evidence JSON codec, offline verifier (C7). | Evidence list (memory only; not kept after a restart) | `types` | stable | ADR-0006, C7 |
| `internal/wal` | WAL segments `wal/<H>.wal` and block files `blocks/<H>.blk` with `WriteAtomic`; disk port (C11) and its OS adapter; in-memory test doubles. | WAL segments and block files of one node (disk) | `types`, `consensus`, `chain` | stable | ADR-0005, ADR-0006, C5, C11 |
| `internal/node` | Connects the core to the C2 ports on one goroutine: ingress checks, sign guard, persist before sign, commit path, retransmission, h+1 buffer, block sync, restart, `SubmitTx`, `Query`. | Input queue, sign-guard state, h+1 buffer, sync attempt, retransmission set (memory) | `types`, `consensus`, `chain`, `app`, `mempool`, `evidence`, `wal` | stable | ADR-0002, ADR-0005, ADR-0007, C2 |
| `internal/transport` | TCP transport of C4 frames: Hello check, sends on outbound connections only, `Reply` for BlockResponse on the request connection, maximum frame size 2 MiB. | TCP connections | `types`, `node` | stable | ADR-0004, ADR-0007, C4 |
| `internal/api` | HTTP API (C6): `POST /tx`, `GET /kv/{key}`, `GET /status`, `GET /evidence`; loopback Host check, limits, problem JSON. It never touches the node directly. | None | `types`, `app`, `evidence`, `node` | stable | ADR-0002, C6 |
| `internal/runtime` | Real event loop of one process: drives the node on one goroutine with real timers, TCP and file stores; publishes the status snapshot for the API; passes client calls to the loop; reads the genesis and key files. | None of its own (wires the file stores of `wal`) | `types`, `consensus`, `app`, `evidence`, `wal`, `node`, `transport`, `api` | stable | ADR-0002, ADR-0008, C2, C9 |
| `internal/byzantine` | Byzantine actors between a node and its Network port: drop, change, re-sign, split and add frames with the key of their own validator. | None | `types`, `app`, `node` | stable | ADR-0003 (T-27) |
| `internal/sim` | Deterministic simulation: n validators on one goroutine, virtual clock, seeded event queue, faults and GST, sim disk model, named scenarios and `mix`, invariant oracles (F-13), event digest (C8). | Event log and digest of one run (memory) | `types`, `consensus`, `chain`, `app`, `evidence`, `wal`, `node`, `byzantine` | stable | ADR-0002, C8 |
| `internal/sim/runner` | Runs seeds in parallel, one goroutine for each seed; results in seed order. | None | `sim` | stable | ADR-0002, C8 |
| `cmd/node` | Honest validator process. Must not depend on `internal/byzantine` or `internal/sim`. | Uses its `-data` directory | `api`, `runtime`, `types` | stable | ADR-0003, ADR-0008 |
| `cmd/byznode` | Byzantine validator process for the demo: double vote to each peer (S-F2); writes `event=byzantine_start`. | Uses its `-data` directory | `api`, `byzantine`, `node`, `runtime`, `types` | stable | ADR-0003, ADR-0008, C7 |
| `cmd/consensusctl` | CLI: `put`, `get`, `status`, `evidence list`, `evidence verify` (offline), `keygen`, `load`. | Writes key and genesis files (keygen) | `api`, `runtime`, `evidence` | stable | C7, C9 |
| `cmd/sim` | Simulator command: one seed or quick and full modes; exit codes 0, 1, 2; prints the repeat command. | None | `sim`, `sim/runner`, `types` | stable | ADR-0002, C8 |
| `internal/archtest` (test only) | Architecture test: import directions, `go` statement rule, determinism bans, `cmd/node` dependency check. | None | `go/parser`, `go list` | stable | ADR-0002, ADR-0003 |
| `e2e/` (build tag `e2e`) | Process and compose end-to-end tests (`make demo-smoke`, `make compose-smoke`). | Temporary directories | Built binaries, local Docker | stable | ADR-0008 |
| `Dockerfile`, `docker-compose.yml` | Two `scratch` images (honest, byzantine); one-shot `keys` service; one named volume for each node; HTTP ports published on 127.0.0.1 only. | Named volumes `data0`..`data3` | Pinned `golang` builder image | stable | ADR-0001, ADR-0008, C7 r22 |

## Principles
- Product code uses only the Go standard library. There is no `go.sum` and no `require` line. `make check` (stdlib guard) enforces this (ADR-0001, PC-13).
- The core is pure: no goroutines, no time, no I/O. The same input sequence gives the same action sequence (ADR-0002, C1 inv. 1, PC-05, PC-06).
- The node runs on one goroutine. It reaches the network, the timers, the clock, the WAL, the block store, the application and the signer only through its C2 ports. The sim and the real runtime use the same node code (ADR-0002, C2).
- `go` statements are permitted only in `transport`, `runtime`, `api`, `cmd/*` and `sim/runner`. The deterministic packages do not use the wall clock, timers, `crypto/rand`, the global random source, the default `slog` logger or mutable package-level variables. `internal/archtest` enforces this (ADR-0002).
- Dependencies go in one direction: `types` <- domain packages <- `node` <- runtimes (`transport`, `api`, `runtime`, `sim`) <- `cmd/*`. Only `internal/sim` and `cmd/byznode` import `internal/byzantine`. `cmd/node` does not depend on `internal/byzantine` (ADR-0003, T-27).
- Each value has exactly one encoding. Signed messages, frames, blocks and commits use the custom binary encodings. JSON is used only for the HTTP API and the Evidence export (ADR-0004).
- C1, C2, C3, C4 and C10 are frozen. A change needs a new contract revision (`contracts.md`, `CLAUDE.md`).
- The node signs only after `WAL.Persist` returns nil. Each I/O error on the sign path stops the node (fail-stop) (ADR-0005, C2).
- A file has its final name only after a complete, fsynced write (atomic replacement). At start, a damaged file refuses the start. The node never truncates (ADR-0005, ADR-0006, C5).
- Decide and block sync use the one commit path. Sync accepts a block only with `VerifyCommit` (same round) and `Valid` (ADR-0007, C2, C10).
- Message authenticity comes from C3 signatures. The TCP Hello only refuses a peer with a different chain ID or genesis hash (C4).
- The HTTP API is a local demo interface. It refuses non-loopback Host values. Compose publishes the ports only on 127.0.0.1 (NFR-08, C6).
- Each node owns its data directory. Compose gives one named volume to each node (ADR-0008).

## Key scenarios
| Scenario | Path through the components | Failure and recovery | Decisions |
|---|---|---|---|
| S-05 client transaction | `consensusctl put` or curl -> `api` (Host, route, media type, size, body checks) -> `runtime` loop -> `node.SubmitTx` -> `mempool`; Tx frame relay once through `transport`; proposer `GetValue` -> `app.Execute` sets StateHash -> core Decide -> commit path: `BlockStore.Append` -> `App.Apply` -> `WAL.DropBelow` -> StartHeight(H+1). | Full pool, stopped node or no loop answer in 5 s: 503. A store error on the commit path stops the node. See C6 clarifications (r21). | ADR-0002, ADR-0006, C2, C6 |
| S-02 consensus progress (demo) | Peer frame -> `transport` -> `runtime` loop -> `node` ingress (decode, sender, signature, height) -> `evidence` detector -> core -> send actions: height check, sign guard, `WAL.Persist`, sign, broadcast. | Lost frames: retransmission each period P of own proposals and `KnownVotes` (L1, L2). `Persist` error: fail-stop. Guard refusal: no signature, the node continues. | ADR-0002, ADR-0005, ADR-0007, C2 |
| S-F2 equivocation detection | `cmd/byznode` (`byzantine` actor) sends two votes -> honest ingress -> `evidence` detector -> log event `equivocation_detected` -> `GET /evidence` -> `consensusctl evidence verify --genesis` (offline). | Evidence is in memory only and is lost on restart; the log event keeps it in full. | ADR-0006, C7 |
| S-06 / S-F6 crash and restart | `runtime` start -> `node` restart: delete temps, sync `blocks/` and `wal/` directories, replay blocks 1..B into `app`, load segment B+1, `New(restored)`, re-sign the loaded intents through the guard without `Persist`. Then block sync if behind. | Damaged block file, gap, damaged segment or a segment above B+1: start refused, no truncation. Residual RISK-16 (fsync honesty of the disk and OS). See C2 "Restart" and the C5 crash table. | ADR-0005, ADR-0006, C2, C5 |
| F-20 block sync (behind, with or without crash) | h+1 message -> h+1 buffer and `SyncDelay` (trigger b), or h+2 or higher message (trigger a) -> `BlockRequest` to the trigger peer, then the others in index order -> peer answers with `Network.Reply` -> `PrevHash`, `VerifyCommit`, `Valid` -> commit path. | Missing, late or invalid response: next peer. The attempt ends after one full rotation; `SyncDelay` starts again if the buffer is not empty. Responses from other connections have no effect. | ADR-0007, C2, C10 |
| S-03 / S-04 simulation and repeat | `cmd/sim` -> `sim/runner` (one goroutine for each seed) -> `sim` (virtual clock, faults, GST, `byzantine` actors, sim disk) -> `node` and core -> oracles (Agreement, Validity, Integrity, Liveness) -> event digest. | Invariant failure: `FAIL seed=<n> scenario=<name> invariant=<name>`, the repeat command with Go version and commit, exit 1. The repeat is exact only with the same commit and Go version. | ADR-0002, C8 |
| S-F5 partition 2 and 2 | `sim` faults split the network -> no quorum -> no decision; after heal -> retransmission and sync -> progress. | No progress and no fork during the partition; progress continues after heal (sim scenario). | ADR-0002, ADR-0007 |
| S-02 demo start | `make demo` (4 local processes, keys in `.demo/`) or `docker compose` (`keys` service, then node0..node2 honest image, node3 Byzantine image, one volume each). | Rollback of the compose demo: `docker compose down -v`. Recovery inside the cluster: F-09 and F-20 only. | ADR-0008, C7 r22 |

## In design now
none

## Change history
- 2026-12-09 — Architecture baseline accepted: ADR-0001..ADR-0008, contracts C1..C10 (owner Q-050..Q-053).
- 2026-12-10 — Walking skeleton froze C1, C2, C3, C4 and C10 with golden vectors (contracts r12, r13). Task message-validation: body layouts of `Tx`, `BlockRequest`, `BlockResponse` (r14). Task sim-faults: new disk port C11 (r15).
- 2026-12-11 — Task kv-app: App port gets `Execute` and `Get` (r16, owner Q-094). Task vote-conflicts: C1 inv. 4, votes stored by value (r17, owner Q-089).
- 2026-12-12 — Task wal-signguard: C5 record layouts, C6 status before start (r18). Task evidence: C7 Evidence JSON (r19). Task tcp-transport: MaxFrameSize 2 MiB (r20).
- 2026-12-13 — Task client-api: C2 `Query`, C6 clarifications, C7 CLI (r21). Task demo: `byznode`, `keygen --volumes --host-prefix`, compose `keys` service, two images (r22).
- 2026-12-14 — This overview made by migration (architect content) from the accepted records and the code at `main` 8d6cbeb. No new decision.
