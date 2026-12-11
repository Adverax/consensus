# Lock properties: explanation note

Task `lock-properties`, contract revision 7. This note is for the owner review (Q-065). It is not the specification map (F-19).
All tests are in `internal/consensus` (files `lockprops_*_test.go`), except AC-05 in `internal/sim` (`lockprops_sim_test.go`). Each test that this note names exists and passes. The core code did not change (no A-07 repair).

## 1. Properties and Algorithm 1 lines

One oracle checks LP-1..LP-7 after each `Handle` call. It counts the votes from the inputs, not from the core state. Three tests use it: `TestLP_AC01_LocalLockProperties` (`testing/quick`), `FuzzCoreSequence` and `TestLP_AC03_RandomSchedules`.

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

## 3. Oracles of the random schedules (AC-03)

`TestLP_AC03_RandomSchedules` runs 1000 seeds. `TestLP_AC03b_SameSeedSameSteps` shows that one seed gives the same steps. The oracles run after each step and at the end:
- Agreement: no two honest cores decide different blocks (lines 49–54).
- No honest equivocation: no honest core sends two different votes or proposals of one (height, round).
- Lock lemma (A-03): after a decision of v in round r, no honest core sends a precommit id(w), w ≠ v, in a round ≥ r (lines 23, 29, 36–41).
- LP-1..LP-7 on each honest core.

A failure prints the seed, the step and a repeat command.

## 4. Counts from real runs

| Test | Counts |
|---|---|
| AC-01 (1000 sequences) | lock set 454; lock moved 13; nil prevote because of the lock 186; line-29 prevote over a lock 4 |
| AC-03 (1000 schedules, Byzantine index 250 times each) | lock set 5021; lock moved 17; nil prevote because of the lock 551; line-29 prevote over a lock 19; decisions 4343, of them in a round ≥ 1 2269, after a Byzantine equivocation 2310 |
| AC-05 (60 seeds, `TestLP_AC05_SimPartitionsKeepAgreement`) | 59 votes with a lock at a round that no node commits (58 different locks, 30 seeds); lock changes to a different block in one height 0 (diagnostic); 4 commits; 60 runs end with `liveness` |

AC-05 parameters: n = 4, no crash, delay [1 ms, 1.5 s] before GST, loss 0.03 before GST, GST 12 s, Δ = 20 ms, four partitions (2–2, 1–3, 2–2, 1–3, each ends before the next starts), target height 3, time limit 40 s. The sim has no retransmission, so a cut partition stops most runs. Thus few heights commit, and the Agreement check covers few heights. `TestLP_AC05_RepeatedSeedAndHookDigest` shows the same digest for one seed and for a run without the test hook. The corpus of `FuzzCoreSequence` has 5 entries (`TestLP_AC02_CorpusFiresLockRules`).

## 5. Mutants (AC-06)

Evidence: `proven/tasks/lock-properties/evidence/mutants/README.md`. Each mutant makes one or more tests fail. The candidate passes.

| Mutant | Line | First failing test |
|---|---|---|
| M1 line 23 ignores the lock | 23 | `TestLP_AC04a_SplitProposal` (LP-4) |
| M2 line 29 always true | 29 | `TestLP_AC03_RandomSchedules` (LP-4); only random tests find it |
| M3 line 28 ignores the prevotes in vr | 28 | `TestLP_AC03_RandomSchedules` (LP-4) |
| M4 lines 38–39 set no lock | 38–39 | `TestLP_AC04a_SplitProposal` (LP-5) |
| M5 line 15 ignores validValue | 15 | `TestLP_AC04a_SplitProposal` (LP-6) |
| M6 height reset keeps the lock | 10–11, 54 | `TestLP_AC03_RandomSchedules` (LP-7) |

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
- The named schedules (c) and (d) do not find M2, M3 and M6. Only the random tests find them.
- The sim runs of AC-05 find only M4. Their value is Agreement with locks in rounds that do not commit.
