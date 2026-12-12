# Review evidence manifest: tcp-transport

Draft by the clerk. Facts only.

## Identity

- Candidate code commit: 6ef2295bd940f4090b60d1c75c5b8227d8cdf693
- Candidate tree (`git rev-parse 6ef2295^{tree}`): 94df47606b6729828f788554666341be267d8953
- Base: 8621673 (code identical to 9983be4)
- HEAD at the time of packaging: a1fae41c9bb5d9a591e9248ea3e581854f815456 (only `proven/` commits after the candidate; `git diff --stat 6ef2295 HEAD -- . ':!proven'` is empty)

## Changed paths (`git diff --name-status 8621673 6ef2295`)

    M	internal/transport/transport.go
    A	internal/transport/tt_test.go
    M	internal/types/frame.go
    A	internal/types/tt_frame_test.go
    M	proven/architecture/contracts.md
    A	proven/tasks/tcp-transport/evidence.json
    M	proven/tasks/tcp-transport/state.md

## Patches

| File | Command | Lines |
|---|---|---|
| diff-code.patch | `git diff 8621673 6ef2295 -- internal/transport/transport.go internal/types/frame.go` | 451 |
| diff-tests.patch | `git diff 8621673 6ef2295 -- internal/transport/tt_test.go internal/types/tt_frame_test.go` | 693 |
| diff-contracts.patch | `git diff 8621673 HEAD -- proven/architecture/contracts.md` | 22 |

## Untracked files in scope

`git status --short -- internal e2e cmd`: no output (none).

## Items of evidence.json

Durations are from `runs.jsonl` (ms). The "commit" column is the commit that the record names. Items on a1fae41 ran with HEAD a1fae41; the code of a1fae41 equals the code of 6ef2295.

| id | kind | step | commit | exit | duration_ms |
|---|---|---|---|---|---|
| BASE-test-race | baseline | | b741925a3a1a222b1200a735401beb86873b8eae | 0 | |
| CAND-test-race | check | | 6ef2295bd940f4090b60d1c75c5b8227d8cdf693 | 0 | |
| CAND-check | check | | 6ef2295bd940f4090b60d1c75c5b8227d8cdf693 | 0 | |
| AC09-digest-compare | check | | 6ef2295bd940f4090b60d1c75c5b8227d8cdf693 | 0 | |
| AC09-time-cand | check | | 6ef2295bd940f4090b60d1c75c5b8227d8cdf693 | 0 | |
| REG.static | full-regression | static | a1fae41c9bb5d9a591e9248ea3e581854f815456 | 0 | 1926 |
| REG.vuln | full-regression | vuln | a1fae41c9bb5d9a591e9248ea3e581854f815456 | 0 | 2448 |
| REG.secrets | full-regression | secrets | a1fae41c9bb5d9a591e9248ea3e581854f815456 | 0 | 6755 |
| REG.test-race | full-regression | test-race | a1fae41c9bb5d9a591e9248ea3e581854f815456 | 0 | 235212 |
| REG.test-linux | full-regression | test-linux | a1fae41c9bb5d9a591e9248ea3e581854f815456 | 0 | 252739 |
| REG.sim-full | full-regression | sim-full | a1fae41c9bb5d9a591e9248ea3e581854f815456 | 0 | 3656 |
| REG.fuzz | full-regression | fuzz | a1fae41c9bb5d9a591e9248ea3e581854f815456 | 0 | 566178 |
| REG.demo-smoke | full-regression | demo-smoke | a1fae41c9bb5d9a591e9248ea3e581854f815456 | 0 | 15862 |
| REG.compose-smoke | full-regression | compose-smoke | a1fae41c9bb5d9a591e9248ea3e581854f815456 | 0 | 18326 |
