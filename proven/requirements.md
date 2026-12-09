# Requirements register

This register is a traceability index. It is not a source of approval. The approved profile and `goal.md` give the requirements. The code and the evidence show what actually operates.
Last reconciled: 2026-12-09, no code (after profile approval Q-032, Q-035)

## Register
Requirement status: proposed | approved | assumed | deferred | rejected | superseded
Delivery status: not started | in progress | verified | released (version) | partial | regressed | unknown | not applicable
For task requirements, use qualified IDs: `<task-id>/R-01`.

| ID | Short statement and authoritative location | Source and date | Requirement status / revision | Delivery status | Task, candidate and evidence |
|---|---|---|---|---|---|
| S-01 | Reader reads README and design doc and understands guarantees — `proven/project.md` §Users and scenarios | TZ §1, §9, 2026-12-09 | proposed / profile r1 | not started | none |
| S-02 | 4 processes, one Byzantine, one command; logs show detection and progress — profile | TZ §9.4 | approved / r2 | not started | none |
| S-03 | One command runs one named Byzantine scenario — profile | TZ §5, §9.2 | approved / r2 | not started | none |
| S-04 | Mass simulation run; failed seed repeats with one command — profile | TZ §7 | approved / r2 | not started | none |
| S-05 | Client sends a transaction over HTTP; it is committed and applied — profile | TZ §3.7, §3.8; Q-006 | approved / r2 | not started | none |
| S-06 | Crash and restart without double signature; block sync — profile | TZ §3.11, §5; Q-005 | approved / r2 | not started | none |
| S-07 | Code maps to the lines of Algorithm 1 — profile | TZ preamble (inferred) | approved / r2 | not started | none |
| S-F1..S-F6 | Byzantine failure scenarios with expected results — profile | TZ §5 | approved / r2 | not started | none |
| F-01 | Consensus state machine (Algorithm 1, rotation, timeouts) — profile | TZ §3.1, §3.2, §3.4 | approved / r2 | not started | none |
| F-02 | Locks lockedValue/lockedRound, validValue/validRound, full tests — profile | TZ §3.3 | approved / r2 | not started | none |
| F-03 | Commit after 2f+1 precommits; commit certificate stored — profile | TZ §3.5 | approved / r2 | not started | none |
| F-04 | ed25519 signatures and message validation — profile | TZ §2, §3.9 | approved / r2 | not started | none |
| F-05 | Equivocation detection (prevote, precommit, proposal) and verifiable Evidence, kept locally — profile | TZ §3.10; Q-010 | approved / r2 | not started | none |
| F-06 | Hash-linked chain — profile | TZ §3.6 | approved / r2 | not started | none |
| F-07 | Deterministic key-value application with state hash in block — profile | TZ §3.7 | approved / r2 | not started | none |
| F-08 | Minimal mempool — profile | TZ §3.8 | approved / r2 | not started | none |
| F-09 | WAL and double-sign protection; resume after restart — profile | TZ §3.11 | approved / r2 | not started | none |
| F-10 | Transport interface and deterministic network simulation — profile | TZ §4 | approved / r2 | not started | none |
| F-11 | TCP transport, 4 processes — profile | TZ §4 | approved / r2 | not started | none |
| F-12 | Byzantine test nodes (six scenarios) — profile | TZ §5 | approved / r2 | not started | none |
| F-13 | Invariant check after each simulation run — profile | TZ §6 | approved / r2 | not started | none |
| F-14 | Mass simulation runner with seed repeat — profile | TZ §7 | approved / r2 | not started | none |
| F-15 | Demo with 4 validators, one Byzantine — profile | TZ §9.4 | approved / r2 | not started | none |
| F-16 | README with the required sections — profile | TZ §8, §9.2 | approved / r2 | not started | none |
| F-17 | Design doc "CFT vs BFT" — profile | TZ §9.3 | approved / r2 | not started | none |
| F-18 | Gossip layer (optional in TZ) — profile | TZ §4; Q-009 | deferred / r2 — after v1 (CS-01) | not applicable | none |
| F-19 | Map: Algorithm 1 lines → code and tests; link and name map to the official Tendermint TLA+ spec — profile | TZ §7; Q-011 | approved / r2 | not started | none |
| F-20 | Block sync for a validator that is behind (restart or missed decision), no snapshots — profile | TZ §5 row 6; Q-005; coordinator proposal | approved / r2 | not started | none |
| F-21 | HTTP API, CLI tool and demo load generator — profile | Q-006 | approved / r2 | not started | none |
| CS-01..CS-07 | Anticipated changes with weights — profile | Q-025 | approved / r2 | not applicable | none |
| F-22 | Retransmission: each node periodically sends again its messages and known votes of the current height — profile | Q-008 | approved / r2 | not started | none |
| NFR-01 | Safety invariants (Agreement, Validity, Integrity) hold in each run — profile | TZ §6 | approved / r2 | not started | none |
| NFR-02 | Liveness after GST, with retransmission (Q-008) — profile | TZ §6; Q-008 | approved / r2; numeric bound at task level | not started | none |
| NFR-03 | Same seed gives the same run — profile | TZ §4 | approved / r2 | not started | none |
| NFR-04 | Quick mode 100 seeds with -race ≤ 2 min; full mode 1000 seeds without -race ≤ 10 min — profile | TZ §7; Q-012 | approved / r2 | not started | none |
| NFR-05 | `go test -race` passes — profile | TZ §7 | approved / r2 | not started | none |
| NFR-06 | n = 3f+1, default 4, partial synchrony — profile | TZ §2 | approved / r2 | not started | none |
| NFR-07 | Demo logs show detection and progress — profile | TZ §9.4 | approved / r2 | not started | none |
| NFR-08 | ASVS not applicable; STRIDE threat model, fuzzing, govulncheck, staticcheck — profile | Q-022 | approved / r2 | not started | none |
| NFR-09 | Linux and macOS, latest stable Go; Windows through Docker — profile | Q-015 | approved / r2 | not started | none |
| NFR-10 | No performance target; demo prints tx/s and mean commit time — profile | Q-014 | approved / r2 | not started | none |
| PC-01..PC-16 | Project constraints — profile §Project constraints | TZ, coordinator, Q-004, Q-013, Q-016, Q-020 | approved / r2 | not applicable | none |
| NG-01 | Non-goal: PoS economics and slashing as punishment (detection only) | TZ §8 | approved / r2 | not applicable | none |
| NG-02 | Non-goal: validator set changes | TZ §8 | approved / r2 | not applicable | none |
| NG-03 | Non-goal: state sync for new nodes | TZ §8 | approved / r2 | not applicable | none |
| NG-04 | Non-goal: BLS aggregation | TZ §8 | approved / r2 | not applicable | none |
| NG-05 | Non-goal: smart contracts | TZ §8 | approved / r2 | not applicable | none |
| NG-06 | Non-goal: DoS protection | TZ §8 | approved / r2 | not applicable | none |
| NG-07 | Non-goal: production readiness | TZ §8 | approved / r2 | not applicable | none |
| X-01 | Contradiction: TZ §5 row 6 says a restarted node "догоняет остальных"; TZ §8 excludes state sync for new nodes. Effect: the scope of F-20 (block sync for a known validator) is not clear. | TZ §5, §8 | resolved by Q-005 (block sync in v1; snapshots stay out) | not applicable | none |
| X-02 | Gap: TZ §2 permits message loss; TZ §6 requires liveness after GST; Algorithm 1 assumes that messages of honest validators eventually arrive after GST (gossip). TZ §4 makes gossip optional. Effect: without retransmission, the liveness check can fail. | TZ §2, §4, §6; paper | resolved by Q-008 (retransmission, F-22) | not applicable | none |
| X-03 | Gap: TZ does not say how a client sends transactions or reads state. | TZ §3.8 | resolved by Q-006 | not applicable | none |
| X-04 | Gap: TZ §3.10 names "step" for equivocation; TZ §5 row 1 is a proposal equivocation. Effect: it is not clear if proposal equivocation makes Evidence, and if Evidence goes into blocks. | TZ §3.10, §5 | resolved by Q-010 | not applicable | none |
| X-05 | Gap: no time limit for 1000+ seeds with `-race`. | TZ §7 | resolved by Q-012 | not applicable | none |
| X-06 | Issue: the repository name `concensus` differs from the English word "consensus". It becomes the public module path. | repository | resolved by Q-004 (rename to `consensus`) | not applicable | none |

## Answers and decisions
Only add new entries. Do not change or remove the current entries.

| No. | Date | Actor | Item and revision | Question or topic | Answer / decision | Affected IDs |
|---|---|---|---|---|---|---|
| Q-001 | 2026-12-09 | owner | profile r1 | Language of the conversation and of the documents | "Разговор рус., документы англ." — conversation in Russian, `proven/` documents in English | Owner communication |
| Q-002 | 2026-12-09 | owner | profile r1 | Technical level | "Технический" | Owner communication |
| Q-003 | 2026-12-09 | owner | profile r1 | Detail of messages | "Подробно" | Owner communication |
| Q-004 | 2026-12-09 | owner | profile r1 | Repository name `concensus` (X-06) | "Переименовать" — rename to `consensus` before the first code commit. The owner renames the repository and the folder. Module path: `github.com/adverax/consensus`. | X-06, RISK-07, PC-12 |
| Q-005 | 2026-12-09 | owner | profile r1 | Catch-up of a restarted validator (X-01) | "Синхронизация блоков" — v1 includes block sync for known validators: fetch missed blocks with commit certificates, verify 2f+1 signatures, apply in order. No state snapshots (NG-03 stays). | F-20, S-06, S-F6, X-01, RISK-03 |
| Q-006 | 2026-12-09 | owner | profile r1 | Client interface (X-03) | "HTTP API + CLI" — each node has a small HTTP API (submit transaction, read key, height and state hash); a small CLI tool and a load generator for the demo. | F-21, S-05, S-02, X-03 |
| Q-007 | 2026-12-09 | owner | profile r1 | Language of public documents | "Английский" — README, design doc, code comments and logs in English. | F-16, F-17, NFR-07 |
| Q-008 | 2026-12-09 | owner | profile r1 | Message loss and liveness (X-02) | "Повторная рассылка" — the simulation can lose messages at any time; each node periodically sends again its own messages and the known votes of the current height, so that after GST all messages of honest nodes arrive. Liveness is checked after GST. | F-10, F-13, F-22, NFR-02, X-02, RISK-02 |
| Q-009 | 2026-12-09 | owner | profile r1 | Gossip layer in v1 (F-18) | "После v1" — v1 uses direct broadcast with retransmission behind the transport interface; gossip is a change scenario (CS-01). | F-18, CS-01 |
| Q-010 | 2026-12-09 | owner | profile r1 | Evidence scope (X-04) | "Голоса и предложения, локально" — Evidence for double prevote, precommit and proposal; the node keeps it, logs it and gives it through the HTTP API; a CLI command verifies it without the node. The block format does not contain Evidence. | F-05, F-21, S-F1, S-F2, X-04 |
| Q-011 | 2026-12-09 | owner | profile r1 | Formal specification (F-19) | "Карта к официальной спецификации" — v1 contains a document that maps each line of Algorithm 1 to code and tests, and a link to the official Tendermint TLA+ specification with a name map. Own TLA+ spec: change scenario (CS-04). | F-19, S-07, CS-04, RISK-09 |
| Q-012 | 2026-12-09 | owner | profile r1 | Mass run time limit (X-05) | "Два режима" — quick mode: 100 seeds with `-race` inside `go test`, not more than 2 minutes on a laptop; full mode: 1000 seeds without `-race`, not more than 10 minutes on a laptop or in CI. `-race` covers all tests, not each of the 1000 seeds. The first task measures the targets. | NFR-04, NFR-05, F-14, X-05, RISK-08 |
| Q-013 | 2026-12-09 | owner | profile r1 | Third-party library policy (PC-04) | "Только stdlib" — product code uses only the Go standard library. Check tools (for example govulncheck, staticcheck) run separately and are not in go.mod. Each new dependency needs owner approval. | PC-04, PC-13 |
| Q-014 | 2026-12-09 | owner | profile r1 | Performance target (NFR-10) | "Без цели, с замером" — no threshold; the demo load generator prints tx/s and mean time to commit on 4 local nodes; the README says that performance is not a goal. | NFR-10, F-21, F-16 |
| Q-015 | 2026-12-09 | owner | profile r1 | Demo form and platforms (F-15, NFR-09) | "Оба варианта" — `make demo` (4 local processes, needs Go) and docker-compose (needs only Docker). Platforms: Linux and macOS, latest stable Go; Windows only through Docker. | F-15, NFR-09 |
| Q-016 | 2026-12-09 | owner | profile r1 | License | "Apache-2.0". Not legal advice; the owner decided. | F-16, PC-15 |
| Q-017 | 2026-12-09 | owner | profile r1 | Publication of `proven/` and `docs/source/` | "Публиковать всё" — the public repository contains `proven/` and `docs/source/`. The coordinator told the owner that these files contain personal content. | RISK-06, PC-07, PC-08 |
| Q-018 | 2026-12-09 | owner | profile r1 | Deadline and budget | "Без жёстких рамок" — no deadline and no money limit; quality is more important than speed. | RISK-04, budget |
| Q-019 | 2026-12-09 | owner | profile r1 | Owner part in tasks (RISK-05) | "Ревью ядра + свой design doc" — the owner reads and accepts each core task (state machine, locks, WAL, Evidence) with the Algorithm 1 line map; the owner writes or rewrites the design doc (F-17). Other tasks: acceptance from the check summary. | RISK-05, F-01, F-02, F-05, F-09, F-17, F-19 |
| Q-020 | 2026-12-09 | owner | profile r1 | Development method (owner message, not a queue item) | "Давай зафиксируем, что разработка бекенд идет по DDD с написанием тестов, в том числе и property-tests." — backend development uses Domain-Driven Design and tests, also property-based tests. With PC-13 (stdlib only), property tests use `testing/quick` and Go native fuzzing, unless the owner approves a library. | PC-14, PC-13, RISK-09 |
| Q-021 | 2026-12-09 | owner | profile r1 | Residual publication risk (RISK-06) | "Публичная версия ТЗ" — before the first public push the owner gives a redacted TZ (no personal content); it becomes the source. `proven/` files do not repeat the removed content. | RISK-06, PC-08, PC-16 |
| Q-022 | 2026-12-09 | owner | profile r1 | Security level (NFR-08) | "ASVS не применим" — OWASP ASVS not applicable. In its place: STRIDE threat model in stage 2, fuzzing of message decoders, govulncheck and staticcheck; the HTTP API listens only on localhost and the README marks it as a demo; threat model check before the first public push. | NFR-08, F-21 |
| Q-023 | 2026-12-09 | owner | profile r1 | User interface | "Без GUI" — no graphical user interface. Interfaces: CLI, structured node logs, simulator output, HTTP API. Web dashboard: change scenario CS-07. Design stage: not applicable. | UI-01, UI-02, CS-07 |
| Q-024 | 2026-12-09 | owner | profile r1 | Standing delegation and permissions | "Стандартный пакет" — (1) standing delegation: default classes (reversible ADRs, interface contracts, versions and thresholds in NFR limits, SAAM scenarios and weights); (2) local commits and merge of done tasks into local main permitted, no push; (3) the coordinator approves POCs without spend, external side effects or real data, timebox 1 day; (4) agents can install govulncheck, staticcheck, gitleaks; no secret environment variables. Reserved: stack, hosting, risk acceptance, spend, new requirements, scope, new dependencies. | profile §Working boundaries |
| Q-025 | 2026-12-09 | owner | profile r1 | Anticipated change weights | "Принять мои веса" — CS-01 gossip high (within 3 months after v1); CS-02 more validators medium; CS-04 own TLA+ medium; CS-03 HotStuff low; CS-05 validator set changes or state sync low; CS-06 other application low; CS-07 web dashboard low. | CS-01..CS-07 |
| Q-026 | 2026-12-09 | coordinator | profile r1 | Redaction | On Q-021, the coordinator removed personal content from all `proven/` files (before any commit), also from the text of entry Q-017. | Q-017, Q-021 |
| Q-027 | 2026-12-09 | coordinator | profile r1 | Q-020 detail | The choice of `testing/quick` and Go native fuzzing for property-based tests is a coordinator proposal from PC-13, not an owner answer. The architect confirms it in stage 2. | PC-14, PC-13 |
| Q-028 | 2026-12-09 | coordinator | profile r1 | Liveness gap | Proposal: F-20 also triggers when an honest validator without a crash is behind (missed a decided height because of loss). Reason: F-22 resends only the current height. This goes beyond Q-005; the owner approves it with profile r1. | F-20, F-22, NFR-02, RISK-02 |
| Q-029 | 2026-12-09 | coordinator | profile r1 | Verbatim TZ in Git | `docs/source/tz-bft-consensus.md` added to `.gitignore`; sha256 recorded in the profile. Reason: a push publishes history (Q-021). | PC-16, RISK-06 |
| Q-030 | 2026-12-09 | owner | profile r1 | Personal purpose wording in `proven/` (OQ-24) | "Нейтрализовать" — rewrite the purpose, S-01, S-07 and RISK-05 without personal purposes; meaning and decisions do not change. | Purpose, S-01, S-07, RISK-05 |
| Q-031 | 2026-12-09 | coordinator | profile r1 | Neutral wording | On Q-030, the coordinator rewrote the purpose, S-01, S-07, RISK-05, RISK-06, queue rows and the text of entries Q-017 and Q-021 (before any commit). | Q-017, Q-021, Q-030 |
| Q-032 | 2026-12-09 | owner | profile r1 (sha256 90cc28d7…7febb7) | Approval of the product baseline (OQ-05) | "OQ-05: утверждаю (project.md r1). Все упоминания о том, что проект учебный, всю свзяь с [project name removed on owner instruction] удаляем." — r1 approved. Instruction: remove each statement that the project is a teaching project and each connection to the previous project. | profile r1, r2, PC-08, RISK-06, OQ-23 |
| Q-033 | 2026-12-09 | coordinator | profile r2 | Wording change on Q-032 | Made r2: "teaching" removed from the purpose; PC-08 restated; the previous project references removed from the profile, risks, queue and the text of log entries Q-017, Q-021, Q-026 (before any commit), on the explicit owner instruction. The project name in the owner words of Q-032 is replaced with a marker, on the same instruction. Draft redacted TZ: `docs/source/tz-bft-consensus.public.md`. | profile r2, RAT-01, OQ-23 |
| Q-034 | 2026-12-09 | owner | profile r2 | Repository rename (Q-004) | "Удаленный репозиторий я переименовал в consensus" — the GitHub repository is renamed. Still to do: the local `origin` URL (`git@github.com:Adverax/concensus.git`) and the local folder `concensus`. | PC-12, RISK-07 |
| Q-035 | 2026-12-09 | owner | profile r2 (sha256 ed587db9…96f2b, before this status line) | Ratification batch (OQ-25) | "OQ-25: ratify all" — RAT-01 ratified: the exact text of profile r2 is approved. | RAT-01, profile r2 |
| Q-036 | 2026-12-09 | coordinator | profile r2 | Register reconciliation | Requirement status of profile items changed from proposed/r1 to approved/r2 after Q-032 and Q-035. Not material. | register |
| Q-037 | 2026-12-09 | architect | profile r2 | Stage 2 skeleton check | proven:architect recommends candidate A (deterministic reactive node); proposes contracts C1..C9, threat model T-01..T-27, ADR-0001..ADR-0008, test strategy, tooling, CI, task sequence. Files in `proven/architecture/`. All proposed. | ADR-0001..0008, RISK-11, RISK-12 |
| Q-038 | 2026-12-09 | owner | profile r2 | CI (OQ-26) | "Без CI" — no CI. All checks run locally with make; the delivery policy rule "Without CI" applies (govulncheck and the full e2e at the start of each delivery if older than one day). No README CI badge. | profile §Verification, walking-skeleton |
| Q-039 | 2026-12-09 | owner | ADR-0002, ADR-0004, ADR-0005 r1 | Authority for expensive ADRs (OQ-27) | "Я принимаю" — the owner accepts ADR-0002, ADR-0004 (C3) and ADR-0005 after the adversarial design review, together with ADR-0001 and ADR-0008. | ADR-0002, ADR-0004, ADR-0005 |
| Q-040 | 2026-12-09 | coordinator | architecture r1 | Design review 1 | proven:reviewer: CHANGES_REQUIRED (1 blocker DRV-01 fork through mixed-round certificates, 7 major). Record `proven/architecture/reviews/design-review-1.md`. | ADR-0002, 0004, 0005, 0007, C1..C9 |
| Q-041 | 2026-12-09 | architect | architecture r2 | Repairs of review 1 | 21 findings fixed, DRV-21 rejected (push catch-up), DRV-23 deferred to the invariants task, DRV-14 fixed quick seed rejected (NFR-04 random seeds). Contracts r2 (C10 new), ADR r2, T-28..T-33, RISK-13..15. | design-review-1.md |
| Q-042 | 2026-12-09 | coordinator | architecture r2 | Design review 2 | New proven:reviewer: CHANGES_REQUIRED (4 major R2-01..R2-04, 7 minor, 4 notes). Record `design-review-2.md`. | design-review-2.md |
| Q-043 | 2026-12-09 | coordinator | architecture r3 | Adjudication of review 2 | The coordinator (Opus) applied the reviewer's proposed corrections for R2-01..R2-15 (contracts r3, ADR-0002/0004/0005/0006/0007 r3, ADR-0003 r2, threat model r3). Review 3 with a new reviewer examines the major repairs (delivery policy §7: high-risk design review, material change). | design-review-2.md |
| Q-044 | 2026-12-09 | coordinator | ADR-0003 r2, ADR-0006 r3 | Delegated acceptance | ADR-0003 accepted (delegated), RAT-06. ADR-0006 first accepted (delegated, RAT-07), then withdrawn before the owner saw it: "Evidence in memory only" narrows Q-010 ("keeps"); ADR-0006 goes to the owner (OQ-28). RAT-02..RAT-05 recorded (SAAM weights, F-03/F-06 one task, F-04/F-20 ingress reading, compose loopback reading). | RAT-02..RAT-07 |
| Q-045 | 2026-12-09 | coordinator | profile r3 draft | Profile revision 3 | Draft r3: commit certificate "same round" wording (glossary, F-03, F-20, NFR-01); NFR-04 and NFR-09 without CI; security tooling baseline; test strategy; smoke set; regression steps; deployment and operations section; F-03/F-06 dependency wording; task sequence table. Last approved r2 copy: `proven/history/project-r2.md`. | profile r3 |
| Q-046 | 2026-12-09 | owner | ADR-0005 r6, RISK-16 (OQ-31) | Durability fault model | "согласен с твое рекомендацией: атомарная замена файла" — the WAL segment is written by atomic file replacement (temp file, fsync, rename, directory fsync) for each new intent; guarantee against double signature for process crashes and for power loss, under the external assumption that the disk and OS honor fsync; checked by a sim disk model, not on real hardware. Design review 6 of the append design was stopped; the architect revises ADR-0005/0006 and C5. | ADR-0005, ADR-0006, C2, C5, RISK-16, T-14, T-15 |
| Q-047 | 2026-12-09 | architect | ADR-0005 r7, ADR-0006 r5, contracts r7 | Atomic WAL design (Q-046) | `WriteAtomic` (temp O_EXCL, write, fsync, close, rename, directory fsync) for WAL segments and for one block file per height; whole-file trailer; restart: delete temps, contiguous valid blocks, load and validate segment B+1 (no truncation), `Rewrite`, then re-sign; sim disk model with two crash types and mutants W1–W7, B1, B2. Open for the owner: residual acceptance (OQ-32); named volumes for compose (proposed). | ADR-0005, ADR-0006, C2, C5, T-14, T-15, RISK-16 |
| Q-048 | 2026-12-09 | coordinator | contracts r9, ADR-0005 r9, ADR-0008 r2 | Adjudication of design reviews 6 and 7 | Review 6: blocker R6-01 (restart trusted non-durable block entries) fixed by directory syncs in restart step 1; R6-02 residual named. Review 7: no safety defect; the restart `Rewrite` (Q-047) removed as redundant with the step-1 syncs (R7-01); step-0 height check (R7-02); text and test fixes. ADR-0008 r2: named volumes per node. | ADR-0005, ADR-0006, ADR-0008, C2, C5, T-14, T-15, RISK-16 |
| Q-049 | 2026-12-09 | coordinator | contracts r10, ADR-0005 r10 | Final design verdict | Design review 7 confirmations: revision 10 PASS (`design-review-7c-manifest.txt`); text fix R7-08 after the verdict (no normative change). Owner package: OQ-28 (7 ADRs), OQ-29 (profile r3), OQ-30 (RAT-02..06), OQ-32 (RISK-16 residual). | ADR-0001..0008, profile r3 |
| Q-050 | 2026-12-09 | owner | ADR-0001 r1, ADR-0002 r4, ADR-0004 r4, ADR-0005 r10, ADR-0006 r6, ADR-0007 r4, ADR-0008 r2 | Accept seven ADRs (OQ-28) | "Принять все" — all seven accepted as in `owner-package-manifest.txt`, incl. Evidence in memory only (narrows Q-010; the owner accepted it explicitly), container images golang and scratch, named volumes. | ADR-0001..0008, F-05 |
| Q-051 | 2026-12-09 | owner | profile r3 (sha256 37678424…ee6) | Approve profile r3 (OQ-29) | "Утвердить r3". | profile r3 |
| Q-052 | 2026-12-09 | owner | RAT-02..RAT-06 | Ratification batch (OQ-30) | "Подтвердить все" — RAT-02..RAT-06 ratified; ADR-0003 accepted. | RAT-02..06, ADR-0003 |
| Q-053 | 2026-12-09 | owner | RISK-16 | Residual risk acceptance (OQ-32) | "Принимаю" — residual RISK-16 accepted. | RISK-16, ADR-0005 |
