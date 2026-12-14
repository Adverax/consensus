# Identity: pre-push-maint, review round 1

Written by `proven:clerk`. Facts only; no verdict.

## Identities

| Item | Value |
|---|---|
| Base | c7f3841 |
| Candidate (code identity) | 464512f (full: 464512fad8657e9d65d4ffbaa0f2142d46fca47c) |
| Candidate tree (`git rev-parse 464512f^{tree}`) | 60c656e6ba951721c00b5d11169e1626c7961339 |
| HEAD | 851a1912df8911c45707381fb7d5506d38bc94d7 |
| Branch | factory/pre-push-maint |
| `evidence.json` candidate | commit 464512fad8657e9d65d4ffbaa0f2142d46fca47c, tree 60c656e6ba951721c00b5d11169e1626c7961339 |
| Changes after the candidate (`git diff --name-only 464512f HEAD`) | 24 paths, 0 outside `proven/` |
| Changes outside `proven/` between 251c206 and 464512f | 0 (`git diff --name-only 251c206 464512f -- . ':!proven'` is empty) |
| Files of the 53 R-06 files changed after db32424 | 0 |

## Commits `git log --oneline c7f3841..HEAD`

```
851a191 pre-push-maint: state after verification on 464512f
8c07bcc pre-push-maint: verification records on 464512f
464512f pre-push-maint: threat model r15 (R-03), profile ADR-0008 line (R-04), RAT-221, RAT-222, Q-166
31115bd pre-push-maint: delivery records (checks, AC-03, AC-04)
251c206 pre-push-maint: R-01, R-02, R-05, R-07
db32424 pre-push-maint: R-06 home path markers (A-04)
4dc2485 proven: pre-push-maint contract r2 ready (mandate r11, issue rule; contract review round 3 PASS)
```

## `git status --porcelain --untracked-files=all` outside `proven/factory/`

Empty (0 lines). Total status lines: 2, both under `proven/factory/` (driver records: `denials.md` modified; one new session file).

## Changed paths `git diff --name-status --no-renames c7f3841 464512f`

Total: 85 paths = 3 outside `proven/` + 53 R-06 files + 29 other `proven/` files.

### (a) Outside `proven/` (3)

```
M	CLAUDE.md
M	Makefile
M	README.md
```

### (b) The 53 R-06 files of commit db32424 (all status M)

db32424 changes 63 files, all under `proven/`. 53 are the R-06 marker replacements; the other 10 are coordinator or task records (listed in (c)). Over the 53 files: 897 insertions, 897 deletions.

```
proven/releases/v1.0.0/evidence/step5-test-linux.log
proven/releases/v1.0.0/proven-check-project.txt
proven/releases/v1.0.0/scope-evidence.md
proven/tasks/block-sync/review-evidence/round1/identity.md
proven/tasks/block-sync/review-evidence/round1/inputs.md
proven/tasks/block-sync/state.md
proven/tasks/byzantine-nodes/review-evidence/round1/contracts.md
proven/tasks/byzantine-nodes/review-evidence/round1/verification.md
proven/tasks/chain-commit/review-package.md
proven/tasks/client-api/evidence-notes/mut-M11-r3.log
proven/tasks/client-api/evidence-notes/mut-M11.log
proven/tasks/client-api/evidence-notes/mut-M24-r3.log
proven/tasks/client-api/evidence-notes/mut-M24.log
proven/tasks/client-api/review-evidence/round2/identity.md
proven/tasks/client-api/review-evidence/round3/identity.md
proven/tasks/client-api/state.md
proven/tasks/consensus-core/evidence/review-r1-package.md
proven/tasks/consensus-core/state.md
proven/tasks/demo/evidence-notes/mut-M6.log
proven/tasks/demo/state.md
proven/tasks/design-doc/review-evidence/code-review-1.md
proven/tasks/design-doc/review-evidence/code-review-2.md
proven/tasks/design-doc/state.md
proven/tasks/evidence/state.md
proven/tasks/kv-app/review-diff.patch
proven/tasks/kv-app/runs.jsonl
proven/tasks/kv-app/state.md
proven/tasks/lock-properties/evidence/review-package-r3/identity.txt
proven/tasks/mass-runner/review-evidence/round1/gate.md
proven/tasks/mass-runner/state.md
proven/tasks/mempool/review-evidence-r2.md
proven/tasks/mempool/review-evidence.md
proven/tasks/mempool/state.md
proven/tasks/message-validation/review-package/manifest.md
proven/tasks/message-validation/state.md
proven/tasks/readme-link/evidence-notes/review-package.md
proven/tasks/readme-link/state.md
proven/tasks/readme/review-evidence/round1/contracts.md
proven/tasks/readme/review-evidence/round1/evidence-summary.md
proven/tasks/readme/review-evidence/round1/precheck.md
proven/tasks/readme/review-evidence/round2/precheck.md
proven/tasks/readme/state.md
proven/tasks/sim-faults/review-evidence-r2.md
proven/tasks/sim-faults/state.md
proven/tasks/spec-map-tla-fix/evidence/review-package.md
proven/tasks/spec-map/state.md
proven/tasks/tcp-transport/review-evidence/session3/identity.md
proven/tasks/tcp-transport/state.md
proven/tasks/wal-signguard/evidence/mutants/G10.log
proven/tasks/wal-signguard/evidence/mutants/G10.r2.log
proven/tasks/wal-signguard/evidence/mutants/G13.log
proven/tasks/wal-signguard/evidence/mutants/G13.r2.log
proven/tasks/walking-skeleton/state.md
```

Count: 53.

### (c) Other `proven/` files (29)

Coordinator and register files (status M, 7):

```
M	proven/architecture/threat-model.md
M	proven/owner-queue.md
M	proven/plan.md
M	proven/project.md
M	proven/ratification.md
M	proven/requirements.md
M	proven/risks.md
```

Task files of `pre-push-maint` (22):

```
M	proven/tasks/pre-push-maint/goal.md
M	proven/tasks/pre-push-maint/outcome.json
M	proven/tasks/pre-push-maint/review.md
M	proven/tasks/pre-push-maint/state.md
A	proven/tasks/pre-push-maint/evidence-notes/AC-03.md
A	proven/tasks/pre-push-maint/evidence-notes/AC-04.md
A	proven/tasks/pre-push-maint/evidence.json
A	proven/tasks/pre-push-maint/runs.jsonl
A	proven/tasks/pre-push-maint/evidence/AC01.log
A	proven/tasks/pre-push-maint/evidence/AC03-1-nobound.log
A	proven/tasks/pre-push-maint/evidence/AC03-2-bound.log
A	proven/tasks/pre-push-maint/evidence/AC03-3-nobound.log
A	proven/tasks/pre-push-maint/evidence/AC03-4-bound.log
A	proven/tasks/pre-push-maint/evidence/AC03-5-nobound.log
A	proven/tasks/pre-push-maint/evidence/AC03-6-bound.log
A	proven/tasks/pre-push-maint/evidence/AC07.log
A	proven/tasks/pre-push-maint/evidence/AC08a.log
A	proven/tasks/pre-push-maint/evidence/AC08c.log
A	proven/tasks/pre-push-maint/evidence/AC09.log
A	proven/tasks/pre-push-maint/evidence/AC10.log
A	proven/tasks/pre-push-maint/evidence/BASE.log
A	proven/tasks/pre-push-maint/evidence/VET.log
```

Note: the logs AC06, AC11-name, AC11-users and REG.* are in commits 8c07bcc and 851a191, after the candidate commit. They are not in the lists above, because the lists stop at 464512f.
