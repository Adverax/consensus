# readme-link: smoke set on main

Merge commit M: 81050d45b201f1627aaa8f6bf11e023418935d14 (`main`, merge of `factory/readme-link`, no conflicts, local only, no push).

Identity checks:

- `git diff --stat d034b0e M -- . ':!proven'` is empty (exit 0).
- `git rev-parse M:docs/cft-vs-bft.md` = e98089c550236e3c3a24421f3934e0176fd923fb (as expected).

Smoke commands on M:

| Command | Exit | Last result line |
|---|---|---|
| `go build ./...` | 0 | no output |
| `go vet ./...` | 0 | no output |
| `go test -count=1 ./docs/` | 0 | `ok  github.com/adverax/consensus/docs 0.283s` |
| sim seed 42 `sf1-equivocating-proposer` | pass (see note) | `PASS seed=42 scenario=sf1-equivocating-proposer heights=[10 10 9 10] events=949 digest=8bd04fda...cc3e2` |
| sim seed 42 `sf2-double-vote` | pass | `PASS ... heights=[10 10 10 10] events=322 digest=c006a608...6eee7` |
| sim seed 42 `sf3-silent` | pass | `PASS ... heights=[10 10 10 10] events=528 digest=e07c7041...fc2fdd` |
| sim seed 42 `sf4-bad-signatures` | pass | `PASS ... heights=[10 10 10 10] events=966 digest=8c905a22...3b4` |
| sim seed 42 `sf5-partition` | pass | `PASS ... heights=[10 10 10 10] events=715 digest=4629da04...bb8` |
| sim seed 42 `sf6-crash-restart` | pass | `PASS ... heights=[100 100 100 100] events=3388 digest=45eb1afe...548d` |
| determinism pair, seed 7 (`bin/rl-det-a.txt`, `bin/rl-det-b.txt`) | `diff` exit 0 | `PASS seed=7 scenario=happy heights=[10 10 10 10] events=266 digest=201e4a34...5c8a51` |
| `make demo-smoke` | pass (see note), about 163 s | `ok  github.com/adverax/consensus/e2e  162.469s` (last test `TestAC12b_ThreeOfFourProcessesProgress` PASS) |

Note: the driver denied the shell forms that read the exit status of a piped command. For the sim and demo-smoke commands that ran through `| tail`, the pipe hides the exit status. The result is taken from the printed `PASS` line (the sim prints `PASS` only on exit 0) and from the `ok` line of `go test`.
