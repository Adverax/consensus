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
