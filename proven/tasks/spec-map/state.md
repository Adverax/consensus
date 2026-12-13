# Task state: spec-map

Status: done
Previous status: in-progress (delivery session)
Previous status: ready (issue session)
Previous status: planned (plan; no contract)
Last updated: 2026-12-13 (factory delivery session, `/proven:deliver spec-map --factory`)
Plugin version: 3.15.0
Mode: factory, mandate profile r10 (mandate Q-068, Q-069, Q-073; budget Q-081; fuzz times Q-083; checkpoints Q-088; Q-089)
Contract: `goal.md` revision 3; approval: mandate r10, issue rule, contract review round 2 (PASS on r2; r3 = r2 plus the round 2 minor remedies and notes only; `review.md`). The owner approved the mandate, not this contract.
Project profile revision / architecture baseline: r10 / accepted (Q-050..Q-053)
Normative input identities: contracts.md r22 (§C1 inv. 3, 4 (r17), 6, 7, 8, 9, 10, 11, 13, 14; no change by this task); consensus-core goal r4 (R-02, A-04, A-05); lock-properties goal r7 ("Accepted input"); vote-conflicts goal r3 and design-note §5; ADR-0001, ADR-0003 (no change)
Base commit: 652f82d (`main`; code outside `proven/` = demo candidate e4e0789)
Candidate: 56599c9dd348e430b75bff56ad7c6cafee3f5fb3 (tree 8097fc7969422560b92ea2433817763868ce8be8; code = f872b16; changed paths vs 652f82d: `docs/spec-map.md`, `docs/specmap_test.go`, `internal/consensus/specmap_facts_test.go`). Earlier candidates: 7f4bd34 (review round 1), f8be730 (review round 2).
Machine record: `evidence.json` (base 652f82d, contract 3, approval "mandate r10")
Candidate identity exclusions: none
Integration checkout/branch: `/Users/romanmiakotin/factory/consensus`, branch `factory/spec-map` from `main` bc43bef (bc43bef = 652f82d outside `proven/`; `git diff --stat 652f82d bc43bef -- . ':!proven'` empty)
Without-CI rule (delivery policy §4): code at 652f82d = demo candidate e4e0789 (diff outside `proven/` empty); `make vuln` and the full e2e (demo-smoke, compose-smoke) passed on e4e0789 on 2026-12-13 08:46–09:04 UTC (`proven/tasks/demo/evidence.json` REG.*), less than one day before this session: no extra run.
Workers: one `proven:integrator` (Sonnet) in the integration checkout; sequential (one document and one check file; no parallel slice of value). Write paths: `docs/spec-map.md`, the new A-04 check file, optional new `_test.go` in `internal/consensus`; temporary mutant worktree `bin/sm-mut` (never committed). Acceptance IDs: AC-01..AC-06 (AC-07 reviewer).
Protected pre-existing changes: `proven/factory/denials.md` and `proven/factory/sessions/*` (driver records; not task files; not staged by this task); untracked `proven/tasks/demo/evidence-notes/e2e_head.tmp` (OQ-76)
Linked risks: RISK-41 (new, open; reduce: release tag only, limit stated, owner check row at the release gate), RISK-09 (open; no change)

## Model confirmation
| Role | Expected | Actual/confirmed | Verification source |
|---|---|---|---|
| Coordinator (issue session) | Opus | claude-opus-5-5 (session model) | driver record `proven/factory/sessions/` (driver) |
| `proven:reviewer` contract review round 1 (aee00fc6207ff1913), round 2 (aaef18fddf4e7fab7) | Opus | claude-opus-5-5 (ok) | driver record `proven/factory/sessions/45ea4756-fb86-4c67-b11d-86ee3018c746.json` (modelsOk true) |
| Coordinator (delivery session) | Opus | pending (driver) | driver record |
| `proven:integrator`, `proven:clerk`, `proven:reviewer` (delivery) | Sonnet, Sonnet, Opus | pending (driver) | driver record |

## Current design and decisions
No ADR and no contract change: the task adds one public document (`docs/spec-map.md`) and a test-only check. Mandate decisions A-01..A-05 (RAT-179..RAT-183), pending ratification.

## Interface contracts
`goal.md` §Interface contracts (accepted with the contract under the mandate): the form of `docs/spec-map.md` (sections, table columns, reference formats of A-04). No change of C1..C11.

## Evidence
Contract reviews: `review.md` rounds 1–2.
- BASE (baseline): `go test -race ./...` on f966c28 (code = 652f82d), macOS, exit 0 — `evidence/BASE.log`.
- First candidate 7f4bd34 (code d54b4ea): integrator checks, AC-02 (d) 49 tests, mutants K1..K20 — replaced by the entries of "Blockers and next action" below (repairs after review rounds 1 and 2). The current values are in `evidence-notes/ac02d.md` and `evidence-notes/mutants.md`.
- Mutant worktree `bin/sm-mut` (never committed).
- R-03 code facts: (a) `Valid` computed once per kept proposal (`consensus.go:426-431`), recorded as implementation choice (C1 inv. 1, C2 App determinism); (b) first-time flags restart after restore (`consensus.go:205,322`), recorded as deviation D-5 (C1 Snapshot fields, inv. 7, 8). No difference without an accepted clause found by the integrator; AC-07 reviewer re-checks.
- AC-04 (d): owner queue row OQ-77 (open).

## Review and minimality
Contract review round 1 FAIL (1 major, 6 minor, 2 notes), round 2 PASS (7 minor, 5 notes; remedied in r3).

## Checkpoints and recovery
Issue session records committed on `main`.

## Blockers and next action
Delivery started 2026-12-13: branch `factory/spec-map`; integrator (agent aebe0cedb9d184a90) did baseline run, map, A-04 check, AC-02 (d) command, mutants K1..K20 (commits d54b4ea, 7f4bd34). Full regression run on 7f4bd34 (run on dced849, same code): 9/9 steps exit 0 (commit 63d277d). Review gate PASS. Code review round 1: CHANGES_REQUIRED (0 blocker, 1 major SM-R1-01, 7 minor, 2 notes; `review.md`). Coordinator ruling SM-R1-03: D-5 is given by C1 Snapshot and inv. 8; no park. Repairs (integrator agent ae2a6f8e9a72f28ac): commits 615a7ee, 25b04cb (code), f8be730 (mutants.md). On 25b04cb: `gofmt -l` clean, `go vet ./...`, `go test -race ./...`, `make check` pass (integrator, not recorded runs); `docs` check 6 tests; AC-02 (d) 54 named tests, 54 pass events, 0 fail, 0 skip (`evidence-notes/ac02d.md`); mutants K1..K22 and K23b detected (`evidence-notes/mutants.md`). Coordinator ruling on K23 (remove the code reference of a Differences row): not an A-04 failure class (A-04 asks for code references only in `rule`, `state` and external-function rows; references that are present in Differences rows are checked, K23b); the K23 mutant text of the repair brief was wrong, no check added. `bin/sm-mut` holds one untracked scratch file `zz_tmp_linux_test.go` (K21; separate module, not in the candidate). Full regression run on f8be730 (ran on 56496d4, same code): 9/9 steps exit 0 (commit 2cf0ad0; demo-smoke and compose-smoke ran one after the other per `runs.jsonl`). Review gate PASS. Code review round 2: PASS (0 blocker, 0 major; minor SM-R2-01..03 accepted for repair, notes SM-R2-04..06; `review.md`). OQ-77 extended with the "Algorithm 1 lines" column check (SM-R2-03). Repairs SM-R2-01..03 (integrator agent abc9d4971dff7dbab): commit f872b16 (`docs/spec-map.md` 12 lines, `docs/specmap_test.go` +4/−0 net: arXiv ID presence check), 56599c9 (`mutants.md`). `gofmt`, `go vet ./docs/`, `go test -race -count=1 ./docs/ ./internal/consensus/`, `make check` pass (integrator). Mutants K1..K22, K23b, K18b detected on f872b16; this run applied the mutants in groups on different rows (distinct messages per mutant), not one at a time; the one-at-a-time run of K1..K22, K23b is on 25b04cb, and f872b16 differs from it in the check only by one added failure path (SM-R2-01), so no detection can be lost (coordinator assessment). AC-02 (d) not rerun: the set of named tests did not change (54 tests on 25b04cb). Full regression run on 56599c9 (ran on a31f459, same code): 9/9 steps exit 0 — static 1 s, vuln 2 s, secrets 8 s, test-race 3 s (unchanged packages from the Go test cache; `docs` ran fresh), test-linux 342 s, sim-full 21 s, fuzz 592 s, demo-smoke 163 s, compose-smoke 84 s; macOS host and Linux `golang` container (test-linux, compose); logs `evidence/REG.<step>.log`; commit 67e1251. No unsatisfactory result; no failure from the baseline. Review gate PASS. Code review round 3 (agent a23ccef4fe5f88a5b): PASS, 0 blocker, 0 major, notes SM-R3-01..03 recorded. Repair patch for the reviewer regenerated with `git diff --output` (the clerk copy did not agree; sha256 66296e63…).

## Acceptance evidence (candidate 56599c9)
- AC-01: `docs/specmap_test.go` `TestSpecMap_LineTable`, `TestSpecMap_ExternalFunctions` (REG.test-race, REG.test-linux); structure rows checked by the AC-07 reviewer (round 1 row table).
- AC-02: (a)–(c) `TestSpecMap_References`; (d) `evidence-notes/ac02d.md` (54 named tests, 54 pass, 0 fail, on 25b04cb; the named set did not change after it) and the regression run.
- AC-03: review rounds 1–3 (reviewer); references by `TestSpecMap_References`.
- AC-04: (a), (b) `TestSpecMap_TLA`, `TestSpecMap_References`; (c) reviewer; (d) owner queue OQ-77 (open; release gate).
- AC-05: (a) `git diff --name-status 652f82d 56599c9 -- . ':!proven'` = 3 added files (`evidence-notes/review-package-r3.md`); (b) `TestSpecMap_PublicText`, `TestSpecMap_ArxivVersion` and reviewer; (c) full regression run 9/9.
- AC-06: `evidence-notes/mutants.md` (K1..K22, K23b one at a time on 25b04cb; K1..K22, K23b, K18b in groups on f872b16).
- AC-07: `review.md` rounds 1–3; no blocker or major at 56599c9.
- Security: N/A (no new asset, trust boundary or untrusted input; no product code change; gitleaks step passed). Threat model: no change needed.
- Not available (C-04): the TLA+ file and the paper by network — owner check OQ-77, RISK-41 open.

Records: RAT-184 (D-5 ruling), Q-135; OQ-77, OQ-78 (ratification RAT-179..RAT-184), OQ-79 (worktree `bin/sm-mut`); plan, project task sequence, requirements register (F-19, S-07, spec-map rows `verified`), risks (RISK-41 stays open, RISK-09 no change) updated.
ADR: none (no important architecture decision; a document and a test-only check). Interface contracts: the map form of goal §Interface contracts; the candidate agrees (review round 2 "Contract agreement"); C1..C11 unchanged.
Minimality: 3 new files; checks beyond A-04 removed in round 1; one unnecessary test removed (SM-R1-08).
Done gate: `proven-check task spec-map --gate done` PASS (exit 0) on 24ea92b and 116ed58. Merged into `main` by the integrator (agent a93f56fa5f724f7a4): merge commit 0c66f33 (`--no-ff`); `git diff --stat 56599c9 0c66f33 -- . ':!proven'` empty. Smoke set on `main` 0c66f33: `go build ./...` 0, `go vet ./...` 0, sim S-F1..S-F6 seed 42 all 0, determinism pair seed 7 identical, `make demo-smoke` 0 — `evidence-notes/smoke-main.md` (commit 5bb28a1). `proven-check project` PASS (0 fail). Checkout left on `main`.
Next: the driver selects the next task (readme).
No blocker. Notes for the delivery: no network (C-04); a difference from Algorithm 1 that no accepted decision gives parks the task (§Stop), also for the two code facts of R-03; the delivery adds the owner queue row of AC-04 (d).
Next: `/proven:deliver spec-map --factory` (the driver starts it).
Resume: `/proven:deliver spec-map` from a new Opus session in `/Users/romanmiakotin/factory/consensus`.
