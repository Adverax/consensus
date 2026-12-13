# Shared interface contracts (v1)

Status: accepted — revision 22 = revision 21 plus the section "C7 note (revision 22)" (the `byznode` flags and start line, the optional `keygen` flags `--host-prefix` and `--volumes` with their rerun rule, the compose key service and the two images; detail of C7 and C9 from `proven/tasks/demo/goal.md` r3, §Interface contracts, A-02, A-04, A-06, A-08); accepted (mandate) by the coordinator under the factory mandate (profile r10), task demo, RAT-175, 2026-12-13, pending owner ratification; no change of the C1..C6 or C8..C11 text. Revision 21: accepted — revision 21 = revision 20 plus the sections "C2 node method `Query` (revision 21)", "C6 clarifications (revision 21)" and "C7 note (revision 21)" (detail of C2, C6 and C7 from `proven/tasks/client-api/goal.md` r5, §Interface contracts, A-01..A-09, A-11); accepted (mandate) by the coordinator under the factory mandate (profile r10), task client-api (goal r5, C-01; contract review rounds 1–4 in `proven/tasks/client-api/review.md`), RAT-166, 2026-12-13, pending owner ratification; no change of the C1, C2, C3, C4 or C10 text. Revision 20: accepted — revision 20 = revision 19 plus the section "C4 maximum frame size (revision 20)" (the final MaxFrameSize value that C4 line 1 and clarification 2 give to the tcp-transport task); accepted (mandate) by the coordinator under the factory mandate (profile r10), task tcp-transport (goal r2, A-01, C-01; contract review round 1 in `proven/tasks/tcp-transport/review.md`), RAT-107, 2026-12-12, pending owner ratification; no other change of C1–C11. Revision 19: accepted — revision 19 = revision 18 plus the section "C7 Evidence JSON clarifications (revision 19)" (field types and value forms of the C7 Evidence JSON); accepted (mandate) by the coordinator under the factory mandate (profile r10), task evidence (goal r3, A-01, C-01; contract review rounds 1–2 in `proven/tasks/evidence/review.md`), RAT-99, 2026-12-12, pending owner ratification; no other change of C1–C11. Revision 18: accepted — revision 18 = revision 17 plus the section "C5 record layouts (revision 18)" and one line in C6 for a node that has not started; accepted (mandate) by the coordinator under the factory mandate (profile r10), task wal-signguard (goal r5, A-01 and A-09, C-01; contract review rounds 1–4 in `proven/tasks/wal-signguard/review.md`), RAT-89 and RAT-97, 2026-12-12, pending owner ratification; no other change of C1–C11. Revision 17: accepted — revision 17 = revision 16 plus the C1 change of inv. 4 (votes keyed by value; a conflicting vote stored only with f+1 other supporters and counted only for its value; derived bound), the matching sentence of inv. 6 (Commit entries) and the `KnownVotes` comment; the behavior change of the frozen C1 inv. 4 is approved by the owner (Q-089, answer to OQ-44; RISK-24); the exact text is accepted (mandate) by the coordinator under the factory mandate (profile r10), task vote-conflicts (goal r3), design by `proven:architect` (`proven/tasks/vote-conflicts/design-note.md`) with an independent design review (`proven/tasks/vote-conflicts/review.md` round 1, design verdict PASS), RAT-70, 2026-12-11, pending owner ratification; no other change of C1–C11. Revision 16: accepted — revision 16 = revision 15 plus the C2 `App` port change of section "C2 App port (revision 16)": two read-only operations `App.Execute(block)` and `App.Get(key)`; the behavior change of the frozen C2 is approved by the owner (Q-094, answer to OQ-48; RISK-26); the exact text and Go form are accepted (mandate) by the coordinator under the factory mandate (profile r10), task kv-app (goal r4), RAT-50, 2026-12-11, pending owner ratification; no other change of C1–C11. Revision 15: accepted — revision 14 plus the new section "C11. Disk port (revision 15)"; no change of C1–C10; coordinator under the factory mandate (profile r6), task sim-faults (goal r5, C-06), design by `proven:architect`, RAT-27 (first written as RAT-26; renumbered for an ID collision with `main`), 2026-12-10, pending owner ratification. Revision 14: accepted (mandate) — revision 13 plus the exact body layouts of `Tx`, `BlockRequest` and `BlockResponse` (section "Body layouts (revision 14)"); coordinator under the factory mandate (profile r5), task message-validation, RAT-13..RAT-16, 2026-12-10, pending owner ratification. Revision 13: accepted (delegated) — revision 12 (RAT-11, pending ratification) plus two clarifications found in slice S3 (section "Clarifications (revision 13)"); coordinator under the standing delegation (Q-024), RAT-12, 2026-12-10, pending owner ratification; revisions 12–15 ratified by the owner (Q-078, 2026-12-11)
Date: 2026-12-09
Profile revision: r2 (approved); the commit certificate wording "same height and round" goes into r3 (pending owner approval, OQ-29); this contract is accepted only together with r3. Related ADRs: ADR-0002, ADR-0004, ADR-0007 (revision 4), ADR-0005 (revision 9), ADR-0006 (revision 6), ADR-0008 (revision 2), ADR-0003 (revision 2).
Rule: this file is the one authority for the contracts below. The walking skeleton freezes C1, C2, C3, C4 and C10. Later tasks give exact field lists in their contracts.
Revision 1 (reviewed): `reviews/design-review-1-candidate/contracts.md`. Revision 2 (reviewed): `reviews/design-review-2-candidate/contracts.md`. Revision 3 (reviewed): `reviews/design-review-3-candidate/contracts.md`. Revision 4 (reviewed): `reviews/design-review-4-candidate/contracts.md`. Revision 5 (reviewed): `reviews/design-review-5-candidate/contracts.md`. Revision 6 (review stopped, superseded by Q-046): `reviews/design-review-6-candidate/contracts.md`.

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
func (m *Machine) KnownVotes() []types.SignedVote // current height, rounds 0..current round, all stored votes (inv. 4, also the stored conflicting votes), own votes included; order: round, kind, validator index, then store order (r17)
func (m *Machine) Height() types.Height
```
Invariants:
1. The same input sequence gives the same action sequence. The core has no goroutines, no time and no I/O.
2. The node checks the signature before the core. The node also makes sure that hash(Block) = Proposal.Value and that the height is the current height.
3. The core accepts a ProposalIn only from proposer(H, R) (Algorithm 1 proposal rule).
4. Votes (revision 17; owner Q-089, RISK-24; replaces "the core counts not more than one vote per validator per (H, R, type): the first vote that it receives"). The core stores votes by (H, R, kind, validator, value).
   (a) Duplicate: a vote whose (H, R, kind, validator, value) equals a stored vote gives no action and no state change, also with other signature bytes. The core keeps the first stored signed vote.
   (b) First vote: the first vote of a validator for (H, R, kind) is stored.
   (c) Conflicting vote: a vote of a validator that already has a stored vote of (H, R, kind) for another value is stored only if, before this input, f+1 or more validators other than the sender have a stored vote of (H, R, kind) for the same value. Otherwise it gives no action and no state change. The core does not keep a refused vote for later; the same vote is stored if it arrives again when the condition holds.
   (d) Bound: for each input sequence, a validator has not more than 1 + ⌊(n−1)/(f+1)⌋ stored votes per (H, R, kind) (2 for n = 4; 3 for each n = 3f+1 with f ≥ 2). The bound follows from (c).
   (e) Counts. Each count counts a validator not more than once. Value count (Algorithm 1 lines 28, 36, 44 with value nil, 49): the number of different validators with a stored vote of (R, kind) for the value. Any-value count (lines 34, 47): the number of different validators with one or more stored votes of (R, kind). Round skip (line 55): the number of different validators with a stored proposal or vote of round R.
   (f) An invalid input gives no action. The core does not panic on any input.
5. `Snap` in a send action is the snapshot after the `Handle` call that returned the action; when one `Handle` returns several sends, they carry the same Snap (R7-05).
6. Decide occurs only with the proposal of round R for Block and 2f+1 precommits of different validators for hash(Block) in the same round R. `Commit` contains only those precommits of round R. For each of these validators, `Commit` has its stored precommit of round R for hash(Block): one entry per validator, in ascending index order (r17). `VerifyCommit` (C10) accepts it. After Decide, the core gives no action for H until StartHeight(H+1).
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
| `WAL.Persist(intent)`, `Load(h)`, `Segments()`, `CleanTemps()`, `DropBelow(h)` | C5. `Persist` writes all of segment `intent.H` (the recorded intents of H, which include this intent as the last one) (R6-05) by atomic file replacement (C5 `WriteAtomic`). The intent is durable only when `Persist` returns nil. Each write makes a new file; no write goes into a file that was already written. Fault model: process crashes and power loss are covered, if the disk and the OS honor fsync and directory fsync and do not falsely report success for a directory fsync after an earlier directory fsync error; the sim disk model gives the evidence, not real hardware (RISK-16). An error of `Persist`, `Load`, `CleanTemps` or `Segments` stops the node (fail-stop). A `DropBelow` error is logged and the node continues (restart step 3 ignores old segments). |
| `BlockStore.Append(block, commit)`, `Height()`, `LastHash()`, `Load(h)`, `CleanTemps()` | `Append` writes `blocks/<H>.blk` by the C5 atomic procedure; durable when it returns nil. Any error stops the node. |
| `App.Apply(block)`, `App.StateHash()`, `App.Execute(block)`, `App.Get(key)` | In memory. Rebuilt from the block store at start. `Execute` and `Get` do not change the state (revision 16; see "C2 App port (revision 16)"). |
| `Signer.Sign(signBytes)` | ed25519 is deterministic: the same bytes give the same signature. |
| Node methods `Start`, `OnMessage(from, conn, frame)`, `OnTimer`, `SubmitTx`, `Query` | One goroutine only. Each call pushes to the input queue Q, then processes Q until it is empty. `from` is the peer index for frames on an outbound connection that the node dialed, and `unknown` for frames on an inbound connection; `conn` identifies the connection for a reply. The sim gives the same values (R2-01). |

### C2 App port (revision 16; owner Q-094; task kv-app)
```go
type App interface {
	Apply(b types.Block) error                 // commit path step 3; restart step 2 (replay)
	StateHash() types.Hash                     // state hash of the current state
	Execute(b types.Block) (types.Hash, error) // no state change
	Get(key []byte) (value []byte, ok bool)    // no state change
}
```
1. `Execute(b)` returns the state hash after the transactions of `b`, in list order, on the current state, or an error if `b` is invalid for the application (the kv-app task gives the application rules). It does not change the state. It is deterministic: the same state and the same block give the same result.
2. If `Execute(b)` returns `(h, nil)`, then after `Apply(b)` returns nil, `StateHash()` = h.
3. `GetValue` sets the StateHash of the proposed block to the hash that `Execute` gives for the block with its transaction list (`Execute` does not read the StateHash field). `Valid(b)` is false if `Execute(b)` returns an error or if b.StateHash ≠ the hash that `Execute(b)` returns (C10 StateHash: "execute before propose; `Valid` executes again and compares").
4. `Get(key)` returns the value of `key` in the current state and `ok` = true, or `ok` = false if the state has no such key. It does not change the state. The node calls it only on its goroutine, through `Query` (C6 `GET /kv/{key}`).
5. Not changed: the commit path, the restart steps, the sync acceptance rules, the earlier rules of `Apply` and `StateHash` (item 2 only relates `Execute` to them), C1, C3, C4, C10.

Current height (after `Start`): h = `BlockStore.Height()+1` = `core.Height()`.

Ingress rule:
1. Decode strictly (C4).
2. The sender index must be in the validator set, and the signature over the C3 sign bytes must be valid. For a proposal, hash(block) must equal Value and block.Height must equal H. If not, discard.
3. H < h: discard.
4. H = h: give the message to the Evidence detector, then push it to Q for the core.
5. H = h+1: give the message to the Evidence detector (R2-06), then put it in the h+1 buffer. The buffer keeps not more than one message per validator per (R, kind), and not more than M lowest rounds per validator (M configured; the consensus-core task sets it). Each authenticated h+1 message, also a duplicate or a message that the buffer drops, starts the `SyncDelay` timer if it does not run. If it fires and the height is still h, sync trigger (b) occurs. At the end of a failed sync attempt, if the buffer is not empty, start `SyncDelay` again (R2-03).
6. H ≥ h+2: sync trigger (a).

Action processing, in the returned order:
- SendProposal / SendVote: (0) refuse (log, nothing written, no signature) an intent whose H ≠ `BlockStore.Height()+1` or whose Snap.H ≠ H (R7-02); then the sign guard check (C5) on the sign bytes; if it refuses: nothing is written, no signature, the node logs an error and continues; if it passes: the guard records the intent at once, before `Persist`; (1) `WAL.Persist(intent)`; (2) an error in (1) stops the node: no signature and no other action until a restart (the real runtime exits with an error; the sim marks the node crashed); (3) sign — only after the directory fsync of (1) returned nil; (4) push the own signed message to the back of Q; (5) `Network.Broadcast`. Thus each intent in a durable segment passed the guard, and no two such intents conflict (R2-05, R3-02, R4-01, Q-046).
- ScheduleTimeout: `Timers.After`.
- Decide: the commit path.

Commit path (the only path; Decide and sync both use it):
1. If H ≤ `BlockStore.Height()`, ignore. H must be `Height()+1`.
2. `BlockStore.Append(block, commit)`.
3. `App.Apply(block)`.
4. `WAL.DropBelow(H+1)`. The node does not create segment H+1 here; `Persist` creates it at the first intent of H+1.
5. Stop `SyncDelay`.
6. Push `StartHeight{H+1}` and then the h+1 buffer (sorted by round, kind, validator index) to the front of Q; then clear the buffer (R3-11).

Restart:
1. `WAL.CleanTemps()` and `BlockStore.CleanTemps()` delete each `*.tmp` file (never renamed, so their intents were never signed). Then make the observed state durable: `Sync` the `blocks/` directory and the `wal/` directory. The node reads or acts on no entry before these syncs. An error stops the node (R6-01).
2. B = `BlockStore.Height()`. Block files 1..B must be present with no gap, and each must be valid (C5). A damaged block file, or a block file after a gap, makes `Height()` return an error, and the start is refused (R6-06). Replay blocks 1..B into App.
3. If a segment above B+1 exists, refuse to start. `DropBelow(B+1)` (an error is logged; the node ignores segments ≤ B). Step 1 made the block files 1..B durable before this deletion (R6-01).
4. If segment B+1 exists: `Load(B+1)` — any damage (C5 validation) refuses the start, and the node never truncates (step 1 already made the segment durable); restored = the segment Snap (the Snap of the last intent); if restored.H ≠ B+1, refuse to start; the guard loads all intents of the segment as its recorded state for rules (1), (2) and (3). If segment B+1 does not exist: restored = nil. (The restart `Rewrite` of revisions 7–8 is removed: step 1 makes the same rename durable, R7-01.)
5. `New(restored)`. If restored is nil, push StartHeight(B+1).
6. Only after the directory syncs of step 1 returned nil: re-sign each loaded intent through step 0 — the height check uses the intent H and the segment Snap, which step 4 already checked; the guard passes it by rule (1) — without `Persist` (identical signature). Push the signed messages to Q in segment order, and add the proposals to the retransmission set.

Retransmission: on each `RetransmitTick` (period P, configured), broadcast (1) the own signed proposals of all rounds of the current height and (2) `core.KnownVotes()`. The node does not relay proposals of other validators.

Sync (ADR-0007):
- Triggers (a) and (b) above. One attempt at a time; a trigger during an attempt does nothing. Each attempt has an ID; each request timeout event carries the attempt ID and the height, and a timeout of another attempt has no effect (R2-15).
- The node sends `BlockRequest{Height()+1}`, first to the validator that caused the trigger (trigger (a): the sender of the h+2 or higher message; trigger (b): the validator whose h+1 message started `SyncDelay`), then to the others in index order (R3-09). When `SyncDelay` starts again after a failed attempt, the first peer is the signer of the first message of the h+1 buffer in its sort order (round, kind, validator index) (R4-06, R5-07). Each request has a timeout.
- A response is accepted only if: it arrives on the outbound connection to the peer of the current outstanding request; a frame from any peer other than the current one (also a late `found=0` or an invalid frame) has no effect on the attempt (R3-08, R4-07); its height = `Height()+1`; `block.PrevHash` = `LastHash()`; `VerifyCommit(vs, chainID, H, hash(block), commit)` is true; `Valid(block)` is true (R2-01, R2-02). A response on any other connection has no effect on the attempt.
- An accepted response goes to the commit path, and the node sends the next request to the same peer.
- A missing, late or invalid response moves the request to the next peer. The attempt ends after one full rotation with no new block.
- Consensus continues during an attempt.
- A node answers `BlockRequest{x}` with `Network.Reply` on the connection that carried the request (also an inbound connection: only public stored data goes out), with the stored block and commit for x, or with `found=0` (R2-01).

### C2 node method `Query` (revision 21, task client-api, A-06, A-11)
This block adds detail to the C2 node methods row, which names `Query`. It does not change the C2 text or the order or effect of the C2 steps.
- Go form: `func (n *Node) Query(key []byte) (value []byte, ok bool, height types.Height, err error)`.
- It runs on the node goroutine, like the other node methods.
- `value` is a copy. `ok` is false if the state has no such key. `height` is `BlockStore.Height()` at the read, so it is the committed height of the state that gave the value.
- It changes no state and sends no frame. A block store error in the height read stops the node (C2 fail-stop). After a fail-stop, `err` matches `node.ErrStopped`.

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

### Encoding clarifications (revision 12, walking skeleton; frozen by its golden vectors)
1. Frame type codes: Proposal = 1, Vote = 2, Tx = 3, BlockRequest = 4, BlockResponse = 5, Hello = 6.
2. Frame `length` counts the type byte and the body (1..MaxFrameSize). MaxFrameSize is 4 MiB in the walking skeleton; tcp-transport sets the final value.
3. "C3 fields" in the `Proposal` and `Vote` bodies are the full C3 sign bytes, with the domain string: Proposal body = `signBytes | Block | sig[64]`, Vote body = `signBytes | sig[64]`.
4. A nil Value in C3 is the single byte `0x00` (no hash bytes).
5. The C3 decoder accepts any u16 validator index; the node and signature verification reject an index outside the validator set (C2 ingress step 2).
6. Chain ID length: 1..64 in C3, Hello and the genesis hash. The C10 header decoder accepts a u16 length; `Valid` compares the chain ID with the genesis chain ID.
7. The block decoder checks the header domain, rejects block height 0, and enforces the C10 LastCommit rule at height 1 (only the empty encoding) and at height ≥ 2 (commit height ≥ 1). A standalone commit decoder rejects height 0 and a round above 2^31−1.
8. In Go, `types.Round` is `int32` (−1 = no round, for C1 snapshots); on the wire a round is a u32 in 0..2^31−1.

### Clarifications (revision 13, walking skeleton)
1. C6: at height 0 (no committed block), `last_block_hash` is the genesis hash (C10), the same value that `BlockStore.LastHash()` gives.
2. C9: `timeouts` is `{base_ms, delta_ms}`; the same base and delta apply to the propose, prevote and precommit steps (C1 inv. 9). Later tasks can split them per step with a new contract revision.

### Body layouts (revision 14, task message-validation; frozen by its golden vectors)
Line 6 lets later tasks give exact field lists. These layouts add detail to the C4 types. They do not change the frame header, `Proposal`, `Vote`, `Hello`, C3 or C10. Each value has exactly one encoding. Each decoder rejects trailing bytes.
1. `Tx` body = `u32 len | bytes`. `len` = body length − 4, and `len` ≥ 1. This is the same form as one entry of the C10 transaction list. The content is opaque; the kv-app task sets the content and its limits (C10). In this revision, the only upper size limit is MaxFrameSize (RAT-13, RAT-14).
2. `BlockRequest` body = `u64 height`, exactly 8 bytes, any value (one height, T-32). A node answers each request as C2 says, also height 0, with `found` = 0 when it has no block (RAT-16).
3. `BlockResponse` body = `u64 height | u8 found`, then: if `found` = 0, no more bytes, and `height` can be any value; if `found` = 1, the C10 block encoding, then the C10 standalone commit encoding. The decoder rejects `found` other than 0 or 1, and for `found` = 1 a block height ≠ `height` or a commit height ≠ `height` (so `found` = 1 has `height` ≥ 1, because the C10 decoders reject height 0). The decoder does not check signatures, the hash link or `VerifyCommit`; the sync acceptance rules of C2 do (RAT-15).

### C4 maximum frame size (revision 20, task tcp-transport, A-01)
MaxFrameSize is 2 MiB (2 097 152 bytes); it replaces the walking-skeleton value of clarification 2. The largest permitted frame (a `BlockResponse` with `found` = 1, a block of 1000 transactions of 1095 bytes, a 64-byte chain ID, and a LastCommit and a commit of 1000 entries each) has a `length` of 1 231 324 bytes (RAT-107).

## C5. WAL and block files (atomic file replacement, owner Q-046)
Atomic procedure `WriteAtomic(dir, name, content)`:
1. If `name.tmp` exists, remove it.
2. Create `name.tmp` with `O_CREATE|O_EXCL|O_WRONLY`, mode 0600.
3. Write all content.
4. `Sync` the file.
5. `Close` the file.
6. `Rename(name.tmp, name)`.
7. Open the directory, `Sync` it, close it.

Any step error: the procedure returns the error, and the caller stops the node. The procedure never does a second `Sync` on a file whose `Sync` failed: a new write uses a new file. A directory cannot be new: after a directory `Sync` error, a later directory `Sync` of the same directory can return nil without durability on some systems — residual RISK-16, owner OQ-32 (R6-02). A file under the final name exists only after a complete, fsynced write. Rename is one atomic directory operation (not unlink plus link).

WAL segment `wal/<H>.wal`:
- Content: header `magic "CNSWAL" | u8 version | u64 H`, then records, then the Snap record, then the trailer `u32 count | u32 CRC-32C (Castagnoli) over the header, all records and the Snap record`.
- Record: `u32 len | u32 CRC-32C | payload`. `len` ≥ the minimum intent size. Payload: `Intent{signBytes, ProposalBlock (only for kind proposal)}`.
- Snap record (always after the last intent record): `u32 len | u32 CRC-32C | Snap (C1)` — the Snap of the last intent only (R6-09; the size of a segment is linear in the number of intents plus two blocks).
- `Persist(i)`: `WriteAtomic("wal", "<i.H>.wal", header + the recorded intents of i.H, which include i as the last one + Snap of i + trailer)` (R6-05).

Validation at `Load` (the node refuses to start; it never truncates): wrong magic or version; header H ≠ the H in the file name; a record or the Snap record with a bad length or a bad CRC; trailer count ≠ number of intent records; count = 0; Snap.H ≠ header H (R7-04, R7-05); bad trailer CRC; bytes after the trailer. With atomic replacement, a damaged final file is not a crash result: it is media corruption, or a disk or OS that did not honor fsync (RISK-16, runbook). (R7-08) The Snap (R, step) can be ahead of the last intent, because one `Handle` can return several sends that carry the same Snap (C1 inv. 5); restoring it is safe (inv. 14).

Block file `blocks/<H>.blk`:
- Content: header `magic "CNSBLK" | u8 version | u64 H`, the block record (C10), the commit record (C10), the trailer `u32 CRC-32C` over all bytes before it.
- `Append` = `WriteAtomic("blocks", "<H>.blk", …)`. Validation as for a segment; the block height must equal H.
- `Height()` = H such that files 1..H are all present and valid and no file above H exists. Any invalid file, or any file above a gap, makes `Height()` return an error (R6-06).

`CleanTemps` removes each `*.tmp` file in the directory. `DropBelow(h)` removes segments below h; no directory fsync is necessary (restart step 3 ignores them).

Sign order: (1) guard; (2) `Persist` (returns only after the directory fsync); (3) sign; (4) send.

Sign guard (runs before `Persist`):
- State: the recorded intents of the current height (sign bytes per (H, R, step)) and the highest recorded (H, R, step). The guard records an intent when it passes, before `Persist`. At restart, the intents of segment B+1 are its recorded state.
- Rules, in this order: (1) permit sign bytes identical to a recorded intent; such an intent is not persisted again, and the node uses the same signature again; (2) refuse a lower (H, R, step) than the highest recorded (step order proposal < prevote < precommit); (3) refuse the same (H, R, step) with different sign bytes.
- A refusal gives no signature; the node logs an error and continues.

Crash points. PC = process crash (the page cache stays). PL = power loss (unsynced data and unsynced directory operations can be lost, as any subset in any order).
| Crash or event | State at restart | Result |
|---|---|---|
| PC or PL during the temp write, or before the temp `Sync` | partial `<H>.wal.tmp`; `<H>.wal` is the previous version or absent | Step 1 deletes the temp. Restore from the previous version. The new intent was never signed. |
| PC or PL after the temp `Sync`, before `Rename` | complete temp; previous target | Same. |
| PC after `Rename`, before the directory `Sync` | new target visible (page cache); its content was fsynced before the rename | Restart step 1 syncs `wal/`, which makes the rename durable before step 6 re-signs. The intent was not signed before the crash. |
| PL after `Rename`, before the directory `Sync` | target is the previous or the new version | Both hold only guarded intents. The new intent was not signed. |
| PC or PL after the directory `Sync` (before Sign, after Sign, or after Send) | new target durable | Restore the snapshot; the re-signature is identical; retransmission sends it. |
| PC or PL during restart step 1 (between `CleanTemps` and the directory syncs) | as the rows above | The next restart repeats steps 1–6 with the same content. |
| Error from create, write, `Sync`, `Close`, `Rename` or directory `Sync` | node stopped before the signature of that intent | Target is the previous or the new version, each with only guarded intents. The failed temp is deleted and never used again. |
| Leftover temp of any height | `*.tmp` present | Deleted in step 1. |
| Damaged `<H>.wal` or `<H>.blk` (bad CRC, wrong count, wrong H, extra bytes) | not a crash result | Refuse the start. RISK-16 runbook. |
| Decide, before or during the block write | B = h−1; segment h present (`DropBelow` not run) | Restore the lock. Decide again through retransmission, or catch up through sync. |
| PC after the block `Rename`, before the directory `Sync` | block h visible (page cache) | Restart step 1 syncs `blocks/` before B is computed and before `DropBelow`; then B = h durably; start h+1 with no lock (h is decided). A later power loss cannot remove block h (R6-01). |
| PL after the block `Rename`, before the directory `Sync` | block h present or absent; segment h present | Absent: as "Decide, before the block write". Present: start h+1. |
| Block h durable, before or during `DropBelow` | B = h; old segments partly left | Segments ≤ B are ignored. |
| Block h durable, before the first intent of h+1 | B = h; no segment h+1 | Start h+1 with no lock. |
| One `Handle` returned two sends; crash between their `Persist` calls | segment holds the first intent with the Snap of the whole `Handle` (step ahead) | Start succeeds; the restored lock is safe (inv. 14); the second send is made again by timeouts or the core (R7-05). |
| Guard refused an intent, then a crash | the refused intent was never written | Restore the last durable lock. No second signature. |
| Second crash after a restart with restored intents | segment B+1 unchanged (durable since step 1) | Restore the same lock again. |

### C5 record layouts (revision 18, task wal-signguard, A-01)
These layouts give the exact bytes of the C5 records. They do not change the C5 procedure, the C5 validation list or C10. All integers are big-endian. Each flag byte is 0 or 1. The version byte is 1 for segments and for block files.
1. Intent record payload = `u32 len + C3 sign bytes | u8 hasBlock | (u32 len + C10 block encoding, only if hasBlock = 1)`. The writer sets hasBlock = 1 exactly for a proposal intent.
2. Snap record payload = `u64 H | u32 R | u8 step | i32 LockedRound | u8 hasLocked | (u32 len + C10 block encoding, only if hasLocked = 1) | i32 ValidRound | u8 hasValid | (u32 len + C10 block encoding, only if hasValid = 1)`. Step: 1 propose, 2 prevote, 3 precommit.
3. Minimum intent record length: `len` ≥ 40 = 4 + 35 (the shortest C3 sign bytes: a vote with a 1-byte chain ID and a nil Value) + 1.
4. Block file = `magic "CNSBLK" | u8 version | u64 H | u32 len + C10 block encoding | u32 len + C10 commit encoding | u32 CRC-32C (Castagnoli) over all bytes before it`. The block and commit records have no CRC of their own; the trailer covers them. No byte follows the trailer.
5. Block file validation (the C5 items that apply): wrong magic or version; header H ≠ the H in the file name; block height ≠ header H; a length past the end of the file; bad trailer CRC; bytes after the trailer; a block or commit encoding that the C10 decoder refuses.
6. The segment and block file decoders refuse each byte form that these layouts do not permit as damage: a flag other than 0 or 1; a step byte outside 1..3; a round above 2^31−1; a LockedRound or ValidRound below −1; a length past the record end; trailing bytes in a payload. The decoders do not check semantic rules (the proposal Value, the consensus-core/A-01 snapshot rules). Thus the C5 validation list does not change.
7. A change of these layouts needs a new contract revision with a contract review.

## C6. HTTP API (stdlib `net/http`; default bind `127.0.0.1:<port>`)
| Endpoint | Result |
|---|---|
| `POST /tx` | JSON `{key, value}` → 202 `{tx_hash}` |
| `GET /kv/{key}` | 200 `{key, value, height}` or 404 |
| `GET /status` | `{validator_index, height, last_block_hash, state_hash}`; `height` is the last committed height (`BlockStore.Height()`), and `last_block_hash` is the hash of the block at that height (revision 11, RAT-08). Until `node.Start` returns, the node has not opened its stores: `height` is 0, `last_block_hash` is the genesis hash and `state_hash` is the empty-state hash, as for a fresh node (revision 18, wal-signguard A-09) |
| `GET /evidence` | JSON list of Evidence (C7 format) |

Errors: RFC 9457 `application/problem+json`. POST needs `Content-Type: application/json` (else 415). Non-loopback Host header: 421. Body over the limit: 413.

### C6 clarifications (revision 21, task client-api, A-01..A-05, A-11)
The source of these items is `proven/tasks/client-api/goal.md` revision 5, section "Interface contracts" and assumptions A-01..A-05.
- `POST /tx` request: `Content-Type: application/json`. Parameters are permitted. A `charset` parameter must be `utf-8` (any letter case), else 415. The body is one JSON object with exactly the members `key` and `value`, each a JSON string (not null). Member names match exactly, with letter case. An unknown member, a duplicate member (also in another letter case), a missing member, data after the object (other than white space), bytes that are not valid UTF-8, or a lone or reversed surrogate escape give 400. The transaction key and value are the UTF-8 bytes of the strings, in the kv-app A-01 limits.
- `POST /tx` answers: 202 `{"tx_hash": "<64 lowercase hex of SHA-256 of the transaction bytes>"}` when the node adds the transaction or finds it pending; 409 problem with the extra member `tx_hash` for a transaction that committed in the committed window; 400 for an invalid transaction; 503 for a full pool (with `Retry-After: 1`), a stopped node, or no answer of the node loop within 5 s.
- `GET /kv/{key}`: 200 `{"key": <string>, "value": <string>, "height": <integer>}`, where value and height come from one read on the node goroutine; 404 problem for a key that the state does not have; 400 problem for a key outside the kv-app A-01 key rules; 422 problem for a stored value that is not valid UTF-8; 503 problem for a stopped node or no answer within 5 s.
- `GET /status` and `GET /evidence`: the success bodies do not change. An unknown path gives a 404 problem. A wrong method gives a 405 problem with an `Allow` header.
- Problem body: exactly the members `type` (`"about:blank"`), `title` (the `net/http` status text), `status` (the code) and `detail` (one English sentence); the 409 problem adds `tx_hash`.
- Check order for each request: Host (421) → route: unknown path (404) or wrong method (405) → `POST /tx` media type (415) → body size (413) → body or key form (400) → node call. Answers that the `net/http` server writes before the handler (for example 400 for a malformed request, 431 for a large header block) stay in the `net/http` form.
- Loopback Host names: `localhost` (any letter case); an IPv4 literal in dotted-decimal four-part form without leading zeros in 127.0.0.0/8; a bracketed IPv6 literal without a zone that is `::1` in any written form. Each with or without a port. Each other value, also an empty or missing Host, gives 421. The check reads `r.Host`.
- No answer has a CORS header (`Access-Control-*`).
- Limits: request body ≤ 8192 bytes, else 413. Server `ReadHeaderTimeout` 5 s, `ReadTimeout` 10 s, `WriteTimeout` 10 s, `IdleTimeout` 60 s, `MaxHeaderBytes` 8192. One constructor in `internal/api` sets these limits, and `cmd/node` uses it.

## C7. CLI and Evidence
- `consensusctl` commands: `put`, `get`, `status`, `evidence list`, `evidence verify --genesis <file> <evidence.json>` (offline), `keygen --n <n> --out <dir>`, `load`.
- Evidence JSON: `{chain_id, validator_index, kind, height, round, a:{sign_bytes_hex, signature_hex}, b:{…}}`.
- Verifier: decode a and b with C3; (chain, kind, H, R, validator) must be equal; the canonical sign bytes must not be equal; both signatures must be valid with the genesis key. For votes, only Value can differ. For proposals, Value or ValidRound can differ.
- The detector keeps not more than one Evidence per (validator, H, R, kind).

### C7 Evidence JSON clarifications (revision 19, task evidence, A-01)
- `chain_id`: a JSON string.
- `validator_index`, `height`, `round`: JSON integers (non-negative, plain decimal form).
- `kind`: one of the strings `"proposal"`, `"prevote"`, `"precommit"`.
- `a` and `b`: JSON objects with the two fields `sign_bytes_hex` and `signature_hex`.
  - `sign_bytes_hex`: lowercase hex of the full C3 sign bytes, the domain included.
  - `signature_hex`: lowercase hex of the 64-byte signature.
- `a` is the message that the detector kept first. `b` is the later conflicting message.
- `GET /evidence` gives a JSON array of these objects in detection order. With no Evidence, it gives `[]`.

### C7 note (revision 21, task client-api, A-08, A-09, A-11)
- `consensusctl put [--addr <host:port>] <key> <value>`, `get [--addr …] <key>`, `status [--addr …]`, `evidence list [--addr …]`. The default `--addr` is `127.0.0.1:27000`. Flags come before the positional arguments. `get` puts the key into the path with `url.PathEscape`. A success answer: its JSON body on stdout, exit 0. An error answer: one stderr line `<status> <title>: <detail>`, exit 1. A connection error or a timeout (10 s): exit 1. A usage error, also a key or value argument that is not valid UTF-8: exit 2 and no request.
- `consensusctl load [--addr <a>[,<b>…]] [--rate <r>] [--duration <d>] [--wait <w>]`: defaults the four default node addresses, 20 tx/s, 10 s, 30 s; rate 1..1000, duration and wait > 0 and ≤ 10 min. The last stdout line is `load: submitted=<n> accepted=<n> rejected=<n> committed=<n> duration_s=<x.xx> tps=<x.xx> mean_commit_ms=<n>`. The polling rules and the exit codes are in `proven/tasks/client-api/goal.md` revision 5, A-09.
- `keygen` and `evidence verify` do not change.

### C7 note (revision 22, task demo, A-02, A-04, A-06, A-08)
- `byznode` (package `cmd/byznode`): the flags of `node` (`-genesis`, `-key`, `-index`, `-p2p-listen`, `-http-listen`, `-block-interval`, `-data`) with the same meaning, defaults, HTTP address rule and exit codes, plus `-seed <u64>` (the seed of the actor's random source; default 1). No flag selects a behavior: the behavior is the `internal/byzantine` double vote to each peer (S-F2). At start it writes one line `event=byzantine_start` with the attributes `node` and `behavior="double-vote"`. The HTTP address rule: without `-http-listen`, a genesis HTTP address that is not loopback stops the start with an error and a non-zero exit.
- `consensusctl keygen --n <n> --out <dir> [--host-prefix <p>] [--volumes]`. The two flags are optional; without them, `keygen` does not change (also the refusal to overwrite a file). `--host-prefix <p>`: the genesis gives validator i the host `<p><i>` in its P2P and HTTP addresses (for example `node0:26000`, `node0:27000`). `--volumes`: `<dir>/<i>/genesis.json` (the same file in each directory) and `<dir>/<i>/node.key` (only the key of validator i, mode 0600) for i = 0..n−1. Rerun rule with `--volumes`:
  - all files exist: it writes nothing, prints `keygen: every genesis.json and node.key exists in <dir>: wrote nothing` on stdout and exits 0;
  - some files exist and some do not: it writes nothing, prints one stderr line `keygen: an incomplete set of files, wrote nothing; missing: <path>[, <path>…]` and exits 1;
  - no file exists: it writes all files and prints `keygen: wrote genesis.json and node.key in each of <n> validator directories in <dir>`.
- Compose (`docker-compose.yml`): the one-shot service `keys` runs `/consensusctl keygen --n 4 --out /vol --volumes --host-prefix node` with the validator data volumes at `/vol/0`..`/vol/3`. The validator services start only after `keys` completes successfully. Each validator mounts only its own volume at `/data` and reads `/data/genesis.json` and `/data/node.key`; the node data stays in `/data/wal` and `/data/blocks`.
- Images (`Dockerfile`): two `scratch` runtime stages. `honest` (`consensus-node:local`) holds `/node` and `/consensusctl`; `byzantine` (`consensus-byznode:local`) holds only `/byznode`. Validators 0..2 and `keys` use the honest image; validator 3 uses the Byzantine image.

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

## C11. Disk port (revision 15; package `internal/wal`)
Source: task sim-faults, goal r5 §Interface contracts (operations and semantics, fixed there) and C-06. This section gives the Go form. Implementations: the sim disk model `*sim.Disk` (sim-faults); an OS adapter (wal-signguard). Consumers: the file WAL, the file block store and restart (wal-signguard); block-sync tests.

```go
// dir: slash path relative to the disk root; fs.ValidPath(dir) is true; dir is an existing directory.
// name, from, to: one path element ("", ".", ".." or a '/' give fs.ErrInvalid).
// Rename takes one dir: "inside one directory" holds by the signature.
type Disk interface {
    CreateExcl(dir, name string) (File, error)               // O_CREATE|O_EXCL|O_WRONLY, mode 0600; existing name: fs.ErrExist
    OpenWrite(dir, name string, truncate bool) (File, error) // O_CREATE|O_WRONLY[|O_TRUNC], mode 0600; writes start at offset 0; test mutants only (W3, W5)
    Rename(dir, from, to string) error                       // replaces an existing `to` in one atomic directory operation; absent `from`: fs.ErrNotExist
    Remove(dir, name string) error                           // absent name: fs.ErrNotExist
    ReadFile(dir, name string) ([]byte, error)               // whole current content; absent name: fs.ErrNotExist
    ReadDir(dir string) ([]string, error)                    // entry names in byte order (as os.ReadDir)
    OpenDir(dir string) (Dir, error)
}
type File interface {
    Write(p []byte) (n int, err error) // io.Writer rules: n < len(p) only with err != nil
    Sync() error
    Close() error
}
type Dir interface {
    Sync() error
    Close() error
}
```

Rules:
- Errors: callers examine errors only with `errors.Is`, against `fs.ErrExist`, `fs.ErrNotExist`, `fs.ErrInvalid` and `fs.ErrClosed`. The concrete error type is not part of the contract. An absent `dir` gives `fs.ErrNotExist` for each operation. A call on a handle after its `Close` (also a second `Close`) gives `fs.ErrClosed`; a sim handle from before a crash also gives `fs.ErrClosed`. Each other non-nil error is an I/O failure: the caller applies C5 (fail-stop; no second `Sync` on a file whose `Sync` failed).
- `Rename(dir, x, x)`: `x` present gives nil and no change; `x` absent gives `fs.ErrNotExist`. `ReadDir` lists all entries.
- "Open a directory, `Sync` it and close it" is three port calls (`OpenDir`, `Dir.Sync`, `Dir.Close`).
- The port creates no directory (C5: "a directory cannot be new"). The OS adapter (wal-signguard) makes the data directories outside the port, for example in its constructor. The sim model has a test-only `Mkdir`.
- Concurrency: callers serialize all calls on one goroutine (the node goroutine). An implementation does not have to be safe for concurrent use.
- Import rule for consumers: `internal/sim` imports `internal/wal` and `internal/chain`. Thus a test that uses `sim.Disk` is in an external test package (`package wal_test`, `package chain_test`), with `export_test.go` if it needs unexported names. No new package and no `internal/archtest` change (ADR-0003 r2).
- The test API of the sim disk model (crash, power loss, torn forms, arrangements, fault injection, fsync-error mode, corruption, operation log, boundary enumeration) is not part of this contract. The `internal/sim` package doc records it.
- Named residual: a directory `Sync` after a failed directory `Sync` makes the entries durable in the model (RISK-16; goal r5 non-goals).
