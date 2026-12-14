# Question map

The map is the index of the questions of the active stage or task that the coordinator found, also the questions that do not go to the owner. It shows why a question comes now and which questions an answer settles. It is not a source of approval: the answers go into the answers log, and the items that wait for the owner go into the owner queue (input contract, section 2, question map).
Last updated: 2026-12-14, task demo-smoke-wait (factory issue session). The map starts with this task: the earlier stages and tasks of this project were done before the question map existed (plugin 3.15.0); their questions are in the answers log of `proven/requirements.md` and in `proven/owner-queue.md`.

## Map
Scope: product | architecture | design | factory | a task ID.
Depends on: the `DQ-` IDs that must be closed before this question goes to the owner, or `-`.
Weight: foundational | material | minor (communication rules, section 3).
Reversibility: easy | hard. The cost to change the decision after the code uses it.
Decides: owner | agent. `agent`: a class of the standing delegation, or a technical selection of the architect.
Status: open | asked | answered | deferred | settled | delegated | moot. Write the reference after the value:
- `asked OQ-07`: the question is in the owner queue.
- `answered Q-031`: the answer is in the answers log.
- `deferred Q-033 — decide by t5`: the owner moved the question to a subsequent time. The rows that depend on it wait.
- `settled <source>`: the sources give the answer, for example `settled spec.md §4`.
- `delegated RAT-03` or `delegated Q-032`: an agent made the decision under a delegated authority.
- `moot — <reason>`: the question is not necessary any more, for example `moot — DQ-02 selected no events`.
Keep the column names, the IDs and the values of the Weight, Reversibility, Decides and Status cells in English, also in a project with documents in a different language: `proven-check` reads them. The question can be in the language of the project. Start the Weight, Reversibility, Decides and Status cells with one of these values. A closed status is `answered`, `settled`, `delegated` or `moot`.

| ID | Scope | Question (plain words) | Depends on | Weight | Reversibility | Decides | Status |
|---|---|---|---|---|---|---|---|
| DQ-01 | demo-smoke-wait | Must the factory repair the demo smoke test that fails at random, and how (test only, wait bound, strictness)? | - | foundational | easy | owner | answered Q-170 |
| DQ-02 | demo-smoke-wait | How long does the test wait for the start line of validator 3? | DQ-01 | minor | easy | owner | settled Q-170 ("up to 30 s") |
| DQ-03 | demo-smoke-wait | Does the task also change the other e2e tests that read the same line (`TestDemo_AC01_MakeDemo`, `TestComposeSmoke`)? | DQ-01 | minor | easy | owner | settled Q-170 (names only the demo smoke test; goal r1 §Scope and non-goals) |
| DQ-04 | demo-smoke-wait | When the wait ends without the line, does the test stop at once or continue to the later checks? | DQ-01 | minor | easy | agent | delegated RAT-223 |
| DQ-05 | demo-smoke-wait | From which point do the 30 s count? | DQ-02 | minor | easy | agent | delegated RAT-224 |
