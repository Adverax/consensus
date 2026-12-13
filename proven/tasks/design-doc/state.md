# Task state: design-doc

Status: done
Previous status: in-progress (delivery session 2, 2026-12-13: merge after the approval)
Previous status: ready (owner approval Q-142; elicit session 2026-12-13)
Previous status: parked (OQ-85; answered: the owner approved `docs/cft-vs-bft.md` at commit c2dec26, blob e98089c550236e3c3a24421f3934e0176fd923fb, Q-142; A-08: the next delivery session checks the blob, merges into `main` and sets `done`)
Previous status: in-progress (delivery session, 2026-12-13)
Previous status: ready (issue session, goal r5)
Previous status: planned (plan; no contract)
Last updated: 2026-12-13 (factory delivery session 2, merge after the approval, `/proven:deliver design-doc --factory`)
Plugin version: 3.15.0
Mode: factory, mandate profile r11 (mandate Q-068, Q-069, Q-073; budget Q-081; fuzz times Q-083; checkpoints Q-088; Q-089; design doc Q-138)
Contract: `goal.md` revision 5; approval: mandate r11, issue rule, contract review round 4 (PASS on r4, commit c24f709; r5 = r4 plus the round 4 minor remedies and notes only; `review.md`); answers log Q-140 (coordinator). The owner approved the mandate, not this contract. The owner approves the document itself (R-05, AC-10).
Project profile revision / architecture baseline: r11 / accepted (Q-050..Q-053)
Normative input identities: contracts.md (C1 inv. 9 and 12, C2, C3, C4; no change by this task); ADR-0002, ADR-0005, ADR-0006, ADR-0007 (no change); threat model (T-01, asset A1, T-09, T-12; no change); RISK-05, RISK-16, RISK-31, RISK-32, RISK-43, RISK-44
Base commit: b87e5fc (contract baseline). `main` is at 38f179c; `git diff --name-only b87e5fc 38f179c` has only `proven/` paths, so the code is the same.
Candidate: c2dec26 (`docs/cft-vs-bft.md` blob e98089c550236e3c3a24421f3934e0176fd923fb; records commit be05f9e; the same code is on the merge result 23705e1 and on `main` 6fdcf5d)
Previous candidate: 30e1c34 (blob c446b7157f1c4e56b85fc734a23287644ac21658; code review round 2 PASS with two minor wording items)
Previous candidate: 734378b (blob efa5b39eebff5121e8626ad0d8cc2132372f769d; code review round 1 CHANGES_REQUIRED)
Machine record: `evidence.json` (base b87e5fc, contract r5, approval "mandate r11" as the earlier factory tasks; answers log Q-140)
Candidate identity exclusions: none
Integration checkout/branch: `/Users/romanmiakotin/factory/consensus`, branch `factory/design-doc` (fast-forward to `main` 38f179c at session start)
Protected pre-existing changes: none (clean tree at session start)
Linked risks: RISK-43 (new; reduce and monitor), RISK-44 (new; reduce), RISK-05 (residual accepted, Q-088, Q-138), RISK-16 (accepted), RISK-31 (open), RISK-32 (open)
Owner items: OQ-85 answered Q-142 (approval of blob e98089c5); OQ-86 answered Q-143 (task `readme-link`); OQ-87, OQ-89 answered Q-145 (RAT-28..RAT-201 ratified); OQ-88 answered Q-144 (remove the worktrees after `done`; the factory cannot delete worktrees, so the removal stays with a person); OQ-84 withdrawn (line repair, commit 38f179c; RAT-201, Q-141).
Approved blob check (session 2 start): `git rev-parse factory/design-doc:docs/cft-vs-bft.md` = e98089c550236e3c3a24421f3934e0176fd923fb = approved blob. `main` moved after c2dec26 (62a410d; `git diff --name-only factory/design-doc main` outside `proven/` = only the two task files, so no code changed on `main`): A-08 needs the merge of `main` into `factory/design-doc`, then AC-08 and the regression run on that merge result; AC-03 and AC-09 are not repeated (no file outside `proven/` changed on `main`).

## Model confirmation
| Role | Expected | Actual/confirmed | Verification source |
|---|---|---|---|
| Coordinator (issue session 4eea7f14) | Opus | claude-opus-5-5 | driver record `proven/factory/sessions/4eea7f14-623f-4bc6-a632-2f5cdfcb2953.json` (modelsOk true) |
| `proven:reviewer` contract review rounds 1–4 (a3ba4603562e7f491, a64e732e8d9365b62, aaa27510ad816e319, ae789fe11755d55b4) | Opus | claude-opus-5-5 each | same driver record |
| Coordinator (delivery session 1, 47dda2e0) | Opus | claude-opus-5-5 | driver record `proven/factory/sessions/47dda2e0-d8bb-4f94-9ac7-d6929b7d0ecc.json` (modelsOk true) |
| `proven:reviewer` code review rounds 1–3 (a67663e7abd7cb7f9, a353a2a9bcebfb85c, a807b73380f62f9e6) | Opus | claude-opus-5-5 each | same driver record |
| `proven:integrator`, `proven:clerk` (delivery session 1) | Sonnet | claude-sonnet-5-5 each | same driver record |
| Coordinator (delivery session 2, this session) | Opus | pending (driver) | driver record |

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

## Review round 2 and wording repairs
- Code review round 2 on 30e1c34: PASS, 0 blocker, 0 major, 2 minor (DD-R2-01, DD-R2-02), 2 note. Coordinator decision: repair the two minor items before the approval request, because the owner approves the exact blob.
- Repairs by `proven:integrator` agent a6cdc151abdba71cd (model pending (driver)): candidate c2dec26; `git diff --name-only 30e1c34 c2dec26` outside `proven/` = `docs/cft-vs-bft.md` only (the check did not change). Coordinator check: `git diff --name-only b87e5fc c2dec26` outside `proven/` = the two task files (the worker's note about `README.md` was wrong; SCOPE.log agrees).
- Evidence on c2dec26 (each exit 0): DOCS, TESTALL, LINKS, SCOPE; control C1 and mutants D6, D7, D9, D26 (only text near them moved; `evidence-notes/mutants-r3/`); full regression run 9/9 exit 0: static 2 s, vuln 2 s, secrets 21 s, test-race 3 s, test-linux 373 s, sim-full 21 s, fuzz 590 s, demo-smoke 175 s, compose-smoke 100 s. Words: 2573.

## Review round 3 (final candidate)
- Code review round 3 on c2dec26: PASS, 0 blocker, 0 major, 0 minor, 2 note (DD-R3-01, DD-R3-02; no change). Reviewer `proven:reviewer` agent a807b73380f62f9e6 (model pending (driver)). Identity checked again after the review: tree d608df060b20b8c9ba5d414df060811e84e1f804, blob e98089c5…; code at HEAD equals c2dec26.

## Acceptance status on c2dec26
| AC | Result | Evidence |
|---|---|---|
| AC-01..AC-04 | pass | DOCS (`go test -race -count=1 ./docs/...`, A-05 check `docs/designdoc_test.go`) |
| AC-05 (a)–(g) | pass | DOCS |
| AC-05 (h) | pass | regression steps REG.* 9/9 exit 0 |
| AC-05 (i) | pass | LINKS |
| AC-06 | pass | SCOPE (only the two task files outside `proven/`) |
| AC-07 | pass | mutants D1..D46 46/46 on 30e1c34 (check code unchanged at c2dec26), control C1 and D6, D7, D9, D26 on c2dec26 (`evidence-notes/`) |
| AC-08 | pass | DOCS, TESTALL on c2dec26; DOCS2, TESTALL2 on the merge result 23705e1 (session 2) |
| AC-09 | pass | code review rounds 1–3 (`review.md`), round 3 PASS |
| AC-10 | pass | (a) owner approval Q-142 of blob e98089c5; (b) BLOB on 23705e1 and BLOBMAIN on `main` 6fdcf5d = e98089c550236e3c3a24421f3934e0176fd923fb; (c) not applicable (no change request) |

Security: no new asset, trust boundary or untrusted input (goal §Security); the public-text rules (no secret, key, URL, local path, TZ text) are in the A-05 check, and the secrets step (gitleaks) passed. Not applicable: injection, authorization, SSRF, data exposure beyond the public-text rules (the task adds a document and a test that reads repository files).
Risks examined: RISK-43 and RISK-44 stay open with their responses (RISK-44: the owner reading for OQ-85 is a part of the response); RISK-05, RISK-16, RISK-31, RISK-32 no change. No new risk.
Contracts: no interface contract change (the document structure of goal r5 §Interface contracts is kept; C1..C11 no change). ADR: none (no architecture decision).
Not necessary code removed in review: the double white-space join and the duplicate banned-word function (DD-R1-07).

## Branches and records
- `factory/design-doc` holds the candidate c2dec26 (the document and the check) and the records; it contains `main`.
- `main` holds the task records only (commit eb3d9a8, copied from the branch tip 96b7043 through the worktree `bin/dd-rec`; `git diff main factory/design-doc` outside `proven/` = the two task files). The document is not in `main` (A-08).
- Worktrees of this task: `bin/dd-base` (b87e5fc), `bin/dd-mut` (c2dec26 plus the ignored `.demo/genesis.json`), `bin/dd-rec` (96b7043); removal in OQ-88.

## Next (A-08)
1. The owner answers OQ-85 in a `/proven:elicit factory` session; that session records the answer, and the task becomes `ready`.
2. The next `/proven:deliver design-doc --factory`: check that the blob of `docs/cft-vs-bft.md` on `factory/design-doc` equals the approved blob. If `main` moved after c2dec26, merge `main` into `factory/design-doc` and repeat AC-08 and the regression run on the merge result (and AC-03, AC-09 for packages changed on `main`). Then the integrator merges into `main`, checks AC-10 (b) on `main`, runs the smoke set, and the task becomes `done`.
3. If the owner asks for changes: a new candidate repeats AC-01..AC-09 and a new approval row names the new blob (AC-10 (c)).

## Session 2 work plan (after Q-142)
One writer: `proven:integrator` (Sonnet) in `/Users/romanmiakotin/factory/consensus`, branch `factory/design-doc` (tip ac487ee before the session records).
1. Merge `main` (62a410d) into `factory/design-doc` (records only; conflicts only in `proven/`).
2. On the merge result: AC-08 again (`DOCS2`: `go test -race -count=1 ./docs/...`; `TESTALL2`: `go test -count=1 ./...`), AC-10 (b) (`BLOB`: `git rev-parse HEAD:docs/cft-vs-bft.md`), and the full regression run `proven-check regress design-doc --fresh` (all nine steps again, A-08).
3. After the done gate: merge `factory/design-doc` into `main`, AC-10 (b) on `main` (`BLOBMAIN`), and the smoke set of the profile on `main`.

## Session 2 results (macOS host, Go as in session 1; Linux step in the pinned golang container)
- Integrator `proven:integrator` agent a7a605d1b8446a124 (model pending (driver)): merge of `main` 62a410d into `factory/design-doc` = 23705e1, no conflicts; `git diff --name-only main 23705e1` = the two task files and this `state.md`. On 23705e1 (each exit 0, `proven-check run`): DOCS2 `go test -race -count=1 ./docs/...` 2.2 s; TESTALL2 `go test -count=1 ./...` 45.5 s; BLOB `git rev-parse HEAD:docs/cft-vs-bft.md` = e98089c5…; full regression run `proven-check regress design-doc --fresh` 9/9 exit 0, 1453 s: static 3 s, vuln 2 s, secrets 57 s, test-race 5 s, test-linux 481 s, sim-full 67 s, fuzz 593 s, demo-smoke 159 s, compose-smoke 89 s. Records commit 0dcbb21.
- Coordinator check: `git diff c2dec26 0dcbb21` outside `proven/` is empty (the reviewed code and document are the tested ones); `proven-check task design-doc --gate done` PASS on 0dcbb21.
- Integrator `proven:integrator` agent a429bf867c46274db (model pending (driver)): `git merge --no-ff factory/design-doc` into `main` = 6fdcf5d; `git diff --stat 0dcbb21 6fdcf5d` empty; `git diff --stat c2dec26 6fdcf5d -- . ':!proven'` empty. BLOBMAIN on 6fdcf5d = e98089c5… (exit 0). Smoke set on `main` 6fdcf5d: `go build ./...` 0, `go vet ./...` 0, sim S-F1..S-F6 seed 42 all 0 (PASS), determinism pair seed 7 identical (`diff` exit 0), `make demo-smoke` 0 (163 s) — `evidence-notes/smoke-main.md` (commit a9c791d).
- Coordinator check on `main` a9c791d: blob e98089c5…; code equals c2dec26; `proven-check task design-doc --gate done` PASS.
- Failures from the baseline: none. Not run: none of the gate.

## Branches and records (session 2)
- `main` holds the document, the check and the records (merge 6fdcf5d). `factory/design-doc` stays at 0dcbb21 (contained in `main`); a person can delete it.
- Worktrees `bin/dd-base`, `bin/dd-mut`, `bin/dd-rec`: the owner allowed the removal (Q-144); the factory cannot delete worktrees, so a person runs the commands of OQ-88.
