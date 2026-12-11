# Task: Key-value application

Task ID: kv-app
Contract revision: 1
Status: draft (parked: OQ-48 — the work needs an operation of the application port that the frozen contract C2 does not name; see §Risks, assumptions and open questions)
Approval: pending. Not issued under the mandate: the issue rule does not permit a change of a frozen contract (mandate reserved item and stop condition; input contract 5.4 item 4). No contract review yet: the review runs on the revision after the owner answer.
Project profile: `proven/project.md` revision 10
Features / scenarios / NFRs / screens: F-07 ("Deterministic key-value application; the state hash is in the block; the application validates blocks"); S-05 ("all honest validators show the same state hash at the same height"); NFR-01 (Validity), NFR-03, NFR-04, NFR-05, NFR-06, NFR-09 (regression); NFR-08 (fuzzing of decoders); PC-02, PC-05, PC-06, PC-13, PC-14; threat model T-11 ("StateHash after execution, application rules"), T-21 ("Fuzz transaction decoder"); no screen (no user interface, Q-023)
Approved prototypes for UI changes: N/A (no user interface)
Baseline waiver: none

## Desired outcome and rationale
Each honest validator keeps a deterministic key-value state. A committed block changes the state only through its transactions, in list order. The block header carries the state hash after its transactions. The proposer computes that hash before it proposes, and each honest validator executes the transactions again, without a change of its state, and accepts the block only if the hash is equal and each transaction obeys the application rules (C10 StateHash and `Valid`; T-11). Thus all honest validators show the same state hash at the same height (S-05), and a Byzantine proposer cannot put a wrong state hash or a malformed transaction into the chain (NFR-01 Validity).

## Baseline and sources
- Code at `main` 9d3c82a (code outside `proven/` = merge 8fe31a8 of chain-commit candidate a4fd09b).
  - `internal/app/stub.go`: `Stub` — `Apply` does nothing; `StateHash` is a fixed value.
  - `internal/node/node.go`: `type App interface { Apply(b types.Block) error; StateHash() types.Hash }`; `ports.GetValue` builds a block with no transactions and `StateHash = App.StateHash()`; `ports.Valid` = `chain.CheckBlock` with `Expect.StateHash = App.StateHash()` (chain-commit A-02: compare without execution); commit path step 3 `App.Apply(block)`; `Start` does not replay the stored blocks into the App (C2 restart step 2 is not implemented; with the stub this has no effect).
  - `internal/sim/sim.go` and `internal/runtime/runtime.go`: both wire `app.Stub{}`; a sim restart builds a new node on the same block store with a new `app.Stub{}`.
  - `internal/types/block.go`: the C10 transaction list encoding (`u32 count`, then `u32 len + bytes` per transaction); `TxsHash`.
- `proven/architecture/contracts.md` r15: C10 StateHash ("application state hash after the transactions of this block (execute before propose; `Valid` executes again and compares)"), transaction list ("the kv-app task defines content and limits"), `Valid` ("in addition to the application rules"); C2 port row "`App.Apply(block)`, `App.StateHash()` — In memory. Rebuilt from the block store at start", commit path step 3, restart step 2 ("Replay blocks 1..B into App"); C4 body layouts item 1 (`Tx` body; "the kv-app task sets the content and its limits"); C6 `POST /tx` JSON `{key, value}`, `GET /kv/{key}`.
- ADR-0006 ("Application state is rebuilt by replay of blocks 1..B").
- Threat model r9: T-11, T-21.
- `proven/architecture/skeleton.md` §Proposed task sequence row 7 ("F-07 (block validity rules)"; T-11; depends on 6).
- `proven/plan.md` §Carried checks (chain-commit → kv-app, RAT-49); `proven/risks.md` RISK-26; chain-commit goal r4 A-02 (RAT-46).
- `proven/factory/readiness.md` §kv-app (sketch, not normative).

## Scope and non-goals
In scope:
- The transaction content, its canonical encoding, its limits and its decoder (R-01, A-01), with a fuzz target (R-08).
- The deterministic key-value state, its execution of a transaction list and its state hash (R-02, R-03, A-02).
- The C10 StateHash rule with execution: the proposer side (R-04) and `Valid` (R-05).
- The commit path step 3 with the real application (R-06), and the C2 restart step 2 replay of blocks 1..B into the App at start (R-07).
- The sim and the runtime use the key-value application in place of the stub (R-09).

Not changed: C1, C3, C4, C10 (C-01); the behavior that earlier task contracts fix (C-02); the `cmd/sim` flags, output lines and exit codes (C8). C2: see OQ-48.

Non-goals (other tasks, C-03):
- The mempool, transaction relay and the selection of transactions for a block (mempool, F-08): in this task `GetValue` still proposes an empty transaction list.
- The HTTP API, the JSON form of `POST /tx` and `GET /kv/{key}`, the CLI and the load generator (client-api, F-21).
- WAL, restart steps 1, 3–6 and the file block store (wal-signguard); block sync (block-sync).
- The F-13 Validity oracle (invariants); a Byzantine node that proposes invalid blocks in the sim (byzantine-nodes).

## Requirements
| ID | Requirement | Source / priority |
|---|---|---|
| R-01 | A transaction sets one key to one value. It has one canonical binary encoding (A-01). The decoder accepts exactly the canonical encodings in the limits of A-01 and rejects all other byte strings (also trailing bytes); it does not panic on any input. | F-07; C10 ("the kv-app task defines content and limits"); C4 body layouts item 1; C6 `POST /tx {key, value}`; ADR-0004 (one encoding per value) / must |
| R-02 | Execution of a transaction list on a state applies the transactions in list order; each transaction sets its key to its value (a later transaction for the same key replaces the value). The result depends only on the state and the list (deterministic; no time, no randomness, no map iteration order). A list with one invalid transaction (R-01), or more transactions than A-01 permits, is invalid and gives no state. | F-07 ("Deterministic key-value application"); NFR-03; ADR-0002 / must |
| R-03 | The state hash is a function of the full key-value state only (A-02): equal states give equal hashes; two states that differ in one key or one value give different hashes; the order of the earlier transactions has no effect other than through the state. | F-07 ("the state hash is in the block"); S-05; C10 StateHash / must |
| R-04 | The proposer block of height H has StateHash = the state hash after the execution of its transaction list on the state after block H−1 (C10 "execute before propose"); the proposer state does not change. | C10 StateHash; F-07 / must |
| R-05 | The node port `Valid(b)` is false if one transaction of b is invalid (R-01) or the list has more transactions than A-01 permits, or if b.StateHash ≠ the state hash after the execution of b's transaction list on the state after block H−1. `Valid` does not change the application state. All other C10 `Valid` rules stay as chain-commit R-02. | F-07 ("the application validates blocks"); C10 `Valid` ("StateHash after execution", "application rules"); T-11; carried check RAT-49 / must |
| R-06 | At the commit of block H (C2 commit path step 3), the application executes the block transactions; after it, `App.StateHash()` = the StateHash of block H. | C2 commit path; C10 StateHash; S-05 / must |
| R-07 | At node start, the application state is rebuilt by replay of the stored blocks 1..B in order (C2 restart step 2, ADR-0006); after it, `App.StateHash()` = the StateHash of block B (or the empty-state hash if B = 0). A stored block that the replay cannot execute stops the start with an error (no silent skip). | C2 restart step 2; ADR-0006; S-06 (continue from the last durable state) / must |
| R-08 | The transaction decoder has a Go fuzz target in the `make fuzz` set. | NFR-08 ("fuzzing of message decoders"); T-21 ("Fuzz transaction decoder"); profile §Security baseline / must |
| R-09 | The sim and the runtime use the key-value application; the stub is not used in product wiring. | F-07; S-05 / must |

## Constraints and invariants
Project constraints apply by reference: PC-02, PC-05, PC-06, PC-13, PC-14; ADR-0002 (no goroutines, wall-clock time or I/O in the domain packages and the node); ADR-0003 (layering; `internal/archtest`); ADR-0004 (canonical encodings, bit-flip property).
| ID | Constraint or invariant | Source |
|---|---|---|
| C-01 | C1, C3, C4 and C10 do not change, also the Go signatures of the C1 port. C2: only the change that the owner decides in OQ-48, if the owner approves one. If the work needs another change of a frozen contract, the task stops. | contracts.md line 6; profile §Factory mandate |
| C-02 | The behavior that earlier task contracts fix does not change. No existing test is removed, and no assertion of an existing test becomes weaker. Tests that compare the fixed stub state hash can change only to the empty-state hash of A-02, with the reason in the evidence. | delivery policy (regression) |
| C-03 | The task adds no behavior of a later task (§Scope and non-goals). | profile §Task sequence; `proven/plan.md` |
| C-04 | For a run without transactions, the sim stays deterministic (NFR-03): two runs with the same seed give the same event digest. The digest of the candidate can differ from the base only through the StateHash value (stub hash → empty-state hash); the evidence shows this. | NFR-03; C8 |

## Interface contracts
- The application port for the execution without a state change (R-04, R-05): open, OQ-48 (C2 is frozen; mandate reserved item). The owner decision sets the form.
- Transaction encoding and limits (A-01) and the state hash form (A-02): new; consumers mempool, client-api, invariants. Delegated interface contract (no approved requirement changes); ratification row after the owner answer.
- No wire frame, storage, CLI, HTTP or C1 change.

## Security
- Assets: the integrity of the application state and of the StateHash in each block (NFR-01 Validity).
- Trust boundary TB-1 (peer → node): the transaction list of a proposed block is untrusted until `Valid` (T-11). TB-4 (client → node) uses the same decoder later (client-api, T-21).
- Negative scenarios: a block with a wrong StateHash; a block with one malformed or over-limit transaction; a block with too many transactions; random bytes to the decoder (fuzz). AC IDs are given in the revision after OQ-48.
- ASVS: not applicable (profile §Security baseline, Q-022).

## Acceptance criteria
Not written in r1: the observable form of R-04 and R-05 depends on OQ-48. Sketch (not normative): decoder round trip and rejection table (R-01); bit-flip property (ADR-0004); execution determinism property with `testing/quick` (R-02); state hash equal/different properties (R-03); node test: a signed proposal with valid transactions and a correct StateHash gets a prevote for the block, the same block with a StateHash changed, with one malformed transaction, or with too many transactions gets a nil prevote, and the state hash of the node does not change during `Valid` (R-04, R-05); commit test: after Decide, `StateHash()` = block StateHash at each honest node (R-06, S-05); restart test in the sim: a node restarts after B ≥ 3 blocks with transactions and decides the next heights with the same state hash as the others (R-07); fuzz target for 30 s (R-08); the regression run (C-02, C-04).

## Verification and regression obligations
- `go test -race ./...`; `make check`; `make vuln`; `make secrets`; the full regression run `proven-check regress kv-app` with the r10 step table.
- Not available: none known.

## Delegated choices and preferences
- Delegated to the implementer: the internal form of the state (for example a map plus a sorted copy for the hash), test layout, helpers.
- Preference (not mandatory): compute the state hash on demand; the state is small (NG-07).

## Risks, assumptions and open questions
Risks: RISK-26 (open; trigger reached: this contract; the C10 execution in `Valid` needs an operation that the C2 `App` port does not name; parks this task, OQ-48); RISK-23 (open; test time of new property tests).

Open question (parks the task):
- OQ-48 (owner; reserved item "a change of a frozen contract (C1, C2, C3, C4, C10) that changes behavior" and the stop condition "stop when a task needs a change of a frozen contract"): C10 requires that the proposer executes the transactions before it proposes and that `Valid` executes them again without a state change. The C2 `App` port has only `Apply(block)` (state change at commit) and `StateHash()`. Alternatives and the recommendation: `proven/owner-queue.md` OQ-48 and `proven/risks.md` RISK-26. Effect: R-04, R-05, the AC list and the interface contract wait for the answer.

Assumptions (proposed; they go into the ratification list when the contract is issued):
| ID | Assumption | Alternatives and reason | Ratification |
|---|---|---|---|
| A-01 | Transaction encoding: `u8 op = 0x01 (set) | u16 keyLen | key | u32 valueLen | value`, big-endian. Key: 1..64 bytes, each byte in `A-Z a-z 0-9 . _ ~ -` (RFC 3986 unreserved; safe in the `GET /kv/{key}` path). Value: 0..1024 bytes, any bytes. At most 1000 transactions per block. A block with one invalid transaction is invalid (no skip). | Alternatives: any key bytes (less restrictive; path escaping in client-api); larger limits; skip invalid transactions (more permissive, and a proposer could fill blocks with garbage). Reason: restrictive for data and security; the largest block (about 1.1 MB) is below MaxFrameSize (4 MiB); easy to relax before the first release (ADR-0004: no compatibility obligation yet). | after OQ-48 |
| A-02 | State hash: SHA-256 of `consensus.kvs.v1` (16 bytes) `| u32 count |` then, for each key in ascending byte order, `u16 keyLen | key | u32 valueLen | value`. The empty state hashes the domain and count 0. A key set to an empty value is present (not deleted). | Alternatives: a hash chain over the applied transactions (depends on the history, not only the state; R-03 fails); a Merkle tree (proofs are not a v1 goal; more code). Reason: simple, canonical, a function of the state only; O(state) per hash is acceptable for the small v1 state (NG-07). | after OQ-48 |

## Stop and resource limits
The delivery policy and the factory mandate apply. Stop (mandate stop condition) if the work needs a change of C1, C2, C3, C4 or C10 that the owner did not approve.

## Change history
- r1 — draft (factory issue session, 2026-12-11). Parked on OQ-48 (RISK-26).
