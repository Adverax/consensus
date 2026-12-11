# Lock properties: explanation note

Task `lock-properties`, contract revision 7. This note is for the owner review (Q-065). It is not the specification map (F-19).
All tests are in `internal/consensus` (files `lockprops_*_test.go`), except AC-05 in `internal/sim` (`lockprops_sim_test.go`). Each test that this note names exists and passes. The core code did not change (no A-07 repair).

## 1. Properties and Algorithm 1 lines

One oracle checks LP-1..LP-7 after each `Handle` call. It counts the votes from the inputs, not from the core state. Four groups of tests use it: `TestLP_AC01_LocalLockProperties` (`testing/quick`), `FuzzCoreSequence`, `TestLP_AC03_RandomSchedules` and the named schedules of AC-04 (`TestLP_AC04a..f`, and the safety schedule `TestLP_AC03c_ConflictingByzantinePrevoteSafety`).

| Property | Algorithm 1 lines | Meaning | Test that checks it (mutant that it finds) |
|---|---|---|---|
| LP-1 | 38–39, 42–43 | lockedRound and validRound never decrease in a height | `TestLP_AC01_LocalLockProperties` |
| LP-2 | 10–11, 38–39, 42–43 | Round −1 and nil value go together. validRound ≥ lockedRound | `TestLP_AC01_LocalLockProperties` |
| LP-3 | 36–41 | A lock change comes with a precommit id(v) of round r. The core holds the proposal and 2f+1 prevotes | `TestLP_AC04d_LockMoves` |
| LP-4 | 22–24, 28–30 | A prevote id(w) needs a valid proposal and the lock rule (lines 23, 29). With valid round vr, it needs 2f+1 prevotes in vr (line 28) | `TestLP_AC04c_LockReleased`, `TestLP_AC03_RandomSchedules` (M1, M2, M3) |
| LP-5 | 36–41 | A precommit id(v) needs 2f+1 prevotes id(v) and lockedRound ≥ r | `TestLP_AC04a_SplitProposal` (M4) |
| LP-6 | 15–19 | One prevote, one precommit, one proposal for each round. A proposal carries the valid value | `TestLP_AC04e_ValidValueCarried` (M5) |
| LP-7 | 10–11, 54 | `StartHeight` clears the lock and the valid value | `TestLP_AC03_RandomSchedules` (M6) |

## 2. Named schedules (AC-04)

Each schedule runs 3 honest `Machine`s and one Byzantine index (4 honest in (f)). The test sets each delivery, hold and timeout. The Byzantine validator sends only its own messages. Each honest message is one that its `Machine` sent.

| Schedule | Algorithm 1 lines | Test |
|---|---|---|
| (a) S-F1 split proposal | 22–27, 36–43, 55–56 | `TestLP_AC04a_SplitProposal` |
| (b) Fork attempt against a lock | 23, 36–41, 49–54 | `TestLP_AC04b_ForkAgainstLock` |
| (c) Lock released by a valid round | 28–30 | `TestLP_AC04c_LockReleased` |
| (d) Lock moves to a higher round | 36–43 | `TestLP_AC04d_LockMoves` |
| (e) Valid value carried | 15–16, 28–30, 42–43 | `TestLP_AC04e_ValidValueCarried` |
| (f) Hidden lock across a 2–2 partition (S-F5) | 22–30, 55–56 | `TestLP_AC04f_HiddenLock` |

In (a), (e) and (f), "all messages arrive" means: the loop delivers each held message before it fires a timeout. Before each timeout, each honest core sends its own proposals and `KnownVotes()` (F-22 of C2). The decision must come in a round ≤ R_h + 2n (A-04).

In (a), the core that gets block v (core 1) is proposer(1, 1). This is the worst case of the contract review. The test asserts that all three honest cores decide in round 2.

`TestLP_AC03c_ConflictingByzantinePrevoteSafety` is the schedule of finding LP-C-22. The Byzantine validator sends prevote id(v) to core 1 and prevote id(w) to cores 2 and 3. Core 1 keeps the first vote and drops the relayed prevote id(w) (C1 inv. 4). All messages arrive with the C2 retransmission. The schedule oracles hold. The test does not require progress (RISK-24). In the run, no honest core decides in 400 timeouts (highest round 53).

## 3. Oracles of the random schedules (AC-03)

`TestLP_AC03_RandomSchedules` runs 1000 seeds. `TestLP_AC03b_SameSeedSameSteps` shows that one seed gives the same steps. The oracles run after each step and at the end:
- Agreement: no two honest cores decide different blocks (lines 49–54).
- No honest equivocation: no honest core sends two different votes or proposals of one (height, round).
- Lock lemma (A-03): after a decision of v in round r, no honest core sends a precommit id(w), w ≠ v, in a round ≥ r (lines 23, 29, 36–41).
- LP-1..LP-7 on each honest core.

The adversary can also give an honest core an unscheduled timeout: a timeout of the current height and round, of any kind (step), that the core did not schedule. This is a legal input (Algorithm 1 line 65 has no step guard; A-02). The core fires it early or ignores it. The oracles check safety in these cases.

A failure prints the seed, the step and a repeat command, for example `go test ./internal/consensus -run 'TestLP_AC03_RandomSchedules$' -lp.sched=168`. AC-01 prints `go test ./internal/consensus -run 'TestLP_AC01_LocalLockProperties$' -lp.seed=N`. AC-05 runs one subtest for each seed and prints `go test ./internal/sim -run 'TestLP_AC05_SimPartitionsKeepAgreement$' -lp.simseed=N -v` with each Agreement failure and each node error. With `-lp.simseed=N` the test runs only seed N and skips the set-level assertions (non-vacuity count, reach of GST and of the partition starts), which need many seeds; it logs a line to say so. Each printed command was run as printed and repeats the given seed.

## 4. Counts from real runs

| Test | Counts |
|---|---|
| AC-01 (1000 sequences) | lock set 454; lock moved 13; nil prevote because of the lock 186; line-29 prevote over a lock 4 |
| AC-03 (1000 schedules, Byzantine index 250 times each) | lock set 4679; lock moved 17; nil prevote because of the lock 929; line-29 prevote over a lock 24; decisions 3876, of them in a round ≥ 1 2369; after the Byzantine validator sent an equivocation 2231; after two honest cores accepted different Byzantine messages of one (h, r, kind) 1564; unscheduled timeouts given 32264, the core acted after 16135 |
| AC-05 (60 seeds, `TestLP_AC05_SimPartitionsKeepAgreement`) | 1329 commits; 44 runs end with `liveness`; the last virtual time of a run reaches partition 1 in 60 runs, partition 2 in 59 runs, partition 3 in 52 runs, GST in 23 runs; 93 votes with a lock at a round that no node commits (28 different locks, 18 seeds); lock changes to a different block in one height 0 (diagnostic) |

The count "after two honest cores accepted different Byzantine messages" is stricter than "after the Byzantine validator sent an equivocation". It counts only messages that the oracle model keeps in at least two honest cores (T-05). The test fails if it is 0. The values of the counts changed from the first candidate because the adversary has the new early-timeout choice.

AC-05 parameters (A-04): n = 4, no crash, no Byzantine node, delay [1 ms, 1.5 s] before GST, loss 0.005 before GST and none after, GST 8 s, Δ = 20 ms, target height 6, time limit 40 s. Three short partitions, each ends before the next starts: 1–3 {0}|{1,2,3} in [1 s, 1.5 s), 2–2 {0,1}|{2,3} in [3 s, 3.5 s), 1–3 {3}|{0,1,2} in [5 s, 5.5 s). The group of 3 keeps a quorum, so the run goes on. The first candidate had four long windows. All its runs stopped in the first window, and it checked Agreement over 4 commits only (review LP-R1-01). The test now fails if no run reaches GST or if no run reaches one partition start. The sim has no retransmission, so a node that misses messages can stay behind and 44 runs end with `liveness`. This is allowed. `TestLP_AC05_RepeatedSeedAndHookDigest` shows the same digest for one seed and for a run without the test hook. The corpus of `FuzzCoreSequence` has 5 entries (`TestLP_AC02_CorpusFiresLockRules`).

## 5. Mutants (AC-06)

Evidence: `proven/tasks/lock-properties/evidence/mutants/README.md`. The mutants were run again on the repaired candidate (commit 7b7689b), and the logs name this commit. Each mutant makes one or more tests fail. The candidate passes all 14 tests.

| Mutant | Line | Tests that fail | First failing test |
|---|---|---|---|
| M1 line 23 ignores the lock | 23 | 11 | `TestLP_AC04a_SplitProposal` (LP-4) |
| M2 line 29 always true | 29 | 2 | `TestLP_AC03_RandomSchedules`, seed 210 (LP-4); only the random tests find it |
| M3 line 28 ignores the prevotes in vr | 28 | 6 | `TestLP_AC03c_ConflictingByzantinePrevoteSafety` (LP-4) |
| M4 lines 38–39 set no lock | 38–39 | 13 | `TestLP_AC04a_SplitProposal` (LP-5) |
| M5 line 15 ignores validValue | 15 | 9 | `TestLP_AC04a_SplitProposal` (LP-6) |
| M6 height reset keeps the lock | 10–11, 54 | 5 | `TestLP_AC03_RandomSchedules`, seed 2 (LP-7) |

## 6. Assumptions

- A-01: the schedules run at the core level. No Byzantine node on the Network port.
- A-02: n = 4, f = 1. The adversary delivers, holds and drops messages, and fires timeouts. Progress checks need a silent Byzantine validator, no honest decision before the heal, and no two honest cores with different Byzantine votes for one (h, r, kind) (RISK-24).
- A-03: the lock lemma is an oracle, not only Agreement.
- A-04: test counts and the round limit R_h + 2n. They are not the NFR-02 bound.
- A-05: the six mutants M1–M6. No third-party mutation tool (PC-13).
- A-06: this note is English, ASD-STE100 style.
- A-07: a core defect is repaired only with a regression test. No defect was found.
- Change in r7: in (e), the Byzantine validator sends only a prevote id(v) in round r, then it is silent. A silent Byzantine validator would make the core lock at step prevote (line 36), so the valid value without a lock could not occur.

## 7. Limits

- Non-goals: Byzantine nodes (byzantine-nodes), the invariant checker and the liveness bound (invariants), retransmission, WAL restore, Evidence and block sync, a TLA+ model. No run has a crash.
- RISK-24: two honest cores that keep different Byzantine votes of one (h, r, kind) can stop for all time (C1 inv. 4). The random schedules check only safety for such cases. The change is reserved (OQ-44).
- A core that misses a decision needs block sync (F-20). The named schedules do not test this.
- The named schedules (a)–(f) do not find M2 and M6. Only the random tests find them. M3 is found by the LP-C-22 schedule and by the random tests.
- In `make fuzz FUZZTIME=30s` the `FuzzCoreSequence` counter grows only part of the 30 s, because the Go engine minimizes new inputs (default minimize cap 60 s). The Makefile is outside this task (RISK-25).
- The sim runs of AC-05 find only M4. Their value is Agreement with locks in rounds that do not commit.
