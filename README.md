# consensus

A Byzantine fault tolerant (BFT) consensus node in Go, built on Algorithm 1 of
Buchman, Kwon and Milosevic, "The latest gossip on BFT consensus" (the
Tendermint algorithm). It uses the Go standard library only. The same node code
runs in a deterministic in-memory simulation and in real processes over TCP.

## Fault model

- The validator set is fixed and known before the start. There are n = 3f+1
  validators. The default is n = 4 and f = 1.
- Up to f validators can be Byzantine. A Byzantine validator can send any
  message, or no message, but it can sign only with its own key. Honest
  validators can crash and start again, with their own data directory kept
  (see "Limits").
- The network is partially synchronous. Before an unknown time GST, message
  delays have no bound. After GST, a message between honest validators that
  arrives, arrives within a bound. Messages can be lost and reordered before
  and after GST. Each node sends its own messages and the votes that it knows
  for the current height again from time to time (retransmission), so a lost
  message of an honest validator arrives in the end.
- Proposals, prevotes and precommits are signed with ed25519. A committed block
  has a commit certificate: signed precommits of 2f+1 or more validators.
  Transactions, block-sync frames and the `Hello` frame are not signed, and the
  connection does not authenticate the peer. The node checks the content of
  these frames by other rules.

What the system guarantees, with not more than f Byzantine validators:

- Agreement: honest validators never commit different blocks at one height.
- Validity: each committed block obeys the rules of the key-value application.
- Integrity: each committed block has a commit certificate with 2f+1 or more
  valid precommit signatures of different validators for that block, in the
  same height and round.
- These three safety properties hold under any delays, losses, reorders and
  partitions.
- Liveness: after GST, if 2f+1 or more honest validators run, the height
  increases. There is no liveness guarantee before GST. A node limits its
  inbound connections, and a process that holds them open can stop the height
  from increasing (see "Limits").

A validator writes its intent to a write-ahead log (WAL) before it signs, so
that it does not sign a conflicting message after a restart. This crash safety
assumes that the disk and the operating system honor fsync.

Equivocation (two conflicting signed messages of one validator for the same
height, round and step) gives Evidence. A node keeps it, logs it and serves it
over HTTP. A third party can verify it with `consensusctl evidence verify`,
without the node. There is no punishment (no slashing): the system only
detects.

The guarantees are checked by an invariant check after each simulation run, and
by the mass run of 1000 or more seeds (see "Repeat a Byzantine scenario").

## Architecture

The layers import only downward (ADR-0003). In the non-test files of `cmd/` and
`internal/`, the test in `internal/archtest` checks the import directions, that
only `internal/sim` and `cmd/byznode` import `internal/byzantine`, where `go`
statements can be, and, in the deterministic packages, that there is no call of
the wall clock, of a timer or of the global random source (ADR-0002).

```
cmd/node   cmd/byznode   cmd/consensusctl   cmd/sim      binaries
    |           |              |               |
    v           v              v               v
+------------------------------+  +-------------------------------+
| TCP runtime                  |  | In-memory simulation          |
|   internal/runtime           |  |   internal/sim                |
|   internal/transport         |  |   internal/sim/runner         |
|   internal/api               |  |   internal/byzantine          |
+------------------------------+  +-------------------------------+
    |                                  |
    v                                  v
+--------------------------------------------------------------+
| internal/node   the node: events in, actions out, ports      |
+--------------------------------------------------------------+
    |
    v
+--------------------------------------------------------------+
| domain packages                                              |
|   internal/consensus   internal/chain      internal/app      |
|   internal/mempool     internal/evidence   internal/wal      |
+--------------------------------------------------------------+
    |
    v
+--------------------------------------------------------------+
| internal/types   shared types                                |
+--------------------------------------------------------------+
```

- By the design (contract C1, invariant 1), the consensus core
  (`internal/consensus`) is a state machine. It has no network, no timers, no
  goroutines and no I/O: the input is messages and timeout events, the output is
  actions.
- By the design (contract C2 and ADR-0002), the node (`internal/node`) has no
  goroutines. It does not call the clock, the network, the timers or the file
  system directly. It gets them through ports. The simulation and the TCP
  runtime give these ports. Thus the same node runs in both runtimes.
- `internal/byzantine` holds the Byzantine test behavior. Only `cmd/byznode` and
  `internal/sim` import it. The honest `cmd/node` does not.
- In the non-test files, `go` statements are permitted only in
  `internal/sim/runner` (one goroutine for each seed) and in the real-runtime
  packages: `internal/transport`, `internal/runtime`, `internal/api` and the
  binaries.

[docs/spec-map.md](docs/spec-map.md) maps each line of Algorithm 1 to the code
and to the tests. The decisions and the contracts are in
[proven/architecture](proven/architecture).

[CFT vs BFT: what changes when nodes cannot be trusted](docs/cft-vs-bft.md)
compares this implementation with a crash fault tolerant (CFT) protocol of the
Raft type. It tells what changes when nodes cannot be trusted.

## Run a cluster

Both forms start 4 validators. Validators 0, 1 and 2 are honest. Validator 3 is
Byzantine: it signs two conflicting votes for each own vote. The HTTP API of
validator i is reachable on the host at `127.0.0.1:27000` to `127.0.0.1:27003`
(port 27000 + i).

With Go on the host:

```
make demo
```

It builds `bin/node`, `bin/byznode` and `bin/consensusctl`, makes new keys and
a new genesis in `.demo/`, starts the validators, sends one transaction, reads
it back from each honest node and runs `consensusctl load`. The nodes run until
you press Ctrl-C. Each start makes a new chain with new keys. The nodes write
JSON log lines to `.demo/node<i>.log`.

With Docker only:

```
docker compose up --build
```

The service `keys` makes the keys and the genesis in the data volumes, then the
validators start. The logs go to `docker compose logs`. To stop, press Ctrl-C
and run:

```
docker compose down -v
```

This also removes the volumes: the next `up` makes a new chain with new keys.
The HTTP ports are published on the host loopback address only.

The log event `equivocation_detected` shows that an honest node detected the
Byzantine validator. The event `decided` shows that a node committed a block:

```
grep '"event":"equivocation_detected"' .demo/node0.log
grep '"event":"decided"' .demo/node0.log
docker compose logs | grep '"event":"equivocation_detected"'
```

The status of a node is on `/status`. In the Docker-only form, use `curl`:

```
curl http://127.0.0.1:27000/status
curl http://127.0.0.1:27000/evidence
```

On the host, the client binary `bin/consensusctl` comes from the first form
above. A transaction commits in a later block, so a `get` right after a `put`
can answer 404 until a later block commits the transaction. The flags come before the arguments.

```
bin/consensusctl put hello world
bin/consensusctl get --addr 127.0.0.1:27001 hello
bin/consensusctl status
bin/consensusctl evidence list > .demo/evidence-list.json
```

To verify Evidence offline, save one element of the `evidence list` array in a
file. One element is the text from a `{` at the top level of the array to its
matching `}`, without the comma between elements. Then run:

```
bin/consensusctl evidence verify --genesis .demo/genesis.json .demo/ev.json
```

It prints `valid: ...` or `invalid: ...`.

## Repeat a Byzantine scenario

The simulation has one named scenario for each failure scenario S-F1..S-F6 of
the fault model (the names are in the commands below). Each
command runs one seed of one scenario, with the invariant check at the end.
Run the commands from the repository root.

| Scenario | Failure | Expected result |
|---|---|---|
| `sf1-equivocating-proposer` | The proposer sends different blocks to different validators. | Honest validators do not commit different blocks. The round completes or goes to the next round. |
| `sf2-double-vote` | A validator votes for two blocks. | The validator is detected and Evidence is made. |
| `sf3-silent` | A validator sends no messages. | The network continues (3 of 4 validators are 2f+1). |
| `sf4-bad-signatures` | A validator sends messages with bad signatures. | The messages are discarded and do not change the state. |
| `sf5-partition` | The network divides into 2 and 2. | No progress and no fork. After the network heals, progress continues. |
| `sf6-crash-restart` | An honest validator crashes and starts again. | No double signature. The validator catches up by block sync. |

```
go run -buildvcs=true ./cmd/sim -seed 42 -scenario sf1-equivocating-proposer
go run -buildvcs=true ./cmd/sim -seed 42 -scenario sf2-double-vote
go run -buildvcs=true ./cmd/sim -seed 42 -scenario sf3-silent
go run -buildvcs=true ./cmd/sim -seed 42 -scenario sf4-bad-signatures
go run -buildvcs=true ./cmd/sim -seed 42 -scenario sf5-partition
go run -buildvcs=true ./cmd/sim -seed 42 -scenario sf6-crash-restart
```

A passing run prints one line that starts with `PASS seed=<n> scenario=<name>`.

The mass run `make sim-full` runs 1000 seeds of the scenario `mix`: each seed
selects a fault category. The general form is:

```
go run -buildvcs=true ./cmd/sim -mode quick|full [-seeds <k>] [-base <n>]
```

Quick mode runs 100 seeds from a random base seed and prints the base seed;
`-base <n>` runs the same seeds again.

Two runs with the same seed, the same commit and the same Go version give the
same events and the same result. A failed run prints
`FAIL seed=<n> scenario=<name> invariant=<name>` and a `repeat:` command with
the Go version and the commit. That command gives the same run again.

Exit codes: 0 pass, 1 invariant failure, 2 usage or internal error.

## Limits

- Performance is not a goal. `consensusctl load` prints transactions per second
  and the mean time to commit on a local cluster, but this README gives no
  performance figure.
- The HTTP API is a demo interface. It has no authentication. By default it is
  reachable only from the local host (`127.0.0.1`), also in the Docker form.
- A client cannot submit the same transaction bytes again while they are in the
  window of the last 100 committed heights of the node: `POST /tx` answers
  `409`. There is no nonce. The window is checked at submission only. This is a
  limit of the client path, not a guarantee that a block cannot repeat a
  transaction.
- The data directory of a node must not be shared, deleted or restored from an
  older copy (for example an older Docker volume) while the validator is in the
  set. The node can then sign again at a height that it signed before.
- Crash safety assumes that the disk and the operating system honor fsync.
- The validator set is fixed, and n = 3f+1.
- Linux and macOS with the latest stable Go. Windows only through Docker.
- Messages go by direct broadcast with retransmission. There is no gossip layer.
- The TCP runtime limits the inbound connections of a node. A local process, or
  a Byzantine validator, that holds these inbound connections open can stop the
  progress of the TCP cluster while it holds them. It has no effect on safety.
  The liveness guarantee is checked in the simulation.
- Any local process can send valid transactions to the peer port without
  authentication. The key-value state has no size limit.

## Out of scope

- PoS economics and slashing as punishment (the system only detects)
- Validator set changes
- State sync for new nodes
- BLS aggregation
- Smart contracts
- DoS protection
- Production readiness

## Build and test

```
make build
make test
make tools
make check
```

`make test` runs `go test -race ./...`. `make check` runs gofmt, vet,
staticcheck and a guard for the standard-library-only rule. `make test-linux`
runs all tests in a Linux container and needs Docker.

## License

Apache-2.0. See [LICENSE](LICENSE).
