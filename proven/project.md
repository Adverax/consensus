# Project profile

Status: approved
Revision: 11
Approval/source: r11 = r10 with F-17 written by the agents and approved by the owner (owner Q-138, 2026-12-13); task design-doc in M7. r10 = r9 with: milestones M3..M7 `continue`; no owner core review (Q-088); new task vote-conflicts (C1 revision, owner Q-089); approved by the owner in the same answers (2026-12-11). r9 = r8 with the fuzz times of the security baseline and the regression step `fuzz` (30 s per target in tasks; 5 min per target at checkpoints), approved by the owner (Q-083, 2026-12-11). r8 = r7 with the run budget 1000 USD, approved by the owner (Q-081, 2026-12-11). r7 = r6 plus a more exact wording of the factory session practice line (no material change; ratification RAT-26, pending). r6 = r5 plus `gofmt` in the Bash row and the factory session practice line of the mandate, approved by the owner (Q-073, 2026-12-10). r5 = r4 with one change, the run environment line of the factory mandate, as the owner selected it in Q-069 (2026-12-10); owner decision Q-069. r4 approved by the owner, Q-068 (OQ-39, 2026-12-10; sha256 8983eed1e7c70b8e3af511f1a859f3e689777f06be899583dfb12d158066d44d before this status change). Last approved revision: r3 — Q-051 (OQ-29, 2026-12-09; sha256 37678424c02b73a1dd8b4e29f50f1e0838a39bab156b8f24525650953dde5ee6 before its status change); copy with the later task-sequence and architecture-reference updates: `proven/history/project-r3.md` (sha256 3af26376969af61a157a79611c43523bb405a5a78ea8db116d5d5738509fd67e). r3 stays the authority until r4 is approved. Earlier: r2 — `proven/history/project-r2.md` (Q-035); r1 — Q-032.

## Owner communication
Language of the conversation: Russian. Language of the documents: English (documents in `proven/`). Public repository documents (README, design doc, code comments, logs): English (Q-007).
Technical level: technical. Detail: detailed
Other preferences: none. Source: owner answers Q-001, Q-002, Q-003
Documentation standard: ASD-STE100 (communication rules, section 5)

## Glossary
Project terms, one meaning each. Use them in all documents and messages.
| Term | Meaning | Not to be confused with |
|---|---|---|
| Validator | One of the n fixed nodes that sign proposals and votes. | Client (sends transactions only) |
| Honest node | A validator that obeys the protocol and the code of this project. | Correct block (a block that the application accepts) |
| Byzantine node | A validator that can send any message, or no message. Up to f validators. | Crashed node (an honest node that stopped) |
| f | The maximum number of Byzantine validators. n = 3f+1. Default: n = 4, f = 1. | — |
| Quorum | Votes of 2f+1 different validators for the same value in the same height, round and step. | Majority (n/2+1) |
| Height | The index of a block in the chain. | Round |
| Round | One attempt to decide a block at a height: propose, prevote, precommit. | Step |
| Step | One of propose, prevote, precommit in a round. | — |
| Proposer | The validator that proposes a block for a given height and round. | Leader in CFT protocols (stable leader) |
| Lock | The pair lockedValue/lockedRound of Algorithm 1. | Valid value (validValue/validRound) |
| Commit certificate | The set of 2f+1 or more signed precommits of different validators for one block in the same height and round. It is stored with the block. | Evidence |
| Equivocation | Two signed, conflicting messages of one validator for the same height, round and step. | Invalid message (bad signature, unknown sender) |
| Evidence | A data object that contains an equivocation. A third party can verify it without the node. | Slashing (punishment; out of scope) |
| GST | Global Stabilization Time: the unknown time after which the network delivers messages within a bound. | — |
| WAL | Write-ahead log: the durable record that a node writes before it signs or acts. | Block store |
| Retransmission | The periodic resend of own messages and known votes of the current height (F-22). | Gossip (relay through neighbors; after v1) |
| Block sync | The fetch of missed committed blocks with commit certificates by a known validator (F-20). | State sync (snapshots; non-goal) |
| Simulation run | One execution of the in-memory network with one seed. | Demo (real processes over TCP) |
| Seed | The number that sets all random choices of one simulation run. | — |
| Algorithm 1 | The pseudocode in Buchman, Kwon, Milosevic, "The latest gossip on BFT consensus" (2018). | — |

## Purpose and baseline
The product is an implementation of Byzantine fault tolerant (BFT) consensus in Go, on the base of Tendermint (Algorithm 1). Honest validators must decide the same blocks when up to f validators lie. The repository is public. It shows a complete and verifiable implementation of consensus in the Byzantine model.
Baseline: greenfield. The repository contains only a placeholder `README.md` and `CLAUDE.md`. Source: `docs/source/tz-bft-consensus.md` (owner input, not approved).

## Product baseline coverage
Disposition: settled | not applicable (reason) | deferred (owner, impact, decide by). Write the deferred topics in a different list.
| Area | Disposition | Source / reason / deferral |
|---|---|---|
| Users and scenarios | settled | TZ §1, §5, §9; Q-005, Q-006, Q-007 |
| v1 feature map | settled — F-01..F-17, F-19..F-22 in v1; F-18 deferred to after v1; CS-01..CS-07 with owner weights | TZ §3, §4, §5, §6, §7, §9; Q-008..Q-011, Q-025 |
| Nonfunctional requirements | settled — NFR-01..NFR-10; ASVS not applicable with STRIDE threat model in its place | TZ §2, §6, §7; Q-012, Q-014, Q-015, Q-022 |
| Data and legal | settled — no personal data; Apache-2.0; publish all with a redacted TZ | TZ §9; Q-016, Q-017, Q-021 |
| Budget and schedule | settled — no deadline, no money limit | TZ §10; Q-018 |
| Integrations and operations | settled — no external systems; local processes and docker-compose; no hosting; no CI (Q-038) | TZ §4; Q-015 |
| User interface | settled — no graphical user interface; CLI, logs, simulator output, HTTP API | Q-023 |

Deferred topics:
- F-18 gossip layer: owner; no effect on v1 boundaries (transport interface stays); after v1 (Q-009, CS-01).
- Numeric liveness bound (NFR-02): coordinator and architect; task level; decide by the contract of the invariant check task (F-13).
- CI: decided — no CI (Q-038).

## Users and scenarios
| ID | Actor and goal | Main flow, result and important failures | Source |
|---|---|---|---|
| S-01 | Reader (engineer who evaluates the implementation) wants to understand what the system guarantees. | Opens the repository. Reads the README (fault model, architecture diagram, limits) and the design doc. Result: the reviewer understands what the system guarantees and how it is built. | TZ §1, §9.2, §9.3 |
| S-02 | Reviewer or developer wants to see the cluster work. | Starts 4 validators as separate processes with one command; one validator is Byzantine. Result: the logs show the detection of the Byzantine node and that the height continues to increase. | TZ §9.4, §4 |
| S-03 | Developer wants to see one Byzantine scenario. | Runs one named scenario from TZ §5 with one command. Result: the expected result of TZ §5 occurs, and the invariant check passes. | TZ §5, §9.2 |
| S-04 | Developer wants to find and repeat a failure. | Runs 1000 or more simulation runs with random seeds. If a run fails, the output gives its seed. One command repeats the same run. | TZ §7, §4 |
| S-05 | Client wants to change the application state. | Sends a transaction to a validator. The validator broadcasts it to the other validators, a proposer puts it in a block, honest validators commit the block and apply it to the key-value store. The client uses the HTTP API of a node or the CLI tool (Q-006). Result: all honest validators show the same state hash at the same height. | TZ §3.7, §3.8 |
| S-06 | Honest validator crashes and starts again. | After restart, it signs nothing that conflicts with its previous signatures. It continues from the last durable state. Then it fetches the missed blocks with their commit certificates from other validators, verifies them and applies them in order (block sync, Q-005). | TZ §3.11, §5 |
| S-07 | Reader wants to compare the implementation with the paper. | Uses the specification map (F-19) to find, for each line of Algorithm 1, the code and the tests. | TZ preamble; Q-011; Q-019 |

Failure scenarios (TZ §5). Each gives the expected result.
| ID | Failure | Expected result | Source |
|---|---|---|---|
| S-F1 | The proposer sends different blocks to different validators. | Honest validators do not commit different blocks. The round completes or goes to the next round. | TZ §5 row 1 |
| S-F2 | A validator votes for two blocks. | The validator is detected; Evidence is made. | TZ §5 row 2 |
| S-F3 | A validator sends no messages. | The network continues (3 of 4 is 2f+1). | TZ §5 row 3 |
| S-F4 | A validator sends messages with bad signatures. | The messages are discarded and do not change the state. | TZ §5 row 4 |
| S-F5 | The network divides into 2 and 2. | No progress and no fork. After the network heals, progress continues. | TZ §5 row 5 |
| S-F6 | An honest validator crashes and starts again. | No double signature; the validator catches up by block sync (Q-005). | TZ §5 row 6 |

## v1 feature map
| ID | Feature and observable result | Scenarios | Priority / dependencies | Source |
|---|---|---|---|---|
| F-01 | Consensus state machine: rounds with propose → prevote → precommit as in Algorithm 1; proposer rotation by height and round; step timeouts that increase with the round. The state machine has no network and no timers: input messages and timeout events, output actions. | S-02..S-06, S-F1..S-F5 | must / F-04 | TZ §3.1, §3.2, §3.4, §7 |
| F-02 | Locks: lockedValue/lockedRound and validValue/validRound, with full tests. | S-F1, S-F5 | must / F-01 | TZ §3.3 |
| F-03 | Commit after 2f+1 precommits of different validators for one block in the same round; the commit certificate is stored with the block. | S-02, S-05 | must / F-01; delivered with F-06 in one task (RAT-03) | TZ §3.5 |
| F-04 | Signed messages (ed25519) and message validation: signature, sender in the validator set, valid height and round. Invalid messages are discarded. | S-F4 | must / — | TZ §2, §3.9 |
| F-05 | Equivocation detection for double prevote, precommit and proposal (same validator, height, round, step). Evidence that a third party can verify: the node keeps it, logs it and gives it through the HTTP API; a CLI command verifies it without the node. Blocks do not contain Evidence. | S-F1, S-F2, S-02 | must / F-04, F-21 | TZ §3.10; Q-010 |
| F-06 | Hash-linked chain: height, previous block hash, transactions, commit certificate of the previous block. | S-02, S-05 | must / F-01; delivered with F-03 in one task (RAT-03) | TZ §3.6 |
| F-07 | Deterministic key-value application; the state hash is in the block; the application validates blocks. | S-05 | must / F-06 | TZ §3.7, §6 Validity |
| F-08 | Minimal mempool: accept transactions, broadcast them to the other validators, include them in blocks. | S-05 | must / F-10 | TZ §3.8 |
| F-09 | WAL: no conflicting signature after restart; continue from the last durable state. | S-06, S-F6 | must / F-01 | TZ §3.11 |
| F-10 | Transport interface and deterministic in-memory network simulation: delays, losses, reorders, partitions; the same seed gives the same run. | S-03, S-04 | must / — | TZ §4 |
| F-11 | TCP transport: 4 validators as separate processes. | S-02 | must / F-10 interface | TZ §4 |
| F-12 | Byzantine test nodes for the six scenarios of TZ §5. | S-03, S-F1..S-F6 | must / F-01..F-10 | TZ §5 |
| F-13 | Invariant check after each simulation run: Agreement, Validity, Integrity, Liveness. | S-03, S-04 | must / F-10, F-12 | TZ §6 |
| F-14 | Mass simulation runner: 1000+ random seeds; one command repeats a failed seed. | S-04 | must / F-13 | TZ §7 |
| F-15 | Demo in two forms: `make demo` (4 local processes, needs Go) and docker-compose (needs only Docker). 4 validators, one Byzantine; logs show detection and progress. | S-02 | must / F-11, F-12 | TZ §9.4 |
| F-16 | README: fault model, architecture with a diagram, one-command cluster start, how to repeat a Byzantine scenario, limits, out-of-scope list. | S-01 | must / — | TZ §8, §9.2 |
| F-17 | Design doc "CFT vs BFT: what changes when nodes cannot be trusted". The agents write it from the code, the explanation notes, the ADRs and TZ §9.3; the owner approves it (Q-138, replaces Q-019 for F-17). | S-01 | must / readme | TZ §9.3; Q-019; Q-138 |
| F-18 | Gossip layer (libp2p gossipsub or own implementation). | S-02, S-05 | deferred: after v1 (CS-01) | TZ §4; Q-009 |
| F-19 | Specification map: each line of Algorithm 1 → code and tests; a link to the official Tendermint TLA+ specification with a name map. | S-01, S-07 | must / F-01, F-02 | TZ §7; Q-011 |
| F-20 | Block sync for a known validator that is behind: after a restart, and also when an honest validator without a crash missed a decided height because of message loss (it sees messages or blocks of a higher height). It fetches missed blocks with commit certificates, verifies the commit certificate (2f+1 precommits of different validators for that block in the same height and round) and applies them in order. No state snapshots (non-goal stays). | S-06, S-F6, S-04, S-F3 | must / F-03, F-06, F-09 | TZ §5 row 6; Q-005; coordinator proposal for the "behind without crash" trigger (see change history) |
| F-22 | Retransmission: the simulation can lose messages at any time; each node periodically sends again its own messages and the known votes of the current height, so that after GST all messages of honest nodes arrive. | S-04, S-F5 | must / F-10 | Q-008 |
| F-21 | Client interface: HTTP API on each node (submit transaction, read key, height and state hash), a CLI tool, and a load generator for the demo. | S-05, S-02 | must / F-07, F-08 | Q-006 |

Non-goals (TZ §8; the README states them): PoS economics and slashing as punishment (detection only); validator set changes; state sync for new nodes; BLS aggregation; smart contracts; DoS protection; production readiness.

## Anticipated changes
| ID | Change scenario | Weight (owner) | Timeframe | Source |
|---|---|---|---|---|
| CS-01 | Add a gossip layer (own or libp2p) in place of direct broadcast. | high | within 3 months after v1 | TZ §4; Q-009; Q-025 |
| CS-02 | Increase n (for example 7 or 10 validators, f = 2 or 3). | medium | after v1, no date | Q-025 |
| CS-03 | Add a second protocol (for example HotStuff) on the same chain, application and simulation. | low | after v1, no date | Q-025 |
| CS-04 | Add an own TLA+ specification of the core with a model check. | medium | after v1, no date | TZ §7; Q-011; Q-025 |
| CS-05 | Add validator set changes or state sync (now non-goals). | low | after v1, no date | TZ §8; Q-025 |
| CS-06 | Replace the application (a different deterministic state machine). | low | after v1, no date | Q-025 |
| CS-07 | Add a web dashboard with node status, heights and Evidence. | low | after v1, no date | Q-023; Q-025 |

## Nonfunctional requirements
| ID | Requirement, metric and conditions | Measurement | Source |
|---|---|---|---|
| NFR-01 | Safety: Agreement, Validity and Integrity hold in each simulation run. Integrity: each committed block has a commit certificate with 2f+1 or more valid precommit signatures of different validators for that block, in the same height and round with not more than f Byzantine validators, with any delays, losses, reorders and partitions. | Invariant check of F-13 after each run; zero violations in the mass run. | TZ §6 |
| NFR-02 | Liveness: after GST, with not more than f Byzantine validators, the height increases. Losses can occur before and after GST; retransmission (F-22) gives eventual delivery. Numeric bound: TBD (task level). | Invariant check of F-13. | TZ §6 |
| NFR-03 | Determinism: two simulation runs with the same seed give the same sequence of events and the same result. | Run one seed two times; compare the event logs. | TZ §4 |
| NFR-04 | Mass run in two modes. Quick mode: 100 random seeds with `-race`, as a part of `go test`, not more than 2 minutes on a developer laptop. Full mode: 1000 random seeds without `-race`, not more than 10 minutes on a developer laptop. The first task measures the targets. | Duration of each mode command. | TZ §7; Q-012 |
| NFR-05 | `go test -race` passes with no data race and no failure. It includes the quick mode of NFR-04. | `go test -race ./...` exit 0. | TZ §7; Q-012 |
| NFR-06 | Fault model: n = 3f+1 fixed validators, default n = 4, f = 1; partial synchrony. | Configuration and tests. | TZ §2 |
| NFR-07 | Observability: the demo logs show the detection of the Byzantine validator and the height increase. | Demo log inspection. | TZ §9.4 |
| NFR-08 | Security: OWASP ASVS not applicable; STRIDE threat model, fuzzing of message decoders, govulncheck, staticcheck; HTTP API reachable only from the local host. | Security baseline checks; threat model check before the first public push. | Q-022 |
| NFR-09 | Platforms: Linux and macOS with the latest stable Go; Windows only through Docker. | Tests run on macOS (owner laptop) and on Linux in a `golang` container (`make test-linux`); demo-smoke and compose-smoke. | Q-015; Q-038 |
| NFR-10 | Performance: no threshold, not a goal. The demo load generator prints transactions per second and mean time to commit on 4 local validators. The README says that performance is not a goal. | Load generator output. | Q-014 |

## Security baseline
Security level: OWASP ASVS not applicable (Q-022): the product has no end users, no accounts, no sessions and no personal data. In its place: the STRIDE threat model of stage 2, fuzzing of message decoders, govulncheck and staticcheck.
Applicable lists: none of the OWASP Top 10 lists as a whole; the threat model selects the applicable items (for example input validation of network messages).
HTTP API: reachable only from the local host (for docker-compose: ports published to the host loopback interface only); the README marks it as a demo interface (Q-022).
Threat model: `proven/architecture/threat-model.md` (not made; stage 2)
| Check | Tool and command | Blocking threshold | Status |
|---|---|---|---|
| Format | `test -z "$(gofmt -l .)"` | any file listed | proposed (r3) |
| Vet | `go vet ./...` | any finding | proposed (r3) |
| Static analysis | `staticcheck ./...` | any finding (staticcheck has no severity levels) | proposed (r3) |
| Dependency vulnerabilities | `govulncheck ./...` | reachable known vulnerability, also in the stdlib | proposed (r3) |
| Secret scanning | gitleaks on Git history and working tree (subcommand per pinned version) | one or more findings | proposed (r3) |
| Stdlib guard (PC-13) | `go list -deps` filter for non-standard packages; no `go.sum` | any output, or a `go.sum` file | proposed (r3) |
| Fuzzing of decoders | `go test -run='^$' -fuzz=<Target> -fuzztime=<T>`; 30 s per target in each task (between candidates and on the last candidate); 5 min per target at each factory checkpoint, run by the coordinator outside the factory sessions, before the owner answers (a crash reopens the task that owns the target) (Q-083) | one or more crashes | proposed (r3) |
Tools are installed with `go install <pkg>@<pinned version>` outside `go.mod`; pins in Makefile variables (`proven/architecture/skeleton.md`).

Exceptions (owner only): none
Release gate security items: threat model check, all checks above satisfactory, redacted TZ in place (Q-021), before the first public push.

## Integrations and operations
| System / API | Purpose | Quotas, prices, terms, SLA | Source |
|---|---|---|---|
| none | — | — | TZ; Q-013 |

API consumers: the CLI tool, the demo load generator and persons with curl on the local host (Q-006, Q-022); no external partners.
Background processes: validator processes only (consensus, retransmission, block sync). Data volumes and growth: small (demo and tests); not a goal (NG-07).
Hosting and region: none; local processes (`make demo`) and docker-compose (Q-015). Managed services: none. Operating budget: none (Q-018).
Operations: the developer or reviewer who runs the demo; no on-call, no alerts. Recovery: F-09 (WAL) and F-20 (block sync) only; no RPO or RTO targets (production readiness is a non-goal).
Public repository: GitHub; the owner does each push.

## User interface
Interfaces: no graphical user interface (owner, Q-023). CLI tool, structured node logs, simulator output and the HTTP API.
| ID | Screen and role | Scenarios / features | Key states | Source |
|---|---|---|---|---|
| UI-01 | Validator log output (developer, reviewer) | S-02, S-03 / F-15 | normal progress, detection of a Byzantine validator, partition stall, block sync | TZ §9.4 |
| UI-02 | Simulation runner output (developer) | S-04 / F-14 | all pass, failed seed with the repeat command, invariant that failed | TZ §7 |
| UI-03 | CLI tool and HTTP API responses (developer, reviewer) | S-05, S-F2 / F-21, F-05 | transaction accepted, key value, height and state hash, Evidence list, Evidence verification result | Q-006, Q-010 |

Platforms: Linux and macOS terminals; Windows through Docker (Q-015). Accessibility: not applicable (no graphical interface). Localization and tone: English, plain technical text (Q-007).
Brand and style: not applicable. Frontend performance: not applicable. SEO and consent: not applicable.

## Data and legal
Data: test keys, synthetic transactions, key-value state. No personal data in the source. License of the public repository: Apache-2.0 (Q-016). The public repository contains `proven/` and `docs/source/` (Q-017). Legal check: not done; an agent analysis is not legal advice.

## Budget and schedule
Schedule estimate (TZ §10): about 5–5.5 weeks; with F-20, F-21, F-22 and F-19, about 6–7 weeks at human pace (coordinator estimate). Deadline: none. Money limit for agents: none. Quality is more important than speed (Q-018). Owner time (Q-088, replaces Q-019 and Q-065): no owner review of the core tasks; the coordinator still writes the explanation notes; the owner approves the design doc that the agents write (F-17, Q-138); ratification batches wait until the release.

## Authoritative sources
| Path and section (repository-relative) | Revision/status | Authority / purpose |
|---|---|---|
| `docs/source/tz-bft-consensus.md` (sha256 `bc5f791d42f9b9e176d10a98413c5a2d6d6d8c92cf35f7aa63df50d00d72aa2a`; local only, excluded in `.gitignore`) | 2026-12-09, owner input; this profile interprets it with owner answers Q-004..Q-025 | Technical assignment (TZ). Product scope. The profile takes precedence where they differ. A redacted version replaces it before the first public push (Q-021). |
| Buchman, Kwon, Milosevic, "The latest gossip on BFT consensus", 2018 (arXiv:1807.04938), Algorithm 1 | external, published | Protocol behavior. Reference for line-by-line comparison. |

## Project constraints and invariants
| ID | Binding rule / preference / delegated choice | Source |
|---|---|---|
| PC-01 | Language: Go. | TZ title |
| PC-02 | The core obeys Algorithm 1 of the paper. | TZ §3.1 |
| PC-03 | Message signatures use ed25519 from the Go standard library. | TZ §2 |
| PC-04 | No third-party consensus libraries. | TZ §9.1 |
| PC-14 | Backend development uses Domain-Driven Design (domain model, ubiquitous language from the glossary, bounded contexts that the architect defines). Each feature has tests, also property-based tests for invariants. With PC-13, property tests use `testing/quick` and Go native fuzzing, unless the owner approves a library. | Q-020 |
| PC-15 | License: Apache-2.0. | Q-016 |
| PC-13 | Product code uses only the Go standard library. Check tools (for example govulncheck, staticcheck) run separately and are not in go.mod. Each new dependency needs owner approval. | Q-013 |
| PC-05 | The core does not know the network; the transport is behind an interface. | TZ §4 |
| PC-06 | Unit tests of the state machine use no network and no timers. | TZ §7 |
| PC-07 | The repository is public. | TZ §1, §9.1 |
| PC-08 | Public documents describe only this project. They do not call the project a teaching or training project. | TZ §9.3; Q-032 |
| PC-16 | The public repository contains `proven/` and `docs/source/`. Do not commit the verbatim TZ at any time: it is excluded in `.gitignore`, because a push publishes the full Git history. The redacted TZ that the owner gives is the committed source. | Q-017, Q-021 |
| PC-09 | The README lists the non-goals of TZ §8. | TZ §8 |
| PC-10 | The validator set is fixed and known before start. | TZ §2 |
| PC-11 | Delegated to the architect: message encoding, storage format, the minimum Go version in go.mod (in the limit of NFR-09), simulation design, package layout. | coordinator proposal |
| PC-12 | Repository and module name: `consensus` (`github.com/adverax/consensus`). The owner renames the repository and the folder before the first code commit. | Q-004 |

## Architecture baseline
Status: accepted (owner Q-050..Q-053, 2026-12-09)
Checked against profile revision: 3
Skeleton / SAAM evaluation / ADRs: `proven/architecture/skeleton.md`, `proven/architecture/saam-skeleton.md`, `proven/architecture/contracts.md`, `proven/architecture/threat-model.md`, ADR-0001..ADR-0008 accepted (owner Q-050; ADR-0003 ratified Q-052); reviews `proven/architecture/reviews/design-review-1.md` … `design-review-7.md` (final PASS)
Backend conventions: `proven/architecture/backend-conventions.md` (draft)
Walking skeleton task: walking-skeleton (contract `proven/tasks/walking-skeleton/goal.md` r1, approved Q-059; done 2026-12-10, candidate 533e4d1)
Risks settled or accepted for the skeleton, and POCs: no POC necessary (architect analysis); open: RISK-01, RISK-09..RISK-15 with agreed reduce responses
Check result and acceptance source: design reviews 1–7, final PASS (`proven/architecture/reviews/design-review-7.md`); owner acceptance Q-050..Q-053

### Task sequence
| # | Task ID | Title | Status |
|---|---|---|---|
| 1 | walking-skeleton | Walking skeleton: build, tools, sim and 4 TCP nodes reach height ≥ 1 | done |
| 2 | message-validation | Message validation and wire v1 | done |
| 3 | sim-faults | Simulation faults, GST, sim disk, crash hooks | done |
| 4 | consensus-core | Consensus core: Algorithm 1, locks, timeouts, rotation | done |
| 5 | lock-properties | Lock properties and adversarial schedules | done |
| 6 | chain-commit | Chain and commit certificates | done |
| 7 | kv-app | Key-value application | done |
| 8 | mempool | Mempool | done |
| 9a | vote-conflicts | Conflicting votes count for the quorum of their value (C1 revision, RISK-24, owner Q-089) | done |
| 9 | retransmission | Retransmission | done |
| 10 | wal-signguard | WAL and sign guard | done |
| 11 | evidence | Equivocation detection and Evidence | done |
| 12 | tcp-transport | TCP transport | done |
| 13 | block-sync | Block sync | done |
| 14 | invariants | Invariant checker | done |
| 15 | byzantine-nodes | Byzantine test nodes | done |
| 16 | mass-runner | Mass simulation runner | done |
| 17 | client-api | HTTP API, CLI, load generator | done |
| 18 | demo | Demo: make demo and docker-compose | done |
| 19 | spec-map | Specification map to Algorithm 1 and TLA+ | done |
| 20 | readme | README | done |
| 21 | design-doc | Design doc CFT vs BFT (agents write, owner approves; Q-138) | done |
| 22 | readme-link | README link to the design doc (Q-143) | done |
| 23 | pre-push-maint | Maintenance before the first push (Q-157; extent Q-164) | done |
| 24 | spec-map-tla-fix | TLA+ table corrections of the specification map (Q-160) | done |
| 25 | demo-smoke-wait | Demo smoke test waits for the Byzantine start line (Q-170) | in-progress |

## Design baseline
Status: not applicable (no user interface; owner Q-023) — stage 3 skipped

## Technical and operational environment
Go 1.27.5, stdlib only (ADR-0001), module `github.com/adverax/consensus` (PC-12). The walking skeleton is done (2026-12-10): build, tools, sim, TCP runtime, `GET /status`, demo and compose exist. Folder and `origin` are `consensus` (Q-054).

## Verification
The walking skeleton made and verified the commands below (`proven/tasks/walking-skeleton/evidence.json`). Without CI (Q-038), the delivery policy rule "Without CI" applies: at the start of each delivery, run govulncheck and the full e2e if the last run is unknown or older than one day.

### Test strategy
| Layer | Scope | Framework and command | Environment / data | Status |
|---|---|---|---|---|
| Backend unit | Core (one test group per Algorithm 1 rule, F-19 line IDs), vote sets, quorum, rotation, timeouts, codec, chain, app, mempool, Evidence, sign guard | `go test ./...` | in process | proposed (r3) |
| Property | `testing/quick`: codec round trip and canonical encoding, bit-flip rejection, quorum intersection, core idempotency, local lock rules, app determinism | `go test ./...` | in process; printed seed | proposed (r3) |
| Fuzz | All decoders; `FuzzCoreSequence` | security baseline | in process | proposed (r3) |
| Simulation scenarios | Happy path, S-F1..S-F6, review-driven scenarios (design reviews 1 and 2), invariants, determinism pairs, crash table | `go test -race ./...` | sim, synthetic keys from seeds | proposed (r3) |
| Quick mode | 100 random seeds with `-race`, ≤ 2 min (NFR-04) | `go test -race ./...` | sim | proposed (r3) |
| Full mode | 1000 seeds without `-race`, ≤ 10 min (NFR-04) | `make sim-full` | sim | proposed (r3) |
| Backend integration | 4 nodes with real TCP on `127.0.0.1:0` and real files | `go test -race ./...` | temp directories, ephemeral ports | proposed (r3) |
| API contract | HTTP API (C6) with httptest: T-18..T-22 | `go test ./...` | in process | proposed (r3) |
| Process end-to-end | 4 nodes + byznode, CLI tx, detection log, equal state hashes, `kill -9` and restart | `make demo-smoke` | local processes | proposed (r3) |
| Compose end-to-end | docker compose up, poll from host on 127.0.0.1, down -v | `make compose-smoke` | local Docker | proposed (r3) |
| Linux run | `go test -race ./...` in a `golang` container | `make test-linux` | local Docker | proposed (r3) |
| Frontend, browser end-to-end | not applicable (no UI and no browser client, Q-023) | — | — | not applicable |
| Migrations | not applicable (no database; a version byte fails fast) | — | — | not applicable |
| Load | not applicable (no performance target, NFR-10); `consensusctl load` prints tx/s | — | — | not applicable |
| External APIs, restore from backup | not applicable (no external systems; no operated service) | — | — | not applicable |

Smoke set: build; `go vet`; sim S-F1..S-F6 with one fixed seed each and one determinism pair; demo-smoke. Full end-to-end limit before `done`: 15 minutes (demo-smoke, compose-smoke, sim scenario commands); full mode keeps its NFR-04 limit; last recorded duration: none.
CI: none (owner Q-038).

### Regression steps
The steps of the full regression run (`proven-check regress`). Proposed in r3.

| Step | Command | Run |
|---|---|---|
| static | `make check` | parallel |
| vuln | `make vuln` | parallel |
| secrets | `make secrets` | parallel |
| test-race | `go test -race ./...` | alone |
| test-linux | `make test-linux` | alone |
| sim-full | `make sim-full` | alone |
| fuzz | `make fuzz FUZZTIME=30s` | alone |
| demo-smoke | `make demo-smoke` | alone |
| compose-smoke | `make compose-smoke` | alone |

## Deployment and operations
Environments: local only (macOS; Linux through Docker). No CI (Q-038). No staging, no production (NG-07).
Hosting ADR: ADR-0008 (accepted, owner Q-050): local processes and docker-compose, no hosting. Infrastructure as code: not applicable; `Dockerfile` and `docker-compose.yml` are reviewed as code. Pipeline: `make` targets; no artifact promotion.
Rollout strategy and rollback: not applicable; demo rollback is `docker compose down -v`. Feature flags: none.
Staging standing authorization for agents: not applicable (no staging). Production deployer: not applicable.
SLOs, alerts, runbooks: not applicable (no operated service). Backups and restore drills: not applicable (demo data is disposable). Dependency updates: no module dependencies; Go version compared with the latest stable release at the start of each delivery; tool pins reviewed each month. Cost alerts: not applicable.

## Working boundaries
Protected paths and branches: `main`; agents do not push. Local scoped commits: permitted; merge of done tasks into local `main`: permitted (Q-024). Push: only the owner.
Permitted resources and side effects: local processes, local ports, local Docker. No external services. No spend (Q-018 gives no limit, but no task needs spend).
Permitted network for agents (read-only downloads): the Go module proxy and checksum database for the Go toolchain and the pinned tools (`go install`), Docker Hub for the pinned `golang` image, `https://go.dev/VERSION?m=text` for the Go release check (r4; used by the walking skeleton).
Do not commit the verbatim TZ (`.gitignore`, PC-16). Before the first public push: the owner gives the redacted TZ (Q-021, OQ-23).
POC delegation: the coordinator can give approval for POCs without spend, without external side effects and without real data, with a timebox of 1 day or less (Q-024).
Standing delegation: the default classes of input contract section 2 — reversible ADRs that change no requirement, budget or accepted decision; interface contracts that change no approved requirement; versions, pins and thresholds in the limits of the approved NFRs and of the security baseline; weights and scenarios of a SAAM evaluation (Q-024).
Reserved for the owner (added items): new third-party dependencies (PC-13).
Standing permissions: agents can install govulncheck, staticcheck and gitleaks. No environment variables with secrets (Q-024).
Candidate identity exclusions: none
Check baseline: c2cf62e69f (r9: the done tasks before it — walking-skeleton, message-validation, sim-faults — passed the older, stricter step `fuzz-long` with 5 min per target; `proven-check` does not re-examine them against the new step table)
Stale after: 7 days

## Factory mandate
Only for factory mode (input contract, section 5.2). The driver reads this section. Keys, milestone IDs, values and commands stay in English.
Mandate status: approved (owner Q-068, profile r4; run environment Q-069, profile r5)
Scope and milestones:
| Milestone | Features (`F-` IDs) | Checkpoint (`stop` / `continue`) |
|---|---|---|
| M1 | F-04, F-10 (message-validation, sim-faults) | stop |
| M2 | F-01, F-02 (consensus-core, lock-properties) | stop |
| M3 | F-03, F-06, F-07, F-08 (chain-commit, kv-app, mempool) | continue |
| M4 | F-01, F-22, F-09 (vote-conflicts, retransmission, wal-signguard) | continue |
| M5 | F-05, F-11, F-20 (evidence, tcp-transport, block-sync) | continue |
| M6 | F-13, F-12, F-14, F-21, F-15 (invariants, byzantine-nodes, mass-runner, client-api, demo) | continue |
| M7 | F-19, F-16, F-17 (spec-map, readme, design-doc, readme-link, pre-push-maint, spec-map-tla-fix, demo-smoke-wait) | continue |
Stop after named tasks: none (after M2 the factory continues without milestone stops; owner Q-088)
Issue rule: on
Delegated technical authority: the default classes of input contract section 5.2 — ADRs that are easy to change back and change no requirement, budget or accepted decision; interface contracts that change no approved requirement; plus the standing delegation of the working boundaries (versions, pins and thresholds in the limits of the approved NFRs and the security baseline; SAAM weights and scenarios). Screens: not applicable (no user interface).
Reserved for the owner: stack and hosting ADRs, risk acceptance, threshold deviations, waivers, spend, new requirements, changes of scope, personal data and legal obligations; new third-party dependencies (PC-13); a change of a frozen contract (C1, C2, C3, C4, C10) that changes behavior; the approval of the F-17 design doc (the agents write it, Q-138); a push or any publication.
Permitted actions:
| Tool | Permitted | Source |
|---|---|---|
| Read, Glob, Grep | the checkout and the proven plugin (read-only) | default |
| Edit, Write | the checkout, not `.git/` and not protected paths | default |
| Bash | `go build`, `go vet`, `gofmt`, `go test`, `go run`, `go list`, `go mod verify`, `go version`, `go install` (pinned tools only), `make check`, `make vuln`, `make secrets`, `make fuzz`, `make sim-full`, `make demo`, `make demo-smoke`, `make compose-smoke`, `make test-linux`, `make fscheck`, `make tools`, `docker compose`, `docker build`, `docker run`, `docker volume`, `gitleaks`, `staticcheck`, `govulncheck`, the `proven-check` commands; read-only Git; `git add`, `git commit`, `git switch -c`, `git worktree add`, `git merge` in the checkout | verification section |
| Agent | `proven:*` agents | default |
Factory session practice (driver rules, r6): the driver already permits read-only programs (`cat`, `head`, `tail`, `grep`, `wc`, `sort`, `date`, `sleep` and others) as plain commands. It denies shell variables, `~`, `for`/`until` loops, heredocs without a delimiter, `python3`, `sed -i` and reads outside the project. Wait for a long check (for example the regression run of about 50 minutes) with a plain `sleep 540` and read its output with the TaskOutput or BashOutput tool, never with a Read of the temporary output file. Edit files with the Edit tool. `SendMessage` is not available in factory sessions: start a new agent with the full brief. Keep the long checks to the end of the session: do not end the session while a check runs. Run each check in the foreground with the Bash timeout 600000: `proven-check regress <task-id>` with the r9 step table ends within 10 minutes (if one step is longer, run the steps one at a time with `--step <name>`). Do not run a check in the background and do not try to wait for it: Claude Code blocks a foreground `sleep`, and the driver denies `Monitor` (r9). Before the session ends: commit the task records on the task branch, write `proven/tasks/<task-id>/outcome.json`, and switch the checkout back to `main` (r7).
Permitted network: the downloads of the working boundaries (Go module proxy and checksum database, Docker Hub `golang` image, go.dev VERSION).
Always denied as tool calls (a filter, not a sandbox; delivery policy section 13): `git push`, `git reset --hard`, `git clean`, deletion of branches and worktrees, production deployment, network access that the profile does not permit.
Budget: run 1000 USD, session 40 USD
Time limits: run 72h, session 240m
Release version: v1.0.0
Stop conditions: the defaults of delivery policy section 13; also stop when a task needs a change of a frozen contract (C1, C2, C3, C4, C10).
Local commits and merge into the local trunk: permitted. Push: not permitted.
Run environment: the owner's account, in an isolated clone `~/factory/consensus` made from the local repository, with no GitHub remote and a disabled push URL; Docker Desktop of the same account (owner Q-069, replaces the separate account of Q-067: Docker Desktop serves one macOS user). Residual: SSH key files in `~/.ssh` are readable by code that the agents run; the driver filter is not a sandbox. The owner fetches results from the clone.
The driver reads the lines above that start with "Mandate status:", "Stop after named tasks:", "Issue rule:", "Budget:", "Time limits:", "Release version:" and "Local commits", the milestone rows, and the commands in backticks in the Bash row. Keep their form.

## Open material questions
None. Stages 1 and 2 are complete; stage 3 is not applicable; the walking skeleton is done.
Owner actions outside the profile: approve the redacted TZ before the first public push (OQ-23).
Risk register: `proven/risks.md`. Open high-impact risks with agreed reduce responses: RISK-01, RISK-09, RISK-10, RISK-13, RISK-14, RISK-15 (RISK-18 closed by the walking skeleton). RISK-16 residual accepted by the owner (Q-053).
## Change history
- r11 — F-17 (also the "Reserved for the owner" line of the mandate, corrected by the coordinator after OQ-84: it now reserves only the approval): the agents write the design doc, the owner approves it (Q-138); design-doc task in M7 of the mandate and the plan. r10 sha256 before this change: cf8d5c110f6e633397fd6bef7ecb50e03d4b0b3207d1e8ca37aed7dd3eeb7f1e.
- r10 — after checkpoint M2: milestones M3..M7 continue without stops; the owner core review is cancelled and residual RISK-05 accepted (Q-088); RISK-24 response = C1 revision, new task `vote-conflicts` in M4 before retransmission (Q-089). r9 sha256 before this change: 24de42c14cb95fdeb833cfe0688ecacaa2f9fff412ccc388822ef3f062a3932b.
- r9 — fuzzing: 30 s per target in task regression runs (step `fuzz` replaces `fuzz-long`); 5 min per target at each factory checkpoint outside the factory (owner Q-083). Reason: a factory session cannot wait for a run of more than 10 minutes (Claude Code blocks foreground `sleep`; the driver denies `Monitor`); 13 targets × 5 min = 65 min. Practice line: run checks in the foreground (no background waits). Check baseline set to the last commit before r9 (c2cf62e69f). r8 sha256 before this change: b7f3ee8e88e5834100ce35ff4b21001ee9e37453e42902bd84666a4bab6278e1.
- r8 — factory mandate budget: run 1000 USD (was 400), session 40 USD unchanged (owner Q-081). r7 sha256 before this change: 5abf4895be23f7556f8fab329544daa2d8f5cd3388b449879a2893ee791f2ee5.
- r7 — factory session practice line: the exact wait command, and the end-of-session steps (outcome file, back to `main`), after the stop of run 2 (no material change; RAT-26). r6 sha256 before this change: a01a583785e3d6f63930ea0b2fb0d0bd2cb6b2d03bcd19577ec0b786833c8b18.
- r6 — factory mandate: `gofmt` permitted; factory session practice line (how to wait for long checks within the driver rules) after the stop of run 1 (owner Q-073). r5 sha256 before this change: 5581606ba68c10068d79521cfe1937d67c6b42b3fe56725d6c7428925609f80d.
- r5 — the run environment line of the factory mandate: isolated clone in the owner's account (owner Q-069; Docker Desktop serves one macOS user). r4 sha256 before this change: e804de2a0a03d973b81c2f3fa5201a18ead21e213c554edbacba832d84abff91.
- r4 — draft (factory readiness, 2026-12-10): owner core review per Q-065 (budget and schedule section); environment and verification text after the walking skeleton; stale folder-rename lines removed (Q-054); permitted network for agents; factory mandate section (budget, time limits, release version and run environment from owner Q-067). Not changed: requirements, NFRs, scope, constraints.
- r1 — draft from the TZ (2026-12-09). Batch 1 answers added (Q-004..Q-007). Batch 2 answers added (Q-008..Q-011). Batch 3 answers added (Q-012..Q-015). Batch 4 answers and the method rule added (Q-016..Q-020). Batch 5 answers added (Q-021..Q-025). All baseline areas have a disposition. Pre-approval corrections: verbatim TZ excluded from Git; HTTP API wording "local host"; F-20 also covers a validator that is behind without a crash (beyond Q-005: without it, one lost decision plus one silent Byzantine validator leaves 2 live validators and NFR-02 fails); S-07, F-08, S-05, PC-11 wording. Sent for owner approval.
- r3 — draft (stage 2): commit certificate wording with "same round" in the glossary, F-03, F-20 and NFR-01 (design review 1, DRV-01); NFR-04 and NFR-09 without CI (Q-038); security tooling baseline, test strategy, smoke set and regression steps (stage 2); CI: none.
- r2 — owner-directed wording change with the approval of r1 (Q-032): the word "teaching" removed from the purpose; each reference to a previous project removed; PC-08 restated. No requirement, scope, constraint meaning or decision changed.
