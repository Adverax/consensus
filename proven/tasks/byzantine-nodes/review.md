# Review: byzantine-nodes

## Contract review (input contract section 5.4, item 5)

### Round 1 — goal.md r1
Reviewer: new `proven:reviewer` (Opus; agent aa9cacfdcb9053d74), 2026-12-12. Inputs: goal.md r1, input contract §5.4 and §2, profile r10 and mandate, plan §Carried checks and RAT-17, RAT-58, RAT-80, RAT-105, RAT-126, RAT-139, RAT-140, threat model r12, risks, vote-conflicts goal (RISK-24 shape), code at `main` 9834af7 (read-only).
Verdict: FAIL (2 major).

| ID | Severity | Location | Finding (short) | Disposition |
|---|---|---|---|---|
| BN-C-01 | major | R-04, A-03, AC-04 | The double-vote pair was one block and nil, never two blocks (S-F2 "votes for two blocks"); the split variant could not make the RISK-24 shape (Y and Z lock w needs proposal w). | Fixed in r2: pairs of two block hashes; split variant combined with the equivocating proposer; shape count > 0 (AC-04 (b)). |
| BN-C-02 | major | R-08, AC-08 (d), A-04 M4 | Sync rotation (`sync.go:133-147`, `:181-191`, `:246-254`) and the stop rule (`sim.go:506-511`) do not make c ask b; M4 not reliably killed. | Fixed in r2: S-F6 stop rule waits for the end of the first sync attempt of c (A-01); variant AC-08 (f) with b as the first peer for M4. |
| BN-C-03 | minor | AC-09 | "Its height" ambiguous; count rule. | Fixed: committed height + 3. |
| BN-C-04 | minor | AC-06, A-03, M1 | Bad frames, undecodable replacement and M1 sender not exact. | Fixed: proposal and vote frames only; same-type valid header with undecodable body; M1 by signed index. |
| BN-C-05 | minor | AC-08 (c) | Per-instance count does not exist. | Fixed: S-F6 check counts, A-05. |
| BN-C-06 | minor | A-03 sync server | Mixed round and invalid signature are the same rejection path. | Fixed: R2-02 body mismatch kind. |
| BN-C-07 | minor | M9 / AC-11 | No paired case. | Fixed: "each sync commit of c has source b". |
| BN-C-08 | minor | AC-12 (b) | A passing run cannot end with an honest node down. | Fixed: values and expected `liveness`. |
| BN-C-09 | minor | Interface contracts | Merge of caller `Config` fields not defined. | Fixed: rule and AC-01 (f). |
| BN-C-10 | minor | R-02 | `App.Execute` input missing in R-02. | Fixed. |
| BN-C-11 | minor | AC-04 (c) | `filter` only drops. | Fixed: drop window and send time. |
| BN-C-12 | minor | RISK-32 | Risk closed on a shape that avoids it. | Fixed: closes only with Evidence in each split seed; else residual (owner). |
| BN-C-13 | minor | AC-09 | Open attempt at the run end. | Fixed: attempts that start ≥ 2 s before the end. |
| BN-C-14 | minor | AC-10 | A node that skipped the round has no prevote. | Fixed: no prevote for a changed hash; each honest prevote nil. |
| BN-C-15 | minor | AC-08, A-08 | S-F6 target fixed and calibrated; fallback seeds lose coverage. | Fixed: fixed values; seed functions cover all kinds in seeds 1..5; a failing value → `blocked`. |
| BN-C-16 | minor | AC-02 (a) | New list entry vacuous without checker cases. | Fixed: two checker cases. |
| BN-C-17 | minor | AC-15 | Method incomplete. | Fixed: two runs each, medians, same host. |
| BN-C-18 | note | Refs | T-10; AC-16 refs. | Fixed. |
| BN-C-19 | note | A-07 | A plan decision with a carried check. | Fixed: A-07 type plan; carried check to demo. |
| BN-C-20 | note | R-08 | S-F6 needs b's consensus messages while c is down. | Fixed: R-08, C-07. |

### Round 2 — goal.md r2
Reviewer: new `proven:reviewer` (Opus; agent a9ec70ada51edbe55), 2026-12-12. Inputs as round 1, plus round 1 dispositions. Verdict: FAIL (3 major). Round 1: all fixed except BN-C-02, BN-C-11, BN-C-15 (partly; see BN-C2-01..BN-C2-05).

| ID | Severity | Location | Finding (short) | Disposition |
|---|---|---|---|---|
| BN-C2-01 | major | A-01 S-F6, AC-08 (b) | Restart at 1 s: the others stop for 1 s at the first height where c is the proposer (`consensus.go:252-255`), so c is only one height behind in about one seed of four. | Fixed in r3: restart at 3 s (two or more stops passed; c three or more heights behind). |
| BN-C2-02 | major | R-08, AC-08 (d), A-03 | b is asked, but often only for a height it does not hold (`Found = false`), so the forged answer is rare (`sync.go:133-147`, `:235-255`). | Fixed in r3: drop window of honest frames to c until the first `sync_started`; b is the first peer and gets a request for a height it holds in each run. |
| BN-C2-03 | major | AC-08 (f), M4 | A 100 ms window cannot make b first (no frame of b in that time). | Fixed in r3: the window lasts until the first `sync_started`; AC-08 (f) replaced; M4 paired with AC-08 (a), (b), (f). |
| BN-C2-04 | minor | A-01 stop rule | Failure name not defined if the stop rule waits until the time limit. | Fixed: stop rule removed. |
| BN-C2-05 | minor | AC-04 (c) | X can leave height h by sync or h+2 frames before the pair. | Fixed: drop also `BlockResponse` and h+2 frames; height of X asserted. |
| BN-C2-06 | minor | AC-04 (b), A-03 | Split variant: vote to X in nil rounds, b's precommit, "hold" time not defined. | Fixed: first and second vote of the pair; "first received" in the shape count. |
| BN-C2-07 | note | C-02 | Checker cases not named. | Fixed. |
| BN-C2-08 | note | A-02 | Exit 1 also for `scenario`. | Fixed. |

Reviewer checks with no defect (round 2): R2-02 kind reaches the node and `Valid` refuses it (`node.go:803-806`, `chain.go:66`, `block.go:146-147`); the split shape can occur; h+1 votes reach the detector at ingress (`node.go:427-431`); 100 heights take a few seconds of the 60 s limit; seeds 1..5 cover all kinds and crash types; `cmd/sim` and the runner pass zero `Faults` and `NonHonest`.

### Round 3 — goal.md r3
Reviewer: new `proven:reviewer` (Opus; agent a1e559e17052ca106), 2026-12-12. Verdict: FAIL (1 major). Round 2: BN-C2-01, -04..-08 fixed; BN-C2-02, -03 partly (see BN-C3-01). S-F6 checks with no defect: c is four or more heights behind at 3 s; b's first frame to c is its nil prevote at a height ≥ c's current height + 4 (trigger (a), signer b); kind 0 is refused with reason "commit", kind 1 with reason "block" (`sync_rejected`), kind 2 by the 500 ms request timeout, then `moveOn` to an honest peer; no false liveness failure (window < 0.8 s, B0 ≈ 24 s); M4 killed for kinds 0 and 1.

| ID | Severity | Location | Finding (short) | Disposition |
|---|---|---|---|---|
| BN-C3-01 | major | R-08, A-01, AC-08 (d) | The window filtered by sender, but trigger (a) uses the signer; b relays honest votes from `KnownVotes` (`node.go:284-290`, `:422-424`, `sync.go:127-137`), so an honest signer can be the first peer. | Fixed in r4: in the window only proposal and vote frames signed by b pass. |
| BN-C3-02 | minor | A-01 rationale | Each stop is the propose plus the precommit timeout (about 2 s; `rules.go:146-154`). | Fixed. |
| BN-C3-03 | minor | AC-01 (e) | A mode run prints no line for a passing seed (`cmd/sim/main.go:80-83`). | Fixed: assert on `runner.Run` results. |
| BN-C3-04 | note | A-01 | "Its height" ambiguous. | Fixed: current height (committed + 1) + 2. |
| BN-C3-05 | note | A-03 | Treatment of relayed and retransmitted frames not stated. | Fixed: common rule in A-03. |

### Round 4 — goal.md r4
Reviewer: new `proven:reviewer` (Opus; agent a780aa3964b1259ee), 2026-12-12. Verdict: FAIL (1 major). Round 3: BN-C3-01..-04 fixed (only `triggerA` and `onSyncDelay` start an attempt, both with the signer as the first peer; no other route into the window: `sim.go:552`, `faults.go:219`, `sim.go:791`, `restart.go:112-121`); BN-C3-05 partly (BN-C4-01). The A-03 common rule holds for S-F1, S-F2, AC-04 (b), S-F3, T-09, T-11, S-F6 (kind 0 always has two honest entries) and AC-04 (c).

| ID | Severity | Location | Finding (short) | Disposition |
|---|---|---|---|---|
| BN-C4-01 | major | R-06, AC-06, A-03 | S-F4 text ("each proposal and vote frame") and the "bad frames" count conflict with the common rule (relayed honest votes pass with valid signatures every P); the common rule also forbade the added invalid-signature frames. | Fixed in r5: b-signed frames only; bad frames = changed and added frames; relays not counted and not replaced; exception for the added S-F4 frames. |
| BN-C4-02 | minor | AC-01 (e) | "one name … and S-F6" ambiguous. | Fixed: two names. |
| BN-C4-03 | minor | A-03 Bad signature | Added frames at a retransmission not stated. | Fixed: at each send, also a retransmission. |
| BN-C4-04 | note | §Approval | Stale round number. | Fixed. |

### Round 5 — goal.md r5
Reviewer: new `proven:reviewer` (Opus; agent aa9b9dd34a99cdb43), 2026-12-12. Verdict: PASS (0 blocker, 0 major, 1 minor). Round 4: BN-C4-01..-04 fixed. Checks with no defect: the changed b-signed frames give "proposal check" or "vote check" (`node.go:364-366`, `:376-377`); an index outside the set is not refused by the decoder (`sign.go:86-98`, `:11-36`) and fails `Verify` (`sign.go:174-178`), so each bad frame gives exactly one event; honest nodes never relay b-signed frames (`node.go:284-291`); the AC-06 (b) differential stays feasible (same number of sends, same random draws, `sim.go:777-795`); the equivocation oracle skips an index ≥ n and checks the signature first (`oracle.go:398`, `:418`).

| ID | Severity | Location | Finding (short) | Disposition |
|---|---|---|---|---|
| BN-C5-01 | minor | A-03 Bad signature, AC-02 (b) | Receivers of the added S-F4 frames not named; AC-02 (b) checks them against the key of b. | Fixed in r6 (the only change from r5): same peers as the own vote frame; check against the set. |

Contract verdict: PASS on r5; r6 = r5 plus the BN-C5-01 remedy. Contract `ready` under the mandate (mandate r10, issue rule).

Reviewer notes kept (round 1): AC-07 Hs + 1 argument holds (`faults.go:215`); AC-06 (b) differential is feasible with a one-for-one replacement (`faults.go:197-211`); no product code or frozen contract change; no blocking risk.

## Code review

### Round 1 — candidate 99c19e8
Reviewer: new `proven:reviewer` (Opus; agent aef338c0149663a35; model `pending (driver)`), 2026-12-13. Package `review-evidence/round1/` (4848276); full regression steps exit 0 on code equal to the candidate before the review (factory mode). Verdict: PASS (0 blocker, 0 major, 4 minor, 6 notes). Reviewer condition: the review gate with exit 0 — done (`proven-check task byzantine-nodes --gate review`: PASS after CAND-T27-golist was re-run on code equal to the candidate, 9887ca5).

| ID | Severity | Location | Finding (short) | Disposition |
|---|---|---|---|---|
| BN-R1-01 | minor | `carried_test.go:453-463`, AC-09 | Sync-attempt clause vacuous at target 20; the target-100 variant does not assert a count > 0. | Repair round 1: assert > 0 in the target-100 group. The AC value (target 20) gives no attempt 2 s before the end; recorded as a known item of the AC text. |
| BN-R1-02 | minor | `scenario_test.go:536-540`, AC-08 (d) kind 2 | Timeout of the request to b not asserted (`Answered` is 0 by construction). | Repair round 1: assert the first request goes to b and the next request goes to another peer no earlier than the request time plus the sync request timeout. |
| BN-R1-03 | minor | `scenario.go:608-611`, AC-05 | S-F3 check reads only the actor's own counters. | Repair round 1: count the sim send/delivery records from b (Reply included) and require 0. |
| BN-R1-04 | minor | `scenario.go` (SyncStartedC, SyncRequest.At, three sync-commit records, `retired`/`addCounts`) | Unused fields and duplicate logic (policy §2). | Repair round 1: remove the unused items; keep one sync-commit representation. |
| BN-R1-05 | note | `actor.go:255-260` | `Send` to a non-peer passes before Silent. | Repair round 1: Silent first. |
| BN-R1-06 | note | `mutants.md` | No recorded logs; M1 caught by the integrity oracle, not by the differential alone. | Accepted: AC-06 (c) needs "(a) or (b) fails". Mutant run of repair round 1 keeps the commands and outputs. |
| BN-R1-07 | note | AC-01 (c) | `go run` maps a non-zero exit to 1; the binary exit 2 is checked in process. | Known item of the AC text: the exit 2 of `cmd/sim` is shown by `TestExitCodes` and the new test; no product change. |
| BN-R1-08 | note | AC-10 tx kind | No mutant shows that the nil prevote comes from the `Execute` error. | Repair round 1: one more mutant (M11: `Valid` ignores the `Execute` error) must fail AC-10. |
| BN-R1-09 | note | AC-15 | Host noise; candidate median below base. | Accepted: the limit holds by a wide margin. |
| BN-R1-10 | note | R-11 / A-02; `sim.go:854-855` | Preconditions reported as `scenario`; a misplaced comment. | Precondition reporting accepted (A-02: the detail names the missing result). Comment moved in repair round 1. |

### Round 2 — candidate dc82786
Reviewer: new `proven:reviewer` (Opus; agent af5743b018dceb0c3; model `pending (driver)`), 2026-12-13. Scope: the repair diff 99c19e8..dc82786 (`review-evidence/round2/diff-repair.patch`, 359 lines), the repaired files in full, the round 1 findings, the evidence on dc82786, the M11 equivalence (`node.go` `Valid`, `kv.go` `Execute`, `chain.go` `CheckBlock`). Review gate before the review: PASS. Full regression on dc82786 before the review (factory mode). Verdict: PASS (0 blocker, 0 major, 1 minor, 1 note). Reviewer condition: `git diff --stat dc82786 ca1b2b4 -- . ':!proven'` is empty — confirmed by the coordinator after the review (the REG items are on ca1b2b4, code equal to dc82786). Round 1 findings: BN-R1-01, -02, -03, -04, -05, -08, -10 resolved; no regression; C-02..C-05 hold.

| ID | Severity | Location | Finding (short) | Disposition |
|---|---|---|---|---|
| BN-R2-01 | minor | `scenario.go:278-280`, `:604-606`; `scenario_test.go:309`, `:599` | The sim-level counter `SentByB` has only "== 0" assertions; no positive control shows that it counts. | Recorded, not repaired (Q-122): the AC-05 check of the goal (actor counts 0) holds; the reviewer confirmed the wiring by reading (`planOf` sets the node of b); a test-only positive control is a candidate item for a later task that touches `scenario_test.go`. |
| BN-R2-02 | note | `scenario.go:226`, `:257-271` | After the removal of `retired`/`addCounts`, a later test that restarts b would lose the actor counts from before the restart. | Accepted: no configuration restarts b (S-F6 c ≠ b; `byz` is unexported). |

