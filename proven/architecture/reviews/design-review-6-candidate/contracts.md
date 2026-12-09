# Shared interface contracts (v1)

Status: proposed (revision 6, after design review 5; coordinator adjudication of R5-01..R5-08)
Date: 2026-12-09
Profile revision: r2 (approved); the commit certificate wording "same height and round" goes into r3 (pending owner approval, OQ-29); this contract is accepted only together with r3. Related ADRs: ADR-0002, ADR-0004, ADR-0007 (revision 4), ADR-0005 (revision 6), ADR-0006 (revision 4), ADR-0003 (revision 2).
Rule: this file is the one authority for the contracts below. The walking skeleton freezes C1, C2, C3, C4 and C10. Later tasks give exact field lists in their contracts.
Revision 1 (reviewed): `reviews/design-review-1-candidate/contracts.md`. Revision 2 (reviewed): `reviews/design-review-2-candidate/contracts.md`. Revision 3 (reviewed): `reviews/design-review-3-candidate/contracts.md`. Revision 4 (reviewed): `reviews/design-review-4-candidate/contracts.md`. Revision 5 (reviewed): `reviews/design-review-5-candidate/contracts.md`.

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
7. `New(nil)` gives no action, and `Height()` = 0 until the first StartHeight; the node then sends StartHeight. `New(restored)` has `Height()` = restored.H (R4-03).
8. `New(restored)` never calls `GetValue`. It returns one ScheduleTimeout for the restored step: propose → timeoutPropose(R), prevote → timeoutPrevote(R), precommit → timeoutPrecommit(R). These handlers are safe at any time in Algorithm 1: they prevote nil, precommit nil, or start round R+1.
9. The timeout for round r is `base + r*delta` for each step. Config gives the values.
10. The core discards each input other than StartHeight with H ≠ `Height()` (R2-07, R3-01).
11. A core made by `New(nil)` accepts the first `StartHeight{H}` for any H ≥ 1. For each core, after its height is set (by `New(restored)` or by the first StartHeight), `StartHeight{Height()+1}` clears all state of the current height, also when the core did not decide it (sync path). The core ignores any other StartHeight (R2-08, R3-01, R4-02).
12. The core stores votes and proposals of future rounds of the current height, so that the round skip (Algorithm 1, f+1 messages of a higher round) and a decision at a higher round work. Memory residual: T-09, NG-06 (R2-13).
13. Restore at the prevote step schedules timeoutPrevote at once (inv. 8); Algorithm 1 starts it only after 2f+1 prevotes of any value. This is an intended deviation (safe: an earlier nil precommit); the F-19 spec map records it (R2-14).
14. After a guard refusal (C2 step 0), the core is not rolled back: later snapshots can carry the state of the refused transition (for example a lock without a signed precommit). In Algorithm 1 locks only increase, so this is safe. A refused vote is not fed back, so liveness for that round depends on timeouts. The F-19 spec map records this (R4-09).

## C2. Node (package `internal/node`)
| Port | Contract |
|---|---|
| `Network.Send(to, frame)` / `Broadcast(frame)` | Non-blocking, best effort, can drop. Never calls back into the node on the same stack. |
| `Network.Reply(conn, frame)` | Sends on the connection `conn` that carried a request (used only for BlockResponse). Non-blocking, can drop; a closed `conn` drops the frame. The sim gives the same port (R3-04). |
| `Timers.After(d, ev)` | The runtime later calls `OnTimer(ev)` on the node goroutine. |
| `Clock.Now()` | For logs only. Virtual time in the sim. |
| `WAL.Open(h)`, `Recover(h)`, `Append(rec)`, `Sync()`, `ReadSegment(h)`, `DropBelow(h)` | C5. Data is durable only after `Sync` returns nil. Fault model: process crashes (kill -9) are covered and tested; power loss and OS crashes are handled with the same fsyncs, but tests cannot prove them, and an fsync after an earlier failed fsync can return nil on some systems without durability (RISK-16, owner decision OQ-31). `Open` fsyncs the directory. `Recover` truncates a torn tail (C5), then always fsyncs the segment, also when it truncated nothing (R4-04, R5-01). An error of `Append`, `Sync`, `Open` or `Recover` stops the node (fail-stop, R4-01). |
| `BlockStore.Append(block, commit)`, `Height()`, `LastHash()`, `Load(h)` | `Append` is durable on return (record + fsync). Directory fsync when the file is created. |
| `App.Apply(block)`, `App.StateHash()` | In memory. Rebuilt from the block store at start. |
| `Signer.Sign(signBytes)` | ed25519 is deterministic: the same bytes give the same signature. |
| Node methods `Start`, `OnMessage(from, conn, frame)`, `OnTimer`, `SubmitTx`, `Query` | One goroutine only. Each call pushes to the input queue Q, then processes Q until it is empty. `from` is the peer index for frames on an outbound connection that the node dialed, and `unknown` for frames on an inbound connection; `conn` identifies the connection for a reply. The sim gives the same values (R2-01). |

Current height (after `Start`): h = `BlockStore.Height()+1` = `core.Height()`.

Ingress rule:
1. Decode strictly (C4).
2. The sender index must be in the validator set, and the signature over the C3 sign bytes must be valid. For a proposal, hash(block) must equal Value and block.Height must equal H. If not, discard.
3. H < h: discard.
4. H = h: give the message to the Evidence detector, then push it to Q for the core.
5. H = h+1: give the message to the Evidence detector (R2-06), then put it in the h+1 buffer. The buffer keeps not more than one message per validator per (R, kind), and not more than M lowest rounds per validator (M configured; the consensus-core task sets it). Each authenticated h+1 message, also a duplicate or a message that the buffer drops, starts the `SyncDelay` timer if it does not run. If it fires and the height is still h, sync trigger (b) occurs. At the end of a failed sync attempt, if the buffer is not empty, start `SyncDelay` again (R2-03).
6. H ≥ h+2: sync trigger (a).

Action processing, in the returned order:
- SendProposal / SendVote: (0) sign guard check (C5) on the sign bytes; if it refuses: nothing is logged, no signature, the node logs an error and continues; if it passes: the guard records the intent at once, before `Append` (R4-01); (1) `WAL.Append(SignIntent)`; (2) `WAL.Sync`; an error in (1) or (2) stops the node (fail-stop: no signature and no further action until a restart; the real runtime exits with an error; the sim marks the node crashed) (R4-01); (3) sign; (4) push the own signed message to the back of Q; (5) `Network.Broadcast`. Thus each logged SignIntent passed the guard, and no two logged intents conflict (R2-05, R3-02, R4-01).
- ScheduleTimeout: `Timers.After`.
- Decide: the commit path.

Commit path (the only path; Decide and sync both use it):
1. If H ≤ `BlockStore.Height()`, ignore. H must be `Height()+1`.
2. `BlockStore.Append(block, commit)`.
3. `App.Apply(block)`.
4. `WAL.Open(H+1)`, then `WAL.DropBelow(H+1)`.
5. Stop `SyncDelay`.
6. Push `StartHeight{H+1}` and then the h+1 buffer (sorted by round, kind, validator index) to the front of Q; then clear the buffer (R3-11).

Restart:
1. B = `BlockStore.Height()` (after torn-tail recovery of `blocks.log`, C5). Replay blocks 1..B into App.
2. If a segment above B+1 exists: refuse to start. If segment B+1 is missing: `Open(B+1)`. If it exists: `Recover(B+1)` first (C5: truncate only a torn tail; then always fsync the segment, so that each record that the restart loads and re-signs is durable; an fsync error stops the node), then open it for append; never truncate whole records (R2-04, R3-03, R4-04, R5-01, R5-05).
3. If segment B+1 has SignIntents: restored = the Snap of the last logged SignIntent; if restored.H ≠ B+1, refuse to start (R4-03). The sign guard loads all SignIntents of that segment as its recorded state for rules (1), (2) and (3) (R4-01). If not: restored = nil.
4. `New(restored)`. If restored is nil, push StartHeight(B+1).
5. Only after step 2 fsync: re-sign each SignIntent of segment B+1 through step 0 (it passes by rule (1)) without a new `Append` (identical signature). Push the signed messages to Q in WAL order, and add the proposals to the retransmission set (R4-01).

Retransmission: on each `RetransmitTick` (period P, configured), broadcast (1) the own signed proposals of all rounds of the current height and (2) `core.KnownVotes()`. The node does not relay proposals of other validators.

Sync (ADR-0007):
- Triggers (a) and (b) above. One attempt at a time; a trigger during an attempt does nothing. Each attempt has an ID; each request timeout event carries the attempt ID and the height, and a timeout of another attempt has no effect (R2-15).
- The node sends `BlockRequest{Height()+1}`, first to the validator that caused the trigger (trigger (a): the sender of the h+2 or higher message; trigger (b): the validator whose h+1 message started `SyncDelay`), then to the others in index order (R3-09). When `SyncDelay` starts again after a failed attempt, the first peer is the signer of the first message of the h+1 buffer in its sort order (round, kind, validator index) (R4-06, R5-07). Each request has a timeout.
- A response is accepted only if: it arrives on the outbound connection to the peer of the current outstanding request; a frame from any peer other than the current one (also a late `found=0` or an invalid frame) has no effect on the attempt (R3-08, R4-07); its height = `Height()+1`; `block.PrevHash` = `LastHash()`; `VerifyCommit(vs, chainID, H, hash(block), commit)` is true; `Valid(block)` is true (R2-01, R2-02). A response on any other connection has no effect on the attempt.
- An accepted response goes to the commit path, and the node sends the next request to the same peer.
- A missing, late or invalid response moves the request to the next peer. The attempt ends after one full rotation with no new block.
- Consensus continues during an attempt.
- A node answers `BlockRequest{x}` with `Network.Reply` on the connection that carried the request (also an inbound connection: only public stored data goes out), with the stored block and commit for x, or with `found=0` (R2-01).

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
- TCP: each node dials each peer at its genesis `p2p_addr` and sends only on these outbound connections. Inbound connections are receive-only, with one exception: a `BlockResponse` goes back on the connection that carried the `BlockRequest` (R2-01). Hello is not trusted: it only refuses a peer with a different chain ID or genesis hash. Message authenticity comes from C3 signatures.
- The sim carries the same frames.

## C5. WAL (one segment per height)
- File `wal/<H>.wal`. Header: magic + u8 version + u64 H.
- Record: `u32 len | u32 CRC-32C (Castagnoli) | payload`.
- Payload: `SignIntent{signBytes, Snap (C1), ProposalBlock (only for kind proposal)}`.
- `Open(H)` creates the file with its header, fsyncs it and fsyncs the directory. `Open` of an existing segment with a full header opens it for append and never truncates whole records; `Recover(H)` runs first (R4-04). A segment whose header is shorter than the full header and that has no records is treated as empty and created again (R2-04). `DropBelow(H)` deletes older segments after the commit; a missing delete has no effect (restart step 2 ignores segments ≤ B).
- Sign order: (1) Append, (2) Sync, (3) Sign, (4) Send.
- Sign guard (runs before `WAL.Append`, C2). State: the recorded intents of the current height (sign bytes per (H, R, step)) and the highest recorded (H, R, step); an intent is recorded when it passes, before `Append`; at restart, the SignIntents of segment B+1 are loaded as the recorded state (R4-01). Rules, in this order: (1) permit sign bytes identical to a recorded intent; such an intent is not appended again: the node uses the same signature again (restart re-signature, or a core that emits the same message again) (R5-06); (2) refuse a lower (H, R, step) than the highest recorded (step order proposal < prevote < precommit); (3) refuse the same (H, R, step) with different sign bytes. A refusal gives no signature; the node logs an error and continues (R2-05).
- Record framing: `len` ≥ the minimum payload size of the file kind (SignIntent for WAL, block record for `blocks.log`); a smaller `len` is a bad record (R5-02).
- Segment recovery and `blocks.log` recovery, from the last whole valid record boundary to EOF: (1) if the region has only zero bytes, it is torn (some file systems extend the size before the data is durable); (2) else, if the region does not hold a complete record (a partial `len` or CRC field, or `len` longer than the remaining bytes), it is torn; (3) a torn region is truncated, and the file is fsynced. A complete record with a bad CRC refuses the start, also at the tail. A full-length header of zeros with no records counts as a short header (created again). Residual, accepted only by the owner (RISK-16): a bit flip in `len` of the last synced record can look torn and lose that intent; a torn write after a power loss can look like a complete record with a bad CRC and lock the node out (R2-10, R4-04, R5-02, R5-03).

Crash points:
| Crash after | State at restart | Result |
|---|---|---|
| SignIntent synced, before Sign | segment h has the record | Restore the snapshot; re-signature is identical. |
| Sign, before Send | same | Same; retransmission sends the message. |
| Decide, before Append | B = h−1, segment h | Restore the lock; the node decides again through retransmission or catches up through sync. |
| Append, before Open(h+1) | B = h, segment h ignored | Start h+1 with no lock. Correct, because h is decided. |
| Open(h+1), before the first SignIntent | B = h, empty segment h+1 | Start h+1 with no lock. |
| During BlockStore.Append (torn record) | torn tail truncated; B = h−1, segment h | Same as "Decide, before Append". |
| During Open(h+1) (partial header) | B = h, segment h+1 with a short header | Segment created again; start h+1 with no lock. |
| During DropBelow | B = h, old segments partly left | Old segments ≤ B are ignored. |
| Second crash after a restart with restored SignIntents | segment B+1 opened for append, records kept | Restore the same lock again (no truncation). |
| Torn SignIntent, restart, new append, crash | recovery truncated the torn tail before the open for append | Start succeeds; the lock of the last whole SignIntent is restored (R3-03). |
| Guard refused an intent, then crash | the refused intent was never logged | Restore the last logged lock; no second signature (R3-02). |
| Append returned, process crash before Sync, restart without power loss, later power loss | the intent is in the page cache at restart | Restart step 2 fsyncs the segment before step 5 re-signs, so a re-signed intent is durable; a later power loss cannot remove it (R5-01). |
| `Append` or `Sync` error | node stopped (fail-stop) before any signature of that intent | At restart the intent is either whole and synced (loaded into the guard state) or torn (truncated, never signed); no conflicting intent was logged after it (R4-01). |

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
| TxsHash | 32 bytes: SHA-256 of the transaction list encoding |
| LastCommitHash | 32 bytes: SHA-256 of the LastCommit encoding; at height 1, 32 zero bytes, and LastCommit is the empty encoding (height 0, round 0, 32 zero bytes, count 0) |
| StateHash | 32 bytes: application state hash after the transactions of this block (execute before propose; `Valid` executes again and compares) |

- Block hash = SHA-256(header encoding).
- Block = header + transaction list + LastCommit.
- Transaction list: `u32 count`, then for each transaction `u32 len + bytes`. Content is opaque to the chain; the kv-app task defines content and limits.
- Commit: `u64 height | u32 round | 32-byte blockHash | u16 count | entries`. Each entry: `u16 index + sig[64]`. Entries in strictly ascending index order.
- `VerifyCommit(vs, chainID, H, blockHash, c)` is true only if: c.height = H; c.blockHash = blockHash; indexes strictly ascending (so distinct) and each in the set; each signature valid over the C3 precommit sign bytes (chainID, kind 3, H, c.round, Value = blockHash, index); count ≥ 2f+1.
- `Valid(b)` checks, in addition to the application rules: the header domain and b.ChainID = the genesis chain ID (R3-07); b.Height = H; b.PrevHash = hash of block H−1 (genesis hash at H = 1); TxsHash = SHA-256(transaction list encoding); StateHash after execution (R2-02, R4-07); at H = 1: LastCommit is the empty encoding and LastCommitHash is 32 zero bytes (intended: not SHA-256 of the empty encoding); at H > 1: LastCommitHash = SHA-256(LastCommit encoding) and `VerifyCommit(vs, chainID, H−1, PrevHash, LastCommit)` (R3-06). The commit decoder accepts commit height 0 only as the LastCommit of block 1.
- Sync always calls `VerifyCommit(vs, chainID, H, hash(block), commit)`; it never takes the hash from the commit (R2-02).
- `VerifyCommit` is used by Decide output tests, by `Valid()`, by sync and by the F-13 Integrity oracle.
- Honest nodes can store different commits for one height (other 2f+1 subsets or a later round); the block hash fixes the LastCommit in block H. The invariants contract compares block hashes for Agreement and applies `VerifyCommit` to each stored commit and each LastCommit for Integrity (R2-12).
- Genesis hash: SHA-256 of `consensus.gen.v1 | chainID (u16 length + bytes) | u16 n | for each validator in index order: u16 index + 32-byte public key`.
