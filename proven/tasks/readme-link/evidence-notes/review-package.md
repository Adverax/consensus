# readme-link: reviewer handoff package (clerk, draft facts only)

This file is an evidence package. It is not a review verdict.

## 1. Identity

- Checkout: `/Users/romanmiakotin/factory/consensus`, branch `factory/readme-link`.
- Base: `d6718e6`.
- Candidate: `d034b0e7f359d5e76987acaf42270e041a1edda6`.
- `git rev-parse HEAD`: `c574ea77df6039e1b48d848df6cc992255c26b55`
- `git rev-parse d034b0e^{tree}`: `cffaf97fd1c1e367a4760878ba1dea665c90666e` (agrees with `candidate.tree` in `evidence.json`).
- `git diff --name-only d034b0e HEAD -- . ':!proven'`: empty. No path outside `proven/` changed after the candidate.
- `git status --short --untracked-files=all -- . ':!proven'`: none.

## 2. Changed paths (outside `proven/`, base to candidate)

Command: `git diff --name-status --no-renames d6718e6 d034b0e -- . ':!proven'`

```
M	README.md
A	docs/readmelink_test.go
```

## 3. Full diff (outside `proven/`, base to candidate)

Command: `git diff d6718e6 d034b0e -- . ':!proven'`

```diff
diff --git a/README.md b/README.md
index d1da024..a3ee79a 100644
--- a/README.md
+++ b/README.md
@@ -106,6 +106,10 @@ cmd/node   cmd/byznode   cmd/consensusctl   cmd/sim      binaries
 and to the tests. The decisions and the contracts are in
 [proven/architecture](proven/architecture).
 
+[CFT vs BFT: what changes when nodes cannot be trusted](docs/cft-vs-bft.md)
+compares this implementation with a crash fault tolerant (CFT) protocol of the
+Raft type. It tells what changes when nodes cannot be trusted.
+
 ## Run a cluster
 
 Both forms start 4 validators. Validators 0, 1 and 2 are honest. Validator 3 is
diff --git a/docs/readmelink_test.go b/docs/readmelink_test.go
new file mode 100644
index 0000000..2ebc38b
--- /dev/null
+++ b/docs/readmelink_test.go
@@ -0,0 +1,92 @@
+package docs
+
+// The check of the link from README.md to the design doc (task readme-link,
+// A-03). It reads README.md and line 1 of docs/cft-vs-bft.md. It uses the Go
+// standard library, no network and no child process.
+
+import (
+	"regexp"
+	"strings"
+	"testing"
+)
+
+const designDocPath = "docs/cft-vs-bft.md"
+
+var rlLinkRe = regexp.MustCompile(`\[([^\]]*)\]\(([^)\s]*)\)`)
+
+// rlMaskLine replaces with spaces each part of a line that cannot hold a design
+// link: inline code spans and HTML comments (inComment carries the state of a
+// comment that spans lines). It keeps the length of the line.
+func rlMaskLine(s string, inComment bool) (string, bool) {
+	b := []byte(s)
+	for i := 0; i < len(b); {
+		switch {
+		case inComment:
+			end := strings.Index(string(b[i:]), "-->")
+			if end < 0 {
+				blank(b[i:])
+				return string(b), true
+			}
+			blank(b[i : i+end+3])
+			i += end + 3
+			inComment = false
+		case strings.HasPrefix(string(b[i:]), "<!--"):
+			inComment = true
+		case b[i] == '`':
+			end := strings.IndexByte(string(b[i+1:]), '`')
+			if end < 0 {
+				i++
+				continue
+			}
+			blank(b[i : i+end+2])
+			i += end + 2
+		default:
+			i++
+		}
+	}
+	return string(b), inComment
+}
+
+func blank(b []byte) {
+	for i := range b {
+		b[i] = ' '
+	}
+}
+
+func TestReadme_DesignDocLink(t *testing.T) {
+	first, _, _ := strings.Cut(rdRead(t, designDocPath), "\n")
+	title, ok := strings.CutPrefix(strings.TrimSpace(first), "# ")
+	title = strings.TrimSpace(title)
+	if !ok || title == "" {
+		t.Fatalf("%s: line 1 is not a title that starts with \"# \"", designDocPath)
+	}
+
+	sec := loadReadme(t).section(t, "Architecture")
+	var texts []string
+	inComment := false
+	for _, l := range sec.lines {
+		if l.fence || l.fenced {
+			continue
+		}
+		var masked string
+		masked, inComment = rlMaskLine(l.text, inComment)
+		for _, m := range rlLinkRe.FindAllStringSubmatchIndex(masked, -1) {
+			if m[0] > 0 && masked[m[0]-1] == '\\' {
+				continue
+			}
+			if masked[m[4]:m[5]] == designDocPath {
+				texts = append(texts, masked[m[2]:m[3]])
+			}
+		}
+	}
+
+	if len(texts) == 0 {
+		t.Fatalf("README section \"Architecture\": no design link, that is an inline link [text](%s) on one line", designDocPath)
+	}
+	for _, text := range texts {
+		if text == title {
+			return
+		}
+	}
+	t.Errorf("README section \"Architecture\": the text of the link to %s is %q, want the title %q (line 1 of the file)", designDocPath, texts, title)
+}
```

## 4. Contracts and approved inputs (blob ids at HEAD c574ea7 unless noted)

| Item | Path | Identity |
|---|---|---|
| Task contract, revision 3 | `proven/tasks/readme-link/goal.md` | blob `1abe4210bbc5389c1d3d4cc4966276e9fe5572b9` (`git rev-parse HEAD:proven/tasks/readme-link/goal.md`) |
| Readme interface contract | `proven/tasks/readme/goal.md` | blob `80558fbddb2faf92f4459181b4e6671c0dff42c1` (`git rev-parse HEAD:proven/tasks/readme/goal.md`) |
| Approved design doc | `docs/cft-vs-bft.md` | blob `e98089c550236e3c3a24421f3934e0176fd923fb` (`git rev-parse d034b0e:docs/cft-vs-bft.md`); agrees with Q-142 and with goal.md C-01 |

`goal.md` header: contract revision 3, approval `mandate r11, issue rule, contract review round 2`. `evidence.json` `contract`: revision 3, approval `mandate r11`.

## 5. Evidence summary

Source: `proven/tasks/readme-link/evidence.json`. `base.commit` = `d6718e621bd1a37abce54381195dcb92707b45b5`. `candidate.commit` = `d034b0e7f359d5e76987acaf42270e041a1edda6`.

| id | kind | step | command | exit | commit (identity field) |
|---|---|---|---|---|---|
| DOCS | check | - | `go test -race -count=1 ./docs/...` | 0 | d034b0e7f359d5e76987acaf42270e041a1edda6 |
| LSTREE | check | - | `git ls-tree d034b0e7f359d5e76987acaf42270e041a1edda6 -- docs/cft-vs-bft.md` | 0 | d034b0e7f359d5e76987acaf42270e041a1edda6 |
| BLOB | check | - | `git rev-parse d034b0e7f359d5e76987acaf42270e041a1edda6:docs/cft-vs-bft.md` | 0 | d034b0e7f359d5e76987acaf42270e041a1edda6 |
| SCOPE | check | - | `git diff --name-status --no-renames d6718e6 d034b0e7f359d5e76987acaf42270e041a1edda6` | 0 | d034b0e7f359d5e76987acaf42270e041a1edda6 |
| RDIFF | check | - | `git diff --unified=0 d6718e6 d034b0e7f359d5e76987acaf42270e041a1edda6 -- README.md` | 0 | d034b0e7f359d5e76987acaf42270e041a1edda6 |
| BASE | baseline | - | `go test -race -timeout 30m ./...` | 0 | d6718e621bd1a37abce54381195dcb92707b45b5 (base) |
| REG.static | full-regression | static | `make check` | 0 | 6563f16fcff437cd0e0001f448c6ef46614cdb57 |
| REG.vuln | full-regression | vuln | `make vuln` | 0 | 6563f16fcff437cd0e0001f448c6ef46614cdb57 |
| REG.secrets | full-regression | secrets | `make secrets` | 0 | 6563f16fcff437cd0e0001f448c6ef46614cdb57 |
| REG.test-race | full-regression | test-race | `go test -race ./...` | 0 | 6563f16fcff437cd0e0001f448c6ef46614cdb57 |
| REG.test-linux | full-regression | test-linux | `make test-linux` | 0 | 6563f16fcff437cd0e0001f448c6ef46614cdb57 |
| REG.sim-full | full-regression | sim-full | `make sim-full` | 0 | 6563f16fcff437cd0e0001f448c6ef46614cdb57 |
| REG.fuzz | full-regression | fuzz | `make fuzz FUZZTIME=30s` | 0 | 6563f16fcff437cd0e0001f448c6ef46614cdb57 |
| REG.demo-smoke | full-regression | demo-smoke | `make demo-smoke` | 0 | 6563f16fcff437cd0e0001f448c6ef46614cdb57 |
| REG.compose-smoke | full-regression | compose-smoke | `make compose-smoke` | 0 | 6563f16fcff437cd0e0001f448c6ef46614cdb57 |

Fact: the nine `full-regression` items record commit `6563f16`, not `d034b0e`. The commits after `d034b0e` change only `proven/` (the empty diff in section 1 shows this for HEAD). The review gate below accepts these items.

Logs: `proven/tasks/readme-link/evidence/<id>.log` (the `log` field of each item; sha256 values are in `evidence.json`).

Mutant notes: `proven/tasks/readme-link/evidence-notes/mutants.md`, 24 lines. Its result line (line 24): `Result: 13 of 13 found; A is among the failed tests for each mutant. No gap.`

Review gate. Command: `/Users/romanmiakotin/go/src/github.com/adverax/proven/checks/bin/proven-check task readme-link --gate review`

```
proven-check task readme-link --gate review: PASS (0 fail, 0 warn)
```

## 6. Pre-review check: AC-01..AC-05 and AC-07 against evidence

AC-06 is the reviewer's own and is not checked here.

| AC | Matching record | Result of the check |
|---|---|---|
| AC-01 | DOCS (`go test -race -count=1 ./docs/...`, exit 0, candidate); mutants.md (L1..L4, L6..L13: A fails with the section/defect message) | Record present. `evidence.json` holds no per-test names; the log `evidence/DOCS.log` holds the output. |
| AC-02 (a) | DOCS (exit 0; `TestReadme_Links` is in `./docs/`) | Record present. |
| AC-02 (b) | LSTREE (exit 0) | Record present. |
| AC-03 (a) | DOCS (exit 0) | Record present. |
| AC-03 (b) | REG.static, REG.vuln, REG.secrets, REG.test-race, REG.test-linux, REG.sim-full, REG.fuzz, REG.demo-smoke, REG.compose-smoke (all exit 0) | Record present for nine steps. Identity commit is `6563f16`, not `d034b0e` (see section 5). The package did not compare these nine step names with the "Regression steps" table of `proven/project.md`. |
| AC-04 | BLOB (exit 0) | Record present. The blob value is `e98089c550236e3c3a24421f3934e0176fd923fb` (section 4, same command). |
| AC-05 (a) | SCOPE (exit 0); section 2 above shows `M README.md` and `A docs/readmelink_test.go` | Record present. |
| AC-05 (b) | RDIFF (exit 0); section 3 above shows 4 added README lines after the spec-map paragraph and before `## Run a cluster`, with no removed README line | Record present. |
| AC-07 | `evidence-notes/mutants.md` (L1..L13, 13 of 13 found) | Present as a delivery note, not as a `proven-check run` record (the contract names "Delivery evidence (`evidence-notes`)"). The mutant commands ran in a temporary worktree; the clerk did not re-run them. |

Missing evidence: none found for AC-01..AC-05 and AC-07. The clerk did not read the `.log` files, so the output values of the `exit 0` records come from `evidence.json` only.
