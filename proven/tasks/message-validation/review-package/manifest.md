# Review package manifest: message-validation (draft by clerk, facts only)

## Identity
- Baseline: 7e2c3c5e92a95ce4e6d533ad2d4e9f31d409ab49
- Candidate code: 943ee54c70da96a15e14a51daab33ecf0f92577c (tree 2f901f89b77b764805265bf4dabc3c6fd913e00e, from `evidence.json`)
- Checkout HEAD when written: 458e883fed76d833be7ed95ef8e02200258cbbe7 (`proven/` records only above the candidate)
- Branch: factory/message-validation
- Diff file: `proven/tasks/message-validation/review-package/diff.patch` (`git diff <base> <candidate> -- . ':!proven'`), 1466 lines.

## Range log (`git log --oneline <base>..<candidate>`)
```
943ee54 node: strict body decode for every frame type at ingress; ingress tests AC-04..AC-10
a4e890f types: strict Tx, BlockRequest and BlockResponse bodies (contracts r14), golden vectors, fuzz targets
d23fc09 proven: message-validation delivery started (factory, base 7e2c3c5)
```

## Changed paths outside `proven/` (`--numstat`, added / removed)
| Added | Removed | Path |
|---|---|---|
| 959 | 0 | internal/node/ingress_test.go |
| 28 | 1 | internal/node/node.go |
| 61 | 2 | internal/types/fuzz_test.go |
| 48 | 0 | internal/types/golden_test.go |
| 115 | 0 | internal/types/messages.go |
| 168 | 0 | internal/types/messages_test.go |
| 4 | 0 | internal/types/testdata/vectors.txt |

Total: 7 files changed, 1383 insertions(+), 3 deletions(-).

## Untracked files outside `proven/`
`git status --short` shows none. (Untracked files exist only under `proven/`: factory records and evidence logs REG.*.log.)

## Accepted interface contract
- Path: `proven/architecture/contracts.md`; sections: "Body layouts (revision 14, task message-validation; ...)" (line 146), C2 Node ingress rule (line 51), C4 Wire format (line 120), with "Encoding clarifications (revision 12)" (line 132) and "Clarifications (revision 13)" (line 142).
- `git log -1 --format=%H -- proven/architecture/contracts.md`: 7e2c3c5e92a95ce4e6d533ad2d4e9f31d409ab49
- Line 3 (Status), verbatim start: "Status: accepted (mandate) — revision 14 = revision 13 plus the exact body layouts of `Tx`, `BlockRequest` and `BlockResponse` (section "Body layouts (revision 14)"); coordinator under the factory mandate (profile r5), task message-validation, RAT-13..RAT-16, 2026-12-10, pending owner ratification." (continues with the revision 13 note.)

## Task contract
- `proven/tasks/message-validation/goal.md`; line 4: "Contract revision: 4"; Status: ready; Approval: mandate r5, issue rule, contract review round 3 (PASS).
- Assumptions A-01..A-04 (RAT-13..RAT-16), pending ratification.

## Related ADRs
- `proven/architecture/adr/ADR-0002-execution-model.md` (Status: accepted, Revision: 4)
- `proven/architecture/adr/ADR-0003-bounded-contexts.md` (Status: accepted, Revision: 2)
- `proven/architecture/adr/ADR-0004-canonical-encoding.md` (Status: accepted, Revision: 4)

## Threat model
- `proven/architecture/threat-model.md`, line 3: "Status: draft revision 9 (after design review 7)". goal.md cites r9. Threats in scope: T-01, T-02, T-03, T-04, T-08, T-09, T-28, T-32, T-33.

## Verification evidence (`proven/tasks/message-validation/evidence.json`; logs in `proven/tasks/message-validation/evidence/`)
Base `7e2c3c5`; candidate commit 943ee54; contract revision 4, approval "mandate r5".
| ID | Kind | Command | Exit | Identity (commit) | Log |
|---|---|---|---|---|---|
| BASE | baseline | go test -race ./... | 0 | d23fc09 | BASE.log |
| BASE.check | baseline | make check | 0 | d23fc09 | BASE.check.log |
| TEST | check | go test -race ./... | 0 | 943ee54 | TEST.log |
| CHECK | check | make check | 0 | 943ee54 | CHECK.log |
| VULN | security | make vuln | 0 | 943ee54 | VULN.log |
| SECRETS | security | make secrets | 0 | 943ee54 | SECRETS.log |
| FUZZ30 | security | make fuzz FUZZTIME=30s | 0 | 943ee54 | FUZZ30.log |
| LINUX | check | make test-linux | 0 | 943ee54 | LINUX.log |
| SMOKE | check | make demo-smoke | 0 | 943ee54 | SMOKE.log |
| VECTORS | check | git diff --numstat 7e2c3c5 HEAD -- internal/types/testdata/vectors.txt | 0 | 943ee54 | VECTORS.log |
| REG.static | full-regression | make check | 0 | 458e883 | REG.static.log |
| REG.vuln | full-regression | make vuln | 0 | 458e883 | REG.vuln.log |
| REG.secrets | full-regression | make secrets | 0 | 458e883 | REG.secrets.log |
| REG.test-race | full-regression | go test -race ./... | 0 | 458e883 | REG.test-race.log |
| REG.test-linux | full-regression | make test-linux | 0 | 458e883 | REG.test-linux.log |
| REG.sim-full | full-regression | make sim-full | 0 | 458e883 | REG.sim-full.log |

Notes (facts): the REG.* items record commit 458e883 (HEAD, docs/proven-only commit above the candidate). `evidence/REG.fuzz-long.log` exists in the directory but `evidence.json` has no item `REG.fuzz-long` at the time of writing (regress in progress).

## Gate result
Command: `/Users/romanmiakotin/go/src/github.com/adverax/proven/checks/bin/proven-check task message-validation --gate review`
Output: `proven-check task message-validation --gate review: PASS (0 fail, 0 warn)`
Exit status: 0

## Pre-review check
Not a review verdict.

### Required checks (goal.md "Verification and regression obligations", AC-03, AC-11)
| Required check | Recorded item on candidate 943ee54 | Result |
|---|---|---|
| `go test -race ./...` (macOS) | TEST | exit 0 |
| `make check` | CHECK | exit 0 |
| `make vuln` | VULN | exit 0 |
| `make secrets` | SECRETS | exit 0 |
| `make fuzz`, 30 s per target between candidates | FUZZ30 | exit 0 |
| `make fuzz FUZZTIME=5m` on the last candidate (AC-03) | REG.fuzz-long (log file present; no item in evidence.json yet) | pending (running) |
| `make test-linux` | LINUX | exit 0 |
| vectors.txt diff only added lines (AC-11) | VECTORS (numstat `4 0`) | exit 0; 4 added, 0 removed |
| Baseline run | BASE, BASE.check | exit 0 (on d23fc09; base 7e2c3c5 differs only in `proven/` per the record) |
| Full regression steps (profile table) | REG.static, REG.vuln, REG.secrets, REG.test-race, REG.test-linux, REG.sim-full recorded exit 0 at 458e883 | partial; remaining steps from `proven-check regress` pending (running) |
| Smoke set | SMOKE (`make demo-smoke`) | exit 0 |
| Regress (`proven-check regress`, whole run) | in progress by another agent | pending (running); results to be added later |

### Acceptance criteria to tests
| AC | Test function(s) found | Note |
|---|---|---|
| AC-01 | internal/types/messages_test.go: TestMessageBodiesRoundTripAndCanonical (line 13); internal/types/golden_test.go: TestGoldenVectors (118), TestGoldenBodyLayoutsByHand (168), TestGoldenVectorsDecode (187) | property test uses `check(t, func(r *rand.Rand) bool` (math/rand/v2), not `testing/quick`; goal oracle names `testing/quick` with printed seed (reviewer to check) |
| AC-02 | internal/types/messages_test.go: TestMessageBodiesReject (85), TestDecodeTxNoAllocationFromLengthPrefix (154) | |
| AC-03 | internal/types/fuzz_test.go: FuzzDecodeTx (85), FuzzDecodeBlockRequest (100), FuzzDecodeBlockResponse (114); existing FuzzDecodeSignBytes, FuzzDecodeFrame, FuzzReadFrame, FuzzDecodeProposal, FuzzDecodeVote, FuzzDecodeHello, FuzzDecodeBlock, FuzzDecodeCommit | 5m run pending (see above) |
| AC-04 | internal/node/ingress_test.go: TestAC04_BadFramesGiveNothingAndGoodFrameStillPasses (297) | |
| AC-05 | TestAC05_UnhandledTypesGiveNoInputAndLogMalformedBodies (347) | |
| AC-06 | TestAC06_BadSignaturesDoNotChangeTheState (511) | |
| AC-07 | TestAC07_SingleBitFlipsGiveNoInput (573) | |
| AC-08 | TestAC08a_VoteOfALowerHeightGivesNoCoreInput (646), TestAC08b_DuplicatesGiveTheSameActions (749) | |
| AC-09 | TestAC09a_TwoValuesForOneSlotKeepOne (839), TestAC09b_BufferKeepsTheFourLowestRounds (853), TestAC09c_VoteOfAFarHeightIsCountedOnly (874), TestAC09d_ReplayOrderIsRoundKindValidator (890) | |
| AC-10 | TestAC10_ProposalFromANonProposerReachesTheCoreAndGivesNoAction (918) | |
| AC-11 | no test function (command-based): TEST, CHECK, LINUX, VECTORS items | covered by recorded items |

Flags: every AC has a test name that matches. Open items: (1) AC-03 5m fuzz run not yet in `evidence.json`; (2) full `proven-check regress` run pending (running); (3) the AC-01 property test generator differs from the `testing/quick` named in goal.md (observation only; not checked further).
