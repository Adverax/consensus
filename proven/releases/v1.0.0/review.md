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
