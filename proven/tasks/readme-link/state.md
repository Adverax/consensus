# Task state: readme-link

Status: in-progress
Previous status: ready (factory issue session); planned (plan; no contract; task made by owner answer Q-143)
Last updated: 2026-12-13 (factory delivery session, `/proven:deliver readme-link --factory`)
Plugin version: 3.15.0
Mode: factory, mandate profile r11 (mandate Q-068, Q-069, Q-073; budget Q-081; fuzz times Q-083; checkpoints Q-088; Q-089; design doc Q-138; task Q-143)
Contract: `goal.md` revision 3; approval: mandate r11, issue rule, contract review round 2 (PASS on r2, commit f52376b; r3 = r2 plus the round 2 minor remedies and notes only; `review.md`); answers log Q-146 (coordinator). The owner approved the mandate, not this contract.
Project profile revision / architecture baseline: r11 at commit 62a410d (in-place edits RAT-201, RAT-206) / accepted (Q-050..Q-053)
Normative input identities: `docs/cft-vs-bft.md` blob e98089c550236e3c3a24421f3934e0176fd923fb (owner approval Q-142; must not change, C-01); readme contract r4 (R-07, A-01, A-03, A-04); design-doc contract r5 (R-01, A-07); no contract, ADR or threat model change
Base commit: d6718e6 (`main` at the start of the issue session; the contract and register commits after it change only `proven/`)
Candidate: d034b0e7f359d5e76987acaf42270e041a1edda6
Machine record: `evidence.json` (`proven-check set --base d6718e6 --contract 3 --approval "mandate r11"`)
Candidate identity exclusions: none
Integration checkout/branch: `/Users/romanmiakotin/factory/consensus`, branch `factory/readme-link` from `main` 1164004 (code equal to d6718e6; commits after d6718e6 change only `proven/`)
Protected pre-existing changes: `proven/factory/denials.md` and `proven/factory/sessions/*` (driver records; not task files; not staged by this task)
Linked risks: RISK-42 (open; reduce: the A-03 check fails when the design doc path or title no longer agrees)

## Model confirmation
| Role | Expected | Actual/confirmed | Verification source |
|---|---|---|---|
| Coordinator (issue session) | Opus | pending (driver) | driver record in `proven/factory/sessions/` |
| `proven:reviewer` contract review rounds 1–2 (aac6bbd80e8fde419, ac55f99e7d8532e1c) | Opus | pending (driver) | same driver record |

Driver result for the issue session (`proven/factory/sessions/c4509450-905d-470f-bd9f-6e24bcc157ed.json`): coordinator `claude-opus-5-5`, both reviewers `claude-opus-5-5`, `modelsOk: true`. The rows above are confirmed.

Delivery session: coordinator and each subagent `pending (driver)`.

## Work assignments
| Worker | Agent | Checkout | Owned paths | ACs | Base |
|---|---|---|---|---|---|
| W1 | `proven:integrator` (Sonnet) | main checkout, branch `factory/readme-link` | `README.md` (section "Architecture", added lines only), one new `docs/<name>_test.go` | AC-01..AC-05, AC-07 | d6718e6 (code) / 1164004 (HEAD) |

Baseline run: `BASE` = `go test -race ./...` on d6718e6 in a detached worktree (`--checkout`). "Without CI": the design-doc full regression run (2026-12-13, 9/9 exit 0, includes `make vuln`, demo-smoke and compose-smoke) is less than one day old; `git diff --stat 23705e1 d6718e6 -- . ':!proven'` is empty. Go: `go1.27.5 darwin/arm64` local; the `vuln` step of the regression run examines the standard library.

## Current design and decisions
No architect session: the contract fixes the place, the link form and the check; the task adds one README paragraph and one test-only check, with no boundary, data or security decision. No ADR. Mandate decisions A-01..A-04 (RAT-202..RAT-205) and the profile in-place edit RAT-206, all pending.

## Interface contracts
`goal.md` §Interface contracts: the readme interface contract stays (six required sections in order; no new heading). No change of C1..C11, the CLI, the HTTP API, the logs or the `make` targets.

## Evidence
- BASE run 1 (W1, `proven:integrator` a67831d947773ceb8): `go test -race ./...` on d6718e6 (`--checkout bin/rl-base`), exit 1 after 604 s. Only `internal/sim` failed: `panic: test timed out after 10m0s` (default `go test` timeout) at `TestMR_AC05g_TransactionOnlyInItsPool`; all other packages passed. The worker ran its docs edits and tests at the same time. The same code passed BASE in the design-doc task in 266 s (the code outside `proven/` at d6718e6 equals the design-doc base). Type of failure: test time limit under load, not an assertion. Response: one run again, alone (delivery policy section 4, repeated run for a new type of failure).
- W2 (`proven:integrator` a7527367d7f9a2db3): candidate committed d034b0e7f359d5e76987acaf42270e041a1edda6 (`README.md` one added paragraph; new `docs/readmelink_test.go`); records commit f7a38d9.
- BASE run 2 (W2, alone): same command, exit 1 after 601 s; same cause (`internal/sim` 10 min default timeout). Earlier `internal/sim` times under `-race -count=1` on the same or similar code: 36–90 s (most runs), 263 s (design-doc BASE), 341 s and 474 s (Linux container). Two runs without new evidence: coordinator review of the approach (delivery policy section 10). Next: one diagnostic run (not gate evidence) to find if the package is slow or hangs and if the machine is slow.
- Diagnostic (W3, `proven:integrator` aaa1fa9aa778a6e0c; not gate evidence; files `bin/rl-diag-mr.txt`, `bin/rl-diag-other.txt`, git-ignored): `internal/consensus` 67 s and `internal/chain` 142 s with `-race -count=1` (reference 39–42 s and 47–58 s); `internal/sim` `^TestMR` 170 s pass; `^Test[^M]` reached a 9 min limit while each test still made progress (no hang; slowest test 96 s). Coordinator probe 18:42 UTC: `internal/consensus` 60 s. Other Docker projects of the owner run on the machine (`docker compose ls`); no container of this project. Conclusion: the machine is 1.5–3 times slower than the reference; the baseline failure is the default `go test` time limit, not an assertion and not a hang, and not from this task (the code is the base code).
- Coordinator decision (verification method, no criterion change): the baseline run BASE uses `go test -race -timeout 30m ./...`. The baseline shows which failures exist before the change; the Go default 10 min limit per test binary is a tool default, not a requirement of the profile or the contract. The regression steps keep the commands of the profile table without change.
- BASE run 3 (W4, `proven:integrator` a78406226c525c2c7): `go test -race -timeout 30m ./...` on d6718e6 (`--checkout bin/rl-base`), exit 0; `internal/sim` 530 s; no failure on the base.
- Full regression run on d034b0e (W4; `proven-check regress readme-link --step <name>`, one step at a time, in table order; macOS arm64, Go 1.27.5, Docker Desktop; HEAD 6563f16, code = d034b0e): static 0 (2 s), vuln 0 (2 s), secrets 0 (14 s), test-race 0 (3 s; Go test cache of earlier passes with the same inputs), test-linux 0 (294 s, `-count=1` in the pinned golang container), sim-full 0 (13 s), fuzz 0 (590 s), demo-smoke 0 (164 s), compose-smoke 0 (76 s). 9/9 pass. Records commit 68c25e7. Failed from the baseline: none. Not run: none.
- Record correction: `proven-check set --approval "mandate r11"` (was Q-146; Q-146 is the coordinator log entry; the earlier factory tasks record the mandate revision). Review gate: PASS (0 fail, 0 warn).
- Candidate checks on d034b0e (all exit 0): DOCS `go test -race -count=1 ./docs/...`; LSTREE `100644 blob e98089c5… docs/cft-vs-bft.md`; BLOB `e98089c550236e3c3a24421f3934e0176fd923fb`; SCOPE outside `proven/` only `M README.md`, `A docs/readmelink_test.go`, no `D`; RDIFF one hunk `@@ -108,0 +109,4 @@`, 0 removed lines.
- AC-07 mutants L1..L13 on d034b0e: 13/13 found; `TestReadme_DesignDocLink` failed for each (L5 also `TestReadme_Links`; L7 also `TestDesignDoc_Structure`). `evidence-notes/mutants.md`. Mutant worktree `.claude/worktrees/readme-link-mut` (detached, clean); base worktree `bin/rl-base`. Delivery: AC-01..AC-07 of `goal.md` r3; full regression run `proven-check regress readme-link`.

## Review and minimality
Contract review: `review.md` rounds 1 (CHANGES_REQUIRED) and 2 (PASS). Code review: the delivery.

## Checkpoints and recovery
Contract commits on `main`: 433fa39 (r1), f52376b (r2), and the r3 commit of this session.

## Blockers and next action
None. Next: `/proven:deliver readme-link --factory` (the driver starts it).
Resume: `/proven:deliver readme-link` from a new Opus session in the specified checkout.
