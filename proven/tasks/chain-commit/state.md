# Task state: chain-commit

Status: ready
Previous status: planned (plan, factory readiness)
Last updated: 2026-12-11 (issue session, `/proven:elicit chain-commit --factory`)
Plugin version: 3.15.0
Mode: factory, mandate profile r10 (mandate Q-068, Q-069, Q-073; budget Q-081; fuzz times Q-083; recovery rule Q-082; checkpoints Q-088)
Contract: `goal.md` revision 4, approval/source mandate r10, issue rule, contract review round 3 PASS (`review.md`; r4 = r3 plus the round 3 minor remedies only) (sha256 60d145607214a019b10b48954ef4c5241a98c743822a35abd9bba7936b67628a)
Project profile revision / architecture baseline: r10 / accepted (Q-050..Q-053)
Normative input identities: contracts.md r15 (C1, C2, C3, C10 frozen); threat model r9 (T-11, T-12); skeleton.md §Proposed task sequence rows 6, 7, 13, §Test strategy; design review 1 DRV-01; ADR-0002 r4, ADR-0003 r2, ADR-0004 r4; consensus-core goal r4 and message-validation goal r4 (non-goals name this task)
Base commit: none yet (delivery start); `main` at issue = 95379a9 (code outside `proven/` = lock-properties merge 1dbef56)
Candidate: none
Machine record: `evidence.json` (written only with `proven-check set` and `proven-check run`)
Candidate identity exclusions: none
Integration checkout/branch: `~/factory/consensus`, `main` (delivery branch `factory/chain-commit` at delivery start)
Protected pre-existing changes: `proven/factory/` driver records (not task paths)
Linked risks: RISK-23 (open; A-03 time budget), RISK-24 (open; vote-conflicts; AC-06 is a regression test for it), RISK-15 (open; block-sync), RISK-26 (new, open; monitor; decide by the kv-app contract; not a blocking risk of this task)

## Model confirmation
| Role | Expected | Actual/confirmed | Verification source |
|---|---|---|---|
| Coordinator | Opus | Opus 5.5 (session model) | driver session record |
| Contract reviewers (rounds 1–3) | Opus | `proven:reviewer` (Opus by definition) | driver session record |

## Current design and decisions
`VerifyCommit` in `internal/chain` (A-01, RAT-45); full C10 `Valid` in the node port with the StateHash compare of the stub (A-02, RAT-46; execution in kv-app, carried check RAT-49); test parameters (A-03, RAT-47); mutants V1–V7 (A-04, RAT-48). No ADR. No architect session: the only boundary is the Go form of a frozen C10 function (interface contract in the delegated authority).

## Interface contracts
`chain.VerifyCommit(vs types.ValidatorSet, chainID string, h types.Height, blockHash types.Hash, c types.Commit) bool` (A-01; C10 semantics unchanged). `CheckBlock`/`Expect` form: delegated, internal. No wire, storage, CLI, HTTP or C1 change.

## Evidence
None yet (delivery).

## Review and minimality
Contract review rounds 1–3 in `review.md` §Contract review (round 3 PASS on r3).

## Checkpoints and recovery
Contract records committed on `main` in the issue session.

## Blockers and next action
No blocker. Next: `/proven:deliver chain-commit --factory` (the driver starts it). M3 continues without a checkpoint stop (Q-088); ratification of RAT-45..RAT-49 waits for the release batch (Q-088).

Resume: `/proven:deliver chain-commit` from a new Opus session in the specified checkout.
