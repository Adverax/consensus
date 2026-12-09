# Design review 1: stage 2 architecture skeleton

Reviewer: proven:reviewer (independent, read-only). Date: 2026-12-09.
Verdict: CHANGES_REQUIRED (1 blocker, 7 major).
Per ADR: ADR-0001 PASS; ADR-0002 CHANGES_REQUIRED (minor); ADR-0003 PASS; ADR-0004 CHANGES_REQUIRED; ADR-0005 CHANGES_REQUIRED; ADR-0006 PASS; ADR-0007 CHANGES_REQUIRED; ADR-0008 PASS.
Limits: no Git identity (untracked files); Algorithm 1 line numbers from memory (approximate).

## Candidate identity (sha256 of the reviewed files)
| File | sha256 |
|---|---|
| architecture/backend-conventions.md | a5681c04c0c0232e6e1deddd43fd639c321a5ca0f84e24074048df542bb0bd76 |
| architecture/contracts.md | c068af9b69fc22ce839420375b3a5a52cc05b207a9caf8bfc5ed12ba3a549ca5 |
| architecture/saam-skeleton.md | ab5000135c5ef94aa42a34dd43aa42048add80cb3e45fe2eb7cf76863251d193 |
| architecture/skeleton.md | 5a548eb5a25df1544b56c4477c8c7b8417d0a9220e6e91fdce41112bc24a9072 |
| architecture/threat-model.md | c7058bcbd6041544930785344e9f43bc08ac4ad52e5bc4d9189f39ad4423d45f |
| ADR-0001 | bb5492427c4c3eeef9c226207ac6e6c947de111bd8f9e0857e131867a27bbab1 |
| ADR-0002 | 95a91849ec2391df10ec390784bdb3e546e874e37ce86478dac0c5c7da3b9364 |
| ADR-0003 | a26bd670015fe05020c1524292860b3ef31e1fbdbf2984c4c50f9e6d057925b1 |
| ADR-0004 | ac4e8c7d409b1a3de1b8051fb51338f757ab1363036e380c0c41e5ebcdb1932a |
| ADR-0005 | 530d202ee547b2334b99f5647a7913e0f087c36e4faadc06946bf73a012a86e9 |
| ADR-0006 | 5046d78b4082070701495387a102d5c011076b65375239810f091fe183050030 |
| ADR-0007 | fce05af305b6b4031046e1f20ec2efe951c9fd37e32fa60fd89d3ae49ba08cc1 |
| ADR-0008 | f73ebde6c28475d3cd069dd7eeda79a25480cddf4c2a80451e26d01e0ff30525 |
| ratification.md | c36fb5d29e528c6b2014f3f7b6fe393e08dde70ac3c1b67e25019a2e29e66f1b |
| risks.md | 3e39b39d21e16acc6ae396c14fefc9843d9884c4051c3f0a60ac19389007d0cd |
| project.md | c1794f3d46b1312b2744a0d2b6cd361d46c629d825ca30e5e24890486ec4daee |

## Findings and dispositions
Disposition: open | fixed (ref) | accepted (owner) | rejected (reason).
| ID | Severity | Location | Finding (short) | Disposition |
|---|---|---|---|---|
| DRV-01 | blocker | T-11, T-12, C1, F-13 Integrity, TZ §6 | Commit certificate rule lacks "same round": mixed-round precommits from a Byzantine sync server give a fork (trace in the review). The TZ Integrity text has the same gap. | fixed (C1 inv. 6, C10 VerifyCommit, T-11, T-12, ADR-0007 r2); profile wording → r3 (owner) |
| DRV-02 | major | C1 Snapshot, C5, ADR-0005 | Snapshot point, effect order Decide → Append → apply → HeightDone, and reconciliation of WAL and block store not defined. | fixed (C1 inv. 5, C2 commit path, C5 crash table, ADR-0005 r2; HeightDone removed) |
| DRV-03 | major | C1 New, C5 | Restart behavior not defined: timeouts after restore, full blocks vs hashes in the snapshot, own proposal body. | fixed (C1 Snapshot full blocks, inv. 8; C5 ProposalBlock; C2 restart) |
| DRV-04 | major | C2 step 4, ADR-0007 | h+1 messages dropped at h: sync at almost each height, double path, latency. | fixed (C2 h+1 buffer, triggers, idempotent commit path) |
| DRV-05 | major | ADR-0007, T-09, T-13 | Consensus during sync and end of a sync attempt not defined; a far-future vote can stall nodes. | fixed (C2 sync attempt; ADR-0007 r2; T-13) |
| DRV-06 | major | C1, KnownVotes | Own signed messages not fed back to the core; S-F3 fails. | fixed (C2 own message to Q; C1 KnownVotes) |
| DRV-07 | major | C3/C4 | No check hash(block) = signed Value. | fixed (C2 ingress step 2; T-33) |
| DRV-08 | major | C3, C4, task sequence | Block hash, header, tx encoding, genesis hash not defined, but wire v1 freezes at task 2. | fixed (C10; ADR-0004 r2; freeze stays at the walking skeleton) |
| DRV-09 | major | ADR-0007, C2 | Liveness depends on unstated conditions: KnownVotes covers all rounds of the height; own proposals of earlier rounds resent; decided nodes reachable by sync. | fixed (ADR-0007 r2 L1–L4 and proof sketch) |
| DRV-10 | minor | T-09, KnownVotes | Unbounded rounds from a Byzantine validator multiply retransmission. | fixed (C2 retransmission bounds, h+1 buffer); residual under NG-06 |
| DRV-11 | minor | C1, threat model | Proposer check (line 22) not stated. | fixed (C1 inv. 3; T-28) |
| DRV-12 | minor | C3 | Round u32 vs ValidRound i32. | fixed (C3 ranges) |
| DRV-13 | minor | C7 | "Decoded values differ" ambiguous for proposals. | fixed (C7 definition) |
| DRV-14 | minor | ADR-0002, conventions | Parallel seeds vs ban of `go` in sim; map order oracle; digest content; package-level state; quick seed. | fixed (ADR-0002 r2, C8); fixed quick seed rejected — NFR-04 says random seeds; quick mode prints and accepts its base seed |
| DRV-15 | minor | TB-1, C4 Hello | Unsigned Hello: a local process can claim an index and capture routing. | fixed (C4 outbound-only send; T-29) |
| DRV-16 | minor | threat model | Evidence flooding, tx relay from any peer, BlockRequest range not covered. | fixed (T-30, T-31, T-32) |
| DRV-17 | minor | saam-skeleton.md | Node hot spot missing; CS-01 impact on Node wrong; weighted counts not shown. | fixed (SAAM Node hot spot, CS-01 row, weighted counts) |
| DRV-18 | minor | skeleton.md, risks.md | Coverage table shows RISK-01/10 low before evidence; missing risks (liveness oracle, WAL/blocks consistency, double path). | fixed (RISK-01/10 stay medium; RISK-13..15 added) |
| DRV-19 | minor | task 1, Q-019 | Walking skeleton has real core code but is not in the owner-review list. | fixed — owner review of the walking skeleton core part; stub core rejected (delivery policy §2 forbids temporary scaffold code) |
| DRV-20 | minor | ADR-0007 | Review should be "required". | fixed (ADR-0007 review required) |
| DRV-21 | note | ADR-0007 | Alternative not considered: answer lower-height messages with the block and commit. | rejected — push catch-up needs a rate limit against replayed old messages; F-20 says fetches; recorded in ADR-0007 alternatives |
| DRV-22 | note | ADR-0006, C5 | WAL growth; durable evidence.log not required; directory fsync. | fixed (C5 segments and DropBelow, directory fsync; ADR-0006 r2 no evidence.log) |
| DRV-23 | note | test strategy | Run length, GST placement, liveness oracle form (F-13 contract). | deferred to the invariants task contract (inputs listed in skeleton.md) |
| DRV-24 | note | PC-13, Q-022, RAT-04/05 | No contradiction found. | no change needed |

Checks for the delivery after repair: DRV-01 replay sim test with a Byzantine sync server; crash points between precommit SignIntent, Decide, Append and HeightDone; S-F3 with one silent node; one Byzantine vote at h+10^9.
