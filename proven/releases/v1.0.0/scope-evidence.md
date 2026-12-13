# Scope evidence for release v1.0.0 (clerk output, draft facts only)

Not a review verdict, not an approval. Sources: `proven/tasks/*/state.md`, `evidence.json`, `review.md`, `proven/requirements.md`, `proven/ratification.md`. Read on 2026-12-13.

Release commit: `git rev-parse HEAD` printed `448c3672edf3d83c6cca288cfa04bfa833937e6c` (short 448c367, branch `main`).
Working tree at the start (git status): modified `proven/factory/denials.md`; untracked `proven/factory/sessions/*.json` (3 files) and `proven/releases/`. No other change.

## 1. Task table (23 tasks)

Columns: Status = the `Status:` line of `state.md` (line 3 in each file; one Status line in each). Candidate = the `Candidate:` line of `state.md`. Ancestor = `git merge-base --is-ancestor <c> HEAD && echo yes || echo no`. Review (md) = last verdict line of `review.md`. Review (json) = `review` block of `evidence.json` (verdict, round, open blocker/major).

| Task | Status | Candidate (state.md) | Ancestor of HEAD | Review (review.md, last round) | Review (evidence.json) |
|---|---|---|---|---|---|
| walking-skeleton | done | 533e4d1 | yes | Round 3: PASS conditional on the long checks (0 blocker, 0 major, 2 minor, 6 notes) | PASS, round 3, 0/0 |
| message-validation | done | 943ee54 | yes | PASS (0 blocker, 0 major, 0 minor, 6 notes); long checks exit 0 before the review | PASS, round 1, 0/0 |
| sim-faults | done | 4fdff55 (code 5156e6c) | yes | PASS (0 blocker, 0 major, 0 minor, 3 notes) | PASS, round 2, 0/0 |
| consensus-core | done | ddc37bd | yes | Round 3: PASS (0 blocker, 0 major, 0 minor, 3 notes) | PASS, round 3, 0/0 |
| lock-properties | done | 6ca5207 | yes | PASS (0 blocker, 0 major, 0 minor, 2 notes) | PASS, round 3, 0/0 |
| chain-commit | done | a4fd09b | yes | PASS (0 blocker, 0 major, 2 minor, 5 notes) | PASS, round 1, 0/0 |
| kv-app | done | d5f34fb (code fca660a) | yes | PASS (0 blocker, 0 major) | PASS, round 2, 0/0 |
| mempool | done | f7f91f3 | yes | PASS (0 blocker, 0 major, 0 minor, 3 notes) | PASS, round 2, 0/0 |
| vote-conflicts | done | 7300076 | yes | PASS (0 blocker, 0 major) | PASS, round 2, 0/0 |
| retransmission | done | da81dd6 | yes | PASS (0 blocker, 0 major, 0 minor, 3 notes) | PASS, round 2, 0/0 |
| wal-signguard | done | f577141 | yes | PASS for the full candidate (blocker 0, major 0, minor 0) | PASS, round 3, 0/0 |
| evidence | done | 9983be4 | yes | Combined PASS (general PASS, security PASS; 0 blocker, 0 major) | PASS, round 1, 0/0 |
| tcp-transport | done | f28541a | yes | Combined PASS (0 blocker, 0 major) | PASS, round 2, 0/0 |
| block-sync | done | 051b84a (code 42d4bdc) | yes | PASS, 0 blocker, 0 major, 3 minor, 2 notes | PASS, round 2, 0/0 |
| invariants | done | 1af7cf3 | yes | PASS (0 blocker, 0 major, 2 minor, 3 notes) | PASS, round 2, 0/0 |
| byzantine-nodes | done | dc82786 | yes | PASS (0 blocker, 0 major, 1 minor, 1 note) | PASS, round 2, 0/0 |
| mass-runner | done | fdae441 | yes | PASS (0 blocker, 0 major, 0 minor; 3 notes) | PASS, round 2, 0/0 |
| client-api | done | 03e9a47 | yes | PASS: 0 blocker, 0 major, 0 minor | PASS, round 3, 0/0 |
| demo | done | e4e0789 (code 9728af8) | yes | Round 3: 0 blocker, 0 major, 0 minor; recorded `--review PASS --round 3` | PASS, round 3, 0/0 |
| spec-map | done | 56599c9 | yes | Round 3: PASS | PASS, round 3, 0/0 |
| readme | done | 3363afa | yes | PASS (0 blocker, 0 major, 1 minor, 5 notes) | PASS, round 2, 0/0 |
| design-doc | done | c2dec26 | yes | PASS (0 blocker, 0 major, 0 minor, 2 note) | PASS, round 3, 0/0 |
| readme-link | done | d034b0e | yes | PASS (0 blocker, 0 major, 1 minor, 4 notes) | PASS, round 1, 0/0 |

Result: 23 of 23 tasks have Status `done`; 23 of 23 candidates are ancestors of HEAD 448c367.

## 2. Open blocker or major findings (review.md)

Method: `grep -n -E "\| *(blocker|major) *\|" */review.md`, then rows whose disposition text has none of "fixed", "closed", "resolved" (`grep -v -i`). A finding table row is quoted by ID with its disposition as written. Rows with a fix word elsewhere in the row were not listed (the second grep for "partly/not fixed/reopen/open/deferred/parked" together with a fix word found only DD-R1-09, IN-C-03, SF-C-09, WS-C-04, WS-C2-01; each disposition there starts with "fixed", "Fixed" or "accepted ... Fixed in records").

Last-round verdicts in all 23 files and all 23 `evidence.json` blocks show 0 open blocker and 0 open major. The rows below are findings of earlier rounds whose disposition text, as written in the row, is not "fixed/closed/resolved". The later round that covers each one is named in section 1 or in the line cited.

Disposition literally `open`:

| ID | Task | Severity | Disposition as written | Later record |
|---|---|---|---|---|
| CR1-01 | consensus-core | major | `open` (remedy: remove `C.seed1328081` with `--drop`, record result in state.md) | Round 3 PASS (review.md:121); evidence.json 0/0 |
| CR2-01 | consensus-core | major | "accepted by the coordinator ...; repair: remove the file" | Round 3 PASS; candidate ddc37bd removes `internal/sim/risk21_test.go` (state.md line 14) |
| LP-R1-01 | lock-properties | major | `open → repair round 1` | Round 3 PASS (review.md:144) |
| LP-R2-01 | lock-properties | major | `open → repair round 2` | Round 3 PASS (review.md:144) |
| SF-R2-01 | sim-faults | major | `open → repair round 1` | PASS (review.md:111) |
| SF-R2-02 | sim-faults | major | `open → repair round 1` | PASS (review.md:111) |
| WS-R1B-01 | wal-signguard | major | "Open: deterministic test; keep the failure evidence in `state.md`." | Round 2 review (review.md:111): "WS-R1B-01 ... closed" |
| WS-R1B-02 | wal-signguard | major | "Open: recorded base run in a worktree at e9faf55 ..." | Round 2 review (review.md:111): "WS-R1B-02 partly closed (see WS-R2-02)"; round 3 PASS (review.md:123) |

Disposition "accepted" or other text without a fix word (remedy stated in the row; closure stated by a later round, not rechecked by the clerk):
block-sync BS-C2-03 ("Removed with R-10 (BS-C2-01)"), BS-S1-01 ("Accepted: node test + mutant S24 paired with it"); client-api CA-CR-01, CA-CR-02, CA-CR-03, CA-CR-04, CA-CR-16, CA-CR-17, CA-CODE-01 = CA-SEC-01 ("Accepted. Repair: ... mutant M27 ... must be killed"); demo DM-C-01, DM-C-02, DM-C-03 (contract-round remedies); invariants INV-R1-01 ("Accepted. Repair: mutant run on the new candidate"); kv-app KV-CR-01, KV-CR-03, KV-R1-01 ("Accepted. Remedy: ..."); mempool MP-CR-01, MP-CR-02, MP-CR-03, MP-CR-11, MP-CR-12 ("Remedied"), MP-CODE-01 ("Repaired in f7f91f3 evidence ... Round 2 verifies"; round 2 PASS, review.md:78); readme RM-R1-01 ("Accepted. Repair: ..."); spec-map SM-R1-01 ("Accepted. Add an implementation-choice row ..."); tcp-transport TT-R1-01, TT-S1-01 ("Accepted. Remedy: ..."); vote-conflicts VC-R1-01 ("accepted; to Sonnet"); walking-skeleton WS-R1-01 ("accepted. Remedy: remove the file from the local, unpushed history ... (owner authorization asked, OQ-36)"), WS-R1-02 ("accepted: record each core action per C8; contract unchanged").
One blocker finding exists in all review files: block-sync BS-C2-01 (contract round 2), disposition "Fixed: the pause is not changed; R-10 removed; ...".

Limit: the clerk did not open each later round to confirm each closure line by line; the last-round verdict lines and the `evidence.json` counts are quoted in section 1.

## 3. Done-gate (`proven-check task <id> --gate done`)

Command (each task): `/Users/romanmiakotin/go/src/github.com/adverax/proven/checks/bin/proven-check task <task-id> --gate done && echo "EXIT 0" || echo "EXIT nonzero"`. The shell form with `$?` is not allowed, so the exact code is not printed: the output "FAIL" is the program's exit 1 by the policy (section 8: exit 1 = fail, exit 2 = could not run); the clerk did not see the number itself. Run at HEAD 448c367, no files written. First line of output is quoted.

| Task | Exit | First line |
|---|---|---|
| walking-skeleton | nonzero (FAIL) | `proven-check task walking-skeleton --gate done: FAIL (2 fail, 0 warn)` |
| message-validation | nonzero (FAIL) | `... message-validation --gate done: FAIL (2 fail, 0 warn)` |
| sim-faults | nonzero (FAIL) | `... sim-faults --gate done: FAIL (2 fail, 0 warn)` |
| consensus-core | nonzero (FAIL) | `... FAIL (1 fail, 0 warn)` |
| lock-properties | nonzero (FAIL) | `... FAIL (1 fail, 0 warn)` |
| chain-commit | nonzero (FAIL) | `... FAIL (1 fail, 0 warn)` |
| kv-app | nonzero (FAIL) | `... FAIL (1 fail, 0 warn)` |
| mempool | nonzero (FAIL) | `... FAIL (1 fail, 0 warn)` |
| vote-conflicts | nonzero (FAIL) | `... FAIL (1 fail, 0 warn)` |
| retransmission | nonzero (FAIL) | `... FAIL (1 fail, 0 warn)` |
| wal-signguard | nonzero (FAIL) | `... FAIL (1 fail, 0 warn)` |
| evidence | nonzero (FAIL) | `... FAIL (1 fail, 0 warn)` |
| tcp-transport | nonzero (FAIL) | `... FAIL (1 fail, 0 warn)` |
| block-sync | nonzero (FAIL) | `... FAIL (1 fail, 0 warn)` |
| invariants | nonzero (FAIL) | `... FAIL (1 fail, 0 warn)` |
| byzantine-nodes | nonzero (FAIL) | `... FAIL (1 fail, 0 warn)` |
| mass-runner | nonzero (FAIL) | `... FAIL (1 fail, 0 warn)` |
| client-api | nonzero (FAIL) | `... FAIL (1 fail, 0 warn)` |
| demo | nonzero (FAIL) | `... FAIL (1 fail, 0 warn)` |
| spec-map | nonzero (FAIL) | `... FAIL (1 fail, 0 warn)` |
| readme | nonzero (FAIL) | `... FAIL (1 fail, 0 warn)` |
| design-doc | nonzero (FAIL) | `... FAIL (1 fail, 0 warn)` |
| readme-link | 0 (PASS) | `proven-check task readme-link --gate done: PASS (0 fail, 0 warn)` |

Failed check names (the lines after the first line):
- 22 tasks fail `candidate.current`: "HEAD differs from the candidate <c> outside proven/: <paths> ..." (the code outside `proven/` at HEAD is different from the recorded candidate; for example walking-skeleton: "CLAUDE.md, Dockerfile, Makefile, README.md, cmd/byznode/main.go and 170 more"; design-doc: "README.md, docs/readmelink_test.go"; spec-map: "README.md, docs/cft-vs-bft.md, docs/designdoc_test.go, docs/readme_test.go, docs/readmelink_test.go"; readme: "README.md, docs/cft-vs-bft.md, docs/designdoc_test.go, docs/readmelink_test.go"; demo: "README.md, docs/cft-vs-bft.md, docs/designdoc_test.go, docs/readme_test.go, docs/readmelink_test.go and 3 more").
- 3 tasks also fail `done.regression`: walking-skeleton, message-validation, sim-faults: "the regression steps fuzz have no satisfactory run on the last candidate with the command of the profile (delivery policy, section 4); run: proven-check regress <task>. Only the owner can accept a failed step (--accepted-failure <step>=<Q-id>)".
- No `WARN` in any output (0 warn each). Tasks done before the check baseline were not distinguished by the program output.

## 4. Requirements register (`proven/requirements.md`, 431 lines; "Last reconciled: 2026-12-09, no code (walking-skeleton contract r1 draft)")

Counts of rows by requirement status (column 4, `grep -c -E "^\| [^|]* \| [^|]* \| [^|]* \| <word>"`): `assumed` 153 rows; `proposed` 1 row (S-01); `approved` 101 rows; `deferred/rejected/superseded/resolved` 11 rows. Total of the two assumed/proposed classes: 154.

Delivery status in the register, by group (features and scenarios and NFR, rows 13-67):

| Group | Rows (as the register states) |
|---|---|
| released | none (no row has the delivery status `released`) |
| verified (delivered) | S-02 (demo, e4e0789), S-03 (byzantine-nodes, dc82786), S-07 (spec-map, 56599c9), F-02, F-07 (kv-app d5f34fb), F-08 (mempool f7f91f3), F-09 (wal-signguard f577141), F-12 (byzantine-nodes, demo), F-14 (mass-runner fdae441), F-15 (demo e4e0789), F-16 (readme 3363afa; Task column says `none`), F-17 (design-doc c2dec26, merge 6fdcf5d), F-19 (spec-map), F-21 ("verified for the client-api scope"), F-22 (retransmission da81dd6), NFR-03, NFR-04, NFR-05, NFR-07, NFR-10 |
| partial | F-01, F-03, F-06, F-13, NFR-01, NFR-02 |
| not started (as the register states) | S-01 (requirement status `proposed`), S-04, S-05, S-06, S-F1..S-F6, F-04, F-05, F-10, F-11, F-20, NFR-06, NFR-08, NFR-09 |
| deferred | F-18 (`deferred / r2 — after v1 (CS-01)`, delivery `not applicable`) |
| rejected / superseded | block-sync/R-10 (`rejected / goal r3`, delivery `not applicable`); "C1 inv. 4 ..." (`superseded by C1 r17 (owner Q-089; RAT-70)`); readme/A-03-note (`superseded in part`) |
| other / not applicable | CS-01..CS-07, PC-01..PC-16, NG-01..NG-07 (delivery `not applicable`); X-01..X-06 (`resolved by Q-...`) |

Task-level rows (rows 68-280, 193 rows): delivery status is `verified` or `not applicable` for all rows except these four (as written):
- invariants/A-09: `partial (byzantine-nodes part verified, candidate dc82786: honest set of each named scenario, AC-01 (a); mass-runner part open)`.
- byzantine-nodes/A-07: `partial (byzantine-nodes part: actors without a sim dependency, T-27 on dc82786; cmd/byznode in demo)`.
- readme/A-03-note: delivery `n/a`; requirement status `superseded in part (link and title: Q-143, owner; restatement: RAT-203, pending)`.
- "C1 inv. 4 ...": `verified at the candidates of those tasks; becomes stale at the vote-conflicts candidate (the replacement is vote-conflicts/R-01..R-04)`.

Items not fully delivered, with the reason as the register states it (quoted from the rows):
- F-01: "partial (consensus-core and lock-properties verified; chain-commit follows)".
- F-03: "partial (chain-commit verified: `VerifyCommit`, Decide commits and in-memory stored certificates; the file block store is wal-signguard)".
- F-06: "partial (chain-commit verified: hash links, body hashes and verifiable LastCommit in `Valid` and in stored chains; transaction content and execution are kv-app, file store wal-signguard)".
- F-13: "partial (invariants: ...; Byzantine scenarios S-F1..S-F6 ...; 1000+ seeds in mass-runner)".
- NFR-01: "partial (...; real TCP runs follow in demo)".
- NFR-02: "partial (...; the F-13 liveness oracle with a bound and block sync follow; ... no bound with loss after T0 stays a RISK-37 residual)".
- F-21: "verified for the client-api scope ...; the load run on the real demo processes is the carried check to demo (RAT-168)".
- S-07 and F-19: "the TLA+ link and names wait for the owner check OQ-77 at the release gate".
- F-18: deferred, "after v1 (CS-01)".
- Rows with delivery `not started` and Task `none`: S-01, S-04, S-05, S-06, S-F1..S-F6, F-04, F-05, F-10, F-11, F-20, NFR-06, NFR-08, NFR-09. The register gives no reason text for them.

Difference between the register and the task states (fact only, for the coordinator): tasks `message-validation`, `evidence`, `tcp-transport`, `block-sync`, `client-api`, `mass-runner`, `sim-faults` have Status `done` and their task-level rows are `verified`, while the feature rows F-04, F-05, F-10, F-11, F-20, S-04, S-05, S-06, S-F1..S-F6, NFR-06, NFR-08, NFR-09 still read `not started`. The header says "Last reconciled: 2026-12-09". The clerk did not change the register.

## 5. Pending ratification rows (`proven/ratification.md`)

206 rows (`^| RAT-`). Status `pending` (matched with `grep -n -E "\| pending \| - \|"`): 5 rows.

| ID | Type | Subject (short) |
|---|---|---|
| RAT-202 | assumption | readme-link/A-01: placement of the design doc link in README section "Architecture" |
| RAT-203 | assumption | readme-link/A-02: link text and one-sentence restatement |
| RAT-204 | assumption | readme-link/A-03: automated link check in the `docs` test package |
| RAT-205 | assumption | readme-link/A-04: mutants L1..L13, never committed |
| RAT-206 | revision without material change | Profile r11: task sequence row 22 `readme-link` and the M7 row |

Status `rejected`: 1 row (RAT-07, "withdrawn by the coordinator before the owner saw it (Q-044)"). Other rows are `ratified`.

## 6. Other facts

- `proven/releases/v1.0.0/` holds `evidence/` and `proven-check-project.txt` (not read by the clerk) at the time of the run.
- The clerk wrote only this file.
