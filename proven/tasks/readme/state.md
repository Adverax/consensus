# Task state: readme

Status: done
Previous status: in-progress (factory delivery session)
Previous status: ready (factory issue session, goal r4)
Previous status: planned (plan; no contract)
Last updated: 2026-12-13 (factory delivery session, `/proven:deliver readme --factory`)
Plugin version: 3.15.0
Mode: factory, mandate profile r10 (mandate Q-068, Q-069, Q-073; budget Q-081; fuzz times Q-083; checkpoints Q-088; Q-089)
Contract: `goal.md` revision 4; approval: mandate r10, issue rule, contract review round 3 (PASS on r3, commit dd9d7ad; r4 = r3 plus the round 3 minor remedies and notes only; `review.md`). The owner approved the mandate, not this contract.
Project profile revision / architecture baseline: r10 / accepted (Q-050..Q-053)
Normative input identities: contracts.md r22 (§C1 inv. 1, C2, C3, C4, C6, C7 with notes r21 and r22, C8; no change by this task); ADR-0002, ADR-0003 (no change); threat model (T-18, T-27; no change); plan carried checks RAT-68 (readme part), RAT-98; RISK-16, RISK-31, RISK-34
Base commit: 1d7e553 (`main`; code outside `proven/` = spec-map candidate 56599c9; `git diff --stat 56599c9 1d7e553 -- . ':!proven'` is empty)
Candidate: 3363afa (`README.md`, new `docs/readme_test.go`; repairs of code review round 1; records commit c4b6d6d changes only `proven/`)
Machine record: `evidence.json` (base 1d7e553, contract 4, approval "mandate r10")
Candidate identity exclusions: none
Integration checkout/branch: `/Users/romanmiakotin/factory/consensus`, branch `factory/readme` (from `main` 10c7d21)
Protected pre-existing changes: `proven/factory/denials.md` and `proven/factory/sessions/*` (driver records; not task files; not staged by this task); untracked `proven/tasks/demo/evidence-notes/e2e_head.tmp` (OQ-76)
Linked risks: RISK-42 (open; reduce: the README check), RISK-31 (open; R-05 (d)), RISK-16 (accepted residual; R-01, R-05 (e)), RISK-34 (open; R-05 (i))

## Model confirmation
| Role | Expected | Actual/confirmed | Verification source |
|---|---|---|---|
| Coordinator (issue session ea13c853) | Opus | claude-opus-5-5 | driver record `proven/factory/sessions/ea13c853-700e-4172-b072-2f8f0d2a9967.json` (coordinatorOk true) |
| `proven:reviewer` contract review rounds 1–3 (a3d1779d34e83a438, a122f6053f4ea9c81, af98216efe3d306e6) | Opus | claude-opus-5-5 (each) | same driver record (modelsOk true) |
| Coordinator (delivery session) | Opus | pending (driver) | driver record |
| `proven:integrator` (delivery) | Sonnet | pending (driver) | driver record |

## Current design and decisions
No architect session: the contract fixes the sections, the check rules and the scope; the task adds one public document and one test-only check, with no boundary, data or security decision. No ADR (no important decision). Mandate decisions A-01..A-05, A-07..A-09 (RAT-185..RAT-192), pending ratification.

## Interface contracts
`goal.md` §Interface contracts (accepted with the contract under the mandate): the six required level-2 sections of `README.md` in a fixed order. No change of C1..C11, the CLI, the HTTP API, the logs or the `make` targets.

## Work assignment
One sequential writer (no parallel work: one document and one check that reads it).
| Worker | Model | Checkout | Owned write paths | ACs |
|---|---|---|---|---|
| `proven:integrator` | Sonnet | `/Users/romanmiakotin/factory/consensus`, branch `factory/readme`, base 1d7e553 | `README.md`, new `docs/readme_test.go`, `proven/tasks/readme/evidence/`, `proven/tasks/readme/evidence-notes/`, `evidence.json` and `runs.jsonl` through `proven-check run` only | AC-01..AC-07, AC-09, AC-10 |

Baseline evidence plan: the base code equals spec-map candidate 56599c9, whose full regression run (9/9 steps exit 0, 2026-12-13, including `make vuln`, `demo-smoke`, `compose-smoke`) is recorded in `proven/tasks/spec-map/evidence.json`; tools and plugin version did not change. The rule "Without CI" is satisfied by these runs (less than one day). The task still records its own baseline run `BASE` (`go test -race ./...` on the base).

## Evidence
Integrator (agent a205e384add18d130) on `factory/readme`, macOS host; Linux `golang` container for test-linux and compose; all runs through `proven-check` (`evidence.json`, logs `evidence/<ID>.log`, `runs.jsonl`):
- BASE (baseline): `go test -race ./...` on cf0173c (code = 1d7e553), exit 0.
- First candidate bcd7944 (README + check); final candidate ab41b4a (one README bullet reworded to the ADR-0002 form; one report for a performance figure).
- On ab41b4a, kind check, each exit 0: SIM-1..SIM-6 `go run -buildvcs=true ./cmd/sim -seed 42 -scenario sf1-equivocating-proposer … sf6-crash-restart` (each prints `PASS seed=42 scenario=<name>`; AC-05 (c)); no other non-template sim command in the README (`-mode quick|full` is a template; `make sim-full` is the regression step); LINKS `git ls-files --error-unmatch docs/spec-map.md proven/architecture LICENSE` (AC-07 (i)); SCOPE `git diff --name-only 1d7e553 ab41b4a` = `README.md`, `docs/readme_test.go`, `proven/` paths only (AC-09); DOCS `go test -race -count=1 ./docs/` (A-04 check, AC-01..AC-07 automated items).
- Mutants K1..K43 (AC-10): 43/43 detected on bcd7944, K16 again on ab41b4a; no added check needed; `evidence-notes/mutants.md`. Mutant worktrees `.claude/worktrees/readme-mut`, `readme-mut2`, `readme-mut3`, `readme-mut4` (detached, clean; `readme-mut4` holds two ignored scratch files `.demo/genesis.json`, `docs/description.md` for K25, K34). Note: K3, K12, K40, K43 changed each occurrence of the text.
- Full regression run on ab41b4a (`proven-check regress readme --step <s>`, one step per command, foreground): static 2 s, vuln 2 s, secrets 17 s, test-race 3 s, test-linux 304 s, sim-full 11 s, fuzz 597 s, demo-smoke 163 s, compose-smoke 79 s; 9/9 exit 0. No unsatisfactory result; no failure from the baseline.
- Records commit 772dda3. These records on ab41b4a are stale after round 1 (replaced below with the same IDs).
- Round 1 repairs (integrator agent ad885290cc7ba18e3): candidate 3363afa (README 35 lines and check 114 lines in the `git diff --stat ab41b4a 3363afa`). K44..K48 passed on ab41b4a (findings reproduced) and fail on 3363afa (`evidence-notes/repro-r1.md`). On 3363afa, each exit 0: SIM-1..SIM-6 (same six commands, `PASS seed=42`), LINKS, SCOPE (`README.md`, `docs/readme_test.go`, `proven/` only), DOCS; mutants K1..K48 48/48 detected (`evidence-notes/mutants.md`); full regression run 9/9 exit 0 (static 1 s, vuln 2 s, secrets 8 s, test-race 2 s with the Go test cache for unchanged packages, test-linux 265 s, sim-full 10 s, fuzz 586 s, demo-smoke 154 s, compose-smoke 74 s). Records commit c4b6d6d.
Not available in the factory: a view of the README in the GitHub renderer; a manual walk of the client commands against a running `make demo` (demo-smoke runs the same command forms).

## Review and minimality
Contract review round 1 FAIL (3 major), round 2 FAIL (1 major), round 3 PASS (6 minor, 9 notes; remedied in r4).
Code review round 1 (reviewer a149146ed29707eb3, Opus) on ab41b4a: CHANGES_REQUIRED, 0 blocker, 1 major (RM-R1-01 `--genesis` not required by the check), 5 minor, 4 notes; dispositions in `review.md`. Repairs go to a new integrator; the evidence on ab41b4a becomes stale for the new candidate.
Code review round 2 (new reviewer ab3bb256fef6ddf3b, Opus) on 3363afa: PASS, 0 blocker, 0 major; RM-R1-01..07 fixed; open: RM-R2-01 (minor, Liveness bullet without a pointer to the RISK-34 limit) and notes RM-R2-02..06, recorded in `review.md`; RM-R2-01 and RM-R2-06 carried to the plan maintenance row for the release gate and OQ-83 (owner read of the README).
Minimality: the diff outside `proven/` is `README.md` and `docs/readme_test.go` only (AC-09). The check reuses the `docs` package helpers `spanRe` and `hexRe` (RM-R1-07); the `?query` strip that the contract does not name was removed. No ADR, no new dependency, no change of code or of an existing test.

## Acceptance
| AC | Result on 3363afa | Evidence |
|---|---|---|
| AC-01 | pass | DOCS (A-04 check); mutants K1, K2, K30, K46 |
| AC-02 | pass (words automated; (a)–(d) review) | DOCS; K22, K40; round 2 AC-11 pass; RM-R2-01 minor open |
| AC-03 | pass | DOCS ((a)–(d)); K11, K13, K23, K33, K37; review (e) rounds 1–2 |
| AC-04 | pass | DOCS ((a)–(e)); K12, K18, K21, K24, K31, K32, K36, K38, K39, K42, K44; REG.demo-smoke, REG.compose-smoke ((f)); review (g) |
| AC-05 | pass | DOCS ((a), (b), (d)); SIM-1..SIM-6 ((c)); K3, K4, K14, K45; review (e) |
| AC-06 | pass | DOCS ((a)–(c)); K5, K15, K16, K19, K20, K41, K43; review (d) |
| AC-07 | pass | DOCS ((a)–(g)); K6..K10, K17, K25..K29, K34, K35, K47, K48; regression 9/9 ((h)); LINKS ((i)); review (English) |
| AC-08 | withdrawn (r3) | — |
| AC-09 | pass | SCOPE |
| AC-10 | pass | 48/48 mutants detected on 3363afa (`evidence-notes/mutants.md`, `repro-r1.md`) |
| AC-11 | pass | code review round 2 PASS (`review.md`) |
Security: no new asset, trust boundary or untrusted input (goal §Security). Secrets: gitleaks (REG.secrets) exit 0; the check bans keys, 64-hex strings, PEM lines and absolute paths. Not applicable: injection, authentication, SSRF, LLM input, deserialization (the task adds a document and a test that reads repository files).

## Checkpoints and recovery
Issue session records committed on `factory/readme` and fast-forwarded into `main` (10c7d21). Delivery commits on `factory/readme`: cf0173c (start), bcd7944, ab41b4a, 3363afa (code), 772dda3, c4b6d6d (records), ca0b286, 873cf4d (review packages), 5fe174c and later (state, review).

Done gate: `proven-check task readme --gate done` PASS (exit 0) before the status change (commit 7cb7b2e). Merged into `main` by the integrator (agent a39a92416c4dfa430): merge commit 673bfb7 (`--no-ff`); `git diff --stat 3363afa 673bfb7 -- . ':!proven'` empty. Smoke set on `main` 673bfb7: `go build ./...` 0, `go vet ./...` 0, sim S-F1..S-F6 seed 42 all 0 (PASS), determinism pair seed 7 identical (`diff` exit 0), `make demo-smoke` 0 (6 e2e tests, 164 s) — `evidence-notes/smoke-main.md` (commit ed87d60). `proven-check project` PASS (0 fail, 51 warn: worktrees, tasks before the check baseline). Checkout left on `main`.

## Blockers and next action
No blocker. Owner items: OQ-81 (ratify RAT-185..RAT-192), OQ-82 (remove four mutant worktrees), OQ-83 (read the README before the first push). Next in the factory: the release session (all tasks of the plan are done).
Resume: `/proven:deliver readme` from a new Opus session in `/Users/romanmiakotin/factory/consensus`.
