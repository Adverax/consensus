# Shared interface contracts (v1)

Status: proposed (revision 2, after design review 1)
Date: 2026-12-09
Profile revision: r2. Related ADRs: ADR-0002, ADR-0004, ADR-0005, ADR-0006, ADR-0007 (revision 2).
Rule: this file is the one authority for the contracts below. The walking skeleton freezes C1, C2, C3, C4 and C10. Later tasks give exact field lists in their contracts.
Revision 1 (reviewed): `reviews/design-review-1-candidate/contracts.md`.

## C1. Core port (package `internal/consensus`)
```go
type Input interface{ isInput() }
//   StartHeight{H}
//   ProposalIn{Proposal types.SignedProposal, Block types.Block}
//   VoteIn{Vote types.SignedVote}          // also the own votes; the node feeds them back
//   TimeoutIn{H, R, Step}
type Action interface{ isAction() }
//   SendProposal{Proposal types.Proposal, Block types.Block, Snap Snapshot}
//   SendVote{Vote types.Vote, Snap Snapshot}
//   ScheduleTimeout{H, R, Step, Delay}
//   Decide{H, R, Block types.Block, Commit types.Commit}
type Ports interface {
    GetValue(h types.Height) types.Block // synchronous, deterministic
    Valid(b types.Block) bool            // chain + application checks, includes VerifyCommit of b.LastCommit (C10)
}
type Snapshot struct {
    H types.Height; R types.Round; Step Step
    LockedRound types.Round; LockedBlock *types.Block // full block, nil if LockedRound = -1
    ValidRound  types.Round; ValidBlock  *types.Block // full block, nil if ValidRound = -1
}
func New(cfg Config, vs types.ValidatorSet, self types.ValidatorIndex, p Ports, restored *Snapshot) (*Machine, []Action)
func (m *Machine) Handle(in Input) []Action
func (m *Machine) KnownVotes() []types.SignedVote // current height, rounds 0..current round, own votes included
func (m *Machine) Height() types.Height
```
Invariants:
1. The same input sequence gives the same action sequence. The core has no goroutines, no time and no I/O.
2. The node checks the signature before the core. The node also makes sure that hash(Block) = Proposal.Value and that the height is the current height.
3. The core accepts a ProposalIn only from proposer(H, R) (Algorithm 1 proposal rule).
4. The core counts not more than one vote per validator per (H, R, type): the first vote that it receives. A duplicate or invalid input gives no action. The core does not panic on any input.
5. `Snap` in a send action is the snapshot directly after the transition that made that action.
6. Decide occurs only with the proposal of round R for Block and 2f+1 precommits of different validators for hash(Block) in the same round R. `Commit` contains only those precommits of round R. `VerifyCommit` (C10) accepts it. After Decide, the core gives no action for H until StartHeight(H+1).
7. `New(nil)` gives no action; the node then sends StartHeight.
8. `New(restored)` never calls `GetValue`. It returns one ScheduleTimeout for the restored step: propose → timeoutPropose(R), prevote → timeoutPrevote(R), precommit → timeoutPrecommit(R). These handlers are safe at any time in Algorithm 1: they prevote nil, precommit nil, or start round R+1.
9. The timeout for round r is `base + r*delta` for each step. Config gives the values.

## C2. Node (package `internal/node`)
| Port | Contract |
|---|---|
| `Network.Send(to, frame)` / `Broadcast(frame)` | Non-blocking, best effort, can drop. Never calls back into the node on the same stack. |
| `Timers.After(d, ev)` | The runtime later calls `OnTimer(ev)` on the node goroutine. |
| `Clock.Now()` | For logs only. Virtual time in the sim. |
| `WAL.Open(h)`, `Append(rec)`, `Sync()`, `ReadSegment(h)`, `DropBelow(h)` | C5. Data is durable only after `Sync` returns nil. `Open` fsyncs the directory. |
| `BlockStore.Append(block, commit)`, `Height()`, `LastHash()`, `Load(h)` | `Append` is durable on return (record + fsync). Directory fsync when the file is created. |
| `App.Apply(block)`, `App.StateHash()` | In memory. Rebuilt from the block store at start. |
| `Signer.Sign(signBytes)` | ed25519 is deterministic: the same bytes give the same signature. |
| Node methods `Start`, `OnMessage`, `OnTimer`, `SubmitTx`, `Query` | One goroutine only. Each call pushes to the input queue Q, then processes Q until it is empty. |

Current height: h = `BlockStore.Height()+1` = `core.Height()`.

Ingress rule:
1. Decode strictly (C4).
2. The sender index must be in the validator set, and the signature over the C3 sign bytes must be valid. For a proposal, hash(block) must equal Value and block.Height must equal H. If not, discard.
3. H < h: discard.
4. H = h: give the message to the Evidence detector, then push it to Q for the core.
5. H = h+1: put the message in the h+1 buffer. The buffer keeps not more than one message per validator per (R, kind), and not more than M lowest rounds per validator (M configured; the consensus-core task sets it). If the `SyncDelay` timer does not run, start it. If it fires and the height is still h, sync trigger (b) occurs.
6. H ≥ h+2: sync trigger (a).

Action processing, in the returned order:
- SendProposal / SendVote: (1) `WAL.Append(SignIntent)`; (2) `WAL.Sync`; (3) sign; (4) push the own signed message to Q; (5) `Network.Broadcast`.
- ScheduleTimeout: `Timers.After`.
- Decide: the commit path.

Commit path (the only path; Decide and sync both use it):
1. If H ≤ `BlockStore.Height()`, ignore. H must be `Height()+1`.
2. `BlockStore.Append(block, commit)`.
3. `App.Apply(block)`.
4. `WAL.Open(H+1)`, then `WAL.DropBelow(H+1)`.
5. Stop `SyncDelay`.
6. Push `StartHeight{H+1}` and then the h+1 buffer (sorted by round, kind, validator index) to the front of Q.

Restart:
1. B = `BlockStore.Height()`. Replay blocks 1..B into App.
2. If a segment above B+1 exists: refuse to start.
3. If segment B+1 has SignIntents: restored = the last Snap, and the sign guard loads all SignIntents of that segment. If not: restored = nil.
4. `New(restored)`. If restored is nil, push StartHeight(B+1).
5. Re-sign each SignIntent of segment B+1 (identical signature). Push the signed messages to Q in WAL order, and add the proposals to the retransmission set.

Retransmission: on each `RetransmitTick` (period P, configured), broadcast (1) the own signed proposals of all rounds of the current height and (2) `core.KnownVotes()`. The node does not relay proposals of other validators.

Sync (ADR-0007):
- Triggers (a) and (b) above. One attempt at a time; a trigger during an attempt does nothing.
- The node sends `BlockRequest{Height()+1}`, first to the validator that caused the trigger, then to the others in index order. Each request has a timeout.
- A response is accepted only if: its height = `Height()+1`; `block.PrevHash` = `LastHash()`; `VerifyCommit` (C10) accepts the commit; `Valid(block)` is true.
- An accepted response goes to the commit path, and the node sends the next request to the same peer.
- A missing, late or invalid response moves the request to the next peer. The attempt ends after one full rotation with no new block.
- Consensus continues during an attempt.
- A node answers `BlockRequest{x}` with the stored block and commit for x, or with `found=0`.

## C3. Sign bytes (canonical binary, big-endian)
| Field | Encoding |
|---|---|
| Domain | Fixed ASCII `consensus.sig.v1` (16 bytes) |
| Chain ID | u16 length + bytes (1..64) |
| Kind | u8: 1 proposal, 2 prevote, 3 precommit |
| Height | u64, ≥ 1 |
| Round | u32, ≤ 2^31−1 |
| ValidRound | proposal only: i32, −1..2^31−1, and ValidRound < Round |
| Value | u8 flag (0 = nil, 1 = present) + 32-byte block hash (C10) when present. A proposal always has flag 1. |
| Validator index | u16, < n |

The decoder rejects trailing bytes, flag values other than 0 or 1, unknown kinds and values out of range. Each value has exactly one encoding.

## C4. Wire format
- Frame: `u32 length | u8 type | body`. A fixed maximum frame size is checked before allocation. The tcp-transport task sets it; it must hold the largest permitted block.
- Types:
  - `Proposal{C3 fields, Block (C10), sig[64]}`
  - `Vote{C3 fields, sig[64]}`
  - `Tx{bytes}`: only the node that received the transaction from a client sends it. A node that gets a relayed transaction does not relay it again.
  - `BlockRequest{height u64}`: one height.
  - `BlockResponse{height u64, found u8, Block, Commit}`: one block.
  - `Hello{chainID, genesisHash[32]}`.
- TCP: each node dials each peer at its genesis `p2p_addr` and sends only on these outbound connections. Inbound connections are receive-only. Hello is not trusted: it only refuses a peer with a different chain ID or genesis hash. Message authenticity comes from C3 signatures.
- The sim carries the same frames.

## C5. WAL (one segment per height)
- File `wal/<H>.wal`. Header: magic + u8 version + u64 H.
- Record: `u32 len | u32 CRC-32C (Castagnoli) | payload`.
- Payload: `SignIntent{signBytes, Snap (C1), ProposalBlock (only for kind proposal)}`.
- `Open(H)` creates the file, fsyncs it and fsyncs the directory. `DropBelow(H)` deletes older segments after the commit; a missing delete has no effect (restart step 2 ignores segments ≤ B).
- Sign order: (1) Append, (2) Sync, (3) Sign, (4) Send.
- Sign guard: step order proposal < prevote < precommit. Refuse a lower (H, R, step) than the last signed. Refuse the same (H, R, step) with different sign bytes. Permit identical sign bytes again.
- Segment recovery: a torn tail record is truncated. A bad CRC not at the tail refuses the start.

Crash points:
| Crash after | State at restart | Result |
|---|---|---|
| SignIntent synced, before Sign | segment h has the record | Restore the snapshot; re-signature is identical. |
| Sign, before Send | same | Same; retransmission sends the message. |
| Decide, before Append | B = h−1, segment h | Restore the lock; the node decides again through retransmission or catches up through sync. |
| Append, before Open(h+1) | B = h, segment h ignored | Start h+1 with no lock. Correct, because h is decided. |
| Open(h+1), before the first SignIntent | B = h, empty segment h+1 | Start h+1 with no lock. |

## C6. HTTP API (stdlib `net/http`; default bind `127.0.0.1:<port>`)
| Endpoint | Result |
|---|---|
| `POST /tx` | JSON `{key, value}` → 202 `{tx_hash}` |
| `GET /kv/{key}` | 200 `{key, value, height}` or 404 |
| `GET /status` | `{validator_index, height, last_block_hash, state_hash}` |
| `GET /evidence` | JSON list of Evidence (C7 format) |

Errors: RFC 9457 `application/problem+json`. POST needs `Content-Type: application/json` (else 415). Non-loopback Host header: 421. Body over the limit: 413.

## C7. CLI and Evidence
- `consensusctl` commands: `put`, `get`, `status`, `evidence list`, `evidence verify --genesis <file> <evidence.json>` (offline), `keygen --n <n> --out <dir>`, `load`.
- Evidence JSON: `{chain_id, validator_index, kind, height, round, a:{sign_bytes_hex, signature_hex}, b:{…}}`.
- Verifier: decode a and b with C3; (chain, kind, H, R, validator) must be equal; the canonical sign bytes must not be equal; both signatures must be valid with the genesis key. For votes, only Value can differ. For proposals, Value or ValidRound can differ.
- The detector keeps not more than one Evidence per (validator, H, R, kind).

## C8. Sim runner
- Commands: `go run ./cmd/sim -seed <n> [-scenario <name>]`; `-mode quick|full -seeds <k>`.
- Quick mode prints its random base seed at start; `-base <n>` sets it. The smoke set and the determinism subset use fixed seeds.
- Seeds run in parallel in `internal/sim/runner`, one goroutine per seed. Results are printed in seed order.
- Event digest: SHA-256 over records, in order: each delivered input (virtual time, node, kind, frame hash), each timer fire, each action (virtual time, node, kind, content hash), each crash and restart, and the final chain of each node.
- Exit codes: 0 pass, 1 invariant failure, 2 usage or internal error. A failure prints `FAIL seed=<n> scenario=<name> invariant=<name>` and the exact repeat command, with the Go version and the commit.

## C9. Genesis and key files
- `genesis.json`: `{chain_id, validators:[{index, pubkey_hex, p2p_addr, http_addr}], timeouts}`. The node checks n = 3f+1 at start.
- Genesis hash: C10. Addresses and timeouts are not in the genesis hash.
- Key file: hex seed, mode 0600, generated locally, never committed.

## C10. Block, commit and genesis hash (frozen with the walking skeleton)
Header (canonical binary):
| Field | Encoding |
|---|---|
| Domain | `consensus.blk.v1` (16 bytes) |
| Chain ID | u16 length + bytes |
| Height | u64 |
| PrevHash | 32 bytes (at height 1: the genesis hash) |
| Proposer | u16 |
| TxsHash | 32 bytes: SHA-256 of the transaction list encoding |
| LastCommitHash | 32 bytes: SHA-256 of the LastCommit encoding; 32 zero bytes at height 1 |
| StateHash | 32 bytes: application state hash after the transactions of this block (execute before propose; `Valid` executes again and compares) |

- Block hash = SHA-256(header encoding).
- Block = header + transaction list + LastCommit.
- Transaction list: `u32 count`, then for each transaction `u32 len + bytes`. Content is opaque to the chain; the kv-app task defines content and limits.
- Commit: `u64 height | u32 round | 32-byte blockHash | u16 count | entries`. Each entry: `u16 index + sig[64]`. Entries in strictly ascending index order.
- `VerifyCommit(vs, chainID, H, blockHash, c)` is true only if: c.height = H; c.blockHash = blockHash; indexes strictly ascending (so distinct) and each in the set; each signature valid over the C3 precommit sign bytes (chainID, kind 3, H, c.round, Value = blockHash, index); count ≥ 2f+1.
- `VerifyCommit` is used by Decide output tests, by `Valid()` (LastCommit against block H−1), by sync and by the F-13 Integrity oracle.
- Genesis hash: SHA-256 of `consensus.gen.v1 | chainID (u16 length + bytes) | u16 n | for each validator in index order: u16 index + 32-byte public key`.
