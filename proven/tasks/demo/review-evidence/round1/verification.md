# Verification record of the demo candidate (review round 1)

Written by proven:clerk. Facts only. No verdict. Source: `proven/tasks/demo/evidence.json`, `proven/tasks/demo/runs.jsonl`, `proven-check stats demo`.

Candidate: 36735d7 (code commit cfac8b8). Base: 7e35dbb.

## Evidence items

| ID | Kind | Step | Command | Exit | Commit | Duration (ms) | Log |
|---|---|---|---|---|---|---|---|
| BASE | baseline | - | `go test -race ./...` | 0 | 7ea9d77 | 2492 | `proven/tasks/demo/evidence/BASE.log` |
| REG.static | full-regression | static | `make check` | 0 | 9f67797 | 1544 | `evidence/REG.static.log` |
| REG.vuln | full-regression | vuln | `make vuln` | 0 | 9f67797 | 1749 | `evidence/REG.vuln.log` |
| REG.secrets | full-regression | secrets | `make secrets` | 0 | 9f67797 | 5852 | `evidence/REG.secrets.log` |
| REG.test-race | full-regression | test-race | `go test -race ./...` | 0 | 9f67797 | 2272 | `evidence/REG.test-race.log` |
| REG.test-linux | full-regression | test-linux | `make test-linux` | 0 | 9f67797 | 271218 | `evidence/REG.test-linux.log` |
| REG.sim-full | full-regression | sim-full | `make sim-full` | 0 | 9f67797 | 11598 | `evidence/REG.sim-full.log` |
| REG.fuzz | full-regression | fuzz | `make fuzz FUZZTIME=30s` | 0 | 9f67797 | 587671 | `evidence/REG.fuzz.log` |
| REG.demo-smoke | full-regression | demo-smoke | `make demo-smoke` | 0 | 9f67797 | 145809 | `evidence/REG.demo-smoke.log` |
| REG.compose-smoke | full-regression | compose-smoke | `make compose-smoke` | 0 | 9f67797 | 76226 | `evidence/REG.compose-smoke.log` |

Commit 9f67797 is HEAD. It differs from the candidate 36735d7 only in `proven/`.
`proven-check stats demo`: 10 runs, 0 failed, 0 not run again, total 18.4 min, longest 9.8 min (fuzz). No repeated runs.

## Gate result

`proven-check task demo --gate review`: exit 0. Output: `proven-check task demo --gate review: PASS (0 fail, 0 warn)`.

## C-08 time limit

C-08 limit: 15 min for demo-smoke, compose-smoke and the sim scenario commands.

| Step | Duration (ms) |
|---|---|
| demo-smoke | 145809 |
| compose-smoke | 76226 |
| sim-full | 11598 |
| Sum | 233633 (3.89 min) |

## Disturbance during the run (fact)

While the regress command ran, the clerk ran `go vet`, `go test -race -run '^$' -count=1 ./...` and a full `go test -race -count=1 ./...` (about 7 min) in the same checkout. This was at about 07:53 to 08:00 UTC. The step demo-smoke ran at about 07:54 to 07:56 UTC and the step compose-smoke started at about 07:58 UTC. The full test run overlapped the fuzz end and demo-smoke. Both smoke steps ended with exit 0. The sum above can include this load.

## Notes from the delivery

- AC-06 evidence: `proven/tasks/demo/evidence-notes/ac06.md`.
- Mutant evidence: `proven/tasks/demo/evidence-notes/mutants.md`. Line 5: "Result: 13 of 13 mutants killed. No survivor." Diffs and logs: `evidence-notes/mut-M1..M13.diff` and `.log`.
- Demo run: `proven/tasks/demo/evidence-notes/demo-run.md`.
