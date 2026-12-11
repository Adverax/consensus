# Task state: retransmission

Status: done
Previous status: in-progress (delivery session); ready (issue session); planned (plan; M4 after vote-conflicts)
Last updated: 2026-12-12 (factory delivery session, `/proven:deliver retransmission --factory`)
Branch: `factory/retransmission` from `main` 560b841 (code = e38a52d; 560b841 adds only `proven/` records). Merge into local `main` after `done` by `proven:integrator`, then the smoke set (see "Merge").
Plugin version: 3.15.0
Mode: factory, mandate profile r10 (mandate Q-068, Q-069, Q-073; budget Q-081; fuzz times Q-083; checkpoints Q-088; Q-089)
Model confirmation: this session `pending (driver)` (coordinator, 2 × proven:integrator, 1 × proven:integrator for the AC-08 repeat run, 1 × proven:clerk regression run and review package, 1 × proven:clerk that refused a run and did nothing, 2 × proven:reviewer). Previous session (issue, driver record `proven/factory/sessions/fd6a0292-4328-465e-a9d4-36f05a3fe244.json`): coordinator ok, all subagents ok (opus reviewers).
Contract: `goal.md` revision 5; approval: mandate r10, issue rule, contract review round 4 (PASS on r4; r5 = r4 plus the round 4 minor remedies only); `review.md`. The owner approved the mandate, not this contract.
Project profile revision / architecture baseline: r10 / accepted (Q-050..Q-053)
Normative input identities: contracts.md r17 (blob 67a48fb at base and candidate; no change); ADR-0007 r4 (L1, L2); threat model r10 (T-04, T-09); skeleton.md §Test strategy "Liveness non-vacuity"; `proven/plan.md` §Carried checks (vote-conflicts → retransmission, RAT-80 (1))
Base commit for delivery: e38a52d (code outside `proven/` = vote-conflicts merge 9654dc1)
Candidate: da81dd6 (tree f7fe309; product code equal to a254fe2, check C.prod)
Previous candidate: a254fe2 (tree 6de2ddd; review round 1 PASS; regression REG.* on 79d06cb = code a254fe2)
Machine record: `evidence.json` (base e38a52d, contract 5, candidate da81dd6, review round 2 PASS); `proven-check task retransmission --gate done` PASS.

## Design and contracts
- No architect session. The contract fixes the design (A-01..A-08, §Interface contracts); the internal Go names were delegated to the implementer. The current architecture is sufficient (ADR-0002 one node code path, ADR-0007 r4 L1/L2). No new ADR.
- Interface contracts: no external boundary changes (C1..C11, wire, storage, CLI, HTTP, genesis unchanged; C.contracts). Internal Go interfaces as goal §Interface contracts (mandate decisions RAT-82, RAT-83): `node.Config.RetransmitPeriod` (≤ 0 → 500 ms), `node.RetransmitTick` timer event, `KnownVotes()` in the node's internal `core` interface, unexported sim option `noRetransmit`. AC-08 uses a spy TCP peer in a test file (no product change).
- Threat model: no new trust boundary, asset or untrusted input; T-04 (AC-04 (b)) and T-09 (AC-03, mutants M3, M7) tested. ASVS not applicable (Q-022).

## Work and refs
- Sequential work, one writer: `proven:integrator` round 1 (commits 54b8b5d, 5d837fe, a254fe2; evidence 97b84ce), clerk regression and review package (943a272), integrator round 2 test-only remedies (da81dd6; evidence be2fa0d), integrator AC-08 repeat run (3a6c58e). Reason for no parallel work: one node change that the sim, runtime and test work depend on.
- Changed paths: `internal/node/{node.go,node_test.go,ingress_test.go,retransmit_test.go,retransmit_split_test.go}`, `internal/sim/{sim.go,retransmit_test.go,forkcheck_test.go}`, `internal/runtime/{runtime.go (comment only),retransmit_test.go}`.
- Temporary worktree `bin/rt-base` (detached e38a52d, clean): owner removal decision OQ-57.

## Acceptance evidence (candidate da81dd6 unless stated; all exit 0)
| AC | Evidence | Result |
|---|---|---|
| AC-01..AC-04 | `internal/node/retransmit_test.go` (`TestRT_AC01..AC04*`); C.race, REG.test-race, REG.test-linux | pass; AC-04 (a) counts one pending tick after a real commit (RT-R1-01, M8) |
| AC-05, AC-06 | `internal/sim/retransmit_test.go`; C.race, REG.test-race | pass (10 seeds each; off runs fail with `liveness`; digest pairs equal) |
| AC-07 | `internal/node/retransmit_split_test.go`; C.race, REG.test-race; M4 killed | pass; RISK-24 closed |
| AC-08 | `internal/runtime/retransmit_test.go`; C.race, REG.test-race; C.ac08x50 (50 repeats, 0 FAIL) | pass |
| AC-09 | `evidence/ac09.md`; BASE.quick, BASE.full (e38a52d), C.quick, C.full | quick 2.84 s → 2.78 s, full 2.27 s → 2.12 s, all seeds pass, events equal (ratio 1.000); P = 500 ms |
| AC-10 | `evidence/ac10-changed-tests.md` | 4 changed existing tests/helpers (C-04 (a), (b)); none removed or weaker |
| AC-11 | REG.static, vuln, secrets, test-race (169 s), test-linux (178 s), sim-full, fuzz (462 s), demo-smoke, compose-smoke; C.diff, C.contracts | pass |
| AC-12 | `evidence/mutants.md`, `evidence/mutants/M1..M8.{diff,log}` | M1..M7 (A-07) and extra M8 killed |
| C-05 | `evidence/BASE.c05.log` (e38a52d, test file hash 547cb27), C.c05 | 22 seeds, 0 forks at base and candidate |
- Baseline: BASE (`go test -race ./...` at e38a52d) exit 0; no failure on the base.
- Time: new tests add about 10 s under `-race` (A-06 limit 60 s); C-05 6.7 s; `internal/sim` 78 s → 173 s (existing time-limited runs process ticks; RISK-12, RISK-23 history).
- Check groups: static, vuln, secrets in parallel (profile step table); the other steps alone.
- Security areas not applicable: injection, authentication and authorization, SSRF, LLM text, data exposure, file upload, sessions, CSRF (no such input or boundary in this change). Resource volume: T-09 bound recorded; no new limit (RISK-12, RISK-28).

## Review
- Contract review rounds 1–3 FAIL, round 4 PASS (issue session).
- Code review round 1 (a254fe2) PASS, 3 minor, 5 notes; round 2 (da81dd6) PASS, 3 notes. Dispositions in `review.md`. No open blocker, major or minor finding.

## Registers
- Requirements: retransmission/R-01..R-09, C-01..C-05, A-01..A-08 verified at da81dd6; F-22 verified; NFR-02 partial.
- Risks: RISK-24 closed; RISK-12, RISK-23 evidence (open); RISK-29 reviewed, no change; RISK-21, RISK-28 no change.
- Mandate decisions: RAT-81..RAT-88 pending; owner queue ratification row OQ-56. Answers log Q-103, Q-104.
- Open questions: none. Parked by: none.

## Merge
Merged into local `main` by `proven:integrator`: merge commit b5b0431 (`--no-ff`, base 560b841); `git diff --stat da81dd6 b5b0431 -- . ':!proven'` empty. Smoke set on b5b0431, all exit 0: M.build (`go build ./...`), M.vet (`go vet ./...`), M.sim (12 sim tests: seed 42, determinism pair, fault-run determinism, silent validator S-F3, partition and heal S-F5, crash and restart S-F6, RT AC-05/AC-06, C-05), M.demo (`make demo-smoke`). Records commit 32341af on `main`. The sim has no tests that name S-F1, S-F2 and S-F4 (Byzantine actors are byzantine-nodes, F-12); the full regression on da81dd6 ran all tests. Not pushed.
Next: the driver selects the next task (`proven/plan.md`).

## Change history
- 2026-12-12 — delivery session: integrator round 1 (candidate a254fe2), regression run, review round 1 PASS (minors), integrator round 2 test-only remedies (candidate da81dd6), regression run again, review round 2 PASS, AC-08 repeat run; registers updated; `done`.
- 2026-12-11 — issue session: goal r1; review round 1 (FAIL, RT-C-01 major); r2; round 2 (FAIL, RT-C2-01 major); r3; round 3 (FAIL, RT-C3-01 major); r4; round 4 (PASS, minors); r5 `ready` under the mandate. Registers: RAT-81..RAT-88, Q-103, Q-104, requirements rows, RISK-29 row and history (RISK-12, RISK-21, RISK-24, RISK-29); plan row `ready`, carried check RAT-80 (1) taken.
