# Task state: sim-faults

Status: done
Previous status: in-progress (delivery sessions 1 and 2)
Previous status: ready (issue session)
Previous status: planned (plan, factory readiness)
Last updated: 2026-12-10 (delivery session 2, `/proven:deliver sim-faults --factory`)
Plugin version: 3.15.0
Mode: factory (`/proven:elicit sim-faults --factory`), mandate profile r6 (Q-068, Q-069, Q-073)
Contract: `goal.md` revision 5, approval/source mandate r6, issue rule, contract review round 4 PASS (`review.md`; r5 = r4 plus the round 4 remedies only) (sha256 98eb3030d92f91960ba90e2eceb3d930fa960ede1d94234975956b8b2201096a at issue)
Project profile revision / architecture baseline: r6 (Q-068, Q-069, Q-073) / accepted (Q-050..Q-053)
Normative input identities: contracts.md r14 (sha256 b591a3d8…9836; RAT-11..RAT-16 pending); threat model r9 (sha256 4d1aa15f…645b); skeleton.md §Test strategy row "Crash/restart"; ADR-0002 r4, ADR-0003 r2, ADR-0005 r10, ADR-0007 r4
Base commit: 6707574356cb30e373993d677c6eb1cee517acaa (`main`; code outside `proven/` = 0aa0de2 = 943ee54, `git diff --stat 943ee54 6707574 -- . ':!proven'` empty). Contract issue base was 0aa0de2.
Candidate: 4fdff5525805720dbe30971c42f8886bdac43fd2 (code commit 5156e6c, review round 1 repairs; commits above it change only `proven/`)
Machine record: `evidence.json` (written only with `proven-check set` and `proven-check run`)
Candidate identity exclusions: only `proven/`
Integration checkout/branch: `/Users/romanmiakotin/factory/consensus`, branch `factory/sim-faults` (from `main` 6707574)
Machine record set: `proven-check set sim-faults --base 6707574 --contract 5 --approval "mandate r6"` (exit 0). `proven-check project` at session start: PASS (0 fail, 0 warn).
Without CI (Q-038): govulncheck and the full e2e (demo-smoke, compose-smoke) last ran 2026-12-10 in the message-validation full regression (REG, `proven/tasks/message-validation/evidence.json`), less than one day ago; no extra run at start.
Protected pre-existing changes: `docs/description.md` (owner file, ignored) — do not touch. Untracked driver records in `proven/factory/` (the driver commits them) — do not add.
Linked risks: RISK-01 open; RISK-20 open (reduce, new); RISK-10, RISK-14 open (their tests in wal-signguard use this model); RISK-16 accepted residual

## Model confirmation
| Role | Expected | Actual/confirmed | Verification source |
|---|---|---|---|
| Coordinator (issue session) | Opus | claude-opus-5-5 (session model ID); driver confirmation pending | driver record `proven/factory/sessions/` for this session |
| Contract reviewers (issue session, 4 rounds) | Opus | `proven:reviewer` claude-opus-5-5 ×4 (a10433ea…, a14e1f08…, a8417ba6…, abb88d0b…); coordinator claude-opus-5-5; modelsOk true | driver record `proven/factory/sessions/5b3cf3aa-e309-4b03-9f1f-662b6259caa1.json` (confirmed) |
| Delivery session 1: coordinator, architect, reviewer | Opus | claude-opus-5-5: coordinator; architect a08385600fe44d96d; reviewers a14a46bcf2e950057, af2e3ab548eae35b8; modelsOk true (confirmed) | driver record `proven/factory/sessions/4aba58f2-807b-4e39-812a-0d02aa266c3a.json` |
| Delivery session 1: integrator, clerk | Sonnet | claude-sonnet-5-5: integrators a1ccdd5642beb8d72, a059fa8cc9a8b3308, a9a7b02c097e75c44, a8efcca97dd5c75f4, af22b3e0e055e2150; clerks ac472d5a4361fd2e4, a2e2d940ffa1976bb (confirmed) | same driver record |
| Delivery session 2: coordinator, reviewer | Opus | pending (driver) | driver record of this session |
| Delivery session 2: integrator, clerk | Sonnet | pending (driver) | driver record of this session |

## Work assignments (delivery session 1)
| Worker | Model | Checkout / branch | Owns | ACs | Depends on |
|---|---|---|---|---|---|
| `proven:architect` | Opus | read-only | design of the disk port Go form and placement (C-05, C-06) | AC-09..AC-12 (design input) | goal r5 |
| `proven:integrator` slice A | Sonnet | main checkout, `factory/sim-faults` | baseline run; `internal/sim/**` except the disk model files; `cmd/sim` not changed | AC-01..AC-08 | base 6707574 |
| `proven:integrator` slice B | Sonnet | same, after slice A | disk port and disk model files (paths from the accepted port design) | AC-09..AC-12 | slice A commit; contracts r15 |
Sequential writer: one integrator at a time in the checkout; slice B starts after slice A reports.

## Progress (delivery session 1)
- Baseline: BASE `go test -race ./...` exit 0; BASE.check `make check` exit 0 (base code 6707574). No baseline failure.
- Disk port Go form: `proven:architect` design; accepted (mandate) as contracts r15 §C11, RAT-27, Q-077 (first written as RAT-26, Q-076; renumbered in session 2); test API in `design.md` (commit 87d5392).
- Slice A committed 32b180e: `internal/sim/{sim.go,faults.go,faults_test.go}`, `internal/sim/runner/runner_test.go`. AC-01..AC-08 tests pass (worker run A.test `go test -race -count=1 ./...` exit 0, A.check exit 0). `cmd/sim -seed 42` PASS with the base digest (C-04). Integrator choices (for review): loss record of a pre-crash send lost by the crash window is emitted at its delivery time; pre-GST arrival clamped at GST + Δ before partition and crash checks; loss reason order crash, partition, rate; extra refusals (post-GST values without GST, rates outside [0,1], delays < 1 ms, overlapping crash windows of one node).
- Slice B committed 6b34af1: `internal/wal/disk.go` (C11 port), `internal/sim/{disk.go,disk_test.go,disk_enum_test.go}`, `internal/archtest/arch_test.go` (cmd/node must not depend on `internal/sim`). AC-09..AC-12 tests pass; B.test exit 0, B.check exit 0; `cmd/sim -seed 42` digest unchanged. Integrator notes (for review): unsynced range kept as one interval (hull); `N > 0` fault selects by number only; `Delete` corruption marks the inode gone; test-API doc in the `disk.go` header; `CrashStates` returns `[]CrashState` and reuses slice A `CrashProcess`/`CrashPower`.
- Candidate 1 = 777e48c (code 6b34af1): AC13.sim42, AC13.quick (100 seeds, 0.4 s), AC13.deps (0 `internal/sim`) exit 0; full regression REG all 9 steps exit 0 (sim-full 1.5 s; fuzz-long about 65 min). Review gate PASS after `--drop A.test A.check` (slice A runs on earlier code). Evidence package `review-evidence.md`, `evidence/review-diff.patch`.
- Diagnostic outside the profile seed range: seed 1328081 `happy` fails `liveness` (heights [3 4 4 4], 117 events) identically on base 6707574 and on the candidate → pre-existing, RISK-21 (not a regression of this task).
- Last review round 1 (two Opus reviewers by concern area): CHANGES_REQUIRED, 0 blocker, 2 major (SF-R2-01, SF-R2-02), minors and notes; `review.md`.
- Repair round 1: code commit 5156e6c (`internal/sim/{sim.go,faults.go,disk.go,faults_test.go,disk_test.go}`, `internal/sim/runner/runner_test.go`). Each defect has a regression test that failed on 6b34af1 and passes now; mutation checks for SF-R1-02, SF-R1-03, SF-R2-05 fail as expected and were reverted. SF-R2-08 (note) not done. C.test, C.check, C.sim42 (digest e251557a, unchanged), C.quick, C.deps exit 0 on 5156e6c. B.* and AC13.* dropped (replaced by C.*).
- Candidate 2 = 4fdff55 (code 5156e6c). Full regression `proven-check regress sim-faults --fresh` (integrator, 20:47Z): static, vuln, secrets, test-race, test-linux, sim-full recorded on the new code; fuzz-long terminated ("make: *** [fuzz] Terminated: 15") when the integrator session ended, because a subagent cannot wait for a background command in this runtime.
- Routing deviation (recorded, not silent; precedent message-validation session 2): the coordinator starts the same recorded command `proven-check regress sim-faults` (no `--fresh`: only the steps that did not pass on this code run: fuzz-long, demo-smoke, compose-smoke) as a background command of the main session. The coordinator only starts the recorder; it does not interpret or edit the output. Next: review gate, review round 2.
- Session 1 end: the driver stopped run 2 ("the session wrote no run outcome"); the records of the session are in commit c847e3e on `factory/sim-faults`.

## Progress (delivery session 2, `/proven:deliver sim-faults --factory`)
- Start (2026-12-10): checkout switched from `main` 23a6b6c to `factory/sim-faults` c847e3e. `proven-check project` PASS (0 fail, 0 warn). Review gate PASS. Done gate fails only on the review (round 1 verdict, 2 major open). All recorded checks (BASE, BASE.check, C.*, REG.* 9 steps) exit 0; code of candidate 4fdff55 = code of HEAD (`git diff --stat 4fdff55 HEAD -- . ':!proven'` empty).
- ID collision: `main` 23a6b6c used RAT-26 and Q-076 for profile r7 (practice wording, no material change). The branch used the same IDs for contracts r15 §C11. The trunk keeps its IDs; the branch items are renumbered RAT-27 and Q-077 (`ratification.md`, `requirements.md`, `contracts.md` Status line, `design.md` Status line). `review-evidence.md` keeps the old text as a historical record.
- Plan: (1) integrator merges `main` into `factory/sim-faults` (changes only `proven/`; candidate code unchanged); (2) clerk evidence package for review round 2; (3) one new `proven:reviewer` (Opus) examines the repair diff 6b34af1..5156e6c against the round 1 findings and the full candidate; (4) done gate; (5) integrator merges into `main` and runs the smoke set. The long checks already passed on the candidate code (REG, foreground in session 1); no run again unless the code changes.

- Merge of `main` 23a6b6c into the branch: a153f66 (integrator; conflicts only in the append-only rows of `ratification.md` and `requirements.md`; code unchanged).
- Evidence package round 2 (clerk): `review-evidence-r2.md`, `evidence/review-diff-r2-repair.patch` (sha256 86d02209…8f54), `evidence/review-diff-r2-full.patch` (sha256 00732eae…06ed); commit ffb1a8a. Review gate exit 0. Each check item ran on code equal to 5156e6c; BASE items on code equal to 6707574.
- Last review round 2 (`proven:reviewer` ade616654d0f9b101): PASS, 0 blocker, 0 major, 0 minor, 3 notes (SF-R3-01..03, recorded, no change). HEAD ffb1a8a before and after; code diff to 4fdff55 empty. Recorded: `proven-check set sim-faults --review PASS --blocker 0 --major 0 --round 2`. Done gate exit 0.
- No new full regression run: the code did not change after REG (session 1, foreground recorder on code 5156e6c).

## Current design and decisions
- Assumptions A-01..A-08 (`goal.md`), accepted under the mandate: RAT-18..RAT-25 (pending ratification, OQ-41).
- Disk port: contracts r15 §C11, accepted (mandate), RAT-27 (pending ratification, OQ-41). Test API: `design.md`.
- No new ADR: the task adds no architecture decision outside ADR-0002, ADR-0003, ADR-0005 (port placement in `internal/wal` keeps the ADR-0003 layout; archtest adds only the `cmd/node` → `internal/sim` ban that C-05 names).

## Interface contracts
- Disk port (new): contracts r15 §C11 (`proven/architecture/contracts.md`, git blob 098a0499…6549); the candidate agrees (review round 1 area 2 and round 2).
- Sim fault configuration, observer hook, restart seam: internal to the sim context, documented in the package doc.
- C8: crash and restart digest records (already named by C8); `cmd/sim` unchanged.

## Evidence
| AC / contract / security / regression ID | Evidence ID | Command/check + environment | Result / exit | Observation or evidence path |
|---|---|---|---|---|
| contract trace check | CR-1..CR-4 | `proven:reviewer` rounds 1–4 | round 1, 2 CHANGES_REQUIRED; round 3, 4 PASS | `review.md` §Contract review |
| baseline | BASE, BASE.check | `go test -race ./...`; `make check` on base code 6707574 (macOS host, Go 1.27) | exit 0, exit 0 | `evidence/BASE.log`, `evidence/BASE.check.log` |
| AC-01..AC-12, R-01..R-07, C-01, C-03, C-05 | C.test | `go test -race -count=1 ./...` on code 5156e6c | exit 0 | `evidence/C.test.log` |
| static, C-05 layering | C.check | `make check` (gofmt, vet, staticcheck, stdlib guard) | exit 0 | `evidence/C.check.log` |
| AC-13, C-04 | C.sim42, C.quick, C.deps | `go run -buildvcs=true ./cmd/sim -seed 42` (digest e251557a…, 267 events, equal to walking-skeleton); `-mode quick`; `go list -deps ./cmd/node` (0 `internal/sim`) | exit 0 ×3 | `evidence/C.*.log` |
| full regression (9 steps of the profile table) | REG.static, vuln, secrets, test-race, test-linux, sim-full, fuzz-long, demo-smoke, compose-smoke | `proven-check regress sim-faults` on code equal to 5156e6c (commits ff8580e, e750f4f) | exit 0 ×9 | `evidence/REG.*.log` |
| last review | round 1 (777e48c), round 2 (4fdff55) | `proven:reviewer` ×2, then ×1 | CHANGES_REQUIRED, then PASS | `review.md` |

Baseline suite run and pre-existing failures: BASE and BASE.check exit 0; no baseline failure. Pre-existing outside the profile seed range: RISK-21 (seed 1328081).
Final gate: full regression run (no CI, Q-038) — REG 9 steps exit 0.
Threat model entries covered and updates: T-14, T-15 (model part); no threat model change
Security tooling results vs thresholds and exceptions: REG.static (staticcheck, vet), REG.vuln (govulncheck), REG.secrets (gitleaks), REG.test-race, REG.fuzz-long exit 0; no exception.
Security areas not applicable (with reason) and evidence gaps: real hardware power loss (ADR-0005 limit, RISK-16). No trust boundary, asset or untrusted input changes: sim and test code only; `cmd/node` does not link `internal/sim` (C.deps, archtest). Injection, authz, SSRF, data exposure: not applicable (no input from outside the process).

## Review and minimality
Contract review: `review.md` rounds 1–4; last verdict PASS (round 4, r4); r5 = round 4 remedies only (coordinator check recorded in `review.md`).
Last review: round 1 CHANGES_REQUIRED (2 major, fixed in 5156e6c); round 2 PASS on 4fdff55 (3 notes recorded, no change). Minimality: reviewers found no speculative or dead code and no later-task behavior.

## Checkpoints and recovery
Issue session files committed on `main` in 935a8cc: `proven/tasks/sim-faults/{goal.md,review.md,state.md,outcome.json}`, `proven/ratification.md`, `proven/requirements.md`, `proven/risks.md`, `proven/plan.md`, `proven/project.md` (task sequence status). Driver records in `proven/factory/` stay for the driver.

## Blockers and next action
No blocker. Merge (delivery policy 13): `proven:integrator` fast-forwarded `main` 23a6b6c → bbc52a1 (`git merge --ff-only factory/sim-faults`, exit 0); code outside `proven/` = 4fdff55 (empty diff). Smoke set on `main` (commit 7f3ca66): SMOKE.build, SMOKE.vet, SMOKE.sim42a, SMOKE.sim42b (digest e251557a… equal in the pair and to C.sim42), SMOKE.demo (`make demo-smoke`, TestDemoSmoke PASS) exit 0. The S-F1..S-F6 scenario flags do not exist yet (later tasks). Checkout left on `main`; branch `factory/sim-faults` kept. Ratification batch: OQ-41 (RAT-18..RAT-27). Next task in the plan: consensus-core (M2) after the M1 checkpoint.

Resume: `/proven:deliver sim-faults` from a new Opus session in the specified checkout.
