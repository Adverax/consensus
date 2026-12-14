# Domain register

Last updated: 2026-12-14, migration in the demo-smoke-wait factory issue session
Reflects: tasks: walking-skeleton, message-validation, sim-faults, consensus-core, lock-properties, chain-commit, kv-app, mempool, vote-conflicts, retransmission, wal-signguard, evidence, tcp-transport, block-sync, invariants, byzantine-nodes, mass-runner, client-api, demo, spec-map, readme, design-doc, readme-link, pre-push-maint, spec-map-tla-fix

Keep the headings, the column names, the key `Reflects:`, the word `tasks:`, the IDs and the State values in English, also in a project with documents in a different language: `proven-check` reads them. The rules can be in the language of the project.

This register tells which business rules the system obeys at this time, where each rule comes from, and which tests prove it. It is a traceability index, as the requirements register is. It is not a source of approval: the approved contract or the profile gives each rule (input contract, section 2, domain register). If the register and its source do not agree, the source is correct: correct the register.

This is a draft. It was made by migration from the `C-` rows of the done task contracts. No row is `verified`: no contract, `state.md` or `evidence.json` names a test that proves one of these constraints.

## Invariants
ID: `INV-<n>`, one after the other. Do not use an ID again.
Source: `<task>/C-<n>` (a constraint of a task contract), or a profile ID (`F-<n>`, `S-<n>`, `NFR-<n>`, `CS-<n>`), or `ADR-<n>`. For an `inferred` rule, the source is the path of the code that shows it, in backticks.
State: accepted | implemented | verified | inferred | removed.
- `accepted`: an approved contract gives the rule; no done task implemented it yet.
- `implemented`: the code does it; no test proves it.
- `verified`: a test proves it. Name the test.
- `inferred`: the coordinator found it in the code; no record or test confirms it. Do not describe it as a fact.
- `removed`: the rule is not in effect any more. The row stays.
Tests: paths in backticks, with an optional `::TestName`, for example `internal/order/ship_test.go::TestShipOnce`. Write `-` in an empty cell. A `removed` row keeps its earlier tests as history; they need not exist.

| ID | Rule (plain words) | Entity | Source | State | Tests |
|---|---|---|---|---|---|
| INV-1 | A key file has mode 0600. A node never writes a key to a log. | Key file | walking-skeleton/C-04 | implemented | - |
| INV-2 | All random choices of the network model, the crash hooks and the disk model come from the seed of the run. Map order, goroutines, the wall clock and a global random source do not change a run. | Simulation run | sim-faults/C-01 | implemented | - |
| INV-3 | The same input sequence gives the same action sequence in the consensus core. Map iteration order does not change the actions or their order. | Consensus core | consensus-core/C-02 | implemented | - |
| INV-4 | `VerifyCommit` and the `Valid` rules are deterministic and pure. They use no goroutine, no time and no I/O, and they do not change their inputs. | Commit certificate | chain-commit/C-04 | implemented | - |
| INV-5 | Two simulation runs with the same seed give the same event digest. | Simulation run | kv-app/C-04 | implemented | - |
| INV-6 | The pool order, the block selection and the window do not depend on Go map iteration order. | Mempool | mempool/C-05 | implemented | - |
| INV-7 | Each simulation run gives the same event digest when it runs two times with the same seed and configuration. | Simulation run | block-sync/C-05 | implemented | - |
| INV-8 | A named simulation scenario has not more than f = 1 Byzantine validator. A crashed honest validator is not counted as Byzantine. Partitions end at or before GST. | Simulation scenario | byzantine-nodes/C-07 | implemented | - |
| INV-9 | A mix configuration has n = 4 and not more than f non-honest validators. It has no Byzantine validator together with a crash, except in S-F6. Partitions end at or before GST, PostLoss is not more than 0.1, and each crash has a restart. | Simulation scenario | mass-runner/C-06 | implemented | - |
| INV-10 | The default HTTP bind of a node is a loopback address. docker-compose publishes the HTTP ports on 127.0.0.1 only. | HTTP API | client-api/C-05 | implemented | - |
| INV-11 | The demo makes key files at demo start with mode 0600, never logs them and does not commit them. The `.demo` directory stays ignored by Git. | Key file | demo/C-04 | implemented | - |
| INV-12 | In the demo, each honest and Byzantine process binds its HTTP API to 127.0.0.1. Compose publishes each HTTP port only as `127.0.0.1:<port>:<port>`. No P2P port is published to the host. | HTTP API | demo/C-05 | implemented | - |

## Lifecycles
None recorded in the done contracts.
