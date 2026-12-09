# SAAM evaluation: architecture skeleton

Status: draft (waits for the adversarial design review)
Date: 2026-12-09
Profile revision / task: profile r2 (approved Q-032, text ratified Q-035)
Scenario set source: use scenarios S-01..S-07, S-F1..S-F6 (profile r2); change scenarios CS-01..CS-07 with owner weights (Q-025). Weights of use scenarios: proposed `high` for each (each supports a "must" feature); this is a SAAM weight in the standing delegation (Q-024) — RAT-02.
Related ADRs: ADR-0001..ADR-0008 (proposed)
Author: proven:architect (stage 2 skeleton check, 2026-12-09). Recorded by the coordinator.

## Bounded contexts (common to all candidates)
| Context | Type | Owns |
|---|---|---|
| Shared kernel `types` | shared kernel | Height, Round, Hash, ValidatorIndex, ValidatorSet, Proposal, Vote, sign bytes, canonical codec |
| Consensus | core domain | Algorithm 1 round state, vote sets, locks, proposer rotation, timeout schedule |
| Chain | supporting | Block, header, commit certificate, verification, block store |
| Application | supporting (replaceable, CS-06) | KV state, state hash, block validation |
| Mempool | supporting | pending transactions |
| Evidence | supporting | equivocation detection, Evidence store, offline verification |
| Durability | supporting | WAL, sign guard, durable consensus snapshot |
| Node | application service | orchestration, retransmission, block sync logic, ingress validation |
| Networking | infrastructure | transport port, TCP adapter |
| Simulation | test support | scheduler, virtual clock, sim network, sim disk, faults, Byzantine actors, invariant checker, runner |
| Client | interface | HTTP API, CLI, load generator |

## Candidates
Notation: **[component]**, (connector).

**A. Deterministic reactive node (simplest viable; recommended).**
- **[Consensus core]** is a pure state machine `Handle(Input) []Action`: no goroutines, no time, no I/O.
- **[Node]** is a single-threaded object. It owns the core, **[Evidence]**, **[Mempool]**, **[Sign guard + WAL]**, **[Block store]**, **[Application]**, retransmission and block sync logic. It calls synchronous ports (WAL, BlockStore, App, Signer) and asynchronous ports (Network send and broadcast, best effort; Timers).
- A runtime calls the node on one goroutine (`OnMessage`, `OnTimer`).
- Sim runtime: one goroutine drives all N nodes with a discrete-event queue ordered by (virtual time, sequence), a seeded PCG source, **[Sim network]** (delay, loss, reorder, partition, GST), **[Sim disk]** (a crash drops unsynced data) and **[Byzantine actors]**. The (Network) connector carries the same frames as TCP.
- Real runtime: one event-loop goroutine per process; **[TCP transport]** reader and writer goroutines with bounded queues; wall-clock timers and **[HTTP API]** handlers send requests into the loop through channels.
- **[Invariant checker]** and **[Sim runner]**: seeds run in parallel, each seed single-threaded.

**B. Goroutine-per-node actors with an injected clock.** Each node is a goroutine with an inbox; the pure core is inside. The sim gives a fake clock; a sim network goroutine delivers after seeded delays. Same-seed determinism needs a controlled scheduler that runs one actor at a time and detects idle state.

**C. Reactor/service model (CometBFT-like).** Each node runs long-lived services (consensus, mempool, block sync, evidence, p2p switch) with their own goroutines and an internal event bus. The sim uses real goroutines with fake time.

Excluded by constraints: framework, database, third-party consensus library, external queue (PC-01, PC-04, PC-13). A loopback TCP network cannot replace the sim (NFR-03).

## Scenarios
| ID | Scenario | Weight | Source |
|---|---|---|---|
| S-01..S-07 | Use scenarios of profile r2 | high (proposed, RAT-02) | profile r2 |
| S-F1..S-F6 | Failure scenarios of profile r2 | high (proposed, RAT-02) | profile r2 |
| CS-01 | Gossip layer | high | Q-025 |
| CS-02 | Larger n | medium | Q-025 |
| CS-03 | Second protocol (HotStuff) | low | Q-025 |
| CS-04 | Own TLA+ specification | medium | Q-025 |
| CS-05 | Validator set changes or state sync | low | Q-025 |
| CS-06 | Other application | low | Q-025 |
| CS-07 | Web dashboard | low | Q-025 |

## Classification and change impact
| Scenario | A | B | C |
|---|---|---|---|
| S-01 reader | D | D | D |
| S-02 4 processes | D (real runtime) | D | D |
| S-03 named Byzantine scenario | D (Byzantine actor on the Network port) | D | I: fake services for each Byzantine node; moderate |
| S-04 repeat a seed (NFR-03) | D (one goroutine, virtual clock, seeded queue) | I: deterministic actor scheduler with idle detection; large; fragile | I: deterministic control of all service goroutines and the bus; large |
| S-05 transaction flow | D | D | D |
| S-06 / S-F6 crash and restart | D (sim disk; crash at each effect boundary) | I: crash points through the scheduler; moderate | I: crash points across services; large |
| S-07 spec map | D (one pure handler for each Algorithm 1 rule) | D | D (if the core stays pure) |
| S-F1..S-F5 | D | I for a repeatable S-F5 (same scheduler as S-04); moderate | I; large |
| CS-01 gossip | I: new gossip component wraps the Network port, removes duplicates by hash, uses Timers; node, core and sim network do not change; moderate | I: gossip goroutines join the scheduler; moderate–large | I: new gossip reactor on the bus; small–moderate |
| CS-02 larger n | D (n and f from genesis; quorum computed); compose and Makefile entries; small | same | same |
| CS-03 second protocol | I: new core package, node orchestration, WAL and sign-guard kinds; large | I; large | I; moderate–large |
| CS-04 own TLA+ | D (Inputs and Actions map to TLA+ actions; sim event log can feed trace validation) | I: weaker model–code match; moderate | I; moderate |
| CS-05 validator set changes / state sync | I: ValidatorSet by height, chain verification, block sync, core; large | I; large | I; large |
| CS-06 other application | I: new Application implementation; read endpoint and load generator; small | small | small |
| CS-07 web dashboard | I: HTTP endpoints and static files; queries through the loop; small–moderate | small–moderate | small (bus subscriptions) |

D = direct, I = indirect.

## Scenario interaction
- A: CS-03 and CS-05 (unrelated) both change Node, Consensus and Durability. Separation-of-concerns note; both have low weight; the node is specific to the protocol by design. Accept; do not add a protocol abstraction now. CS-01 changes only the Network side.
- B: the actor scheduler is shared by S-04, S-06, S-F5 and CS-01 (unrelated): a hot spot.
- C: the event bus is shared by S-04, CS-01 and CS-07 (unrelated).

## Comparison
- A is direct for each high-weight use scenario and for CS-04; CS-01 costs moderate work.
- B and C have large work on S-04 and S-06, the core promises of the TZ (RISK-01, RISK-10).
- C is a little better only for CS-01.

## Outside SAAM
See the NFR coverage table in `proven/architecture/skeleton.md`. Trade-off: one thread per seed (A) can be slow for NFR-04; seeds run in parallel; the walking skeleton measures it (RISK-12).

## Result
Select candidate A. No POC was used: analysis settles determinism of A, and NFR-04 feasibility does not select between candidates. Remaining risks: RISK-01, RISK-02, RISK-11, RISK-12. A new SAAM evaluation is necessary at CS-01 or CS-03.
Review evidence: pending (design review). Acceptance source: pending.
