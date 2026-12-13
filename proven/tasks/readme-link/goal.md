# Task: README link to the design doc

Task ID: readme-link
Contract revision: 3
Status: ready
Approval: mandate r11, issue rule, contract review round 2 (PASS on r2, commit f52376b; r3 = r2 plus the round 2 minor remedies and notes only; `review.md`). The owner approved the mandate, not this contract.
Project profile: `proven/project.md` revision 11 at commit 62a410d (r11 with the in-place edits of RAT-201 and RAT-206, both without material change)
Features / scenarios / NFRs / screens: F-16 ("README: fault model, architecture with a diagram, one-command cluster start, how to repeat a Byzantine scenario, limits, out-of-scope list"); F-17 ("Design doc 'CFT vs BFT: what changes when nodes cannot be trusted'. The agents write it …; the owner approves it (Q-138 …)"); S-01 ("Reads the README (fault model, architecture diagram, limits) and the design doc. Result: the reviewer understands what the system guarantees and how it is built"); PC-07 (public repository); PC-08 (public documents describe only this project); Q-007 (public documents in English); owner answer Q-143 (OQ-86: "OQ-86 да" — option (1): an agent adds the link from `README.md` to the design doc in a small later task after the approval of the design doc); owner answer Q-142 (approval of `docs/cft-vs-bft.md`, blob e98089c550236e3c3a24421f3934e0176fd923fb); readme contract r4 (R-07, A-01, A-03, A-04, interface contract); design-doc contract r5 (R-01, A-01, A-07); RISK-42.
Approved prototypes for UI changes: N/A (no graphical user interface, Q-023)
Baseline waiver: none
Frozen contract change: none (C-02)

## Desired outcome and rationale
A reader of the public repository (S-01) who opens `README.md` finds a link to the design doc `docs/cft-vs-bft.md`, with the title of that document, in the place where the README already points to the other documents about how the system is built. Thus the reader can go from the README to the design doc, as S-01 needs ("Reads the README … and the design doc"). The owner selected this in Q-143. The approved design doc does not change, and all other README content stays as the readme task delivered it.

## Baseline and sources
- Code and documents at `main` d6718e6. `docs/cft-vs-bft.md` on `main` has the blob e98089c550236e3c3a24421f3934e0176fd923fb, which the owner approved (Q-142); its first line is `# CFT vs BFT: what changes when nodes cannot be trusted`.
- `README.md` (readme task, candidate 3363afa, merged in 673bfb7): the section "Architecture" ends with the paragraph "[docs/spec-map.md](docs/spec-map.md) maps each line of Algorithm 1 to the code and to the tests. The decisions and the contracts are in [proven/architecture](proven/architecture)." The README has no text about the design doc and no link to it (readme/A-03, RAT-187, ratified Q-145: "The owner adds the link with F-17").
- Owner answer Q-143 replaces the last part of readme/A-03: an agent adds the link (this task). The rest of the readme/A-03 reason (no link to a path that does not exist; no summary of the content that the owner did not approve) stays a valid reason for the restrictive choices below: the paragraph only restates the title and the first sentence of the approved document (R-02). The register row readme/A-03 records this partial replacement.
- `docs/readme_test.go` (readme/A-04): `TestReadme_Links` fails on a relative link to a path that does not exist, that leaves the repository, or that matches a `.gitignore` pattern; it has no rule about the design doc. `docs/designdoc_test.go` (design-doc/A-05) reads only `docs/cft-vs-bft.md`.
- `proven/plan.md` §Carried checks, row "README text points for the owner read before the first push" (RM-R2-01, RM-R2-06; release gate): other README wording points that wait for the owner read. They are not in the scope of this task (Q-143 asks only for the link).

## Scope and non-goals
In scope:
- `README.md`: one new paragraph with the link (R-01, R-02; A-01, A-02).
- One automated check in `go test ./...` for the link (A-03; a new test file in the test-only package `docs`).

Non-goals (must not change):
- `docs/cft-vs-bft.md` (approved blob, C-01), `docs/spec-map.md`, the redacted TZ.
- Each other line of `README.md` (C-03), also the wording points of the plan row "README text points" (they stay at the release gate for the owner read).
- Each non-test `.go` file, each existing test file, `Makefile`, `Dockerfile`, `docker-compose.yml`, `go.mod`, `CLAUDE.md` (C-02).
- Contracts C1..C11, ADRs and the threat model (C-02).

## Requirements
| ID | Requirement | Source / priority |
|---|---|---|
| R-01 | `README.md` has, in the section "Architecture", a relative inline link to `docs/cft-vs-bft.md` whose link text is the title of the design doc, exactly as the first line of `docs/cft-vs-bft.md` gives it without the leading `# ` (A-01, A-02). The link target resolves to the tracked file. | S-01 ("reads the README … and the design doc"); F-16; F-17; Q-143 / must |
| R-02 | The paragraph with the link makes no statement about the system or about the design doc other than: the title, and that the document compares this implementation with a crash fault tolerant (CFT) protocol and tells what changes when nodes cannot be trusted (A-02). These statements restate the title (line 1) or the first sentence (lines 3–4) of the approved document (`docs/cft-vs-bft.md` blob e98089c5); other words with the same meaning are permitted if they add no claim (for example "of the Raft type" may stay or go). For this paragraph, owner answer Q-143 permits the link and its title text, and A-02 (RAT-203, pending ratification) permits the one-sentence restatement; together they replace the clause "it makes no statement about the design doc (F-17) (A-03)" of readme R-07. All other rules of readme R-07 apply (English plain text, Q-007; PC-08; no Cyrillic letter, key, key seed, secret, TZ text, image, word `CI`, local absolute path; each relative link tracked and not ignored). | F-17 (title and subject); design-doc R-01 (introduction of the approved document); Q-142; Q-143; PC-07, PC-08, Q-007; readme R-07 / must |

## Constraints and invariants
The project constraints PC-01..PC-16 apply, in particular PC-07, PC-08, PC-13, PC-16.
| ID | Constraint or invariant | Source |
|---|---|---|
| C-01 | `docs/cft-vs-bft.md` does not change: its blob at the candidate is e98089c550236e3c3a24421f3934e0176fd923fb. | F-17 ("the owner approves it"); Q-142 |
| C-02 | No change of a non-test `.go` file, of an existing test file, of `Makefile`, `Dockerfile`, `docker-compose.yml`, `go.mod`, `CLAUDE.md`, of a contract (C1..C11), of an ADR or of the threat model. Outside `proven/`, only `README.md` and the new test file of A-03 change. | mandate (no new requirement, reserved frozen contracts); F-16, F-17 (documents; no behavior) |
| C-03 | The README change only adds lines: no line of the README at the base is removed or changed. All added lines are in the section "Architecture". All checks of the readme task (readme AC-01..AC-07 automated parts in `docs/readme_test.go`) stay passing. | Q-143 (only the link); readme contract r4 (the done readme evidence stays valid for the unchanged text) |
| C-04 | The A-03 check uses only the Go standard library, runs in `go test ./...` without network, without Docker and without a child process, and keeps the ADR-0003 layering. | PC-13, ADR-0001, ADR-0003 |
| C-05 | Network access only as the profile permits (Go module proxy and checksum database, Docker Hub pinned `golang` image, go.dev VERSION); the A-03 check uses no network. | profile §Working boundaries |

## Interface contracts
- `README.md`: a public document (consumers: readers, S-01). The readme interface contract stays: the six required level-2 sections in their order (readme/A-01); this task adds no heading.
- No change of C1..C11, of the CLI, of the HTTP API, of the logs or of the `make` targets.

## Security
N/A for new assets and trust boundaries: the task adds one paragraph to a public document and a test that reads repository files. The public-document rules (threat model asset A7; readme R-07) stay in force through the readme check (AC-03) and gitleaks in the regression run (AC-03). No untrusted input.

## Acceptance criteria
Matching rules (they apply to each AC below): a heading, a section and a fenced code block have the meaning of the readme contract r4 matching rules. The design link is an inline link `[text](target)` on one line, outside fenced code blocks, not inside an inline code span (backticks), not inside an HTML comment (`<!--` … `-->`, also over more lines), and not after a `\` before its `[`, whose target is exactly `docs/cft-vs-bft.md` (no `./` prefix, no `#fragment`, no title); a reference definition is not a design link. The design doc title is the text of the first line of `docs/cft-vs-bft.md` after the leading `# `, with white space (also `\r`) at the two ends removed; the A-03 check reads this line from the file at the time of the test (it does not hard-code the title). The link text is the text between `[` and `]` of the design link, compared exactly (case-sensitive).

| ID | R/C IDs | Setup and action | Expected observable result | Verification / oracle |
|---|---|---|---|---|
| AC-01 | R-01 | The A-03 check reads `README.md` and the first line of `docs/cft-vs-bft.md`. | (a) The section "Architecture" has one or more design links. (b) The link text of one of these design links equals the design doc title. (c) If the section has no design link, or no design link has the title as its text, the check fails with a message that names the section "Architecture" and `docs/cft-vs-bft.md`. | Automated (A-03, `go test ./docs/`). Oracle: R-01, Q-143, F-17 (title). |
| AC-02 | R-01 | `docs/readme_test.go` `TestReadme_Links` at the candidate; the delivery runs `proven-check run readme-link --kind check -- git ls-tree <candidate> -- docs/cft-vs-bft.md`. | (a) `TestReadme_Links` passes (the target exists in the repository and matches no `.gitignore` pattern). (b) `git ls-tree` prints one blob line for `docs/cft-vs-bft.md` (Git tracks the target at the candidate). | Automated: (a) `go test ./docs/`; (b) `proven-check run` record in `evidence.json`. Oracle: readme R-07 (link rules). |
| AC-03 | R-02, C-03, C-04 | `go test ./docs/` at the candidate; the regression run that the delivery policy requires before `done` (`proven-check regress readme-link`). | (a) Each test of `docs/readme_test.go`, `docs/designdoc_test.go`, `docs/specmap_test.go` and the A-03 test passes (also the readme public-document rules: no Cyrillic letter, banned word, 64-hex string, image, word `CI`, local absolute path, performance figure). (b) Each regression step passes (also `secrets` with gitleaks and `test-race`, which runs `internal/archtest`). | Automated: (a) `go test ./docs/`; (b) regression run records. Oracle: readme contract r4 AC-01..AC-07 (automated parts), profile §Regression steps. |
| AC-04 | C-01 | `proven-check run readme-link --kind check -- git rev-parse <candidate>:docs/cft-vs-bft.md`. | The output is `e98089c550236e3c3a24421f3934e0176fd923fb`. | Automated (`proven-check run`, recorded in `evidence.json`). Oracle: Q-142. |
| AC-05 | C-02, C-03 | `proven-check run readme-link --kind check -- git diff --name-status --no-renames d6718e6 <candidate>` and `proven-check run readme-link --kind check -- git diff --unified=0 d6718e6 <candidate> -- README.md`. | (a) Outside `proven/`, the list has exactly `M README.md` and `A docs/<name>_test.go` (the one new test file of A-03); no `D` line and no other path. (b) The README diff has no removed line (no line that starts with `-` other than the `---` file header), and each hunk adds lines between the last line of the paragraph that links `docs/spec-map.md` and the next level-2 heading ("Run a cluster"). | Automated record (`evidence.json`); the code reviewer reads the two records. Oracle: C-02, C-03. |
| AC-06 | R-02 | A new `proven:reviewer` (Opus) reads the added README paragraph, F-17, S-01, design-doc R-01 and the first paragraph of the approved `docs/cft-vs-bft.md`. | Each statement of the paragraph is one of the statements that R-02 permits and agrees with the approved document; the text is English plain text and fits the README (PC-08, Q-007). A statement outside R-02 is a finding. No blocker or major finding at the done candidate. | Code review of the delivery (`review.md`). Oracle: R-02, F-17, design-doc R-01, Q-142 blob. |
| AC-07 | R-01 | Mutants (A-04), one at a time in a temporary copy of `README.md` or a temporary worktree, never committed: L1 remove the new link (keep the paragraph text); L2 move the paragraph with the link into the section "Limits"; L3 change the link text to `the design doc`; L4 change the link text to the title in lower case; L5 change the link target to `docs/cft_vs_bft.md`; L6 move the link line into the existing diagram block of "Architecture" (the section keeps one fenced block); L7 in a temporary worktree, change the first line of `docs/cft-vs-bft.md` to another title (the README keeps the old title); L8 change the link target to `./docs/cft-vs-bft.md`; L9 change the link target to `docs/cft-vs-bft.md#costs`; L10 replace the inline link with a reference link `[title][d]` and a definition `[d]: docs/cft-vs-bft.md`; L11 put the link inside backticks (an inline code span); L12 put the link inside an HTML comment `<!-- … -->`; L13 put a `\` before the `[` of the link. | Each mutant makes `go test ./docs/` fail with a message that names the section or the defect. For L1..L4 and L6..L13 the A-03 test must be one of the failed tests (L7 also fails `TestDesignDoc_Structure`; that alone is not sufficient). For L5 `TestReadme_Links` or the A-03 test fails. The delivery records each mutant, the failed tests and their messages. A mutant that no check finds is a missing check: the delivery adds it. | Delivery evidence (`evidence-notes`). Oracle: AC-01, AC-02 (a). |

## Verification and regression obligations
- Automated: AC-01, AC-02 (a), AC-03 (a) in `go test ./docs/` (and in `go test -race ./...`); AC-02 (b), AC-04, AC-05 through `proven-check run`; AC-07 delivery evidence.
- Review: AC-05 (records), AC-06 by a new `proven:reviewer`.
- Full regression run before `done`: `proven-check regress readme-link` with all steps of the profile §Regression steps (no CI, Q-038: no reduced gate).
- Not available in the factory: a view of the README in the GitHub renderer. The owner reads the README before the first push (push is reserved; release gate).
- Manual: none other.

## Delegated choices and preferences
- Delegated (implementer): the exact words of the paragraph inside R-02 and A-02; the name of the new test file (for example `docs/readmelink_test.go`); the parse method (it can use the helpers of `docs/readme_test.go` in the same package without a change of that file).
- Preference: one or two sentences; the same style as the spec-map paragraph.

## Risks, assumptions and open questions
Risks:
- RISK-42 (open; reduce): the README names a document path and title that a later change can make wrong. The A-03 check fails when the path or the title of the design doc no longer agrees (AC-01, AC-07 L7). No change of the response.

Open questions: none that block. Assumptions under the issue rule:
| ID | Assumption | Alternatives and reason | Ratification |
|---|---|---|---|
| A-01 | The link is a new paragraph in the section "Architecture", directly after the paragraph that links `docs/spec-map.md` and `proven/architecture` (the README already points to the documents about how the system is built there). | Alternatives: the introduction before "Fault model" (more visible; changes the first paragraph that the readme review accepted); a new level-2 section "Documents" (the readme interface contract permits it; a heading for one line); a sentence inside the existing spec-map paragraph (changes a reviewed line, C-03). Reason: only added lines; next to the other document links; easy to change back. | RAT-202 |
| A-02 | The link text is the exact title of the design doc. The paragraph says only what R-02 permits: the title, and that the document compares this implementation with a crash fault tolerant (CFT) protocol and tells what changes when nodes cannot be trusted (words with the same meaning that add no claim are permitted). No summary of the design doc content. | Alternatives: the title link only, with no other statement (the strictest form; the reader does not learn what CFT and BFT are about before the click); a summary of the topics (text that the owner did not approve, readme/A-03 reason); link text "design doc" (a check cannot tie it to the approved document). Reason: one short restatement of the first sentence of the approved document helps the reader (S-01) and adds no new claim (R-02); the owner approved the document with this title (Q-142); checkable; easy to change back. | RAT-203 |
| A-03 | An automated check in `go test ./...`, in a new test file of the test-only package `docs`, reads `README.md` and the first line of `docs/cft-vs-bft.md` and fails on each defect of AC-01. No network and no child process. Existing test files do not change. | Alternatives: a reviewer only (not repeatable, RISK-42); a new function in `docs/readme_test.go` (a change of the file that the readme evidence names). Reason: falsifiable and repeatable; test code only; easy to remove; the same method as readme/A-04 and design-doc/A-05. | RAT-204 |
| A-04 | Mutants L1..L13 of AC-07 (verification method only, never committed). | Alternatives: no mutant check; a mutation tool (PC-13). Reason: the same method as the earlier document tasks (RAT-190, RAT-198). | RAT-205 |

## Stop and resource limits
- Park for the owner (owner queue, plan `parked`): a change of `docs/cft-vs-bft.md` would be necessary (for example its title is wrong for the README); a README text outside R-02 would be necessary; any change of other README lines.
- `blocked`: a regression step fails again without new evidence and the cause is not this task (C-02: no code changes).
- Any change outside §Scope needs a contract revision.

## Approval
mandate r11, issue rule, contract review round 2 (PASS on r2, commit f52376b; r3 = r2 plus the round 2 minor remedies and notes only; `review.md`). The owner approved the mandate, not this contract. Date: 2026-12-13.

## Change history
- r1 — draft (factory issue session, 2026-12-13): from the plan row (F-16; F-17; after design-doc), the owner answers Q-142 and Q-143, F-16, F-17, S-01, the readme contract r4 (R-07, A-01, A-03, A-04), the design-doc contract r5 (R-01, A-07), RISK-42, and the code and documents at `main` d6718e6.
- r2 — contract review round 1 remedies (`review.md`, RL-C-01..RL-C-09): full regression run only, no reduced gate (RL-C-01); R-02 restates only the title and the first sentence of the approved document, and names the clause of readme R-07 that Q-143 replaces (RL-C-02); mutants L6 (link in the existing diagram block), L7 must fail the A-03 test, L8..L10 (`./`, fragment, reference link) (RL-C-03, RL-C-05); the design link on one line with the exact target (RL-C-04, RL-C-05); A-02 alternatives (RL-C-06); RAT-202..RAT-206 and register rows written (RL-C-07, RL-C-08); header list (RL-C-09).
- r3 — contract review round 2 (PASS on r2, commit f52376b) minor remedies and notes only (RL-C2-01..RL-C2-07): R-02 separates the owner permission (Q-143: link and title) from the mandate decision (A-02, RAT-203: the restatement) and permits same-meaning words (RL-C2-01, RL-C2-02); the design link is not in a code span, an HTML comment or after `\`, mutants L11..L13 (RL-C2-03); AC-05 (a) with `--name-status --no-renames` (RL-C2-04); AC-02 (b) with `git ls-tree <candidate>` (RL-C2-05); `\r` in the title rule (RL-C2-06); profile commit in the header (RL-C2-07). Status `ready`.
