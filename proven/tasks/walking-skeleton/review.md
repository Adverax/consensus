# Review record: walking-skeleton

## Round 1 — last review of the integrated candidate
Reviewer: new `proven:reviewer` (Opus), read-only tools, 2026-12-10.
Candidate: bb20abfe7a13139fe27711409998a8f17101035d (tree 57dd70ff…691ed1); base c59b3f9. The working tree at review time was 478e80f; the coordinator verified `git diff --stat bb20abf 478e80f -- . ':!proven'` = empty (only `proven/` changed).
Inputs: goal r1, contracts r13, ADR-0001..0008, threat model r9, review package `review-package/` (51 paths, six patches), evidence of the pre-review checks; long checks were still running.
Verdict: CHANGES_REQUIRED (0 blocker, 2 major, 7 minor, 6 notes).

| ID | Severity | Finding (short) | Disposition |
|---|---|---|---|
| WS-R1-01 | major | `make secrets` (REG.secrets) fails: gitleaks `private-key` rule on `proven/tasks/walking-skeleton/review-package/ws-mutation.sh:30`, commit dc0251d (coordinator verified with a redacted gitleaks JSON report). The file is a process artifact that the clerk committed, not candidate code. | accepted. Remedy: remove the file from the local, unpushed history of `task/walking-skeleton` (owner authorization asked, OQ-36); no allowlist. The mutation script stays outside the repository. |
| WS-R1-02 | major | C8 digest does not record each core action with (virtual time, node, kind, content hash): no Decide record; proposal and vote sends share one kind; ScheduleTimeout without H, R, Step. | accepted: record each core action per C8; contract unchanged. |
| WS-R1-03 | minor | `cmd/sim`: an internal error gives exit 1 and a FAIL line; C8 says exit 2. No test of the FAIL line / exit 1. | accepted: map to exit 2; unit test of the report paths; check the commit text under `go run`. |
| WS-R1-04 | minor | First inbound frame (before Hello) can allocate up to MaxFrameSize (4 MiB); no limit on inbound connections (T-08). | accepted (small): limit the first frame to the Hello maximum before allocation. The connection limit stays for tcp-transport (recorded there). |
| WS-R1-05 | minor | `internal/node` package comment says step-5 buffer rules belong to later tasks, but the code has them. | accepted: correct the comment. The step-5 buffer and step-6 discard are recorded in `state.md` (S2 row, coordinator decision). |
| WS-R1-06 | minor | AC-07 "bit flip" case flips a chain-ID byte, so the chain-ID check rejects it, not the signature. | accepted: flip a height or value byte. |
| WS-R1-07 | minor | No negative tests for the H > 1 branch of the minimal `Valid`; no test that `/status` `last_block_hash` is the genesis hash at height 0 and the decided block hash later. | accepted: add the tests. |
| WS-R1-08 | minor | AC-09 asks to repeat a quick-mode run with the printed `-base`; not recorded. | accepted: record the repeat run. |
| WS-R1-09 | minor | Fields computed but never read (`sim.Result.Discards`, runtime `Diag.Dropped/Refused/Discards`, `snapshot.discards`). | accepted: remove the fields that nothing reads, except what AC-17 needs. |
| WS-R1-10 | note | T-17: no check that running-node logs do not contain the key seed. | accepted (cheap): scan the cluster test logs for the hex seed. |
| WS-R1-11 | note | `/status` does not reject a non-loopback Host (C6 421, T-19). | deferred to client-api (T-19 is in its threat list). |
| WS-R1-12 | note | AC-14 on darwin does not read the file system type. | accepted: read it with `syscall.Statfs` (`Fstypename`). |
| WS-R1-13 | note | Mutation (d) uses a package-level `var` with `time.Now()`, so it also breaks the var rule. | accepted: put `time.Now()` inside a function in the mutation script. |
| WS-R1-14 | note | Height-1 block is a pure function of the genesis, so "equal height-1 hashes" cannot fail. | no change: AC-11 and AC-17(b) state this check; AC-17(a) checks height ≥ 3. Recorded as a weak oracle. |
| WS-R1-15 | note | The `scratch` image runs as root; `read_only` and `no-new-privileges` are set. | no change: demo image, P2P not published, HTTP on host loopback only (RAT-05, T-18); no AC requires a non-root user. Revisit in the demo task. |

Repairs (candidate c1401fde2c43e36925720b473728c71e6d320db7): WS-R1-01 — local history rewritten (Q-064), `make secrets` clean on 27 commits; WS-R1-02 02e0159; WS-R1-03 4b3b15b; WS-R1-04 cfd50cb; WS-R1-05, -06 0eb68f6; WS-R1-07 b72490f, d50d8ba; WS-R1-09 02e0159, b72490f; WS-R1-10 b72490f; WS-R1-12 c1401fd; WS-R1-13 script outside the repository; WS-R1-08 recorded by the clerk (AC09-REPEAT).
