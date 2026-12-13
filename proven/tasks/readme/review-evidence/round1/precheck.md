# Pre-review check (task readme, round 1)

Draft by the clerk. This is not a review verdict.

## Gate

Command: `/Users/romanmiakotin/go/src/github.com/adverax/proven/checks/bin/proven-check task readme --gate review`
Output (word for word): `proven-check task readme --gate review: PASS (0 fail, 0 warn)`
Exit code: 0

## Candidate identity

- `state.md` line 3: `Status: in-progress` (one Status line; two `Previous status:` lines). Line 13: `Candidate: ab41b4a (...)`. `evidence.json` candidate commit: ab41b4a9ea3471818ed088ed9dd745904ff49424. They agree.
- `git diff --stat ab41b4a HEAD -- . ':!proven'` is empty (see `identity.md`).
- Candidate identity exclusions in `state.md` line 15: `none`.

## Items of goal.md (Verification and AC) against the records

| Item | Source in goal.md | Record | Result |
|---|---|---|---|
| BASE baseline | profile and policy | `BASE`, `go test -race ./...`, commit cf0173c, exit 0; cf0173c has no code change against base 1d7e553 | present |
| SIM records | AC-05 (c) | see the table below | 6 of 6 commands have a record |
| LINKS | AC-07 (i) | `LINKS`: `git ls-files --error-unmatch docs/spec-map.md proven/architecture LICENSE`, exit 0 | present; covers the 3 targets (see below) |
| SCOPE | AC-09 | `SCOPE`: `git diff --name-only 1d7e553 ab41b4a`, exit 0; the log lists README.md, docs/readme_test.go and `proven/` files only | present |
| DOCS | A-04 check, `go test` | `DOCS`: `go test -race -count=1 ./docs/`, exit 0 | present |
| 9 regression steps | AC-07 (h), profile r10 table (lines 272..285) | `REG.static`, `REG.vuln`, `REG.secrets`, `REG.test-race`, `REG.test-linux`, `REG.sim-full`, `REG.fuzz`, `REG.demo-smoke`, `REG.compose-smoke`; command of each equals the command of the profile table; each on ab41b4a, exit 0 | 9 of 9 present |
| 43 mutants | AC-10 | `evidence-notes/mutants.md`, K1..K43, 43 of 43 detected | 43 rows present (see item M1 below) |

### SIM records for README commands

Command lines in `README.md` that start with `go run -buildvcs=true ./cmd/sim -seed` (`grep -n`):

| README line | Command | Record |
|---|---|---|
| 191 | `go run -buildvcs=true ./cmd/sim -seed 42 -scenario sf1-equivocating-proposer` | SIM-1, exit 0 |
| 192 | `go run -buildvcs=true ./cmd/sim -seed 42 -scenario sf2-double-vote` | SIM-2, exit 0 |
| 193 | `go run -buildvcs=true ./cmd/sim -seed 42 -scenario sf3-silent` | SIM-3, exit 0 |
| 194 | `go run -buildvcs=true ./cmd/sim -seed 42 -scenario sf4-bad-signatures` | SIM-4, exit 0 |
| 195 | `go run -buildvcs=true ./cmd/sim -seed 42 -scenario sf5-partition` | SIM-5, exit 0 |
| 196 | `go run -buildvcs=true ./cmd/sim -seed 42 -scenario sf6-crash-restart` | SIM-6, exit 0 |

Other `cmd/sim` text in `README.md`: line 58 (the list of binaries, not a command) and line 205 `go run -buildvcs=true ./cmd/sim -mode quick|full [-seeds <k>] [-base <n>]` (a template by the rule of goal.md: it has `|` inside a token and `[…]` options; not run). Line 201 names `make sim-full` in prose; `REG.sim-full` covers it.

### Link targets in README.md

`grep -n -E "\]\(|^\[[^]]+\]: "`:

| README line | Link | Target | Covered by LINKS |
|---|---|---|---|
| 99 | `[docs/spec-map.md](docs/spec-map.md)` | `docs/spec-map.md` | yes |
| 101 | `[proven/architecture](proven/architecture)` | `proven/architecture` | yes |
| 267 | `[LICENSE](LICENSE)` | `LICENSE` | yes |

No reference definition (`[label]: path`) was found. The `git ls-files` command exits 0 for the three targets (checked by the clerk by a read-only run of the same command: exit 0).

### `make` commands in README.md

Lines 112 (`make demo`), 255..258 (`make build`, `make test`, `make tools`, `make check`), and the prose names `make sim-full` (201), `make test`, `make check`, `make test-linux` (261, 262). The `Makefile` declares the targets build, tools, check, vuln, secrets, test, fuzz, sim-full, demo, demo-smoke, compose-smoke, test-linux, fscheck.

## Missing or mismatched items

None missing. Facts that differ from a plain match:

- M1. The mutant records name candidate `bcd7944` for K1..K43; only K16 was run again on `ab41b4a`. The two commits differ in `README.md` (5 lines) and `docs/readme_test.go` (5 lines) (`git diff --stat bcd7944 ab41b4a -- . ':!proven'`). The file `mutants.md` states this itself. goal.md AC-10 does not name a candidate for the mutant runs.
- M2. The BASE item has commit cf0173c, not the base 1d7e553. The two commits have the same code outside `proven/`.
- M3. `proven/architecture/threat-model.md` has `Status: draft revision 14`; the contract headers are in `contracts.md`.
- M4. SIM-1 log shows `heights=[10 10 9 10]` (the line is `PASS`, exit 0).
- M5. The mandate-level and AC-11 items (review of statements against the code) and the manual items "Not available in the factory" of goal.md (GitHub render, a manual walk against a running `make demo`) have no record by design; the clerk did not check them.
- M6. `review.md` at `proven/tasks/readme/review.md` is in the diff range (a contract review record, rounds 1..3); no code review round is recorded yet. The state, `evidence.json` and `outcome.json` do not name a code review verdict.
- Long checks: no long check is `running`; fuzz (597 s), test-linux (304 s), demo-smoke and compose-smoke have completed records on ab41b4a.
