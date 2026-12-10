# Owner queue

This queue is an index of the items that wait for the owner: questions, approvals, decisions and data. It is not a source of approval. The source item stays in its usual location: the profile, the requirements register, a task, a risk or a POC. The owner answers go into the answers log of the requirements register.
Last updated: 2026-12-11, factory delivery of sim-faults

## Queue
Type: question | approval | decision | data | ratification
Status: preparing | open | answered | deferred | withdrawn
Due: a date (YYYY-MM-DD), or `-` if there is no date.

| ID | Type | What the owner must do (plain words) | Blocks | Due | Source | Status | Answer |
|---|---|---|---|---|---|---|---|
| OQ-01 | decision | Keep the repository name `concensus` or rename it to `consensus` before the module path exists. | first commit, go.mod | - | X-06, RISK-07 | answered | Q-004 |
| OQ-02 | question | Say whether a restarted validator must catch up missed blocks in v1, and in which form. | F-20, S-06, profile approval | - | X-01, RISK-03 | answered | Q-005 |
| OQ-03 | question | Say how a client sends transactions and reads the key-value state. | F-21, S-05, profile approval | - | X-03 | answered | Q-006 |
| OQ-04 | question | Select the language of the public README and design doc. | F-16, F-17, profile approval | - | profile §User interface | answered | Q-007 |
| OQ-05 | approval | Approve the full project profile (product baseline). | stage 2 | - | `proven/project.md` r1 (sha256 90cc28d7…7febb7, uncommitted) | answered | Q-032 |
| OQ-06 | question | Select how the system handles message loss so that the liveness check is fair. | F-10, F-13, NFR-02, profile approval | - | X-02, RISK-02 | answered | Q-008 |
| OQ-07 | question | Say whether a full gossip layer is in v1. | F-18, CS-01, profile approval | - | profile F-18 | answered | Q-009 |
| OQ-08 | question | Select the scope of equivocation detection and where Evidence is kept. | F-05, F-06, profile approval | - | X-04 | answered | Q-010 |
| OQ-09 | question | Select what v1 contains for the formal specification (TLA+). | F-19, CS-04, profile approval | - | profile F-19 | answered | Q-011 |
| OQ-10 | question | Set the time limit and the environment for the mass simulation run (1000+ seeds). | NFR-04, F-14, profile approval | - | X-05, RISK-08 | answered | Q-012 |
| OQ-11 | question | Set the policy for third-party libraries other than consensus libraries. | PC-04, stage 2 | - | PC-04 | answered | Q-013 |
| OQ-12 | question | Say whether v1 has a performance target. | NFR-10, profile approval | - | NFR-10 | answered | Q-014 |
| OQ-13 | question | Select the demo form and the platforms. | F-15, NFR-09, profile approval | - | F-15, NFR-09 | answered | Q-015 |
| OQ-14 | decision | Select the license of the public repository. | F-16, first public commit, profile approval | - | profile §Data and legal | answered | Q-016 |
| OQ-15 | decision | Say whether `proven/` and `docs/source/` go into the public repository. | first commit | - | RISK-06 | answered | Q-017 |
| OQ-16 | data | Give the deadline and the money limit for agent work. | budget, task sequence, profile approval | - | RISK-04 | answered | Q-018 |
| OQ-17 | decision | Say how you take part in each task so that you know each part of the core in depth. | all tasks, profile approval | - | RISK-05 | answered | Q-019 |
| OQ-18 | decision | Accept or reduce the residual risk: the published TZ contains personal content. | first public push | - | RISK-06 | answered | Q-021 |
| OQ-19 | decision | Select the security level of the product (OWASP ASVS level or not applicable). | NFR-08, stage 2, profile approval | - | NFR-08 | answered | Q-022 |
| OQ-20 | decision | Confirm that the product has no graphical user interface (only CLI, logs, HTTP API). | design stage, profile approval | - | profile §User interface | answered | Q-023 |
| OQ-21 | decision | Accept the standing delegation, local commits, POC delegation and standing permissions. | all stages | - | profile §Working boundaries | answered | Q-024 |
| OQ-22 | decision | Give the weights of the anticipated changes. | stage 2 SAAM, profile approval | - | profile §Anticipated changes | answered | Q-025 |
| OQ-23 | approval | Approve the redacted public TZ draft `docs/source/tz-bft-consensus.public.md` (or give your own version) before the first public push. | first public push | - | RISK-06, Q-021 | open | - |
| OQ-24 | decision | Keep or neutralize the personal purpose wording in the public `proven/` files. | profile approval, first public push | - | profile §Purpose, S-01, S-07, RISK-05, Q-019 | answered | Q-030 |
| OQ-25 | ratification | Ratify the pending rows of `proven/ratification.md` (RAT-01: exact text of profile r2). | - | - | `proven/ratification.md` | answered | Q-035 |
| OQ-26 | decision | Decide whether to enable CI on GitHub Actions (an external service with third-party actions). | walking-skeleton, profile §Verification | - | `proven/architecture/skeleton.md` §CI | answered | Q-038 |
| OQ-27 | decision | Decide who accepts the expensive technical ADRs (execution model, sign bytes encoding, WAL order): you, or the coordinator under the standing delegation. | ADR-0002, ADR-0004, ADR-0005 | - | ADR-0002, ADR-0004, ADR-0005 r1 | answered | Q-039 |
| OQ-28 | approval | Accept seven ADRs: stack with container base images (ADR-0001), execution model (ADR-0002), encoding (ADR-0004), WAL and sign order (ADR-0005), storage with Evidence in memory only (ADR-0006), retransmission and block sync (ADR-0007), deployment shape with named volumes (ADR-0008). | walking-skeleton | - | ADR-0001 r1, ADR-0002 r4, ADR-0004 r4, ADR-0005 r10, ADR-0006 r6, ADR-0007 r4, ADR-0008 r2 (sha256 in `proven/architecture/reviews/owner-package-manifest.txt`) | answered | Q-050 |
| OQ-29 | approval | Approve profile r3: test strategy, regression steps, security tool commands, staticcheck threshold, and the no-CI wording (Q-038) in the coverage, NFR-04 and NFR-09 rows. | walking-skeleton | - | `proven/project.md` r3 (sha256 37678424…ee6) | answered | Q-051 |
| OQ-30 | ratification | Ratify the pending rows RAT-02..RAT-06 of `proven/ratification.md`. | - | - | `proven/ratification.md` (RAT-02..RAT-06) | answered | Q-052 |
| OQ-31 | decision | Decide the durability fault model for v1: process crashes covered and tested; power loss and OS crash handled but not guaranteed (accept residual RISK-16), or full power-loss guarantee. | ADR-0005, profile r3, RISK-16 | - | RISK-16, ADR-0005 r6 | answered | Q-046 |
| OQ-32 | decision | Accept the residual risk: a double signature is possible only on a disk, OS or Docker layer that does not honor fsync, or that falsely reports success for a directory fsync after an earlier directory fsync error (RISK-16). | ADR-0005 r10, profile r3 | - | RISK-16 | answered | Q-053 |
| OQ-33 | approval | Approve the task contract of the walking skeleton: the first task that builds the project, the checks and the simulation, and starts 4 TCP nodes that commit height 1 or more. | walking-skeleton (start of code) | - | `proven/tasks/walking-skeleton/goal.md` r1 | answered | Q-059 |
| OQ-34 | ratification | Ratify the pending rows RAT-08..RAT-10 of `proven/ratification.md`: shared contracts accepted as r11 with the `/status` height clarification; compose, test-linux, keygen and the TCP test in the skeleton; the start barrier. | - | - | `proven/ratification.md` (RAT-08..RAT-10) | answered | Q-060 |
| OQ-35 | ratification | Ratify the pending rows RAT-11 and RAT-12 of `proven/ratification.md`: eight encoding details of the shared contracts (revision 12), two clarifications (revision 13), and the demo pause between blocks with the container listen options. The walking skeleton is done; this is the ratification batch of its report. | - | - | `proven/ratification.md` (RAT-11, RAT-12), contracts r12, r13 | open | - |
| OQ-36 | decision | Allow the rewrite of the local, unpushed history of branch `task/walking-skeleton` to remove a process script whose fake private-key markers fail the secret scan (WS-R1-01). | walking-skeleton (secrets step, done gate) | - | `proven/tasks/walking-skeleton/review.md` WS-R1-01 | answered | Q-064 |
| OQ-37 | approval | Review and accept the core part of the walking skeleton (`internal/consensus`, Algorithm 1 lines 11–27, 36–43, 49–54), or give changes (AC-16, Q-019). | walking-skeleton `done` | - | `internal/consensus/consensus.go` at candidate 533e4d1; `proven/tasks/walking-skeleton/goal.md` AC-16 | answered | Q-066 |
| OQ-38 | data | Give the factory mandate fields: budget per run and per session (USD), time limits, the release version for the end of the run, and how the factory runs safely without push credentials. | factory mandate, profile r4 | - | `proven/project.md` r4 §Factory mandate | answered | Q-067 |
| OQ-39 | approval | Approve profile r4 (owner core review per Q-065, environment updates, permitted network, factory mandate) and the factory plan. | factory start | - | `proven/project.md` r4 (sha256 8983eed1…d44d), `proven/plan.md` (sha256 cffbf3e4…ad86) | answered | Q-068 |
| OQ-40 | ratification | Ratify the pending rows RAT-13..RAT-17 of `proven/ratification.md`: the exact byte forms of the transaction, block request and block response messages (four rows), and the move of three attack checks to the later tasks byzantine-nodes and evidence. The task message-validation is done; this is the ratification batch of its report. | - | - | `proven/ratification.md` (RAT-13..RAT-17), contracts r14 §Body layouts | open | - |
| OQ-41 | ratification | Ratify the pending rows RAT-18..RAT-27 of `proven/ratification.md`: eight simulation fault assumptions of the task sim-faults (partitions, GST, no default fault values, independent loss, crash and restart, power loss order, injected disk errors, run time limit), the profile r7 wording of the factory session practice line, and the Go form of the disk port (contracts r15, section C11). The task sim-faults is done; this is the ratification batch of its report. | - | - | `proven/ratification.md` (RAT-18..RAT-27), contracts r15 §C11, profile r7 | open | - |
