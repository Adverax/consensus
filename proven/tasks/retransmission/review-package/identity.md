# Identity: retransmission review package

## Commits

- Base: e38a52da04ca5c94bd0858009e61e70385343504
- Candidate (code): a254fe281668a3b93e218a6eec42e4167f5e91db
- Candidate tree: 6de2ddd77fb687b82dc82b36e22764378fb33774
- HEAD during the regression run: 79d06cb2694d8f813417abf837b2e00d15f80fa5 (`git diff --stat a254fe2 HEAD -- . ':!proven'` is empty)

## Contract

- Task contract: `proven/tasks/retransmission/goal.md`, revision 5 (approval in evidence.json: "mandate r10, issue rule, contract review round 4").
- `proven/architecture/contracts.md` blob hash at a254fe2: 67a48fb8f87886ee5fbba1dfb276b2a74bc18d8a
- `proven/architecture/contracts.md` blob hash at e38a52d: 67a48fb8f87886ee5fbba1dfb276b2a74bc18d8a (same blob)

## Package files

- `diff.patch`: `git diff e38a52d a254fe2 -- . ':!proven'`
- `paths.txt`: `git diff --name-status e38a52d a254fe2`

## Evidence (from `evidence.json`)

| ID | Kind | Command | Exit | Commit | Duration ms |
|---|---|---|---|---|---|
| BASE | baseline | go test -race ./... | 0 | e38a52d | 78922 |
| BASE.quick | baseline | go run -race ./cmd/sim -mode quick -base 1 | 0 | e38a52d | 2842 |
| BASE.full | baseline | make sim-full | 0 | e38a52d | 2269 |
| C.race | check | go test -race -count=1 ./... | 0 | a254fe2 | 173812 |
| C.check | check | make check | 0 | a254fe2 | 893 |
| C.c05 | check | go test -race -count=1 -run TestRT_C05_TwoRestartForkCheck -v ./internal/sim/ | 0 | a254fe2 | 8014 |
| C.quick | check | go run -race ./cmd/sim -mode quick -base 1 | 0 | a254fe2 | 2780 |
| C.full | check | make sim-full | 0 | a254fe2 | 2116 |
| C.diff | check | git diff --exit-code --stat e38a52d HEAD -- . ':!proven' ':!internal/node' ':!internal/sim' ':!internal/runtime' | 0 | a254fe2 | 10 |
| C.contracts | check | git diff --exit-code e38a52d HEAD -- proven/architecture/contracts.md internal/consensus | 0 | a254fe2 | 9 |
| C.fuzz | check | make fuzz FUZZTIME=30s | 0 | a254fe2 | 460302 |

## Regression steps (kind full-regression, run on HEAD 79d06cb, code identical to a254fe2)

| ID | Step | Command | Exit | Duration ms |
|---|---|---|---|---|
| REG.static | static | make check | 0 | 735 |
| REG.vuln | vuln | make vuln | 0 | 1930 |
| REG.secrets | secrets | make secrets | 0 | 1576 |
| REG.test-race | test-race | go test -race ./... | 0 | 171386 |
| REG.test-linux | test-linux | make test-linux | 0 | 178827 |
| REG.sim-full | sim-full | make sim-full | 0 | 2153 |
| REG.fuzz | fuzz | make fuzz FUZZTIME=30s | 0 | 459164 |
| REG.demo-smoke | demo-smoke | make demo-smoke | 0 | 5527 |
| REG.compose-smoke | compose-smoke | make compose-smoke | 0 | 8184 |

Logs: `proven/tasks/retransmission/evidence/<ID>.log` (steps: `REG.<step>.log`).

`proven-check task retransmission --gate review`: PASS (0 fail, 0 warn).
