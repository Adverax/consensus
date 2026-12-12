# Threat model: consensus

Status: draft revision 12 (revision 12: T-13, T-32 residual text, task block-sync, RAT-128; revision 9 after design review 7; revision 10: T-04, T-05, T-09 mitigation text after C1 r17, task vote-conflicts, RAT-71; revision 11: T-08 TCP mitigation and test text, task tcp-transport, RAT-116)
Date: 2026-12-09
Profile revision / architecture baseline: r2 / `proven/architecture/skeleton.md`, ADR-0001..ADR-0008 (proposed)
Security level and lists: OWASP ASVS not applicable (Q-022). STRIDE items below replace it. Applicable OWASP API Security Top 10 items: API4 (resource consumption, limited to decoder bounds; NG-06) and API8 (misconfiguration of the bind address).

## Assets
| Asset | Sensitivity | Owner | Related data/legal entries |
|---|---|---|---|
| A1 Validator private keys (test keys) | high in the model, no real value | node operator (demo user) | PC-07 |
| A2 WAL, sign guard, snapshot | high (safety) | node | F-09 |
| A3 Block store and commit certificates | high (integrity) | node | F-03, F-06 |
| A4 Agreement of honest validators | high | protocol | NFR-01 |
| A5 KV state | low | node | F-07 |
| A6 Evidence | medium | node | F-05 |
| A7 Public repository content: secrets, verbatim TZ, local paths | medium | owner | PC-16, Q-021 |
| A8 Node binaries (no attack code in the honest node) | medium | project | F-12 |

## Trust boundaries and untrusted inputs
| Boundary | Components on each side | Untrusted inputs crossing it | Interface contract |
|---|---|---|---|
| TB-1 | Peers (TCP or sim) → node | Frames from up to f Byzantine validators or any local process | contracts C3, C4 |
| TB-2 | Block sync peer → syncing node | BlockResponse | C4 |
| TB-3 | Disk → node at start | WAL, block store, key file | C5, C9 |
| TB-4 | HTTP client or browser on the local host → node | Requests | C6 |
| TB-5 | Evidence file → offline verifier | Evidence JSON | C7 |
| TB-6 | Genesis and config → node | Files | C9 |
| TB-7 | Tools and CI → repository | Tool binaries, actions | security tooling baseline |
| TB-8 | Byzantine code → product binaries | Build graph | ADR-0003 |

## Threats
| ID | Boundary / asset | STRIDE | Threat and abuse case | Mitigation (ADR/contract) | Verifying test or check | Status |
|---|---|---|---|---|---|---|
| T-01 | TB-1 | spoofing | Message claims validator i with a bad signature or an unknown index | ed25519 check with the genesis key; reject unknown index (C2 ingress) | Unit tests; S-F4 sim: the honest core gets no input from bad messages | open |
| T-02 | TB-1 | tampering | Bits change in transit | Signature covers all fields (C3) | Property test: each single-bit flip of sign bytes or signature fails verification | open |
| T-03 | TB-1 | spoofing/tampering | Replay of a signature as a different kind or chain | Domain string, kind and chain ID in C3 | Unit test: replay as a different kind or chain is rejected | open |
| T-04 | TB-1 | tampering | Replay of old or duplicate messages | Lower heights discarded; one stored vote per validator per (H, R, type, value); an identical input again gives no action (C1 r17 inv. 4 (a)) | Property test: a duplicate input gives the same actions as one input | open |
| T-05 | TB-1 | tampering/repudiation | Equivocation by a Byzantine validator | Core stores a second vote of a validator with another value only when f+1 other validators vote for that value; the vote counts only for its value, and each count counts a validator once; storage ≤ 1 + ⌊(n−1)/(f+1)⌋ votes per validator per (H, R, kind) (C1 r17 inv. 4); safety from quorum intersection (≥ 1 honest validator in two quorums); detector makes Evidence | S-F2 sim; vote set unit tests (vote-conflicts AC-01..AC-08); the RISK-24 schedule decides (vote-conflicts AC-06) | open |
| T-06 | TB-5 | repudiation | Validator denies its double vote | Evidence verifiable offline (C7) | CLI test: real Evidence passes | open |
| T-07 | TB-5 | spoofing/tampering | Forged Evidence frames an honest validator | Verifier needs two valid signatures, same validator/H/R/kind, different decoded values | Negative CLI cases; fuzz Evidence decoder | open |
| T-08 | TB-1/2/3/5 | denial of service | Malformed input: large length prefix, truncated data, trailing bytes | Size check before allocation; strict canonical decode; no panic. TB-1 TCP (tcp-transport): MaxFrameSize 2 MiB (C4 r20), an oversize header closes the connection; inbound connection limit 2 × (n − 1), a connection above it is closed before a read; received-frame bound 32 MiB, reserved before the allocation; frame body read deadline 5 s, the reservation is released on timeout (RAT-115). Residual: RISK-34 | Fuzz target per decoder; property: decode(encode(x)) = x, unique canonical encoding. tcp-transport tests AC-01..AC-03, `TestTT_S1_01`, `TestTT_S1_03`, `TestTT_S1_03b`, with killed mutants T1–T4, T9–T13, T10a, T10b | open |
| T-09 | TB-1 | denial of service | Messages with very high round or height | Retransmission sends votes of others only for rounds ≤ the own round. The h+1 buffer keeps ≤ 1 per (validator, R, kind) and ≤ M rounds per validator. Height ≥ h+2 only triggers sync; one attempt at a time; consensus continues. Core memory for future rounds of the current height: residual under NG-06; per (validator, R, kind) at most 1 + ⌊(n−1)/(f+1)⌋ stored votes (C1 r17 inv. 4 (d)). | Unit tests for the ingress rule and buffer limits; sim with a vote at h+10^9 | open |
| T-10 | TB-1 | tampering | Proposer sends different blocks (S-F1) | Algorithm 1 locks | S-F1 sim with Agreement invariant | open |
| T-11 | TB-1 | tampering | Invalid block proposal | `Valid()`: header fields, PrevHash, `VerifyCommit` of LastCommit for block H−1, TxsHash, StateHash after execution, application rules | Unit tests per field; sim with an invalid-proposal variant | open |
| T-12 | TB-2 | spoofing/tampering | Forged sync block, also a mixed-round certificate (DRV-01) | `VerifyCommit` (C10: same H, R and hash; distinct ascending indexes; 2f+1); PrevHash link; `Valid()` | Negative unit tests (2f signatures, duplicate signer, non-validator, wrong height, mixed rounds, wrong hash); DRV-01 trace replay in the sim; fuzz BlockResponse; a block whose hash differs from `commit.blockHash`; a body that differs from the header hashes (R2-02) | open |
| T-13 | TB-2 | denial of service | A Byzantine peer stalls the sync or makes it loop | Timeout per request; rotation; the attempt ends after one full rotation; consensus continues. A Byzantine h+1 message in the buffer can repeat failed attempts once per SyncDelay; bounded load under NG-06 (R3-10). Residual (r12, block-sync BS-S1-05): a far-future vote signed by a Byzantine validator, replayed by any process with a valid Hello, starts trigger (a) attempts with no delay; each attempt sends n − 1 requests and writes about n + 1 log lines, with no rate bound (NG-06; RISK-34); no safety effect | Sim: silent sync peer; far-future trigger from a Byzantine node | open |
| T-14 | TB-3 | tampering | Torn or partial file after a process crash or a power loss | Atomic file replacement (C5 `WriteAtomic`): final names hold only complete, fsynced files; temps deleted at restart; any damage of a final file refuses the start (no truncation); whole-file trailer CRC and count (ADR-0005 r9, ADR-0006 r6) | Sim disk: PC and PL at each operation boundary of `WriteAtomic`; restart succeeds with the previous or the new version. Mutants: no temp fsync before rename (W2); write in place (W3); no `WriteAtomic` step 1, no `O_EXCL` and no `CleanTemps` — a leftover longer temp then gives trailing bytes and `Load` refuses (W5, R6-03); no trailer check, file with the trailer removed and all records and the Snap kept (W7, R7-04); block `Height()` = number of files, with a gap (B2) | open |
| T-15 | TB-3 / A2 | tampering | Double signature after a crash or a power loss (RISK-10) | Guard before `Persist`; intents recorded at pass; rule order; sign only after the directory fsync; fail-stop on each sign-path I/O error; guard state loaded at restart; restart syncs `blocks/` and `wal/` before any read and before re-signature; height check in step 0 (ADR-0005 r9) | With a test-double core that emits the needed conflicting actions, and pinned or fully enumerated subsets of unsynced directory operations, each test has its own mutant and must fail on it: (a) refused conflicting intent, crash, restart: no record, no second signature — mutant: guard after `Persist`; (b) `Sync` error on the temp of A, then conflicting A′: node stops — mutant: ignore the error, or `Sync` again on the same file (model returns nil without durability) (W4); (c) conflicting intent after restart at a loaded (H, R, step): refused — mutant: guard without loaded state; (d) PL after `Rename`, before directory `Sync` — mutant: sign before the directory fsync (W1); (e) PC after `Rename`, restart re-signs, then PL — mutant: no `wal/` sync in restart step 1 (W6, R7-01); (f) PL after the block `Rename`, before directory `Sync` — mutant: `DropBelow` before `Append` returns (B1); (g) PC after the block `Rename`, restart, then PL at each later boundary (before and after the first h+1 `Persist`; subset: keep the `wal/` unlink, drop the `blocks/` rename) — no equivocation, start succeeds — mutant: no `blocks/` directory sync at restart (R6-01) | open |
| T-16 | TB-3 | tampering | Lock, valid value or own proposal lost after a restart | Snapshot with full blocks; ProposalBlock in the intent record; segment Snap (ADR-0005) | Crash after a precommit and after a proposal: restored state equal; resent proposal identical | open |
| T-17 | TB-3 | information disclosure | Key disclosure | Mode 0600; keys never logged or committed; keys generated at demo start | Log redaction test; gitleaks | open |
| T-18 | TB-4 | spoofing/elevation | Remote access to the API | Default bind 127.0.0.1; compose publishes `127.0.0.1:` only | Config test; demo-smoke checks compose port lines | open |
| T-19 | TB-4 | spoofing | CSRF or DNS rebinding from a local browser | Require JSON content type; reject non-loopback Host; no CORS headers | httptest: form POST gives 415; foreign Host gives 421 | open |
| T-20 | TB-4 | denial of service | Large bodies, slow clients | `http.MaxBytesReader`; server timeouts | httptest: large body gives 413 | open |
| T-21 | TB-4 | tampering | Malformed JSON or transaction | Strict decode (`DisallowUnknownFields`); size limit | Fuzz transaction decoder; table tests | open |
| T-22 | TB-4 | information disclosure | API leaks key material | Responses contain public data only | Tests with a fixed response field set | open |
| T-23 | TB-6 | tampering | Genesis differs between nodes | Genesis hash in Hello; mismatch refuses the peer; check n = 3f+1 | Config validation tests; TCP integration test with a mismatch | open |
| T-24 | TB-7 | tampering | Compromised tool or CI action | Tool versions pinned; actions pinned by commit SHA; `permissions: contents: read`; no product dependencies | Stdlib guard; workflow review | open |
| T-25 | TB-7 | information disclosure | Secret or verbatim TZ pushed | `.gitignore`; gitleaks on history | gitleaks history scan; coordinator Git checks before the first push | open |
| T-26 | TB-7 | information disclosure | IDE files leak local paths | `.idea/` in `.gitignore` | `git ls-files .idea` gives no output | mitigated (2026-12-09, `.gitignore`) |
| T-27 | TB-8 | elevation of privilege | Attack modes go into the honest node binary | `internal/byzantine` imported only by the sim and `cmd/byznode` | Architecture test: `go list -deps ./cmd/node` does not contain `internal/byzantine` | open |
| T-28 | TB-1 | spoofing | A validator that is not the proposer sends a signed proposal | The core accepts a proposal only from proposer(H, R) (C1) | Unit test: proposal ignored, no action | open |
| T-29 | TB-1 | spoofing/denial of service | A local process sends Hello with a claimed index and captures routing | Send only on outbound connections to the genesis `p2p_addr`; inbound connections receive-only, except a BlockResponse to a BlockRequest on the same connection (only public stored data goes out; amplification under NG-06) (C4) | TCP integration test: an impostor inbound connection gets no frames except a BlockResponse to its own BlockRequest; a BlockResponse injected on an impostor inbound connection does not move the sync attempt (R2-01, R3-05) | open |
| T-30 | TB-1 | denial of service | Evidence flood from many conflicting messages | ≤ 1 Evidence per (validator, H, R, kind) (C7) | Unit test: N conflicting votes give one Evidence | open |
| T-31 | TB-1 | tampering/denial of service | Any peer process injects or loops transactions | No relay of relayed transactions; dedupe by hash; mempool size and count limits; wider DoS under NG-06 | Unit tests: relayed tx not relayed again; full mempool rejects new tx | open |
| T-32 | TB-2 | denial of service | A large BlockRequest range for amplification | One height per request, one block per response (C4). Residual (r12, block-sync BS-S1-04): each `BlockRequest` from any process with a valid Hello costs one block load and one encode (up to about 1.2 MB) on the node loop, also when `Reply` then drops the answer on a full reply queue; reply memory ≤ (L + n − 1) × 5 × MaxFrameSize; CPU and I/O have no rate bound (NG-06; RISK-34); no safety effect | Decoder rejects other forms; unit test | open |
| T-33 | TB-1 | tampering | The proposal block does not match the signed hash | Ingress discards it; it is not Evidence (C2) | Unit test: no core input, no Evidence | open |

## Change history
- 2026-12-09 — draft from the stage 2 skeleton check of proven:architect.
- 2026-12-09 — revision 2 after design review 1 (DRV-01, 07, 09–11, 15, 16): T-09, T-11, T-12, T-13, T-15, T-16 changed; T-28..T-33 added.
- 2026-12-09 — revision 3 after design review 2: T-12 and T-29 test cases extended (R2-01, R2-02).
- 2026-12-09 — revision 4 after design review 3: T-13, T-15, T-29 (R3-02, R3-05, R3-10).
- 2026-12-09 — revision 5 after design review 4: T-15 (R4-01, R4-05).
- 2026-12-09 — revision 6 after design review 5: T-15 (R5-01, R5-04).
- 2026-12-09 — revision 7: T-14 and T-15 for atomic file replacement (Q-046).
- 2026-12-09 — revision 8 after design review 6: T-14 (W5), T-15 (test-double core, pinned subsets, case g).
- 2026-12-09 — revision 9 after design review 7: T-14 (W7), T-15 (W6, step 0), T-16 wording.
- 2026-12-11 — revision 10: T-04, T-05, T-09 mitigation text after C1 r17 (owner Q-089; RISK-24); task vote-conflicts; accepted (mandate) RAT-71, pending ratification.
- 2026-12-12 — revision 11: T-08 mitigation and test text for the TB-1 TCP limits that task tcp-transport delivered (A-01..A-03, RAT-115); no new threat, boundary or asset; review round 2 TT-S2-01; accepted (mandate) RAT-116, pending ratification.
- 2026-12-12 — revision 12: T-13 and T-32 residual text for the denial-of-service cost that task block-sync found in code review round 1 (BS-S1-04, BS-S1-05); no new threat, boundary or asset; no mitigation change (NG-06); accepted (mandate) RAT-128, pending ratification.
