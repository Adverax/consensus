# Task state: evidence

Status: done
Previous status: in-progress (delivery session)
Previous status: ready (issue session, goal r3 under the mandate)
Previous status: planned (plan; M5 after message-validation and consensus-core)
Last updated: 2026-12-12 (delivery session, `/proven:deliver evidence --factory`)
Branch: `factory/evidence` from `main` 0916b98
Plugin version: 3.15.0
Mode: factory, mandate profile r10 (mandate Q-068, Q-069, Q-073; budget Q-081; fuzz times Q-083; checkpoints Q-088; Q-089)
Model confirmation: previous session (`/proven:elicit evidence --factory`, eb4c37ad): driver record `proven/factory/sessions/eb4c37ad-3958-4e5a-a9af-db6e096bbb6c.json`, coordinator claude-opus-5-5, two `proven:reviewer` on claude-opus-5-5, modelsOk true. This session: `pending (driver)`.
Contract: `goal.md` revision 3; approval: mandate r10, issue rule, contract review round 2 (PASS on r2; r3 = r2 plus the round 2 minor remedies and notes only; `review.md`). The owner approved the mandate, not this contract.
Project profile revision / architecture baseline: r10 / accepted (Q-050..Q-053)
Normative input identities: contracts.md r19 (this session: r18 plus the section "C7 Evidence JSON clarifications (revision 19)", A-01, RAT-99); ADR-0004 r4; ADR-0006 r6; ADR-0007 r4; threat model r10 (T-05..T-08, T-17, T-30, T-33)
Base commit for delivery: `main` 0916b98 (`evidence.json` base; code outside `proven/` = f577141)
Candidate: 9983be4

## Design and contracts
- Architecture: no new ADR. ADR-0006 r6 (Evidence in memory, log event, `GET /evidence`), ADR-0004 r4 (JSON export with raw sign bytes) and ADR-0007 r4 (h+1 messages to the detector) give the decisions; goal r3 gives the behavior in full. The Go names, the detector data structure and the snapshot method are delegated to the implementer (goal §Delegated choices). No `proven:architect` session: no open design decision.
- Interface contracts: C7 r19 (A-01) written by the coordinator before the code; CLI and exit codes per A-02 (goal); C6 `GET /evidence` as written; log event per R-04. Internal Go interfaces: delegated (no external consumer).
- Threat model: no new trust boundary, asset or input (TB-1, TB-5, A6 are in r10); no change.

## Baseline evidence
- Plan: baseline run `go test -race -count=1 ./...` on a detached worktree at f577141 (`proven-check run --kind baseline --checkout`). The vulnerability scan and the full end-to-end suite ran today on f577141 (wal-signguard regression run), so the "Without CI" rule needs no extra run.

## Work assignments
- W1 `proven:integrator` (Sonnet), checkout `/Users/romanmiakotin/factory/consensus` on `factory/evidence`; owns the C-02 paths (`internal/evidence`, `internal/node`, `internal/runtime`, `internal/api`, `cmd/consensusctl`, tests in `internal/sim`, `e2e/`); AC-01..AC-16; worktrees `bin/ev-base` (f577141, detached) and `bin/ev-mut` (mutants). Sequential, one writer.

- W2 `proven:integrator` (Sonnet), same checkout, evidence only (no product code): candidate checks, AC-05 (b) digests (worktrees `bin/ev-base` f577141, `bin/ev-cand` 9983be4), AC-12 mutants (worktree `bin/ev-mut` 9983be4).
- W3 `proven:clerk` (Sonnet): regression run in steps, review gate, reviewer evidence package.

## Work and checks
- W1 result: code commit 9983be4 (16 files, C-02 paths only; `internal/evidence` new). C-04: one existing test changed, `internal/api/api_test.go` `fakeSource` gets the new `Evidence` method (interface change, no assertion change). Worker test runs: `go test -race ./...`, `make check`, `make fuzz FUZZTIME=10s` pass.
- Baseline: BASE-test-race `go test -race -count=1 ./...` on worktree `bin/ev-base` (f577141, same code as 0916b98), exit 0 (macOS, Go of the checkout).
- Candidate 9983be4 (recorded at 3a07b53, `proven/` only after the code): CAND-test-race exit 0 (219.9 s); CAND-check `make check` exit 0; CAND-fuzz-short `make fuzz FUZZTIME=10s` exit 0 (196.5 s); AC05b-digest-compare `diff` exit 0 (60 DIGEST lines each: happy, loss, partition, lockprops, allFaults without and with crashes × 10 fixedSeeds; base and candidate equal).
- AC-12: 19 of 19 mutants killed (plus E14b); E2, E15, E16 in an equivalent form (`evidence/mutants/mutants.md`). Commit 6b31c64.
- New-test time under `-race` (worker figures, loaded machine): node +12 s, runtime +1.4 s, sim +5.6 s wall, evidence 1.3 s; about 20–25 s in total, under the A-05 limit of 60 s.
- AC-13: `explanation.md` written by the coordinator.

- W3 result (commit e7f3065): regression run on 9983be4 (recorded at 30af050), each step of the profile table exit 0: static 2 s, vuln 2 s, secrets 4 s, test-race 220 s, test-linux 246 s (golang container), sim-full 4 s, fuzz 557 s (30 s per target), demo-smoke 15 s, compose-smoke 11 s. Review gate `proven-check task evidence --gate review`: PASS (0 fail). Review package `review-evidence/` (diff, paths, identity, C-02 check: all 16 paths in C-02; contracts diff only the r19 section and the Status text; explanation references correct, two ranges extended in bb2d45d).
- Review round 1 (started): two new `proven:reviewer` (Opus) in parallel, general review and security review (trust boundaries TB-1 and TB-5), on candidate 9983be4.

- Review round 1 result: general PASS, security PASS (0 blocker, 0 major; minors EV-R1-01, EV-R1-02, EV-S1-01, EV-S1-02 and notes recorded with dispositions in `review.md`; no code change). `proven-check set --review PASS --round 1`. Done gate `proven-check task evidence --gate done`: PASS (0 fail, 0 warn).
- AC-14: C-02 paths only; contracts diff only r19; regression steps all exit 0; new tests ≤ 60 s under `-race`; C-04 change listed above.
- Registers: requirements evidence/R, C, A rows `verified` (candidate 9983be4); RAT-99..RAT-106 pending → OQ-60 (ratification); worktrees → OQ-61 (decision); risks reviewed (RISK-32 monitor, RISK-33 reduce, owner at release gate); plan and task sequence `done`.
- Model confirmation of this session: `pending (driver)` (agents: 2 `proven:integrator`, 1 `proven:clerk`, 2 `proven:reviewer`).

- `proven:integrator` merged `factory/evidence` into local `main` as 41ebb54 (no conflict, no push). Smoke set on `main`: `go build ./...` 0; `go vet ./...` 0; `go run ./cmd/sim -seed 42 -scenario happy` two times, equal digests (determinism pair); `go test -count=1 -run Determinism ./internal/sim/` ok; `go test -race -count=1 -run 'TestSmokeSeed42|TestDeterminismPair|TestAC13|TestAC15|TestAC04a|TestAC04b|TestAC07_CrashRestart|TestWS_AC09|TestWS_AC10|TestEV_AC10' ./internal/sim/` ok (65.6 s); `make demo-smoke` pass. The sim CLI has no S-F scenario names yet (byzantine-nodes); the sim tests above are the practice of the earlier tasks.

Next: none for this task. The driver selects the next task of the plan.

## Change history
- 2026-12-12 — delivery session start: branch `factory/evidence`; `proven-check set` base 0916b98, contract 3; contracts.md r19 (A-01).
- 2026-12-12 — issue session: goal r1 draft; contract review round 1 FAIL (EV-C-01, EV-C-02 major); r2; round 2 PASS; r3 `ready` under the mandate. Registers: RAT-99..RAT-106, Q-108, Q-109, RISK-32, RISK-33; plan row `ready`; profile task sequence row `ready`.
