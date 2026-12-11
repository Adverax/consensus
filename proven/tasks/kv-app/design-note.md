# kv-app: application port analysis (RISK-26, OQ-48)

Status: analysis for the owner decision OQ-48. Not a decision. Not an ADR.
Source: `proven:architect` (Opus, read-only), factory issue session of kv-app, 2026-12-11. The coordinator wrote this summary. The coordinator found the same result independently (`goal.md` r1).

## Question
C10 (frozen) says: StateHash = "application state hash after the transactions of this block (execute before propose; `Valid` executes again and compares)". C2 (frozen) names the App port as `App.Apply(block)`, `App.StateHash()` only. Can kv-app meet C10 without a change of the C2 text?

## Facts (paths)
- `contracts.md` §C2 App row: `App.Apply(block)`, `App.StateHash()` — "In memory. Rebuilt from the block store at start". `internal/node/node.go` `type App` has the same two methods.
- `internal/node/node.go` `ports.GetValue` and `ports.expect` use `App.StateHash()`, the state before the block. This agrees with C10 only because `app.Stub` has a fixed hash (chain-commit A-02, RAT-46).
- `internal/archtest`: the node can import `internal/app` (ADR-0003). The runtime holds a concrete `app.Stub` and reads `StateHash()` for `/status`; the sim injects `app.Stub{}`.
- C2 names a node method `Query`; C6 has `GET /kv/{key}`.

## Candidates
| Candidate | C2/C10 effect | Result |
|---|---|---|
| (a) Add one read-only App operation `Execute(block) (types.Hash, error)` | C2 text change (additive). Meets C10 exactly. | Recommended. Same operation serves `GetValue`, `Valid` and sync (through `Valid`). Property: if `Execute(b)` returns `(h, nil)`, `StateHash()` after `Apply(b)` = h. Stub: one line, so current tests and sim digests stay equal. Easy to change back. |
| (b) Hash chain: `StateHash_H = SHA-256(StateHash_{H−1} | TxsHash)` | No C2 text change, but it reads C10 "state hash after the transactions" as a hash of the history. | Not recommended. It cannot show that two nodes reached different states from the same blocks (the reason for F-07). A later change alters every block hash. An incremental set hash also needs the old values, so also needs a read. |
| (c) The node type-asserts `Deps.App`, or `Deps.App` becomes a concrete `*app.KV` | The port gets an operation that the contract does not name: a hidden change of C2. | Rejected. Also breaks the stub and fakes in the sim and tests. |
| (d) Apply then undo; clone the App; a second validator dependency in `Deps` | Each one needs a C2 change too. | No gain over (a). |

## Proposed C2 revision text (candidate (a))
App row: `App.Apply(block)`, `App.StateHash()`, `App.Execute(block)` — In memory. Rebuilt from the block store at start. `Execute(block)` returns the state hash after the transactions of `block` on the current state, or an error if the block is invalid for the application. It does not change the state, and it is deterministic. If `Execute(b)` returns `(h, nil)`, then `StateHash()` after `Apply(b)` equals h. `GetValue` and `Valid` use it (C10 StateHash).

```go
type App interface {
	Apply(b types.Block) error
	StateHash() types.Hash
	Execute(b types.Block) (types.Hash, error) // no state change
}
```

Adds: one read-only operation; `Valid` and `GetValue` compare with `Execute(b)` in place of `StateHash()` — the behavior that frozen C10 already requires. Does not change: the commit path, restart step 2, sync acceptance, `Apply`, `StateHash`, C1, C3, C4, C10.

Optional second row (owner choice, bundle now or later): `App.Get(key) (value []byte, ok bool)` — a read with no state change, called only on the node goroutine through `Query` (C6 `GET /kv/{key}`). Bundling prevents a second frozen-contract stop at client-api (task 17). Deferring keeps this revision the smallest. Alternative for client-api without C2 text: the runtime reads its concrete app (as for `/status`), but that bypasses `Query` and needs serialization with the node goroutine.
