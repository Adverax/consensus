# Task state: byzantine-nodes

Status: in-progress
Previous status: ready (issue session, 2026-12-12)
Last updated: 2026-12-12 (delivery session 1, `/proven:deliver byzantine-nodes --factory`)
Plugin version: 3.15.0
Mode: factory, mandate profile r10 (mandate Q-068, Q-069, Q-073; budget Q-081; fuzz times Q-083; checkpoints Q-088; Q-089)
Model confirmation: delivery session 1: coordinator claude-opus-5-5 (runtime); subagents `pending (driver)`. Issue session 936fccab: driver record `modelsOk: true` (coordinator and five `proven:reviewer` on claude-opus-5-5).
Contract: `goal.md` revision 6; approval: mandate r10, issue rule, contract review round 5. The owner approved the mandate, not this contract.
Project profile revision / architecture baseline: r10 / accepted (Q-050..Q-053)
Normative input identities: contracts.md r20 (no change, C-01); ADR-0002 r4; ADR-0003 r2; ADR-0007 r4; skeleton.md §NFR coverage, §Test strategy, row 15; threat model r12 (no change)
Base commit for delivery: ca37c23 (`main`; code outside `proven/` = a848662)
Branch: `factory/byzantine-nodes` (from ca37c23), checkout `~/factory/consensus`
Candidate: none
Machine record: `evidence.json` (base ca37c23, contract 6)
Candidate identity exclusions: none
Linked risks: RISK-32 (open, monitor; response in this contract), RISK-37 (open, monitor), RISK-13 (open; no change), RISK-23 (test time), RISK-24 (closed; AC-04 (b) regression)

## Current design and decisions
- Mandate decisions A-01..A-08 = RAT-141..RAT-148 (pending ratification). A-07 is a plan decision: `cmd/byznode` in the demo task.
- Architecture: the current architecture is sufficient. ADR-0003 r2 already places `internal/byzantine` (imports, importers); ADR-0002 r4 gives the determinism rules; the goal fixes the behaviors (A-03). No new ADR. No architect session: the only new boundary is the internal Go form of the actor, which the goal delegates to the implementer.
- Delegated to the implementer: Go names, file layout, actor hook form, seed functions inside A-03, detail text (goal §Delegated choices).

## Interface contracts
- No change of C1–C11. New internal boundary `internal/byzantine` (goal §Interface contracts; the Go form is recorded here when slice 1 gives it); `internal/sim` scenario names, failure name `scenario`, counts; the caller-field rule for named scenarios.

## Baseline
- Recorded base run (delivery policy §4): the invariants full regression run (`proven/tasks/invariants/evidence.json`, steps static..compose-smoke, exit 0, 2026-12-12) is on code a848662; `git diff --stat a848662 ca37c23 -- . ':!proven'` is empty; same tools, same day. govulncheck and the full e2e ran less than one day ago (rule "Without CI").
- Slice 1 records `go test -race ./...` and the AC-15 base durations on the base before code changes.

## Work assignments
| Slice | Agent | Checkout | Owned paths | ACs | Depends on |
|---|---|---|---|---|---|
| 1 | `proven:integrator` (Sonnet) | `~/factory/consensus`, branch `factory/byzantine-nodes` | `internal/byzantine/`, `internal/archtest/`, `internal/sim/ws_test.go` and a new R-12 test file, `proven/tasks/byzantine-nodes/evidence/` (runs only) | AC-02, AC-12, AC-13; baseline runs | — |
| 2 | `proven:integrator` (Sonnet) | same | `internal/sim/`, `cmd/sim/` tests | AC-01, AC-03, AC-04 (a), AC-05..AC-08, AC-11, AC-14 | slice 1 |
| 3 | `proven:integrator` (Sonnet) | same | `internal/sim/` tests; mutant worktrees under `bin/` | AC-04 (b) (c), AC-09, AC-10, AC-15, AC-16 | slice 2 |

Sequential: each slice uses the actor API of slice 1 and the sim hook of slice 2.

## Evidence
None yet.

## Blockers and next action
No blocker. Next: slice 1.
Resume: `/proven:deliver byzantine-nodes --factory` (the driver), or `/proven:deliver byzantine-nodes` from a new Opus session in `~/factory/consensus`.
