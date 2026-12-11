# Design note: vote-conflicts (C1 revision 17, inv. 4)

Status: design by `proven:architect` (factory issue session, 2026-12-11), recorded by the coordinator. Independent design review: `review.md` §Design and contract review. The text of C1 r17 is in `proven/architecture/contracts.md` §C1.
Inputs: owner Q-089 (behavior change of frozen C1 inv. 4 approved: "the core keeps a conflicting vote of a validator and counts it only for the quorum of the value it is for, with a memory bound"); RISK-24; contracts.md r16 C1, C2, C10; threat model r9 T-04, T-05, T-09; code at `main` 55463b6 (`internal/consensus/consensus.go`, `rules.go`, tests).

## 1. Current mechanism (code at 55463b6)
- `acceptVote` keeps the first vote per (R, kind, validator) in `votes map[voteKey]SignedVote` (`consensus.go:344-358`). `count` and `countAny` read that one slot (`consensus.go:374-394`). `decideRule` builds the Commit from the same slot (`rules.go:172-177`). `KnownVotes` returns one vote per key (`consensus.go:257-269`).
- RISK-24 schedule (`lockprops_named_test.go:185`): core 1 keeps the Byzantine prevote id(v) and drops the relayed Byzantine prevote id(w). Line 28 for w with valid round 0 then has only 2 prevotes at core 1 in each later round. The height does not decide.

## 2. Rule (C1 r17 inv. 4)
- Storage key: (H, R, kind, validator, value). A vote equal in (H, R, kind, validator, value) to a stored vote is a duplicate: no action, no state change, also with other signature bytes; the first stored signed vote stays.
- First vote of a validator for (H, R, kind): stored.
- Conflicting vote (the validator has a stored vote of (H, R, kind) for another value): stored only if, before this input, f+1 or more validators other than the sender have a stored vote of (H, R, kind) for the same value. Else no action and no state change; the core does not keep it for later; the same vote is stored if it arrives again when the condition holds.
- Bound (derived, not a separate cap): per validator per (H, R, kind) not more than 1 + ⌊(n−1)/(f+1)⌋ stored votes (2 for n = 4; 3 for n = 3f+1, f ≥ 2).
- Counts, each counts a validator not more than once: value count (lines 28, 36, 44 with nil, 49) = different validators with a stored vote of (R, kind) for the value; any-value count (lines 34, 47) = different validators with one or more stored votes of (R, kind); round skip (line 55) = different validators with a stored proposal or vote of R.
- Commit (inv. 6): for each counted validator, its stored precommit of round R for hash(Block); one entry per validator, ascending index (C10 `VerifyCommit` unchanged).
- `KnownVotes()`: all stored votes of rounds 0..current round, also the stored conflicting votes, own votes included; order round, kind, validator index, then store order.

Proof of the bound: let F(x) be the validators whose first vote of (R, kind) is for x; the sets are disjoint. The first conflicting vote for x that is stored sees only first votes for x, so |F(x)| ≥ f+1. A sender s with a conflicting vote for x is not in F(x). So s has extra votes only for values x with |F(x) \ {s}| ≥ f+1, and there are not more than ⌊(n−1)/(f+1)⌋ such values. A value that only Byzantine validators support has not more than f supporters, so its conflicting votes are refused.

## 3. Alternatives (scenarios S1 RISK-24 decides; S2 conflicting-value flood, T-09; S3 f ≥ 2 with f Byzantine conflicting votes in one quorum; S4 determinism and valid Commit; S5 code size)
| Alternative | S1 | S2 | S3 | S4 | S5 |
|---|---|---|---|---|---|
| No change (first vote only) | fails (RISK-24) | holds | fails | holds | none |
| First vote + K extra values, refuse when full | fails: the attacker fills the K slots with garbage before id(w); id(w) refused for ever | holds | fails | holds | small |
| Same, evict the oldest extra vote | unclear (relayed garbage evicts id(w)) | holds | unclear | holds | medium |
| Keep all distinct values | holds | fails (no bound) | holds | holds | small |
| Keep a conflicting vote only if it completes a quorum (2f others) | holds for n = 4 | bound 2 | fails: two Byzantine votes in one quorum wait for each other | holds | small |
| Keep only values of a stored proposal | holds | bounded | holds | needs a re-check at a late proposal | large |
| **f+1 other supporters (selected)** | holds | bound above | holds: each quorum has ≥ f+1 honest first votes | holds | small |

## 4. Safety
- Quorum lemma: two sets of 2f+1 of n = 3f+1 validators share ≥ f+1 validators, one or more honest. If any core holds 2f+1 stored votes of (H, R, kind) for x and any core holds 2f+1 for y ≠ x, an honest validator signed both, which no honest validator does (LP-6; C2 sign guard). The lemma uses only the set of signed votes; each core counts a subset, one per (validator, value). Algorithm 1 counts messages "from 2f+1 distinct processes" in the same way.
- Agreement and the lock lemma (lock-properties A-03): the induction over rounds uses only the quorum lemma, so it holds unchanged.
- No honest equivocation: the rules fire once per round through the step and the flags (`rules.go`); the change is only in the stored inputs.
- One conflicting Byzantine vote can be in the count for x and in the count for nil; both cannot reach 2f+1 in one (R, kind), by the quorum lemma.

## 5. Liveness of the RISK-24 schedule (LP-C-22)
Byzantine validator 0 = proposer(1, 0); honest cores 1, 2, 3; proposer(1, 1) = 1, proposer(1, 2) = 2.
- Round 0: core 1 has proposal v, prevotes v, keeps the Byzantine prevote v. Cores 2 and 3 have w, keep the Byzantine prevote w, have 3 prevotes w, lock (w, 0), precommit w. Core 1 gets the prevotes w of 2 and 3; at the retransmission before its timeout, core 2 relays the Byzantine prevote w: at core 1, count(0, prevote, w) = 2 ≥ f+1, so it is stored (count 3). Core 1 cannot lock w (its round-0 proposal is v). Cores 2 and 3 refuse the relayed Byzantine prevote v (support 1). Core 1 precommits nil at timeoutPrevote; no decision.
- Round 1: core 1 proposes a new block with valid round −1; cores 2 and 3 are locked on w and prevote nil (line 23). No quorum.
- Round 2: core 2 proposes w with valid round 0. At core 1, line 28 holds (3 prevotes w of round 0, lockedRound −1). All three prevote and precommit w. All three honest cores decide w in round 2.
- General transfer (premises: honest validators sign not more than one vote per (H, R, kind) — false for a restarted sim node before wal-signguard, RISK-29; the core that holds a quorum of round r is in a round ≥ r, so `KnownVotes` includes round r): each quorum for x at an honest core has ≥ f+1 honest first votes; they reach each honest core; each Byzantine vote of that quorum is stored at the holder and goes out in `KnownVotes` at each retransmission; when it arrives after the honest support, it passes the f+1 condition. ADR-0007 L1 holds again.

## 6. Effects on other contracts and artifacts
- C2: no change. The h+1 buffer keeps the first message per (validator, R, kind); a conflicting h+1 vote dropped there has the effect of a lost message, and the retransmission of `KnownVotes` at h+1 delivers it again. C2 "broadcast `core.KnownVotes()`" includes the stored conflicting votes. The real node gets the recovery only with the retransmission task (next in M4).
- C10: no change (the Commit takes the precommit for the block value, one per validator).
- Threat model: T-04, T-05, T-09 mitigation text (threat model r10).
- F-19 spec map (M7): record the deviation — Algorithm 1 counts all messages; the core refuses a conflicting vote without f+1 other supporters (bounded memory); liveness is not affected (section 5).
- Evidence (F-05): no dependency. The detector runs at ingress before the core (C2 ingress steps 4, 5).
- Superseded texts of done tasks (historical, not changed): consensus-core goal r4 R-06 "(inv. 4)", AC-12 (b), §Security T-05 line; lock-properties goal r7 "Accepted input" (first vote), the AC-04 (a) parenthetical, the RISK-24 exclusion of R-05 and A-02.

## 7. Regression impact
Tests that change because the approved behavior changes:
1. `property_test.go:161-180` `TestInv4_AC12b_FirstVoteCountsOnly` — old: the second vote of validator 0 gives no action, the snapshot does not change, `KnownVotes` has 3 votes. New: the conflicting vote for x (support 2) is stored: prevote → precommit id(x) and lock (x, 0); precommit → Decide in round 0 with voters {0, 1, 2}. The nil vote of validator 0 still gives no action (support 0). `KnownVotes` has 4 votes. Plus a case with one other supporter: refused, no state change.
2. `property_test.go:131-137`: strict order of `KnownVotes` → (round, kind, validator) non-decreasing; equal keys have different values.
3. `lockprops_oracle_test.go` (oracle model, about lines 89-160): votes become a set of values per key with the f+1 store condition; `holds` counts validators that have the value; `onAccept` runs for each stored vote. Without it, LP-3, LP-4, LP-5 give false failures.
4. `lockprops_named_test.go:179-202`: comment, and the decision assertions of section 5.
5. `accEquivocated` (`lockprops_net_test.go:136-147`) and the non-vacuity check `decAfterAccEqui` (`lockprops_sched_test.go:224`): after r17 one core that stores both Byzantine values sets the flag; before, two cores had to keep different first votes. Keep the meaning: the setup and non-vacuity checks compare the first stored votes of different cores (design review VC-D-02). A change that makes these checks easier to pass is not permitted (C-02).
Unchanged: `consensus_test.go` `TestInv4_DuplicateVoteCountsOnce` (the nil vote has no support), AC-12 (c), (e), `round_test.go`, the twin checks, all rule tests, the `FuzzCoreSequence` corpus.

Sim digests:
- `cmd/sim` seed 42 and `-mode full`: `cmd/sim` uses zero `Faults` (`cmd/sim/main.go:47,71`) and the runner adds no crash and no Byzantine node; the core rules fire once per step and round (`rules.go`), so an honest core sends one vote per (H, R, kind); own votes come back identical (`node.go:482`). (Design review VC-D-03: the height refusal at `node.go:431-437` is not the reason.) No input reaches the conflicting-vote rule, so the digests stay bit-identical to the base.
- Sim tests with crash and restart (`internal/sim/safety_test.go`, `faults_test.go`, `kvapp_test.go`, `runner/runner_test.go`): a restarted node runs `New(nil)` at B+1 (`node.go:175`) without WAL restore or sign guard (wal-signguard is later), so it can sign a second, different vote of an (H, R, kind) that it signed before the crash. Other cores can now store it. Results and digests of these tests can change; Agreement holds (one equivocator ≤ f). No test pins a digest literal.

## 8. Risks found by the design
- DR-1 → RISK-29: before wal-signguard, a sim node that restarts is an honest equivocator; with a Byzantine node in the same run, more than f validators equivocate. Plan order already avoids it (byzantine-nodes depends on block-sync, which depends on wal-signguard).
- DR-2 → RISK-29 note: f ≥ 2 schedules are checked only by n = 7 unit tests.
