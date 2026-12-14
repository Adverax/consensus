# Review evidence package: spec-map-tla-fix

Bookkeeping only. Written by the clerk. No verdict.

## 1. Identity

- Candidate (`git rev-parse HEAD HEAD^{tree}`): HEAD `ff88bb0d44c0b608300e206475dd762a1615d359`, tree `d6beb4f7a3b2770a5db7cf16c68dfd11992f58ad`. HEAD includes records in `proven/`.
- Candidate recorded in `evidence.json` (committed): commit `2e52cac5ad06e120d40e2a3d9b8a3f40c17d38c8`, tree `d5a4ff7b8bd90c6a49eb602859295688501f5001`.
- Code commit: `43e8567026963078dc7742f35a70d5dbc77284be`.
- Base: `5ce153d4fad94bbbb429a637e8dd3c26dcfaa6df`.
- Contract base: `2f0021e9a1fce0afe0736fb8b678b6d1fe0d7a12` (same code as the base, as the coordinator states).
- Contract: `proven/tasks/spec-map-tla-fix/goal.md` r3, approval `mandate r11` (from `evidence.json`).

Changed paths, `git diff --name-only 2f0021e HEAD -- . ':!proven'`:

```
docs/spec-map.md
docs/specmap_test.go
```

## 2. Accepted interface contract

`proven/tasks/spec-map-tla-fix/goal.md` r3, section "Interface contracts" (line 56): `docs/spec-map.md` section "TLA+ specification", name-map table. The columns stay `TLA+ name`, `Kind`, `Go identifier`, `Algorithm 1 lines`. The kind set becomes `variable`, `action`, `operator` (A-02). Consumers: readers (S-07) and `docs/specmap_test.go`. No change of C1..C11, of the CLI, of the HTTP API or of the logs.

## 3. Check record

`proven/releases/v1.0.0/evidence/oq77-tla-check.md` (exists).

## 4. Full diff, `git diff 2f0021e HEAD -- docs/`

```diff
diff --git a/docs/spec-map.md b/docs/spec-map.md
index f8f6f5e..d9d5627 100644
--- a/docs/spec-map.md
+++ b/docs/spec-map.md
@@ -150,9 +150,11 @@ https://github.com/cometbft/cometbft/blob/v0.38.0/spec/light-client/accountabili
 
 - Maintainer: CometBFT (repository github.com/cometbft/cometbft). The specification comes from Informal Systems, the authors of the Tendermint specifications; the author names are those that the file gives.
 - This project has no own TLA+ model and runs no model check. An own TLA+ model is a change scenario of the project.
-- The link and the names below were written without network access. Nothing here is verified against the file. The owner checks them at the release gate: the link opens, each name exists in the file, each variable and each action of the file has a row, and the line numbers of this map agree with arXiv:1807.04938v3.
-- The map covers the variables and the actions of the file. It does not cover the constants, the operators of the fault model and the invariants.
-- The file merges some handlers of Algorithm 1 into one action; the lines column shows the lines that each action covers. The line lists of the composite actions (`MessageProcessing`, `Next`) are approximate: `MessageProcessing` also includes InsertProposal and the timeout and round actions. The owner checks the "Algorithm 1 lines" column, with the names, at the release gate.
+- Check record: on 2026-12-14 the project checked the link, the names, the completeness of the name map and its line column against the file at tag v0.38.0, and the line numbers 1-67 of this map against Algorithm 1 of arXiv:1807.04938v3. The rows below agree with that check.
+- The map covers the variables and the actions of the file, and one operator, StartRound. It does not cover the constants, the other operators (the fault model) and the invariants.
+- StartRound is an operator that the actions use (it sets the round and the step). It is not an action of Next.
+- The file merges some handlers of Algorithm 1 into one action; the lines column shows the lines that each action covers. The file models the timeouts as non-deterministic, so the action OnTimeoutPropose covers the schedule of timeoutPropose (lines 20-21) and the handler (lines 57-60).
+- The file comment of UponProposalInPrevoteOrCommitAndPrevote gives lines 36-46, but the action does lines 36-43. Lines 44-46 are the action OnQuorumOfNilPrevotes. The row keeps 36-43.
 
 | TLA+ name | Kind | Go identifier | Algorithm 1 lines |
 |---|---|---|---|
@@ -166,10 +168,12 @@ https://github.com/cometbft/cometbft/blob/v0.38.0/spec/light-client/accountabili
 | msgsPropose | variable | `internal/consensus/consensus.go:Machine.proposals` | 19, 22, 28, 36, 49, 55 |
 | msgsPrevote | variable | `internal/consensus/consensus.go:Machine.votes` | 24, 26, 28, 30, 32, 34, 36, 44, 55, 59 |
 | msgsPrecommit | variable | `internal/consensus/consensus.go:Machine.votes` | 40, 45, 47, 49, 55, 63 |
-| evidence | variable | no counterpart: in the TLA+ file this is the set of messages that correct processes used for their transitions (for accountability); the core keeps no such set, and the detector of conflicting messages is in the package internal/evidence and runs in the node before the core (C2). | none |
+| evidencePropose | variable | no counterpart: the core keeps no such set, and the detector of conflicting messages is in the package internal/evidence and runs in the node before the core (C2). | none |
+| evidencePrevote | variable | no counterpart: the core keeps no such set, and the detector of conflicting messages is in the package internal/evidence and runs in the node before the core (C2). | none |
+| evidencePrecommit | variable | no counterpart: the core keeps no such set, and the detector of conflicting messages is in the package internal/evidence and runs in the node before the core (C2). | none |
 | action | variable | no counterpart: a variable of the model that names the last step of the model; the core returns the actions of each Handle call and keeps no such field. | none |
 | Init | action | `internal/consensus/consensus.go:New` | 2-10 |
-| StartRound | action | `internal/consensus/rules.go:Machine.startRound` | 11-21 |
+| StartRound | operator | `internal/consensus/rules.go:Machine.startRound` | 11-13 |
 | InsertProposal | action | `internal/consensus/rules.go:Machine.startRound` | 14-19 |
 | UponProposalInPropose | action | `internal/consensus/rules.go:Machine.prevoteRule` | 22-27 |
 | UponProposalInProposeAndPrevote | action | `internal/consensus/rules.go:Machine.prevoteRule` | 28-33 |
@@ -179,6 +183,5 @@ https://github.com/cometbft/cometbft/blob/v0.38.0/spec/light-client/accountabili
 | UponQuorumOfPrecommitsAny | action | `internal/consensus/rules.go:Machine.precommitTimeoutRule`, `internal/consensus/rules.go:Machine.onTimeoutPrecommit` | 47-48, 65-67 |
 | UponProposalInPrecommitNoDecision | action | `internal/consensus/rules.go:Machine.decideRule` | 49-54 |
 | OnRoundCatchup | action | `internal/consensus/rules.go:Machine.skipRule` | 55-56 |
-| OnTimeoutPropose | action | `internal/consensus/rules.go:Machine.onTimeoutPropose` | 57-60 |
-| MessageProcessing | action | `internal/consensus/consensus.go:Machine.Handle` | 14-19, 22-67 |
+| OnTimeoutPropose | action | `internal/consensus/rules.go:Machine.startRound`, `internal/consensus/rules.go:Machine.onTimeoutPropose` | 20-21, 57-60 |
 | Next | action | `internal/consensus/consensus.go:Machine.Handle` | 10-67 |
diff --git a/docs/specmap_test.go b/docs/specmap_test.go
index fc236b2..d6210d3 100644
--- a/docs/specmap_test.go
+++ b/docs/specmap_test.go
@@ -629,6 +629,7 @@ func TestSpecMap_TLA(t *testing.T) {
 		t.Error("the TLA+ name map has no rows")
 	}
 	seen := map[string]bool{}
+	byName := map[string][]string{}
 	for _, r := range tab.rows {
 		if len(r.cells) != 4 {
 			t.Errorf("map line %d: the row of the name map has %d cells, want 4", r.no, len(r.cells))
@@ -640,8 +641,15 @@ func TestSpecMap_TLA(t *testing.T) {
 			t.Errorf("%s: the name is empty or appears two times", label)
 		}
 		seen[name] = true
-		if r.cells[1] != "variable" && r.cells[1] != "action" {
-			t.Errorf("%s: kind %q (want variable or action)", label, r.cells[1])
+		byName[name] = r.cells
+		switch r.cells[1] {
+		case "variable", "action":
+		case "operator":
+			if name != "StartRound" {
+				t.Errorf("%s: kind operator is only for StartRound", label)
+			}
+		default:
+			t.Errorf("%s: kind %q (want variable, action or operator)", label, r.cells[1])
 		}
 		cell := r.cells[2]
 		if len(spansOf(cell)) > 0 {
@@ -660,6 +668,42 @@ func TestSpecMap_TLA(t *testing.T) {
 			t.Errorf("%s: Algorithm 1 lines: %v", label, err)
 		}
 	}
+
+	// Corrections of the check of 2026-12-14 (F1 to F4). A later edit must not
+	// bring the errors back.
+	for _, name := range []string{"evidence", "MessageProcessing"} {
+		if _, ok := byName[name]; ok {
+			t.Errorf("TLA+ name map row %q: the TLA+ file has no such name, remove the row", name)
+		}
+	}
+	for _, name := range []string{"evidencePropose", "evidencePrevote", "evidencePrecommit"} {
+		c, ok := byName[name]
+		switch {
+		case !ok:
+			t.Errorf("TLA+ name map row %q is missing", name)
+		case c[1] != "variable" || !strings.HasPrefix(c[2], "no counterpart") || c[3] != "none":
+			t.Errorf("TLA+ name map row %q: want a variable row with \"no counterpart\" and the lines none, have kind %q, lines %q", name, c[1], c[3])
+		}
+	}
+	const (
+		startRound = "`internal/consensus/rules.go:Machine.startRound`"
+		onTimeout  = "`internal/consensus/rules.go:Machine.onTimeoutPropose`"
+	)
+	if c, ok := byName["StartRound"]; !ok {
+		t.Error("TLA+ name map row \"StartRound\" is missing")
+	} else if c[1] != "operator" || c[3] != "11-13" || c[2] != startRound {
+		t.Errorf("TLA+ name map row \"StartRound\": want kind operator, lines 11-13 and the one reference %s; have kind %q, lines %q, cell %q", startRound, c[1], c[3], c[2])
+	}
+	if c, ok := byName["OnTimeoutPropose"]; !ok {
+		t.Error("TLA+ name map row \"OnTimeoutPropose\" is missing")
+	} else if c[3] != "20-21, 57-60" || !strings.Contains(c[2], startRound) || !strings.Contains(c[2], onTimeout) {
+		t.Errorf("TLA+ name map row \"OnTimeoutPropose\": want lines 20-21, 57-60 and the references %s and %s; have lines %q, cell %q", startRound, onTimeout, c[3], c[2])
+	}
+	for _, s := range []string{"Nothing here is verified", "MessageProcessing", "release gate"} {
+		if strings.Contains(text.String(), s) {
+			t.Errorf("the TLA+ section has the text %q, which the check of 2026-12-14 removed", s)
+		}
+	}
 }
 
 var (
```

## 5. Verification evidence (`proven/tasks/spec-map-tla-fix/evidence.json`)

Recorded candidate commit of `evidence.json`: `2e52cac5ad06e120d40e2a3d9b8a3f40c17d38c8`. The item column "commit" is the commit on which each item ran.

| id | kind | step | exit | commit | log |
|---|---|---|---|---|---|
| BASE | baseline | - | 0 | 5ce153d4fad9 | proven/tasks/spec-map-tla-fix/evidence/BASE.log |
| AC-06 | check | - | 0 | e85e727bf3ff | proven/tasks/spec-map-tla-fix/evidence/AC-06.log |
| AC-06-vet | check | - | 0 | e85e727bf3ff | proven/tasks/spec-map-tla-fix/evidence/AC-06-vet.log |
| AC-06-gofmt | check | - | 0 | e85e727bf3ff | proven/tasks/spec-map-tla-fix/evidence/AC-06-gofmt.log |
| AC-02 | check | - | 1 | e85e727bf3ff | proven/tasks/spec-map-tla-fix/evidence/AC-02.log |
| AC-08a | check | - | 0 | e85e727bf3ff | proven/tasks/spec-map-tla-fix/evidence/AC-08a.log |
| REG.static | full-regression | static | 0 | e85e727bf3ff | proven/tasks/spec-map-tla-fix/evidence/REG.static.log |
| REG.vuln | full-regression | vuln | 0 | e85e727bf3ff | proven/tasks/spec-map-tla-fix/evidence/REG.vuln.log |
| REG.secrets | full-regression | secrets | 0 | e85e727bf3ff | proven/tasks/spec-map-tla-fix/evidence/REG.secrets.log |
| REG.test-race | full-regression | test-race | 0 | e85e727bf3ff | proven/tasks/spec-map-tla-fix/evidence/REG.test-race.log |
| REG.test-linux | full-regression | test-linux | 0 | e85e727bf3ff | proven/tasks/spec-map-tla-fix/evidence/REG.test-linux.log |
| REG.sim-full | full-regression | sim-full | 0 | e85e727bf3ff | proven/tasks/spec-map-tla-fix/evidence/REG.sim-full.log |
| REG.fuzz | full-regression | fuzz | 0 | e85e727bf3ff | proven/tasks/spec-map-tla-fix/evidence/REG.fuzz.log |
| REG.demo-smoke | full-regression | demo-smoke | 0 | e85e727bf3ff | proven/tasks/spec-map-tla-fix/evidence/REG.demo-smoke.log |
| REG.compose-smoke | full-regression | compose-smoke | 0 | e85e727bf3ff | proven/tasks/spec-map-tla-fix/evidence/REG.compose-smoke.log |

Commands as recorded: BASE `go test -race ./...`; AC-06 `go test -race -count=1 ./docs/`; AC-06-vet `go vet ./docs/`; AC-06-gofmt `gofmt -l docs/`; AC-02 `git grep -c MessageProcessing HEAD -- docs/spec-map.md` (exit 1 means no match; the re-record with `git grep -L` was not done by the clerk); AC-08a `git diff --name-only 2f0021e HEAD -- . ':!proven'`; REG.* the commands of the table "Regression steps".

## 6. AC-07 mutant results

Source: `/Users/romanmiakotin/factory/consensus/bin/smtf-mutants.md`. Copy of the table (verbatim):

| Mutant | Message (excerpt) | Detected |
|---|---|---|
| T1 evidencePropose -> evidence | row "evidence": the TLA+ file has no such name; row "evidencePropose" is missing | yes |
| T2 remove evidencePrecommit | row "evidencePrecommit" is missing | yes |
| T3 evidencePrevote kind action | row "evidencePrevote": want a variable row ... have kind "action" | yes |
| T4 add MessageProcessing row | row "MessageProcessing": no such name, remove the row; section has the text "MessageProcessing" | yes |
| T5 StartRound kind action | row "StartRound": want kind operator ... have kind "action" | yes |
| T6 StartRound lines 11-21 | row "StartRound": ... have lines "11-21" | yes |
| T7 OnTimeoutPropose lines 57-60 | row "OnTimeoutPropose": want lines 20-21, 57-60 ... have lines "57-60" | yes |
| T8 add "Nothing here is verified" | section has the text "Nothing here is verified" | yes |
| T9 Init kind operator | row "Init" (map line 175): kind operator is only for StartRound | yes |
| T10 Init kind other | row "Init": kind "other" (want variable, action or operator) | yes |
| T11 onTimeoutPropose -> nosuch | TestSpecMap_References: map line 186 identifier "Machine.nosuch" is not declared; TestSpecMap_TLA row "OnTimeoutPropose" | yes (both) |
| T12 delete StartRound row | row "StartRound" is missing | yes |
| T13 delete OnTimeoutPropose row | row "OnTimeoutPropose" is missing | yes |
| T14 remove startRound from OnTimeoutPropose cell | row "OnTimeoutPropose": want ... references ... | yes |
| T15 second reference in StartRound cell | row "StartRound": want ... the one reference ... | yes |
| T16 add "release gate" sentence | section has the text "release gate" | yes |
| T17 add MessageProcessing in a bullet | section has the text "MessageProcessing" | yes |
| Control | go test ./docs/ ok | pass |

Header line of the source file: "Mutants AC-07 (candidate 43e8567, worktree bin/smtf-mut, never committed)". Its note: "All failures are in TestSpecMap_TLA unless noted. Restored by reverse edit (git checkout is denied by the driver); worktree clean at end; control passes."
