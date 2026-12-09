# Threat model: consensus

Status: draft (waits for the adversarial design review)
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
| T-04 | TB-1 | tampering | Replay of old or duplicate messages | Lower heights discarded; one vote per validator per (H, R, type) | Property test: a duplicate input gives the same actions as one input | open |
| T-05 | TB-1 | tampering/repudiation | Equivocation by a Byzantine validator | Core counts the first vote only; detector makes Evidence | S-F2 sim; vote set unit tests | open |
| T-06 | TB-5 | repudiation | Validator denies its double vote | Evidence verifiable offline (C7) | CLI test: real Evidence passes | open |
| T-07 | TB-5 | spoofing/tampering | Forged Evidence frames an honest validator | Verifier needs two valid signatures, same validator/H/R/kind, different decoded values | Negative CLI cases; fuzz Evidence decoder | open |
| T-08 | TB-1/2/3/5 | denial of service | Malformed input: large length prefix, truncated data, trailing bytes | Size check before allocation; strict canonical decode; no panic | Fuzz target per decoder; property: decode(encode(x)) = x, unique canonical encoding | open |
| T-09 | TB-1 | denial of service | Messages with very high round or height | Higher heights only trigger sync (one request at a time); one message per validator per (H, R, type). Wider DoS: NG-06 | Unit tests for the ingress rule and one outstanding request | open |
| T-10 | TB-1 | tampering | Proposer sends different blocks (S-F1) | Algorithm 1 locks | S-F1 sim with Agreement invariant | open |
| T-11 | TB-1 | tampering | Invalid block proposal | `Valid()` checks chain and application; honest validator prevotes nil | Unit tests; sim with an invalid-proposal Byzantine variant | open |
| T-12 | TB-2 | spoofing/tampering | Forged sync block: weak commit, wrong height, broken link | 2f+1 distinct valid precommits for that height and hash; previous-hash link; state hash after execution | Negative unit tests (2f signatures, duplicate signer, non-validator signer, wrong height, wrong hash); fuzz BlockResponse | open |
| T-13 | TB-2 | denial of service | Byzantine peer stalls sync | Request timeout through the Timers port; rotate to the next validator | Sim: sync peer never replies; node catches up from a different peer | open |
| T-14 | TB-3 | tampering | Torn write at a crash | CRC framing; truncate only the torn tail (C5) | Sim disk: crash at each write offset | open |
| T-15 | TB-3 / A2 | tampering | Double signature after a crash (RISK-10) | C5 sign order (ADR-0005) | Sim crash at each effect boundary, then restart; invariant: no honest equivocation | open |
| T-16 | TB-3 | tampering | Lock lost after a restart | Snapshot in SignIntent (ADR-0005) | Crash after a precommit, restart: lock restored, next prevote obeys it (counterexample DR-2) | open |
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

## Change history
- 2026-12-09 — draft from the stage 2 skeleton check of proven:architect.
