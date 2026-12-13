# CFT vs BFT: what changes when nodes cannot be trusted

This document compares this implementation with a leader-based crash fault
tolerant (CFT) protocol of the Raft type. The implementation is Tendermint
Algorithm 1 in Go, with a fixed set of validators. Each section has the same
three parts: what a CFT protocol does, what changes when nodes can lie and why,
and where this implementation does it in the code.

What stays the same: the validators replicate a deterministic key-value
application through a hash-linked chain of blocks. Each block holds a list of
transactions, the hash of the previous block, and the proof that the previous
block was decided.

[README.md](../README.md) tells how to run the cluster and the simulation.
[spec-map.md](spec-map.md) maps each line of Algorithm 1 to the code and to the
tests.

Letters: f is the maximum number of Byzantine validators, and n = 3f+1. For a
CFT protocol the document uses c for the number of stopped nodes that it
tolerates. Where it compares the cost of the same number of faults, c = f.

## Fault model

CFT. Nodes can stop and restart, and messages can be lost or delayed, but a
node does not send false messages. A cluster of 2c+1 nodes tolerates c stopped
nodes. The protocol needs a timing bound for liveness (election timeouts). Its
safety does not depend on timing.

BFT. A crashed node stops and does not lie. A Byzantine node can send any
message, or no message, but it cannot sign with the key of another validator
(threat model T-01). The fault model is n = 3f+1 fixed validators, with up to f
Byzantine. The default is n = 4 and f = 1. The network is partially
synchronous: before an unknown time GST, delays have no bound; after GST, a
message between honest validators that arrives, arrives within a bound. With not
more than f Byzantine validators, these safety guarantees hold under any
delays, losses, reorders and partitions:

- Agreement: honest validators never commit different blocks at one height.
- Validity: each committed block obeys the rules of the application.
- Integrity: each committed block has a commit certificate with 2f+1 or more
  valid precommit signatures of different validators for that block, in the same
  height and round.

Liveness holds only after GST, if 2f+1 or more honest validators run: the height
increases. There is no liveness guarantee before GST. One failure that the model
covers: a Byzantine proposer sends block A to some validators and block B to the
others. The honest validators must not commit both.

In this implementation, `types.ValidatorSet` in `internal/types` holds the keys
of the validators and gives f and the quorum size. `internal/runtime` refuses a
genesis file whose validator count is not 3f+1. The simulation in
`internal/sim` checks Agreement, Validity, Integrity and Liveness after each
run. The README states the same guarantees and their limits.

## Quorums

CFT. A quorum is a majority. Two majorities share one node or more, and that
node does not lie. With the vote rule of an election (see "Proposer rotation and
locks"), two quorums cannot decide different values.

BFT. A quorum is 2f+1 of 3f+1 validators. For n = 4, a quorum is 3, and this is
also a majority. For n = 7 (f = 2), a majority is 4 and a quorum is 5. Two
quorums of 2f+1 share f+1 or more validators. At most f of them are Byzantine,
so the two quorums share one or more honest validators. An honest validator
votes once in each step of a round. A shared validator that is Byzantine can
vote for two values, and this breaks the majority argument. One failure: take
three nodes and the majority of two. If the one shared node is Byzantine, it
says A to one side and B to the other side, and both sides get a majority. With
four validators and a quorum of three, the two quorums share two validators, and
one or more of them is honest.

In this implementation, `types.ValidatorSet.Quorum` in `internal/types` gives
2f+1. The core in `internal/consensus` counts a validator not more than once in
each count (contract C1, invariant 4 (e)).

## Signed messages

CFT. The content of peer messages is trusted, so the protocol does not need a
signature on each message. A follower checks the term and the log position of
the leader, but it trusts the content of its messages.

BFT. A message can come from a liar, so each proposal, prevote and precommit is
signed with ed25519. The signature covers the height, round, kind, value and
validator index. It also covers a domain string and the chain ID. The signature
of a proposal also covers its valid round. The node discards a
message with a bad signature or a sender outside the validator set. It discards
a message of a past height. It keeps a message of the next height in a bounded
buffer. A message of a later height is a trigger for block sync. The core keeps
the messages of future rounds of the current height. One failure that this
prevents: a Byzantine validator sends a prevote with the name of an honest
validator. Without the signature check, the vote would count. A transaction,
a block-sync frame and the `Hello` frame are not signed. The node checks their
contents by other rules, and the connection does not authenticate the peer.

In this implementation, the ingress rule is in `internal/node/node.go`
(`node.Node`, method `ingress`). The sign bytes and the ed25519 calls are in
`internal/types/sign.go`. The frame formats are in `internal/types`. The
contracts C2 (ingress), C3 and C4 give the exact rules, and the threat model
entries T-01 and T-09 give the reasons.

## Proposer rotation and locks

CFT. A stable leader proposes until the followers stop hearing from it, because
it stopped, is slow or is cut off. Then an election selects a new leader. A node
votes in an election only for a candidate whose log is at least as up to date as
its own. With the majority rule, each new leader then has each committed entry.
This vote rule does a job like the lock of BFT.

BFT. A stable leader as in CFT is replaced only when the others stop hearing
from it. A faulty proposer that sends its messages slowly, or keeps sending invalid
or conflicting proposals, would then never be replaced, and progress could stop
forever. So the proposer changes by height and round. Each validator gets
turns, and an honest proposer comes within n rounds. The timeout of each step
is base + round × delta, and the default genesis sets delta above zero, so the
timeouts increase with the round. A slow or silent proposer then costs one
round. Rotation does not stop a proposer that sends different blocks to
different validators. The locks and the quorums prevent the commit of two
different blocks (threat model T-10).
The validators keep two pairs of values. The lock is lockedValue/lockedRound.
The valid value is validValue/validRound. One failure
that the lock prevents: a value v is decided in round r, which means 2f+1
precommits for v. Then f+1 or more honest validators are locked on v. A later
round of the same height cannot get 2f+1 prevotes for a different value, so it
cannot decide it. When no value was decided, a lock can move to the value of a
higher round that has 2f+1 prevotes. This can be the same value or a different
value. The proposer of a new round proposes validValue with validRound, so that
the validators that are locked can accept it (Algorithm 1 line 28). This helps
liveness.

In this implementation, `consensus.Proposer` in `internal/consensus` selects the
proposer from the height and the round, and `consensus.Config` in the same
package gives the timeout of each step. The rules of Algorithm 1 are in
`internal/consensus/rules.go`. The default genesis comes from `cmd/consensusctl`
(`keygen`).

## Commit certificates and block sync

CFT. The leader marks an entry as committed when an entry of its current term is
stored on a majority. The followers learn the commit position from the leader and
trust it. The nodes replicate a log of commands for a deterministic state
machine.

BFT. A node cannot trust a claim "this block is committed". A block carries
the commit certificate of the previous block: 2f+1 or more signed precommits of
different validators for that block, in the same height and round. A lagging
node gets missed blocks by block sync. It accepts a block only after it checks
the height, the previous hash, the commit certificate and the application
validity. With not more than f Byzantine validators, a Byzantine peer then
cannot make the node accept a wrong block. One failure that this prevents: a
Byzantine peer sends a block with a certificate of only 2f signatures, or with
signatures from different rounds. The check fails. A peer can still hold back
or delay blocks. The node then asks the next validator.

In this implementation, `chain.VerifyCommit` in `internal/chain` checks a
certificate, and `internal/chain` also checks the block fields. The sync
protocol is in `internal/node/sync.go`, and the node answers a request in the
same file. The commit path (the block store, the application and the WAL) is in
`internal/node/node.go`. ADR-0007 gives the reasons for retransmission and
block sync, and the threat model entry T-12 covers a forged block.

## Equivocation and Evidence

CFT. Detection of a lying node is not a part of the protocol. A node that does
not lie never sends two conflicting messages, so there is nothing to detect.

BFT. Equivocation is two signed, conflicting messages of one validator for the
same height, round and step. The signatures make it a proof: anybody who holds
the public keys can check it. The node makes Evidence from the conflicting
messages that it receives for the current height and for the next height. A node
that has already committed a height makes no Evidence for it, so some honest
nodes can show no Evidence for an equivocation. The node keeps Evidence in
memory (ADR-0006) and gives it through the HTTP API. A third party verifies one
Evidence object with `consensusctl evidence verify` and the genesis file, which
holds the public keys of the validators. The system only detects: there is no
slashing, which is a non-goal. One failure that this covers: a validator votes
for two blocks in one round (scenario S-F2), and later denies it.

In this implementation, the detector is in `internal/evidence`
(`evidence.Verify` is the offline check), and the node calls it at ingress in
`internal/node/node.go`. The HTTP endpoint is in `internal/api`, and the command
is in `cmd/consensusctl`. Evidence is not kept after a restart.

## Crash recovery

CFT. A node stores its term, its vote and its log durably before it answers, so
that it does not vote twice after a restart.

BFT. The rule is the same, but a violation is more serious. A second, different
vote of a restarted honest validator is signed, so it is a provable
equivocation, and the Evidence names that honest validator. The safety argument
counts that validator against the limit f. So the validator writes its intent to
a write-ahead log (WAL) durably before it signs. The order is fixed: a sign
guard checks the intent, the WAL writes it and returns only after the file and
the directory are synced, then the node signs, then it sends the message. A
write error stops the node. After a restart, the node loads the intents of the open height and signs
the same bytes again, so the new signature is identical. One failure that this
prevents: a validator signs a precommit, loses power, restarts without that
memory and signs a precommit for another block in the same round.

Two limits hold. The protection assumes that the disk and the operating system
honor fsync (RISK-16, accepted by the owner). The data directory of a node must
not be shared, deleted or restored from an older copy while the validator is in
the set (RISK-31), because the node can then sign again at a height that it
signed before.

In this implementation, `internal/wal` writes the segments and the block files
by atomic file replacement. The sign guard is `internal/node/guard.go`. The
order of the steps (`node.Node`, method `persistAndSign`) is in
`internal/node/node.go`, and the restart steps are in `internal/node/restart.go`.
[ADR-0005](../proven/architecture/adr/ADR-0005-wal-sign-order.md) gives the
decision.

## Testing

CFT. The usual tests of such a protocol inject crashes, restarts, message loss
and partitions.

BFT. These faults are not enough, because a Byzantine node chooses its messages.
The tests need nodes that lie. The simulation is deterministic: one seed sets all
random choices, so two runs with the same seed, commit and Go version give the
same result, and a failed seed repeats. Byzantine test nodes cover the scenarios
S-F1 to S-F4: an equivocating proposer, a double vote, a silent validator and bad
signatures. The partition and the crash-restart schedules cover S-F5 and S-F6.
They are not Byzantine nodes. After each run, an invariant check examines
Agreement, Validity, Integrity and Liveness. The mass run covers 1000 or more
seeds, with a fault category chosen for each seed. The core has no network and no
timers, so its rules are tested with plain inputs and outputs. One failure that
these tests find: a proposer that sends two blocks, and a rule error that lets
two honest validators commit different blocks. Then the Agreement check fails
and prints the seed.

In this implementation, `internal/byzantine` holds the Byzantine behavior, and
only `internal/sim` and `cmd/byznode` import it. The simulation is in
`internal/sim`, the parallel seed runner is in `internal/sim/runner`, and the
command is `cmd/sim`. The invariant check is in `internal/sim/oracle.go`. The
tests of the core are in `internal/consensus`. The package `internal/archtest`
checks that the honest `cmd/node` does not depend on the Byzantine code.

## Costs and limits

CFT. A cluster of 2c+1 nodes tolerates c stopped nodes. The protocol does not
need a signature on each message. It also needs a timing bound for liveness.

BFT. The same number of faults needs more validators: with f = c, a CFT cluster
needs 2f+1 nodes, and this implementation needs 3f+1. The extra f validators
prevent this failure: with majorities of a CFT cluster and one Byzantine node in
the overlap of two majorities, the two majorities can decide different values
(see "Quorums"). With 3f+1 validators, the overlap of two quorums is f+1 or
more, so one or more of the validators in it is honest. Each validator does
signature work on each vote and checks the signatures of the votes that it
receives. Votes go to each validator by direct broadcast, with retransmission of
the own messages and the known votes of the current height. There is no gossip
layer (deferred). Performance is not a goal, so the document gives no figure.
The node has a limit that is not a difference between CFT and BFT: before GST
there is no liveness, and this is also true for a CFT protocol. The other limits
are in the README.

In this implementation, retransmission is in `internal/node`, and the TCP
transport is in `internal/transport`.

## References

- Ethan Buchman, Jae Kwon, Zarko Milosevic. "The latest gossip on BFT
  consensus". arXiv:1807.04938, 2018. This is the paper of Algorithm 1.
- Diego Ongaro, John Ousterhout. "In Search of an Understandable Consensus
  Algorithm". USENIX Annual Technical Conference, 2014. This is the CFT
  reference of this document.
