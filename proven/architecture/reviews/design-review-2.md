# Design review 2: stage 2 architecture skeleton (repairs of review 1)

Reviewer: proven:reviewer (independent, read-only; new instance). Date: 2026-12-09.
Verdict: CHANGES_REQUIRED (4 major, 7 minor, 4 notes). Round-1 findings: all resolved except DRV-09 and DRV-14 (see R2-01, R2-03, R2-11). DRV-21 rejection and DRV-14 partial rejection accepted by the reviewer; DRV-23 deferral accepted.
Per ADR: ADR-0001 PASS; ADR-0002 CHANGES_REQUIRED (minor R2-11); ADR-0003 PASS (note R2-11); ADR-0004 CHANGES_REQUIRED (R2-01, R2-02, R2-09); ADR-0005 CHANGES_REQUIRED (R2-04, R2-05, R2-10); ADR-0006 CHANGES_REQUIRED (R2-10); ADR-0007 CHANGES_REQUIRED (R2-01, R2-03, R2-06, R2-15); ADR-0008 PASS.
Limit: the reviewer had no hashes; the coordinator recorded them below after the review, from the preserved copy `design-review-2-candidate/`, which did not change between the review and the copy.

## Candidate identity (sha256; copy in `design-review-2-candidate/`)
| File | sha256 |
|---|---|
| contracts.md | 3f16401df133edf9c9d43d889188acd3232e49fdec26857dde69a0b345a4ac67 |
| skeleton.md | 3a5bfc137631979850b3bb33f4162d46d69ece73bd48ee0cc8f5b85258e0b4b0 |
| saam-skeleton.md | b2822e50e98efc952b3fa2a665bb22d33f202a89cbc45500be67444aeda70128 |
| threat-model.md | ac588888cc2ea1886509f5b5100548ab2f22753017b8c8b75a49c5f36a528f91 |
| backend-conventions.md | a5681c04c0c0232e6e1deddd43fd639c321a5ca0f84e24074048df542bb0bd76 |
| risks.md | 09b77b17b75b35abce64b4663fabf52253679bdbbdc68e2b22988f313a03f299 |
| ADR-0001 | bb5492427c4c3eeef9c226207ac6e6c947de111bd8f9e0857e131867a27bbab1 |
| ADR-0002 | cb0d9ee5745f19d8a89250605f1f3f124596caa4c79a3803e3a94c91213d9897 |
| ADR-0003 | a26bd670015fe05020c1524292860b3ef31e1fbdbf2984c4c50f9e6d057925b1 |
| ADR-0004 | 7cb25ea0dcf7089092a73b7d8bda861d01b154bcc7f95ff13779a4df87ef0024 |
| ADR-0005 | f2f6758afcd49b400b0a66e057b50dc1a2f1a92cf51a85cd4aaa56e3df0f6d33 |
| ADR-0006 | 37fa48f8107ce8ce46c389db234ef7bb8845b6d36f7d8c51d86252fd2cf9b16e |
| ADR-0007 | 89e63b7e16ef13a52857446efb29cc3d1e87253e842e9813150facdc08f517ea |
| ADR-0008 | f73ebde6c28475d3cd069dd7eeda79a25480cddf4c2a80451e26d01e0ff30525 |

## Findings and dispositions
The coordinator (Opus) adjudicated each finding and applied the reviewer's proposed correction (contracts r3, ADRs r3). Correction of an earlier note in this file: the two-round limit of delivery policy §3 does not apply to the design review of high risk (§7), and §7 requires a new reviewer for material changes. Thus review 3 (new reviewer) examines the repairs of R2-01..R2-04 before acceptance. The listed checks become mandatory tests of the named tasks.
| ID | Severity | Finding (short) | Disposition |
|---|---|---|---|
| R2-01 | major | BlockResponse cannot go back over TCP (receive-only inbound, no sender identity); impostor responses can end attempts | fixed: C2 `OnMessage(from, conn, frame)`; reply on the request connection; requester accepts only on its outbound connection to the asked peer; C4 exception; T-29 test; ADR-0007 r3 |
| R2-02 | major | VerifyCommit hash source not stated; body not bound to header; height-1 LastCommit undefined | fixed: C2 `VerifyCommit(…, hash(block), commit)`; C10 `Valid` checks TxsHash, LastCommitHash, LastCommit of H−1 against PrevHash; empty height-1 encoding; T-12 tests |
| R2-03 | major | Node stalls after one failed sync attempt (SyncDelay not restarted) | fixed: each authenticated h+1 message starts SyncDelay; failed attempt restarts it while the buffer is not empty; stall sim test |
| R2-04 | major | Restart does not open segment B+1; Open may truncate restored records | fixed: C2 restart step 2; C5 Open semantics; crash rows |
| R2-05 | minor | Sign guard refuses restart re-signature | fixed: C5 guard rule (1); refusal behavior |
| R2-06 | minor | h+1 messages bypass the Evidence detector | fixed: C2 ingress step 5 |
| R2-07 | minor | Old-height messages in Q reach the core | fixed: C1 inv. 10; own messages to the back of Q |
| R2-08 | minor | StartHeight for an undecided core | fixed: C1 inv. 11 |
| R2-09 | minor | Unused `Proposer` header field | fixed: field removed from C10 |
| R2-10 | minor | No recovery rule for torn `blocks.log` | fixed: C5 recovery and crash rows; ADR-0006 r3 |
| R2-11 | minor | Determinism ban list incomplete; documents disagree | fixed: ADR-0002 r3 ban list; backend-conventions aligned; ADR-0003 packages |
| R2-12 | note | Stored commits can differ; hash agreement holds | recorded: C10 note; invariants contract inputs |
| R2-13 | note | Core must store future-round messages of the current height | recorded: C1 inv. 12 |
| R2-14 | note | Restore at prevote schedules timeoutPrevote at once | recorded: C1 inv. 13; spec-map task |
| R2-15 | note | Stale request timeout can move the current attempt | fixed: attempt ID and height in the timer event |

Mandatory checks in the tasks: R2-03 stall sim; R2-02 forged sync block with a real commit; R2-04 double crash; R2-05 multi-round re-signature; R2-06 equivocation through the h+1 buffer; R2-01 impostor inbound connection over TCP. Review 3 examines contract revision 3 before acceptance.
