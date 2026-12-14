# AC-12: `proven-check project` at the base and at the candidate

Remedy of review finding PPM-R1-01. Written by the coordinator, 2026-12-14, factory delivery session.

Why a note and not a `proven-check run` log: the output of `proven-check project` prints absolute worktree paths. These paths contain the OS user name. C-07 forbids the name in the task records. A masked recorded run needs a pipe in the recorded command (`sh -c '… | sed …'`); the factory driver denies `sh -c` and `sed` substitution, so this session cannot record one. The raw outputs stay in the ignored folder `bin/ppm/` (`proj-base.txt`, `proj-cand.txt`); they are not committed. Code review round 2 compared this note with the two raw outputs and found them in agreement (PPM-R2-01). A later session without the driver can record masked runs if the owner wants durable raw evidence. This note gives the result lines and the warning lists by check ID, with relative paths only.

Plugin: the session started with 3.19.1; the plugin is 3.20.0 at the time of these runs. Version 3.20.0 added the check `domain.missing`. The change makes no evidence, review or approval stale (input contract version line).

## Runs

| Run | Checkout | Code commit | Plugin | Result |
|---|---|---|---|---|
| Base A (session start) | main checkout, 4dc2485 (`proven/` only differs from c7f3841) | c7f3841 code | 3.19.1 | PASS, 0 fail, 58 warn |
| Base B | worktree `bin/ppm/base` at c7f3841 | c7f3841 | 3.20.0 | PASS, 0 fail, 28 warn |
| Candidate | main checkout, HEAD 0670538 | 97aaeb5 code | 3.20.0 | PASS, 0 fail, 62 warn |

## Fail lists

Base A: none. Base B: none. Candidate: none. No `evidence.log` failure, so the 25 recorded logs keep their `log_sha256` (C-05).

## Warning lists by check ID

| Check ID | Base B | Candidate | Cause of the difference |
|---|---|---|---|
| `domain.missing` | 1 | 1 | none (new in plugin 3.20.0; Base A had no such check) |
| `overview.missing` | 1 | 1 | none |
| `task` (done before the check baseline: message-validation, sim-faults, walking-skeleton) | 3 | 3 | none |
| `worktree.stale` | 23 | 23 | none |
| `worktree.nested` | 0 | 34 | the check reports worktrees inside the checkout that runs it; Base B runs in a worktree, so it has none. The candidate has 34: the 32 earlier worktrees under `.claude/worktrees/` and `bin/`, plus `bin/ppm/base` and `bin/ppm/mut-f1` of this task |

Base A has 58 warnings under plugin 3.19.1: the same IDs without `domain.missing`, with the nested worktrees of the main checkout before this task. Under 3.19.1, the candidate 464512f gave 61 warnings: 3 new ones, two `worktree.nested` (`bin/ppm/base`, `bin/ppm/mut-f1`) and one `worktree.stale` (`bin/ppm/base`) (review PPM-R2-02). The 23 stale warnings of the table above count the worktrees that each run sees.

## Result

AC-12 (`proven-check project` part): no failure at the candidate, and no failure at the base. The new warnings are `domain.missing` (plugin version, not this task) and two `worktree.nested` warnings for the worktrees `bin/ppm/base` and `bin/ppm/mut-f1` of this task. Agents cannot remove worktrees (driver rule); the owner queue gets the clean-up commands.
