# Code review handoff 1: task design-doc

Prepared by the clerk. Facts only. This file is not a review verdict. Sections 1, 2, 4, 5 and 6 come first. Section 3 (the full diff of the paths outside `proven/`) is the last section of the file, after section 6.

## 1. Candidate identity

Checkout `/Users/romanmiakotin/factory/consensus`, branch `factory/design-doc`, HEAD c9eefc2044cbbbebb4e709fb4ef7602de169c111. Base b87e5fc5a59a98b251ca7de4772706872d872e2e.

| Command | Output |
|---|---|
| `git rev-parse 734378b` | 734378b6a13c90f3cc7cd9d7e114b98135cefb33 |
| `git rev-parse 734378b^{tree}` | 5c7307e4cb32c273e7916a13848a03b35fb5e79f |
| `git rev-parse 734378b:docs/cft-vs-bft.md` | efa5b39eebff5121e8626ad0d8cc2132372f769d |
| `git rev-parse 734378b:docs/designdoc_test.go` | 261fd3f34dd0dc2dbb9861ef65455ac00ecfe827 |
| `git diff --name-only 734378b HEAD -- . ':!proven'` | empty (no output): code outside `proven/` at HEAD equals 734378b |

`evidence.json` candidate: commit 734378b6a13c90f3cc7cd9d7e114b98135cefb33, tree 5c7307e4cb32c273e7916a13848a03b35fb5e79f (same as above).

## 2. Changed paths

`git diff --name-status b87e5fc 734378b` (15 paths; 2 outside `proven/`, 13 in `proven/`):

```
A	docs/cft-vs-bft.md
A	docs/designdoc_test.go
M	proven/factory/denials.md
A	proven/factory/report-2026-12-13T14-13-49.md
A	proven/factory/sessions/4eea7f14-623f-4bc6-a632-2f5cdfcb2953.json
M	proven/owner-queue.md
M	proven/plan.md
M	proven/project.md
M	proven/ratification.md
M	proven/requirements.md
M	proven/risks.md
A	proven/tasks/design-doc/goal.md
A	proven/tasks/design-doc/outcome.json
A	proven/tasks/design-doc/review.md
A	proven/tasks/design-doc/state.md
```

(The list has 15 lines: 2 outside `proven/`, 13 under `proven/`.)

`git status --short --untracked-files=all`: empty (no output). No untracked file in scope and no uncommitted change.

## 4. Interface contract

Path: `proven/tasks/design-doc/goal.md`, contract revision 5 (header line 4: "Contract revision: 5"; approval line 6: "mandate r11, issue rule, contract review round 4 (PASS on r4, commit c24f709; ...)"). Blob at 734378b: `git rev-parse 734378b:proven/tasks/design-doc/goal.md` = b9cf018153157e049f4013cc5a40ddda63ffc514.

Section "Interface contracts" (goal.md lines 54-56), word for word:

> - `docs/cft-vs-bft.md`: a public document. Consumer: readers (S-01). Title line of R-01. Level-2 headings of A-01 (a line that starts with `## ` outside fenced code blocks), each exactly one time, in this order: "Fault model", "Quorums", "Signed messages", "Proposer rotation and locks", "Commit certificates and block sync", "Equivocation and Evidence", "Crash recovery", "Testing", "Costs and limits", "References". No other level-2 heading. Level-3 headings inside a section are permitted.
> - No change of C1..C11, of the CLI, of the HTTP API, of the logs or of the `make` targets.

## 5. Verification evidence

Source: `proven/tasks/design-doc/evidence.json` (contract revision 5, approval "mandate r11"; base b87e5fc; candidate 734378b). Recorder for each item: proven-check. Logs under `proven/tasks/design-doc/evidence/`; `runs.jsonl` is in the same folder as `evidence.json`.

| ID | Kind | Step | Command | Exit | Code identity | Log path | duration_ms |
|---|---|---|---|---|---|---|---|
| BASE | baseline | - | `go test -race ./...` | 0 | b87e5fc5a59a98b251ca7de4772706872d872e2e | proven/tasks/design-doc/evidence/BASE.log | 265682 |
| DOCS | check | - | `go test -race -count=1 ./docs/...` | 0 | 734378b | proven/tasks/design-doc/evidence/DOCS.log | 1876 |
| TESTALL | check | - | `go test ./...` | 0 | 734378b | proven/tasks/design-doc/evidence/TESTALL.log | 27634 |
| SCOPE | check | - | `git diff --name-only b87e5fc 734378b` | 0 | 734378b | proven/tasks/design-doc/evidence/SCOPE.log | 61 |
| LINKS | check | - | `git ls-files --error-unmatch README.md docs/spec-map.md proven/architecture/adr/ADR-0005-wal-sign-order.md` | 0 | 734378b | proven/tasks/design-doc/evidence/LINKS.log | 36 |
| REG.static | full-regression | static | `make check` | 0 | 734378b | proven/tasks/design-doc/evidence/REG.static.log | 3769 |
| REG.vuln | full-regression | vuln | `make vuln` | 0 | 734378b | proven/tasks/design-doc/evidence/REG.vuln.log | 2165 |
| REG.secrets | full-regression | secrets | `make secrets` | 0 | 734378b | proven/tasks/design-doc/evidence/REG.secrets.log | 21268 |
| REG.test-race | full-regression | test-race | `go test -race ./...` | 0 | 734378b | proven/tasks/design-doc/evidence/REG.test-race.log | 3586 |
| REG.test-linux | full-regression | test-linux | `make test-linux` | 0 | 734378b | proven/tasks/design-doc/evidence/REG.test-linux.log | 389372 |
| REG.sim-full | full-regression | sim-full | `make sim-full` | 0 | 734378b | proven/tasks/design-doc/evidence/REG.sim-full.log | 13910 |
| REG.fuzz | full-regression | fuzz | `make fuzz FUZZTIME=30s` | 0 | 734378b | proven/tasks/design-doc/evidence/REG.fuzz.log | 587636 |
| REG.demo-smoke | full-regression | demo-smoke | `make demo-smoke` | 0 | 734378b | proven/tasks/design-doc/evidence/REG.demo-smoke.log | 158630 |
| REG.compose-smoke | full-regression | compose-smoke | `make compose-smoke` | 0 | 734378b | proven/tasks/design-doc/evidence/REG.compose-smoke.log | 79274 |

"734378b" in the Code identity column is the full commit 734378b6a13c90f3cc7cd9d7e114b98135cefb33 in `evidence.json`. Fourteen items; no accepted failure is recorded.

Mutant summary (`proven/tasks/design-doc/evidence-notes/mutants.md`, candidate 734378b, document blob efa5b39eebff5121e8626ad0d8cc2132372f769d):

- Detected / total: 45 of 45 mutants (D1..D45) detected. No mutant survived.
- Control C1 (Raft title wrapped over three lines, `consensusctl evidence verify` wrapped over two lines): `go test -count=1 ./docs/` gives `ok` (passes).
- Method (as recorded): detached worktree of the candidate at `bin/dd-mut` (ignored path, never committed); command `go test -count=1 -run TestDesignDoc ./docs/`; the document restored after each run. The file notes that D11 and D30 needed several edits and that D31 used `rm` of the file in the worktree.

## 6. Pre-review check

Command: `proven-check task design-doc --gate review`. Result, word for word: `proven-check task design-doc --gate review: PASS (0 fail, 0 warn)` (exit 0).

Items required by the coordinator:

| Item | Recorded | Code identity | Exit |
|---|---|---|---|
| BASE | yes | b87e5fc5a59a98b251ca7de4772706872d872e2e (base) | 0 |
| DOCS | yes | 734378b | 0 |
| TESTALL | yes | 734378b | 0 |
| LINKS | yes | 734378b | 0 |
| SCOPE | yes | 734378b | 0 |
| static | yes (REG.static) | 734378b | 0 |
| vuln | yes (REG.vuln) | 734378b | 0 |
| secrets | yes (REG.secrets) | 734378b | 0 |
| test-race | yes (REG.test-race) | 734378b | 0 |
| test-linux | yes (REG.test-linux) | 734378b | 0 |
| sim-full | yes (REG.sim-full) | 734378b | 0 |
| fuzz | yes (REG.fuzz) | 734378b | 0 |
| demo-smoke | yes (REG.demo-smoke) | 734378b | 0 |
| compose-smoke | yes (REG.compose-smoke) | 734378b | 0 |

Missing items: none found among the items above. Notes of fact: (1) the clerk did not re-run any check; (2) no long check is `running`; (3) the review gate lists no `review` verdict yet in `evidence.json` (no `review` field); (4) the log files exist in the repository (`git ls-files --error-unmatch` on `evidence/BASE.log` exits 0); (5) AC-10 (owner approval of the document, goal.md) is not part of this handoff and `evidence.json` has no record of it.

## 3. Full diff of the paths outside `proven/`

Command: `git diff b87e5fc 734378b -- . ':!proven'` (764 lines; two new files, `docs/cft-vs-bft.md` and `docs/designdoc_test.go`). The raw output follows without change.

```diff
diff --git a/docs/cft-vs-bft.md b/docs/cft-vs-bft.md
new file mode 100644
index 0000000..efa5b39
--- /dev/null
+++ b/docs/cft-vs-bft.md
@@ -0,0 +1,256 @@
+# CFT vs BFT: what changes when nodes cannot be trusted
+
+This document compares this implementation with a leader-based crash fault
+tolerant (CFT) protocol of the Raft type. The implementation is Tendermint
+Algorithm 1 in Go, with a fixed set of validators. Each section has the same
+three parts: what a CFT protocol does, what changes when nodes can lie and why,
+and where this implementation does it in the code.
+
+What stays the same: the validators replicate a deterministic key-value
+application through a hash-linked chain of blocks. Each block holds a list of
+transactions, the hash of the previous block, and the proof that the previous
+block was decided.
+
+[README.md](../README.md) tells how to run the cluster and the simulation.
+[spec-map.md](spec-map.md) maps each line of Algorithm 1 to the code and to the
+tests.
+
+Letters: f is the maximum number of Byzantine validators, and n = 3f+1. For a
+CFT protocol the document uses c for the number of stopped nodes that it
+tolerates. Where it compares the cost of the same number of faults, c = f.
+
+## Fault model
+
+CFT. Nodes can stop and restart, and messages can be lost or delayed, but a
+node does not send false messages. A cluster of 2c+1 nodes tolerates c stopped
+nodes. The protocol needs a timing bound for liveness (election timeouts). Its
+safety does not depend on timing.
+
+BFT. A crashed node stops and does not lie. A Byzantine node can send any
+message, or no message, but it cannot sign with the key of another validator
+(threat model T-01). The fault model is n = 3f+1 fixed validators, with up to f Byzantine. The
+default is n = 4 and f = 1. The network is partially synchronous: before an
+unknown time GST, delays have no bound; after GST, a message between honest
+validators that arrives, arrives within a bound. With not more than f Byzantine
+validators, these safety guarantees hold under any delays, losses, reorders and
+partitions:
+
+- Agreement: honest validators never commit different blocks at one height.
+- Validity: each committed block obeys the rules of the application.
+- Integrity: each committed block has a commit certificate with 2f+1 or more
+  valid precommit signatures of different validators for that block, in the same
+  height and round.
+
+Liveness holds only after GST, if 2f+1 or more honest validators run: the height
+increases. There is no liveness guarantee before GST. One failure that the model
+covers: a Byzantine proposer sends block A to some validators and block B to the
+others. The honest validators must not commit both.
+
+In this implementation, `types.ValidatorSet` in `internal/types` holds the keys
+of the validators and gives f and the quorum size. `internal/runtime` refuses a
+genesis file whose validator count is not 3f+1. The simulation in
+`internal/sim` checks Agreement, Validity, Integrity and Liveness after each
+run. The README states the same guarantees and their limits.
+
+## Quorums
+
+CFT. A quorum is a majority. Two majorities share one node or more, and that
+node does not lie. With the vote rule of an election (see "Proposer rotation and
+locks"), two quorums cannot decide different values.
+
+BFT. A quorum is 2f+1 of 3f+1 validators, which is not the same as a majority of
+n. Two quorums of 2f+1 share f+1 or more validators. At most f of them are
+Byzantine, so the two quorums share one or more honest validators. An honest
+validator votes once for one value in a round. A shared validator that can vote
+for two values breaks the majority argument. One failure: take three nodes and
+the majority of two. If the one shared node is Byzantine, it says A to one side
+and B to the other side, and both sides get a majority. With four validators and
+a quorum of three, the two quorums share two validators, and one of them is
+honest.
+
+In this implementation, `types.ValidatorSet.Quorum` in `internal/types` gives
+2f+1. The core in `internal/consensus` counts each validator once for each value
+in a round (contract C1, invariant 4).
+
+## Signed messages
+
+CFT. The content of peer messages is trusted, so the protocol does not need a
+signature on each message. A follower checks the term and the log position of
+the leader, but it trusts the content of its messages.
+
+BFT. A message can come from a liar, so each proposal, prevote and precommit is
+signed with ed25519, and the signature covers the height, round, kind, value and
+validator index, with a domain string and the chain ID. The node discards a
+message with a bad signature or a sender outside the validator set. It discards
+a message of a past height. It keeps a message of the next height in a bounded
+buffer. A message of a later height is a trigger for block sync. The core keeps
+the messages of future rounds of the current height. One failure that this
+prevents: a Byzantine validator sends a prevote with the name of an honest
+validator. Without the signature check, the vote would count. A transaction,
+a block-sync frame and the `Hello` frame are not signed. The node checks their
+contents by other rules, and the connection does not authenticate the peer.
+
+In this implementation, the ingress rule is in `internal/node/node.go`
+(`node.Node`, method `ingress`). The sign bytes and the ed25519 calls are in
+`internal/types/sign.go`. The frame formats are in `internal/types`. The
+contracts C2 (ingress), C3 and C4 give the exact rules, and the threat model
+entries T-01 and T-09 give the reasons.
+
+## Proposer rotation and locks
+
+CFT. A stable leader proposes until the followers stop hearing from it, because
+it stopped, is slow or is cut off. Then an election selects a new leader. A node
+votes in an election only for a candidate whose log is at least as up to date as
+its own. With the majority rule, each new leader then has each committed entry.
+This vote rule does a job like the lock of BFT.
+
+BFT. A stable leader that lies could stay forever and send different blocks to
+different validators. So the proposer changes by height and round. The timeout of each
+step is base + round × delta, and the default genesis sets delta above zero, so
+the timeouts increase with the round. A slow or silent proposer then costs one
+round. The validators also keep two pairs of values. The lock is
+lockedValue/lockedRound. The valid value is validValue/validRound. One failure
+that the lock prevents: a value v is decided in round r, which means 2f+1
+precommits for v. Then f+1 or more honest validators are locked on v. A later
+round of the same height cannot get 2f+1 prevotes for a different value, so it
+cannot decide it. When no value was decided, a lock can move to the value of a
+higher round that has 2f+1 prevotes. This can be the same value or a different
+value. The proposer of a new round proposes validValue with validRound, so that
+the validators that are locked can accept it (Algorithm 1 line 28). This helps
+liveness. The document does not claim more than the lock lemma that
+`proven/tasks/lock-properties/explanation.md` states and tests.
+
+In this implementation, `consensus.Proposer` in `internal/consensus` selects the
+proposer from the height and the round, and `consensus.Config` in the same
+package gives the timeout of each step. The rules of Algorithm 1 are in
+`internal/consensus/rules.go`. The default genesis comes from `cmd/consensusctl`
+(`keygen`).
+
+## Commit certificates and block sync
+
+CFT. The leader marks an entry as committed when an entry of its current term is
+stored on a majority. The followers learn the commit position from the leader and
+trust it. The nodes replicate a log of commands for a deterministic state
+machine.
+
+BFT. A follower cannot trust a claim "this block is committed". A block carries
+the commit certificate of the previous block: 2f+1 or more signed precommits of
+different validators for that block, in the same height and round. A lagging
+node gets missed blocks by block sync. It accepts a block only after it checks
+the height, the previous hash, the commit certificate and the application
+validity. With not more than f Byzantine validators, a Byzantine peer then
+cannot make the node accept a wrong block. One failure that this prevents: a
+Byzantine peer sends a block with a certificate of only 2f signatures, or with
+signatures from different rounds. The check fails. A peer can still hold back
+or delay blocks. The node then asks the next validator.
+
+In this implementation, `chain.VerifyCommit` in `internal/chain` checks a
+certificate, and `internal/chain` also checks the block fields. The sync
+protocol is in `internal/node/sync.go`, and the node answers a request in the
+same file. The commit path (the block store, the application and the WAL) is in
+`internal/node/node.go`. ADR-0007 gives the reasons for retransmission and
+block sync, and the threat model entry T-12 covers a forged block.
+
+## Equivocation and Evidence
+
+CFT. Detection of a lying node is not a part of the protocol. A node that does
+not lie never sends two conflicting messages, so there is nothing to detect.
+
+BFT. Equivocation is two signed, conflicting messages of one validator for the
+same height, round and step. The signatures make it a proof: anybody who holds
+the public keys can check it. The node makes Evidence from the conflicting
+messages that it receives for the current height and for the next height. A node
+that has already committed a height makes no Evidence for it, so some honest
+nodes can show no Evidence for an equivocation. The node keeps Evidence in
+memory (ADR-0006) and gives it through the HTTP API. A third party verifies one
+Evidence object with `consensusctl evidence verify` and the genesis file, which
+holds the public keys of the validators. The system only detects: there is no
+slashing, which is a non-goal. One failure that this covers: a validator votes
+for two blocks in one round (scenario S-F2), and later denies it.
+
+In this implementation, the detector is in `internal/evidence`
+(`evidence.Verify` is the offline check), and the node calls it at ingress in
+`internal/node/node.go`. The HTTP endpoint is in `internal/api`, and the command
+is in `cmd/consensusctl`. Evidence is not kept after a restart.
+
+## Crash recovery
+
+CFT. A node stores its term, its vote and its log durably before it answers, so
+that it does not vote twice after a restart.
+
+BFT. The same rule is stronger here, because a second, different vote of a
+restarted honest validator is signed. It is then a provable equivocation, and
+the Evidence names that honest validator. The safety argument counts that
+validator against the limit f. So the validator writes its intent to a write-ahead
+log (WAL) durably before it signs. The order is fixed: a sign guard checks the
+intent, the WAL writes it and returns only after the file and the directory are
+synced, then the node signs, then it sends the message. A write error stops the
+node. After a restart, the node loads the intents of the open height and signs
+the same bytes again, so the new signature is identical. One failure that this
+prevents: a validator signs a precommit, loses power, restarts without that
+memory and signs a precommit for another block in the same round.
+
+Two limits hold. The protection assumes that the disk and the operating system
+honor fsync (RISK-16, accepted by the owner). The data directory of a node must
+not be shared, deleted or restored from an older copy while the validator is in
+the set (RISK-31), because the node can then sign again at a height that it
+signed before.
+
+In this implementation, `internal/wal` writes the segments and the block files
+by atomic file replacement. The sign guard is `internal/node/guard.go`. The
+order of the steps (`node.Node`, method `persistAndSign`) is in
+`internal/node/node.go`, and the restart steps are in `internal/node/restart.go`.
+[ADR-0005](../proven/architecture/adr/ADR-0005-wal-sign-order.md) gives the
+decision.
+
+## Testing
+
+CFT. The usual tests of such a protocol inject crashes, restarts, message loss
+and partitions.
+
+BFT. These faults are not enough, because a Byzantine node chooses its messages.
+The tests need nodes that lie. The simulation is deterministic: one seed sets all
+random choices, so two runs with the same seed, commit and Go version give the
+same result, and a failed seed repeats. Byzantine test nodes cover the scenarios
+S-F1 to S-F4: an equivocating proposer, a double vote, a silent validator and bad
+signatures. The partition and the crash-restart schedules cover S-F5 and S-F6.
+They are not Byzantine nodes. After each run, an invariant check examines
+Agreement, Validity, Integrity and Liveness. The mass run covers 1000 or more
+seeds, with a fault category chosen for each seed. The core has no network and no
+timers, so its rules are tested with plain inputs and outputs. One failure that
+these tests find: a proposer that sends two blocks, and a rule error that lets
+two honest validators commit different blocks. Then the Agreement check fails
+and prints the seed.
+
+In this implementation, `internal/byzantine` holds the Byzantine behavior, and
+only `internal/sim` and `cmd/byznode` import it. The simulation is in
+`internal/sim`, the parallel seed runner is in `internal/sim/runner`, and the
+command is `cmd/sim`. The invariant check is in `internal/sim/oracle.go`. The
+tests of the core are in `internal/consensus`. The package `internal/archtest`
+checks that the honest `cmd/node` does not depend on the Byzantine code.
+
+## Costs and limits
+
+CFT. A cluster of 2c+1 nodes tolerates c stopped nodes. The protocol does not
+need a signature on each message. It also needs a timing bound for liveness.
+
+BFT. The same number of faults needs more validators: with f = c, a CFT cluster
+needs 2f+1 nodes, and this implementation needs 3f+1. Each validator does
+signature work on each vote and checks the signatures of the votes that it
+receives. Votes go to each validator by direct broadcast, with retransmission of
+the own messages and the known votes of the current height. There is no gossip
+layer (deferred). Performance is not a goal, so the document gives no figure.
+The node has a limit that is not a difference between CFT and BFT: before GST
+there is no liveness, and this is also true for a CFT protocol. The other limits
+are in the README.
+
+In this implementation, retransmission is in `internal/node`, and the TCP
+transport is in `internal/transport`.
+
+## References
+
+- Ethan Buchman, Jae Kwon, Zarko Milosevic. "The latest gossip on BFT
+  consensus". arXiv:1807.04938, 2018. This is the paper of Algorithm 1.
+- Diego Ongaro, John Ousterhout. "In Search of an Understandable Consensus
+  Algorithm". USENIX Annual Technical Conference, 2014. This is the CFT
+  reference of this document.
diff --git a/docs/designdoc_test.go b/docs/designdoc_test.go
new file mode 100644
index 0000000..261fd3f
--- /dev/null
+++ b/docs/designdoc_test.go
@@ -0,0 +1,496 @@
+package docs
+
+// The checks of docs/cft-vs-bft.md (task design-doc, A-05). They read the
+// document, .gitignore and a directory scan of internal/ and cmd/. They use the
+// Go standard library, no network and no child process. Each message names the
+// section or the defect. The matching rules are the rules of the task goal,
+// section "Acceptance criteria": a heading is a "## " line outside a fenced
+// block; white space is joined before each match; a required word is matched in
+// the section body without letter case, unless the rule says otherwise; a
+// banned word is matched as a whole word; a formula string is a token (the
+// character before it is not a letter or a digit).
+
+import (
+	"io/fs"
+	"os"
+	"path"
+	"path/filepath"
+	"regexp"
+	"strings"
+	"testing"
+	"unicode"
+)
+
+const (
+	ddFile  = "docs/cft-vs-bft.md"
+	ddTitle = "# CFT vs BFT: what changes when nodes cannot be trusted"
+	ddWords = 3000
+)
+
+// ddSections are the level-2 headings of the interface contract, in order.
+var ddSections = []string{
+	"Fault model",
+	"Quorums",
+	"Signed messages",
+	"Proposer rotation and locks",
+	"Commit certificates and block sync",
+	"Equivocation and Evidence",
+	"Crash recovery",
+	"Testing",
+	"Costs and limits",
+	"References",
+}
+
+// ---- the document as text --------------------------------------------------------
+
+type ddDoc struct {
+	text     string
+	lines    []rdLine
+	intro    []rdLine    // the lines between the title line and the first level-2 heading
+	sections []rdSection // level-2 sections, in order of the file
+	headings []string    // the text of each heading of any level outside fenced blocks
+}
+
+// loadDesignDoc reads the document and cuts it into lines and sections. The
+// fence rules are those of rdFenceOf (the README check).
+func loadDesignDoc(t *testing.T) *ddDoc {
+	t.Helper()
+	data, err := os.ReadFile(filepath.Join(repoRoot, filepath.FromSlash("docs/cft-vs-bft.md")))
+	if err != nil {
+		t.Fatalf("the design doc %s cannot be read (it must exist): %v", ddFile, err)
+	}
+	d := &ddDoc{text: string(data)}
+	open := ""
+	cur := -1
+	for i, s := range strings.Split(d.text, "\n") {
+		l := rdLine{no: i + 1, text: strings.TrimRight(s, "\r")}
+		run, rest, isFence := rdFenceOf(l.text)
+		switch {
+		case open == "" && isFence:
+			open, l.fence = run, true
+		case open != "":
+			if isFence && run[0] == open[0] && len(run) >= len(open) && strings.TrimSpace(rest) == "" {
+				open, l.fence = "", true
+			} else {
+				l.fenced = true
+			}
+		}
+		d.lines = append(d.lines, l)
+		if !l.fence && !l.fenced {
+			if m := rdHeadingRe.FindStringSubmatch(l.text); m != nil {
+				d.headings = append(d.headings, m[1])
+			}
+			if name, ok := strings.CutPrefix(l.text, "## "); ok {
+				d.sections = append(d.sections, rdSection{name: strings.TrimSpace(name)})
+				cur = len(d.sections) - 1
+				continue
+			}
+		}
+		switch {
+		case cur >= 0:
+			d.sections[cur].lines = append(d.sections[cur].lines, l)
+		case i > 0:
+			d.intro = append(d.intro, l)
+		}
+	}
+	return d
+}
+
+// ddFlat joins each run of white space (line breaks included) to one space.
+func ddFlat(s string) string { return strings.Join(strings.Fields(s), " ") }
+
+// find returns the section with the exact name, or false.
+func (d *ddDoc) find(name string) (rdSection, bool) {
+	for _, s := range d.sections {
+		if s.name == name {
+			return s, true
+		}
+	}
+	return rdSection{}, false
+}
+
+// ---- matching rules ----------------------------------------------------------------
+
+type ddKind int
+
+const (
+	ddPlain   ddKind = iota // case-insensitive substring
+	ddCase                  // case-sensitive substring
+	ddWord                  // case-sensitive whole word
+	ddFormula               // case-insensitive token: no letter or digit before it
+)
+
+type ddNeed struct {
+	s    string
+	kind ddKind
+}
+
+func ddHas(flat string, n ddNeed) bool {
+	switch n.kind {
+	case ddCase:
+		return strings.Contains(flat, n.s)
+	case ddWord:
+		return regexp.MustCompile(`(?:^|[^\p{L}])` + regexp.QuoteMeta(n.s) + `(?:[^\p{L}]|$)`).MatchString(flat)
+	case ddFormula:
+		return regexp.MustCompile(`(?i)(?:^|[^\p{L}\p{N}])` + regexp.QuoteMeta(n.s)).MatchString(flat)
+	}
+	return strings.Contains(strings.ToLower(flat), strings.ToLower(n.s))
+}
+
+// ddBannedWord finds a whole word (a letter before or after it makes no match).
+func ddBannedWord(flat, word string) bool {
+	return regexp.MustCompile(`(?i)(?:^|[^\p{L}])` + regexp.QuoteMeta(word) + `(?:[^\p{L}]|$)`).MatchString(flat)
+}
+
+func ddPlainNeeds(words ...string) []ddNeed {
+	var out []ddNeed
+	for _, w := range words {
+		out = append(out, ddNeed{w, ddPlain})
+	}
+	return out
+}
+
+// ddRequired lists the strings that each section body must have (AC-02).
+var ddRequired = map[string][]ddNeed{
+	"Fault model": append(ddPlainNeeds("crash", "Byzantine"),
+		ddNeed{"3f+1", ddFormula}, ddNeed{"2f+1", ddFormula},
+		ddNeed{"GST", ddPlain}, ddNeed{"Agreement", ddPlain}, ddNeed{"Validity", ddPlain},
+		ddNeed{"Integrity", ddPlain}, ddNeed{"Liveness", ddPlain}),
+	"Quorums": append([]ddNeed{{"2f+1", ddFormula}, {"f+1", ddFormula}},
+		ddPlainNeeds("majority", "honest")...),
+	"Signed messages": ddPlainNeeds("ed25519", "signature", "validator set", "proposal", "prevote", "precommit"),
+	"Proposer rotation and locks": append(ddPlainNeeds("proposer", "leader", "timeout"),
+		ddNeed{"lockedValue", ddCase}, ddNeed{"lockedRound", ddCase},
+		ddNeed{"validValue", ddCase}, ddNeed{"validRound", ddCase}),
+	"Commit certificates and block sync": append([]ddNeed{{"commit certificate", ddPlain}, {"2f+1", ddFormula}},
+		ddPlainNeeds("block sync")...),
+	"Equivocation and Evidence": append(ddPlainNeeds("equivocation", "consensusctl evidence verify", "slashing"),
+		ddNeed{"Evidence", ddWord}),
+	"Crash recovery": ddPlainNeeds("WAL", "fsync", "data directory", "restart"),
+	"Testing":        ddPlainNeeds("seed", "Byzantine", "Agreement", "1000"),
+	"Costs and limits": append([]ddNeed{{"3f+1", ddFormula}, {"2f+1", ddFormula}},
+		ddPlainNeeds("not a goal", "gossip", "GST")...),
+}
+
+// ddCodeSections must name one or more code paths (AC-03 (a)).
+var ddCodeSections = []string{
+	"Signed messages",
+	"Proposer rotation and locks",
+	"Commit certificates and block sync",
+	"Equivocation and Evidence",
+	"Crash recovery",
+	"Testing",
+}
+
+// ---- code paths -----------------------------------------------------------------
+
+// ddCodeDirs scans internal/ and cmd/: the directories that have one or more
+// .go files, test files included (the key is the slash path from the root).
+func ddCodeDirs(t *testing.T) map[string]bool {
+	t.Helper()
+	set := map[string]bool{}
+	for _, top := range []string{"cmd", "internal"} {
+		err := filepath.WalkDir(filepath.Join(repoRoot, top), func(p string, e fs.DirEntry, err error) error {
+			if err != nil {
+				return err
+			}
+			if e.IsDir() {
+				if e.Name() == "testdata" {
+					return filepath.SkipDir
+				}
+				return nil
+			}
+			if strings.HasSuffix(p, ".go") {
+				rel, err := filepath.Rel(repoRoot, filepath.Dir(p))
+				if err != nil {
+					return err
+				}
+				set[filepath.ToSlash(rel)] = true
+			}
+			return nil
+		})
+		if err != nil {
+			t.Fatalf("the directory %s cannot be scanned: %v", top, err)
+		}
+	}
+	return set
+}
+
+// ddCodePaths lists the code paths of a text: the path tokens (rdPathTokens)
+// that start with internal/ or cmd/.
+func ddCodePaths(s string) []string {
+	var out []string
+	for _, tok := range rdPathTokens(s) {
+		if strings.HasPrefix(tok, "internal/") || strings.HasPrefix(tok, "cmd/") {
+			out = append(out, tok)
+		}
+	}
+	return out
+}
+
+// ddCodePathOK is true for a directory of the scan or an existing .go file in one.
+func ddCodePathOK(dirs map[string]bool, p string) bool {
+	if dirs[p] {
+		return true
+	}
+	if !strings.HasSuffix(p, ".go") || !dirs[path.Dir(p)] {
+		return false
+	}
+	st, err := os.Stat(filepath.Join(repoRoot, filepath.FromSlash(p)))
+	return err == nil && !st.IsDir()
+}
+
+// ---- the tests -------------------------------------------------------------------
+
+// AC-01: title, introduction, headings, bodies.
+func TestDesignDoc_Structure(t *testing.T) {
+	d := loadDesignDoc(t)
+	if first := d.lines[0].text; first != ddTitle {
+		t.Errorf("design doc title: the first line is %q, want %q", first, ddTitle)
+	}
+
+	intro := ""
+	for _, l := range d.intro {
+		intro += l.text + "\n"
+	}
+	if strings.TrimSpace(intro) == "" {
+		t.Error("design doc introduction: no text between the title and the first level-2 heading")
+	}
+	has := map[string]bool{}
+	for _, ln := range linksOf(d.intro) {
+		has[rdLinkPath(ln.target)] = true
+	}
+	for _, want := range []string{"../README.md", "spec-map.md"} {
+		if !has[want] {
+			t.Errorf("design doc introduction: no link to %s", want)
+		}
+	}
+
+	var got []string
+	for _, s := range d.sections {
+		got = append(got, s.name)
+	}
+	count := map[string]int{}
+	for _, g := range got {
+		count[g]++
+	}
+	known := map[string]bool{}
+	for _, w := range ddSections {
+		known[w] = true
+		switch count[w] {
+		case 1:
+		case 0:
+			t.Errorf("design doc headings: the level-2 heading %q is missing", w)
+		default:
+			t.Errorf("design doc headings: the level-2 heading %q is present %d times, want one", w, count[w])
+		}
+	}
+	for _, g := range got {
+		if !known[g] {
+			t.Errorf("design doc headings: the level-2 heading %q is not one of the ten sections", g)
+		}
+	}
+	// The order: the first occurrences of the known headings must follow ddSections.
+	pos := map[string]int{}
+	for i, w := range ddSections {
+		pos[w] = i
+	}
+	last, seen := -1, map[string]bool{}
+	for _, g := range got {
+		i, ok := pos[g]
+		if !ok || seen[g] {
+			continue
+		}
+		seen[g] = true
+		if i < last {
+			t.Errorf("design doc headings: the heading %q is out of order; the order is %q, want %q", g, got, ddSections)
+			break
+		}
+		last = i
+	}
+
+	for _, name := range ddSections {
+		s, ok := d.find(name)
+		if !ok {
+			continue
+		}
+		if strings.TrimSpace(ddFlat(s.flat())) == "" {
+			t.Errorf("design doc section %q: the body is empty", name)
+		}
+	}
+}
+
+// AC-02: the required words of each section.
+func TestDesignDoc_RequiredWords(t *testing.T) {
+	d := loadDesignDoc(t)
+	for _, name := range ddSections {
+		needs, ok := ddRequired[name]
+		if !ok {
+			continue
+		}
+		s, found := d.find(name)
+		if !found {
+			t.Errorf("design doc section %q: missing, so its required words cannot be found", name)
+			continue
+		}
+		flat := s.flat()
+		for _, n := range needs {
+			if !ddHas(flat, n) {
+				t.Errorf("design doc section %q: the required %s %q is missing", name, ddKindName(n.kind), n.s)
+			}
+		}
+	}
+}
+
+func ddKindName(k ddKind) string {
+	switch k {
+	case ddCase:
+		return "string (case-sensitive)"
+	case ddWord:
+		return "word (case-sensitive, whole word)"
+	case ddFormula:
+		return "formula token"
+	}
+	return "string"
+}
+
+// AC-03: the code paths.
+func TestDesignDoc_CodePaths(t *testing.T) {
+	d := loadDesignDoc(t)
+	dirs := ddCodeDirs(t)
+	for _, name := range ddCodeSections {
+		s, ok := d.find(name)
+		if !ok {
+			t.Errorf("design doc section %q: missing, so its code paths cannot be found", name)
+			continue
+		}
+		if len(ddCodePaths(s.flat())) == 0 {
+			t.Errorf("design doc section %q: no code path (internal/<package> or cmd/<command>)", name)
+		}
+	}
+	for _, l := range d.lines {
+		for _, p := range ddCodePaths(l.text) {
+			if !ddCodePathOK(dirs, p) {
+				t.Errorf("design doc line %d: the code path %q is not a directory with Go files of internal/ or cmd/, and not a Go file in one", l.no, p)
+			}
+		}
+	}
+}
+
+// AC-04: the references and the URL rule.
+func TestDesignDoc_References(t *testing.T) {
+	d := loadDesignDoc(t)
+	if s, ok := d.find("References"); !ok {
+		t.Error(`design doc section "References": missing`)
+	} else {
+		flat := s.flat()
+		for _, want := range []string{"1807.04938", "In Search of an Understandable Consensus Algorithm"} {
+			if !strings.Contains(flat, want) {
+				t.Errorf("design doc section %q: the reference text %q is missing (case-sensitive)", "References", want)
+			}
+		}
+	}
+	for _, l := range d.lines {
+		low := strings.ToLower(l.text)
+		for _, p := range []string{"http://", "https://", "www."} {
+			if strings.Contains(low, p) {
+				t.Errorf("design doc line %d: the external URL form %q (the document has no URL)", l.no, p)
+			}
+		}
+	}
+}
+
+var (
+	ddHexRe  = regexp.MustCompile(`[0-9a-fA-F]{64,}`)
+	ddPerfRe = regexp.MustCompile(`(?i)[0-9][0-9.,]*\s*(?:tx/s|tps|transactions per second|transactions/s|ops/s|ms|µs)(?:[^\p{L}]|$)`)
+)
+
+// AC-05 (a), (b), (c), (d), (f): the public text rules.
+func TestDesignDoc_PublicText(t *testing.T) {
+	d := loadDesignDoc(t)
+	flat := ddFlat(d.text)
+	for _, w := range []string{"teaching", "training", "educational"} {
+		if ddBannedWord(flat, w) {
+			t.Errorf("design doc: the word %q, which a public document of this project must not have", w)
+		}
+	}
+	if ddBannedWord(flat, "study project") {
+		t.Error(`design doc: the words "study project", which a public document of this project must not have`)
+	}
+	for _, l := range d.lines {
+		for _, c := range l.text {
+			if unicode.Is(unicode.Cyrillic, c) {
+				t.Errorf("design doc line %d: a Cyrillic letter (the document is English and has no text of the TZ)", l.no)
+				break
+			}
+		}
+		if h := ddHexRe.FindString(l.text); h != "" {
+			t.Errorf("design doc line %d: a hex string of %d characters (no key, seed or hash)", l.no, len(h))
+		}
+		if strings.HasPrefix(l.text, "-----BEGIN") {
+			t.Errorf("design doc line %d: a line that starts with -----BEGIN (a key)", l.no)
+		}
+		if strings.Contains(l.text, "![") || strings.Contains(strings.ToLower(l.text), "<img") {
+			t.Errorf("design doc line %d: an image (the document has no image)", l.no)
+		}
+		for _, p := range []string{"/Users/", "/home/", `C:\`} {
+			if strings.Contains(l.text, p) {
+				t.Errorf("design doc line %d: the local absolute path %q", l.no, p)
+			}
+		}
+	}
+	if m := ddPerfRe.FindString(flat); m != "" {
+		t.Errorf("design doc: a performance figure or a timeout value %q (NFR-10: the document has no figure)", strings.TrimSpace(m))
+	}
+}
+
+// AC-05 (e): the links.
+func TestDesignDoc_Links(t *testing.T) {
+	d := loadDesignDoc(t)
+	anchors := map[string]bool{}
+	for _, h := range d.headings {
+		anchors[rdAnchor(h)] = true
+	}
+	for _, ln := range linksOf(d.lines) {
+		target := ln.target
+		switch {
+		case rdIsURL(target):
+			t.Errorf("design doc line %d: the external link %q (the document has no external link)", ln.no, target)
+			continue
+		case strings.HasPrefix(target, "#"):
+			if !anchors[strings.ToLower(strings.TrimPrefix(target, "#"))] {
+				t.Errorf("design doc line %d: the link %q names no heading of the document", ln.no, target)
+			}
+			continue
+		}
+		p := rdLinkPath(target)
+		if p == "" || strings.HasPrefix(p, "/") {
+			t.Errorf("design doc line %d: the link %q is not a relative path", ln.no, target)
+			continue
+		}
+		rel := path.Clean(path.Join("docs", p)) // the document is in docs/
+		if rel == ".." || strings.HasPrefix(rel, "../") {
+			t.Errorf("design doc line %d: the link %q leaves the repository", ln.no, target)
+			continue
+		}
+		if _, err := os.Stat(filepath.Join(repoRoot, filepath.FromSlash(rel))); err != nil {
+			t.Errorf("design doc line %d: the link %q (%s) does not resolve to a file or a directory of the repository", ln.no, target, rel)
+		} else if pat, ig := rdIgnored(t, rel); ig {
+			t.Errorf("design doc line %d: the link %q (%s) is an ignored path (.gitignore pattern %q): Git does not track it", ln.no, target, rel, pat)
+		}
+	}
+}
+
+// AC-05 (g): the length.
+func TestDesignDoc_Length(t *testing.T) {
+	d := loadDesignDoc(t)
+	n := 0
+	for _, l := range d.lines {
+		if !l.fence && !l.fenced {
+			n += len(strings.Fields(l.text))
+		}
+	}
+	if n > ddWords {
+		t.Errorf("design doc length: %d words outside fenced blocks, the limit is %d (TZ 9.3: a short document)", n, ddWords)
+	}
+}
```
