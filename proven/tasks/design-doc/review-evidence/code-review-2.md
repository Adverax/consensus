# design-doc: code review round 2, evidence package

Prepared by the clerk. Facts only. This is not a review verdict.
Checkout `/Users/romanmiakotin/factory/consensus`, branch `factory/design-doc`, HEAD 920edca.
Base b87e5fc, previous candidate 734378b, new candidate 30e1c34.

## 1. Identity

| Item | Value |
|---|---|
| `git rev-parse 30e1c34` | 30e1c3423107b4d88d7826d19bc13558357ba695 |
| `git rev-parse 30e1c34^{tree}` | a6e2af258cfe310f3ec28a59deb003a42ad92b1e |
| blob `docs/cft-vs-bft.md` at 30e1c34 | c446b7157f1c4e56b85fc734a23287644ac21658 |
| blob `docs/designdoc_test.go` at 30e1c34 | 12aef2d02b606ea81aef8c195721b51242f4dd83 |
| `git diff --name-only 30e1c34 HEAD -- . ':!proven'` | empty (no output) |

## 2. Changed paths

`git diff --name-status b87e5fc 30e1c34`: 36 paths.

~~~~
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
A	proven/tasks/design-doc/evidence-notes/mutants.md
A	proven/tasks/design-doc/evidence.json
A	proven/tasks/design-doc/evidence/BASE.log
A	proven/tasks/design-doc/evidence/DOCS.log
A	proven/tasks/design-doc/evidence/LINKS.log
A	proven/tasks/design-doc/evidence/REG.compose-smoke.log
A	proven/tasks/design-doc/evidence/REG.demo-smoke.log
A	proven/tasks/design-doc/evidence/REG.fuzz.log
A	proven/tasks/design-doc/evidence/REG.secrets.log
A	proven/tasks/design-doc/evidence/REG.sim-full.log
A	proven/tasks/design-doc/evidence/REG.static.log
A	proven/tasks/design-doc/evidence/REG.test-linux.log
A	proven/tasks/design-doc/evidence/REG.test-race.log
A	proven/tasks/design-doc/evidence/REG.vuln.log
A	proven/tasks/design-doc/evidence/SCOPE.log
A	proven/tasks/design-doc/evidence/TESTALL.log
A	proven/tasks/design-doc/goal.md
A	proven/tasks/design-doc/outcome.json
A	proven/tasks/design-doc/review-evidence/code-review-1.md
A	proven/tasks/design-doc/review.md
A	proven/tasks/design-doc/runs.jsonl
A	proven/tasks/design-doc/state.md
~~~~

Outside `proven/`, only `docs/cft-vs-bft.md` and `docs/designdoc_test.go` (both added).
`git status --short --untracked-files=all` at HEAD: empty (0 lines).

## 3. Repair diff: `git diff 734378b 30e1c34 -- docs/`

~~~~diff
diff --git a/docs/cft-vs-bft.md b/docs/cft-vs-bft.md
index efa5b39..c446b71 100644
--- a/docs/cft-vs-bft.md
+++ b/docs/cft-vs-bft.md
@@ -28,12 +28,12 @@ safety does not depend on timing.
 
 BFT. A crashed node stops and does not lie. A Byzantine node can send any
 message, or no message, but it cannot sign with the key of another validator
-(threat model T-01). The fault model is n = 3f+1 fixed validators, with up to f Byzantine. The
-default is n = 4 and f = 1. The network is partially synchronous: before an
-unknown time GST, delays have no bound; after GST, a message between honest
-validators that arrives, arrives within a bound. With not more than f Byzantine
-validators, these safety guarantees hold under any delays, losses, reorders and
-partitions:
+(threat model T-01). The fault model is n = 3f+1 fixed validators, with up to f
+Byzantine. The default is n = 4 and f = 1. The network is partially
+synchronous: before an unknown time GST, delays have no bound; after GST, a
+message between honest validators that arrives, arrives within a bound. With not
+more than f Byzantine validators, these safety guarantees hold under any
+delays, losses, reorders and partitions:
 
 - Agreement: honest validators never commit different blocks at one height.
 - Validity: each committed block obeys the rules of the application.
@@ -58,19 +58,20 @@ CFT. A quorum is a majority. Two majorities share one node or more, and that
 node does not lie. With the vote rule of an election (see "Proposer rotation and
 locks"), two quorums cannot decide different values.
 
-BFT. A quorum is 2f+1 of 3f+1 validators, which is not the same as a majority of
-n. Two quorums of 2f+1 share f+1 or more validators. At most f of them are
-Byzantine, so the two quorums share one or more honest validators. An honest
-validator votes once for one value in a round. A shared validator that can vote
-for two values breaks the majority argument. One failure: take three nodes and
-the majority of two. If the one shared node is Byzantine, it says A to one side
-and B to the other side, and both sides get a majority. With four validators and
-a quorum of three, the two quorums share two validators, and one of them is
-honest.
+BFT. A quorum is 2f+1 of 3f+1 validators. For n = 4, a quorum is 3, and this is
+also a majority. For n = 7 (f = 2), a majority is 4 and a quorum is 5. Two
+quorums of 2f+1 share f+1 or more validators. At most f of them are Byzantine,
+so the two quorums share one or more honest validators. An honest validator
+votes once in each step of a round. A shared validator that is Byzantine can
+vote for two values, and this breaks the majority argument. One failure: take
+three nodes and the majority of two. If the one shared node is Byzantine, it
+says A to one side and B to the other side, and both sides get a majority. With
+four validators and a quorum of three, the two quorums share two validators, and
+one or more of them is honest.
 
 In this implementation, `types.ValidatorSet.Quorum` in `internal/types` gives
-2f+1. The core in `internal/consensus` counts each validator once for each value
-in a round (contract C1, invariant 4).
+2f+1. The core in `internal/consensus` counts a validator not more than once in
+each count: for each round, kind and value (contract C1, invariant 4 (e)).
 
 ## Signed messages
 
@@ -79,8 +80,9 @@ signature on each message. A follower checks the term and the log position of
 the leader, but it trusts the content of its messages.
 
 BFT. A message can come from a liar, so each proposal, prevote and precommit is
-signed with ed25519, and the signature covers the height, round, kind, value and
-validator index, with a domain string and the chain ID. The node discards a
+signed with ed25519. The signature covers the height, round, kind, value and
+validator index. It also covers a domain string and the chain ID. The signature
+of a proposal also covers its valid round. The node discards a
 message with a bad signature or a sender outside the validator set. It discards
 a message of a past height. It keeps a message of the next height in a bounded
 buffer. A message of a later height is a trigger for block sync. The core keeps
@@ -104,12 +106,17 @@ votes in an election only for a candidate whose log is at least as up to date as
 its own. With the majority rule, each new leader then has each committed entry.
 This vote rule does a job like the lock of BFT.
 
-BFT. A stable leader that lies could stay forever and send different blocks to
-different validators. So the proposer changes by height and round. The timeout of each
-step is base + round × delta, and the default genesis sets delta above zero, so
-the timeouts increase with the round. A slow or silent proposer then costs one
-round. The validators also keep two pairs of values. The lock is
-lockedValue/lockedRound. The valid value is validValue/validRound. One failure
+BFT. A stable leader as in CFT is replaced only when the others stop hearing
+from it. A faulty proposer that keeps sending slowly, or keeps sending invalid
+or conflicting proposals, would then never be replaced, and progress could stop
+forever. So the proposer changes by height and round. Each validator gets
+turns, and an honest proposer comes within n rounds. The timeout of each step
+is base + round × delta, and the default genesis sets delta above zero, so the
+timeouts increase with the round. A slow or silent proposer then costs one
+round. Rotation does not stop a proposer that sends different blocks to
+different validators: the locks and the quorums do this (threat model T-10).
+The validators keep two pairs of values. The lock is lockedValue/lockedRound.
+The valid value is validValue/validRound. One failure
 that the lock prevents: a value v is decided in round r, which means 2f+1
 precommits for v. Then f+1 or more honest validators are locked on v. A later
 round of the same height cannot get 2f+1 prevotes for a different value, so it
@@ -117,8 +124,7 @@ cannot decide it. When no value was decided, a lock can move to the value of a
 higher round that has 2f+1 prevotes. This can be the same value or a different
 value. The proposer of a new round proposes validValue with validRound, so that
 the validators that are locked can accept it (Algorithm 1 line 28). This helps
-liveness. The document does not claim more than the lock lemma that
-`proven/tasks/lock-properties/explanation.md` states and tests.
+liveness.
 
 In this implementation, `consensus.Proposer` in `internal/consensus` selects the
 proposer from the height and the round, and `consensus.Config` in the same
@@ -133,7 +139,7 @@ stored on a majority. The followers learn the commit position from the leader an
 trust it. The nodes replicate a log of commands for a deterministic state
 machine.
 
-BFT. A follower cannot trust a claim "this block is committed". A block carries
+BFT. A node cannot trust a claim "this block is committed". A block carries
 the commit certificate of the previous block: 2f+1 or more signed precommits of
 different validators for that block, in the same height and round. A lagging
 node gets missed blocks by block sync. It accepts a block only after it checks
@@ -178,12 +184,13 @@ is in `cmd/consensusctl`. Evidence is not kept after a restart.
 CFT. A node stores its term, its vote and its log durably before it answers, so
 that it does not vote twice after a restart.
 
-BFT. The same rule is stronger here, because a second, different vote of a
-restarted honest validator is signed. It is then a provable equivocation, and
-the Evidence names that honest validator. The safety argument counts that
-validator against the limit f. So the validator writes its intent to a write-ahead
-log (WAL) durably before it signs. The order is fixed: a sign guard checks the
-intent, the WAL writes it and returns only after the file and the directory are
+BFT. The rule is the same, but a violation is more serious. A second, different
+vote of a restarted honest validator is signed, so it is a provable
+equivocation, and the Evidence names that honest validator. The safety argument
+counts that validator against the limit f. So the validator writes its intent to
+a write-ahead log (WAL) durably before it signs. The order is fixed: a sign
+guard checks the intent, the WAL writes it and returns only after the file and
+the directory are
 synced, then the node signs, then it sends the message. A write error stops the
 node. After a restart, the node loads the intents of the open height and signs
 the same bytes again, so the new signature is identical. One failure that this
@@ -235,7 +242,11 @@ CFT. A cluster of 2c+1 nodes tolerates c stopped nodes. The protocol does not
 need a signature on each message. It also needs a timing bound for liveness.
 
 BFT. The same number of faults needs more validators: with f = c, a CFT cluster
-needs 2f+1 nodes, and this implementation needs 3f+1. Each validator does
+needs 2f+1 nodes, and this implementation needs 3f+1. The extra f validators
+prevent this failure: with majorities of a CFT cluster and one Byzantine node in
+the overlap of two majorities, the two majorities can decide different values
+(see "Quorums"). With 3f+1 validators, the overlap of two quorums is f+1 or
+more, so one or more of the validators in it is honest. Each validator does
 signature work on each vote and checks the signatures of the votes that it
 receives. Votes go to each validator by direct broadcast, with retransmission of
 the own messages and the known votes of the current height. There is no gossip
diff --git a/docs/designdoc_test.go b/docs/designdoc_test.go
index 261fd3f..12aef2d 100644
--- a/docs/designdoc_test.go
+++ b/docs/designdoc_test.go
@@ -51,8 +51,22 @@ type ddDoc struct {
 	headings []string    // the text of each heading of any level outside fenced blocks
 }
 
+// ddFenceRe is a fence line: 0 to 3 leading spaces, then three or more backticks
+// or tildes (CommonMark). A line with 4 or more leading spaces is not a fence.
+var ddFenceRe = regexp.MustCompile("^ {0,3}(`{3,}|~{3,})(.*)$")
+
+// ddFenceOf returns the fence run of a line and the text after it. A fence of
+// backticks has no backtick in the text after it.
+func ddFenceOf(s string) (run, rest string, ok bool) {
+	m := ddFenceRe.FindStringSubmatch(s)
+	if m == nil || (m[1][0] == '`' && strings.Contains(m[2], "`")) {
+		return "", "", false
+	}
+	return m[1], m[2], true
+}
+
 // loadDesignDoc reads the document and cuts it into lines and sections. The
-// fence rules are those of rdFenceOf (the README check).
+// fence rule is ddFenceOf.
 func loadDesignDoc(t *testing.T) *ddDoc {
 	t.Helper()
 	data, err := os.ReadFile(filepath.Join(repoRoot, filepath.FromSlash("docs/cft-vs-bft.md")))
@@ -64,7 +78,7 @@ func loadDesignDoc(t *testing.T) *ddDoc {
 	cur := -1
 	for i, s := range strings.Split(d.text, "\n") {
 		l := rdLine{no: i + 1, text: strings.TrimRight(s, "\r")}
-		run, rest, isFence := rdFenceOf(l.text)
+		run, rest, isFence := ddFenceOf(l.text)
 		switch {
 		case open == "" && isFence:
 			open, l.fence = run, true
@@ -137,11 +151,6 @@ func ddHas(flat string, n ddNeed) bool {
 	return strings.Contains(strings.ToLower(flat), strings.ToLower(n.s))
 }
 
-// ddBannedWord finds a whole word (a letter before or after it makes no match).
-func ddBannedWord(flat, word string) bool {
-	return regexp.MustCompile(`(?i)(?:^|[^\p{L}])` + regexp.QuoteMeta(word) + `(?:[^\p{L}]|$)`).MatchString(flat)
-}
-
 func ddPlainNeeds(words ...string) []ddNeed {
 	var out []ddNeed
 	for _, w := range words {
@@ -314,7 +323,7 @@ func TestDesignDoc_Structure(t *testing.T) {
 		if !ok {
 			continue
 		}
-		if strings.TrimSpace(ddFlat(s.flat())) == "" {
+		if strings.TrimSpace(s.flat()) == "" {
 			t.Errorf("design doc section %q: the body is empty", name)
 		}
 	}
@@ -409,12 +418,13 @@ var (
 func TestDesignDoc_PublicText(t *testing.T) {
 	d := loadDesignDoc(t)
 	flat := ddFlat(d.text)
+	low := strings.ToLower(flat) // the banned words are lower case; ddWord is case-sensitive
 	for _, w := range []string{"teaching", "training", "educational"} {
-		if ddBannedWord(flat, w) {
+		if ddHas(low, ddNeed{w, ddWord}) {
 			t.Errorf("design doc: the word %q, which a public document of this project must not have", w)
 		}
 	}
-	if ddBannedWord(flat, "study project") {
+	if ddHas(low, ddNeed{"study project", ddWord}) {
 		t.Error(`design doc: the words "study project", which a public document of this project must not have`)
 	}
 	for _, l := range d.lines {
~~~~

## 4. Evidence table (`proven/tasks/design-doc/evidence.json`)

Record header: base b87e5fc5a59a98b251ca7de4772706872d872e2e; contract revision 5, approval "mandate r11"; candidate commit 30e1c3423107b4d88d7826d19bc13558357ba695, tree a6e2af258cfe310f3ec28a59deb003a42ad92b1e; review verdict CHANGES_REQUIRED on commit 734378b6a13c90f3cc7cd9d7e114b98135cefb33, round 1, open blocker 0, major 1. Log path prefix: `proven/tasks/design-doc/evidence/`.

| ID | Kind | Step | Command | Exit | Code identity commit | Log |
|---|---|---|---|---|---|---|
| BASE | baseline | - | `go test -race ./...` | 0 | b87e5fc5a59a98b251ca7de4772706872d872e2e | BASE.log |
| DOCS | check | - | `go test -race -count=1 ./docs/...` | 0 | 30e1c3423107b4d88d7826d19bc13558357ba695 | DOCS.log |
| TESTALL | check | - | `go test ./...` | 0 | 30e1c34 (full ID as above) | TESTALL.log |
| LINKS | check | - | `git ls-files --error-unmatch README.md docs/spec-map.md proven/architecture/adr/ADR-0005-wal-sign-order.md` | 0 | 30e1c34 | LINKS.log |
| SCOPE | check | - | `git diff --name-only b87e5fc 30e1c3423107b4d88d7826d19bc13558357ba695` | 0 | 30e1c34 | SCOPE.log |
| REG.static | full-regression | static | `make check` | 0 | 30e1c34 | REG.static.log |
| REG.vuln | full-regression | vuln | `make vuln` | 0 | 30e1c34 | REG.vuln.log |
| REG.secrets | full-regression | secrets | `make secrets` | 0 | 30e1c34 | REG.secrets.log |
| REG.test-race | full-regression | test-race | `go test -race ./...` | 0 | 30e1c34 | REG.test-race.log |
| REG.test-linux | full-regression | test-linux | `make test-linux` | 0 | 30e1c34 | REG.test-linux.log |
| REG.sim-full | full-regression | sim-full | `make sim-full` | 0 | 30e1c34 | REG.sim-full.log |
| REG.fuzz | full-regression | fuzz | `make fuzz FUZZTIME=30s` | 0 | 30e1c34 | REG.fuzz.log |
| REG.demo-smoke | full-regression | demo-smoke | `make demo-smoke` | 0 | 30e1c34 | REG.demo-smoke.log |
| REG.compose-smoke | full-regression | compose-smoke | `make compose-smoke` | 0 | 30e1c34 | REG.compose-smoke.log |

Durations (ms): BASE 265682; DOCS 1746; TESTALL 1668; LINKS 17; SCOPE 28; static 2563; vuln 1909; secrets 24373; test-race 3425; test-linux 471139; sim-full 23388; fuzz 589316; demo-smoke 154963; compose-smoke 77421. The log SHA-256 values are in `evidence.json`.

Round 2 mutant tally (`proven/tasks/design-doc/evidence-notes/mutants.md`, section "Round 2", candidate 30e1c34, document blob c446b71):
- 46 of 46 mutants detected (D1..D46); control C1 passes (`ok`).
- D46 is new in round 2 (four-space-indented fence lines before "## References"; TestDesignDoc_Structure fails).
- Changes from round 1: D11, D2, D12 and D26 were changed (see the file).
- Files in `evidence-notes/mutants-r2/`: 47 (D1..D46 and C1). `git ls-files` lists 48 paths in `evidence-notes/` (47 plus `mutants.md`).
- The 47 raw output files are not in the diff b87e5fc..30e1c34; they are tracked at HEAD (committed after the candidate).

## 5. Pre-review check

`proven-check task design-doc --gate review`: `proven-check task design-doc --gate review: PASS (0 fail, 0 warn)`, exit 0.

| Item | Required commit | Recorded commit | Exit | Result |
|---|---|---|---|---|
| BASE | b87e5fc | b87e5fc5a59a98b251ca7de4772706872d872e2e | 0 | present |
| DOCS | 30e1c34 | 30e1c34 | 0 | present |
| TESTALL | 30e1c34 | 30e1c34 | 0 | present |
| LINKS | 30e1c34 | 30e1c34 | 0 | present |
| SCOPE | 30e1c34 | 30e1c34 | 0 | present |
| REG steps (9: static, vuln, secrets, test-race, test-linux, sim-full, fuzz, demo-smoke, compose-smoke) | 30e1c34 | 30e1c34 for all nine | 0 | present |

Missing items: none. Items on another commit: none, except BASE, which is on the base b87e5fc by design.
Not run by the clerk: the profile table "Regression steps" and its commands were not compared with the nine step commands.
Note: `evidence.json` still shows the round 1 review record (CHANGES_REQUIRED on 734378b). No round 2 verdict is recorded.
