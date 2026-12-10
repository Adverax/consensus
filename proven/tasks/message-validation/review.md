# Adversarial review: message-validation

## Contract review (factory issue rule, input contract 5.4 item 5)

### Round 1
Type: design (contract trace check)
Reviewer/profile and confirmed model: new `proven:reviewer` (Opus by definition), agent abba112d5cdb1d5c3
Contract revision and source identity: goal.md r1 (working tree, uncommitted); contracts.md r14 §Body layouts (first form)
Baseline / candidate identity: `main` abf0f9c (code as at 4a754a4)
Scope and inspected evidence: goal r1; contracts C1–C4, C10, r12, r14; profile r5; threat model T-01..T-04, T-08, T-09, T-28, T-32, T-33; ADR-0004; skeleton.md row 2; readiness.md; Q-056; `internal/node/node.go`, `internal/types/{frame,block}.go`, `fuzz_test.go`, `vectors.txt`, Makefile
Verdict: CHANGES_REQUIRED
Interface contract conformance: r14 is a permitted field-list detail (contracts line 6); no frozen encoding changes.

| Finding ID | Severity | Criterion / invariant | Location and evidence | Counterexample / impact | Smallest remedy | Disposition / verification |
|---|---|---|---|---|---|---|
| MV-C-01 | major | 5.4 item 2; AC must hold for correct behavior | AC-07 full-frame bit flips; C2 step 2 does not check TxsHash or LastCommit | flip in a tx byte passes ingress correctly; AC fails | limit flips to the bits that C2 step 2 checks | fixed in r2; verified round 2 |
| MV-C-02 | minor | 5.4 item 4 records | no RAT rows, no `assumed` rows | status line cites missing rows | add rows | fixed (RAT-13..RAT-16, register); verified round 2 |
| MV-C-03 | minor | 5.4 item 4 reason | A-02 `len` ≥ 1 vs C10 entries of 0 bytes | — | state the deliberate restriction | fixed r2; verified round 2 |
| MV-C-04 | minor | T-08 size check before allocation | no AC | decoder that allocates from the prefix passes | allocation bound in AC-02 | fixed r2; verified round 2 |
| MV-C-05 | minor | falsifiability | `FuzzReadFrame` re-encode with trailing stream bytes | correct reader fails AC-03 | "bytes that it consumed" | fixed r2; verified round 2 |
| MV-C-06 | minor | security negatives | AC-04 had no frame-type confusion | — | add two cases | fixed r2; verified round 2 |
| MV-C-07 | minor | falsifiability | AC-05 passed on current code | — | observable `invalid_message` event | fixed r2; verified round 2 |
| MV-C-08 | minor | falsifiability | AC-09 "works at h+1" | — | recording wrapper, exact results | fixed r2; verified round 2 |
| MV-C-09 | minor | trace | AC-10 on R-02 | — | R-06 from C1 inv. 3, T-28 | fixed r2; verified round 2 |
| MV-C-10 | minor | threat coverage | T-09 sim check owner | — | name the task | fixed r3 (plan §Carried checks, RAT-17); verified round 3 |
| MV-C-11 | note | header | NFR-09 | — | add | fixed r2 |
| MV-C-12 | note → blocker (round 2) | 5.4 item 4; mandate reserved item | A-04 rejected `BlockRequest` height 0; C2 answers each request | a request for 0 got `found` = 0 under r13 and no answer under r14 | select the any-height alternative | fixed r3 (A-04, contracts r14 items 2–3, RAT-16); verified round 3 |
| MV-C-13 | note | consistency | readiness.md "settled"; contracts line 5 stale | — | — | no change: readiness.md is a non-normative sketch; line 5 is a historical note |

### Round 2
Reviewer: new `proven:reviewer` (Opus by definition), agent a063bad664f0d0bb6. Contract: goal r2 (working tree). Verdict: CHANGES_REQUIRED (MV-C-12 blocker; MV-C-10 not resolved).

| Finding ID | Severity | Criterion | Evidence | Remedy | Disposition |
|---|---|---|---|---|---|
| MV-C-14 | minor | C2 order (step 2 before step 6); T-09 | AC-04 and AC-07 did not check h+2 or `SyncDiscards()` | add h+2 and the counter | fixed r3; verified round 3 |
| MV-C-15 | minor | false positive | AC-10 passed if the proposal never reached the core | wrapper + control run | fixed r3; verified round 3 |
| MV-C-16 | minor | C-03 | one golden vector for two `BlockResponse` forms | both forms | fixed r3; verified round 3 |
| MV-C-17 | minor | 5.4 items 5–6 | register said approved before the review | draft status until PASS | fixed r3; verified round 3 |
| MV-C-18 | note | clarity | AC-09 parts | separate runs | fixed r3 |
| MV-C-19 | note | — | `testing/quick` re-encode property mostly vacuous; fuzz carries it | none | no change |

### Round 3
Reviewer: new `proven:reviewer` (Opus by definition), agent aa2313a40155da2ce. Contract: goal r3 (working tree). Verdict: PASS (no blocker, no major). A-04 accepted against item 4 (the restrictive option was a reserved change, so not a permitted option); A-03 accepted against C2.

| Finding ID | Severity | Criterion | Evidence | Remedy | Disposition |
|---|---|---|---|---|---|
| MV-C-20 | minor | 5.4 item 5 | `review.md` not yet written | write it | fixed (this file) |
| MV-C-21 | minor | 5.4 item 4 "easier to change back" | "easy to change" vs golden-vector freeze and the C4 reserved item | correct the wording | fixed r4 (assumptions preamble, A-02) |
| MV-C-22 | minor | consumers | client-api submits transactions; empty `Tx` cannot be sent | add client-api; refuse at submission | fixed r4 (interface contracts, RAT-14) |
| MV-C-23 | note | format | duplicate cell in the A-04 row | remove | fixed r4 |
| MV-C-24 | note | 5.5 type | RAT-17 type `plan` | optional reason | fixed (RAT-17 states the reason) |
| MV-C-25 | note | T-01 S-F4 sim owner | not in §Carried checks | add | fixed r4 (plan.md, RAT-17) |

r4 contains only the round 3 remedies above (wording, a consumer name, a format repair, a carried-check row). No requirement, AC, constraint or assumption selection changed, so the round 3 PASS covers r4 (coordinator check, 2026-12-10).

Residual risks and unverified checks: RISK-01 (determinism of the action-sequence comparisons in AC-06, AC-08); RAT-13..RAT-17 pending owner ratification.

## Last review of the integrated candidate (delivery policy 7)

### Round 1
Reviewer: new `proven:reviewer` (Opus by definition; the driver confirms the model), agent ac5c86dcc4616adff, delivery session 2, 2026-12-10. Inputs: goal r4, contracts r14, ADR-0002 r4, ADR-0003 r2, ADR-0004 r4, threat model r9, backend conventions, `review-package/diff.patch` and `manifest.md`, `evidence.json` with all REG steps. No author rationale given.
Base 7e2c3c5; candidate 943ee54 (tree 2f901f89…). Verdict: PASS (0 blocker, 0 major, 0 minor, 6 notes). Minimality: high (115 product lines in `messages.go`, 28 in `node.go`, no new package or dependency).
Condition of the verdict: the code outside `proven/` at 458e883 and 6818ab0 is the same as 943ee54. Coordinator check: `git diff --stat 943ee54 6818ab0 -- . ':!proven'` and `git diff --stat 943ee54 458e883 -- . ':!proven'` give empty output. The condition holds.

| Finding ID | Severity | Requirement | Location | Evidence and counterexample | Remedy | Disposition |
|---|---|---|---|---|---|---|
| MV-R-01 | note | AC-01, AC-07, AC-08 (`testing/quick`, printed seed) | `internal/types/helpers_test.go:33-55`, `internal/node/ingress_test.go:207-228` | the helpers call `quick.Check` with a config that logs the seed; `QUICK_SEED` repeats a run. Disproves the clerk observation in `manifest.md`. | none | closed, no deviation |
| MV-R-02 | note | R-01 | `internal/types/messages.go:78-82` | `BlockResponseMsg{Found: false}` encodes without `Block` and `Commit`; a Go value with a block and `Found` false encodes as `found` = 0. The wire form stays unique; the contract holds. | optional: reject or document | no change in this task; the producer of `BlockResponse` is block-sync, which sets `Found` from the store result. Recorded for the block-sync contract. |
| MV-R-03 | note | R-02, C2 step 1 | `internal/node/node.go:279-281` | the `default` branch decodes each other type as `Hello`; `DecodeFrame` accepts only types 1..6, so no frame reaches it with another type today | optional: explicit `case` | no change; a new frame type needs a new revision of frozen C4, and that revision changes this switch |
| MV-R-04 | note | AC-01 | `internal/types/golden_test.go:177` | the C10 block and commit parts of `body_block_response_found` come from frozen vector lines 12 and 15; the three other new vectors are hand-written and match r14 | none | closed |
| MV-R-05 | note | AC-11 | `evidence/TEST.log`, `evidence/REG.test-race.log` | macOS `go test -race` results show `(cached)`; the Go cache key covers the sources, so the result is a real earlier pass of the same inputs; fresh `-count=1` runs are in `LINUX` and `REG.test-linux` | optional fresh macOS run | accepted as is: a cached pass is a pass of the same inputs, and the Linux runs are fresh |
| MV-R-06 | note | T-08 | `internal/types/block.go:176-189` via `messages.go:103` | a 4 MiB body with about 1M empty transactions allocates about 24 MiB (slice headers); the path was already open through `Proposal` frames | none in this task | recorded as RISK-19 for the tcp-transport (final MaxFrameSize) and block-sync contracts |

Long checks: all REG steps exit 0 on code 943ee54 before the review started (factory mode, foreground). The verdict is final.
