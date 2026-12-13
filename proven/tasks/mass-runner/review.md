# Review: mass-runner

## Contract review (input contract section 5.4, item 5)

### Round 1 — goal.md r1
Reviewer: new `proven:reviewer` (Opus; agent af7e65677611e0cf2), 2026-12-13. Inputs: goal.md r1, input contract §5.4 and §2, profile r10 and mandate, plan §Carried checks (RAT-68, RAT-139), invariants goal r3, byzantine-nodes goal r6, mempool goal r4, contracts.md C8, skeleton.md DRV-23, risks, code at `main` 413df3d (read-only; no command run).
Verdict: FAIL (4 major).

| ID | Severity | Location | Finding (short) | Disposition |
|---|---|---|---|---|
| MR-C-01 | major | A-03 (1), AC-05 (b), (f), M5, C-03 | A submission to a node that is down cannot occur at the base: the height of a down node is its last reported height (`sim.go:379-382`), so a later trigger waits for the restart. The rule changes nothing; the "waited" count is always 0; M5 has no code. | Fixed in r2: rule removed; AC-05 (f) is a regression test of the base behavior; RISK-27 sim part answered by it. |
| MR-C-02 | major | A-02 rows 8, 9; R-03, R-06, AC-06 | The named formula fixes each scenario to one seed class mod 30: S-F1..S-F4 get 2 of 4 nodes b; S-F6 always gets answer kind 2 (no answer), so T-12 forged answers never run in the mix. | Fixed in r2: scenario seed s' from the mix seed; R-03 and AC-03 (c) variant coverage; M8. |
| MR-C-03 | major | R-08, AC-08, A-06, C-04 | A `checked` seed is about 100× a `happy` seed; the `-race` budget of the tests is at risk; A-06 gave no usable lever (B0 is fixed). | Fixed in r2: Δ range [20 ms, 300 ms] (fewer heights per second); first-slice timing; tests use fewer heavy seeds (A-06); RISK-38 includes the run-time part. |
| MR-C-04 | major | A-02 time limit vs R-06, AC-06 (b) | "≥ 60 s after T0" contradicts the absolute 60 s limit of the named scenarios. | Fixed in r2: `named` keeps its own values, also the absolute limit. |
| MR-C-05 | minor | A-02 `delay`, `loss-partition` | A 60 s limit can end a correct run before T0 + B0 when R0 ≥ 5. | Fixed: limit ≥ T0 + B0(R0) + 30 s. |
| MR-C-06 | minor | A-03 (3)/(4), AC-05 (c) | A real missing transaction reports `liveness` at the time limit; no real-run AC. | Fixed: time-limit result rule in A-03 (3); AC-05 (g) real run; M5. |
| MR-C-07 | minor | A-03 (4) vs RAT-68, mempool A-03 | Two duplicate rules; one without the window. | Fixed: one rule with the 100-height window (A-03 (2)). |
| MR-C-08 | minor | A-02, C-06, AC-03 (b) | Ranges incomplete (GST, crash windows, triggers, Δ); GST 0 with a partition is refused by `validate`; restart wording differs. | Fixed: complete ranges; GST [1 s, 5 s] for partitions; one restart wording. |
| MR-C-09 | minor | R-01, R-02, AC-02 (c) | Treatment of caller `Config` fields by `mix` not defined. | Fixed: `mix` refuses caller `Faults`, `NonHonest`, `Workload`; target max; AC-01 (f). |
| MR-C-10 | note | A-04, R-07 | A-04 vs invariants A-08 "not printed"; R-07 citation. | Fixed. |
| MR-C-11 | note | A-01 | Base 1 reads NFR-04 "random seeds" as an interpretation. | Fixed: marked for the owner at RAT-149. |
| MR-C-12 | note | Risks, Approval | RISK-38 and RAT-149..RAT-154 only in goal.md. | Registered before `ready`. |
| MR-C-13 | note | R-05 vs A-03 (4) | Non-empty block count: run check or test assertion? | Fixed: test assertion (R-05, AC-05 (a)). |

### Round 2 — goal.md r2
Reviewer: new `proven:reviewer` (Opus; agent a80b42d9c46737aec), 2026-12-13. Inputs: goal.md r2, round 1 table, the same sources as round 1, plus `carried_test.go`, `retransmit_test.go`, `consensus.go` (read-only; no command run).
Verdict: PASS (0 blocker, 0 major; 6 minor, 8 notes). Round 1 dispositions verified: MR-C-01..MR-C-04, MR-C-06, MR-C-07, MR-C-09..MR-C-11, MR-C-13 fixed; MR-C-05, MR-C-08 fixed in part (MR-C2-09, MR-C2-05); MR-C-12 open until the registers (MR-C2-11). Feasibility checked by reading the code: AC-05 (g) (the others time out and prevote nil; the transaction reaches no other node), AC-03 (c) (s' delegated; far-future votes through the sim seam), A-03 stop rule only for `mix` (C-03 holds), AC-06 (b) (the digest has no seed or name record).

| ID | Severity | Location | Finding (short) | Disposition |
|---|---|---|---|---|
| MR-C2-01 | minor | R-07 vs AC-04 (a), (c) | The summary had no status per category and no R0 count, so AC-04 had no source. | Fixed in r3: R-07 and AC-04 (a). |
| MR-C2-02 | minor | C-02 | "New files" only, but `sim.go` must change (name check, stop rule). | Fixed in r3. |
| MR-C2-03 | minor | §Scope vs R-07, A-04 | Non-`mix` mode runs get the summary, which §Scope forbade. | Fixed in r3: §Scope names the summary as the one output change. |
| MR-C2-04 | minor | A-02 row 0 vs time limits | `fault-free` has zero `Faults` (no time limit) against "≥ T0 + 120 s". | Fixed in r3: `fault-free` has no time limit. |
| MR-C2-05 | minor | A-02 `crash`, delays | Overlapping crashes of one node and `Delay.Min` < 1 ms are refused by `validate`. | Fixed in r3. |
| MR-C2-06 | minor | A-05 M8 | M8 can be equivalent for some selection functions. | Fixed in r3: equivalence recorded, not counted. |
| MR-C2-07 | note | A-03 | Event limit and empty queue result; redundant `SubmitTx` condition. | Fixed in r3. |
| MR-C2-08 | note | AC-05 (g) | How the test turns on the workload check. | Fixed in r3: `mix` `workload` seed with an in-package hook. |
| MR-C2-09 | note | A-02 limit | R0 is known only at T0. | Fixed in r3: fixed limit from an upper bound of R0. |
| MR-C2-10 | note | AC-02 | Seed counts conflict. | Fixed in r3. |
| MR-C2-11 | note | registers | RISK-38, RAT-149..RAT-154 and the RISK-27 sim part not registered. | Fixed: registers updated with `ready`. |
| MR-C2-12 | note | A-05 P1 | P1 under `happy` not measured. | Fixed in r3: recorded if it fails. |
| MR-C2-13 | note | AC-05, AC-06 (a), A-06 | Test time of the `workload` and `byzantine` checks. | Fixed in r3: `NonHonest` from the configuration; per-test durations in the first slice. |
| MR-C2-14 | note | A-02 Δ | "Fewer events" is likely, not certain. | Fixed in r3: "probably"; the first slice measures it. |

Result: r3 = r2 plus the round 2 minor remedies and notes only. Contract `ready` under the mandate (input contract §5.4, item 6).

## Code review (delivery policy section 7)

### Round 1 — candidate 8880c37
Reviewer: new `proven:reviewer` (Opus; agent a0103c2ddcc479d5e; model `pending (driver)`), 2026-12-13. Candidate 8880c373e67aa6ba044c2f9684b4b64d8e1a9851 (tree 6b9624a0e7050e322f5c25fd0039700d747a14aa); base b1f070717eab0ac99e166cee7aa9b2391f80aa4f. Inputs: goal.md r3, contracts.md C8, ADR-0002 r4, ADR-0003 r2, invariants/byzantine-nodes/mempool goals, evidence package `review-evidence/round1/`, `evidence.json` and logs (all long checks present: regression steps, AC-09, AC-10 mutants), the source and tests. No author rationale given.
Verdict: INSUFFICIENT_EVIDENCE (0 blocker, 0 major; 5 minor, 3 notes). Reason: AC-11 (c) has no base-side evidence (MR-R1-02).
Disproved by the reviewer: the `checked` stop rule hides no liveness failure (same oracle, same end; P1 and P2 fail with `liveness`); `workload` only at the time limit with the target reached, event limit and empty queue stay `liveness`; workload after `scenario`; no submission to a node that is down; no overflow or empty range in the selection; s' keeps every R-03 variant (M8 not equivalent); refusal of caller fields before the first event; no shared state between runs; C-04 holds (two changed tests, listed); C-05, ADR-0002, ADR-0003 hold; no trust boundary change; minimality good.

| ID | Severity | Location | Finding (short) | Disposition |
|---|---|---|---|---|
| MR-R1-01 | minor | A-02 time limits; `internal/sim/mix.go:163-166,179,185`; `mix_test.go:113` | `delay` and `loss-partition` limit = GST + B0(R0 bound) + 30 s only, 69..117 s past T0, below the general floor T0 + 120 s; the AC-03 (b) test compares with the code's own `boundLimit`. | Accepted (coordinator): the literal reading applies — A-02 gives "≥ T0 + 120 s" for each category other than `fault-free` and `named`, and a floor cannot change. Remedy: limit = max(T0 + 120 s, T0 + B0(R0 bound) + 30 s), and a test with literal numbers. |
| MR-R1-02 | minor | AC-11 (c); `internal/sim/mixbase_test.go:14-29` | Hardcoded base digests with no base run on record. | Accepted: run the test at the base in a detached worktree, record the log. |
| MR-R1-03 | minor | A-03 (1); `internal/sim/workload.go:86-100` | No test of the eligibility boundaries (crash before submission, crash after the first commit stay eligible); two mutants survive. | Accepted: two input-seam cases; show both mutants killed. |
| MR-R1-04 | minor | R-03, R-06; `mix.go:80,340-345`; `sim.go:575-577` | No check that the far-future behavior has an effect; deletion of `scheduleFarFuture()` survives. | Accepted: run one `far-future` seed, assert far-future prevotes at honest nodes; show the deletion killed. |
| MR-R1-05 | minor | AC-07 (a), (b); `cmd/sim/mix_test.go` `TestMR_AC07_Summary` | Status counts matched anywhere, not on the `all:` line; per-category counts, three sums and seed order not asserted. | Accepted: exact lines built by the test; all six sums; seed order. |
| MR-R1-06 | note | `mix.go:324-335`, `workload.go:122-126` | `newHeights` repeats the oracle count; per-node loop cannot fire before Agreement; `t0` ≈ `lastRestart`. | Reuse the oracle count if the change is local; else recorded. The per-node loop stays: it is the A-03 (2) clause itself. |
| MR-R1-07 | note | `cmd/sim/main.go:76` | First-line repeat hint has no `-scenario`. | Recorded only: a change is a C8 form change (C-01); the gap was there at the base for named scenarios. |
| MR-R1-08 | note | `cmd/sim/mix_test.go`, AC-01 (c), AC-03 (b), AC-05 (g) | Comment "seeds 120..126" (runs 123..126); small assertion gaps. | Fix the comment; add the `post-loss`/`byzantine` partition share and the workload partition end to AC-03 (b) if cheap. |

Repairs: candidate fdae441 (`mix.go` limit; tests in `mix_test.go`, `workload_test.go`, `cmd/sim/mix_test.go`); MR-R1-06 declined (the oracle count is inline in the `liveness` closure; reuse is not local). Mutants R1..R4 killed; all records again on fdae441 (`state.md`).

### Round 2 — candidate fdae441
Reviewer: new `proven:reviewer` (Opus; agent a7179d226dc6f2b8c; model `pending (driver)`), 2026-12-13. Candidate fdae441cb5892bb53aa0c0e4d9f7bc08c617f71f (tree e4867c13787c8b4ffd92bbc9805119fb90bc9e3c). Inputs: goal.md r3, round 1 table, `review-evidence/round2-diff-repairs.patch` (8880c37 → fdae441), `round2-diff-full.patch` (base → fdae441), `evidence.json` and logs on fdae441, `evidence-notes/` (mutants, base AC-11 (c)), the source and tests. Review gate before the round: PASS.
Verdict: PASS (0 blocker, 0 major, 0 minor; 3 notes). Round 1 findings: MR-R1-01..MR-R1-05, MR-R1-08 closed (repairs verified, literals recomputed from `oracle.go`, the two not-run limit mutants killed by the literal case at GST 10 s by computation); MR-R1-06 closed (declined, recorded); MR-R1-07 closed (recorded only, C8). Full diff examined again for A-03 and R-07: no new finding.

| ID | Severity | Location | Finding (short) | Disposition |
|---|---|---|---|---|
| MR-R2-01 | note | `state.md` §Evidence, §Blockers | Recorded-runs table and next action still name 8880c37 and the repairs. | Fixed (coordinator): table marked as round 1 history; next action updated. |
| MR-R2-02 | note | `evidence-notes/base-ac11c.log` | The log does not show the commit of the base worktree. | Closed (coordinator check): `git -C bin/mr-base-c rev-parse HEAD` = b1f070717eab0ac99e166cee7aa9b2391f80aa4f; `status --short` shows only `?? internal/sim/mixbase_test.go`; `git hash-object` of that file and of the candidate file both 4c0b2f1c4a3ecd32e225cfaecefd901c0dfbcb60. |
| MR-R2-03 | note | `cmd/sim/mix_test.go:109-126,179-183` | `groupLine` copies `summary.go` `line()` for the means; an extra loop adds no check; the sync-commit sum of seeds 125..144 is not shown > 0, so a mutant that drops that sum can survive if it is 0. | Recorded, not repaired (note; residual test weakness of AC-07 (b) for one sum). The full-mode run shows sync commits 1 676, and the window has crash, workload and S-F6 seeds; a later task that edits `summary.go` can add the check. |
