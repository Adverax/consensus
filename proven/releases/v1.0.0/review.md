# Release review v1.0.0

Reviewer: new `proven:reviewer` (Opus profile; model confirmation: pending (driver)). Read-only. Date: 2026-12-13.
Scope: the release record `proven/releases/v1.0.0.md` (first form), the rollback plan, `Dockerfile` and `docker-compose.yml`, the evidence folder, the threat model r14 (sampling check), the risk list, the register reconciliation Q-147.
Candidate: code `main` 448c3672edf3d83c6cca288cfa04bfa833937e6c.

## Round 1 — verdict CHANGES_REQUIRED (0 blocker, 6 major, 2 minor, 3 notes)

| ID | Severity | Finding (short) | Disposition (coordinator) |
|---|---|---|---|
| REL-R1-01 | major | The record names OQ-92..OQ-100, but the queue and the outcome file did not have them yet. | Fixed: rows OQ-92..OQ-101 added in `proven/owner-queue.md`; `proven/releases/v1.0.0.outcome.json` written. |
| REL-R1-02 | major | The rollback "delete the tag" does not work for a public Go module: proxy.golang.org and sum.golang.org keep `v1.0.0` for all time; a moved tag gives checksum errors. | Fixed: the record rollback plan now says: never move or use `v1.0.0` again; withdraw with v1.0.1 and `retract v1.0.0` in go.mod; forks, clones and the proxy cannot be recalled; check the full history before the push. The rollback rehearsal row is labeled "demo stack only". |
| REL-R1-03 | major | "All baseline checks pass" is not correct: the 5-minute fuzzing per target (Q-083) did not run on 448c367. | Fixed in the text. The long fuzzing stays a missing item (OQ-101): by Q-083 it runs outside the factory sessions. The gate stays open until it passes. |
| REL-R1-04 | major | The built binaries in `evidence/artifact/` were not ignored; a commit of the records could publish them (also `byznode`). | Fixed: `evidence/artifact/.gitignore` keeps all files except `*.iid` out of Git; `git status` confirms. Hashes stay in `sha256.txt`. |
| REL-R1-05 | major | The fresh race run log had no command, commit or exit code; `summary.md` said no `-count=1` run was made. | Fixed: new run `step4c-test-race-count1.log` with the command, `git rev-parse HEAD` (448c367), `git status --porcelain`, start and end time and `exit: 0` (20 packages ok, 4 min 38 s). `step4b` stays as an earlier run without a header. Not recorded through `proven-check run`, because that command needs a task ID. |
| REL-R1-06 | major | Threat model check: (a) RISK-27 and RISK-31 residuals are not in T-31 and TB-3 text; (b) asset A7 "local paths": the home path with the OS user name occurs about 1,349 times in 120 files under `proven/`, which Q-017 publishes; no threat entry or residual; (c) T-25 "Git checks before the first push" has no evidence; (d) the header is stale (ADRs "proposed", profile r2). | (c) done: `git log --all --oneline -- docs/source/tz-bft-consensus.md` gives no commit; the file is ignored (`.gitignore:2`). (b) is a publication and personal data question: owner decision OQ-99. (a) and (d): threat model revision r15 is a missing item of the maintenance task OQ-100; it is not made in this release session. |
| REL-R1-07 | minor | The record omits that three tasks also fail `done.regression`. | Fixed in the record: these tasks were done before the check baseline (profile "Check baseline:" line), and `proven-check project` passes. |
| REL-R1-08 | minor | NFR-02: the liveness oracle is `checked` in 200 of 1000 seeds and in 0 of 400 `byzantine` and `named` seeds; liveness with a Byzantine validator rests on the named-scenario targets and the demo. | Fixed: the NFR-02 row and the RISK-37 history state this coverage. |
| REL-R1-09 | note | The "not applicable" items and the artifact identity choice are correct. | No change. |
| REL-R1-10 | note | Optional hardening: containers run as root in `scratch`, no `cap_drop: [ALL]`. | No change in v1 (not required by the threat model); listed for the maintenance task. |
| REL-R1-11 | note | RISK-06 residual acceptance is for the owner, but only OQ-23 refers to it; profile line 290 still says ADR-0008 "proposed (OQ-28)". | RISK-06 residual added to the owner row OQ-99. The profile line is a text repair for the next profile revision (maintenance task OQ-100). |

No second round: the findings are fixed in the records, or they are missing items that the release record lists. The go decision is not possible before the missing items close.

## Second release session (2026-12-14), release code commit `main` 9a9c961

Scope: the second release record, the evidence folder `evidence/r2/`, the rollback plan, `Dockerfile` and `docker-compose.yml`, threat model r16 (NFR-08 check), the risk register, the owner queue, the ratification list, the plan, the name step of the driver records. Reviewers: new `proven:reviewer` agents (Opus profile; model confirmation: pending (driver)), read-only. They could not run Git; they checked the saved raw outputs.

### Round 2 — verdict CHANGES_REQUIRED (0 blocker, 4 major, 4 minor, 2 notes)

| ID | Severity | Finding (short) | Disposition (coordinator) |
|---|---|---|---|
| REL-R2-01 | major | The record and OQ-102 let the owner tag 9a9c961, whose `proven/factory/` files still have the user name. | Fixed: the record (§Production) and OQ-102 say: do not tag 9a9c961; tag the last `main` commit after the name checks, with an empty code diff to 9a9c961. |
| REL-R2-02 | major | Shortened forms (`/Users/` + first letters) left in the driver records; the full-name check does not find them. | Fixed: 6 forms replaced with `~`; generic check saved (`name-checks.txt` §2, §3); the owner check of OQ-102 names the generic form. Follow-up REL-R3-01. |
| REL-R2-03 | major | No evidence that the owner-approved README, public TZ and design doc are unchanged at the release commit. | Fixed: `gate-checks.txt` §4, the three blobs equal Q-167, Q-168, Q-142. |
| REL-R2-04 | major | Gate claims without saved raw output. | Fixed: `gate-checks.txt` §1–§7 and `proven-check.txt`. |
| REL-R2-05 | minor | No proof that the name edit changed only name forms, nor JSON validity. | Fixed: `name-checks.txt` §4 (65/65 valid) and §5 (word-diff counts). |
| REL-R2-06 | minor | Threat model: T-30 lacks the RISK-33 residual; header "draft"; all statuses open; T-25 evidence; T-24 names CI. | T-30 fixed in r16 (RAT-226); T-25 check `gate-checks.txt` §5; the other items are known items for the next revision (r16 change history). |
| REL-R2-07 | minor | Stale records (plan row, risks date, profile threat-model line, outcome file, summary status). | Fixed, except the profile line: a known item for the next profile revision (release record §Gate). The outcome file is written at the end of the session. |
| REL-R2-08 | minor | Push steps and author identities. | Fixed: record §Production steps 1–4 and OQ-102. |
| REL-R2-09 | note | Retraction limits. | Fixed: record rollback step 4. |
| REL-R2-10 | note | Runs also read the nested worktrees `bin/dsw/`. | Known item; removal is OQ-112. |

### Round 3 (repairs of round 2; NFR-08 threat model check on revision 16) — verdict CHANGES_REQUIRED (0 blocker, 2 major, 4 minor, 1 note)

| ID | Severity | Finding (short) | Disposition (coordinator) |
|---|---|---|---|
| REL-R3-01 | major | A name cut to its first 10 letters, without `/Users/`, stays in `denials.md` and one session file. | Fixed: both replaced with `<user>`; check with the first 5 letters saved (`name-checks.txt` §3b); JSON check repeated. |
| REL-R3-02 | major | The owner check before the push cannot find such a form. | Fixed: OQ-102, record §Production step 2 and T-35 check text name the 5-letter search (RAT-226 text). |
| REL-R3-03 | minor | `review.md` had only round 1. | Fixed: this section. |
| REL-R3-04 | minor | Profile threat-model line stale, not listed. | Listed as a known item in the record §Gate. |
| REL-R3-05 | minor | No raw word-diff output. | Fixed: `name-checks.txt` §5. |
| REL-R3-06 | minor | Production step 4 could tag the commit before a correction. | Fixed: step 4 tags the last commit after step 2. |
| REL-R3-07 | note | Evidence headings did not match the commands. | Fixed: `gate-checks.txt` §2b, §4, §7 and `summary.md` §Rollback. |

NFR-08 threat model check (round 3 on r16): T-31, T-34 agree with Q-152, Q-153 and the README limits; RISK-34 is in T-08, T-13, T-32 and the README; T-30 has the RISK-33 residual (Q-154); T-35 has the Q-171 residuals and the open item OQ-113. The reviewer found the left known items acceptable for the gate; OQ-113 and OQ-114 are owner items before the go decision.
The round-3 repairs went to a narrow round 4 (below).

### Round 4 (narrow: personal-data repairs) — verdict PASS (0 blocker, 0 major, 1 minor, 3 notes)

| ID | Severity | Finding (short) | Disposition (coordinator) |
|---|---|---|---|
| REL-R4-01 | minor | The owner checks do not find a name cut from the start or the second part alone (no such form found now). | Fixed: OQ-102, record §Production step 2 and T-35 add the search with the last 5 letters. |
| REL-R4-02 | note | The 5-letter search also matches the records that quote the test name `TestAC10_ProposalFromANonProposer…`. | Stated in OQ-102. |
| REL-R4-03 | note | `name-checks.txt` covers tracked files; the new untracked records were checked by the reviewer by hand. | The owner check before the push runs on the committed tree (OQ-102). |
| REL-R4-04 | note | Commit messages are not searched. | Coordinator check: `git log --format=%B main` gives 0 matches for the full name, the first 5 and the last 5 letters; OQ-102 adds this search. |

## Third release session (2026-12-14), release code commit `main` ec7bed5 (old 9a9c961, same tree; identity rewrite Q-179)

### Round 5 (new `proven:reviewer`, Opus: identity rewrite, r3 evidence, release record) — verdict CHANGES_REQUIRED (0 blocker, 2 major, 5 minor, 2 notes)

| ID | Severity | Finding (short) | Disposition (coordinator) |
|---|---|---|---|
| REL-R5-01 | major | The push plan does not say how the rewritten `main` gets into the owner repository; its `main` still has the old commits (Q-172 fast-forward before the rewrite); a pull or merge publishes 452 old commits; a correction commit there can use the global non-public identity. | Fixed: record §Production step 0 (noreply identity in the owner repository; replace `main` with `git fetch` + `git reset --hard FETCH_HEAD`, no merge), step 3 stop on any other identity, step 4 no `--force`, stop on a rejected fast-forward; same in OQ-102; `name-checks.txt` §8 note on §5c. |
| REL-R5-02 | major | The threat model has no threat for commit author and committer metadata; the NFR-08 check on r16 is older than Q-179. | Fixed: threat model r17 adds T-36 (RAT-227, pending; OQ-116); NFR-08 check on r17 in round 6. |
| REL-R5-03 | minor | `identity-rewrite.md` says `git log --all` shows only public identities; the archive refs reach 452 old commits. | Fixed: correction paragraph added (the original text stays). |
| REL-R5-04 | minor | The coordinator's post-run rollback check looked at the project `consensus`, not the test project `consensus-smoke-<n>`. | Fixed: the record cites step (h) of `TestComposeSmoke` (`e2e/compose_test.go:503-507`); new check `docker volume ls -q --filter name=consensus-smoke` → 0. |
| REL-R5-05 | minor | The step logs have no commit, status or exit header (as REL-R1-05). | Recorded as a known gap in the record and `summary.md` (driver denials); the link rests on the clean worktree and the binary stamps. |
| REL-R5-06 | minor | No search with the last 5 letters in the r3 evidence. | Fixed: `name-checks.txt` §8 (27 files + the public name in `identity-rewrite.md`; commit messages 0). |
| REL-R5-07 | minor | RISK-45 and RISK-46 rows are stale. | Fixed: both rows updated (Q-177, Q-179, T-36, r3 run). |
| REL-R5-08 | note | gitleaks 1096 commits vs 1166 in `--all`. | `git rev-list --all --no-merges` = 1098; difference of 2 not explained; stated in the record. |
| REL-R5-09 | note | The rollback plan does not cover a wrong push (GitHub keeps pushed commits). | Fixed: rollback plan item 4. |

### Round 6 (new `proven:reviewer`, Opus: round-5 dispositions and the NFR-08 check on threat model r17) — verdict CHANGES_REQUIRED (0 blocker, 1 major, 4 minor, 2 notes)

| ID | Severity | Finding (short) | Disposition (coordinator) |
|---|---|---|---|
| REL-R6-01 | major | The name correction (`bin/relname`, ignored) cannot run in the owner repository; a correction there is lost at a later reset; the order of fetch and driver commit is not stated. | Fixed: record §Production split into A (all checks and corrections in the clone, after the driver commit) and B (owner repository: check and push only; a finding goes back to A); OQ-102 the same. |
| REL-R6-02 | minor | Step 0 has no safe order (status, branch, backup, FETCH_HEAD check, lost work, remote state). | Fixed: steps B.1–B.8 (clean status, `git switch main`, backup branch `pre-v1-backup`, old commits only from `commit-map.txt`, FETCH_HEAD = clone `main`, reset, noreply config, `git ls-remote origin`, tag, push); optional GitHub e-mail push block. |
| REL-R6-03 | minor | T-36 checks commit metadata only, not file content, for the old e-mail. | Fixed: T-36 check column, step A.2 and OQ-102 add the old e-mail search; coordinator check: 0 tracked files and 0 commit messages hold its domain. |
| REL-R6-04 | minor | Q-180 item (4) contradicts item (6). | Fixed: item (4) corrected (new entries are append-only; Q-180 is an entry of this session, not yet committed). |
| REL-R6-05 | minor | T-35 sentence fragment. | Fixed in r17. |
| REL-R6-06 | note | A7 text does not name identities or the user name. | Fixed in r17 (text only; same asset). |
| REL-R6-07 | note | `commit-map.txt` publishes the old commit IDs (no identity unless pushed). | Accepted: the rollback plan item 4 covers a wrong push. |

Reviewer limit: the driver denied a read of the owner repository; the state of the owner repository and of GitHub is not in the evidence. Steps B.3 and B.7 make the owner check it.

### Round 7 (new `proven:reviewer`, Opus, narrow: publication steps A and B, OQ-102, threat model r17, round-6 dispositions) — verdict PASS (0 blocker, 0 major, 3 minor, 3 notes)

| ID | Severity | Finding (short) | Disposition (coordinator) |
|---|---|---|---|
| REL-R7-01 | minor | `cd bin/relname && go run . apply <files>` fails: the tool opens paths relative to its own folder. | Fixed: `(cd bin/relname && go run . apply ../../<file> ...)` in the record A.2 and OQ-102. |
| REL-R7-02 | minor | OQ-102 does not agree with B.3 and B.6 (no map path, no root exception; no "correct in the clone" rule). | Fixed: OQ-102 copies the B.3 and B.6 rules. |
| REL-R7-03 | minor | B.3 has no command; B.7 forgets the `HEAD` line of `git ls-remote`; "another commit of this history" is not clear. | Fixed: B.3 command (`cut` of the map, `git rev-list pre-v1-backup | grep -v -x -F -f`), expected one line (root); B.7 allows `HEAD` and uses `git merge-base --is-ancestor`. |
| REL-R7-04 | note | No check rule for later pushes. | Fixed: record step B and OQ-102 say to repeat the checks of A before each later push. |
| REL-R7-05 | note | T-36 abuse cases do not name the backup branch `pre-v1-backup`. | Fixed in r17 (text; same threat). |
| REL-R7-06 | note | Q-180 names threat model r16. | Fixed: r17 (entry of this session, not yet committed). |

NFR-08 (round 7): threat model r17 agrees with RAT-227, OQ-116 and the record; satisfied for the first public push when the owner ratifies RAT-227.
