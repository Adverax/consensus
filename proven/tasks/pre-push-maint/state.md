# Task state: pre-push-maint

Status: done
Previous status: in-progress
Previous status: ready
Previous status: planned (OQ-103 answered Q-164: (1)+(a))
Previous status: parked (OQ-103)
Previous status: planned (plan; no contract; task made by owner answer Q-157)
Last updated: 2026-12-14 (factory delivery session, `/proven:deliver pre-push-maint --factory`)
Plugin version: 3.20.0 (the session started with 3.19.1; the plugin changed to 3.20.0 during the session. Compatibility: input contract and delivery policy say that 3.19.1 → 3.20.0 makes no evidence, review or approval stale; the contract without a "Domain changes" section stays valid; the done gate examines the domain register only when that section is not `none`. Review round 2 uses the 3.20.0 template.)
Mode: factory, mandate profile r11 (mandate Q-068, Q-069, Q-073; budget Q-081; fuzz times Q-083; checkpoints Q-088; Q-089; design doc Q-138; task Q-157; extent Q-164)
Contract: `goal.md` revision 2, ready. Approval: mandate r11, issue rule, contract review round 3 PASS (`review.md`). Not an owner approval of the contract. Answers log Q-165 (coordinator).
Project profile revision / architecture baseline: r11 at commit c7f3841 (in-place edits RAT-201, RAT-206, RAT-207, RAT-208) / accepted (Q-050..Q-053)
Normative input identities: owner answers Q-152..Q-158, Q-164; threat model revision 14; contracts revision 22; `docs/cft-vs-bft.md` blob e98089c5 (must not change)
Base commit: c7f3841 (`main` at the start of the issue session)
Candidate: 97aaeb5 (README and `CLAUDE.md` text fixes of code review round 1: PPM-R1-02, -06, -07, -08, -14; W3; `go test ./docs/` pass). W4 result on 97aaeb5 (records committed in 0670538): all records re-run with the same IDs, exit 0 (AC01, AC06, AC07, AC08a: 64 files, all exclusions; AC08c, AC09: 53/53 equal; AC10, VET, AC11-name, AC11-users; AC03-1..6: baseline 5/5, longest stall with the bound 6 s each, median progress 18 s with the bound against 9 s without, (a) and (b) shown). Full regression on 97aaeb5: static 4 s, vuln 2 s, secrets 32 s, test-race 4 s (cache), test-linux 369 s, sim-full 19 s, fuzz 589 s, demo-smoke 159 s, compose-smoke 90 s; all exit 0. Review gate PASS. AC-12 project comparison: `evidence-notes/AC-12-project.md` (0 fail at base and candidate).
Earlier candidate: 464512f (code commits: db32424 R-06 markers in 53 `proven/` files; 251c206 `CLAUDE.md`, `Makefile`, `README.md`; 464512f coordinator documents, threat model r15, profile R-04 line)
W1 result (2026-12-14): R-01, R-02 (A-01 `FUZZMINIMIZETIME ?= 10s`), R-05, R-06 (helper `bin/ppm/r06/`, ignored: 919 matches in 53 files; verify 53/53 equal), R-07 (`"$$(pwd)"`) done; records BASE, AC01, AC07, AC08a, AC08c, AC09, AC10, VET exit 0; AC-04 mutant F1 in `bin/ppm/mut-f1` (left in place; removal is denied): `make fuzz` exit 2, new crash file saved. The first AC-03 runs ran on a tree with untracked fuzz cache folders (`internal/consensus/bin/ppm/fc-1`, `fc-try`); the coordinator renamed them to ignored `*.seed` names; the six runs go again on the clean candidate.
W2 result (2026-12-14, records committed in 8c07bcc, all on candidate 464512f, environment: macOS host, Docker Desktop, pinned `golang` image):
- AC-03 again on the clean tree (`AC03-1-nobound` … `AC03-6-bound`, exit 0, new empty caches `internal/consensus/bin/ppm/r2c<n>.seed`, ignored): baseline 5/5 in all runs; longest stall with the bound 4, 6, 7 s (limit 16 s): (a) shown; median progress 18 s with the bound against 12 s without, unbounded stalls 12–13 s: (b) shown. `evidence-notes/AC-03.md`.
- AC06 exit 0: profile lines changed against c7f3841: 241 (task sequence `planned` → `ready`, coordinator record) and 292 (ADR-0008 line). AC08a, AC08c exit 0 at 464512f: 64 files with the name, all R-06 exclusions (25 logs, `denials.md`, 38 session files).
- Full regression `proven-check regress --step <each>`: static 3 s, vuln 2 s, secrets 20 s, test-race 4 s (Go test cache), test-linux 339 s, sim-full 14 s, fuzz 600 s (19 targets, each with `-fuzzminimizetime=10s`), demo-smoke 163 s, compose-smoke 86 s; all exit 0. RISK-46 did not occur.
- AC-11: printed line `docker run --rm -v "$(pwd)":/src:ro …`; `AC11-name` and `AC11-users` (`git grep --no-index -L …`, exit 0 = no match) exit 0.
- `proven-check project` at the candidate: PASS, 0 fail, 61 warn (base 58; the 3 new warnings are `worktree.nested` for `bin/ppm/base` and `bin/ppm/mut-f1`, and `worktree.stale` for `bin/ppm/base`, all worktrees of this task; removal is denied to agents).
Integration checkout/branch: `~/factory/consensus`, branch `factory/pre-push-maint` from `main` 4dc2485 (4dc2485 differs from c7f3841 only in `proven/`)
Baseline evidence: the recorded full regression run of spec-map-tla-fix on f95c7a4 (all nine steps exit 0, 2026-12-14; `proven/tasks/spec-map-tla-fix/evidence.json` items `REG.*`). `git diff --stat f95c7a4 c7f3841 -- . ':!proven'` is empty; plugin 3.19.1 and tools unchanged. The base `proven-check project` (on 4dc2485): PASS, 0 fail, 58 warn (warnings: stale worktrees, `overview.missing`, three tasks before the check baseline).
Name scan at the base (pattern file `bin/ppm/user.pat`, ignored, never committed): 117 tracked files have the user name; 53 of them are outside the R-06 exclusions, all under `proven/`; each of their 919 matches is the slash form of the home path (no dash form, no name alone).
Protected pre-existing changes: `proven/factory/denials.md` and `proven/factory/sessions/*` (driver records; not task files; not staged by this task)
Linked risks: RISK-25 (open; R-02 is its response), RISK-45 (response agreed Q-164; OQ-108 open, decide-by the go decision), RISK-27, RISK-31 (accepted, Q-152, Q-153; R-03, R-05 state the residuals), RISK-06 (TZ residual stays with OQ-23)
Open owner items that do not block the task: OQ-108 (25th recorded log; user name alone in driver records; decide-by the go decision), OQ-109 (ratification RAT-215..RAT-222)

## Model confirmation
| Role | Expected | Actual/confirmed | Verification source |
|---|---|---|---|
| Coordinator (issue session) | Opus | pending (driver) | driver record in `proven/factory/sessions/` |
| `proven:reviewer` contract review rounds 2 and 3 | Opus | confirmed: `claude-opus-5-5` (both reviewers); coordinator ok | `proven/factory/sessions/ff284314-3595-46e3-a7a9-70df22897a3c.json` (`modelsOk: true`) |
| Coordinator (delivery session) | Opus | pending (driver) | driver record of this session |
| `proven:integrator` W1 (delivery) | Sonnet | pending (driver) | driver record of this session |

## Work assignment
| Worker | Checkout | Owned write paths | Acceptance IDs |
|---|---|---|---|
| W1 `proven:integrator` (Sonnet) | `~/factory/consensus`, branch `factory/pre-push-maint` | `CLAUDE.md`, `Makefile`, `README.md`; the 53 R-06 files; `bin/ppm/` (ignored); a mutant worktree under `bin/` | AC-01..AC-04, AC-07, AC-09, AC-10, AC-11 |
| Coordinator | same | `proven/architecture/threat-model.md` (R-03), `proven/project.md` (R-04), task records, registers | AC-05, AC-06 |

## Acceptance evidence (candidate 97aaeb5; records in `evidence.json`, logs in `evidence/`; environment: macOS host, Docker Desktop, pinned `golang` image)
| AC | Result | Evidence |
|---|---|---|
| AC-01 | pass | `AC01` (diff of `CLAUDE.md`: only lines 15, 22); review rounds 1, 2 |
| AC-02 | pass | `REG.fuzz` (19 `== fuzz` lines, exit 0); `Makefile` line 90 carries `-fuzzminimizetime=$(FUZZMINIMIZETIME)` (review) |
| AC-03 | pass: (a) and (b) shown | `AC03-1..6`, `evidence-notes/AC-03.md` (recalculated in review round 2) |
| AC-04 | pass | `evidence-notes/AC-04.md` (mutant F1 at 251c206, same `Makefile` as 97aaeb5; exit 2; new file under `testdata/fuzz/FuzzEvidenceFile/`) |
| AC-05 | pass | review rounds 1, 2 (threat model r15) |
| AC-06 | pass | `AC06` (profile lines 241 coordinator status, 292 ADR-0008); RAT-221 |
| AC-07 | pass | `AC07` (`go test ./docs/`); review (b)..(f) |
| AC-08 | pass | `AC08a` (64 files, all exclusions; logs count 1 each, logs unchanged since c7f3841), `AC08c` (generic-form list: 74 files) |
| AC-09 | pass | `AC09` (53 files, 53 equal) |
| AC-10 | pass | `AC10` (only `M CLAUDE.md`, `M Makefile`, `M README.md`) |
| AC-11 | pass | `REG.test-linux` exit 0; `AC11-name`, `AC11-users` exit 0 (no match); printed `-v "$(pwd)":/src:ro` |
| AC-12 | pass | `REG.*` nine steps exit 0; `evidence-notes/AC-12-project.md` (0 fail at base and candidate) |
| AC-13 | pass | `AC13` at f34ca37 (64 files, all R-06 exclusions; no task record of this task), committed in 78b0aae |
Failed or not run: none. Failures from the baseline: none. Not available in the factory: the GitHub view of the README (owner read OQ-83).
Security: ASVS not applicable (Q-022); STRIDE threats of this change: T-35 (A7 information disclosure) with AC-08, AC-11, AC-13; T-31, T-34 text only; static, vuln, secrets steps exit 0. Trust boundaries and untrusted inputs: no change.
Reviews: code review round 1 INSUFFICIENT_EVIDENCE (PPM-R1-01 major, resolved); round 2 PASS (0 blocker, 0 major); `review.md`.
Architecture changes: none (contract); no ADR; overview not applicable (no overview file; `overview.missing` warning from before this task). Interface contracts: `make fuzz`, `make test-linux` as the contract states; no other boundary.
Removed or not added: no print of the minimize bound (PPM-R1-10), no change of `fscheck`, no test change, no README text outside R-05 (round-1 extras removed).

## Next step
AC-13 record, done gate, merge into `main` and the smoke set (factory). After the task: the release session (plan §Carried checks); owner items OQ-83, OQ-108, OQ-109, OQ-110.

## History
- 2026-12-14 — factory issue session: contract r1 draft; contract review round 1 on the draft; parked on OQ-103; RAT-207, OQ-104.
- 2026-12-14 — owner answer Q-164 (OQ-103: "(1)+(a)"); status `planned`.
- 2026-12-14 — factory issue session: contract r2; contract review round 2 CHANGES_REQUIRED (PPM-C2-01 major), round 3 PASS; `ready` under the issue rule; RAT-215..RAT-220; OQ-108, OQ-109.
- 2026-12-14 — factory delivery session: branch `factory/pre-push-maint`; W1 (R-01, R-02, R-05..R-07, AC-03, AC-04), coordinator R-03, R-04 (RAT-221, RAT-222, Q-166); candidate 464512f, code review round 1 INSUFFICIENT_EVIDENCE (PPM-R1-01); text fixes, candidate 97aaeb5; all records and the full regression again; round 2 PASS; AC-13; RISK-25 closed; OQ-83 text updated, OQ-110; done gate PASS (warning `done.domain`: contract before plugin 3.20.0). Next: merge into `main` and the smoke set.
- 2026-12-14 — W6: `main` fast-forward 4dc2485 → b1c0bbe (no push). Trunk smoke set on b1c0bbe: `go build ./...` exit 0; `go vet ./...` exit 0; S-F1..S-F6 seed 42 (`sf1-equivocating-proposer` … `sf6-crash-restart`) each exit 0, PASS; determinism pair `-seed 42` two runs identical (digest bb372b41…); `make demo-smoke` run 1 exit 2 at `e2e/demo_test.go:226` (known RISK-46, "no byzantine_start line"), run 2 exit 0 (156.6 s). The merge changed no code of the candidate; the task stays `done`.
