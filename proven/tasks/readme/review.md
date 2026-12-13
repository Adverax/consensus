# Review: readme

## Contract review (input contract section 5.4, item 5)

### Round 1 — contract r1 (2026-12-13)
Reviewer: new `proven:reviewer` (Opus), independent; trace check of `goal.md` r1 against profile r10, threat model, plan carried checks (RAT-68, RAT-98), RISK-16, RISK-31, contracts C2..C8, ADR-0002, ADR-0003, the redacted TZ §8, §9.2 and the code on `factory/readme` (= main 1d7e553 plus `proven/` files). Limit: the reviewer could not run Git.
Verdict: CHANGES_REQUIRED (0 blocker, 3 major, 8 minor, 6 notes).

| ID | Severity | Location | Finding | Disposition |
|---|---|---|---|---|
| RM-C-01 | major | R-01, AC-02 (a) | "all messages are signed with ed25519" is false: `Tx`, `BlockRequest`, `BlockResponse`, `Hello` have no signature (C4; `internal/types/messages.go`); stronger than PC-03. | fixed r2: R-01 names the signed messages (proposals, prevotes, precommits; commit certificate) and the unsigned frames; AC-02 (a), (d). |
| RM-C-02 | major | R-02, AC-03 (e) | "the node has no I/O" is not supported: ADR-0002 bans direct calls only; C1 inv. 1 "no I/O" is for the core; the node calls `WAL.Persist` and `Clock.Now` through C2 ports. | fixed r2: R-02 states the core from C1 inv. 1 and the node "does not call … directly; ports (C2)"; AC-03 (e). |
| RM-C-03 | major | R-03, AC-04 | No AC checks the client commands as written: `consensusctl` is not on the PATH; `evidence verify` needs `--genesis` and one object; no CLI in the Docker-only form. | fixed r2: R-03 uses `bin/consensusctl`, `evidence verify --genesis … <file>` with one object (A-08), curl in the Docker form; AC-04 (c)–(g) (flag check against the flag sets; demo-smoke runs the same forms; reviewer compares with the e2e invocations). |
| RM-C-04 | minor | R-08, A-06, AC-08 | R-08 cites no profile or threat-model item; an assumption adds scope. | fixed r2: R-08 removed; the line is a C8 consistency repair under §Scope with oracle C8 (AC-08); A-06 withdrawn. |
| RM-C-05 | minor | R-01, AC-02 | Fault-model wording: liveness needs 2f+1 honest validators that run; Byzantine validators sign only with own keys; GST gives a bound after it. | fixed r2: R-01, AC-02 (a), (b). |
| RM-C-06 | minor | R-01, R-05 | Crash safety assumes fsync is honored (C2 WAL row; RISK-16, accepted Q-053); missing. | fixed r2: R-01, R-05 (e), AC-02 (c), (d), AC-06 (a) `fsync`. |
| RM-C-07 | minor | R-04, AC-05 (e) | The repeat needs the same commit and Go version (ADR-0002). | fixed r2: R-04, AC-05 (e). |
| RM-C-08 | minor | R-05 (b), AC-06 (a) | "only from the local host" holds for the default configuration and the demo forms; the "demo interface" marking (Q-022) is not checked. | fixed r2: R-05 (b) wording; AC-06 (a) string `demo interface`. |
| RM-C-09 | minor | AC-03 (b), AC-04 (a), K11, K18 | Matching rules not defined (short names, letter case, `make demo` in `make demo-smoke`, scenario token, headings in fences). | fixed r2: matching rules before the AC table; AC-03 (a) exactly one block; K30. |
| RM-C-10 | minor | AC-07 (d) | The "CI" exception cannot be decided mechanically. | fixed r2: no whole word `CI` at all (A-09). |
| RM-C-11 | minor | AC-07 (e), R-07 | Links to Git-ignored paths and local absolute paths pass. | fixed r2: `.gitignore` match and absolute-path rule (AC-07 (e)); reviewer `git ls-files`; K25, K26. |
| RM-C-12 | note | R-07 | "no seed" conflicts with the fixed simulation seeds. | fixed r2: "key seed". |
| RM-C-13 | note | AC-06 (c) | The throughput rule fails on the `load --rate` default. | fixed r2: no throughput number at all, also not a default (AC-06 (c), A-05). |
| RM-C-14 | note | AC-10 | Mutants missing for RAT-98, NFR-10, compose and other checks. | fixed r2: K19..K30. |
| RM-C-15 | note | A-03 | The more restrictive choice is to say nothing about F-17. | fixed r2: A-03. |
| RM-C-16 | note | R-05 (d) | `make demo` (`rm -rf .demo`) and `down -v` delete data; the README must say they start a new chain with new keys. | fixed r2: R-03, AC-04 (g). |
| RM-C-17 | note | C-04 | "No network access" contradicts the permitted image pull of `test-linux` and `compose-smoke`. | fixed r2: C-04 wording. |

### Round 2 — contract r2 (2026-12-13)
Reviewer: new `proven:reviewer` (Opus), independent; checked the round 1 dispositions and did a full trace check of r2 (same sources, plus `cmd/consensusctl` flag sets and usage text, `internal/mempool`, `internal/api`, `e2e` demo tests, `.gitignore`). Limit: read tools only; no Git, no test runs.
Verdict: CHANGES_REQUIRED (0 blocker, 1 major, 8 minor, 10 notes). Round 1 dispositions: correct, except RM-C-03, RM-C-04, RM-C-09, RM-C-11 (partly; see below).

| ID | Severity | Location | Finding | Disposition |
|---|---|---|---|---|
| RM-C2-01 | major | matching rules, AC-04 (c), (d) | "Whole command" equality makes (c) and (d) impossible together; argument counts not checked. | fixed r3: matching-rule list (whole command only for "has the command"; prefix match "starts with"); AC-04 (c) prefix; (d) usage line with argument counts; K31. |
| RM-C2-02 | minor | AC-04 (d) | The flag sets share one `flag.NewFlagSet`; the source cannot map flags to subcommands. | fixed r3: oracle is the `usage` constant of `cmd/consensusctl/main.go`; K32. |
| RM-C2-03 | minor | AC-05 (a)–(c), R-04 | Template forms (`<n>`, `quick|full`) and a sample `repeat:` line give false failures; "one command". | fixed r3: templates are not commands (matching rules); "one or more" (AC-05 (b)); (c) only `-seed` commands. |
| RM-C2-04 | minor | R-02, AC-03 (c) | `cmd/*` is not a path. | fixed r3: R-02 "the binaries in `cmd/`". |
| RM-C2-05 | minor | matching rules, AC-03 (b) | `internal/sim` matches inside `internal/sim/runner`. | fixed r3: exact path tokens; K33. |
| RM-C2-06 | minor | R-05 (c) | The 100-height window is checked only at submission (`internal/node` `SubmitTx`, mempool); a Byzantine proposer can repeat a transaction in a block; the README must not state a system guarantee. | fixed r3: R-05 (c) as a limit of the client path; string `100 committed heights` (AC-06 (a), K15). Coordinator check: no window check in `internal/chain` or the block path of `internal/node`. |
| RM-C2-07 | minor | R-03 | "The CLI needs the Go form" is not exact (the honest image holds `/consensusctl`). | fixed r3: "on the host the `bin/consensusctl` binary comes from `make demo`". |
| RM-C2-08 | minor | AC-08, §Scope | The `CLAUDE.md` line has no profile or threat-model source. | fixed r3: `CLAUDE.md` out of scope (C-02, AC-08 withdrawn, AC-09); the defects (line 15, WS-R3-07; line 22, RM-C2-18) go to the plan §Carried checks as a maintenance item for the release gate. |
| RM-C2-09 | minor | §Outcome, A-04 | `make` commands in optional sections are not checked. | fixed r3: AC-07 (h); K35. |
| RM-C2-10 | minor | §Verification | Checks not through `proven-check run`. | fixed r3: AC-05 (c), AC-09 through `proven-check run`. |
| RM-C2-11 | note | AC-11 | C5..C8 are not frozen. | no change needed. |
| RM-C2-12 | note | R-01 | The `Hello` frame is not named. | fixed r3: R-01 (unsigned `Hello`; peers not authenticated by the connection). |
| RM-C2-13 | note | AC-07 (a) | Banned words as substrings fail on "constraining". | fixed r3: whole words (matching rules, AC-07 (a)). |
| RM-C2-14 | note | AC-07 (e) | `.gitignore` patterns with a middle `/`; untracked files. | fixed r3: middle-slash patterns; K34; reviewer `git ls-files` stays. |
| RM-C2-15 | note | AC-04 (b), K12 | The event names are not required in the README section. | fixed r3: AC-04 (b). |
| RM-C2-16 | note | §Verification | `evidence verify --genesis .demo/genesis.json` is not run against `make demo`. | accepted as a recorded limit (§Verification: the same forms run in `TestDemoSmoke`). |
| RM-C2-17 | note | A-08 | The README must tell exactly how to cut one object. | fixed r3: A-08 wording. |
| RM-C2-18 | note | `CLAUDE.md` line 22 | "The core and the node have … no I/O" has the RM-C-02 error. | carried: plan §Carried checks maintenance item (with WS-R3-07). |
| RM-C2-19 | note | R-01..R-07 | Long sentences (ASD-STE100). | partly: the matching rules are a list; the R rows stay one cell each (table form). |

### Round 3 — contract r3 (2026-12-13; commit dd9d7ad, goal.md blob 8653a25276c50167be65dfa5f9bb0d6b455e4a95)
Reviewer: new `proven:reviewer` (Opus), independent; checked the round 2 dispositions (all correct in r3) and did a full trace check of r3 (profile r10, threat model, plan carried checks, RISK-16, RISK-27, RISK-31, RISK-34, RISK-42, RAT-185..RAT-192, C1–C4, C6–C8, ADR-0002, ADR-0003, the redacted TZ, the code). Limit: read tools only; no Git, no test runs.
Verdict: PASS (0 blocker, 0 major, 6 minor, 9 notes). Trace, scope (item 3) and assumptions (item 4) correct; RAT-185..RAT-192 agree with the assumptions; each mutant K1..K35 is caught by a stated check; one README can satisfy all ACs together.

| ID | Severity | Location | Finding | Disposition |
|---|---|---|---|---|
| RM-C3-01 | minor | matching rules; AC-04 (d), AC-07 (g) | A line with `>` or `|` is a template, so a redirected command with a wrong flag passes. | fixed r4: a command line is cut at the first unquoted `>`, `|`, `;`, `&&`; templates only for `<…>`, `[…]` or `|` inside a token; K42. |
| RM-C3-02 | minor | AC-05 (c) | Sim commands outside the "Repeat" section and full-mode variants do not run. | fixed r4: each sim command of the README runs, except the exact `sim-full` command. |
| RM-C3-03 | minor | baseline; AC-04 | The logs are JSON lines; `grep event=…` finds nothing. | fixed r4: baseline, R-03 (JSON form of a log search), AC-04 (g). |
| RM-C3-04 | minor | AC-07 | Reviewers cannot run `git ls-files`. | fixed r4: AC-07 (i) through `proven-check run`, read by the reviewer. |
| RM-C3-05 | minor | AC-10 | No mutant for the code-side checks and some required strings. | fixed r4: K36..K41, K43. |
| RM-C3-06 | minor | R-01, R-05 | RISK-34 (open, high): the TCP connection-slot exhaustion stops progress; the README must not state liveness without this limit. | fixed r4: R-05 (i) from RISK-34 (a risk-register source, C-05); AC-06 (a) `inbound connections`, (d). |
| RM-C3-07 | note | AC-07 (h) | `FUZZTIME=30s` read as a target. | fixed r4: AC-07 (g), tokens with `=` are variables. |
| RM-C3-08 | note | path-token rule | `./cmd/sim` and a sentence-final `.` break the exact token. | fixed r4: leading `./` and trailing `.` removed. |
| RM-C3-09 | note | R-03, R-04 | Template forms in R text; "one command". | fixed r4: concrete commands; "one or more". |
| RM-C3-10 | note | AC-02 (a) | `Hello` and peer authentication missing. | fixed r4. |
| RM-C3-11 | minor | R-01 | "After GST messages arrive within a bound" with losses after GST claims more than NFR-02. | fixed r4: "a message that arrives, arrives within a bound; retransmission sends a lost message again, so that it arrives in the end". |
| RM-C3-12 | note | `requirements.md` | No `readme/A-…` rows with `assumed`. | fixed: rows added with the issue (Q-136). |
| RM-C3-13 | note | `plan.md` maintenance row | No owner queue row; the item can be lost again. | fixed: owner queue row `preparing` (complete after: release gate). |
| RM-C3-14 | note | AC-07 | Item order; link forms. | fixed r4: order (a)–(i); inline and reference links, `#` targets, fragments. |
| RM-C3-15 | note | `plan.md` RAT-68 row | The corrected form is not recorded. | fixed: plan row and Q-136 record "taken in the corrected form R-05 (c)". |

Contract result: r4 = r3 plus the round 3 minor remedies and notes only; status `ready` under the mandate (issue rule item 6).

## Code review round 1
Reviewer: new `proven:reviewer` (Opus), agent a149146ed29707eb3. Candidate ab41b4a (tree 2fa7305e5b66e11dc93997173218c7019de75efb), base 1d7e553. Evidence: `review-evidence/round1/` (diff sha256 8244e9ab…fdad1). Gate `proven-check task readme --gate review` PASS before the review. Verdict: CHANGES_REQUIRED (0 blocker, 1 major, 5 minor, 4 notes). The reviewer found no unsourced README statement and no claim stronger than NFR-01 or NFR-02.

| ID | Severity | Item | Finding | Disposition (coordinator) |
|---|---|---|---|---|
| RM-R1-01 | major | AC-04 (d); `docs/readme_test.go:508`, `:533-572` | The check does not require `--genesis` on `evidence verify`: the `usage` parse drops the `[…]` information, so a required flag is not found. Counterexample: `bin/consensusctl evidence verify .demo/ev.json` passes the check and gives exit 2. | Accepted. Repair: flags outside `[…]` are required; mutant K44 "remove `--genesis`". |
| RM-R1-02 | minor | matching rules (template); `:152-161` | The template test uses the whole line, not the first part before `>`, `|`, `;`, `&&`. Counterexample: `… -scenario sf2-double-votes \| grep -E 'PASS\|FAIL'` is not checked. | Accepted (deviation from the contract rule). Repair; mutant K45. |
| RM-R1-03 | minor | C-05, AC-03 (e); `README.md:54-55` | The README says that `internal/archtest` checks rules that it does not check (no network and no I/O). | Accepted. Name only the checked rules. Also state that the goroutine rule is for non-test files. |
| RM-R1-04 | minor | AC-02 (d), RISK-31; `README.md:13-14` | The crash-and-restart bullet does not say that the data directory is kept. | Accepted. Add the condition with a pointer to Limits. |
| RM-R1-05 | minor | AC-01, AC-07 (d), (e); `:63-67`, `:218` | A longer fence closed by a shorter fence; link titles in quotes or parentheses; an HTML `<img>` badge. | Accepted. Repair the fence rule and the link forms; ban `<img`; mutants K46..K48. |
| RM-R1-06 | minor | C-05; `README.md:105-107` | In Docker the node listens on the container address; the host port is published on `127.0.0.1`. | Accepted. "reachable on the host at …". |
| RM-R1-07 | note | minimality | `rdSpanRe`, `rdHexRe` repeat `spanRe`, `hexRe` of `docs/specmap_test.go`; regexps compiled in loops; `?query` strip not in the contract. | Accepted: reuse the package helpers where they are equal; compile once; remove the `?query` strip. |
| RM-R1-08 | note | AC-10 | 42 of 43 mutants ran on bcd7944, not on ab41b4a. | Accepted: all mutants run again on the repaired candidate. |
| RM-R1-09 | note | AC-04 (g) | `put` and `status` with the default `--addr` are not run by the e2e tests; `make demo` runs `load` without `--addr`. | Recorded; low risk (C7 default). No change. |
| RM-R1-10 | note | R-02 | The diagram shows `internal/byzantine` only in the simulation box; the text gives the `cmd/byznode` rule. | Recorded; no change (archtest does not forbid the diagram; the text is correct). |

Repairs: candidate 3363afa (integrator ad885290cc7ba18e3). K44..K48 pass on ab41b4a and fail on 3363afa (`evidence-notes/repro-r1.md`).

## Code review round 2
Reviewer: new `proven:reviewer` (Opus), agent ab3bb256fef6ddf3b (not the round 1 reviewer). Candidate 3363afa, base 1d7e553. Evidence: `review-evidence/round2/` (diff-full sha256 78e7f7af…5655; diff-r1 e882698d…b8a7; diff-r0 fbfbe682…6af8). Gate PASS before the review; all 9 regression steps on 3363afa exit 0 before the review (factory mode: long checks in the foreground). Coordinator identity check before and after the review: `git diff --stat 3363afa HEAD -- . ':!proven'` empty. Verdict: PASS (0 blocker, 0 major, 1 minor, 5 notes). RM-R1-01..RM-R1-07 fixed (each checked with a counterexample try against the new code). AC-11 sentence pass: each statement has a source and agrees with the code.

| ID | Severity | Item | Finding | Disposition (coordinator) |
|---|---|---|---|---|
| RM-R2-01 | minor | C-05, AC-02 (d), R-05 (i); `README.md:28`, `:37-38` | The Liveness bullet has the NFR-02 words but no pointer to the TCP connection-slot limit (RISK-34), which "Limits" (i) states. | Open, recorded. Not repaired in this task: the words are those of NFR-02 that R-01 requires, and R-05 (i) puts the limit in "Limits" as the contract says. A text change would make a new candidate for a reading point only. Carried to the release-gate maintenance row of the plan (with the owner read of the README before the first push). |
| RM-R2-02 | note | AC-01 fence rule; `docs/readme_test.go:51` | A fence with 4 or more leading spaces counts as a fence; CommonMark accepts up to 3 outside a list. | Recorded; contrived; no change. |
| RM-R2-03 | note | AC-05 (a), RISK-42; `:823-833` | `-scenario=<name>` is not read as a scenario name (the contract rule names the token after `-scenario`). | Recorded; contract gap; the per-command `proven-check run` covers the current text. |
| RM-R2-04 | note | AC-01, AC-07 (e) | HTML comments, `<a href>` links and paths that only a nested `.gitignore` ignores are not checked. | Recorded; contract gap; AC-07 (i) `git ls-files` covers the tracked rule. |
| RM-R2-05 | note | R-05 (b), T-18; `README.md:230-231` | Inside the compose network, another container can reach the API with `Host: 127.0.0.1`. | Recorded for the T-18 owner; the README statement is about the host and agrees with T-18. |
| RM-R2-06 | note | ASD-STE100, clarity; `README.md:184`, `:162-163` | "one named scenario for each failure of the fault model" is not exact; "for a moment" is not precise. | Carried with RM-R2-01 to the release-gate maintenance row. |

Code review result: PASS on 3363afa.
