# Adversarial review: sim-faults

## Contract review (factory issue rule, input contract 5.4 item 5)

### Round 1
Type: design (contract trace check)
Reviewer/profile and confirmed model: new `proven:reviewer` (Opus by definition), agent a10433ea286023a7f
Contract revision and source identity: goal.md r1 (working tree, uncommitted; sha256 e307eca9…a8f before the AC-01 wording repair)
Baseline / candidate identity: `main` 0aa0de2
Scope and inspected evidence: goal r1; input contract 5.4, §2, §3; profile r6 (F-10, NFR-02..06, S-F5, S-F6, mandate); skeleton.md (Crash/restart row, row 3, DRV-23); contracts r14 (C2, C5, C8); ADR-0002, ADR-0003, ADR-0005, ADR-0007; threat model T-14, T-15; plan.md; readiness.md; risks.md; ratification.md; `internal/sim/sim.go`, `sim_test.go`, `runner.go`, `internal/node/node.go`, `internal/consensus/consensus.go`, `internal/wal/mem.go`, `cmd/sim/main.go`, `internal/archtest/arch_test.go`
Verdict: CHANGES_REQUIRED
Trace (items 1–3): pass — each R and AC cites a profile or threat-model item and an architecture clause; no new product requirement; no reserved item.

| Finding ID | Severity | Criterion | Location and evidence | Counterexample / impact | Smallest remedy | Disposition / verification |
|---|---|---|---|---|---|---|
| SF-C-01 | major | falsifiability | AC-06/07 crash at 300 ms; default delays end the run at height 3 within about 180 ms | crash never processed; AC-07 fails for correct code | crash times inside the run; assert the records | fixed r2 (AC-06, AC-07, AC-08) |
| SF-C-02 | major | falsifiability | AC-01/AC-03 post-GST parts in full runs; no timeout handlers, no retransmission | no send after GST; vacuous or impossible | network model as a unit with synthetic sends in both phases | fixed r2 (AC-01..AC-04 network model unit) |
| SF-C-03 | major | falsifiability | AC-09 "never all of D by durability" | not observable | pin the torn form | fixed r2 (AC-10 zero region pinned) |
| SF-C-04 | major | ambiguity; T-15 (g) | unsynced lists per directory not stated | a model where `Sync` of `wal/` makes `blocks/` durable passes | one list per directory; AC for two directories | fixed r2 (R-05, A-06, AC-09 (f)) |
| SF-C-05 | minor | item 3; minimality | C-03 permitted node changes | sim seam in `cmd/node` | remove; stop and report | fixed r2 (C-03, stop limits) |
| SF-C-06 | minor | 5.5 records | no RAT rows, register rows, RISK-20 | approval cites missing records | add them before `ready` | first marked fixed in error (round 2 found the rows absent); fixed with r3: RAT-18..RAT-25, register rows `sim-faults/…`, RISK-20 |
| SF-C-07 | minor | ambiguity | partition interval; group rules | delivery at the boundary | [start, end); group rules in A-01 | fixed r2 |
| SF-C-08 | minor | ambiguity | A-06 create over existing name; "16 states"; k = 0 | two models differ | inode rule; "arrangements"; k = 0 | fixed r2 (A-06, AC-09 (d)) |
| SF-C-09 | minor | port vs T-14 | exclusive create only; W3, W5 need non-exclusive open | port revision later | add non-exclusive open for mutants | fixed r2 (§Interface contracts) |
| SF-C-10 | minor | false positive | AC-11 boundary count from the same helper | a helper that skips operations passes | hand-written operation list | fixed r2 (AC-12) |
| SF-C-11 | minor | test duration | stalled fault runs go to 200,000 events | `go test` timeout | virtual-time limit | fixed r2 (A-08, AC-05, verification) |
| SF-C-12 | note | §2 | port accepted only before `done` | — | fix operations and semantics now | fixed r2 (C-06) |
| SF-C-13 | note | clarity | S-06 header; C-04 wording; A-02 source; crash without restart; consecutive runner seeds; `-buildvcs=true` | — | wording | fixed r2 |

### Round 2
Reviewer: new `proven:reviewer` (Opus by definition), agent a14e1f08af641c9ef. Contract: goal r2 (working tree). Verdict: CHANGES_REQUIRED (SF-C-09 reopened, SF-C-14 major; SF-C-06 not fixed). Confirmed fixed: SF-C-01..05, 07, 08, 10..13. A-08 accepted as a permitted assumption (sim design, PC-11; values stay with invariants). A-06 gives one state per arrangement; the correct `WriteAtomic` copy passes in each arrangement. C-03 feasible with `node.New` and `Start`.

| Finding ID | Severity | Criterion | Evidence | Remedy | Disposition |
|---|---|---|---|---|---|
| SF-C-09 (reopened) | major | port vs T-14 W5 | non-exclusive open truncates; W5 mutant cannot fail | `O_CREATE\|O_WRONLY` without truncation, optional truncate flag, AC row | fixed r3 (§Interface contracts, AC-09) |
| SF-C-14 | major | R-04 / A-05 / AC-07 | crash loss rule ambiguous (send vs delivery time) | lost if send or delivery time in [crash, restart) | fixed r3 (R-04, A-05, AC-07) |
| SF-C-06 | minor | 5.5 records | rows absent | add rows | fixed with r3 (RAT-18..RAT-25, register, RISK-20) |
| SF-C-15 | minor | AC-07 false positive | node 2 can be at height 0 at the crash | assert height ≥ 1 | fixed r3 |
| SF-C-16 | minor | AC-04 (a) oracle | drawn delivery time not observable | loss record with drawn delivery time | fixed r3 (terms, AC-04 (a)) |
| SF-C-17 | minor | AC-10 vs delegated torn rules | "zero region" form not defined | define pinned forms | fixed r3 (R-05, AC-10 append) |
| SF-C-18 | minor | GST optional | R-02 vs AC-05, AC-07 | GST optional; not checked against the limit; define "inside the run" | fixed r3 (R-02, A-02, AC-05, AC-06, terms) |
| SF-C-19 | minor | port semantics | absent-name errors; rename scope; directory close | `fs.ErrNotExist`, `fs.ErrExist`; rename in one directory | fixed r3 (§Interface contracts, AC-09) |
| SF-C-20 | minor | security claim untested | `cmd/node` dependency not checked | `go list -deps ./cmd/node` | fixed r3 (C-05, AC-13) |
| SF-C-21 | note | ties | crash vs delivery at one time | tie rule | fixed r3 (R-04) |
| SF-C-22 | note | scope | sim fail-stop marking (C2 step (2)) | non-goal | fixed r3 (non-goals) |

### Round 3
Reviewer: new `proven:reviewer` (Opus by definition), agent a8417ba6a793e1872. Contract: goal r3 (working tree, sha256 926f9bb415f622628d4c0ff542d9b8a07070579b313b4e54c46590dcb19be58b; the coordinator computed it before the review). Verdict: PASS (no blocker, no major). Round-2 dispositions confirmed (SF-C-06, 09, 14..22). Trace and item 4 pass; C-05 feasible (port in `internal/wal`, `wal_test` imports `internal/sim`).

| Finding ID | Severity | Criterion | Evidence | Remedy | Disposition |
|---|---|---|---|---|---|
| SF-C-23 | minor | R-05 vs AC-10 | "since the last successful `Sync`" vs the nil second `Sync`; entry not durable | unsynced range = since the last `Sync` that made data durable; durable entry before D | fixed r4 |
| SF-C-24 | minor | R-05 vs truncate | length after truncate + PL undefined | truncation not durable until `Sync` | fixed r4 (R-05) |
| SF-C-25 | minor | AC-06 falsifiability | "inside the run" = before the time limit only | define with target height; assert records; select seeds | fixed r4 (terms) |
| SF-C-26 | minor | AC-07 falsifiability | crash schedule can change draws before the crash | rule: no change before the first crash | fixed r4 (R-04, AC-07) |
| SF-C-27 | minor | AC-07 false positive | pause-and-resume passes | `Start` action at the restart | fixed r4 (AC-07) |
| SF-C-28 | minor | AC-01 vs R-02 | no post-GST lower bound | post-GST delays in [1 ms, Δ] | fixed r4 (R-02, A-02) |
| SF-C-29 | minor | port semantics | list order | byte order as `os.ReadDir` | fixed r4 |
| SF-C-30 | note | ambiguity | implicit values; limit boundary; GST without Δ | explicit values; events before the limit; refuse | fixed r4 (AC-03, AC-04, AC-05, A-02, A-08) |
| SF-C-31 | note | ambiguity | "open without create"; failed calls in the log; k values; list check scope | exact wording | fixed r4 (port, AC-12) |
| SF-C-32 | note | records | risks "Last reviewed"; change history order; plan row without S-06 | update | risks.md and goal history fixed in r4; plan row fixed after round 4 (round 4 found it open) |

### Round 4
Reviewer: new `proven:reviewer` (Opus by definition), agent abb88d0bbb4aef860. Contract: goal r4 (working tree, sha256 89fa1c0f6799233487143a0e85cd86eac1ec74353752665eb1fb25a8a983af17, computed by the coordinator before the review). Verdict: PASS (no blocker, no major). SF-C-23..SF-C-31 remedies confirmed; SF-C-32 partly open (plan row). The new R-04 rule (no change before the first crash) is a determinism property from NFR-03 and C8, not new scope. AC-07 `Start` action agrees with `node.Start` and `startRound`.

| Finding ID | Severity | Criterion | Evidence | Remedy | Disposition |
|---|---|---|---|---|---|
| SF-C-32 | note | records | plan row without S-06 | add S-06 | fixed (`proven/plan.md`) |
| SF-C-33 | minor | AC a correct implementation can fail | AC-04 (b) had GST and no Δ; A-02 refuses it | Δ and delays in (b); GST-without-Δ case in (c) | fixed r5 |
| SF-C-34 | minor | R-05 vs AC-09 (c) | length after truncate + power loss | one length rule | fixed r5 (length = larger of synced length and end of kept torn bytes) |
| SF-C-35 | minor | R-05 vs R-06 | fsync-error durability of later data | one rule | fixed r5 (R-05 follows R-06) |
| SF-C-36 | note | clarity | power-loss sentence split | two sentences | fixed r5 |
| SF-C-37 | note | AC-12 | k range at lengths 0 and 1 | 0 ≤ k < unsynced length | fixed r5 |
| SF-C-38 | note | records | RAT rows cite r3; RAT-19, RAT-25 narrower than r4 | update | fixed (RAT-18..RAT-25 cite r5; RAT-19, RAT-25 clauses; register rows) |

Coordinator check (2026-12-10): r5 contains only the round 4 remedies above, each the reviewer's smallest remedy. No requirement, AC selection, constraint or assumption selection changed, so the round 4 PASS covers r5 (precedent: message-validation r4). r5 sha256 before the status change: bab0d3c9b97f54f42d77bbfefdccc16487f918d999806587d2b29ddf7f918e11.

Residual risks and unverified checks: RISK-20 (disk model fidelity; reduce); RISK-01 (open until AC-06 evidence); a restarted proposer signs its proposal again before wal-signguard (no sign guard yet; expected; the invariants task can flag it); RAT-18..RAT-25 pending owner ratification; C-06 contracts r15 owed before `done`.
