# Risk register

This register contains uncertainties that can possibly make a requirement, decision, plan or release unsuccessful. It is not a source of approval. Security threats are in the threat model, and this register refers to them by `T-` ID. Missing items in requirements are in the requirements register.
Last reviewed: 2026-12-09, stage 1 (product), profile r1 draft

## Register
Likelihood and impact: high | medium | low, each with one line that tells why. Do not invent probabilities or scores.
Response: avoid | reduce | investigate (POC) | accept (owner only) | monitor (with trigger)
Status: open | investigating | reduced | accepted | closed | occurred

| ID | Risk: cause → event → consequence | Affected IDs (S, F, NFR, CS, ADR, task, T) | Likelihood (reason) | Impact (reason) | Key uncertainty | Response and action (decision, task, POC ID) | Owner / decide by | Status and evidence |
|---|---|---|---|---|---|---|---|---|
| RISK-01 | Go goroutines, map order, wall clock and scheduler are not deterministic → two runs with one seed differ → failed seeds cannot be repeated. | NFR-03, F-10, F-14, S-04 | medium (Go code is nondeterministic by default; a careful design prevents it) | high (seed repeat is a core promise of the TZ) | Can the simulation drive all nodes from one event loop with a virtual clock, with no goroutines in the core? | reduce: architecture decision in stage 2 (pure state machine, single event loop, virtual clock, seeded random source); test NFR-03 in the walking skeleton | architect / stage 2 architecture ADR | open |
| RISK-02 | The TZ permits message loss and makes gossip optional → messages of honest validators can be lost also after GST → the liveness check fails although the protocol is correct. | NFR-02, F-10, F-13, F-18, X-02 | high (Algorithm 1 depends on eventual delivery; plain broadcast over a lossy link does not give it) | high (false liveness failures in the mass run, or a weakened invariant) | Which delivery guarantee must the transport give after GST: retransmission, periodic rebroadcast, or loss only before GST? | reduce: owner decision Q-008 — retransmission in the node (F-22); architecture decision in stage 2 for the retransmission period and its cost | architect / stage 2 | reduced (response agreed, Q-008) |
| RISK-03 | The catch-up of a restarted validator needs block sync, which the TZ does not plan → more work than in TZ §10 → schedule slip. | F-20, S-06, S-F6, X-01 | medium (depends on OQ-02) | medium (adds a feature, not a redesign) | Is catch-up in v1, and in which form? | reduce: owner decision Q-005 — block sync in v1 (F-20) | owner / product approval | reduced (scope set, Q-005) |
| RISK-04 | The TZ gives 5–5.5 weeks but no capacity, deadline or money limit → the plan and the budget cannot be checked → scope cuts late in the work. | all F, budget | medium (no data) | medium (late scope cuts damage the result) | Deadline, owner time and agent budget. | accept-like scope: owner Q-018 — no deadline and no money limit | owner / product approval | closed (Q-018: no deadline, no limit) |
| RISK-05 | Agents write much of the code → the author does not know a part of the core in depth → the author cannot defend design choices of the core. | S-01, S-07, all F | medium (depends on how the owner takes part) | high (the value of the project depends on the author's command of the core) | How does the owner take part in each task (review, own changes, explanation notes)? | reduce: owner Q-019 — owner review of each core task with the Algorithm 1 line map (F-19); owner writes the design doc (F-17) | owner / each core task | reduced (response agreed, Q-019) |
| RISK-06 | `proven/` and the TZ contain personal content → the public repository shows them → unwanted information becomes public. | PC-07, PC-08 | medium (default `git add` includes them) | medium (reputation; cannot be fully removed after publication) | Does the public repository contain `proven/` and `docs/source/`? | owner decision Q-017: publish all. Residual: the TZ names the previous project of the owner (name withheld) and the job-search purpose; acceptance of this residual is for the owner | owner / first public push | reduced (Q-021: redacted public TZ before the first public push, OQ-23) |
| RISK-07 | The repository name `concensus` differs from "consensus" → reviewers for consensus roles see a typo; later rename changes the module path and links. | X-06, PC-07 | high (it is the current name) | medium (first impression; rename costs more after publication) | Does the owner keep the name? | avoid: owner decision Q-004 — rename to `consensus` | owner / first commit (go.mod) | open — response agreed (Q-004); closes after the rename |
| RISK-08 | 1000+ seeds under `-race` can take a long time → developers and CI skip the mass run → regressions in safety go unseen. | NFR-04, NFR-05, F-14 | medium (race detector slows Go code 2–20 times) | medium (lower confidence, not wrong code) | Time limit and environment for the mass run. | reduce: owner Q-012 — quick mode (100 seeds, -race, ≤ 2 min) and full mode (1000 seeds, ≤ 10 min); walking skeleton measures them | architect / stage 2 test strategy | reduced (response agreed, Q-012) |
| RISK-09 | Lock rules have subtle cases (rare message orders) → random simulation does not reach them → a safety bug stays in the code. | F-02, NFR-01, S-F1, S-F5 | medium (known hard area of BFT protocols) | high (a safety bug defeats the purpose of the project) | Which targeted tests or specification checks cover each line of Algorithm 1 that changes a lock? | reduce: unit tests for each Algorithm 1 rule; adversarial schedules; optional TLA+ (F-19) | architect / stage 2 test strategy; task for F-02 | open |
| RISK-11 | The real runtime differs from the sim (TCP reconnects, concurrency) → the demo fails while the sim passes. | F-11, F-15, S-02 | medium (separate adapter code) | medium (demo, not safety) | Does one node code path keep the two runtimes equal? | reduce: one node code path (ADR-0002); TCP integration tests under -race; demo-smoke in the smoke set | architect / walking-skeleton, tcp-transport | open |
| RISK-12 | The retransmission tick multiplies sim events → NFR-04 time limits are exceeded. | F-22, NFR-04 | medium (event volume not known) | medium (slower checks, not wrong code) | Event count and time per seed with the tick. | reduce: measure in the walking skeleton and the retransmission task; configured period | architect / retransmission task | open |
| RISK-10 | A crash between a signature and its durable WAL record → after restart the node signs a different value → double signature. | F-09, S-06, S-F6 | medium (a common error in real systems) | high (an honest node becomes Byzantine) | The order of WAL write, sync and signature, and how the simulation models crashes. | reduce: architecture rule "durable WAL record before each signed message"; crash tests at each step | architect / stage 2; task for F-09 | open |

## History
Only add new entries. Do not change or remove the current entries.

| Date | Risk | Change | Reason and source |
|---|---|---|---|
| 2026-12-09 | RISK-01..RISK-10 | identified | stage 1 analysis of `docs/source/tz-bft-consensus.md` |
| 2026-12-09 | RISK-03 | response agreed: scope set | owner Q-005: block sync in v1. Schedule effect stays open until the budget answer (RISK-04). |
| 2026-12-09 | RISK-07 | response agreed: avoid | owner Q-004: rename to `consensus` before the first code commit. Closes when the rename is done. |
| 2026-12-09 | RISK-02 | response agreed: reduce | owner Q-008: retransmission (F-22); liveness checked after GST. |
| 2026-12-09 | RISK-09 | response extended | owner Q-011: line map of Algorithm 1 to code and tests (F-19) supports targeted tests. |
| 2026-12-09 | RISK-08 | response agreed: reduce | owner Q-012: two modes with time limits. |
| 2026-12-09 | RISK-04 | closed | owner Q-018: no deadline, no money limit. |
| 2026-12-09 | RISK-05 | response agreed: reduce | owner Q-019. |
| 2026-12-09 | RISK-06 | decision recorded | owner Q-017: publish all; residual acceptance asked (OQ-18). |
| 2026-12-09 | RISK-09 | response extended | owner Q-020: property-based tests. |
| 2026-12-09 | RISK-06 | response agreed: reduce | owner Q-021: redacted public TZ; `proven/` does not repeat the name. |
| 2026-12-09 | RISK-06 | reduced further | owner Q-032: remove each teaching statement and each previous project connection; draft redacted TZ made. |
| 2026-12-09 | RISK-07 | partly done | owner Q-034: GitHub repository renamed; local folder and origin URL not yet changed. |
| 2026-12-09 | RISK-11, RISK-12 | identified | stage 2 skeleton check (architect). |
| 2026-12-09 | RISK-01, RISK-10 | response proposed | ADR-0002 (RISK-01 likelihood → low when accepted), ADR-0005 (RISK-10 likelihood → low when accepted). Status changes after acceptance. |
