# Task state: lock-properties

Status: done
Previous status: in-progress (delivery session, 2026-12-11)
Previous status: ready (issue session, 2026-12-11)
Previous status: planned (plan, factory readiness)
Last updated: 2026-12-11 (delivery session, `/proven:deliver lock-properties --factory`)
Plugin version: 3.15.0
Mode: factory, mandate profile r9 (mandate Q-068, Q-069, Q-073; budget Q-081; fuzz times Q-083; recovery rule Q-082)
Contract: `goal.md` revision 6, approval/source mandate r9, issue rule, contract review round 5 PASS (`review.md`; r6 = r5 plus the round 5 minor remedy only) (sha256 4a98f666ac752f6149d73d000ae8b723bbe9782d26e7430f1b2db72227fc802e before the issue status record)
Project profile revision / architecture baseline: r9 / accepted (Q-050..Q-053)
Normative input identities: contracts.md r15 (C1 frozen; C2 retransmission rule); threat model r9 (T-04, T-05, T-10); skeleton.md §Proposed task sequence row 5, §Test strategy rows Property and Fuzz; ADR-0002 r4, ADR-0003 r2; consensus-core goal r4 (non-goals name this task)
Base commit: 8db0addd293a51520540d40031317dda321390ba (`main` at delivery start; code outside `proven/` is equal to consensus-core candidate ddc37bd: `git diff --stat ddc37bd 8db0add -- . ':(exclude)proven'` is empty)
Candidate: 6ca52074bffdf8a397763c8e38a262831d2d8d90 (tree d8d0735a472ee04ac97387ddf3b8f25795ad9689; earlier candidates a77bc6c, 9e602be)
Contract in effect: goal r7 (r6 plus a revision without material change, Q-087, RAT-44 pending)
Machine record: `evidence.json` (base, contract 7, approval "mandate r9"; written only with `proven-check set` and `proven-check run`)
Candidate identity exclusions: none
Integration checkout/branch: `~/factory/consensus`, branch `factory/lock-properties` (from `main` 8db0add)
Protected pre-existing changes: `proven/factory/` driver records (not task paths; not staged by this task)
Linked risks: RISK-09 (open), RISK-01 (open), RISK-21 (open, AC-05 permits a `liveness` end), RISK-23 (open), RISK-24 (open; owner OQ-44; not a blocking risk of this task)

## Model confirmation
| Role | Expected | Actual/confirmed | Verification source |
|---|---|---|---|
| Coordinator (this session) | Opus | pending (driver) | driver session record |
| Integrator | Sonnet | pending (driver) | driver session record |
| Clerk | Sonnet | pending (driver) | driver session record |
| Reviewer | Opus | pending (driver) | driver session record |
| Previous session (issue, d45871f5) | Opus coordinator, 5 × `proven:reviewer` Opus | confirmed: coordinator ok; 5 reviewers `claude-opus-5-5`, modelsOk true | `proven/factory/sessions/d45871f5-03cb-42db-bdba-771fb6d6f34d.json` |

## Current design and decisions
Test-only task. The contract fixes the design (A-01 core-level schedules, A-02 adversary model, A-03 oracles, A-04 parameters, A-05 mutants, A-06 note, A-07 repair rule; RAT-37..RAT-43 pending ratification). No architect session: no boundary, shared interface, security decision or data decision changes; the test loop and adversary code are delegated to the implementer by the contract. No ADR.

## Interface contracts
None: no boundary changes (goal §Interface contracts). C1 unchanged (C-01). One unexported test hook in `internal/sim/sim.go` is permitted (C-04); it is not an interface contract.

## Work plan and ownership
Sequential, one writer (`proven:integrator`, Sonnet) in the integration checkout. Reason: all code is test code in two packages with a shared oracle helper; a second checkout gives little gain and the driver denies reads outside the checkout.
1. Baseline runs on base 8db0add (`BASE` = `go test -race ./...`, `BASE.check` = `make check`). The recorded consensus-core full regression run (same code, 2026-12-11, `proven/tasks/consensus-core/evidence.json` REG.*) covers the "Without CI" rule for govulncheck and the full e2e (less than one day old; same tools).
2. Phase 1 (integrator): AC-01..AC-04 in `internal/consensus` (`*_test.go`, `testdata/fuzz/FuzzCoreSequence/`).
3. Phase 2 (integrator): AC-05 in `internal/sim` (test + unexported hook), AC-06 mutants (temporary changes, never committed), AC-07 note draft `explanation.md`.
4. Candidate checks, review gate, Opus review, full regression run (foreground), done gate, merge into `main`, smoke set.

## Work done
- Baseline on 52eebdf (code = base 8db0add): BASE `go test -race ./...` exit 0, BASE.check `make check` exit 0, BASE.sim42 exit 0, digest e251557a1284266bef11137f4a94a4a639ce275e522968de83a80f8319756a8a (commit 1567560).
- Phase 1 (integrator, commit b6efc81): AC-01..AC-04 in `internal/consensus` (`lockprops_oracle_test.go`, `lockprops_seq_test.go`, `lockprops_net_test.go`, `lockprops_sched_test.go`, `lockprops_named_test.go`, 5 corpus files). No core defect. Two contract items found: AC-04 (e) setup not possible as written; line-29 count without a lock is vacuous → goal r7 (Q-087, RAT-44, commit 2271c4b).
- Coordinator decision: AC-04 (c), (d) must run 3 honest machines (term "Schedule"); phase 1 scripted the honest messages.
- Phase 2 (integrator, commit a77bc6c): AC-04 (c), (d) with 3 honest machines + Byzantine 2; AC-05 `internal/sim/lockprops_sim_test.go` + unexported hook `onIntent`/`hookWAL`/`runSimHook` in `internal/sim/sim.go`; mutants M1–M6 all killed (`evidence/mutants/README.md`); `explanation.md`. Worker checks (not recorded evidence): gofmt, vet, `make check`, `go test -race ./...`, sim42 ×2 digest equal to base, 30 s fuzz, all exit 0.
- Known limit (AC-05): 60 seeds, all runs end `liveness`, 4 commits in total (no retransmission before F-22); the non-vacuity count is 59 lock votes in rounds that do not commit. Agreement covers few heights; the contract permits a `liveness` end (RISK-21, goal AC-05).

- Candidate a77bc6c: recorded checks C.* and full regression REG.* all exit 0 (commit 66a8b4c); review package 4df656e; code review round 1 CHANGES_REQUIRED (0 blocker, 1 major LP-R1-01, 4 minor; `review.md`).
- Repair round 1 (integrator): commit 7b7689b (LP-R1-01 AC-05 parameters: 1–3, 2–2, 1–3 partitions, GST 8 s, target 6; 1329 commits, 23/60 runs reach GST; LP-R1-03 repeat commands; LP-R1-04 unscheduled timeouts; LP-R1-06 stricter count 1564; LP-R1-05 texts; LP-C-22 safety schedule `TestLP_AC03c_ConflictingByzantinePrevoteSafety`; AC-04 (a) X = proposer(1, 1), decisions in round 2) and 9e602be (mutant evidence M1–M6 on 7b7689b, all killed; note update).

- Candidate 9e602be: C.* (also C.repeat-ac01/ac03) and REG.* all exit 0 (commit e6187fa); fuzz stall investigated read-only: Go engine minimization, not a hang or core defect (RISK-25); review package r2 9e677b3; code review round 2 CHANGES_REQUIRED (1 major LP-R2-01 seed not printed in AC-05; `review.md`).
- Repair round 2 (integrator): commit 6ca5207 (AC-05 per-seed subtests, `-lp.simseed=N` repeat flag; timeout texts; note limit RISK-25). Mutant evidence stays on 7b7689b: the code changes after it are the AC-05 output form and comments only (to be confirmed by the round 3 reviewer).

- Candidate 6ca5207: all checks and the full regression run exit 0 (commit 37e5e4a); review package r3 6e0cc4f; code review round 3 PASS (0 blocker, 0 major; 2 notes).

## Evidence
All on the candidate code 6ca5207 (recorded on 57622ea; `git diff --stat 6ca5207 57622ea -- . ':(exclude)proven'` empty). Environment: owner laptop macOS, Go 1.27.5; `make test-linux` in the pinned `golang` container; local Docker for compose. Machine record `evidence.json`, logs `evidence/<ID>.log`.

| AC | Evidence (ID, command) | Result |
|---|---|---|
| AC-01 | C.ac-tests `go test -race -count=1 -v -run 'TestLP_\|FuzzCoreSequence' ./internal/consensus ./internal/sim` (`TestLP_AC01_LocalLockProperties`, 1000 sequences, seed 20261211); C.repeat-ac01 (`-lp.seed=12345`) | pass, exit 0; counts 454 / 13 / 186 / 4 |
| AC-02 | C.ac-tests (`FuzzCoreSequence` corpus 5 entries, `TestLP_AC02_CorpusFiresLockRules`); REG.fuzz `make fuzz FUZZTIME=30s` (line `== fuzz internal/consensus FuzzCoreSequence (30s)`) | pass, exit 0, no crash file; limit RISK-25 |
| AC-03 | C.ac-tests (`TestLP_AC03_RandomSchedules` 1000 seeds, `TestLP_AC03b_SameSeedSameSteps`); C.repeat-ac03 (`-lp.sched=168`) | pass; all counts ≥ 1 (equivocation accepted by two honest cores 1564) |
| AC-04 | C.ac-tests (`TestLP_AC04a..f`; LP-C-22 safety schedule `TestLP_AC03c_ConflictingByzantinePrevoteSafety`) | pass; (a)/(e)/(f) decide in round 2 |
| AC-05 | C.ac-tests (`TestLP_AC05_SimPartitionsKeepAgreement` 60 seeds, `TestLP_AC05_RepeatedSeedAndHookDigest`); C.repeat-ac05 (`-lp.simseed=7`) | pass; 1329 commits, GST reached in 23 runs, 93 lock votes in non-committed rounds, 44 `liveness` ends (permitted) |
| AC-06 | `evidence/mutants/` (M1–M6 on 7b7689b; C.mutant-diff: later code change is AC-05 output form and comments only) | each mutant fails 2–13 tests; candidate passes 14 |
| AC-07 | `explanation.md`; reviewer check rounds 1–3 (names exist, counts agree) | pass |
| AC-08 | C.diff-frozen, C.diff-core, C.status empty; C.diff-sim only the hook; C.diff-tree 12 files (tests, corpus, hook); C.sim42a/b digest e251557a…756a8a = BASE.sim42; C.quick 100 seeds exit 0; REG static, vuln, secrets, test-race, test-linux, sim-full (1000 seeds), fuzz, demo-smoke, compose-smoke all exit 0; C.race `go test -race -count=1 ./...` exit 0 (consensus 29.7 s, sim 41.3 s; new tests about 12 s) | pass |

Baseline failures: none (BASE, BASE.check, BASE.sim42 exit 0). Not run: none of the required checks. Security: T-10, T-05, T-04 covered by AC-03, AC-04, AC-02; no trust boundary, asset or untrusted input changed (threat model unchanged); ASVS not applicable (Q-022). Security tooling baseline (vet/staticcheck in `make check`, govulncheck, gitleaks, race, fuzz) within thresholds.

## Review and minimality
Contract review rounds 1–5 in `review.md` §Contract review (round 5 PASS on r5). Code review rounds 1–3 in `review.md` §Code review: round 1 CHANGES_REQUIRED (1 major), round 2 CHANGES_REQUIRED (1 major), round 3 PASS on 6ca5207. Open notes: LP-R3-01 (text only, not changed). Minimality: only test files, corpus files, the C-04 hook and the note; no core change; no dependency.

## Checkpoints and recovery
Contract records committed on `main` (8db0add). Delivery branch `factory/lock-properties` created at 8db0add. Done records 538ece1 on the branch. Merged into local `main` by the integrator: merge commit 1dbef56 (no conflict; code on `main` = candidate 6ca5207). Smoke set on `main` (SMOKE.build, SMOKE.vet, SMOKE.sim42a/b digest e251557a…756a8a, SMOKE.demo): all exit 0, commit 2ae65a3; the named sim scenarios S-F1..S-F6 do not exist yet (byzantine-nodes). `proven-check project` PASS (3 warn, old tasks before the check baseline); done gate PASS on `main`. Not pushed. The branch `factory/lock-properties` is kept.

## Blockers and next action
No blocker. Next: the M2 checkpoint (factory stops; owner core review of consensus-core and lock-properties, Q-065). Owner items at the M2 checkpoint: OQ-43, OQ-44, OQ-45 (RAT-37..RAT-44).

Resume: `/proven:deliver lock-properties --factory` (driver) or `/proven:deliver lock-properties` from a new Opus session in the specified checkout.
