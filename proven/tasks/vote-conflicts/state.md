# Task state: vote-conflicts

Status: ready
Previous status: planned (plan; new task after checkpoint M2, owner Q-089)
Last updated: 2026-12-11 (factory issue session, `/proven:elicit vote-conflicts --factory`)
Plugin version: 3.15.0
Mode: factory, mandate profile r10 (mandate Q-068, Q-069, Q-073; budget Q-081; fuzz times Q-083; checkpoints Q-088; task and C1 behavior change Q-089)
Contract: `goal.md` revision 3, ready; approval: mandate r10, issue rule, contract review round 2 (PASS on r2; r3 = round 2 minor remedies only), design review round 1 PASS; `review.md`. The owner approved the mandate and the C1 inv. 4 behavior change (Q-089), not this contract.
Project profile revision / architecture baseline: r10 / accepted (Q-050..Q-053)
Normative input identities: contracts.md r17 (C1 inv. 4, inv. 6 sentence, `KnownVotes` comment; RAT-70; C2, C3, C4, C10 unchanged); threat model r10 (T-04, T-05, T-09; RAT-71); `design-note.md` (architect design, design review PASS); `proven/plan.md` §Carried checks (lock-properties → vote-conflicts in; RAT-80 out); consensus-core goal r4 and lock-properties goal r7 (texts superseded by C1 r17, history only)
Base commit for delivery: 55463b6 (`main` at the issue session; code outside `proven/` = mempool merge 7014f67)
Candidate: none
Linked risks: RISK-24 (response agreed by the owner, Q-089; applied by this task), RISK-29 (new; monitor; C-05), RISK-12 (reviewed), RISK-23 (test time, A-07)
Open questions: none. Parked by: none.

## Model confirmation
| Role | Expected | Actual/confirmed | Verification source |
|---|---|---|---|
| Coordinator (issue session) | Opus | claude-opus-5-5 | session model ID; the driver confirms after the session (delivery policy section 13) |
| Architect (design) | Opus | `proven:architect` (Opus by its definition) | driver session record |
| Design and contract reviewer (round 1), contract reviewer (round 2) | Opus | `proven:reviewer` (Opus by its definition), 2 new agents | driver session record |

## History
- 2026-12-11 — issue session: architect design (`design-note.md`); C1 r17 and threat model r10 written; goal r1; review round 1 (design PASS, contract FAIL: VC-C-01, VC-C-02 major); goal r2; review round 2 (contract PASS, minors); goal r3 `ready` under the mandate. Registers: RAT-70..RAT-80, Q-101, Q-102, RISK-29, requirements rows; plan row `ready` and carried checks RAT-80.

## Next
`/proven:deliver vote-conflicts --factory` (the driver starts it). Delivery base 55463b6 or the `main` commit of the contract records (code outside `proven/` unchanged).
