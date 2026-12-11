# kv-app: reviewer evidence package

Non-normative bookkeeping. Written by the clerk. It is not a review and not an approval.

## 1. Candidate identity

| Item | Value |
|---|---|
| `git rev-parse HEAD` | `7e08bb42ca9be1f287d85b68cd779c57bf4a2717` |
| `git rev-parse cd066c76cd^{tree}` | `cc1750121cf40865792cedd6aaecf90802d6208f` |
| `git rev-parse ad77bca^{tree}` | `dcb0d62c5a2eb7ada668642e221a4d1e48332a12` (differs from the candidate tree only in `proven/`) |
| Candidate in `evidence.json` | commit `cd066c76cd2e19c94f2c91a81283e940230621b9`, tree `cc1750121cf40865792cedd6aaecf90802d6208f` |
| Base | `f6cdeec3ccfca3461545bb2009b4a8dd9b7a7e31` (goal r4, approval `mandate r10`) |

- `git diff --stat ad77bca HEAD -- . ':!proven'`: empty (0 lines). The code at HEAD is identical to the code at ad77bca.
- `git status --short` before the commit of this package: `evidence.json` and `runs.jsonl` modified, the new `REG.*.log` files, this file and the patch untracked, and the untracked driver file `proven/factory/sessions/8f5bf947-49c0-4225-877d-059ea6bb0a2c.json`. At the start of the clerk task, only the driver file was shown.

## 2. Changed paths

`git diff --stat f6cdeec ad77bca` (14 files, 1440 insertions, 29 deletions):

```
 e2e/e2e_test.go                   |  16 ++
 internal/app/kv.go                |  83 +++++++
 internal/app/kv_test.go           | 361 +++++++++++++++++++++++++++++
 internal/app/stub.go              |  13 +-
 internal/app/tx.go                |  76 ++++++
 internal/app/tx_test.go           | 204 ++++++++++++++++
 internal/archtest/kvapp_test.go   |  40 ++++
 internal/node/kvapp_test.go       | 473 ++++++++++++++++++++++++++++++++++++++
 internal/node/node.go             |  40 +++-
 internal/runtime/runtime.go       |   4 +-
 internal/sim/kvapp_test.go        | 102 ++++++++
 internal/sim/sim.go               |   4 +-
 proven/tasks/kv-app/evidence.json |  12 +
 proven/tasks/kv-app/state.md      |  41 ++--
```

## 3. Full diff

`proven/tasks/kv-app/review-diff.patch`: `git diff f6cdeec ad77bca`, 1681 lines.

## 4. Accepted interface contracts

- `proven/architecture/contracts.md`, section "C2 App port (revision 16; owner Q-094; task kv-app)" (line 64). Revision 16. Last commit that changed the file: `f6cdeec`. Status text (line 3): "accepted — revision 16 = revision 15 plus the C2 `App` port change ... the behavior change of the frozen C2 is approved by the owner (Q-094, answer to OQ-48; RISK-26); the exact text and Go form are accepted (mandate) by the coordinator under the factory mandate (profile r10), task kv-app (goal r4), RAT-50 ... pending owner ratification".
- `proven/tasks/kv-app/goal.md` revision 4: A-01 (transaction encoding and limits; RAT-51) and A-02 (state hash form; RAT-52), both issued under the mandate for ratification.

## 5. Verification evidence (`evidence.json`)

Times come from `evidence.json` (`duration_ms`); `runs.jsonl` has 26 lines and the same values.

| ID | Kind | Step | Commit | Exit | duration_ms |
|---|---|---|---|---|---|
| BASE | baseline | | 33a380d (note 1) | 0 | 2070 |
| BASE.check | baseline | | 33a380d | 0 | 551 |
| C.c04 | check | | ad77bca | 0 | 4 |
| C.race | check | | ad77bca | 0 | 73011 |
| C.check | check | | ad77bca | 0 | 727 |
| C.kvtime | check | | ad77bca | 0 | 4699 |
| C.simtime | check | | ad77bca | 0 | 8166 |
| C.sim42a | check | | ad77bca | 0 | 438 |
| C.sim42b | check | | ad77bca | 0 | 250 |
| C.fuzz-tx | security | | ad77bca | 0 | 30563 |
| C.demo | check | | ad77bca | 0 | 8033 |
| C.simfull | check | | ad77bca | 0 | 1655 |
| C.vuln | security | | ad77bca | 0 | 1695 |
| C.secrets | security | | ad77bca | 0 | 505 |
| C.c04-lists | check | | ad77bca | 0 | 1 |
| C.mutants | check | | ad77bca | 0 | 1 |
| REG.static | full-regression | static | 7e08bb4 | 0 | 604 |
| REG.vuln | full-regression | vuln | 7e08bb4 | 0 | 1679 |
| REG.secrets | full-regression | secrets | 7e08bb4 | 0 | 446 |
| REG.test-race | full-regression | test-race | 7e08bb4 | 0 | 70531 |
| REG.test-linux | full-regression | test-linux | 7e08bb4 | 0 | 75131 |
| REG.sim-full | full-regression | sim-full | 7e08bb4 | 0 | 2013 |
| REG.fuzz | full-regression | fuzz | 7e08bb4 | 0 | 459408 |
| REG.demo-smoke | full-regression | demo-smoke | 7e08bb4 | 0 | 9202 |
| REG.compose-smoke | full-regression | compose-smoke | 7e08bb4 | 0 | 8037 |

Logs: `proven/tasks/kv-app/evidence/<ID>.log` (`C.*`, `BASE*`) and `<ID>.<step>.log` is recorded as `REG.<step>.log`. The commands are in `evidence.json`.

### Regress result (Job 1)

`proven-check regress kv-app`, run one step group at a time on HEAD 7e08bb4, no code change during the runs. All 9 steps passed on the first try. No step was run again. Commands: `make check` (static), `make vuln`, `make secrets`, `go test -race ./...` (test-race), `make test-linux`, `make sim-full`, `make fuzz FUZZTIME=30s`, `make demo-smoke`, `make compose-smoke`.

| Step | Result | Wall time |
|---|---|---|
| static | pass, exit 0 | 1 s (604 ms) |
| vuln | pass, exit 0 | 2 s (1679 ms) |
| secrets | pass, exit 0 | 0 s (446 ms) |
| test-race | pass, exit 0 | 71 s (70531 ms) |
| test-linux | pass, exit 0 | 75 s (75131 ms) |
| sim-full | pass, exit 0 | 2 s (2013 ms) |
| fuzz | pass, exit 0 | 459 s (459408 ms) |
| demo-smoke | pass, exit 0 | 9 s (9202 ms) |
| compose-smoke | pass, exit 0 | 8 s (8037 ms) |

The compose-smoke log shows `--- PASS: TestComposeSmoke (7.68s)`.

Notes:
1. BASE and BASE.check ran on 33a380d. The base of the task is f6cdeec. `git diff --stat 33a380d f6cdeec -- . ':!proven'` is empty (only `proven/` differs).
2. The `C.*` items ran on ad77bca; the `REG.*` items ran on 7e08bb4. The code of the two commits is identical (section 1).
3. `C.c04`, `C.c04-lists` and `C.mutants` record the output of earlier work (`bin/kvapp-c04/*.txt`, `bin/kvapp-mut/M1..M11.txt`) with `cat` or `diff`. The clerk did not run the base build or the mutants again and did not read their lists.

## 6. Pre-review check

`proven-check task kv-app --gate review`: `proven-check task kv-app --gate review: PASS (0 fail, 0 warn)`, exit 0. It ran after the Job 1 regress items were recorded and before this file was written.

### Mapping of AC to recorded items and test names (grep of the candidate files)

| AC | Recorded item or test name | Found |
|---|---|---|
| AC-01 | `TestAC01_DecodeTable`, `TestAC01_EncodeRefusesOutOfLimits` (internal/app/tx_test.go) | yes |
| AC-02 | `TestAC02_RoundTripAndBitFlips` (internal/app/tx_test.go) | yes |
| AC-03 | `TestAC03_ExecuteLists` (internal/app/kv_test.go) | yes |
| AC-04 | `TestAC04_ExecuteDeterministicAndPure` (internal/app/kv_test.go) | yes |
| AC-05 | `TestAC05_StateHash` (internal/app/kv_test.go) | yes |
| AC-06 | `TestAC06_ExecuteThenApply` (internal/app/kv_test.go) | yes |
| AC-07 | `TestKV_AC07a_ProposalCarriesTheExecuteHash`, `TestKV_AC07b_AC11b_ReplayThenPropose` (internal/node/kvapp_test.go) | yes |
| AC-08 | `TestKV_AC08_ValidExecutesTheBlock` (internal/node/kvapp_test.go) | yes |
| AC-09 | `TestKV_AC09_ThreeNodesAgree` (internal/node/kvapp_test.go) | yes |
| AC-10 a | `C.sim42a`, `C.sim42b` (same log hash 20fe8f14...), `C.simfull`, `REG.sim-full` | yes |
| AC-10 b | `TestKV_AC10b_EmptyStateHashInHappyRuns` (internal/sim/kvapp_test.go); `C.simtime` | yes |
| AC-10 c | `C.c04`, `C.c04-lists` | yes |
| AC-11 | `TestKV_AC11a_EmptyStore`, `TestKV_AC07b_AC11b_ReplayThenPropose`, `TestKV_AC11c_ReplayFailureStopsTheStart` (internal/node/kvapp_test.go) | yes |
| AC-12 | `TestKV_AC12_RestartAfterCommits` (internal/sim/kvapp_test.go); `C.simtime` | yes |
| AC-13 | `FuzzDecodeTx` (internal/app/tx_test.go); `C.fuzz-tx`; `REG.fuzz` | yes |
| AC-14 | `TestKVApp_NoStubInProductWiring` (internal/archtest/kvapp_test.go); the `state_hash` assertion in `TestDemoSmoke` (e2e/e2e_test.go); `C.demo`, `REG.demo-smoke` | yes |
| AC-15 | `TestAC15_Get` (internal/app/kv_test.go) | yes |
| AC-16 | `REG.*` (9 steps) | yes |
| AC-17 | `C.mutants` | yes |

Missing ACs: none. Limit of this check: the clerk checked that the names and the items exist. It did not read the test assertions and did not judge the test oracles.

Test count note: `TestAC0x` and `TestKV_*` functions from the grep above are the ones that exist; the clerk did not run them again outside the recorded runs.

## 7. Anomalies

- None in the regress runs.
- The driver file `proven/factory/sessions/8f5bf947-49c0-4225-877d-059ea6bb0a2c.json` stays untracked and is not in the commit.
- `review-diff.patch` contains the `proven/tasks/kv-app/state.md` and `evidence.json` changes of the range as well as the code.
