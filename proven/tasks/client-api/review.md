# Review: client-api

## Contract review (factory issue session, input contract §5.4 item 5)

### Round 1 — goal r1 — FAIL
Reviewer: new `proven:reviewer` (Opus), agent ad1cf2b7510b8e4f0, 2026-12-13. Read-only; no test run.
Trace check: each quoted clause (S-05, F-05, F-21, NFR-02, NFR-08, NFR-10, UI-03, T-18..T-22, T-31, C2 App item 4, C6, C7) is in its source; carried checks RAT-68 (HTTP part), RAT-69, RAT-105 (1) are taken; no scope beyond the profile; A-01..A-12 have alternatives and reasons, select the restrictive and reversible alternative, and touch no owner-reserved item; no frozen-contract change.

| ID | Severity | Location | Finding | Remedy in r2 |
|---|---|---|---|---|
| CA-CR-01 | major | C-02, AC-16, R-09 | `cmd/consensusctl/evidence_test.go:265` expects `evidence list` to be an unknown subcommand (exit 2); R-09 makes it valid, so an existing assertion must change, which C-02 forbids. | C-02 exception: that case changes to `evidence nope` with the same assertions (reason recorded); AC-16 names it. |
| CA-CR-02 | major | R-07, T-20, A-03 | No AC or mutant checks the server read, write, idle and header limits. | New AC-17 on the server constructor that `cmd/node` uses (slow body, idle connection, header over the limit, field values); mutants M20, M21. |
| CA-CR-03 | major | A-01, A-02, R-06, AC-03, AC-13 | `encoding/json` matches member names case-insensitively (`{"KEY":…}`, mixed-case duplicates pass); a lone surrogate escape (`\ud800`) decodes silently to U+FFFD; the CLI `json.Marshal` replaces invalid bytes. | A-01, A-02: exact member names, lone surrogates rejected; AC-03 (c) new bodies; AC-10 (d) CLI argument not valid UTF-8 → exit 2; mutants M18, M19, M22. |
| CA-CR-04 | major | AC-11 (a), A-09 | `tps` ± 0.01 against rounded printed values fails correct runs; the 300 ms lower bound of `mean_commit_ms` can fail by truncation. | `tps` from the unrounded duration; check ± 0.05 against the printed values; lower bound 290. |
| CA-CR-05 | minor | R-08 | `net/http` writes some answers before the handler (400 for a bad request line or HTTP/1.1 with no Host, 431 for large headers) in plain text. | R-08 limited to answers of the handler; the server-level answers are listed as exceptions. |
| CA-CR-06 | minor | R-05, AC-06 | The order of the checks is not given; a global 415 before routing breaks AC-06 and `api_test.go:73-81`. | Order stated: 421 → 404/405 → 415 → 413 → 400 → node call (A-04, R-05). |
| CA-CR-07 | minor | A-03, `api.Source`, AC-02 (e) | Who sets the 5 s deadline is not stated; the loop can add a transaction after the handler gave 503 (silent accept). | The handler sets the 5 s deadline; §Security residual with the client recovery (a retry gives 202 pending or 409). |
| CA-CR-08 | minor | AC-12, RAT-69 | Both variants use a peer that is not started; RAT-69 names a slow peer (connected, not reading). 6000 sequential POSTs in 15 s under `-race` can be slow. | AC-12 (c): connected peer that does not read; AC-12 (b) permits concurrent clients. |
| CA-CR-09 | minor | AC-10 (b) | A fake source cannot make 409/400/404 for `status` or `evidence list`. | AC-10 (b) uses a test server with fixed problem answers and lists the codes per command. |
| CA-CR-10 | minor | AC-07 | "each error case … that a real node can give" and "base form" have no list and no fixed oracle; `ErrMempoolFull` is not checked on a real node. | AC-07 lists the cases and the fixed member lists; AC-07 (b) fills the pool of a node that cannot commit (peers not started). |
| CA-CR-11 | note | R-11, A-07 | `transport_test.go:157-168` sends a frame that does not decode. | A frame that does not decode is a non-`Tx` frame; the classification never panics. |
| CA-CR-12 | note | AC-01 (c) | The escape text is ambiguous. | Escape spelled out. |
| CA-CR-13 | note | A-11 | `Query` text "beside the C2 row" can change frozen text. | A separate clarification block in `contracts.md`, written by the coordinator. |
| CA-CR-14 | note | A-05 | For an absolute-form request target, `r.Host` comes from the URL. | A-05: the check reads `r.Host`. |
| CA-CR-15 | note | R-12, `Query` | `node.Height()` stops the node on a store error. | `Query` text names the fail-stop exception. |

### Round 2 — goal r2 — FAIL
Reviewer: new `proven:reviewer` (Opus), agent ada298b8d741589aa, 2026-12-13. Read-only; no test run; `net/http` statements from library knowledge.
Round 1 remedies: CA-CR-01..CA-CR-09 and CA-CR-11..CA-CR-15 remedied (checked against code: `evidence_test.go:265`, AC-11 (a) worst-case error ≈ 0.033, check order against `api_test.go:73-81`, `TestQueueDrop` frame `[]byte{1}`); CA-CR-10 remedied with a wrong case (CA-CR-16); CA-CR-05 partly (CA-CR-18).
Trace check: each clause in its source; RAT-68 (R-02, AC-02, AC-07 (b)), RAT-69 (R-11, AC-12), RAT-105 (1) (R-04, AC-04, AC-10) and the kv-app row (`Get` through `Query`) taken; no scope beyond the profile; A-01..A-12 conform to §5.4 item 4; no owner-reserved item; no frozen-contract change.

| ID | Severity | Location | Finding | Remedy in r3 |
|---|---|---|---|---|
| CA-CR-16 | major | AC-07 (a) | `..x` is a valid A-01 key (`internal/app/tx.go:31-46`), so a correct node gives 404, not 400. | Case changed to `/kv/a%2Fb` (400). |
| CA-CR-17 | major | C-02, AC-16 vs R-05, A-05 | `internal/runtime/ws_test.go:515` uses `httptest.NewRequest` (Host `example.com`); with the Host rule it gets 421 and its assertion (lines 525-528) fails; the `fakeSource` types in `internal/api` tests must add the new methods to compile. | C-02 names the setup-only changes: Host `127.0.0.1` on such requests; the two new methods on the test fakes; assertions unchanged. |
| CA-CR-18 | minor | R-08, R-05 | Other `net/http` server-level answers (417, 501, 505, 400 for bad header characters, `OPTIONS *`) come before the handler and the Host check. | R-08 exceptions are examples, not a closed list, with these cases; R-05 notes that server-level answers come before the Host check. |
| CA-CR-19 | minor | AC-01, AC-05, AC-09 (c), AC-10 (a) | "body exactly" is ambiguous (spaces; `json.Encoder` trailing newline). | AC preamble: JSON-equal with exactly the members and values; one trailing newline permitted. |
| CA-CR-20 | minor | AC-01, A-01, A-02 | Only negative surrogate cases; an implementation that rejects all U+FFFD or all surrogate escapes passes. | AC-01 (e): escaped surrogate pair, escaped U+FFFD, raw EF BF BD → 202. |
| CA-CR-21 | minor | §Interface contracts (`api.Source` runtime part) | No AC checks that the runtime returns the context error when its loop does not run. | AC-18: runtime call with a 200 ms context before `Run` and after `Run` ended → context error within 1 s; mutant M23. |
| CA-CR-22 | minor | AC-12 (b) | Non-`Tx` frames for the down node 3 accumulate (≈ 20/s); a slow run can fill 4096 without `Tx` frames. | AC-12 (b): node 3 starts not later than 60 s after the cluster start, else the run is not valid. |
| CA-CR-23 | minor | A-09, §Security | Polling each pending key every 100 ms through the loop at 1000 tx/s loads the loop (≈ 10–20k calls/s); a `GET /kv` flood is not a named residual. | A-09: poll `/status` each round, poll keys only when the height increased, ≤ 8 requests in flight; AC-11 (a) test server height rule; §Security residual. |
| CA-CR-24 | minor | §Interface contracts vs C-02 | Changing `Dropped()` to non-`Tx` only weakens `internal/transport/tt_test.go:515` (its frames are `FrameTx`). | `Dropped()` stays the total; new `TxDropped()`; non-`Tx` drops = difference (R-11, A-07, AC-12). |
| CA-CR-25 | note | AC-03 (b), AC-17 (d) | The server can reset the connection after 413/431 while the client still writes. | Raw TCP; read the answer while writing. |
| CA-CR-26 | note | A-07, R-11 | "not delayed in order" cannot hold while a `Tx` write blocks the connection; "share" is a fixed bound. | Wording: no non-`Tx` frame is dropped because of `Tx` frames; non-`Tx` frames keep their order; bound 1024. |
| CA-CR-27 | note | §Security residual | "never a second commit" is false after the 100-height window. | "within the committed window of 100 heights". |
| CA-CR-28 | note | A-05, AC-04 (c), §Interface contracts, R-03, CLI | Other forms of `::1`; fake `Query` result for `/kv/a`; 404/405 and the existing 500 of `GET /evidence` not listed; `.`/`..`/empty key path rule; CLI key escaping; `main_test.go:58` `{"put"}` now a usage error. | Each clarified in r3 (A-05 IPv6 forms; AC-04 fake result; code lists with 404, 405, 500; R-03 path note; A-08 `url.PathEscape`; `{"put"}` keeps its assertion, exit 2). |

### Round 3 — goal r3 — FAIL
Reviewer: new `proven:reviewer` (Opus), agent a05197b318c4eb789, 2026-12-13. Read-only; no test run.
Round 2 remedies: CA-CR-16..CA-CR-20, CA-CR-22, CA-CR-24..CA-CR-28 fixed (checked: `/kv/a%2Fb` gives key `a/b`; `ws_test.go:515` is the only `httptest.NewRequest`; `Dropped()` stays the total); CA-CR-21 and CA-CR-23 fixed in text with weak oracles (CA-CR-30, CA-CR-31). Round 1 spot checks hold.
Trace check: each clause in its source; RAT-68, RAT-69, RAT-105 (1) taken; tcp-transport goal (line 45) gives the `Tx` queue to this task; A-05, A-07, A-08, A-09 conform to §5.4 item 4; no owner-reserved item; no frozen-contract behavior change.

| ID | Severity | Location | Finding | Remedy in r4 |
|---|---|---|---|---|
| CA-CR-29 | major | §Interface contracts (`api.Source` runtime part), R-12, AC-18; NFR-02 | Only the caller side is fixed. A loop that sends the answer on an unbuffered channel blocks for ever when the caller's context ended after the loop took the request (client disconnect cancels `r.Context()`); the node then stops with no fail-stop and no log. No AC catches it. | §Interface contracts: the loop never blocks on an answer (answer channel with room for it, or the answer is dropped); AC-18 (c) with a loop hold seam and a cancelled caller; mutant M24. |
| CA-CR-30 | minor | AC-18, M23 | A buffered request channel hides M23 for 2 calls; after `Run` ended `node.ErrStopped` is also correct; the goroutine oracle can fail when other goroutines end. | AC-18: 1000 concurrent calls; (b) accepts `DeadlineExceeded` or `ErrStopped`; oracle "≤ the value before". |
| CA-CR-31 | minor | AC-11 (a), A-09 | "≤ 8 in flight" seldom fails at 20 tx/s with instant answers; no check of "read keys only when the height increased". | AC-11 (f): answers held 200 ms at rate 100 → ≤ 8 in flight; height constant 1 s → no `GET /kv` in that second; mutants M25, M26. |
| CA-CR-32 | note | AC-05 | `GET /kv` → 503 on the loop deadline is not tested. | AC-05: `/kv/slow` (fake blocks) → 503 within 6 s. |
| CA-CR-33 | note | AC-12 (b), A-12 | Its bounds can exceed the 180 s runtime-test budget. | A-12: AC-12 (b) has its own budget of 300 s. |
| CA-CR-34 | note | A-05 vs `cmd/node/main.go:133` | `resolveHTTP` accepts any `IsLoopback()` address (possibly IPv4-mapped forms); such a genesis `http_addr` gives a node whose own address gets 421. | A-05 residual sentence (use `127.0.0.1`, the default genesis form). |

### Round 4 — goal r4 — PASS
Reviewer: new `proven:reviewer` (Opus), agent ac568c52adfecad47, 2026-12-13. Read-only; no test run. Candidate: the r4 text in the working tree.
Round 3 remedies: CA-CR-29..CA-CR-34 remedied (M24 fails AC-18 (c); AC-18 accepts `ErrStopped` after `Run`, `runtime.go:166`; M25 exceeds 8 in flight in (f1), M26 reads keys before 2.0 s in (f2), (f2) cannot be flaky because each `GET /kv` follows the height switch; (a)–(d) agree with the poll rule; `/kv/slow`; AC-12 (b) 300 s; A-05 residual agrees with `resolveHTTP`).
Trace check: AC-05 (C6 `contracts.md:245`, F-21), AC-11 (NFR-10 `project.md:131`, F-21), AC-18 (R-02, R-12) cite clauses that are in their sources; A-05, A-09, A-10, A-12 conform to §5.4 item 4; no owner-reserved item (`project.md:323`); C1, C2, C3, C4, C10 unchanged; the Host rule does not break `compose-smoke` (`e2e/compose_test.go:74`, clients on `127.0.0.1`).

| ID | Severity | Location | Finding | Remedy in r5 |
|---|---|---|---|---|
| CA-CR-35 | minor | A-09, AC-11 (f2) | The poll rule does not say what happens before the first height read. | A-09: `GET /status` before the first submission to an address; with no height seen, a key waits for an increase over the first height read after its submission; (f2) states D = 300 ms. |
| CA-CR-36 | minor | A-09, R-10, AC-11 (f1) | What the generator does when the 8-request limit holds a submission is not given. | A-09: a held submission waits; no submission starts after `--duration`; `submitted` can be less than rate × duration; (f1) oracle: no `POST` later than 2.3 s, exit 0. |
| CA-CR-37 | minor | §Delegated choices, AC-18 (c), AC-12 (b), AC-11 (e) | If the loop takes no requests during the block-interval pause, AC-18 (c) "within 1 s" can fail on that implementation. | §Interface contracts: the loop takes requests also during the pause; AC-18 (c) uses the 1 s pause. |
| CA-CR-38 | note | AC-14 M23 vs AC-18 | A request channel of capacity ≥ 1000 makes M23 equivalent. | AC-18 uses more calls than the channel capacity; the evidence records it. |
| CA-CR-39 | note | A-12 | Per-test ceilings can sum to more than the `go test` default 10 min. | A-12: typical sum of the new runtime tests ≤ 360 s; the package stays inside 10 min. |

Contract status after round 4: r5 (= r4 plus the round 4 minor remedies and notes only) `ready` under the mandate (input contract §5.4 item 6).

## Code review (delivery)

### Round 1 — candidate 8f29322 — CHANGES_REQUIRED (general and security reviews)
Two new `proven:reviewer` agents (Opus), independent, read-only tools: a general code review and a security review of TB-4 (delivery policy §4: a change across a trust boundary). Inputs: goal r5, contracts.md r21, ADR-0001..0003, threat model, `review-evidence/` (base 100c7bc, candidate 8f29322, 21 paths), evidence of `state.md`. Both verdicts: CHANGES_REQUIRED (1 major each, the same defect). No contract violation and no way around the TB-4 protections found.

| ID | Severity | Ref | Finding | Disposition |
|---|---|---|---|---|
| CA-CODE-01 = CA-SEC-01 | major | AC-01 (c), (e); R-01, A-01, T-21 | The AC-01 (c), (e) bodies use raw UTF-8, not the `é`, `😀`, `�` escapes that the AC sets; no valid body with a `\u` escape is tested; a decoder that rejects each escape passes all tests. | Accepted. Repair: the AC bodies exactly as written, fuzz seeds, mutant M27 (reject valid escapes) must be killed. |
| CA-CODE-02 | minor | AC-12 (b), A-12, RISK-28 | AC-12 (b) passes with M13 (shared queue): the counters are read before a consensus frame for node 3 meets the full queue. | Accepted. Repair: keep node 3 down until node 0 height grows by ≥ 2 after the burst, then read the counters; M13 must fail AC-12 (b). |
| CA-CODE-03 | minor | R-11, A-07 log | The non-`Tx` drop log steps use the total `dropped`; after `Tx` drops the first vote drop is not logged. | Accepted. Repair: log steps of non-`Tx` drops from their own count. |
| CA-CODE-04 | minor | evidence | `state.md` said I1-test-race was uncached; 11 of 18 packages were cached. The runtime tests build `cmd/consensusctl` inside the test (not in the cache key). | Accepted. `state.md` corrected; the final full suite runs with `-count=1` (`test-linux`, and an uncached `go test -race -count=1 ./...` record on the new candidate); AC-10 run with `-v` to show no skip. |
| CA-CODE-05 | minor | AC-10 (a) | The CLI tests use a fixed handler, not `api.Handler` with a fake source as AC-10 (a) sets. | Accepted. Repair: AC-10 (a) against `httptest.NewServer(api.Handler(fake))`. |
| CA-CODE-06 | note | RFC 9110 §9.1; base behavior | `HEAD` on the GET endpoints changed from 200 (base `ServeMux`) to 405. | Coordinator decision: repair. `HEAD` is the GET method without a body (RFC 9110), not a wrong method under A-04; keep the base behavior; `Allow` lists `GET, HEAD`. No contract text change (C6 r21 "wrong method" stays true). |
| CA-CODE-07 = CA-SEC-02 | note / minor | AC-13, T-21 | `FuzzTxRequest` execs stop after about 3 s (input minimization). | Accepted. Record a run with `-fuzzminimizetime 0` and a fixed exec count. |
| CA-CODE-08 | note | C-02 | The first writer `select` also prefers other frames over replies and cancel. | Accepted (smaller form): the priority only between the other-frames queue and the `Tx` queue. |
| CA-SEC-03 | minor | T-20, T-21 | No test of a chunked or `Expect: 100-continue` large body, an escaped duplicate member name, or a duplicate `charset` parameter. | Accepted. Add the four tests. |
| CA-SEC-04 | note | A-05 | `strings.EqualFold` accepts `localhoſt` (U+017F); reachable only by a local process. | Accepted. ASCII-only compare; unit cases `localhoſt`, `localhost.` → false. |

### Round 2 — candidate 36924ed — PASS (general and security reviews)
Two new `proven:reviewer` agents (Opus), independent, read-only tools (delivery session 2). Inputs: goal r5, contracts.md r21, ADRs, threat model, backend conventions, `review-evidence/round2/` (base 100c7bc, candidate 36924ed, 21 paths, `diff-r1.patch`), `evidence.json` with the full regression on 36924ed (all REG steps exit 0), round 1 findings. Both verdicts PASS: 0 blocker, 0 major. Each round 1 finding checked in the code and closed. No way around the TB-4 protections; no peer path that drops a non-`Tx` frame; no unnecessary code.

| ID | Severity | Ref | Finding | Disposition |
|---|---|---|---|---|
| CA-R2-01 | minor | AC-17 (b) | The slow body is 30 spaces (always 400), so the "fake source gets no call" check cannot fail. | Accepted. Repair R2: the slow body is a valid `POST /tx` body padded to 30 bytes; the mutant M20 (no `ReadTimeout`) must fail the no-call check. |
| CA-R2-02 | minor | AC-14, AC-15 | 18 mutants and the AC-15 digest compare ran on candidate 1 only. | Accepted. All mutants M1–M29 and the AC-15 compare run again on the repair candidate. |
| CA-R2-03 | note | A-09 | `load`: a transport error or timeout on `POST /tx` counts as neither accepted nor rejected. | Recorded; A-09 is silent; the output fields are as A-09 defines; no change. |
| CA-R2-04 | note | A-09 | The `--wait` period starts after the answer of the last submission; a held answer extends the run up to the 10 s client timeout. | Recorded; never a wrong exit 0; no change. |
| CA-R2-05 | note | — | `cmd/consensusctl/main.go` package comment says "two commands". | Accepted. Repair R2: correct the comment. |
| CA-R2-06 | note | C6 r21 | `HEAD` on the GET endpoints is not named in C6. | Recorded; kept as the round 1 decision CA-CODE-06: `HEAD` is the GET method without a body (RFC 9110), so C6 r21 stays true; no contract change. |
| CA-R2-07 | note | baseline | `BASE-test-race` ran on f66c320 (code = base 100c7bc) with cached packages. | Recorded; the uncached Linux suite and the `-count=1` runs cover the candidate; no effect. |
| CA-R2S-01 | minor | T-18..T-22, T-31 | The threat model T-21 names `DisallowUnknownFields` (not used); no text for the local loop flood or the `Tx` queue protection. | Accepted. Threat model r13 (T-20, T-21, T-31), RAT-169. Status column kept `open` as for all rows (project convention). |
| CA-R2S-02 | note | Q-022 | The CLI writes a server `detail` to stderr without a control-character filter; only a local impostor on the API port can use it. | Recorded; accepted residual of no authentication (Q-022); no change. |
| CA-R2S-03 | note | AC-13 | The fuzz oracle (`json.Unmarshal` to a map) cannot see accepted duplicates or lone surrogates. | Recorded; AC-13 asks only the round-trip property; the AC-03 table tests and mutants M6, M19 cover these cases. |
| CA-R2S-04 | note | A-05 | An absolute-form request target sets `r.Host` from the URL; a browser never sends it. | Recorded; A-05 design; not a T-19 bypass; no change. |

Repair round R2 (commits 1ae87e1, cebecbe): CA-R2-01, CA-R2-05 repaired; CA-R2-02: all mutants M1–M29 and the AC-15 compare ran again on cebecbe (29 of 29 killed; digests equal). First repair form could not fail the no-call check (the client stopped at 15 s before the body completed); coordinator decision: AC-17 (b) unchanged, the test sends to the end; M20 then fails both assertions.

### Round 3 — candidate cebecbe (repair R2 delta and candidate 3 evidence) — PASS
One new `proven:reviewer` (Opus), independent, read-only tools. Inputs: goal r5 (AC-14..AC-17), `review-evidence/round3/` (identity, `diff-r2.patch` 2 files, `diff-full.patch` 21 paths), `evidence.json`, logs, mutant and digest notes. Verdict PASS: 0 blocker, 0 major, 0 minor. Round 2 coverage of the unchanged 19 paths stands (the code of those paths is equal at 36924ed and cebecbe).

| ID | Severity | Ref | Finding | Disposition |
|---|---|---|---|---|
| CA-R3-01 | note | AC-17 (b) | The failure message says "no error answer came", but the test times only the close; a server that answers 4xx and keeps the connection open fails the test (stricter than the AC). | Recorded; stricter than the AC and `net/http` closes; no change. |
| CA-R3-02 | note | AC-17 (b), RISK-39 | Margin about 2 s (server closes at about 10 s, bound 12 s, clock starts before the headers). | Recorded in RISK-39; all recorded runs pass. |
| CA-R3-03 | note | minimality | Test helper `end` struct and `done` flag can be simpler. | Recorded; test code only; no change. |
| CA-R3-04 | note | AC-14 | M21 is killed by the field check, so the 431 part never runs against it. | Recorded; AC-14 needs one failing AC test. |
| CA-R3-05 | note | identity | The reviewer could not run Git for the code equality of the recorded commits. | Checked by the coordinator: `git diff --stat cebecbe <rev> -- . ':!proven'` empty for bac45f6, 03e9a47 and HEAD. |
