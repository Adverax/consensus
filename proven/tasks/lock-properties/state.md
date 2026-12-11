# Task state: lock-properties

Status: in-progress
Previous status: ready (issue session, 2026-12-11)
Previous status: planned (plan, factory readiness)
Last updated: 2026-12-11 (delivery session, `/proven:deliver lock-properties --factory`)
Plugin version: 3.15.0
Mode: factory, mandate profile r9 (mandate Q-068, Q-069, Q-073; budget Q-081; fuzz times Q-083; recovery rule Q-082)
Contract: `goal.md` revision 6, approval/source mandate r9, issue rule, contract review round 5 PASS (`review.md`; r6 = r5 plus the round 5 minor remedy only) (sha256 4a98f666ac752f6149d73d000ae8b723bbe9782d26e7430f1b2db72227fc802e before the issue status record)
Project profile revision / architecture baseline: r9 / accepted (Q-050..Q-053)
Normative input identities: contracts.md r15 (C1 frozen; C2 retransmission rule); threat model r9 (T-04, T-05, T-10); skeleton.md §Proposed task sequence row 5, §Test strategy rows Property and Fuzz; ADR-0002 r4, ADR-0003 r2; consensus-core goal r4 (non-goals name this task)
Base commit: 8db0addd293a51520540d40031317dda321390ba (`main` at delivery start; code outside `proven/` is equal to consensus-core candidate ddc37bd: `git diff --stat ddc37bd 8db0add -- . ':(exclude)proven'` is empty)
Candidate: none
Machine record: `evidence.json` (base, contract 6, approval "mandate r9"; written only with `proven-check set` and `proven-check run`)
Candidate identity exclusions: none
Integration checkout/branch: `~/factory/consensus`, branch `factory/lock-properties` (from `main` 8db0add)
Protected pre-existing changes: `proven/factory/` driver records (not task paths; not staged by this task)
Linked risks: RISK-09 (open), RISK-01 (open), RISK-21 (open, AC-05 permits a `liveness` end), RISK-23 (open), RISK-24 (open; owner OQ-44; not a blocking risk of this task)

## Model confirmation
| Role | Expected | Actual/confirmed | Verification source |
|---|---|---|---|
| Coordinator (this session) | Opus | pending (driver) | driver session record |
| Integrator | Sonnet | pending (driver) | driver session record |
| Clerk | Sonnet | pending (driver) | driver session record |
| Reviewer | Opus | pending (driver) | driver session record |
| Previous session (issue, d45871f5) | Opus coordinator, 5 × `proven:reviewer` Opus | confirmed: coordinator ok; 5 reviewers `claude-opus-5-5`, modelsOk true | `proven/factory/sessions/d45871f5-03cb-42db-bdba-771fb6d6f34d.json` |

## Current design and decisions
Test-only task. The contract fixes the design (A-01 core-level schedules, A-02 adversary model, A-03 oracles, A-04 parameters, A-05 mutants, A-06 note, A-07 repair rule; RAT-37..RAT-43 pending ratification). No architect session: no boundary, shared interface, security decision or data decision changes; the test loop and adversary code are delegated to the implementer by the contract. No ADR.

## Interface contracts
None: no boundary changes (goal §Interface contracts). C1 unchanged (C-01). One unexported test hook in `internal/sim/sim.go` is permitted (C-04); it is not an interface contract.

## Work plan and ownership
Sequential, one writer (`proven:integrator`, Sonnet) in the integration checkout. Reason: all code is test code in two packages with a shared oracle helper; a second checkout gives little gain and the driver denies reads outside the checkout.
1. Baseline runs on base 8db0add (`BASE` = `go test -race ./...`, `BASE.check` = `make check`). The recorded consensus-core full regression run (same code, 2026-12-11, `proven/tasks/consensus-core/evidence.json` REG.*) covers the "Without CI" rule for govulncheck and the full e2e (less than one day old; same tools).
2. Phase 1 (integrator): AC-01..AC-04 in `internal/consensus` (`*_test.go`, `testdata/fuzz/FuzzCoreSequence/`).
3. Phase 2 (integrator): AC-05 in `internal/sim` (test + unexported hook), AC-06 mutants (temporary changes, never committed), AC-07 note draft `explanation.md`.
4. Candidate checks, review gate, Opus review, full regression run (foreground), done gate, merge into `main`, smoke set.

## Evidence
None yet.

## Review and minimality
Contract review rounds 1–5 in `review.md` §Contract review (round 5 PASS on r5).

## Checkpoints and recovery
Contract records committed on `main` (8db0add). Delivery branch `factory/lock-properties` created at 8db0add.

## Blockers and next action
No blocker. Next: integrator baseline runs and phase 1.

Resume: `/proven:deliver lock-properties --factory` (driver) or `/proven:deliver lock-properties` from a new Opus session in the specified checkout.
