# Reviews: kv-app

## Contract review (issue rule, input contract 5.4 item 5)

### Round 1 — goal r2, contracts.md r16 (working tree on `main` bb2edf3)
Reviewer: new `proven:reviewer` (Opus), factory issue session, 2026-12-11. Verdict: FAIL (0 blocker, 3 major, 8 minor, 2 notes).

| ID | Severity | Finding (short) | Remedy in r3 |
|---|---|---|---|
| KV-CR-01 | major | A-03 / R-07 / AC-11 (d): a StateHash compare at replay adds a start refusal to the frozen C2 restart steps (mandate reserved item). | A-03 rewritten: only the fail-stop reading of an `Apply` error at replay (gap of C2 step 2, same behavior as commit step 3); no compare; AC-11 (d) removed. |
| KV-CR-02 | major | Delegated choices let the implementer pick the Go types of `Get`, but C2 r16 fixes them. | Phrase removed; delegated choices say the `App` signatures are fixed by C2 r16. |
| KV-CR-03 | major | AC-09 cannot pass: the proposer node keeps its own empty proposal (first proposal per round) and does not commit the test block. | AC-09: three node instances (validators 1–3); the test holds validator 0 and sends its proposals at H = 1 and H = 5 (proposer(H, 0) = (H−1) mod 4); heights 1..8. |
| KV-CR-04 | minor | C2 r16 item 2, second sentence ("Apply returns an error if Execute does"), goes past Q-094 and contradicts item 5. | Sentence removed from C2 r16; the rule is an application rule of the key-value application (A-07, RAT-57); R-06 changed. |
| KV-CR-05 | minor | C2 r16 item 3 does not say what `GetValue` does when `Execute` gives an error (mempool later). | Carried check kv-app → mempool in `proven/plan.md` (RAT-58). The empty list never fails under A-01. |
| KV-CR-06 | minor | C-04 and AC-10: "digests differ only through the StateHash" cannot be shown by a digest compare; `cmd/sim` does not print StateHash. | C-04 and AC-10 (c): a base build with the stub giving the empty-state hash must give equal digests; AC-10 (b): Go sim test reads the StateHash values. |
| KV-CR-07 | minor | AC-12 cannot detect a missing replay (all blocks empty). | AC-12 marked as a regression check; AC-11 (b) covers R-07 (kills M5). |
| KV-CR-08 | minor | A-01 reason wrong: keys `.` and `..` are cleaned by `net/http`, so `GET /kv/{key}` cannot read them. | A-01: dot-only keys invalid; AC-01 has `.` and `..`. |
| KV-CR-09 | minor | The T-11 sim check ("sim with an invalid-proposal variant") has no owner task. | Carried check kv-app → byzantine-nodes in `proven/plan.md` (RAT-58). |
| KV-CR-10 | minor | The "independent key-value instance" is the code under test. | Expected hashes from the AC-05 reference computation (AC preamble, AC-06..AC-09, AC-11). |
| KV-CR-11 | minor | Records not consistent: RAT-50..RAT-56 not written; F-07 register row says parked. | `proven/ratification.md` RAT-50..RAT-58; register rows updated. |
| KV-CR-12 | note | AC-01 has no case with a very large length prefix. | AC-01: key length prefix 0xFFFF and value length prefix 0xFFFFFFFF with a short body. |
| KV-CR-13 | note | AC-07 replay part runs at height 4 with a node that is proposer at height 1. | AC-07 (b): the node under test is validator 3 = proposer(4, 0). |

Reviewer limit in round 1: read-only tools, no Git; round 2 gets the `contracts.md` diff from HEAD.

### Round 2 — goal r3, contracts.md r16 (working tree on `main` bb2edf3)
Reviewer: new `proven:reviewer` (Opus), factory issue session, 2026-12-11. Verdict: PASS (0 blocker, 0 major; 5 minor, 1 round-1 minor reopened, 6 notes). Round-1 remedies: KV-CR-01..KV-CR-05, KV-CR-07..KV-CR-10, KV-CR-12, KV-CR-13 fixed; KV-CR-06 partly fixed (→ KV-CR-14); KV-CR-11 reopened (three records still said "parked"). AC-09 checked: it can pass (Proposer = ((h−1) mod n + r mod n) mod n; three nodes give 2f+1; the H = 5 LastCommit comes from a node store). The reviewer could not run Git; the coordinator gave the `contracts.md` diff in the brief.

| ID | Severity | Finding (short) | Remedy in r4 |
|---|---|---|---|
| KV-CR-11 | minor (reopened) | `requirements.md` F-07 row, `plan.md` header and `project.md` task-sequence row still said parked. | All three updated. |
| KV-CR-14 | minor | AC-10 (c) / C-04: `make sim-full` prints no digests, so the base-build compare is not defined; the "20 fault seeds" not defined. | AC-10: digest per seed from `cmd/sim -seed n` or a Go test on the sim runner; the evidence keeps both lists; seeds 1..20 of the `-mode full` set. |
| KV-CR-15 | minor | AC-09 harness not fixed (timers, delivery of the test proposals, LastCommit of H = 5). | AC-09 harness rules added. |
| KV-CR-16 | minor | A-03 / RAT-53 cite C2 for a fail-stop rule that only the code has. | Reason rewritten: C2 gives no `Apply` error rule; fail-stop is the code behavior and agrees with the C2 rules of the other ports. |
| KV-CR-17 | minor | R-07 reads as if the start must compare the StateHash. | R-07: "for stored blocks that passed `Valid`; no compare at replay (A-03)". |
| KV-CR-18 | minor | AC-14: no check method for `/status` `state_hash`. | AC-14: recorded `/status` answers of the four demo nodes, or an e2e assertion. |
| KV-CR-19 | note | NFR-09 is platforms, not regression. | Label corrected; regression step table cited. |
| KV-CR-20 | note | No mutants for R-04, A-07, A-03; RAT-57 affected items incomplete. | Mutants M9–M11 added (A-06, RAT-56); RAT-57 lists R-07 and AC-11 (c). |
| KV-CR-21 | note | A-05 time budget does not include the sim tests. | A-05: sim tests ≤ 120 s under `-race`. |
| KV-CR-22 | note | AC-14 and AC-17 name no profile clause. | Clauses added. |
| KV-CR-23 | note | C2 r16 item 3 circular wording; item 5 "Not changed: `Apply`, `StateHash`" next to item 2. | Item 3: "the block with its transaction list (`Execute` does not read the StateHash field)"; item 5: "the earlier rules of `Apply` and `StateHash`". |
| KV-CR-24 | note | No carried check gives the largest A-01 block to tcp-transport (MaxFrameSize). | Carried check kv-app → tcp-transport (`plan.md`, RAT-58). |

r4 contains only these remedies; no new requirement, AC or assumption beyond them. Contract status: `ready` (input contract 5.4 item 6).

## Code review round 1 (final review of candidate cd066c76cd, code ad77bca)
Reviewer: new `proven:reviewer` (Opus; model confirmation pending (driver)), read-only, 2026-12-11. Inputs: goal r4, contracts.md r16, ADR-0002/0003/0004/0006, threat model r9 T-11/T-21, `review-evidence.md`, `review-diff.patch` (base f6cdeec → ad77bca), evidence logs. The long checks (full regression REG.*, all 9 steps pass on 7e08bb4, same code) ran in the foreground before the review (factory mode).
Verdict: CHANGES_REQUIRED (0 blocker, 1 major). Minimality: minimal; no dead code, no new dependency, no later-task behavior; C-01 and C-02 hold.

| ID | Severity | Finding | Disposition (coordinator) |
|---|---|---|---|
| KV-R1-01 | major | R-05 / T-11 / AC-08 (c), (d): the invalid blocks carry a non-zero StateHash, and `KV.Execute` gives a zero hash with its error; a `Valid` that ignores the `Execute` error still prevotes nil, so no test fails when the T-11 application-rule check is removed. | Accepted. Remedy: AC-08 cases with a zero StateHash and with the "skip the invalid transaction" hash; record a mutant "Valid ignores the Execute error" that the tests catch. |
| KV-R1-02 | minor | AC-10 (c) / C-04: the base-build patch and the generator command of the base digest list are not in the evidence. | Accepted. Remedy: make the base list again with a recorded patch, base commit and command. |
| KV-R1-03 | minor | AC-12: one fixed hand-made crash/restart schedule for all 20 seeds. | Accepted. Remedy: crash and restart times vary per seed, after ≥ 3 committed heights. |
| KV-R1-04 | note | AC-10 (b): `StateHash()` of the app checked only at the end, not after each height. | Accepted as cheap remedy: check after each decide if the sim has a decide hook; else keep (equivalent while blocks are empty). |
| KV-R1-05 | note | AC-05 (c): the two orders can be equal. | Accepted: ≥ 2 keys and a reversed second order. |
| KV-R1-06 | note | Mutant M3 replaces the invalid transaction, not a literal skip. | Accepted: run the literal-skip M3 again and record it. |
| KV-R1-07 | note | `GetValue` proposes a zero StateHash on an `Execute` error. | No change: unreachable with empty lists; carried check to mempool (`plan.md`, RAT-58). |
| KV-R1-08 | note | `Valid` clones and hashes the full state before `CheckBlock`; `publish` hashes per loop. | No change in this task: NG-07 accepts O(state) for the small v1 state; recheck when blocks carry transactions (mempool). |
| KV-R1-09 | note | REG.test-race shows `(cached)` for 6 unrelated packages. | No change: C.race ran with `-count=1`. |

## Code review round 2 (candidate d5f34fb9d6, code fca660a)
Reviewer: new `proven:reviewer` (Opus; model confirmation pending (driver)), read-only, 2026-12-11. Inputs: goal r4, contracts.md r16, round 1 table, `review-diff.patch`, `review-diff-r2.patch` (ad77bca → fca660a, tests only), evidence logs. Full regression REG.* (9 steps) passed on fca660a before the review (factory mode).
Verdict: PASS (0 blocker, 0 major). Minimality: minimal; one duplicate test case (KV-R2-02).
Round 1 status: KV-R1-01 closed (c′, d′ fail with M12; c″ fail with literal-skip M3); KV-R1-03 closed (crash after k = 3..5 heights, per-seed offsets; seed 12 keeps the old schedule); KV-R1-05, KV-R1-06 closed; KV-R1-04 see KV-R2-03; KV-R1-02 see KV-R2-01; KV-R1-07..09 no change.

| ID | Severity | Finding | Disposition (coordinator) |
|---|---|---|---|
| KV-R2-01 | minor | C-04 provenance: the worktree commits, the candidate worktree content, the generator commands and the reason for the changed list SHA-256 are not recorded. | Closed by coordinator inspection (read-only Git, 2026-12-11): `bin/c04-base` HEAD f6cdeec3cc, status: `M internal/app/stub.go`, `A internal/sim/zz_c04gen_test.go` (= `C.c04-base-patch`); `bin/c04-cand` HEAD fca660ab08, status: only `?? internal/sim/zz_c04gen_test.go`, no tracked diff. Commands in `runs.jsonl`: `go test -count=1 -run '^TestC04Gen$' ./internal/sim -args -c04out=…/bin/kvapp-c04/base2.txt` (and `cand2.txt`). The round 1 lists (SHA-256 9373ff08…) came from a generator that is not recorded; they are superseded, and only the round 2 lists (b438801f…, both) are evidence. |
| KV-R2-02 | note | AC-08 case "d′ reference StateHash after all" repeats case d. | No change: harmless; a removal would change the candidate after the full regression run. |
| KV-R2-03 | note | AC-10 (b) "the `StateHash()` of each node after each height" is checked only at the end of the run. | Closed with reasoning: the A-01 operation set has only `set` (no delete), so the key set of a state only grows; an empty final state therefore means an empty state after each height, i.e. the A-02 empty-state hash after each height; the per-height block StateHash check covers the blocks. This holds while blocks are empty (this task). No carried check: mempool AC will check states with transactions directly. |
