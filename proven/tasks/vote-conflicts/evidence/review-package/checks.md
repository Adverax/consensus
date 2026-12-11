# Checks of the vote-conflicts candidate 7300076 (source: evidence.json)

All logs are under `proven/tasks/vote-conflicts/evidence/`. Columns: ID, kind, step, commit, exit, log.

| ID | Kind | Step | Commit | Exit | Log |
|---|---|---|---|---|---|
| BASE | baseline | - | 7b9824cc8948 | 0 | BASE.log |
| BASE.sim | baseline | - | 7b9824cc8948 | 0 | BASE.sim.log |
| BASE.time | baseline | - | 55463b6e9d07 | 0 | BASE.time.log |
| C.test-race | check | - | 7300076506e7 | 0 | C.test-race.log |
| C.check | check | - | 7300076506e7 | 0 | C.check.log |
| C.fuzz | check | - | 7300076506e7 | 0 | C.fuzz.log |
| C.scope | check | - | 7300076506e7 | 0 | C.scope.log |
| C.ac12 | check | - | 7300076506e7 | 0 | C.ac12.log |
| C.ac12.cmp | check | - | 7300076506e7 | 0 | C.ac12.cmp.log |
| C.ac12.s42a | check | - | 7300076506e7 | 0 | C.ac12.s42a.log |
| C.ac12.s42b | check | - | 7300076506e7 | 0 | C.ac12.s42b.log |
| C.ac12.s42cmp | check | - | 7300076506e7 | 0 | C.ac12.s42cmp.log |
| C.mutants | check | - | 7300076506e7 | 0 | C.mutants.log |
| REG.static | full-regression | static | 6b966676b1a9 | 0 | REG.static.log |
| REG.vuln | full-regression | vuln | 6b966676b1a9 | 0 | REG.vuln.log |
| REG.secrets | full-regression | secrets | 6b966676b1a9 | 0 | REG.secrets.log |
| REG.test-race | full-regression | test-race | 6b966676b1a9 | 0 | REG.test-race.log |
| REG.test-linux | full-regression | test-linux | 6b966676b1a9 | 0 | REG.test-linux.log |
| REG.sim-full | full-regression | sim-full | 6b966676b1a9 | 0 | REG.sim-full.log |
| REG.fuzz | full-regression | fuzz | 6b966676b1a9 | 0 | REG.fuzz.log |
| REG.demo-smoke | full-regression | demo-smoke | 6b966676b1a9 | 0 | REG.demo-smoke.log |
| REG.compose-smoke | full-regression | compose-smoke | 6b966676b1a9 | 0 | REG.compose-smoke.log |

Notes:

- The `REG.*` commit is HEAD at run time. Its code equals 7300076 (`git diff --stat 7300076 HEAD -- . ':!proven'` is empty).
- Durations of the `REG.*` steps (ms): static 699, vuln 1987, secrets 1357, test-race 36408, test-linux 81160, sim-full 2042, fuzz 459539, demo-smoke 10528, compose-smoke 7678.
- evidence.json review field at the time of writing: verdict CHANGES_REQUIRED, commit 1991146, round 1, open blocker 0, major 1.
