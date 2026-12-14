# Task: maintenance before the first push

Task ID: pre-push-maint
Contract revision: 1
Status: draft (parked: OQ-103)
Approval: none. This draft is not approved. The issue rule cannot set it to `ready` while OQ-103 is open (personal data: input contract section 5.4, item 4).
Project profile: `proven/project.md` revision 11 at commit 36d949e (r11 with the in-place edits of RAT-201, RAT-206 and RAT-207, all without material change)
Features / scenarios / NFRs / screens: maintenance of current items; no new feature (owner answer Q-157: "No requirement changes"). Items that the task supplies text for: NFR-08 ("threat model check before the first public push"; fuzzing of message decoders); F-16 (README: fault model, limits); S-01; PC-07 (public repository); PC-08; PC-16; Q-007 (public documents in English); Q-017 (publication of `proven/`); threat model T-31, TB-3, asset A7; contracts C1 inv. 1, C2 (port table), C8 (exit codes); ADR-0002, ADR-0008; RISK-25, RISK-27, RISK-31, RISK-06.
Owner answers that set the scope: Q-157 (OQ-100, option (1): items (a)..(f)); Q-152 (RISK-27 residual accepted; "stated in threat model T-31 and the README limits (task pre-push-maint)"); Q-153 (RISK-31 residual accepted; "the README rule stays; threat model TB-3 gets the text (task pre-push-maint)"); Q-155 (RISK-34 accepted; "the README 'Limits' names the connection limit"); Q-156 (OQ-99, option (2): "task pre-push-maint replaces the local home path with a neutral marker in the current files before the push; the owner accepts the residual in the earlier Git history (no history rewrite)"); Q-158 (the identity condition for the fuzz evidence).
Approved prototypes for UI changes: N/A (no graphical user interface, Q-023)
Baseline waiver: none
Frozen contract change: none (C-02)

## Desired outcome and rationale
Before the owner pushes the repository for the first time, the published files agree with the accepted decisions and with the owner answers of the release gate:
- the repository instructions (`CLAUDE.md`) state the simulator exit codes and the I/O rule of the node as the accepted contracts state them;
- `make fuzz` gives the slow fuzz targets their full step time (RISK-25);
- the threat model (revision 15) states the residuals that the owner accepted (RISK-27, RISK-31), the local-path item of asset A7, and a correct header (NFR-08: threat model check before the first public push);
- the profile does not call ADR-0008 "proposed";
- the README has the three text points of OQ-83 and the RISK-27 limit (Q-152), so the owner can read the final text (OQ-83);
- the current files do not contain the local home path with the OS user name (Q-156), in the extent that the owner selects in OQ-103.

No behavior of the node, the simulator, the CLI or the HTTP API changes.

## Baseline and sources
- Code and documents at `main` 36d949e. Outside `proven/`, the tree is equal to the release candidate 448c367 (code tree ea5ec89f).
- `CLAUDE.md` line 15 ends with "Exit codes: 0 pass, 1 invariant failure, 2 usage." C8 (`proven/architecture/contracts.md`, simulator section) says "2 usage or internal error" (walking-skeleton review WS-R3-07). `CLAUDE.md` line 22 says "The core and the node have no goroutines, no wall-clock time and no I/O (ADR-0002)". C1 inv. 1 says "The core has no goroutines, no time and no I/O". C2 gives the node the ports `Network`, `Timers`, `Clock`, `WAL`, `BlockStore` and `App`; ADR-0002 bans goroutines and wall-clock functions in `node` (readme review RM-C2-08, RM-C2-18). The plan row "Maintenance text repair of `CLAUDE.md`" carries both lines to this task.
- `Makefile` target `fuzz` (lines 84–89) runs each fuzz target with `-fuzztime=$(FUZZTIME)` and no minimize bound; the Go default minimize time is 60 s. RISK-25: `FuzzCoreSequence` makes progress only for about 9 s of a 30 s step; a read-only investigation showed that the stall goes away with a bounded minimize time.
- Threat model `proven/architecture/threat-model.md`: "Status: draft revision 14"; "Date: 2026-12-09"; "Profile revision / architecture baseline: r2 / … ADR-0001..ADR-0008 (proposed)" (stale: the profile is r11; the ADRs are accepted, owner Q-050). T-31 has no RISK-27 residual. No entry under TB-3 names the deletion or the restore of a data directory from an older copy (RISK-31). Asset A7 "Public repository content: secrets, verbatim TZ, local paths" has no threat entry for local paths (release review REL-R1-06 (a), (b), (d)).
- Profile line 291: "Hosting ADR: ADR-0008 (proposed; owner acceptance OQ-28)". Profile line 209 and ADR-0008 line 3 say accepted (owner Q-050) (release review REL-R1-11).
- `README.md`: line 37 "Liveness: after GST, if 2f+1 or more honest validators run, the height increases. There is no liveness guarantee before GST." (no pointer to the connection limit in "Limits", RM-R2-01); line 167 "can answer 404 for a moment" (RM-R2-06); line 188 "The simulation has one named scenario for each failure of the fault model" (RM-R2-06). "Limits" states the 100-height client window (lines 236–240) and the connection limit (lines 248–252), but not that the peer port accepts transactions from any local process without authentication and that the key-value state has no size limit (RISK-27, Q-152).
- Local home path: 1500 occurrences in 113 tracked files, all under `proven/` (two forms: the slash form of the macOS home folder and the dash form that Claude Code uses for its project folder names). 24 of these files are evidence logs that `evidence.json` records with `log_sha256` (`proven/tasks/<task>/evidence/REG.test-linux.log` for 23 tasks and `proven/tasks/message-validation/evidence/LINUX.log`); each has the path once, in the `docker run -v "<checkout>":/src:ro` line that `make test-linux` prints. `proven-check` fails a recorded log whose content changed ("the log … changed after proven-check recorded it"). The factory driver adds new files and lines with the path after each session (`proven/factory/sessions/*.json`, `proven/factory/denials.md`), and each later `make test-linux` log has the path again.
- `docs/readme_test.go` (readme/A-04) enforces the public-document rules of the README (no Cyrillic letter, banned word, 64-hex string, image, word `CI`, local absolute path, performance figure) and the six level-2 sections.

## Scope and non-goals
In scope:
- `CLAUDE.md`: lines 15 and 22 (R-01).
- `Makefile`: the `fuzz` target (R-02); the `test-linux` recipe only as OQ-103 decides (R-07).
- `proven/architecture/threat-model.md`: revision 15 (R-03).
- `proven/project.md`: the ADR-0008 line (R-04), as an in-place edit without material change.
- `README.md`: the three text points and the RISK-27 limit (R-05).
- The local home path in tracked files (R-06, R-07), in the extent of OQ-103.

Non-goals (must not change):
- Each `.go` file (non-test and test), `go.mod`, `Dockerfile`, `docker-compose.yml`, `docs/cft-vs-bft.md` (approved blob e98089c5, Q-142), `docs/spec-map.md`, the redacted TZ (C-02).
- Contracts C1..C11 and the ADRs (C-02).
- Each README line other than the lines of R-05; the README sections and their order (C-03).
- Each `make` target other than `fuzz` (and `test-linux` if OQ-103 selects it): same commands, same exit codes.
- The Git history (Q-156: no history rewrite).
- The redacted TZ (OQ-23) and the RISK-06 residual for the TZ (Q-156: stays with OQ-23).

## Requirements
| ID | Requirement | Source / priority |
|---|---|---|
| R-01 | `CLAUDE.md` line 15 gives the simulator exit codes as C8 gives them: 0 pass, 1 invariant failure, 2 usage or internal error. `CLAUDE.md` line 22 no longer says that the node has no I/O: it says that the core has no goroutines, no time and no I/O (C1 inv. 1), and that the node has no goroutines and no wall-clock time and reaches the clock, the network, the timers, the WAL and its other C2 ports only through ports (C2, ADR-0002). The rest of the two lines (layering, `go` statement rule, `cmd/node` rule) keeps its meaning. | Q-157 (a); C8; C1 inv. 1; C2; ADR-0002; WS-R3-07, RM-C2-18 / must |
| R-02 | `make fuzz` passes a bounded minimize time to each fuzz target (A-01), so that a target makes progress for most of its `FUZZTIME` step. The step command of the profile (`make fuzz FUZZTIME=30s`), the target list, the fail rule (one or more crashes fails the step) and the exit code stay. A failing input is still reported and saved (Go writes it under `testdata/fuzz/<Target>/`). | Q-157 (b); RISK-25; NFR-08 (fuzzing of message decoders); profile §Security baseline (fuzzing), §Regression steps (`fuzz`) / must |
| R-03 | The threat model is revision 15 with: (a) T-31 states the RISK-27 residual (local processes can inject valid transactions without authentication; a copy can commit again after the 100-height window; distinct keys make the key-value state grow without a limit; no safety break) and that the owner accepted it for v1 (Q-152); (b) an entry under TB-3 states the deletion of a data directory, or its restore from an older copy, while the validator is in the set (a double signature of an honest validator is possible), the README rule as the mitigation, and the residual that the owner accepted for v1 (Q-153, RISK-31); (c) an entry for asset A7 local paths: the home path with the OS user name in published files, the mitigation of R-06 (neutral marker in the current files), and the residuals that the owner accepted (Q-156: earlier Git history; OQ-103: the extent); (d) a correct header: revision 15 with its change line, the date of the revision, profile r11, ADR-0001..ADR-0008 accepted (Q-050). No other threat, mitigation or status changes, except text that still says that the owner decides RISK-27, RISK-31, RISK-33 or RISK-34 later: it gives the answer (Q-152..Q-155). | Q-157 (c); Q-152; Q-153; Q-154; Q-155; Q-156; NFR-08 ("threat model check before the first public push"); REL-R1-06 (a), (b), (d) / must |
| R-04 | The profile line "Hosting ADR: ADR-0008 (proposed; owner acceptance OQ-28)" says that ADR-0008 is accepted (owner Q-050). No other profile text changes. | Q-157 (d); REL-R1-11; profile line 209; ADR-0008 status / must |
| R-05 | `README.md`: (a) the Liveness bullet of "Fault model" points to the connection limit in "Limits" (RISK-34); (b) "one named scenario for each failure of the fault model" names the failure scenarios S-F1..S-F6 (the words of OQ-83: "for each failure scenario S-F1..S-F6"); (c) "for a moment" becomes an exact phrase that tells until when a `get` can answer 404 (until a later block commits the transaction), with no time figure; (d) "Limits" states the RISK-27 residual in plain words: any local process can send valid transactions to the peer port without authentication, and the key-value state has no size limit (Q-152). All readme R-07 public-document rules apply (English plain text, Q-007; PC-08; no Cyrillic letter, banned word, 64-hex string, image, word `CI`, local absolute path, performance figure). | Q-157 (e); OQ-83 (1)..(3); RM-R2-01, RM-R2-06; Q-152; Q-155; F-16 (fault model, limits); S-01; PC-07, PC-08, Q-007 / must |
| R-06 | In each tracked file that R-07 does not exclude, the local home path with the OS user name is replaced by a neutral marker (A-04). After the change, no tracked file outside the exclusions of R-07 contains the OS user name in any form. The replacement changes no other byte. | Q-156 (OQ-99 option (2)); Q-157 (f); Q-017; PC-07; asset A7; RISK-06; REL-R1-06 (b) / must |
| R-07 | OPEN — OQ-103. The extent of R-06 for (1) the 24 evidence logs whose content `evidence.json` records with `log_sha256`, and (2) the files that later sessions write with the path again (driver records, later `make test-linux` logs, the logs of this task and of the release run). The owner selects it. The contract gets its final text after the answer. | Q-156; OQ-103 / must |

## Constraints and invariants
The project constraints PC-01..PC-16 apply, in particular PC-07, PC-08, PC-13, PC-16.
| ID | Constraint or invariant | Source |
|---|---|---|
| C-01 | No behavior of the node, the simulator, the CLI, the HTTP API or the logs of the programs changes. No `.go` file changes. | Q-157 ("No requirement changes"); mandate |
| C-02 | No change of `go.mod`, `Dockerfile`, `docker-compose.yml`, `docs/cft-vs-bft.md`, `docs/spec-map.md`, of a contract (C1..C11) or of an ADR. Outside `proven/`, only `CLAUDE.md`, `Makefile` and `README.md` change. | mandate (reserved frozen contracts); Q-142; Q-157 |
| C-03 | The README keeps its six level-2 sections in their order (readme/A-01). Only the lines of R-05 change or are added. All automated checks of `docs/` (`readme_test.go`, `readmelink_test.go`, `designdoc_test.go`, `specmap_test.go`) pass without a change of a test file. | readme contract r4; readme-link contract r3; Q-157 (e) |
| C-04 | The Q-158 identity condition stays true: no Go file with a fuzz target, and no package that a target exercises, changes (C-01). The `make fuzz` change changes only the run options. | Q-158 |
| C-05 | `proven-check project` and the `proven-check` evidence checks of the done tasks give no new failure because of this task (the recorded logs keep their `log_sha256`, unless the owner selects otherwise in OQ-103). | input contract section 4 (evidence); delivery policy; OQ-103 |
| C-06 | Network access only as the profile permits (Go module proxy and checksum database, Docker Hub pinned `golang` image, go.dev VERSION). No push, no publication. | profile §Working boundaries; mandate (reserved: a push or any publication) |
| C-07 | The files of this task (contract, state, evidence notes, review, outcome) do not contain the OS user name or the home path; they use the markers of A-04. | Q-156 |

## Interface contracts
- `make fuzz`: same name, same variable `FUZZTIME`, same targets and exit codes; one added run option (A-01). Consumers: the regression step `fuzz` of the profile, the checkpoint run of 5 min per target (Q-083), the release session (Q-158).
- `make test-linux`: unchanged, unless OQ-103 selects option (b) of part 2 (then only the printed command line changes, not the run).
- `CLAUDE.md`, `README.md`, the threat model and the profile are documents; no machine consumer except the `docs/` checks of the README (C-03) and `proven-check` (profile).
- No change of C1..C11, of the CLI, of the HTTP API or of the logs.

## Security
- Asset A7 (public repository content): R-06, R-07 remove the local home path with the OS user name from the current files (Q-156). The earlier Git history keeps it (accepted residual, Q-156). The secret checks (gitleaks in the regression step `secrets`) stay passing.
- The threat model revision (R-03) changes no mitigation and no boundary; it states the accepted residuals (T-31, TB-3, A7) for the NFR-08 check before the first public push.
- No untrusted input changes. Fuzzing (R-02) keeps its fail rule.

## Acceptance criteria
| ID | R/C IDs | Setup and action | Expected observable result | Verification / oracle |
|---|---|---|---|---|
| AC-01 | R-01 | Read `CLAUDE.md` at the candidate. | (a) The simulator line gives "2 usage or internal error" (the C8 words). (b) The architecture line does not say that the node has no I/O; it says that the core has no goroutines, no time and no I/O, and that the node uses the clock, the network, the timers and the WAL (and its other C2 ports) only through ports. (c) The rest of both lines keeps its meaning (`git diff` of `CLAUDE.md` changes only these two lines). | `proven-check run` record of `git diff --unified=0 36d949e <candidate> -- CLAUDE.md`; code review against C8, C1 inv. 1, C2, ADR-0002. |
| AC-02 | R-02, C-04 | `make fuzz FUZZTIME=30s` at the candidate (regression step `fuzz`). | (a) Exit 0, no crash, each target of the base runs (the same number of `== fuzz` lines as at the base). (b) Each `go test` line of the target passes the bounded minimize time of A-01 (the printed command or the `Makefile` text). | Regression step record (`proven-check regress`); `Makefile` diff. Oracle: profile §Regression steps; RISK-25. |
| AC-03 | R-02 | Delivery evidence: `FuzzCoreSequence` with `-fuzztime=30s`, three runs without the bound and three runs with the bound of A-01, on the same machine, each from a copy of the committed corpus (the generated cache inputs do not count). | The median of the final `execs` count with the bound is higher than the median without the bound. The delivery records the six final status lines. | Delivery evidence (`evidence-notes`, `proven-check run` records). Oracle: RISK-25 (the stall). |
| AC-04 | R-02 | Mutant F1 (A-05), in a temporary worktree, never committed: a fuzz target with a planted failure for one input form; run the changed `make fuzz FUZZTIME=30s`. | `make fuzz` exits non-zero, the output names the failing target, and Go writes the failing input under `testdata/fuzz/<Target>/` (crash reporting and saving still work with the bound). | Delivery evidence (`evidence-notes`). Oracle: R-02; profile fail rule. |
| AC-05 | R-03 | Read `proven/architecture/threat-model.md` at the candidate. | (a) The header says revision 15, with a change line, the date of the revision, profile r11 and ADR-0001..ADR-0008 accepted (Q-050). (b) T-31 states the RISK-27 residual and the owner acceptance Q-152. (c) An entry under TB-3 states the data-directory deletion or restore case, the README rule as mitigation and the owner acceptance Q-153 (RISK-31). (d) An entry for A7 local paths states the marker replacement and the residuals of Q-156 and OQ-103. (e) No other threat row changes its mitigation, test or status column, except the answer text of R-03. | Code review (a new `proven:reviewer`) against Q-152..Q-156, RISK-27, RISK-31 and the diff of the threat model. |
| AC-06 | R-04 | `proven-check run` record of `git diff --unified=0 36d949e <candidate> -- proven/project.md`. | The only changed line of the profile (other than the records of the coordinator: task sequence status, change history if any) is the ADR-0008 line, which now says accepted (Q-050). A RAT row (revision without material change) names the edit. | Record; code review. |
| AC-07 | R-05, C-03 | `go test ./docs/` at the candidate; `git diff --unified=0 36d949e <candidate> -- README.md`. | (a) Each `docs/` test passes without a change of a test file. (b) The Liveness bullet of "Fault model" points to "Limits" (a link or the section name). (c) The scenario sentence names S-F1..S-F6. (d) The words "for a moment" are not in the README; the new phrase says until when a `get` can answer 404, with no time figure. (e) "Limits" has the RISK-27 statement of R-05 (d). (f) No other README line changes. | Automated (a); records and code review (b)..(f) against OQ-83, RM-R2-01, RM-R2-06, Q-152, RISK-27, NFR-02 words (the Liveness words stay). |
| AC-08 | R-06, R-07, C-07 | `proven-check run` record of `git grep -c -i -E '[/-]Users[/-]'` at the candidate, and of the same command with the OS user name pattern of A-04 given by the coordinator in a form that the record does not keep (for example a character class that does not spell the name). | No tracked file has a match outside the exclusion list of R-07 (after OQ-103). | Record (`evidence.json`); the code reviewer reads it. Oracle: Q-156, R-07. |
| AC-09 | R-06 | `git diff --stat --numstat 36d949e <candidate> -- proven/` and a word diff of the changed files of R-06. | Each changed line of R-06 differs only by the replacement of the path prefix with the marker of A-04 (no other byte). | Record; code review (sample of 10 files and each file with more than 20 replacements). |
| AC-10 | C-01, C-02, C-04 | `proven-check run` record of `git diff --name-status --no-renames 36d949e <candidate> -- . ':!proven'`. | The list is a subset of `M CLAUDE.md`, `M Makefile`, `M README.md`. No `.go` file. | Record. Oracle: C-01, C-02, Q-158. |
| AC-11 | C-05, all | Full regression run before `done` (`proven-check regress pre-push-maint`, all steps of the profile §Regression steps), and `proven-check project` at the candidate. | Each step passes. `proven-check project` gives no failure that the base did not give (in particular no `evidence.log` failure, unless OQ-103 selects otherwise and records it). | Regression records; `proven-check project` output compared with the base output. |

## Verification and regression obligations
- Automated: AC-02 (regression step `fuzz`), AC-07 (a), AC-11 (full regression run, no reduced gate; Q-038).
- Records through `proven-check run`: AC-01, AC-06, AC-08, AC-09, AC-10.
- Delivery evidence: AC-03 (exec counts), AC-04 (mutant F1).
- Review: AC-01, AC-05, AC-06, AC-07 (b)..(f), AC-09 by a new `proven:reviewer` (Opus).
- Not available in the factory: a view of the README in the GitHub renderer; the owner reads the README after this task (OQ-83).
- The release session repeats the release run on the new commit (OQ-102) and checks the Q-158 condition; this task does not do the release run.

## Delegated choices and preferences
- Delegated (implementer, inside R-01 and R-05): the exact words of the two `CLAUDE.md` lines and of the README points.
- Delegated: the form of the `Makefile` option (for example a variable `FUZZMINIMIZETIME` with the A-01 default that a caller can override).
- Preference: the threat model entries use the table form of the current rows.

## Risks, assumptions and open questions
Risks:
- RISK-25 (open; reduce): R-02 is the response. The task closes it if AC-02..AC-04 pass.
- RISK-27, RISK-31 (accepted by the owner, Q-152, Q-153): R-03, R-05 (d) state the residuals.
- RISK-06 (residual for the TZ stays with OQ-23, Q-156).
- RISK-45 (new; this session): the home-path replacement (Q-156) conflicts with the recorded evidence of the done tasks and with the files that later sessions write. Response: parks for the owner (OQ-103).

Open questions (block `ready`):
- OQ-103 (owner; personal data and evidence integrity): see R-07 and `proven/owner-queue.md`. Effect: the scope of R-06, AC-08, C-05, the `test-linux` recipe, and a carried check to the release session.

Proposed assumptions (not in effect while the contract is a draft; RAT rows are written when the contract is issued):
| ID | Assumption | Alternatives and reason |
|---|---|---|
| A-01 | `make fuzz` passes `-fuzzminimizetime=10s` to each target (one bound for all targets, a `make` variable that a caller can override). | Alternatives: `0` (no minimization: a crash input is saved but not minimized, RISK-25 question "without a loss of crash minimization"); the bound only for `FuzzCoreSequence` (a list to keep current when targets change); 5 s (less minimization of crash inputs); keep 60 s (RISK-25 stays). Reason: a threshold in the limits of the security baseline (standing delegation); one third of a 30 s step at most for one minimization; crash inputs are still minimized for up to 10 s and always saved; easy to change back. |
| A-02 | The TB-3 text of R-03 (b) is a new threat row (the next free `T-` ID) under TB-3, not a change of T-14..T-17. | Alternatives: add the text to T-15 (double signature after a crash; a different cause, a crash and not an operator action); text in the TB-3 boundary row (the boundary table has no residual column). Reason: keeps the reviewed rows; one row for one cause; easy to change back. |
| A-03 | The A7 text of R-03 (c) is a new threat row (the next free `T-` ID) for information disclosure of local paths in published files. | Alternatives: text in the A7 asset row (the asset table has no mitigation column); text in T-25 (Git checks before the first push; a different item). Reason: as A-02. |
| A-04 | Markers: the slash form of the home folder (`/Users/<user>`) becomes `~`; the dash form that Claude Code uses in project folder names (`-Users-<user>`) becomes `-HOME`. No other text changes. | Alternatives: `<home>` (angle brackets can be read as Markdown or HTML); `$HOME` (looks like a shell command that expands); remove the full path (loses which file a record names). Reason: `~` is the usual notation for the home folder and keeps the paths readable; the dash form keeps its structure; easy to change back (Git). |
| A-05 | Mutant F1 of AC-04 (verification method only, never committed). | Alternatives: no mutant check. Reason: shows that the bound does not stop crash reporting and saving. |

## Stop and resource limits
- Park for the owner (owner queue, plan `parked`): OQ-103 (now); any README text outside R-05; any change of a `.go` file or of a frozen contract; any change of the meaning of a threat row other than R-03.
- `blocked`: a regression step fails again without new evidence and the cause is not this task.
- Any change outside §Scope needs a contract revision.

## Approval
None. Draft r1 (factory issue session, 2026-12-14). It cannot be approved under the issue rule while OQ-103 is open. After the owner answer, the next factory issue session writes r2 with the final R-07, AC-08 and C-05, the RAT rows of A-01..A-05, and the contract review.

## Change history
- r1 — draft (factory issue session, 2026-12-14): from the plan row (OQ-100, Q-157), the owner answers Q-152..Q-158, the plan §Carried checks rows "Maintenance text repair of `CLAUDE.md`" and "README text points", RISK-25, RISK-27, RISK-31, REL-R1-06, REL-R1-11, and the code and documents at `main` 36d949e. Parked: OQ-103 (the home-path replacement conflicts with the recorded evidence logs and with files that later sessions write).
