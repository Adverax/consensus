# Shared interface contracts (v1)

Status: proposed (waits for the adversarial design review)
Date: 2026-12-09
Profile revision: r2. Related ADRs: ADR-0002, ADR-0004, ADR-0005, ADR-0007.
Rule: this file is the one authority for the contracts below. The walking skeleton freezes C1, C2, C3 and the C4 frame. Later tasks give exact field lists in their contracts.

## C1. Core port (package `internal/consensus`)
```go
type Input interface{ isInput() }   // StartHeight{H}, ProposalIn{Proposal}, VoteIn{Vote}, TimeoutIn{H, R, Step}
type Action interface{ isAction() } // SendProposal{Proposal}, SendVote{Vote}, ScheduleTimeout{H, R, Step, Delay}, Decide{H, Block, Commit}
type Ports interface{ GetValue(h types.Height) types.Block; Valid(b types.Block) bool } // synchronous, deterministic
func New(cfg Config, vs types.ValidatorSet, self types.ValidatorIndex, p Ports, restored *Snapshot) *Machine
func (m *Machine) Handle(in Input) []Action
func (m *Machine) Snapshot() Snapshot      // h, r, step, lockedValue, lockedRound, validValue, validRound
func (m *Machine) KnownVotes() []types.Vote // current height, for F-22
```
Invariants:
- The same input sequence gives the same action sequence.
- Each input has a verified signature and height = current height. The node does this check before the core.
- Actions are unsigned. The node signs them.
- The core counts not more than one vote per validator per (H, R, type): the first vote that it receives.
- An invalid or duplicate input gives no action. The core does not panic on any input.
- The timeout for round r is `base + r*delta` for each step. Config gives the values.

## C2. Node runtime ports (package `internal/node`)
| Port | Contract |
|---|---|
| `Network.Send(to, frame)` / `Broadcast(frame)` | Non-blocking, best effort, can drop. Never calls back into the node on the same stack. |
| `Timers.After(d, ev)` | The runtime later calls `OnTimer(ev)` on the node goroutine. |
| `Clock.Now()` | Time for logs only. Virtual time in the sim. Consensus logic does not use it. |
| `WAL.Append(rec)`, `WAL.Sync()`, `WAL.ReadAll()` | Data is durable only after `Sync` returns nil. |
| `BlockStore.Append(block, commit)` | Durable on return. Also `Height()` and `Load(h)`. |
| `Signer.Sign(signBytes)` | ed25519 is deterministic (RFC 8032): the same bytes give the same signature. |
| Node methods `Start`, `OnMessage(from, frame)`, `OnTimer`, `SubmitTx`, `Query` | One goroutine only. The runtime owns it. |

Ingress rule (resolves F-04 against F-20):
1. Decode the frame strictly.
2. Make sure that the sender index is in the validator set and that the signature is valid.
3. Height lower than the current height: discard.
4. Height higher: give the message to the block sync trigger, not to the core.
5. Height equal: give the message to Evidence and to the core.

## C3. Sign bytes (canonical binary, big-endian)
| Field | Encoding |
|---|---|
| Domain | Fixed ASCII `consensus.sig.v1` (16 bytes) |
| Chain ID | u16 length + bytes |
| Kind | u8: 1 proposal, 2 prevote, 3 precommit |
| Height | u64 |
| Round | u32 |
| ValidRound | proposal only: i32, two's complement, −1 permitted |
| Value | u8 flag (0 = nil, 1 = present) + 32-byte SHA-256 block hash when present. A proposal always has a value. |
| Validator index | u16 |

The decoder rejects trailing bytes, flags other than 0 or 1, and unknown kinds. Each value has exactly one encoding.

## C4. Wire format
- Frame: `u32 length | u8 type | body`. A fixed maximum frame size applies before allocation; the tcp-transport task sets it; it must hold the largest permitted block.
- Types: proposal (C3 fields + block + 64-byte signature), vote (fields + signature), tx relay, `BlockRequest{fromHeight}`, `BlockResponse{block, commit}`, TCP `Hello{chainID, genesisHash, index}` (unsigned; routing only).
- The sim carries the same bytes.

## C5. WAL record
- File header: magic + u8 version.
- Record: `u32 len | u32 CRC-32C (hash/crc32 Castagnoli) | payload`.
- Payload kinds: `SignIntent{signBytes, Snapshot}`, `HeightDone{H}`.
- Sign order: (1) append SignIntent, (2) Sync, (3) Sign, (4) Send.
- Recovery: restore the last Snapshot. Torn tail record: truncate it. Bad CRC not at the tail: refuse to start.
- Sign guard: refuse (H, R, step) lower than the last signed. Refuse the same (H, R, step) with different sign bytes. Permit identical sign bytes again (the signature is identical).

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
- The verifier decodes both sign bytes with C3. It makes sure that validator, H, R and kind are the same, that the decoded values differ, and that both signatures are valid with the genesis key. JSON is not signed, so it need not be canonical.

## C8. Sim runner
- Commands: `go run ./cmd/sim -seed <n> [-scenario <name>]`; `-mode quick|full -seeds <k>`.
- Exit codes: 0 pass, 1 invariant failure, 2 usage or internal error.
- A failure prints `FAIL seed=<n> scenario=<name> invariant=<name>` and the exact repeat command, with the Go version and the commit.

## C9. Genesis and key files
- `genesis.json`: `{chain_id, validators:[{index, pubkey_hex, p2p_addr, http_addr}], timeouts}`. The node checks n = 3f+1 at start.
- Key file: hex seed, mode 0600, generated locally, never committed.
