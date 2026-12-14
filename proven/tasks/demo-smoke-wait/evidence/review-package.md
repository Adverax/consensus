# Review evidence package: demo-smoke-wait

Not normative. Prepared by the clerk for the independent review. No verdict. No approval.

## 1. Candidate identity

| Item | Value |
|---|---|
| Base | `8d6cbebb5ce98c17097927a0b18badfebbb6987c` (`git rev-parse 8d6cbeb`) |
| Candidate (code) | `883df331f8820436fd03394795f6375011cb1027` (`git rev-parse 883df33`) |
| Candidate tree (evidence.json) | `6d7466aba2473be3ab8f4125659e1b6e8a6c0ac5` |
| HEAD | `519d388cc19991f94888459e01acf0092e4910c6` |
| Branch | `factory/demo-smoke-wait` |
| Contract | `proven/tasks/demo-smoke-wait/goal.md` revision 2, approval "mandate r11" |

`git diff --stat 883df33 HEAD -- . ':!proven'`: empty (no output). Commits after the candidate (`git log --oneline 8d6cbeb..HEAD`):

- 519d388 demo-smoke-wait: state with candidate 883df33 and evidence; review gate PASS
- 919ea15 demo-smoke-wait: acceptance and regression records on 883df33
- 2d67f9f demo-smoke-wait: baseline records on 8d6cbeb
- 883df33 demo-smoke-wait: TestDemoSmoke waits up to 30 s for the byzantine_start line of validator 3
- 7c193cf demo-smoke-wait: delivery start (base 8d6cbeb, contract r2, in-progress)
- 0ed2a56 proven: demo-smoke-wait contract r2 ready (mandate r11, issue rule; contract review round 1 PASS)

## 2. Changed paths

`git diff --name-only 8d6cbeb 883df33` (all paths):

```
e2e/demo_test.go
proven/architecture/overview.md
proven/domain.md
proven/owner-queue.md
proven/plan.md
proven/project.md
proven/questions.md
proven/ratification.md
proven/requirements.md
proven/risks.md
proven/tasks/demo-smoke-wait/evidence.json
proven/tasks/demo-smoke-wait/goal.md
proven/tasks/demo-smoke-wait/outcome.json
proven/tasks/demo-smoke-wait/review.md
proven/tasks/demo-smoke-wait/state.md
```

Outside `proven/`: one path, `e2e/demo_test.go`.

`git status --short` (HEAD 519d388):

```
 M proven/factory/denials.md
?? proven/factory/sessions/d183c019-cb2b-4103-88a2-777b64ea7081.json
```

Both paths are driver files in `proven/factory/`. No untracked file outside `proven/`.

## 3. Code diff

`git diff 8d6cbeb 883df33 -- . ':!proven'` (complete):

```diff
diff --git a/e2e/demo_test.go b/e2e/demo_test.go
index aa5140c..251e586 100644
--- a/e2e/demo_test.go
+++ b/e2e/demo_test.go
@@ -222,9 +222,13 @@ func TestDemoSmoke(t *testing.T) {
 			t.Errorf("AC-02 (e) node %d: state_hash %s, want the empty-state hash %s", i, st.StateHash, emptyStateHash())
 		}
 	}
-	if !hasEvent(c.procs[nodes-1].log, "byzantine_start", "behavior", "double-vote") {
-		t.Errorf("validator 3 log has no byzantine_start line with behavior double-vote\n%s", logTail(c.procs[nodes-1].log))
-	}
+	// Validator 3 can start after the 3 honest nodes decided height 1 (RISK-46): wait for its start line.
+	waitFor(t, 30*time.Second, "the byzantine_start line of validator 3", func() string {
+		if hasEvent(c.procs[nodes-1].log, "byzantine_start", "behavior", "double-vote") {
+			return ""
+		}
+		return "validator 3 log has no byzantine_start line with behavior double-vote\n" + logTail(c.procs[nodes-1].log)
+	})
 
 	// AC-02 (a): detection of validator 3.
 	// The window of 60 s starts at t0 (all honest heights >= 1), not here.
```

## 4. Interface contracts, architecture changes, domain changes

- Interface contracts: none. goal.md section "Interface contracts": "N/A. No boundary changes. The task reads the current `byznode` log line (demo goal r3 §Interface contracts, A-02) and changes no format, flag, API or command."
- Architecture changes: `none`. goal.md: "none — the task changes one check in one end-to-end test file. No component, data store, dependency, boundary or ADR changes (ADR-0001..ADR-0008 stay; the e2e tests stay under the build tag `e2e`)."
- Domain changes: `none`. goal.md: "none — the task changes a test, not a business rule or a lifecycle. The rule that the Byzantine validator logs its start line (demo/A-02, RAT-171) does not change."
- Security (goal.md): "N/A. The change is in a `_test.go` file under the build tag `e2e`; it is not in a product binary (T-27 stays)."

## 5. Verification evidence

Source: `proven/tasks/demo-smoke-wait/evidence.json`. Log paths are relative to the repository root. Each log is in `proven/tasks/demo-smoke-wait/evidence/`. The "commit" column is the commit that the record names. Commits 2d67f9f and later change only `proven/` (`git diff --name-only 883df33 2d67f9f` lists only files of `proven/tasks/demo-smoke-wait/`).

| id | kind | step | command | commit | exit | duration_ms | log |
|---|---|---|---|---|---|---|---|
| BASE-check | baseline | | `make check` | 8d6cbeb | 0 | 2828 | evidence/BASE-check.log |
| BASE-demosmoke | baseline | | `go test -tags e2e -count=1 -v -run '^TestDemoSmoke$' ./e2e` | 8d6cbeb | 0 | 83117 | evidence/BASE-demosmoke.log |
| AC01 | check | | `go run .../bin/dsw/expect/main.go -dir .../bin/dsw/ac01 -code 0 -req 'start node 3 after 18s' -req '--- PASS: TestDemoSmoke' -- go test -tags e2e -count=1 -v -run '^TestDemoSmoke$' ./e2e` | 2d67f9f | 0 | 129439 | evidence/AC01.log |
| AC02 | check | | `go run .../bin/dsw/expect/main.go -dir .../bin/dsw/base -code 1 -req 'validator 3 log has no byzantine_start line with behavior double-vote' -req 'start node 3 after 18s' -- go test -tags e2e -count=1 -v -run '^TestDemoSmoke$' ./e2e` | 2d67f9f | 0 | 131135 | evidence/AC02.log |
| AC03 | check | | `go run .../bin/dsw/expect/main.go -dir .../bin/dsw/ac03 -code 1 -json -minsec 30 -req 'timeout (30s)' -req 'validator 3' -req byzantine_start -req double-vote -req '"event":"decided","node":3' -forbid 'equivocation_detected line for validator 3' -- go test -tags e2e -count=1 -json -run '^TestDemoSmoke$' ./e2e` | 2d67f9f | 0 | 38811 | evidence/AC03.log |
| AC04 | check | | `go run .../bin/dsw/expect/main.go -dir .../bin/dsw/ac04 -code 1 -req 'timeout (30s)' -req 'validator 3 log has no byzantine_start line' -- go test -tags e2e -count=1 -v -run '^TestDemoSmoke$' ./e2e` | 2d67f9f | 0 | 52411 | evidence/AC04.log |
| AC05 | check | | `git diff --name-only 8d6cbeb 883df33 -- . ':!proven'` | 2d67f9f | 0 | 19 | evidence/AC05.log |
| AC06 | check | | `git diff 8d6cbeb 883df33 -- e2e/demo_test.go` | 2d67f9f | 0 | 19 | evidence/AC06.log |
| AC07 | check | | `go test -tags e2e -count=3 -v -run '^TestDemoSmoke$' ./e2e` | 2d67f9f | 0 | 257617 | evidence/AC07.log |
| REG.static | full-regression | static | `make check` | 2d67f9f | 0 | 2134 | evidence/REG.static.log |
| REG.vuln | full-regression | vuln | `make vuln` | 2d67f9f | 0 | 1968 | evidence/REG.vuln.log |
| REG.secrets | full-regression | secrets | `make secrets` | 2d67f9f | 0 | 5851 | evidence/REG.secrets.log |
| REG.test-race | full-regression | test-race | `go test -race ./...` | 2d67f9f | 0 | 2961 | evidence/REG.test-race.log |
| REG.test-linux | full-regression | test-linux | `make test-linux` | 2d67f9f | 0 | 329165 | evidence/REG.test-linux.log |
| REG.sim-full | full-regression | sim-full | `make sim-full` | 2d67f9f | 0 | 22679 | evidence/REG.sim-full.log |
| REG.fuzz | full-regression | fuzz | `make fuzz FUZZTIME=30s` | 2d67f9f | 0 | 589689 | evidence/REG.fuzz.log |
| REG.demo-smoke | full-regression | demo-smoke | `make demo-smoke` | 2d67f9f | 0 | 158776 | evidence/REG.demo-smoke.log |
| REG.compose-smoke | full-regression | compose-smoke | `make compose-smoke` | 2d67f9f | 0 | 106823 | evidence/REG.compose-smoke.log |

`.../bin/dsw/` stands for `/Users/romanmiakotin/factory/consensus/bin/dsw/` (scratch worktrees, git-ignored, not committed).

Other artifacts (all in `proven/tasks/demo-smoke-wait/evidence/`):

- `ac01-scratch.diff`, `ac02-scratch.diff`, `ac03-scratch.diff`, `ac04-scratch.diff`: scratch diffs of AC-01..AC-04.
- `expect-main.go.txt`: the source of the expect helper that the AC-01..AC-04 commands run.
- `time-guard.md`: the time guard record (demo C-08).

Evidence record fields: base `8d6cbebb5ce98c17097927a0b18badfebbb6987c`; contract revision 2; approval "mandate r11"; candidate commit `883df331f8820436fd03394795f6375011cb1027`, tree `6d7466aba2473be3ab8f4125659e1b6e8a6c0ac5`.

Observation for the reviewer: the log_sha256 of BASE-check and REG.static is the same (`37665a48...`). The two logs have the same content.

## 6. Step 1: review gate

Command: `/Users/romanmiakotin/go/src/github.com/adverax/proven/checks/bin/proven-check task demo-smoke-wait --gate review`

Output, exit 0:

```
proven-check task demo-smoke-wait --gate review: PASS (0 fail, 0 warn)
```

## 7. Step 2: pre-review check

| AC | Recorded item | On candidate | Exit | Result |
|---|---|---|---|---|
| AC-01 | AC01 | yes (2d67f9f, only `proven/` after 883df33) | 0 | recorded |
| AC-02 | AC02 | yes | 0 | recorded (the expected exit 1 of the command is checked inside the expect helper with `-code 1`; the recorded exit 0 is that of the helper) |
| AC-03 | AC03 | yes | 0 | recorded (helper with `-code 1 -json -minsec 30`) |
| AC-04 | AC04 | yes | 0 | recorded (the mutant run; the code read is for the reviewer) |
| AC-05 | AC05 | yes | 0 | recorded |
| AC-06 | AC06 (the recorded diff of `e2e/demo_test.go`) | yes | 0 | recorded; the code review is for the reviewer |
| AC-07 | AC07 | yes | 0 | recorded (`-count=3`) |
| AC-08 | REG.static, REG.vuln, REG.secrets, REG.test-race, REG.test-linux, REG.sim-full, REG.fuzz, REG.demo-smoke, REG.compose-smoke | yes | 0 for all nine | recorded |

AC-08 against `proven/project.md` lines 276-289 ("Regression steps"): nine steps, in the table order, each with the table command word for word and the step name that the table gives: static `make check`; vuln `make vuln`; secrets `make secrets`; test-race `go test -race ./...`; test-linux `make test-linux`; sim-full `make sim-full`; fuzz `make fuzz FUZZTIME=30s`; demo-smoke `make demo-smoke`; compose-smoke `make compose-smoke`. Each is of kind `full-regression` with exit 0. No step is missing.

Baseline items: BASE-check and BASE-demosmoke, kind `baseline`, commit 8d6cbeb (the base), exit 0.

Missing items: none.

Facts that the reviewer can examine (not missing items):

- The AC and regression items name commit 2d67f9f or the baseline commit 8d6cbeb. The candidate commit is 883df33. 2d67f9f changes only `proven/` (outside the candidate identity). The gate step 1 passes.
- The AC-02 record has exit 0 because the helper runs the scratch base with `-code 1` and checks the failure line. The raw `go test` exit code is in the log.
- Candidate identity at the time of this package: `git diff --stat 883df33 HEAD -- . ':!proven'` is empty.
- No long check is `running`: all checks of the evidence record have ended.
- AC-04 and AC-06 include a code read that the review does, per goal.md.
- I did not read the log contents and did not run any check again.
