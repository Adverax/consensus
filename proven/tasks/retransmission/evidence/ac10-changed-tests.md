# AC-10: changed existing tests (retransmission)

Base e38a52d. No existing test is removed. No safety or liveness assertion is weaker. The sim, runtime, runner and core test files have no change to existing tests.

| # | File and test or helper | Old form | New form | Reason |
|---|---|---|---|---|
| 1 | `internal/node/node_test.go` `TestTimeoutAndScheduleTimeout` | `len(r.tm.evs) != 1 \|\| r.tm.evs[0] != want` (one scheduled timer: the propose timeout) | `len(r.tm.evs) != 2 \|\| r.tm.evs[0] != want \|\| r.tm.evs[1] != (RetransmitTick{})` | C-04 (a): `Start` now also schedules the first `RetransmitTick`, so the list of timer events has one more entry. The propose-timeout assertion is the same; the test adds the tick check. |
| 2 | `internal/node/node_test.go` `recorder` (test-double core) | had only `Handle` | adds the field `votes` and the method `KnownVotes()` | C-04 (b): the internal `core` interface now has `KnownVotes()`. |
| 3 | `internal/node/node_test.go` `fakeTimers` | records `evs` only | also records `delays` (the delay of each `After` call) | C-04 (b): AC-02 observes the tick delay. `evs` is unchanged. |
| 4 | `internal/node/ingress_test.go` `recCore` (recording wrapper on the real core) | had only `Handle` | adds `KnownVotes()` that calls the inner core | C-04 (b): the `core` interface change. |

Added tests (C-04 (c), new files only): `internal/node/retransmit_test.go` (AC-01..AC-04), `internal/node/retransmit_split_test.go` (AC-07), `internal/sim/retransmit_test.go` (AC-05, AC-06), `internal/sim/forkcheck_test.go` (C-05), `internal/runtime/retransmit_test.go` (AC-08).

Note: the run time of some existing sim tests grows because a run that has a time limit now processes the tick events (see `ac09.md` and the report).
