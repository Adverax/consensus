# Task state: design-doc

Status: in-progress
Previous status: ready (issue session, goal r5)
Previous status: planned (plan; no contract)
Last updated: 2026-12-13 (factory delivery session, `/proven:deliver design-doc --factory`)
Plugin version: 3.15.0
Mode: factory, mandate profile r11 (mandate Q-068, Q-069, Q-073; budget Q-081; fuzz times Q-083; checkpoints Q-088; Q-089; design doc Q-138)
Contract: `goal.md` revision 5; approval: mandate r11, issue rule, contract review round 4 (PASS on r4, commit c24f709; r5 = r4 plus the round 4 minor remedies and notes only; `review.md`); answers log Q-140 (coordinator). The owner approved the mandate, not this contract. The owner approves the document itself (R-05, AC-10).
Project profile revision / architecture baseline: r11 / accepted (Q-050..Q-053)
Normative input identities: contracts.md (C1 inv. 9 and 12, C2, C3, C4; no change by this task); ADR-0002, ADR-0005, ADR-0006, ADR-0007 (no change); threat model (T-01, asset A1, T-09, T-12; no change); RISK-05, RISK-16, RISK-31, RISK-32, RISK-43, RISK-44
Base commit: b87e5fc (contract baseline). `main` is at 38f179c; `git diff --name-only b87e5fc 38f179c` has only `proven/` paths, so the code is the same.
Candidate: 30e1c34 (`docs/cft-vs-bft.md` blob c446b7157f1c4e56b85fc734a23287644ac21658; records commit 11cc0e5)
Previous candidate: 734378b (blob efa5b39eebff5121e8626ad0d8cc2132372f769d; code review round 1 CHANGES_REQUIRED)
Machine record: `evidence.json` (base b87e5fc, contract r5, approval "mandate r11" as the earlier factory tasks; answers log Q-140)
Candidate identity exclusions: none
Integration checkout/branch: `/Users/romanmiakotin/factory/consensus`, branch `factory/design-doc` (fast-forward to `main` 38f179c at session start)
Protected pre-existing changes: none (clean tree at session start)
Linked risks: RISK-43 (new; reduce and monitor), RISK-44 (new; reduce), RISK-05 (residual accepted, Q-088, Q-138), RISK-16 (accepted), RISK-31 (open), RISK-32 (open)
Owner items: OQ-84 withdrawn (resolved by the line repair, commit 38f179c). The delivery adds the AC-10 approval row and the A-07 README-link decision row (A-08).

## Model confirmation
| Role | Expected | Actual/confirmed | Verification source |
|---|---|---|---|
| Coordinator (issue session 4eea7f14) | Opus | claude-opus-5-5 | driver record `proven/factory/sessions/4eea7f14-623f-4bc6-a632-2f5cdfcb2953.json` (modelsOk true) |
| `proven:reviewer` contract review rounds 1–4 (a3ba4603562e7f491, a64e732e8d9365b62, aaa27510ad816e319, ae789fe11755d55b4) | Opus | claude-opus-5-5 each | same driver record |
| Coordinator (this delivery session) | Opus | pending (driver) | driver record |

## Current design and decisions
No architect session: the contract fixes the sections, the check rules and the scope; the task adds one public document and one test-only check, with no boundary, data or security decision. No ADR. Interface contract: the document structure of goal r5 §Interface contracts (accepted with the contract). Mandate decisions A-01..A-08 (RAT-193..RAT-200), pending ratification.

## Work plan
Sequential, one writer (parallel work gives no benefit: the check depends on the document).
- Worker `proven:integrator` (Sonnet), checkout `/Users/romanmiakotin/factory/consensus`, branch `factory/design-doc`. Owned paths: `docs/cft-vs-bft.md`, `docs/designdoc_test.go` (or a similar new test file in package `docs`), `proven/tasks/design-doc/evidence/`, `proven/tasks/design-doc/evidence-notes/`. ACs: AC-01..AC-08. Mutant worktrees outside the tracked tree under `bin/` (ignored path, as earlier tasks).
- Baseline: the task records its own run `BASE` (`go test -race ./...` on b87e5fc). "Without CI": the readme full regression run on 3363afa (2026-12-13, 9/9 exit 0, includes `make vuln` and the end-to-end steps) is less than one day old; the code outside `proven/` at b87e5fc equals 3363afa (`git diff --name-only 3363afa b87e5fc` has only `proven/` paths).

## Evidence (candidate 734378b, macOS host, Go 1.27.5; Linux step in the pinned golang container)
Worker: `proven:integrator` agent a216bf7182d19f7a3 (model pending (driver)). Worktrees: `bin/dd-base` (b87e5fc), `bin/dd-mut` (734378b, holds the ignored scratch file `.demo/genesis.json` for D23).
- BASE `go test -race ./...` on b87e5fc (`--checkout bin/dd-base`): exit 0. No baseline failure.
- DOCS `go test -race -count=1 ./docs/...`: exit 0 (AC-01..AC-05 (a)–(g), A-05 check `docs/designdoc_test.go`, seven `TestDesignDoc_*` tests).
- TESTALL `go test ./...`: exit 0 (AC-08).
- LINKS `git ls-files --error-unmatch README.md docs/spec-map.md proven/architecture/adr/ADR-0005-wal-sign-order.md`: exit 0 (AC-05 (i)).
- SCOPE `git diff --name-only b87e5fc 734378b`: exit 0; only `docs/cft-vs-bft.md`, `docs/designdoc_test.go` and `proven/` paths (AC-06).
- Mutants D1..D45: 45/45 detected; control C1 passes (`evidence-notes/mutants.md`; AC-07).
- Full regression run (`proven-check regress design-doc --step <s>`), 9/9 exit 0: static 4 s, vuln 2 s, secrets 21 s, test-race 4 s (Go test cache for unchanged packages), test-linux 389 s, sim-full 14 s, fuzz 588 s, demo-smoke 159 s, compose-smoke 79 s (AC-05 (h)).
- Document: 2426 words (`wc -w`; the check counts words outside fenced blocks).
- Not run: none of the automated items. AC-09 (review) and AC-10 (owner approval) follow.

## Review round 1 and repairs
- Code review round 1 on 734378b: CHANGES_REQUIRED, 0 blocker, 1 major (DD-R1-09, records only: RAT-201, Q-141, X-01 resolved), 5 minor, 4 note (`review.md`).
- Repairs by `proven:integrator` agent a298229ae04992765 (model pending (driver)): candidate 30e1c34; `git diff --name-only 734378b 30e1c34` outside `proven/` = the two task files only.
- Evidence on 30e1c34 (each exit 0): DOCS, TESTALL, LINKS (same three targets), SCOPE (two task files and `proven/` only); mutants D1..D46 46/46 detected, control C1 passes, raw output `evidence-notes/mutants-r2/`; full regression run 9/9 exit 0: static 3 s, vuln 2 s, secrets 24 s, test-race 3 s (cache except `docs`), test-linux 471 s (fresh), sim-full 23 s, fuzz 589 s, demo-smoke 155 s, compose-smoke 77 s. BASE stays on b87e5fc. Words: 2573.

## Next
Review gate, then code review round 2 (the repairs, and a new read of the full document) by a new `proven:reviewer`.
