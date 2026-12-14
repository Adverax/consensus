# Task state: pre-push-maint

Status: in-progress
Previous status: ready
Previous status: planned (OQ-103 answered Q-164: (1)+(a))
Previous status: parked (OQ-103)
Previous status: planned (plan; no contract; task made by owner answer Q-157)
Last updated: 2026-12-14 (factory delivery session, `/proven:deliver pre-push-maint --factory`)
Plugin version: 3.19.1
Mode: factory, mandate profile r11 (mandate Q-068, Q-069, Q-073; budget Q-081; fuzz times Q-083; checkpoints Q-088; Q-089; design doc Q-138; task Q-157; extent Q-164)
Contract: `goal.md` revision 2, ready. Approval: mandate r11, issue rule, contract review round 3 PASS (`review.md`). Not an owner approval of the contract. Answers log Q-165 (coordinator).
Project profile revision / architecture baseline: r11 at commit c7f3841 (in-place edits RAT-201, RAT-206, RAT-207, RAT-208) / accepted (Q-050..Q-053)
Normative input identities: owner answers Q-152..Q-158, Q-164; threat model revision 14; contracts revision 22; `docs/cft-vs-bft.md` blob e98089c5 (must not change)
Base commit: c7f3841 (`main` at the start of the issue session)
Candidate: none
Integration checkout/branch: `~/factory/consensus`, branch `factory/pre-push-maint` from `main` 4dc2485 (4dc2485 differs from c7f3841 only in `proven/`)
Baseline evidence: the recorded full regression run of spec-map-tla-fix on f95c7a4 (all nine steps exit 0, 2026-12-14; `proven/tasks/spec-map-tla-fix/evidence.json` items `REG.*`). `git diff --stat f95c7a4 c7f3841 -- . ':!proven'` is empty; plugin 3.19.1 and tools unchanged. The base `proven-check project` (on 4dc2485): PASS, 0 fail, 58 warn (warnings: stale worktrees, `overview.missing`, three tasks before the check baseline).
Name scan at the base (pattern file `bin/ppm/user.pat`, ignored, never committed): 117 tracked files have the user name; 53 of them are outside the R-06 exclusions, all under `proven/`; each of their 919 matches is the slash form of the home path (no dash form, no name alone).
Protected pre-existing changes: `proven/factory/denials.md` and `proven/factory/sessions/*` (driver records; not task files; not staged by this task)
Linked risks: RISK-25 (open; R-02 is its response), RISK-45 (response agreed Q-164; OQ-108 open, decide-by the go decision), RISK-27, RISK-31 (accepted, Q-152, Q-153; R-03, R-05 state the residuals), RISK-06 (TZ residual stays with OQ-23)
Open owner items that do not block the task: OQ-108 (25th recorded log; user name alone in driver records; decide-by the go decision), OQ-109 (ratification RAT-215..RAT-220)

## Model confirmation
| Role | Expected | Actual/confirmed | Verification source |
|---|---|---|---|
| Coordinator (issue session) | Opus | pending (driver) | driver record in `proven/factory/sessions/` |
| `proven:reviewer` contract review rounds 2 and 3 | Opus | confirmed: `claude-opus-5-5` (both reviewers); coordinator ok | `proven/factory/sessions/ff284314-3595-46e3-a7a9-70df22897a3c.json` (`modelsOk: true`) |
| Coordinator (delivery session) | Opus | pending (driver) | driver record of this session |
| `proven:integrator` W1 (delivery) | Sonnet | pending (driver) | driver record of this session |

## Work assignment
| Worker | Checkout | Owned write paths | Acceptance IDs |
|---|---|---|---|
| W1 `proven:integrator` (Sonnet) | `~/factory/consensus`, branch `factory/pre-push-maint` | `CLAUDE.md`, `Makefile`, `README.md`; the 53 R-06 files; `bin/ppm/` (ignored); a mutant worktree under `bin/` | AC-01..AC-04, AC-07, AC-09, AC-10, AC-11 |
| Coordinator | same | `proven/architecture/threat-model.md` (R-03), `proven/project.md` (R-04), task records, registers | AC-05, AC-06 |

## Next step
`/proven:deliver pre-push-maint --factory`: implement R-01..R-07 on a task branch from `main`; evidence per §Verification of `goal.md` r2 (pattern file with the user name only in the ignored `bin/`; AC-09 helper outside the root module).

## History
- 2026-12-14 — factory issue session: contract r1 draft; contract review round 1 on the draft; parked on OQ-103; RAT-207, OQ-104.
- 2026-12-14 — owner answer Q-164 (OQ-103: "(1)+(a)"); status `planned`.
- 2026-12-14 — factory issue session: contract r2; contract review round 2 CHANGES_REQUIRED (PPM-C2-01 major), round 3 PASS; `ready` under the issue rule; RAT-215..RAT-220; OQ-108, OQ-109.
