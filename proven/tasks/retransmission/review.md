# Reviews: retransmission

## Contract review (input contract, section 5.4, item 5)

### Round 1 — goal r1 — FAIL
Reviewer: new `proven:reviewer` (Opus), 2026-12-11, read-only (no git, no test run). Inputs: goal r1; input contract §2, §3, §5.4, §5.5; profile r10 (F-22, S-F5, NFR-02/03/04, mandate); contracts.md r17 (C1 :32, :39–55; C2 :87–116); ADR-0007 r4; threat model T-04, T-09; plan :55 (RAT-80); risks RISK-12, RISK-24, RISK-29; skeleton.md :72; vote-conflicts AC-07 and design-note §5; code `node.go`, `consensus.go`, `sim.go`, `faults.go`, `runtime.go`, sim tests.

Hand traces: AC-05 (b) and AC-06 (b) stall as written (at most 2 prevotes per node, no timeoutPrevote, empty queue → `liveness`, `sim.go:331`); AC-05 (a) and AC-06 (a) reach the target (precommits are sent at or after GST and arrive within Delta, so no node falls behind; PostLoss > 0 correctly left out, RISK-21); AC-07 decides in round 2 and M4 stalls only if w ≠ node 1's own round-1 block (RT-C-01); restart step 6 correctly excluded.

| ID | Severity | Location | Finding | Remedy | Disposition (r2) |
|---|---|---|---|---|---|
| RT-C-01 | major | AC-07 setup | A "valid height-1 block" w can equal node 1's own empty round-1 block u (no proposer field in the header; empty pool) → all decide in round 1, also with M4; RAT-80 (1) would pass without a test of the transfer. | w has a transaction that no honest pool holds; assert node 1's round-1 value ≠ hash(w); decision round ≥ 2. | fixed: AC-07 setup and observables |
| RT-C-02 | minor | AC-07 observables | No first-vote setup check at node 1; "locked (snapshot)" not observable; test P against timeouts not given. | Setup check of id(v) as first vote; lock from the Snap of the persisted precommit intent; give test timeouts and P. | fixed |
| RT-C-03 | minor | R-01, AC-02, `node.Config` | P ≤ 0 not defined: 0 = off breaks R-07 in the product; `After(0)` loops. | Define it; add an AC-02 case. | fixed: A-02 (P ≤ 0 → 500 ms default), AC-02 (b); "off" only in the sim (A-03) |
| RT-C-04 | minor | AC-05, AC-06 | `HasGST` missing → `usage` (`faults.go:89-90`). | Write `HasGST: true`. | fixed |
| RT-C-05 | minor | AC-08 | A height can be shorter than P; "a node counter" is a new product API. | Height of 2P or more; test-only observation. | fixed (AC-08, §Interface contracts) |
| RT-C-06 | minor | AC-04 (b) | "Snapshot stays the same" not observable at node level. | No Persist, no send, no timer, `KnownVotes()` unchanged, twin-node compare. | fixed |
| RT-C-07 | minor | C-05, RISK-29 | Scope of "crash-restart sim test" unclear; retransmission makes RISK-29 more likely. | Name runner quick/full and `sim-full`; update RISK-29. | fixed (C-05; register history entry) |
| RT-C-08 | note | R-01 order | Order is more than C2 says. | Make it an assumption. | fixed: A-08 (RAT-88) |
| RT-C-09 | note | §Interface contracts | A-02 cited as RAT-81; RAT rows not written. | Correct; write rows before `ready`. | fixed; RAT-81..RAT-88 written |
| RT-C-10 | note | C-02 vs AC-11 | C-02 limits product code, AC-11 diff limits all code. | Make them agree. | fixed: C-02 covers all code |
| RT-C-11 | note | A-07; threat model | No mutant for the vote part of R-03; threat model is draft r10 (RAT-71 pending). | Optional mutant; note. | fixed: M7; note in §Risks |

### Round 2 — goal r2 — FAIL
Reviewer: new `proven:reviewer` (Opus), 2026-12-11, read-only. Inputs as round 1, plus `wal/mem.go`, `internal/app`, `internal/sim/runner` tests, `ratification.md` RAT-81..RAT-88. Round-1 items: RT-C-01..RT-C-06, RT-C-08..RT-C-11 verified; RT-C-07 not fixed (RT-C2-01, RT-C2-02).
Hand traces: AC-07 decides w in round 2 (ticks of nodes 2 and 3 carry the Byzantine id(w); node 1 stores it with 2 = f+1 supporters; proposer 2 sends w with valid round 0; line 28 holds at node 1); M4 stalls rounds 2..8; setup checks observable (`n.core.KnownVotes()` in-package, precommit Snap through `wal.Mem` before `DropBelow`). AC-05, AC-06 (a), (b) hold with `HasGST` (partition End = GST permitted, `faults.go:96`). AC-02 (b), AC-04 (b) hold (`consensus.go:336`, `:361-364`). AC-08 feasible with the barrier and the pause (one tick in each pause).

| ID | Severity | Location | Finding | Remedy | Disposition (r3) |
|---|---|---|---|---|---|
| RT-C2-01 | major | C-05 | C-05 named the quick and full modes as crash-restart runs; they have no faults (`runner_test.go:66`). The real crash-restart runner test `TestAC06_ParallelFaultRuns` (`:15-46`) fails only on `usage` or `internal`, so an `agreement` result passes unseen. | Name that test; record `Result.Failure` of its 12 seeds at base and candidate; `agreement` → `blocked`; permit the stronger assertion. | fixed: C-05, C-04 (c) (coordinator verified `runner_test.go:15-46`) |
| RT-C2-02 | minor | §Risks | The RISK-29 register entry was not written. | Write RISK-29 and RISK-12 rows before `ready`. | fixed: `proven/risks.md` history rows (RISK-29, RISK-12, RISK-24, RISK-21) |
| RT-C2-03 | minor | AC-02, AC-08 refs | No approved profile item cited. | Add F-22. | fixed (F-22; F-11 in AC-08) |
| RT-C2-04 | note | R-01 | The runtime pause can delay a tick (RAT-36). | Say so. | fixed |
| RT-C2-05 | note | R-04, AC-04 | C1 inv. 4 (a) covers votes only. | Cite T-04 for proposals. | fixed |
| RT-C2-06 | note | C-04 | Test doubles must change for the interface (`recorder`, `fakeTimers`). | Permit them. | fixed: C-04 (b) |
| RT-C2-07 | note | baseline; AC-06 | Line range `255-273`; `Observation` has no commit kind. | Correct; name `recDecide`. | fixed |

### Round 3 — goal r3 — FAIL
Reviewer: new `proven:reviewer` (Opus), 2026-12-11, read-only. Round-2 items: RT-C2-02..07 verified; RT-C2-01 not fixed (RT-C3-01). Fresh check: traceability OK (only extra item is A-08); AC-05, AC-06, AC-08 feasible; no hidden scope.

| ID | Severity | Location | Finding | Remedy | Disposition (r4) |
|---|---|---|---|---|---|
| RT-C3-01 | major | C-05 | The sim checks Agreement only when all nodes reach the target (`sim.go:330-381`); a two-restart run that forks and then stalls ends with `liveness`, so a check of `Result.Failure` cannot see the fork. `TestAC06_FaultRunDeterminism` (`allFaults`, `faults_test.go:293-339`) and the runner test do not call `agree`. | Trigger = two different blocks at one height in the stores (prefix check of `agree`), after each run with any result, for `allFaults()` on `fixedSeeds` and seeds 100..111, base and candidate; correct the register. | fixed: C-05 (coordinator verified `allFaults` = the runner configuration, `agree` at `faults_test.go:216`); RISK-29 row and history |
| RT-C3-02 | minor | `risks.md` RISK-29 row | Likelihood "low" and the old trigger. | Update. | fixed (medium; trigger = retransmission C-05) |
| RT-C3-03 | note | RAT-81..88 | Source "goal r2". | Change to the current revision. | fixed (goal r4) |
| RT-C3-04 | note | C-04 (b) | The `fakeTimers` delay is not an interface change. | Separate reason. | fixed (C-04 (b) "must record what an AC observes") |

### Round 4 — goal r4 — PASS
Reviewer: new `proven:reviewer` (Opus), 2026-12-11, read-only. Round-3 items RT-C3-01..04 verified (`sim.go:330-332` returns `liveness` before the Agreement loop; `fail` returns the sim so the stores can be read; `agree` pairwise at `faults_test.go:216-235`; `allFaults()` byte-equal to the runner configuration; 22 seeds; `risks.md:41` and history; RAT-81..88 match A-01..A-08). Fresh check of the r4 changes: traceability OK (NFR-01 "in each simulation run"); no added scope; assumptions unchanged and within item 4; the fork check is falsifiable. 0 blocker, 0 major.

| ID | Severity | Location | Finding | Remedy | Disposition (r5) |
|---|---|---|---|---|---|
| RT-C4-01 | minor | C-05 | "Each other test with `Faults.Crashes`": several such tests use `Run` (no sim object), the runner package has none; scope unclear. | Limit the scope; exclude `usage` runs and the runner package. | fixed: two-restart runs only; one-restart tests and the runner package unchanged |
| RT-C4-02 | minor | C-05, A-06 | How to get the base evidence is not written; the C-05 test and the 60 s budget. | Temporary test at the base, not committed; budget rule. | fixed: temporary worktree; A-06 (and RAT-86): C-05 test outside the 60 s budget, seeds not cut |
| RT-C4-03 | note | C-05 | A fork already at the base is not handled. | Record and stop as `blocked`. | fixed |
| RT-C4-04 | note | C-05, RISK-29 | The fork check sees only committed forks. | None (agrees with the RISK-29 trigger). | no change |

Result: contract `ready` under the issue rule (r5 = r4 plus the round 4 minor remedies only).

Traceability, scope and assumptions (round 1 result): each R and AC cites a clause that says what is claimed (except RT-C-08); no hidden product requirement; A-01..A-07 each give alternatives and a reason, pick the more reversible option, and change no frozen contract (A-01 keeps P out of genesis, C9).

## Code review (delivery)

### Round 1 — candidate a254fe2 (tree 6de2ddd) — PASS
Reviewer: new `proven:reviewer` (Opus; model pending (driver)). Inputs: goal r5, `review-package/` (diff, paths, identity), contracts.md r17 (unchanged blob 67a48fb), ADR-0002, ADR-0003, ADR-0007 r4, threat model T-04, T-09, vote-conflicts design-note §5, evidence (BASE*, C.*, REG.* on 79d06cb = code a254fe2). Verdict PASS: 0 blocker, 0 major, 3 minor, 5 notes. Minimality: the diff stays in the contract scope, except RT-R1-05.

| ID | Severity | Ref | Finding | Remedy | Disposition |
|---|---|---|---|---|---|
| RT-R1-01 | minor | R-01, AC-02 (a) | `retransmit_test.go:110-115` changes the height with a direct store append; no test counts scheduled ticks across a real commit. A mutant that adds a second `scheduleTick` in `commit` is not detected. | In AC-04 (a) assert exactly one pending `RetransmitTick` after the real commit; run that mutant once. | fix (round 2) |
| RT-R1-02 | minor | R-06, RISK-12, RISK-23 | Quick and full mode reach the target before 500 ms, so no tick fires there; event totals equal at base and candidate. `internal/sim` race time 77.8 s → 173.1 s from existing time-limited tests. | Record on RISK-12 and RISK-23; the coordinator decides the sim P. | accepted: AC-09 passes as written; A-01 lets the sim P rise only when AC-09 fails; P stays 500 ms. Evidence recorded on RISK-12, RISK-23. |
| RT-R1-03 | minor | C-05 evidence | `BASE.c05` is not in `evidence.json` (the coordinator dropped it: it ran on the patched tree, not on the base); the log has no command, commit or test-file hash. | Record the command, the base commit and the hash of the applied test file. | fix (round 2: base run again with the revised test file; header with the base commit and the `git hash-object` of the file) |
| RT-R1-04 | note | AC-08 | 3 real nodes and a spy peer, not 4 nodes; `heightAtDup` is not asserted. | none necessary | spy accepted as "one peer held back" (AC-08 setup); assertion added (round 2) |
| RT-R1-05 | note | minimality | `keepOwn` (`node.go:530-537`) uses a sorted insert with a replace branch; append is enough for the real core. | optional | no change: the sorted insert keeps the A-08 order independent of the core emission order; small, product code stays unchanged after the mutant runs |
| RT-R1-06 | note | C-05 evidence | `forkcheck_test.go:32-34` logs `fork=false` for later forked seeds after the first fork. | compute the flag for each seed | fix (round 2) |
| RT-R1-07 | note | identity | HEAD after the review package is 943a272; regression on 79d06cb. | confirm identity | confirmed: `git diff --stat a254fe2 HEAD -- . ':!proven'` empty; tree 6de2ddd |
| RT-R1-08 | note | AC-03 (b) | no check that the round-5 prevote reached the core. | assert a `VoteIn` of round 5 | fix (round 2) |

### Round 2 — candidate da81dd6 (test-only changes after round 1) — PASS
Reviewer: new `proven:reviewer` (Opus; model pending (driver)). Inputs: `review-package/round2.patch` (a254fe2 → da81dd6, three test files), the round 1 table, the test files, `evidence/BASE.c05.log`, `evidence/mutants/M8.*`, `evidence.json` (C.* and REG.* on da81dd6). Verdict PASS: 0 blocker, 0 major, 0 minor, 3 notes. RT-R1-01, RT-R1-03, RT-R1-04, RT-R1-06, RT-R1-08 closed; dispositions of RT-R1-02 and RT-R1-05 accepted. No assertion weaker.

| ID | Severity | Ref | Finding | Remedy | Disposition |
|---|---|---|---|---|---|
| RT-R2-01 | note | AC-08 | `heightAtDup` is read at the next 10 ms poll, not at the arrival of the duplicate; a commit in that gap can give a false failure (not a false pass). | run the test 50 times; if it fails, read the heights under the spy lock | checked: `C.ac08x50` (`go test -race -count=50 -run TestRT_AC08_RuntimeRetransmitsOverTCP ./internal/runtime/`) exit 0, 0 FAIL, 62.9 s; no change |
| RT-R2-02 | note | C-05 log | `forked = st.Failed()` is correct only while `agree` uses `Errorf`. | `forked = !t.Run(...)` (optional) | no change (correct now; log only) |
| RT-R2-03 | note | evidence | M1..M7 ran on the round 1 tests; round 2 only adds assertions, so the kills stay valid. `C.c05.log` identity comes from `evidence.json`. | none | no change |
