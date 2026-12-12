# Accepted interface contracts and related references

Paths are relative to `/Users/romanmiakotin/factory/consensus`. Line numbers are those of HEAD bdd53b4.

## Shared contracts

- `proven/architecture/contracts.md`, line 3 (Status line): "Status: accepted — revision 20 = revision 19 plus the section "C4 maximum frame size (revision 20)" ..." (accepted (mandate), task tcp-transport, RAT-107, pending owner ratification). Line 5: "Profile revision: r2 (approved) ...".
- The task changes none of C1–C11: goal.md line 76 "No change of C1–C11 (C-01)"; goal.md line 11 "Frozen contract change: none."
- Related sections of contracts.md: C1 invariant 4 (votes), line 39; C2 App port, line 70; encoding clarifications, line 153.

## Task contract

- `proven/tasks/byzantine-nodes/goal.md`: line 4 "Contract revision: 6"; line 5 "Status: ready"; line 6 Approval: "mandate r10, issue rule, contract review round 5 (PASS on r5; r6 = r5 plus the round 5 minor remedy only; rounds 1–4 FAIL on r1–r4; `review.md`). The owner approved the mandate, not this contract."
- Section "Interface contracts": lines 75–79.
- Section "Security": lines 81–82.
- Section "Acceptance criteria": lines 84–104 (table header line 87; AC-01 line 89 ... AC-16 line 104).
- Other sections: Requirements lines 47–63; Constraints and invariants lines 64–74; Verification and regression obligations lines 106–110; Delegated choices lines 112–114; Risks, assumptions and open questions lines 115–130; Approval line 134; Change history line 137.

## `internal/byzantine` Go form

- `proven/tasks/byzantine-nodes/state.md`, section "Interface contracts" (heading line 24), lines 25–26. Line 26 records the Go form (slice 1, d25e398; delegated choice, accepted by the coordinator as inside goal §Interface contracts and A-03): `byzantine.New(Config, inner node.Network) *Actor`; `*Actor` implements `node.Network`; `Config` fields; direct sends `SendFarFuture(h)` and `SendConflictingPrevotes(to, h, r)`; readers `X()`, `Counts()`, `Alterations()`.
- Code: `internal/byzantine/actor.go` (in `diff-byzantine.patch`).

## ADRs (path and `Revision:` line)

| ADR | Path | Status line | Revision line |
|---|---|---|---|
| ADR-0002 | `proven/architecture/adr/ADR-0002-execution-model.md` | line 3: Status: accepted | line 4: "Revision: 4 (after design review 3, coordinator adjudication; earlier revisions in `../reviews/design-review-{1,2,3}-candidate/adr/`)" |
| ADR-0003 | `proven/architecture/adr/ADR-0003-bounded-contexts.md` | line 3: Status: accepted | line 4: "Revision: 2 (package list extended after design review 2, R2-11)" |
| ADR-0007 | `proven/architecture/adr/ADR-0007-retransmission-block-sync.md` | line 3: Status: accepted | line 4: "Revision: 4 (after design review 3, coordinator adjudication; earlier revisions in `../reviews/design-review-{1,2,3}-candidate/adr/`)" |

## Threat model

- `proven/architecture/threat-model.md`, line 3: "Status: draft revision 12 (revision 12: T-13, T-32 residual text, task block-sync, RAT-128; revision 9 after design review 7; revision 10: T-04, T-05, T-09 mitigation text after C1 r17, task vote-conflicts, RAT-71; revision 11: T-08 TCP mitigation and test text, task tcp-transport, RAT-116)". Line 5: "Profile revision / architecture baseline: r2 / `proven/architecture/skeleton.md`, ADR-0001..ADR-0008 (proposed)".
- Rows (line numbers only): T-01 line 35; T-07 line 41; T-09 line 43; T-11 line 45; T-12 line 46; T-13 line 47; T-27 line 61.
