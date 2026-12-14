# Review: pre-push-maint

## Contract review round 1 (goal r1, draft)
Reviewer: new `proven:reviewer` (Opus), factory issue session, 2026-12-14. Subject: `goal.md` r1 at `main` 36d949e plus the session records (OQ-103, RISK-45, X-01). Method: trace check of input contract 5.4 items 2–5; facts read in the working tree (the reviewer could not run Git).
Verdict: CHANGES_REQUIRED (PPM-C-01, PPM-C-02, PPM-C-03 major). The contract stays `draft`; the task is parked on OQ-103 in any case.
Park decision: confirmed. OQ-103 is an owner item (option (1) narrows Q-156 for personal data; option (2) needs a waiver; both reserved). Nothing else in the contract must park. Parking the whole task is correct, because Q-157 asks for one task.

| ID | Severity | Location | Finding | Remedy | Status |
|---|---|---|---|---|---|
| PPM-C-01 | major | §Interface contracts; OQ-103 | The contract gives the `test-linux` print change to part 2 option (b); OQ-103 gives it to (a) ((b) is "no `Makefile` change"). | Use the OQ-103 labels; make R-07, C-05 and the scope agree. | resolved in r2 |
| PPM-C-02 | major | AC-08; C-07 | The generic pattern `[/-]Users[/-]` also matches files without the user name (`docs/readme_test.go`, `docs/designdoc_test.go`, design-doc mutant notes, goal.md); a character class still spells the name in the record. | Separate oracles: the generic pattern against a fixed allow-list; the name through `sh -c 'git grep -c -i -F "$(id -un)" <candidate>'` (or a pattern file outside the repository), record counts only. | open → r2 |
| PPM-C-03 | major | R-02 ("most of its step"); AC-03 | No AC checks "most"; the fuzz cache confounds the order of runs; final `execs` is not the RISK-25 measure; 3 against 3 "higher" is weak. | Measure progress seconds (status lines where `execs` increases) with a stated minimum, or remove "most"; clear the fuzz cache before each run; alternate the runs. | open → r2 |
| PPM-C-04 | minor | AC-04, A-05 | A planted failure that the seed corpus hits writes no new file. | The failing input is not in `testdata/` or the seeds; record the minimization line and the new file. | open → r2 |
| PPM-C-05 | minor | R-03 (b), (c); A-02, A-03 | New rows lack boundary, check and status; T-26 (TB-7, local paths) is not listed as an alternative; the task does not do the NFR-08 check that it cites. | Give the values; add T-26; say who does the NFR-08 check. | open → r2 |
| PPM-C-06 | minor | R-03 last sentence | The RISK-33/RISK-34 exception is outside Q-157 (c); no such text at base. | Remove it or say "none at base". | open → r2 |
| PPM-C-07 | minor | R-01, AC-01 | No profile or `T-` item cited. | Also cite the accepted architecture baseline (profile line 209). | open → r2 |
| PPM-C-08 | minor | C-03; R-05 | The README has eight level-2 sections (six checked); "only the lines of R-05" forbids the rewrap that new words cause. | Correct the count; permit the change of the paragraph or bullet that holds each point. | open → r2 |
| PPM-C-09 | minor | AC-09 | A sample of 10 files is weak; a full mechanical check is easy. | For each changed file, base with the A-04 substitution equals the candidate; name through `$(id -un)`. | open → r2 |
| PPM-C-10 | minor | §Approval; R-03 | No RAT row for threat model r15 (earlier revisions have one). | Add a RAT row in r2. | open → r2 |
| PPM-C-11 | minor | Baseline; OQ-103 fact 1 | Other files with the path claim to be exact command output (for example `kv-app/review-diff.patch`, mutant logs, identity manifests); a replacement makes them differ from the named command (no recorded hash found). | List them in R-06, or tell the owner in OQ-103. | done in this session: OQ-103 names them |
| PPM-C-12 | note | R-06 against R-07 (2) | Unclear who changes the current `proven/factory/sessions/*.json` and `denials.md` now. | One owner in r2. | open → r2 |
| PPM-C-13 | note | AC-08 | No tree named. | `git grep … <candidate>`. | open → r2 |
| PPM-C-14 | note | Baseline | `fuzz` recipe at lines 85–90; C2 list leaves out `Signer`; give the command for "1500" (`git grep -o -i <name> \| wc -l` at 36d949e; the reviewer counted 1354 lines with ripgrep, REL-R1-06 about 1349: lines, not occurrences). | Correct the text. | open → r2 |
| PPM-C-15 | note | R-04 | Profile security baseline fuzzing row (line 146) will not show the new option. | State it as an accepted gap in R-04 (or a RAT revision row). | open → r2 |

Assumptions: A-01 inside the standing delegation for security-baseline thresholds, acceptable; A-02, A-03 acceptable (A-03 also needs PPM-C-05); A-04 acceptable (`~` can also expand in a shell; the reason against `$HOME` applies to it too); A-05 acceptable.
Resolution in r2: all round 1 findings resolved (round 2 and round 3 confirm; PPM-C-02, -03, -09, -10 with follow-up findings of round 2).

## Contract review round 2 (goal r2, first text)
Reviewer: new `proven:reviewer` (Opus), factory issue session, 2026-12-14. Subject: `goal.md` r2 (first text) at `main` c7f3841. Method: trace check of input contract 5.4 items 2–5; facts read in the working tree (no Git).
Verdict: CHANGES_REQUIRED (PPM-C2-01 major). The 25th recorded log handling (no change; owner row OQ-108; decide-by the go decision) obeys 5.4 item 4; no park needed, if the OQ-108 row exists.

| ID | Severity | Location | Finding | Remedy | Status |
|---|---|---|---|---|---|
| PPM-C2-01 | major | R-06 (3), carried check, A-03/T-35, AC-08 | Driver records hold the user name alone (outside a home path); the Q-164 release step ("the path") and the owner's generic check miss it; the name would be published. | Release step and T-35 cover the name in any form; AC-08 counts per driver record; tell the owner. | resolved (A-06, R-06 (3), A-03, AC-08 (b), OQ-108) |
| PPM-C2-02 | minor | AC-08 (a) | "Exactly the exclusions" is false (some session files have no match). | Subset, incl. all 25 logs with the same counts. | resolved |
| PPM-C2-03 | minor | AC-09, C-07 | No method; a substitution in the command puts the name in the record. | `sed -f` script or helper in `bin/`. | resolved (follow-up PPM-C3-01) |
| PPM-C2-04 | minor | AC-03 (a) | Consecutive minimizations can exceed bound + 6 s. | bound × k + 6 s. | resolved |
| PPM-C2-05 | minor | Open questions, X-02 | OQ-108 and X-02 not written; R-06 (2) conflicts with C-05. | Write the rows; release session under a waiver. | resolved |
| PPM-C2-06 | minor | R-03 (a) | T-31 residual leaves out two RISK-27 parts. | Add them. | resolved |
| PPM-C2-07 | minor | AC-08, C-07 | No name check after the task records. | Check at the last task commit. | resolved (AC-13; follow-up PPM-C3-03) |
| PPM-C2-08 | note | AC-04 | A late target makes the mutant run long. | Early target. | resolved |
| PPM-C2-09 | note | Outcome; R-07 | "most" still in the outcome; R-07 sources. | Remove; add A7, NFR-09. | resolved |
| PPM-C2-10 | note | A-02 | T-16 alternative missing. | Add it. | resolved |

## Contract review round 3 (goal r2, final text)
Reviewer: new `proven:reviewer` (Opus), factory issue session, 2026-12-14. Subject: `goal.md` r2 at `main` c7f3841 plus OQ-108. Method: trace check of input contract 5.4 items 2–5; facts read in the working tree (no Git).
Verdict: PASS (no blocker, no major). Trace: each R and AC cites an approved profile item, a `T-` item or an owner answer; no added scope. A-06 permitted (it publishes less, in the direction of Q-156; the owner can reject it in OQ-108 before the push; the reviewer notes that a literal reading of "can change personal data" would park it). Keeping the 25th log unchanged is permitted (status quo; both options stay with the owner). "Architecture changes: none" correct. All PPM-C2 findings resolved.

| ID | Severity | Location | Finding | Remedy | Status |
|---|---|---|---|---|---|
| PPM-C3-01 | minor | AC-09; AC-12 | A `.go` helper directly in `bin/` is in the root module; `./...` and `make test-linux` build it. | Own `go.mod` in a subfolder of `bin/`, or `sed -f`. | done in r2 |
| PPM-C3-02 | minor | AC-03 (b) | Cache growth favours the runs with the bound. | (b) counts only with the same baseline count in all six runs. | done in r2 |
| PPM-C3-03 | minor | AC-13 | The AC-13 record and `outcome.json` come after the checked commit. | Check the commit with all records except these two; they hold only paths and counts. | done in r2 |
| PPM-C3-04 | minor | Carried checks; R-03 (c) | No step updates T-35 after OQ-108. | Add it to the carried release step. | done in r2 |
| PPM-C3-05 | note | OQ-108 | Driver records of the last session come after the release step. | Tell the owner. | done (OQ-108 text) |
| PPM-C3-06 | note | R-06 | "In any form" unclear. | Define as the login name, case-insensitive. | done in r2 |

## Code review round 1
Type: integrated implementation
Reviewer/profile and confirmed model: new `proven:reviewer` (Opus), factory delivery session, 2026-12-14; model confirmation pending (driver).
Contract revision and source identity: `goal.md` r2 (mandate r11, issue rule); profile r11; threat model r14 (base) and r15 (candidate); contracts C1 inv. 1, C2, C8; ADR-0002, ADR-0008 (accepted, Q-050).
Baseline / candidate identity: base c7f3841; candidate 464512f (tree 60c656e); HEAD 851a191 (later commits change only `proven/`). The reviewer read the files in place and the clerk package `review-evidence/round1/`; it did not run Git (read-only tools); it accepted the coordinator Git facts (db32424 = 53 files; no recorded log changed; 3 paths outside `proven/`).
Scope and inspected evidence: `CLAUDE.md`, `Makefile`, `README.md`; threat model header, T-31, T-34, T-35 and neighbour rows; profile lines 241, 292 (`AC06.log`); RAT-215..RAT-222; OQ-83, OQ-108, OQ-109; Q-152..Q-166; RISK-25, -27, -31, -34, -45; ADR-0002, ADR-0008; `docs/readme_test.go`; code checked against the README claims (`internal/transport/transport.go` 339–409, `internal/api/api.go`, `docker-compose.yml`); logs AC01, AC06, AC07, AC08a, AC08c, AC09, AC03-1..6 (each run calculated again), REG.fuzz, REG.test-linux; notes AC-03, AC-04; helper `bin/ppm/r06/main.go`; own name scans (counts only).
Verdict: INSUFFICIENT_EVIDENCE (PPM-R1-01 major: no stored `proven-check project` comparison for AC-12).
Long checks pending: none (all nine regression steps on 464512f).
Architecture changes conformance: section `none`; the diff agrees (documents, one `make fuzz` option, the printed `test-linux` form); no boundary or asset added in r15.
Interface contract conformance: `make fuzz` conforms (same name, `FUZZTIME`, 19 targets, fail rule; one option `-fuzzminimizetime=$(FUZZMINIMIZETIME)`, default 10s). `make test-linux` conforms (only the `-v` source string). C1..C11, CLI, HTTP API, logs unchanged (AC10). `CLAUDE.md` lines 15, 22 agree with C8, C1 inv. 1, C2, ADR-0002. Profile: only the ADR-0008 line and the coordinator status line.
Security and test adequacy: AC-05 (a)..(e) hold; T-34 agrees with A-02, T-35 with A-03. Static, vuln, secrets exit 0; no suppression. R-06 helper method sound (53/53 equal; 117 = 53 + 64). AC-03 (a), (b) shown (recalculated). AC-04 agrees. ASVS not applicable (Q-022).
Minimality assessment: necessary and minimal; two small README additions beyond the literal request (PPM-R1-02, PPM-R1-08).

| ID | Severity | Location | Finding | Remedy | Disposition |
|---|---|---|---|---|---|
| PPM-R1-01 | major | AC-12, C-05; `state.md` | Only an author line gives the `proven-check project` result; no stored base and candidate output to compare. | Store both outputs and compare. | accepted; a raw `proven-check run` log is not possible: the output prints absolute paths with the user name (C-07). Remedy: the coordinator writes `evidence-notes/AC-12-project.md` with the summary lines and the warning lists by check ID and relative path, at the base and at the final candidate. Verify in round 2. |
| PPM-R1-02 | minor | `README.md:38-40` | "A node limits its inbound connections …" drops "TCP runtime" and "while it holds them"; the simulated node has no such limit. | Qualify the sentence. | accepted; fix in the candidate (W3). |
| PPM-R1-03 | minor | threat model T-31 | "The README "Limits" states this residual" overstates: the README states a part. | Say "a part of this residual". | accepted; coordinator fixed T-31. |
| PPM-R1-04 | note | T-35 check column | The Q-164 owner check uses the generic form, which does not find the name alone. | Carried T-35 update after OQ-108. | carried to the release session (plan §Carried checks, with OQ-108). |
| PPM-R1-05 | note | T-34 check | `TestReadme_Limits` checks only the words "data directory"; the rule words are not protected. C-03 freezes the test files. | Record as a residual. | accepted; T-34 states the limit of its check. No test change (C-03). |
| PPM-R1-06 | note | `README.md:255-256` | "peer port" is not defined in the README. | "peer (P2P) port" or similar. | accepted; fix (W3). |
| PPM-R1-07 | note | `README.md:169` | Line of about 95 characters. | Rewrap (C-03 permits). | accepted; fix (W3). |
| PPM-R1-08 | note | `README.md:190-191` | Parenthetical "(the names are in the commands below)" is an added claim; the table comes first. | Delete the parenthetical. | accepted; fix (W3). |
| PPM-R1-09 | note | `owner-queue.md:3`, `state.md`, `project.md:241` | Stale record lines (queue header, OQ-109 range in state, task sequence status). | Update. | accepted; coordinator fixed. |
| PPM-R1-10 | note | `Makefile:89` | The echo line does not print the minimize bound. | Optional print. | no change: AC-02 (b) is met by the `Makefile` text; a change of the printed line is outside R-02; recorded. |
| PPM-R1-11 | note | AC-04 | The run does not show a crash minimization that the bound stops. | Optional slow-failure mutant. | no change: AC-04 as the contract states it passed; Go saves the input before minimization; recorded as low residual. |
| PPM-R1-12 | note | `Makefile:164` | `$(pwd)` is the logical path; `$(CURDIR)` was the physical path. | Optional `pwd -P`. | no change: same directory; `REG.test-linux` passed; recorded. |
| PPM-R1-13 | note | `AC-03.md` | The first set of six runs has only a summary. | Keep or locate the logs. | no change: the first-set records were replaced by the re-runs with the same IDs (the note states it); the second set meets AC-03. |
| PPM-R1-14 | note | `CLAUDE.md:22`; T-31, T-35 | "its other C2 ports only through ports" repeats; long sentences. | Reword. | accepted for `CLAUDE.md` (W3); the threat model sentences stay (STE applies at the next revision of an approved document; this is a record). |

Residual risks and unverified checks: AC-13 runs at the end of the delivery; `REG.test-race` used cached Go results (no `.go` change; `REG.test-linux` ran with `-count=1`); carried to the release session: OQ-108, the T-35 update (PPM-R1-04), A-06, the NFR-08 check on r15, Q-158.

## Code review round 2
Type: integrated implementation
Reviewer/profile and confirmed model: new `proven:reviewer` (Opus), not in round 1; factory delivery session, 2026-12-14; model confirmation pending (driver). Template of plugin 3.20.0.
Contract revision and source identity: `goal.md` r2; profile r11; threat model r15 (candidate), r14 (base); C1 inv. 1, C2, C8; ADR-0002, ADR-0008.
Baseline / candidate identity: base c7f3841; candidate 97aaeb5 (tree 343950b); previous candidate 464512f. Check items recorded at 4427cff (differs from 97aaeb5 only in `proven/`); BASE on c7f3841. The reviewer compared the working tree with the base worktree `bin/ppm/base` (c7f3841) line by line. Coordinator Git facts after the review (PPM-R2-03): `git diff --stat c7f3841 97aaeb5 -- . ':!proven'` = `CLAUDE.md` 4, `Makefile` 5, `README.md` 15 changed lines (3 files); `git diff --name-only 97aaeb5 HEAD -- . ':!proven'` is empty; `Makefile` is the same at 251c206 (the AC-04 run) and 97aaeb5.
Scope and inspected evidence: round-1 dispositions; `CLAUDE.md`, `Makefile`, `README.md` against the base; code behind the README claims (`internal/transport/transport.go`, `internal/api/api.go`, `internal/app/tx.go`, `docker-compose.yml`, `cmd/node/main.go`, `cmd/consensusctl/main.go`); `docs/readme_test.go`; threat model header, T-26, T-29, T-31..T-35, r15 history; `plan.md` rows 79–81; owner queue; `project.md` row 23; RAT-215..RAT-222; `state.md`; `evidence.json` and all logs (AC-03 recalculated); notes AC-03, AC-04, AC-12-project (checked against the ignored raw outputs); own generic name scans.
Verdict: PASS
Long checks pending: none (all nine regression steps on 97aaeb5, exit 0). AC-13 runs at the final records commit before the done gate.
Architecture changes conformance: section `none`; the diff agrees.
Domain changes conformance: not applicable (the contract has no such section; plugin 3.20.0 permits it).
Interface contract conformance: `make fuzz` and `make test-linux` conform (as round 1); `CLAUDE.md` lines 15, 22 agree with C8, C1 inv. 1, C2, ADR-0002; profile only lines 292 and 241; no `.go` file (AC10).
Security and test adequacy: AC-05 (a)..(e) hold; AC08a 64 files, all exclusions; AC09 53/53; AC11 no match; static, vuln, secrets exit 0, no suppression; AC-03 (a), (b) shown (recalculated: progress 9/18/6/24/9/18 s; longest stall with the bound 6 s); AC-04 shown; ASVS not applicable (Q-022).
Minimality assessment: necessary and minimal; only the four R-05 points changed in the README; the round-1 extras are gone.

| ID | Severity | Location | Finding | Remedy | Disposition |
|---|---|---|---|---|---|
| PPM-R1-01 | major (round 1) | `evidence-notes/AC-12-project.md` | Note verified against the raw outputs: 0 fail at base and candidate; the C-07 reason holds. | — | resolved (verified round 2) |
| PPM-R1-02, -03, -05, -06, -07, -08, -09, -14 | minor / note | README, threat model, records, `CLAUDE.md` | Remedies verified. | — | resolved (verified round 2) |
| PPM-R1-04 | note | `plan.md:81` | Carried release row has the T-35 update and the name check. | — | carried (verified) |
| PPM-R1-10, -12, -13 | note | `Makefile`, `AC-03.md` | No-change dispositions justified; R1-13 superseded by the third AC-03 set. | — | closed |
| PPM-R1-11 | note | `AC-04.md` | No change justified; the round-1 reason "Go saves the input before minimization" is imprecise: Go writes the crash input after the minimization, which the bound stops; the input is still saved. | Correct the reason. | closed; the round-1 reason is corrected here: the input is saved after the minimization ends or its time bound ends. |
| PPM-R2-01 | minor | `AC-12-project.md:5` | The raw outputs are only in the ignored `bin/ppm/`; "not possible" overstates, a masked recorded run is possible in principle. | Record masked runs, or say "not chosen". | accepted: the note now says that a masked run needs `sh -c` and `sed` substitution, which the factory driver denies in this session, and cites the round-2 comparison with the raw outputs; durable raw evidence can come from a later session without the driver if the owner wants it. |
| PPM-R2-02 | note | `AC-12-project.md`; `state.md` | 58 → 61 under 3.19.1 is two `worktree.nested` and one `worktree.stale` (`bin/ppm/base`). | Correct the sentences. | fixed (coordinator) |
| PPM-R2-03 | note | `review-evidence/` | No round-2 identity manifest or Git diff. | Add the facts. | fixed: coordinator Git facts in this round's identity line. |
| PPM-R2-04 | note | `README.md:255` | "Any local process" — in the Docker form also the other containers on the compose network. Follows Q-152; not a candidate defect. | Owner read. | to the owner in OQ-83 (row text updated). |
| PPM-R2-05 | note | `README.md:191` | S-F1..S-F6 not defined in the README; the table uses `sf1`..`sf6`. OQ-83 words. | Owner read. | to the owner in OQ-83 (row text updated). |

Residual risks and unverified checks: AC-13 at the final records commit; model confirmation pending (driver); carried to the release session: OQ-108, A-06, the T-35 update, the NFR-08 check on r15, Q-158; `REG.test-race` used cached Go results (no `.go` change; `REG.test-linux` ran with `-count=1`); the nested worktrees `bin/ppm/base`, `bin/ppm/mut-f1` stay until the owner removes them. No new risk.
