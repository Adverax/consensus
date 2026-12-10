# Task state: walking-skeleton

Status: in-progress
Previous status: ready (Q-059, 2026-12-10)
Last updated: 2026-12-10
Plugin version: 3.15.0
Contract: `goal.md` revision 1, approval/source owner Q-059 (sha256 af726d91…fdb79 before the status change)
Project profile revision / architecture baseline: r3 (Q-051) / accepted (Q-050..Q-053); contracts r11 accepted (Q-060)
Normative input identities: contracts.md r11; ADR-0001 r1, ADR-0002 r4, ADR-0003 r2, ADR-0004 r4, ADR-0005 r10, ADR-0006 r6, ADR-0007 r4, ADR-0008 r2; threat model r9
Base commit: c59b3f9be5 (branch `main`)
Candidate: c1401fde2c43e36925720b473728c71e6d320db7 (round 1 repairs on top of bb20abf; earlier candidate bb20abf)
Machine record: `evidence.json` (written only with `proven-check set` and `proven-check run`)
Candidate identity exclusions: only `proven/` (profile: none added)
Integration checkout/branch: /Users/romanmiakotin/go/src/github.com/adverax/consensus, branch `task/walking-skeleton`
Protected pre-existing changes: `docs/description.md` (owner file, ignored by `.gitignore`, Q-061) — do not touch
Linked risks: RISK-01 open, RISK-08 reduced, RISK-11 open, RISK-12 open, RISK-17 reduced, RISK-18 open

## Model confirmation
| Role | Expected | Actual/confirmed | Verification source |
|---|---|---|---|
| Coordinator | Opus | Opus (claude-opus-5-5) | session runtime metadata (system prompt model ID) |
| Integrator | Sonnet | pending | `proven:integrator` definition `model: sonnet`; no `CLAUDE_CODE_SUBAGENT_MODEL_FORCE`; runtime confirmation pending |
| Reviewer | Opus | pending | `proven:reviewer` definition `model: opus` |
| Clerk | Sonnet | pending | `proven:clerk` definition `model: sonnet` |

## Current design and decisions
- No new architect session: contracts r11 (C1–C4, C6–C10), ADR-0001..0008 and threat model r9 give the design for this task. The only new choice, the start barrier, is RAT-10 (ratified Q-060). No new ADR.
- Go version: latest stable at task start = go1.27.5 (https://go.dev/VERSION?m=text, 2026-12-10); local toolchain go1.27.4 → the `go` directive 1.27.5 makes the go command fetch the 1.27.5 toolchain (ADR-0001: latest stable release).
- Without CI (Q-038): no earlier govulncheck or e2e run exists; at base there is no Go module, so govulncheck has nothing to scan (recorded in BASE). The first runs are on the candidate.

## Interface contracts
`proven/architecture/contracts.md` r11, accepted (Q-060). Frozen by this task: C1, C2, C3, C4 (frame header, Proposal, Vote, Hello), C10. Used in part: C6 (`GET /status`), C7 (`keygen`), C8, C9.

## Work allocation
Sequential (skeleton.md: task 1 is sequential; owner review of the core). One integrator in the integration checkout.
| Slice / acceptance IDs | Dependencies | Owned paths/resources | Expected base / goal rev | Actual checkout/ref | Status |
|---|---|---|---|---|---|
| S1 build, codecs, tools: AC-01..AC-05, AC-10 | — | all non-`proven/` paths | c59b3f9 / r1 | task/walking-skeleton @ 60be770 | done (worker checks green; contracts r12 from its ambiguity list, RAT-11) |
| S2 core, node, sim: AC-06..AC-09, AC-15 (part) | S1 | same | S1 commit / r1 | task/walking-skeleton @ 376eef8 (32f588b, e3eabc1, 376eef8) | done (worker checks green). Coordinator corrections: the first version buffered up to 16 future heights (outside frozen C2) → C2 steps 5/6 exactly (h+1 buffer, M = 4; h+2 discarded and counted); 0 of 21000 seeds fail, 0 h+2 discards. Algorithm 1 line IDs corrected against arXiv:1807.04938v3. Measured (worker, not yet recorded evidence): quick 100 seeds -race 2.3 s; full 1000 seeds 1.7 s; 267 events/seed at 10 heights |
| S3 runtime, TCP, API, demo, Docker, fs check: AC-11..AC-14, AC-17 | S2 | same; local ports, Docker | S2 commit / r1 | task/walking-skeleton | pending |

## Evidence
| AC / contract / security / regression ID | Evidence ID | Command/check + environment | Result / exit | Observation or evidence path |
|---|---|---|---|---|
| baseline | BASE | greenfield listing, macOS | pass / 0 | `evidence/BASE.log`: no go.mod, no tests |
| AC-01 | AC01-BUILD | build, vet, mod verify, no go.sum, `go 1.27.5` = go.dev latest, module path, LICENSE; macOS | pass / 0 | `evidence/AC01-BUILD.log` |
| AC-04, AC-06, AC-07, AC-10, AC-12, AC-17, NFR-03, NFR-05 | TEST-RACE | `go test -race -count=1 ./...`; macOS arm64, go1.27.5 | pass / 0 | `evidence/TEST-RACE.log` (e2e tag not in this run) |
| AC-17 | AC17-REPEAT | `go test -race -count=5 -run '^(TestInProcessCluster|TestStartBarrier)$' ./internal/runtime` | pass / 0 | 5 × (a) and (b) |
| AC-08 | AC08-SIM | built `cmd/sim -seed 42` → 0; `-nosuchflag` → 2 | pass / 0 | `evidence/AC08-SIM.log` |
| AC-09 (quick part) | AC09-QUICK | quick mode test, `-race`, base seed printed | pass / 0 | base 899367349589; 267 events/seed |
| AC-02, R-12 | STATIC | `make check` | pass / 0 | gofmt, vet, staticcheck, stdlib guard |
| AC-03 | VULN, SECRETS | `make vuln`, `make secrets` | pass / 0 | no vulnerability; no leak (history 16 commits + tree) |
| AC-14 | AC14-FSCHECK | darwin fs test + `make fscheck` (golang container, named volume) | pass / 0 | APFS: all calls nil, `F_FULLFSYNC` dir = 0; volume ext4: all nil |
| AC-02, AC-03, AC-10 | AC-MUTATION | mutation script on a `git archive` copy | pass / 0 | 5/5 mutations detected; first run exit 1 was a script defect (gitleaks did not flag the fixed PEM body), recorded in `runs.jsonl` |

Baseline suite run and pre-existing failures: BASE (greenfield, nothing to run)
Final gate: full regression run (`proven-check regress`)
Threat model entries covered and updates: pending
Security tooling results vs thresholds and exceptions: pending
Security areas not applicable (with reason) and evidence gaps: ASVS not applicable (Q-022); browser e2e not applicable (Q-023)

## Review and minimality
Round 1 on bb20abf: CHANGES_REQUIRED (0 blocker, 2 major) — `review.md`. WS-R1-01 fixed by the owner-authorized rewrite of the local branch history (Q-064; old head a30ec32 in reflog; gitleaks history clean). Other accepted findings repaired in 02e0159..c1401fd. Round 2 pending on c1401fd.

## Checkpoints and recovery
Last durable ref: c59b3f9 (records). Branch `task/walking-skeleton` created from it.

## Blockers and next action
Next: integrator slice S1.

Resume: `/proven:deliver walking-skeleton` from a new Opus session in the specified checkout.
