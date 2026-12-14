# Pre-review check: pre-push-maint, round 1

Written by `proven:clerk`. This is not a review verdict.

## Gate

Command: `proven-check task pre-push-maint --gate review`

Result (word for word, without paths): `proven-check task pre-push-maint --gate review: PASS (0 fail, 0 warn)`

## Identity

Base c7f3841. Candidate 464512f (tree 60c656e6ba951721c00b5d11169e1626c7961339), HEAD 851a191. The 26 items of `evidence.json` have exit 0 and none has an accepted-failure mark. Items ran on c7f3841 (BASE), on 251c206 (AC09, AC10, AC01, AC07, VET) and on 464512f (the rest). The files outside `proven/` are the same at 251c206 and at 464512f. Long checks: none running; all nine regression steps, including `fuzz` (600 s) and `test-linux` (339 s), ended on 464512f.

## Acceptance criteria of goal.md r2

| AC | Record or note | Status of the record | Open points for the reviewer |
|---|---|---|---|
| AC-01 | `AC01` (diff of `CLAUDE.md`, 251c206, exit 0); `evidence/AC01.log` | recorded | Review against C8, C1 inv. 1, C2, ADR-0002 (required by the contract). |
| AC-02 | `REG.fuzz` (`make fuzz FUZZTIME=30s`, exit 0). The log has 19 `== fuzz` lines. | recorded | (b): the log does not print the `go test` line (the recipe does not echo it): the log has 0 lines with `-fuzzminimizetime=10s`. The `Makefile` diff shows the option on the `go test` line (the contract allows "the printed command or the `Makefile` text"). |
| AC-03 | `AC03-1-nobound` .. `AC03-6-bound` (exit 0, candidate 464512f, own empty cache directories); `evidence-notes/AC-03.md` | recorded | The measure (a) and (b) is in the note and the state (a: shown; b: shown, 18 s against 12 s). The clerk did not recompute it. |
| AC-04 | `evidence-notes/AC-04.md` (mutant F1, candidate named 251c206; worktree `bin/ppm/mut-f1`) | note only, no `proven-check run` record (the contract names `evidence-notes` as the form) | The note names 251c206; no non-`proven/` file differs from 464512f. State: `make fuzz` exit 2, new crash file saved. |
| AC-05 | none | review only (code review of the threat model diff) | Whole criterion is for the reviewer. Diff in `diff-coordinator.patch`. |
| AC-06 | `AC06` (profile diff, 464512f, exit 0) | recorded | The state says that two profile lines changed: 241 (task sequence `planned` to `ready`) and 292 (ADR-0008). RAT-221 names the edit. |
| AC-07 | `AC07` (`go test -count=1 ./docs/`, 251c206, exit 0) for (a); README diff in `diff-code.patch` | (a) recorded; (b)..(f) no record | (b)..(f) are for the reviewer. The README diff changes the Liveness bullet, the "for a moment" sentence, the scenario sentence and the "Limits" list (new bullet). |
| AC-08 | `AC08a`, `AC08c` (464512f, exit 0) | recorded | AC08a log: 64 files, 25 recorded Linux logs and 39 `proven/factory/` files; no other file. The contract (a) also asks "the same count as at c7f3841" for each log, and (b) the count per driver record: the log lists `file:count` lines; the clerk did not compare the counts with c7f3841. |
| AC-09 | `AC09` (helper `verify`, 251c206, exit 0; last line `files=53 equal=53`) | recorded | The helper is in the ignored `bin/ppm/r06/`; it is not in the candidate. |
| AC-10 | `AC10` (251c206, exit 0): `M CLAUDE.md`, `M Makefile`, `M README.md` | recorded | None. |
| AC-11 | `REG.test-linux` (exit 0), `AC11-name`, `AC11-users` (exit 0) | recorded | Log has the line `docker run --rm -v "$(pwd)":/src:ro ...`; 0 lines match the name pattern file and 0 match `[/-]Users[/-]` (counted by the clerk with `grep -c`). The "same options, image and test command as at the base" comparison is not a record; the `Makefile` diff shows only the `-v` argument changed. |
| AC-12 | Nine regression steps `REG.*` (all exit 0, 464512f). `proven-check project`: result only in `state.md` (PASS, 0 fail, 61 warn; base 58). | steps recorded; `project` comparison not a record | The `project` output is not stored as a file; the state says the 3 new warnings are the nested worktrees `bin/ppm/base` and `bin/ppm/mut-f1`. The profile steps were run by `proven-check regress --step <each>` per the state; the clerk did not check this against `runs.jsonl`. |
| AC-13 | none | missing; done only at the end of the delivery (expected) | Not available before review. |

## Missing items (facts)

1. AC-13: no record (expected: it runs at the end of the delivery).
2. AC-05: no record (review only).
3. AC-07 (b)..(f): no record other than the diff (review).
4. AC-04: a note and no `proven-check run` record.
5. AC-12: `proven-check project` output is not stored as a file; only the result line is in `state.md`.
6. AC-02 (b): the printed `fuzz` log has no `go test` line (the `Makefile` text is the evidence).
7. `review.md`: has the contract review rounds only (state 3 rounds of the contract); there is no code review round yet (expected).

## Other facts

- The state says `Status: in-progress` with candidate 464512f.
- Owner items that stay open and do not block: OQ-108, OQ-109.
- Pending ratification rows: RAT-215..RAT-222.
- The R-06 change is 53 files (897 + 897 lines); `diff-r06-sample.md` has the details. db32424 holds 63 files: the 53 and 10 coordinator or task records.
