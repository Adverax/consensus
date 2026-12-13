# Review package: task spec-map (reviewer handoff, clerk facts only)

This file is a bounded handoff. It gives facts and paths. It is not a review verdict.

## 1. Identity

- Base: 652f82d116d8b8ea855ebe5e3bc6deacbf5a799a
- Candidate commit: 7f4bd340416e068c3e1b813beff428921d4d958c
- Candidate tree: 3dd1780c89c169c565cafcc894c09a58881b0084
- HEAD: 63d277d4c3917815e267e238f8378b90a54f9cc7
- `git diff 7f4bd34 HEAD -- . ':!proven'`: empty (`--stat` prints nothing). HEAD has no non-`proven/` change after the candidate.
- `git diff --stat 7f4bd34 dced849 -- . ':!proven'`: empty. `git diff --stat 652f82d f966c28 -- . ':!proven'`: empty (relevant for the places where evidence ran, see section 5).

`git diff --name-status 652f82d 7f4bd34` (16 paths):

    A  docs/spec-map.md
    A  docs/specmap_test.go
    A  internal/consensus/specmap_facts_test.go
    M  proven/plan.md
    M  proven/project.md
    M  proven/ratification.md
    M  proven/requirements.md
    M  proven/risks.md
    A  proven/tasks/spec-map/evidence-notes/ac02d.json
    A  proven/tasks/spec-map/evidence-notes/ac02d.md
    A  proven/tasks/spec-map/evidence-notes/mutants.md
    A  proven/tasks/spec-map/evidence.json
    A  proven/tasks/spec-map/goal.md
    A  proven/tasks/spec-map/outcome.json
    A  proven/tasks/spec-map/review.md
    A  proven/tasks/spec-map/state.md

`git diff --name-status 652f82d 7f4bd34 -- . ':!proven'` (3 paths, all added):

    A  docs/spec-map.md
    A  docs/specmap_test.go
    A  internal/consensus/specmap_facts_test.go

## 2. Untracked and modified files at HEAD (`git status --short`)

    M  proven/factory/denials.md                                          (modified, not staged)
    ?? proven/factory/sessions/0e5bf1a6-8330-4d64-828d-01da6eeca40f.json
    ?? proven/factory/sessions/45ea4756-fb86-4c67-b11d-86ee3018c746.json
    ?? proven/factory/sessions/a74fff7c-2626-4f41-a834-3d37b0c9a44f.json
    ?? proven/factory/sessions/eb104da2-57bc-4802-9308-ca0d96c0744a.json
    ?? proven/tasks/demo/evidence-notes/e2e_head.tmp

All six are outside the task: five are `proven/factory/*` driver records; one is `proven/tasks/demo/evidence-notes/e2e_head.tmp` (task demo). No untracked file is in the scope of spec-map. No `.go`, `docs/` or other product path is dirty.

## 3. AC-05 (a) facts

`git diff --name-only 652f82d 7f4bd34 -- '*.go'` lists 2 files:

- `docs/specmap_test.go`: `git cat-file -e 652f82d:docs/specmap_test.go` exit 128 ("exists on disk, but not in '652f82d'"). It did not exist at the base.
- `internal/consensus/specmap_facts_test.go`: `git cat-file -e 652f82d:internal/consensus/specmap_facts_test.go` exit 128 (not in '652f82d'). It did not exist at the base.

Fact: both listed `.go` files are new `_test.go` files. No non-test `.go` file is in the diff. No `_test.go` file that existed at 652f82d is in the diff.

## 4. Product-side diff

- Patch file: `proven/tasks/spec-map/evidence-notes/review-diff.patch`
- Command: `git diff 652f82d 7f4bd34 -- . ':!proven'`
- Line count: 1141 (the file and the command output both give 1141 lines)
- SHA-256 of the command output and of the file are equal: e964e18a48f57f98e5530ef1408aa68e5bd9313f8efde37dc1c91f550fedfe8a
- Parts: `docs/spec-map.md` (181 added lines), `docs/specmap_test.go` (813 added lines), `internal/consensus/specmap_facts_test.go` (129 added lines).

## 5. Verification evidence (`proven/tasks/spec-map/evidence.json`)

Record: base 652f82d; contract revision 3, approval "mandate r10"; candidate 7f4bd34 / tree 3dd1780. 10 items, all exit 0.

| id | kind | step | command | exit | ran on commit |
|---|---|---|---|---|---|
| BASE | baseline | - | `go test -race ./...` | 0 | f966c28 |
| REG.static | full-regression | static | `make check` | 0 | dced849 |
| REG.vuln | full-regression | vuln | `make vuln` | 0 | dced849 |
| REG.secrets | full-regression | secrets | `make secrets` | 0 | dced849 |
| REG.test-race | full-regression | test-race | `go test -race ./...` | 0 | dced849 |
| REG.test-linux | full-regression | test-linux | `make test-linux` | 0 | dced849 |
| REG.sim-full | full-regression | sim-full | `make sim-full` | 0 | dced849 |
| REG.fuzz | full-regression | fuzz | `make fuzz FUZZTIME=30s` | 0 | dced849 |
| REG.demo-smoke | full-regression | demo-smoke | `make demo-smoke` | 0 | dced849 |
| REG.compose-smoke | full-regression | compose-smoke | `make compose-smoke` | 0 | dced849 |

Identity facts: no item names the candidate commit 7f4bd34 itself. The regression items name dced849 and BASE names f966c28. Non-`proven/` diffs are empty for 7f4bd34..dced849 and for 652f82d..f966c28 (section 1). `state.md` line 38 says BASE ran on f966c28 with code = 652f82d, on macOS. `state.md` line 13 says the candidate has code = d54b4ea.

Logs (10 files, in `proven/tasks/spec-map/evidence/`): `BASE.log`, `REG.static.log`, `REG.vuln.log`, `REG.secrets.log`, `REG.test-race.log`, `REG.test-linux.log`, `REG.sim-full.log`, `REG.fuzz.log`, `REG.demo-smoke.log`, `REG.compose-smoke.log`.

Notes:

- `proven/tasks/spec-map/evidence-notes/ac02d.md` (12 lines) and `ac02d.json`: AC-02 (d) note.
- `proven/tasks/spec-map/evidence-notes/mutants.md` (24 lines): AC-06 mutant results (the commit message of 7f4bd34 says K1..K20, all detected; not re-read for this package).

## 6. Contracts

- Task contract: `proven/tasks/spec-map/goal.md`, "Contract revision: 3", Status: ready, Approval: "mandate r10, issue rule, contract review round 2 ... The owner approved the mandate, not this contract." Blob (`git rev-parse HEAD:proven/tasks/spec-map/goal.md`): a47e217aa1fae071d3c32f5bee09a5156cb6ea18
- Interface contract: `proven/architecture/contracts.md`, blob (`git rev-parse HEAD:proven/architecture/contracts.md`): 2d8ea869373e4492bac02f9969baedf5221ded51. Its Status line gives revision 22 (accepted (mandate), task demo, RAT-175). `git diff --stat 652f82d 7f4bd34 -- proven/architecture` is empty: the task did not change it.

## 7. Pre-review check

`proven-check task spec-map --gate review`: `proven-check task spec-map --gate review: PASS (0 fail, 0 warn)`, exit 0.

| Required item | Found |
|---|---|
| BASE | yes: item BASE, exit 0, on f966c28 (code = 652f82d) |
| nine regression steps on the candidate | yes: 9 items, steps static, vuln, secrets, test-race, test-linux, sim-full, fuzz, demo-smoke, compose-smoke; all exit 0; on dced849 (code-equal to 7f4bd34, section 1) |
| AC-02 (d) note | yes: `evidence-notes/ac02d.md` |
| AC-06 mutants note | yes: `evidence-notes/mutants.md` |
| OQ-77 row in `proven/owner-queue.md` | yes: row exists, type approval, status `open`, Q- cell "-" (source: goal.md r3 R-04, AC-04 (d), A-03; RISK-41) |

Missing items: none found against this list. Facts for the reviewer, not gaps in the list: the regression items name dced849 and not 7f4bd34; OQ-77 is `open` (the owner has not answered; due at the release gate, first push). I did not compare the nine steps with the "Regression steps" table of `proven/project.md`; the gate command passed.

Long checks: none running. All recorded runs ended.
