# Review: demo

## Contract review (factory issue session, input contract §5.4 item 5)

### Round 1 — goal r1 — FAIL
Reviewer: new `proven:reviewer` (agent a03b6e7c1d2f976a9), 2026-12-13. Read-only; working-tree file.
Passed: each quoted clause exists (F-15, S-02, S-05, S-F2, S-F6, NFR-07, NFR-10, UI-01, test strategy rows, T-17, T-18, T-27, RAT-12, RAT-123, RAT-126, RAT-147, RAT-168, C7 note r21); setups match the code (`evidence` attribute has `validator_index`, `restart_done`, `node_stopped`, `load` line, archtest rules); RISK-35 handling correct.
| ID | Severity | Finding | Remedy in r2 |
|---|---|---|---|
| DM-C-01 | major | AC-06 kills an honest node beside the Byzantine one (2 faulty of 4, outside NFR-06); H_r can equal the kill height (void check); no check of `source=sync` (RISK-36 not cited). | AC-06 / R-08 in a separate cluster of 4 honest processes; (a) H_r ≥ H_k + 5; (e) `source=sync` line; RISK-36 cited; A-05. |
| DM-C-02 | major | Separate key volumes give each node 2+ volumes against ADR-0008 r2 ("one named volume per node", owner); current compose checks (one volume at `/data`, no sharing, `-data /data`, port = target) lost; alternative "keys into the data volume" not listed. | A-04: the key service writes genesis and the own key into each data volume; AC-07 (d) keeps the checks; R-09. |
| DM-C-03 | major | Second `docker compose up` without `down -v` not specified (`keygen` `O_EXCL`; new keys would not match the WAL). | Rerun rule in §Interface contracts; AC-07 (g) stop/up check. |
| DM-C-04 | minor | `load` against 3 honest addresses; RAT-168 says the four processes. | R-05, A-03, AC-04: four processes. |
| DM-C-05 | minor | SIGINT to `make` alone does not reach the children. | SIGINT to the process group (R-01, AC-01). |
| DM-C-06 | minor | `get` right after `put` gives 404. | `get` polls ≤ 30 s (A-03, §Interface contracts). |
| DM-C-07 | minor | Empty-state hash check of `TestDemoSmoke` dropped. | AC-02 (e), R-09. |
| DM-C-08 | minor | T-18 guard `resolveHTTP` is in `cmd/node` `package main`; no check for `byznode`. | R-02, AC-11, M9. |
| DM-C-09 | minor | Attack binary in the honest image is a silent assumption. | A-08 (two images), R-10, M11. |
| DM-C-10 | minor | No inspection method in a `scratch` image; no key-in-log check. | Pinned builder inspection; AC-01 (h), AC-07 (f). |
| DM-C-11 | minor | C-08 fixes `-timeout 10m` as a constraint. | Per-target timeouts delegated inside the 15-minute sum. |
| DM-C-12 | note | RISK-40, RAT-170.. not registered; RISK-11 close condition; RISK-33, RISK-36 not cited. | Registers updated in this session; RISK-11, RISK-33, RISK-36 in §Risks. |
| DM-C-13 | note | AC-06 detection oracle sees only heights h, h+1. | Limit recorded in AC-06. |
| DM-C-14 | note | A shared non-`cmd` package fails archtest / ADR-0003 layout. | C-06: no new non-`cmd` package. |
| DM-C-15 | note | "within 60 s from the start" unclear. | AC-01 (c): from the first log line after the build. |

### Round 2 — goal r2 — PASS
Reviewer: new `proven:reviewer` (agent af8fb2111ca9fc3a6), 2026-12-13. Read-only; working-tree file.
Trace result: item 1 satisfied (dependencies done); item 2 each R and AC cites an approved item, quotes accurate; item 3 nothing beyond the profile; item 4 A-01..A-08 reversible, none changes ADR-0008, ADR-0001, a frozen contract or a dependency; item 5 all four carried checks taken (RAT-105 (3) AC-01 (e), AC-02; RAT-126 AC-06; RAT-147 R-02, R-10, AC-08; RAT-168 R-05, AC-01, AC-04); RISK-35 handling correct.
| ID | Severity | Finding | Remedy in r3 |
|---|---|---|---|
| DM-C2-01 | minor | C-02 (1 s default) not falsifiable. | AC-01 (i), AC-07 (d) no `-block-interval`; M12. |
| DM-C2-02 | minor | Partial-set rerun rule not tested. | AC-07 (j); M13. |
| DM-C2-03 | minor | §Stop misses passing changes outside the scope and test setup changes (test sink, RAT-130). | §Stop items added. |
| DM-C2-04 | minor | AC-06 (b) does not check where the restart continues; M7 can survive. | `restart_done` `height` ≥ H_k. |
| DM-C2-05 | minor | AC-07 (d)–(g) methods missing or conflicting. | `docker image inspect`, `docker export`, fixed file names, count-only grep, last-run line. |
| DM-C2-06 | minor | AC-01 (d) "used the 4 default addresses" not observable. | Recipe runs `load` without `--addr`. |
| DM-C2-07 | minor | R-09 conflicts with the "2 `FROM`" and "one volume per service" checks. | R-09 names the two replaced checks. |
| DM-C2-08 | minor | A-04 misses an alternative and the residual. | Alternative "`docker run` keygen + secrets" and residual (T-17 text). |
| DM-C2-09 | minor | Trust boundaries cited wrongly; T-05, T-06 not cited. | §Security: TB-1, TB-5, TB-3/TB-6, TB-4, TB-8; T-05, T-06. |
| DM-C2-10 | minor | Lists of text updates differ. | One authoritative list in §Interface contracts. |
| DM-C2-11 | minor | RISK-40 and `review.md` missing. | Written in this session. |
| DM-C2-12 | minor | C-08 ambiguous. | Limit applies to the measured duration; timeouts ≥ worst-case AC bounds; measure first. |
| DM-C2-13 | note | A-03 failure path not checked. | Known gap recorded in §Verification. |
| DM-C2-14 | note | Citation details (S-06 label, NFR-05 for R-09, AC-09/AC-10 oracles). | Corrected. |
| DM-C2-15 | note | P2P loopback addresses not checked in AC-01. | AC-01 (a). |
| DM-C2-16 | note | AC-06 (d) will probably park (RISK-35). | §Stop: run AC-06 first. |
| DM-C2-17 | note | AC-01 (h) should scan the `make` output; `.demo` clean-up. | AC-01 (h). |

Result: r3 = r2 plus the round 2 minor remedies and notes only. Contract `ready` under the mandate (input contract §5.4 item 6).

## Code review (delivery session 1)

### Round 1 — candidate 36735d7 (code cfac8b8) — general PASS, security PASS
Reviewers: two new `proven:reviewer` agents (general a3254942af9770e41; security a73bf36fdfc70e190), 2026-12-13. Read-only; inputs: goal r3, contracts r22, threat model r14, ADR-0001/0002/0003/0008, `review-evidence/round1/` (diff 7e35dbb..cfac8b8, identity, verification), evidence logs, evidence-notes. The full regression run was complete on the same candidate before the reviews (factory rule). Verdicts: PASS and PASS; 0 blocker, 0 major.
| ID | Severity | Finding | Disposition |
|---|---|---|---|
| DM-R1-01 | minor | AC-02 (a), AC-06 (c), AC-01 (c) log the elapsed time but do not compare it with the 60 s bound; the windows start later than the AC says. | Remedy: assert the bounds from the AC start points (round 2 candidate). |
| DM-R1-02 | minor | AC-07 (j) checks only `ps --status running`; a validator that starts and exits passes. | Remedy: compare each validator's `StartedAt` before and after `up -d`. |
| DM-R1-03 | minor | AC-07 (e) "no other key file" uses `find -name '*.key'`, not `ls -A` as the AC names. | Remedy: exact `ls -A /v` set check. |
| DM-R1-04 | minor | AC-06 (a) margin is one height (H_r − H_k = 6, bound 5); flake risk (RISK-39). | Remedy: D = 15 s inside A-05 (≤ 30 s), recorded. |
| DM-R1-05 | minor | AC-07 (f) bind-mounts a just-written file without the Docker Desktop wait of the baseline. | Remedy: restore the wait. |
| DM-R1-06 / DM-S1-05 | minor / note | AC-11 refusal case calls `run` with no deadline; a removed guard hangs until the global timeout. | Remedy: context with a deadline. |
| DM-S1-01 | minor | No test keeps `internal/byzantine` and `internal/sim` out of `cmd/consensusctl`, which the honest image holds (T-27 r14 text). | Remedy: archtest row for `cmd/consensusctl`. |
| DM-R1-07 | note | `down -v` of an older run acts on nothing (random project name); a Go test timeout panic skips Cleanup. Failure mode is a failed next run, not a false pass. | Kept; recorded. |
| DM-R1-08 | note | Runtime test files changed only for the `wrapNet` → `WrapNetwork` rename (permitted by the goal). | No change. |
| DM-R1-09 | note | `--host-prefix` also works without `--volumes`; recorded in C7 note r22; default `keygen` unchanged. | Kept (small, documented, no extra code path). |
| DM-R1-10 | note | Stray untracked `evidence-notes/e2e_head.tmp`. | Not committed; agents cannot delete files; owner removes it. |
| DM-R1-11 | note | The round 1 demo-smoke step did not run alone (an extra `go test` ran at the same time). | Round 2 regression run runs the steps without other load. |
| DM-R1-12 | note | `make demo` waits count iterations; a hung `status` call (10 s timeout) can extend them. | Kept; not observable in a normal run. |
| DM-R1-13 | note | Dead code `_ = i` in `e2e/demomake_test.go`. | Remedy: remove. |
| DM-S1-02 | note | The genesis is now in the writable volume too; the T-17 residual names only the key. Peers refuse a changed genesis by the Hello genesis hash (T-23). | Threat model text in its next revision (no code). |
| DM-S1-03 | note | The `keys` service is on the compose network but needs none. | Kept (optional defense in depth; keygen has no network code). |
| DM-S1-04 | note | `keygen --volumes` writes without fsync; a crash after the first `up` can leave a bad key file; the node then refuses to start (safe). | Kept; recovery `down -v`. |

### Round 2 — candidate 452b7b0 (code dec73fd) — PASS
Reviewer: new `proven:reviewer` (ae11626cec2a21869), 2026-12-13. Inputs: `review-evidence/round2/` (remedy diff cfac8b8..dec73fd, full diff, identity, verification), round 2 full regression run (all 9 steps exit 0). All round 1 remedies confirmed (DM-R1-01..06, DM-R1-13, DM-S1-01; M14 killed). 0 blocker, 0 major.
| ID | Severity | Finding | Disposition |
|---|---|---|---|
| DM-R2-01 | minor | AC-01 (e) and AC-06 (d) had no explicit bound check after the wait (same defect class as DM-R1-01). | Remedy in code 9728af8: wait budget from (c) and explicit check (60 s, 120 s). |
| DM-R2-02 | minor | The round 1 `ls -A` remedy lost the recursive `*.key` search (a key in a subfolder would pass); M4 kill evidence stale. | Remedy in 9728af8: exact `ls -A` set plus recursive `find`; M4 run again (r3), killed (`evidence-notes/mut-M4-r3.log`). |
| DM-R2-03 | minor | `evidence-notes/ac06.md` still said D = 10 s. | Remedy: updated with D = 15 s, reason (A-05, DM-R1-04) and round 2 numbers. |
| DM-R2-04 | note | Comment "fails at once" (it fails at the 5 s deadline). | Remedy: comment text. |
| DM-R2-05 | note | macOS race step used the Go test cache. | Kept: the cache is keyed by content; `test-linux` ran all tests fresh. |
| DM-R2-06 | note | BASE item ran on 7ea9d77, the base is 7e35dbb. | Checked: `git diff 7e35dbb 7ea9d77` changes only `proven/` (the delivery start records); code identical. |

### Round 3 — candidate e4e0789 (code 9728af8) — PASS (final)
Reviewer: new `proven:reviewer` (aa9bdcfb0881fa380), 2026-12-13. Inputs: `review-evidence/round3/` (remedy diff dec73fd..9728af8, full diff, identity, verification), round 3 full regression run (all 9 steps exit 0 at 279c875 = code 9728af8). DM-R2-01..04 confirmed fixed; no check weakened; 0 blocker, 0 major, 0 minor. Verdict recorded: `proven-check set demo --review PASS --blocker 0 --major 0 --round 3`.
| ID | Severity | Finding | Disposition |
|---|---|---|---|
| DM-R3-01 | note | M4 r3 puts the extra keys in the volume root; no mutant shows that the recursive `find` alone catches a key in a subfolder (`find` searches subfolders by default). | Kept; optional extra mutant not run. |
