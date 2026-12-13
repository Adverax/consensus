# Code review 3 evidence (task design-doc)

Draft evidence by the clerk. Facts only. Not a review verdict.

## 1. Candidate identity

| Command | Output |
|---|---|
| `git rev-parse c2dec26` | c2dec262c5dc49f81c8584f999fc61bbfe727715 |
| `git rev-parse c2dec26^{tree}` | d608df060b20b8c9ba5d414df060811e84e1f804 |
| `git rev-parse c2dec26:docs/cft-vs-bft.md` | e98089c550236e3c3a24421f3934e0176fd923fb |
| `git rev-parse c2dec26:docs/designdoc_test.go` | 12aef2d02b606ea81aef8c195721b51242f4dd83 |
| `git diff --name-only c2dec26 HEAD -- . ':!proven'` (HEAD 0c1ea4d) | empty |
| `git status --short --untracked-files=all` | empty |

The tree identity in `evidence.json` (candidate.tree) is d608df060b20b8c9ba5d414df060811e84e1f804. It is the same as the tree above.

## 2. Changed paths outside `proven/`

`git diff --name-only 30e1c34 c2dec26 -- . ':!proven'`:

- docs/cft-vs-bft.md

`git diff --name-only b87e5fc c2dec26 -- . ':!proven'`:

- docs/cft-vs-bft.md
- docs/designdoc_test.go

## 3. Text diff `git diff 30e1c34 c2dec26 -- docs/`

```diff
diff --git a/docs/cft-vs-bft.md b/docs/cft-vs-bft.md
index c446b71..e98089c 100644
--- a/docs/cft-vs-bft.md
+++ b/docs/cft-vs-bft.md
@@ -71,7 +71,7 @@ one or more of them is honest.
 
 In this implementation, `types.ValidatorSet.Quorum` in `internal/types` gives
 2f+1. The core in `internal/consensus` counts a validator not more than once in
-each count: for each round, kind and value (contract C1, invariant 4 (e)).
+each count (contract C1, invariant 4 (e)).
 
 ## Signed messages
 
@@ -107,14 +107,15 @@ its own. With the majority rule, each new leader then has each committed entry.
 This vote rule does a job like the lock of BFT.
 
 BFT. A stable leader as in CFT is replaced only when the others stop hearing
-from it. A faulty proposer that keeps sending slowly, or keeps sending invalid
+from it. A faulty proposer that sends its messages slowly, or keeps sending invalid
 or conflicting proposals, would then never be replaced, and progress could stop
 forever. So the proposer changes by height and round. Each validator gets
 turns, and an honest proposer comes within n rounds. The timeout of each step
 is base + round × delta, and the default genesis sets delta above zero, so the
 timeouts increase with the round. A slow or silent proposer then costs one
 round. Rotation does not stop a proposer that sends different blocks to
-different validators: the locks and the quorums do this (threat model T-10).
+different validators. The locks and the quorums prevent the commit of two
+different blocks (threat model T-10).
 The validators keep two pairs of values. The lock is lockedValue/lockedRound.
 The valid value is validValue/validRound. One failure
 that the lock prevents: a value v is decided in round r, which means 2f+1
@@ -190,9 +191,8 @@ equivocation, and the Evidence names that honest validator. The safety argument
 counts that validator against the limit f. So the validator writes its intent to
 a write-ahead log (WAL) durably before it signs. The order is fixed: a sign
 guard checks the intent, the WAL writes it and returns only after the file and
-the directory are
-synced, then the node signs, then it sends the message. A write error stops the
-node. After a restart, the node loads the intents of the open height and signs
+the directory are synced, then the node signs, then it sends the message. A
+write error stops the node. After a restart, the node loads the intents of the open height and signs
 the same bytes again, so the new signature is identical. One failure that this
 prevents: a validator signs a precommit, loses power, restarts without that
 memory and signs a precommit for another block in the same round.
```

## 4. Evidence table (`proven/tasks/design-doc/evidence.json`)

| ID | Kind | Step | Exit | Code commit |
|---|---|---|---|---|
| BASE | baseline | - | 0 | b87e5fc5a59a98b251ca7de4772706872d872e2e |
| DOCS | check | - | 0 | c2dec262c5dc49f81c8584f999fc61bbfe727715 |
| TESTALL | check | - | 0 | c2dec262c5dc49f81c8584f999fc61bbfe727715 |
| LINKS | check | - | 0 | c2dec262c5dc49f81c8584f999fc61bbfe727715 |
| SCOPE | check | - | 0 | c2dec262c5dc49f81c8584f999fc61bbfe727715 |
| REG.static | full-regression | static | 0 | c2dec262c5dc49f81c8584f999fc61bbfe727715 |
| REG.vuln | full-regression | vuln | 0 | c2dec262c5dc49f81c8584f999fc61bbfe727715 |
| REG.secrets | full-regression | secrets | 0 | c2dec262c5dc49f81c8584f999fc61bbfe727715 |
| REG.test-race | full-regression | test-race | 0 | c2dec262c5dc49f81c8584f999fc61bbfe727715 |
| REG.test-linux | full-regression | test-linux | 0 | c2dec262c5dc49f81c8584f999fc61bbfe727715 |
| REG.sim-full | full-regression | sim-full | 0 | c2dec262c5dc49f81c8584f999fc61bbfe727715 |
| REG.fuzz | full-regression | fuzz | 0 | c2dec262c5dc49f81c8584f999fc61bbfe727715 |
| REG.demo-smoke | full-regression | demo-smoke | 0 | c2dec262c5dc49f81c8584f999fc61bbfe727715 |
| REG.compose-smoke | full-regression | compose-smoke | 0 | c2dec262c5dc49f81c8584f999fc61bbfe727715 |

Confirmation: 14 items. 13 items (all except BASE) are on c2dec262 with exit 0. BASE is on b87e5fc5 with exit 0. No item has an accepted failure.

Other fields of `evidence.json`: base b87e5fc5a59a98b251ca7de4772706872d872e2e; contract revision 5, approval "mandate r11"; review verdict PASS on commit 30e1c3423107b4d88d7826d19bc13558357ba695, round 2, open blocker 0, open major 0 (this review record is for the earlier commit, not for c2dec26).

## 5. Round 3 mutant tally (`proven/tasks/design-doc/evidence-notes/mutants.md`)

Candidate c2dec262c5dc49f81c8584f999fc61bbfe727715; document blob e98089c550236e3c3a24421f3934e0176fd923fb (2573 words by `wc -w`). The check code did not change, so only the mutants whose target text is in a changed passage ran again. Control C1: `ok`. Mutants D6, D7, D9 and D26: 4 of 4 detected, with the same messages as in round 2. D11 was not run (its text did not change). Raw output: `mutants-r3/<ID>.txt`.
