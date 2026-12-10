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

## Last review of the integrated candidate (delivery)

### Round 1 — candidate 777e48c (code 6b34af1), base 6707574
Reviewers: two new `proven:reviewer` (Opus), concern areas that do not overlap: (1) network faults, GST, crash hooks, time limit, determinism (`internal/sim/{sim.go,faults.go,faults_test.go}`, `internal/sim/runner/runner_test.go`); (2) disk port and disk model (`internal/wal/disk.go`, `internal/sim/disk*.go`, `internal/archtest/arch_test.go`). Inputs: goal r5, contracts r15 (C2, C5, C8, C11), design.md, ADR-0002, ADR-0003, skeleton.md row "Crash/restart", evidence package `review-evidence.md` and `evidence/review-diff.patch` (sha256 22accd52…c442). No author rationale given.
Area verdicts: (1) PASS (0 blocker, 0 major); (2) CHANGES_REQUIRED (0 blocker, 2 major). Consolidated verdict (coordinator): CHANGES_REQUIRED, 0 blocker, 2 major. Both reviewers: no speculative or dead code; no later-task behavior (C-02); C11 port matches exactly; happy path unchanged (C-04, seed 42 digest and 267 events equal to the walking-skeleton evidence).

| ID | Severity | Req / AC | Finding (short) | Remedy | Disposition |
|---|---|---|---|---|---|
| SF-R1-01 | minor | R-04 | A crash schedule changes observer loss records before the crash: `down(to, at)` is tested before partition and rate, so a send at 290 ms lost by partition is reported late with reason crash (faults.go:197-206) | test crash last; test with partition or loss rate + crash, compare pre-crash records | open → repair round 1 |
| SF-R1-02 | minor | AC-05, A-08 | Time-limit boundary not tested (`>=` → `>` mutant survives) | crashes at 499 ms and 500 ms in the limited run | open → repair round 1 |
| SF-R1-03 | minor | R-04 tie rule | No test of crash/restart before other events at the same time (deleting `first()` survives) | crash a non-proposer at its 1 s propose timer | open → repair round 1 |
| SF-R1-04 | minor | AC-07 | First action at restart: proposal not decoded, `At == restart` not asserted | decode height, assert time | open → repair round 1 |
| SF-R1-05 | note | AC-06 | Runner test uses other seeds and does not count crash/restart records | count records | open → repair round 1 |
| SF-R1-06 | note | R-01 | NaN rates accepted; very large delays can overflow; touching crash windows refused | refuse NaN and overflow; keep touching-window refusal (stricter, documented) | open → repair round 1 |
| SF-R1-07 | note | doc | Crash at time 0 comes after `Start` actions | document or require `At > 0` | open → repair round 1 |
| SF-R1-08 | note | minimality | Frame SHA-256 computed with no observer | guard on observer | open → repair round 1 |
| SF-R1-09 | note | doc | Observer not safe for parallel seeds | document per-run use | open → repair round 1 |
| SF-R2-01 | major | R-05, AC-09 (c) | Unsynced range kept as one hull: synced bytes not written again inside it are torn (counterexample: synced `AAAAAAAAAA`, append `BBBB`, `OpenWrite` write `XY`, PL zero → 14 zero bytes; expected `\0\0AAAAAAAA\0\0\0\0`) | track the written byte set; AC-09 (c) test with a gap, zero and garbage | open → repair round 1 |
| SF-R2-02 | major | R-05, R-06 | Bytes of a failed `Sync` stay "lost" after a later rewrite and good `Sync` (counterexample: `EEEE` durable, `DDDD` + SyncLost, `OpenWrite` `NNNNNNNN`, `Sync` nil, PL → `NNNN\0\0\0\0`; expected `NNNNNNNN`) | a later write removes bytes from the lost set; AC-10 variant | open → repair round 1 |
| SF-R2-03 | minor | AC-11, A-07 | `Fault{N>0, Op: OpSync, Mode: SyncLost}` hitting a Write returns (0, nil) | with `N > 0` and `Op` set, require the op to match | open → repair round 1 |
| SF-R2-04 | minor | AC-11 | `Delete` after an unsynced rename: the inode comes back under its old name after PL | drop gone inodes at PL | open → repair round 1 |
| SF-R2-05 | minor | AC-09 (a)/(d), AC-11 | Missing tests: seeded directory choice coverage; PC after OpenWrite/truncate and failed-Sync sequences; Write fault by number; durable truncation | add the tests; mutation check `seededChoice` returns all | open → repair round 1 |
| SF-R2-06 | minor | C11 rule | Disk test-API comment not in the package doc | move into package doc | open → repair round 1 |
| SF-R2-07 | note | C-01 doc | Comment says "never iterates a map" | reword | open → repair round 1 |
| SF-R2-08 | note | AC-12 | `tornsOf` looks only at `f`, `f.tmp`; junk inode can come back torn under `f.tmp` | no effect on the check of `f`; optional | open → repair round 1 |

Repair round 1: code commit 5156e6c (candidate 4fdff55). Dispositions after round 2 are in the round 2 table below.

### Round 2 — candidate 4fdff55 (code 5156e6c), base 6707574
Reviewer: one new `proven:reviewer` (Opus), agent ade616654d0f9b101, delivery session 2. Scope: each round 1 finding against the repair delta 6b34af1..5156e6c; both majors traced again with their counterexamples; six new counterexamples on the byte-range set and the lost set traced by hand against R-05, R-06, C5, C11; new defects of the repair (C-01, C-04, ADR-0003, races, edge inputs, dead code); AC-01..AC-13 coverage of the full candidate. Inputs: goal r5, contracts r15 (C2, C5, C8, C11), design.md, round 1 table, `review-evidence-r2.md`, `evidence/review-diff-r2-repair.patch` (sha256 86d02209…8f54), `evidence/review-diff-r2-full.patch` (sha256 00732eae…06ed), evidence logs. No author rationale given. Limits stated by the reviewer: ADR texts and the threat model text not read again (layering and the `go` rule rely on `internal/archtest` in C.test; round 1 read them); the logs of vuln, secrets, fuzz-long, demo-smoke, compose-smoke not opened (recorded exit 0).
Identity: HEAD ffb1a8a before and after the review; `git diff --stat 4fdff55 HEAD -- . ':!proven'` empty (coordinator).
Verdict: PASS — 0 blocker, 0 major, 0 minor, 3 notes. The candidate is minimal: each added function of the byte-range set is used; no speculative or dead code; no later-task behavior (C-02).

| ID | Severity | Req / AC | Finding (short) | Disposition |
|---|---|---|---|---|
| SF-R2-01 | major | R-05, AC-09 (c) | hull of unsynced range | fixed: byte-range set (`disk.go:98-167, 557-561, 716-753`); test `disk_test.go:807` fails on 6b34af1 |
| SF-R2-02 | major | R-05, R-06 | lost bytes stay after rewrite | fixed: write removes its bytes from the lost set (`disk.go:560`); test `disk_test.go:856` fails on 6b34af1 |
| SF-R2-03 | minor | AC-11 | fault by number on wrong op | fixed (`disk.go:330`; test `:910`) |
| SF-R2-04 | minor | AC-11 | deleted inode comes back | fixed (`disk.go:688-692`; test `:932`) |
| SF-R2-05 | minor | AC-09, AC-11 | missing tests | fixed (tests `:948`, `:970`, `:1002`, `:1024`) |
| SF-R2-06, SF-R2-07 | minor, note | doc | test-API doc, map wording | fixed (`sim.go:40-56`, `disk.go:17-19`) |
| SF-R2-08 | note | AC-12 | `tornsOf` scope | not done; accepted by the reviewer: a rename records the new temp inode, so the junk inode cannot reach `f` |
| SF-R1-01 | minor | R-04 | crash reason order | fixed (`faults.go:211-220`; tests `faults_test.go:595, 630`) |
| SF-R1-02 | minor | AC-05 | limit boundary | fixed (test `:663`) |
| SF-R1-03 | minor | R-04 | tie rule | fixed (test `:680`) |
| SF-R1-04 | minor | AC-07 | first action at restart | mostly fixed (time and record kind, `:524-535`); height not decoded → SF-R3-02 |
| SF-R1-05 | note | AC-06 | record counts | fixed (`runner_test.go:31-41`) |
| SF-R1-06 | note | R-01 | NaN, overflow | fixed (`faults.go:76, 79, 39-43`; test `:704`) |
| SF-R1-07..09 | note | doc, minimality | crash at 0, hash guard, observer doc | fixed |
| SF-R3-01 | note | R-05, R-06 (RISK-20) | after `OpenWrite(truncate)`, write, failed `Sync`, then a nil `Sync`, the model restores old synced bytes inside the truncated range (`disk.go:584-599`, `:420-424`); R-05 does not pin this case; the path needs a second `Sync` after a failed one, which C5 forbids | recorded as a residual of RISK-20 (history 2026-12-11); no AC affected; no change in this task |
| SF-R3-02 | note | AC-07 | proposal height not decoded in the proposer branch | recorded; low risk (node unchanged, C-03); no change |
| SF-R3-03 | note | doc | package doc omits "bytes of a failed `Sync` not written again" | recorded; no change (wording only; wal-signguard contract can cite R-05 and R-06 directly) |

Coordinator decision on the notes: notes do not stop `done` (delivery policy section 7). A code change for a note would invalidate the full regression run for no requirement gain.
