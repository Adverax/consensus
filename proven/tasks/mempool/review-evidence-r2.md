# Review evidence, round 2, task mempool

## Identity
- `git rev-parse f7f91f3`: f7f91f38ea29f8346a0784df7a70d08ecd2e66ea
- `git rev-parse f7f91f3^{tree}`: 559b82a218acc0c7195e004bf07f188159fd30d6
- `git diff --stat f7f91f3 HEAD -- . ':!proven'`: empty.
- `git status --short --untracked-files=all -- . ':!proven' ':!bin'`: empty.
- Base 233aef7; previous candidate 1641944; HEAD 65dd518.

## Patches
- `proven/tasks/mempool/review-diff-r2.patch` (1641944..f7f91f3, no proven/): 198 lines, sha256 0b9718c32c490b4ada189db6922bad4d076e750baba70c87ebfd4a951e24e60b
- `proven/tasks/mempool/review-diff-full-r2.patch` (233aef7..f7f91f3, no proven/): 1908 lines, sha256 9e980da1f8cd5207226132a70fc4f29700bc174f3567063d89951ef3c2b41f18

Changed paths, repairs (1641944..f7f91f3):
- M internal/mempool/mempool_test.go
- M internal/node/mempool_test.go
- M internal/node/node.go
- M internal/sim/mempool_test.go
- M internal/sim/sim.go

Changed paths, full (233aef7..f7f91f3):
- A internal/mempool/mempool.go
- A internal/mempool/mempool_test.go
- A internal/node/mempool_test.go
- M internal/node/node.go
- A internal/runtime/mempool_test.go
- A internal/sim/mempool_test.go
- M internal/sim/sim.go

## evidence.json items
Commit abbreviations: B = 2ce4617ce32c0289d0f2af77b6632db391b97ef6, C = f7f91f38ea29f8346a0784df7a70d08ecd2e66ea. All exit 0.

| id | kind / step | command (cut 150) | commit |
|---|---|---|---|
| BASE | baseline | go test -race ./... | B |
| BASE.check | baseline | make check | B |
| C.test-race | check | go test -race -count=1 ./... | C |
| C.check | check | make check | C |
| C.timing | check | go test -race -count=1 -v -run 'TestMP_|TestHashIsSHA256|TestAddOrderDedupeAndCopy|TestCountLimitHasNoEviction|TestByteLimit|TestRemoveKeepsTheOrder|TestWindowBoundary|Test... (cut) | C |
| C.sim42 | check | go run -buildvcs=true ./cmd/sim -seed 42 | C |
| C.ac11b | check | diff bin/mp-c04/base.txt bin/mp-c04/cand.txt | C |
| C.ac11b.sha | check | shasum -a 256 bin/mp-c04/base.txt bin/mp-c04/cand.txt | C |
| C.mutants | check | cat proven/tasks/mempool/evidence/mutants/index.txt .../M1.out .../M2.out ... (cut) | C |
| REG.static | full-regression / static | make check | C |
| REG.vuln | full-regression / vuln | make vuln | C |
| REG.secrets | full-regression / secrets | make secrets | C |
| REG.test-race | full-regression / test-race | go test -race ./... | C |
| REG.test-linux | full-regression / test-linux | make test-linux | C |
| REG.sim-full | full-regression / sim-full | make sim-full | C |
| REG.fuzz | full-regression / fuzz | make fuzz FUZZTIME=30s | C |
| REG.demo-smoke | full-regression / demo-smoke | make demo-smoke | C |
| REG.compose-smoke | full-regression / compose-smoke | make compose-smoke | C |

Every non-baseline item (17) names f7f91f38ea29f8346a0784df7a70d08ecd2e66ea. Only BASE and BASE.check name the base run commit 2ce4617.
Other `"commit"` lines in evidence.json: 233aef7b2c59f376dbb03e1cd8015b486f9d265e (base, once), f7f91f38ea29f8346a0784df7a70d08ecd2e66ea (twice).

## Mutants (`proven/tasks/mempool/evidence/mutants/`)
Files: index.txt, M1..M17 each with `.diff` and `.out` (35 files).
index.txt names: "candidate f7f91f38ea" and "detached HEAD f7f91f38ea29f8346a0784df7a70d08ecd2e66ea" (2 lines match f7f91f3).
The `.out` files hold raw `go test` output only: 0 lines with f7f91f3 in each of M1..M17; they have no HEAD header. The HEAD claim is in index.txt only.

| Mutant | `--- FAIL` count in .out | first hunk header of .diff |
|---|---|---|
| M1 | 4 | @@ -322,7 +322,9 @@ func (n *Node) ingress(from Peer, frame []byte) (consensus.Input, bool) { |
| M2 | 3 | @@ -58,7 +58,7 @@ func New() *Pool { |
| M3 | 2 | @@ -62,7 +62,7 @@ func (p *Pool) Add(tx []byte) (types.Hash, Result) { |
| M4 | 3 | @@ -62,7 +62,7 @@ func (p *Pool) Add(tx []byte) (types.Hash, Result) { |
| M5 | 3 | @@ -567,7 +567,7 @@ func (p ports) GetValue(h types.Height) types.Block { |
| M6 | 4 | @@ -567,7 +567,10 @@ func (p ports) GetValue(h types.Height) types.Block { |
| M7 | 5 | @@ -107,7 +107,6 @@ func (p *Pool) Remove(txs [][]byte) { |
| M8 | 5 | @@ -108,6 +108,9 @@ func (p *Pool) Remove(txs [][]byte) { |
| M9 | 1 | @@ -207,7 +207,7 @@ func (n *Node) Start() error { |
| M10 | 1 | @@ -240,6 +240,11 @@ func (n *Node) SubmitTx(tx []byte) (types.Hash, error) { |
| M11 | 1 | @@ -245,7 +245,7 @@ func (n *Node) SubmitTx(tx []byte) (types.Hash, error) { |
| M12 | 5 | @@ -63,7 +63,7 @@ func (p *Pool) Add(tx []byte) (types.Hash, Result) { |
| M13 | 6 | @@ -572,6 +572,7 @@ func (p ports) GetValue(h types.Height) types.Block { |
| M14 | 2 | @@ -244,7 +244,7 @@ func (n *Node) SubmitTx(tx []byte) (types.Hash, error) { |
| M15 | 1 | @@ -575,7 +575,6 @@ func (p ports) GetValue(h types.Height) types.Block { |
| M16 | 1 | @@ -581,7 +581,6 @@ func (p ports) GetValue(h types.Height) types.Block { |
| M17 | 1 | @@ -207,7 +207,7 @@ func (n *Node) Start() error { |

Mutants with 0 FAIL lines: none.

## Gate
`/Users/romanmiakotin/go/src/github.com/adverax/proven/checks/bin/proven-check task mempool --gate review`:
`proven-check task mempool --gate review: PASS (0 fail, 0 warn)`
