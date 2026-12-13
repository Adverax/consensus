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
