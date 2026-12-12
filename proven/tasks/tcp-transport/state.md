# Task state: tcp-transport

Status: in-progress
Previous status: ready (issue session, goal r2)
Last updated: 2026-12-12 (delivery session, `/proven:deliver tcp-transport --factory`)
Branch: `factory/tcp-transport` from `main` 8621673
Plugin version: 3.15.0
Mode: factory, mandate profile r10 (mandate Q-068, Q-069, Q-073; budget Q-081; fuzz times Q-083; checkpoints Q-088; Q-089)
Model confirmation: previous session (`/proven:elicit tcp-transport --factory`, driver record `proven/factory/sessions/dd600025-dd0b-474a-8ac9-edd991e3ecf1.json`): coordinator ok, `proven:reviewer` claude-opus-5-5 ok, modelsOk true. This session: `pending (driver)`.
Contract: `goal.md` revision 2; approval: mandate r10, issue rule, contract review round 1 (PASS on r1; r2 = r1 plus the round 1 minor remedies and notes only; `review.md`). The owner approved the mandate, not this contract.
Project profile revision / architecture baseline: r10 / accepted (Q-050..Q-053)
Normative input identities: contracts.md r20 (r19 plus the section "C4 maximum frame size (revision 20)", A-01, RAT-107, written by the coordinator before the code); ADR-0002; ADR-0003 r2; ADR-0007 r4; threat model r10 (T-08, T-23, T-29)
Base commit: 8621673 (code outside `proven/` = 9983be4)
Candidate: none

## Interface contracts
- C4 MaxFrameSize: `proven/architecture/contracts.md` r20, section "C4 maximum frame size (revision 20)", accepted (mandate), RAT-107. The text is the A-01 text of goal r2 (reviewed in contract review round 1).
- C2 `Network.Reply`: no text change (contracts r19 = r20 for C2); the delivery makes TCP agree with it (R-04).
- Transport-internal limits A-02, A-03, A-04: private constants in `internal/transport`; no shared contract (goal §Interface contracts).

## Design
No architect and no ADR: the goal fixes the observable behavior (R-01..R-08, A-01..A-04); the boundaries C2 and C4 keep their form; the internal structure (slot count, byte budget, reply queue) is delegated to the implementer inside one package (`internal/transport`) and does not change a layer or a shared protocol (ADR-0002, ADR-0003 r2 stay sufficient). The final review examines the concurrency of the internal design.

## Threat model
No new trust boundary, asset or untrusted input: TB-1, T-08, T-23, T-29 of threat model r10 already cover the inbound connection limit, the received-frame bound and the reply path. No threat model change.

## Baseline evidence
- Plan: BASE-test-race `go test -race -count=1 ./...` in the checkout at 8621673 before the first code change (`proven-check run --kind baseline`). The vulnerability scan and the full end-to-end suite (demo-smoke, compose-smoke) ran today on code 9983be4 (evidence task regression run, `proven/tasks/evidence/evidence.json` REG.*), so the "Without CI" rule needs no extra run.

## Work assignments
- W1 `proven:integrator` (Sonnet), checkout `/Users/romanmiakotin/factory/consensus` on `factory/tcp-transport`, sole writer of `internal/transport`, `internal/types/frame.go` (+ tests), `internal/runtime` tests (C-02). Acceptance AC-01..AC-09. Worktrees: `bin/tt-base` (9983be4, base digests), `bin/tt-mut` (candidate, AC-08 mutants, never committed).

Next: W1 implements and records the candidate checks; then the review gate and the final review.

## Change history
- 2026-12-12 — delivery start: branch, base, contracts r20 section (A-01), state.
- 2026-12-12 — issue session: goal r1 draft; contract review round 1 PASS (minor TT-C-01..TT-C-09, notes TT-C-10..TT-C-14); r2 `ready` under the mandate.
