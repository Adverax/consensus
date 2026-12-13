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
