# Task state: byzantine-nodes

Status: done
Previous status: in-progress (delivery session 1, 2026-12-12)
Previous status: ready (issue session, 2026-12-12)
Last updated: 2026-12-12 (delivery session 1, `/proven:deliver byzantine-nodes --factory`)
Plugin version: 3.15.0
Mode: factory, mandate profile r10 (mandate Q-068, Q-069, Q-073; budget Q-081; fuzz times Q-083; checkpoints Q-088; Q-089)
Model confirmation: delivery session 1: coordinator claude-opus-5-5 (runtime); subagents `pending (driver)`. Issue session 936fccab: driver record `modelsOk: true` (coordinator and five `proven:reviewer` on claude-opus-5-5).
Contract: `goal.md` revision 6; approval: mandate r10, issue rule, contract review round 5. The owner approved the mandate, not this contract.
Project profile revision / architecture baseline: r10 / accepted (Q-050..Q-053)
Normative input identities: contracts.md r20 (no change, C-01); ADR-0002 r4; ADR-0003 r2; ADR-0007 r4; skeleton.md §NFR coverage, §Test strategy, row 15; threat model r12 (no change)
Base commit for delivery: ca37c23 (`main`; code outside `proven/` = a848662)
Branch: `factory/byzantine-nodes` (from ca37c23), checkout `~/factory/consensus`
Candidate: dc82786 (repair round 1; evidence ca1b2b4, fc8725d)
Previous candidate: 99c19e8 (slices 1–3; code review round 1 PASS; stale after repair round 1)
Machine record: `evidence.json` (base ca37c23, contract 6)
Candidate identity exclusions: none
Linked risks: RISK-32 (open, monitor; response in this contract), RISK-37 (open, monitor), RISK-13 (open; no change), RISK-23 (test time), RISK-24 (closed; AC-04 (b) regression)

## Current design and decisions
- Mandate decisions A-01..A-08 = RAT-141..RAT-148 (pending ratification). A-07 is a plan decision: `cmd/byznode` in the demo task.
- Architecture: the current architecture is sufficient. ADR-0003 r2 already places `internal/byzantine` (imports, importers); ADR-0002 r4 gives the determinism rules; the goal fixes the behaviors (A-03). No new ADR. No architect session: the only new boundary is the internal Go form of the actor, which the goal delegates to the implementer.
- Delegated to the implementer: Go names, file layout, actor hook form, seed functions inside A-03, detail text (goal §Delegated choices).

## Interface contracts
- No change of C1–C11. New internal boundary `internal/byzantine` (goal §Interface contracts); `internal/sim` scenario names, failure name `scenario`, counts; the caller-field rule for named scenarios.
- `internal/byzantine` Go form (slice 1, d25e398; delegated choice, goal §Delegated choices; accepted by the coordinator as inside goal §Interface contracts and A-03, no ratification row because the goal delegates it): `byzantine.New(Config, inner node.Network) *Actor`; `*Actor` implements `node.Network` and wraps the real `Network`. `Config`: ChainID, Validators, Self, Key, Rand (`math/rand/v2`, one `Uint64` at `New`; later choices from that seed and the message identity), StateHash func, Behaviors (flags EquivocatingProposer, DoubleVote, Silent, BadSignature, SyncServer, InvalidProposal), Split (SplitGroups, SplitToX), VoteDelivery (VotesToAll, VotesSplitToX), SyncKind (0 mixed round, 1 body mismatch, 2 no answer), InvalidKind. Direct sends: `SendFarFuture(h)`, `SendConflictingPrevotes(to, h, r)`. Readers: `X()`, `Counts()` (Sent per inner call; Dropped, Changed, Added per recipient copy; Forged; Answered), `Alterations()`. The actor keeps no state across a restart of its node.

## Baseline
- Recorded base run (delivery policy §4): the invariants full regression run (`proven/tasks/invariants/evidence.json`, steps static..compose-smoke, exit 0, 2026-12-12) is on code a848662; `git diff --stat a848662 ca37c23 -- . ':!proven'` is empty; same tools, same day. govulncheck and the full e2e ran less than one day ago (rule "Without CI").
- Slice 1 records `go test -race ./...` and the AC-15 base durations on the base before code changes.

## Work assignments
| Slice | Agent | Checkout | Owned paths | ACs | Depends on |
|---|---|---|---|---|---|
| 1 | `proven:integrator` (Sonnet) | `~/factory/consensus`, branch `factory/byzantine-nodes` | `internal/byzantine/`, `internal/archtest/`, `internal/sim/ws_test.go` and a new R-12 test file, `proven/tasks/byzantine-nodes/evidence/` (runs only) | AC-02, AC-12, AC-13; baseline runs | — |
| 2 | `proven:integrator` (Sonnet) | same | `internal/sim/`, `cmd/sim/` tests | AC-01, AC-03, AC-04 (a), AC-05..AC-08, AC-11, AC-14 | slice 1 |
| 3 | `proven:integrator` (Sonnet) | same | `internal/sim/` tests; mutant worktrees under `bin/` | AC-04 (b) (c), AC-09, AC-10, AC-15, AC-16 | slice 2 |

Sequential: each slice uses the actor API of slice 1 and the sim hook of slice 2.

## Evidence
- Slice 1 (`proven:integrator`, agent afd5b8dba341e2e77; model `pending (driver)`): baseline runs on 9ff92eb (code = base), all exit 0: BASE-test-race 276.4 s, BASE-sim-test-race-1 231.4 s, BASE-sim-test-race-2 204.3 s, BASE-quick 3.8 s, BASE-sim-full 2.9 s, BASE-seed42 (`PASS seed=42 scenario=happy heights=[10 10 10 10] events=267`); evidence 9f6df6e. Code: d25e398 (`internal/byzantine` and unit tests, AC-02 (b)), 6f589e7 (archtest, AC-02 (a), AC-13), 2a99a5a (AC-12 (a), (b)); CAND-T27-golist on a738aa0 (no `internal/byzantine` in `go list -deps ./cmd/node`). Worker checks (not candidate evidence): gofmt, `go vet ./...`, the race tests of the changed packages, `make check`, all exit 0.
- Slice 1 open points, for slice 2: assert `Alterations()` not empty in AC-03 (b); the S-F6 "answered" count includes not-found answers.

- Slice 2 (`proven:integrator`, agent a965be136e578386f; model `pending (driver)`): code 7024bcf (`internal/sim/scenario.go` new; `sim.go`; `oracle.go` only a verdict hook and the `peer` field of `commitRec`), tests d0bd8a6 (`scenario_test.go`, `runner_test.go` AC-01 (e), `cmd/sim/main_test.go` AC-01 (d)). Worker report: six named scenarios pass on the 10 test seeds, each two times with equal digests; seed 42 `happy` digest equal to BASE-seed42; golden file unchanged; `go test -race` of sim, cmd/sim, byzantine, archtest exit 0 (`internal/sim` 189.4 s; the new `TestSF_*` set about 11 s); `make check` exit 0. Note: `go run ... -scenario nosuch` gives exit 1 from `go run` (it prints "exit status 2"); the binary exit 2 is checked by `TestExitCodes` and the new test (AC-01 (c)).
- Test-only seams of slice 2: `Config.byz *byzSpec` (an actor on b for any run), `scnTweak` (expected-result check input), `mutate(from, to, frame)`.

- Slice 3 (`proven:integrator`, agent a558982c311f6d1c8; model `pending (driver)`): code 99c19e8 (`internal/sim/carried_test.go`: AC-04 (b), AC-04 (c), AC-09 (with a target-100 variant for the sync-attempt clause, because at target 20 the run ends at about 0.6 s), AC-10, `TestBN_ScenarioTable`). Mutants M1..M10 killed in the git-ignored worktree `bin/bn-mut-1` (never committed; `evidence-notes/mutants.md`). Candidate checks on 99c19e8 (evidence d04f678), all exit 0: CAND-test-race 195.9 s, CAND-sim-test-race-1 191.8 s, CAND-sim-test-race-2 192.5 s (AC-15: median 192.2 s against base median 217.9 s), CAND-quick 3.0 s, CAND-sim-full 2.1 s, CAND-seed42 (equal to BASE-seed42), CAND-golden-diff, CAND-sf1..CAND-sf6, CAND-sf2-repeat (equal digest), CAND-quick-sf2, CAND-quick-sf6, CAND-evidence-table, CAND-check (first run exit 2 from a gofmt finding in the mutant worktree; worktree restored; re-run exit 0 under the same ID).
- RISK-32 evidence (AC-04 (b)): each of the 10 seeds has Evidence of b on 3 honest nodes; shape count 27 rounds; highest commit round 0 or 1; bound status `short`, largest ratio 0.181.

- Full regression on 99c19e8 (`proven-check regress`, steps one at a time, agent a3eac81da916ccae1; evidence 73ab42a): static, vuln, secrets, test-race (192 s), test-linux (202 s), sim-full, fuzz (554 s), demo-smoke (22 s), compose-smoke (8 s), all exit 0. CAND-T27-golist re-run on the candidate code (9887ca5), exit 0, no `internal/byzantine`. Review gate: PASS.
- Code review round 1 (`review.md`): PASS, 0 blocker, 0 major, 4 minor (BN-R1-01..-04), 6 notes. Recorded with `proven-check set --review PASS --round 1`. Repair round 1 fixes BN-R1-01..-05, -08, -10 (removal of unused code is required by policy §2); this makes a new candidate, so the round 1 verdict and the candidate evidence become stale.

- Repair round 1 (`proven:integrator`, agent aa64fd4b1546de80c; model `pending (driver)`): code dc82786 (`actor.go`, `actor_test.go`, `scenario.go`, `scenario_test.go`, `carried_test.go`, `sim.go`; no product package). BN-R1-01 (count > 0 in the AC-09 target-100 group), BN-R1-02 (kind 2: request 0 to b, request 1 to another peer not before `At` + sync request timeout), BN-R1-03 (`ScenarioCounts.SentByB` from the sim send records; S-F3 requires 0; new AC-11 case), BN-R1-04 (removed `SyncStartedC`, `retired`, `addCounts`, `addFrames`, `actorCounts`, `SyncFromB`; one `SyncCommitSrc`), BN-R1-05 (Silent first; `TestSilentSendToNonPeer`), BN-R1-10 (comment moved).
- Mutants on dc82786 (`evidence-notes/mutants.md`, logs `evidence-notes/mut-M<k>.log`; run with `go test -C bin/bn-mut-1`, because the driver denied `proven-check run --checkout` for an expected failure): M1..M10 killed (exit 1). M11 (`Valid` ignores the `Execute` error) survives as an equivalent mutant: `KV.Execute` gives the zero hash on error, and `CheckBlock` refuses the block with that hash. M11b (on an `Execute` error, take the header StateHash) is killed by AC-10. Coordinator decision: M11b replaces M11 for BN-R1-08 (a note; A-04 has no M11).
- Candidate checks on dc82786 (evidence ca1b2b4), all exit 0: CAND-test-race 193.8 s, CAND-sim-test-race-1 194.0 s, CAND-sim-test-race-2 194.8 s (AC-15: candidate median 194.4 s, base median 217.9 s; limit +120 s), CAND-quick, CAND-sim-full, CAND-seed42 (equal to BASE-seed42), CAND-golden-diff, CAND-sf1..CAND-sf6, CAND-sf2-repeat, CAND-quick-sf2, CAND-quick-sf6, CAND-evidence-table, CAND-check, CAND-T27-golist.
- Full regression on dc82786 (evidence fc8725d): static, vuln, secrets, test-race (192 s), test-linux (202 s), sim-full, fuzz (553 s), demo-smoke (23 s), compose-smoke (8 s), all exit 0.

- Code review round 2 (`review.md`): PASS on dc82786, 0 blocker, 0 major, 1 minor (BN-R2-01, recorded, Q-122), 1 note. Recorded with `proven-check set --review PASS --round 2`. Identity: `git diff --stat dc82786 ca1b2b4 -- . ':!proven'` empty.

## Acceptance evidence (candidate dc82786)
| AC | Result | Evidence |
|---|---|---|
| AC-01 | pass | `TestSF_AC01*`, `runner_test.go` (e), `cmd/sim/main_test.go` (d), `TestExitCodes` (c: binary exit 2; `go run` maps it to 1, Q-122); CAND-sf1..CAND-sf6, CAND-quick-sf2, CAND-quick-sf6 |
| AC-02 | pass | `internal/byzantine` unit tests; `TestCheckerRules` cases; REG.static |
| AC-03 | pass | `TestSF_AC03_EquivocatingProposer`; M7 |
| AC-04 | pass | (a) `TestSF_AC04a_DoubleVote` (M3, M8); (b) split, 10 seeds, shape count 27, Evidence on 3 honest nodes per seed; (c) R2-06, X at h−1 at both deliveries |
| AC-05 | pass | `TestSF_AC05_Silent` (actor counts 0, `SentByB` 0); BN-R2-01 recorded |
| AC-06 | pass | `TestSF_AC06a_BadSignatures`, `TestSF_AC06b_DifferentialUndecodable`; M1 |
| AC-07 | pass | `TestSF_AC07*`; M5 |
| AC-08 | pass | `TestSF_AC08_CrashRestart` (kinds 0, 1, 2; both crash types in seeds 1..5); M4, M9 |
| AC-09 | pass | carried test, target 20 and a target-100 variant for the sync-attempt clause (Q-122) |
| AC-10 | pass | carried test, both kinds over the seeds; M2, M11b |
| AC-11 | pass | `TestSF_AC11a_MissingResult`, `TestSF_AC11b*`, `TestSF_AC11c_Counts`; M9, M10 |
| AC-12 | pass | `TestWS_AC09_NoEquivocationAcrossRestarts` (stricter), `TestWS_AC12a_FailureRule`, `TestWS_AC12b_RestartAfterEnd` |
| AC-13 | pass | CAND-T27-golist (no `internal/byzantine`), `TestNodeBinaryHasNoByzantine`, archtest cases |
| AC-14 | pass | CAND-golden-diff, CAND-seed42 = BASE-seed42, CAND-test-race; review: no weaker assertion |
| AC-15 | pass | sim race median 194.4 s vs base 217.9 s; quick 3.0 s (≤ 2 min); full 2.1 s (≤ 10 min); CAND-test-race exit 0 |
| AC-16 | pass | M1..M10 killed on dc82786 (`evidence-notes/mutants.md`) |

Security: T-01, T-07 (AC-06, AC-04), T-09, T-13 (AC-09, AC-08), T-11 (AC-10), T-12 (AC-08), T-27 (AC-13) tested. Not applicable: injection, authentication matrix, SSRF, LLM, data exposure, file upload (test code only; no new input path, network or file in the product). Threat model r12: no change (no new trust boundary, asset or untrusted input of the product; the T-27 boundary is kept). Security tooling: REG.static (vet, staticcheck, gofmt, stdlib guard), REG.vuln, REG.secrets, REG.fuzz exit 0; no new decoder, no new fuzz target.
Contracts: no change of C1–C11; the internal Go form is recorded above.
Not necessary code removed: `SyncStartedC`, `retired`, `addCounts`, `addFrames`, `actorCounts`, `SyncFromB` (BN-R1-04).

## Merge
- Merged into `main` by `proven:integrator` (agent ada5873a18f5b87e1): merge commit 6306717 (main was at ca37c23); `git diff --stat dc82786 6306717 -- . ':!proven'` empty. Smoke set on main, all exit 0 (logs `evidence-notes/smoke-main/`, f81a370): build, vet, the six named scenarios with seed 42 (PASS lines), the determinism pair (`-seed 42` two times, equal output), demo-smoke.
- Session model confirmation: `pending (driver)` for the subagents of this session; the coordinator ran on claude-opus-5-5.

## Blockers and next action
No blocker. Task done. Owner items: OQ-69 (ratification RAT-141..RAT-148), OQ-70 (remove the worktree `bin/bn-mut-1`). Next plan task: mass-runner (the driver selects it).
Resume: `/proven:deliver byzantine-nodes --factory` (the driver), or `/proven:deliver byzantine-nodes` from a new Opus session in `~/factory/consensus`.
