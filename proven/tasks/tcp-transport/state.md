# Task state: tcp-transport

Status: done
Previous status: in-progress (delivery session 3: regression steps complete, code review round 2 PASS, done gate PASS at ca87763)
Previous status: blocked (Docker daemon not running; OQ-62 answered on `main` 30f9bef: Docker started)
Previous status: in-progress (delivery sessions 1 and 2)
Previous status: ready (issue session, goal r2)
Last updated: 2026-12-12 (delivery session 3, `/proven:deliver tcp-transport --factory`)
Branch: `factory/tcp-transport` from `main` 8621673
Plugin version: 3.15.0
Mode: factory, mandate profile r10 (mandate Q-068, Q-069, Q-073; budget Q-081; fuzz times Q-083; checkpoints Q-088; Q-089)
Model confirmation: issue session (`/proven:elicit tcp-transport --factory`, driver record `proven/factory/sessions/dd600025-dd0b-474a-8ac9-edd991e3ecf1.json`): coordinator ok, `proven:reviewer` claude-opus-5-5 ok, modelsOk true. Delivery session 1 (about 11:35Z–13:16Z, W1..W3, review round 1, clerk): NO driver record (`proven/factory/sessions/` has none; the driver stopped with the Claude Code restart, commit 4ed4d4e) — its work is not confirmed (delivery policy section 13). Delivery session 2 (driver record `proven/factory/sessions/424559f6-a8e6-4a38-9372-a773e4a880b9.json`): coordinator claude-opus-5-5 ok, `proven:integrator` claude-sonnet-5-5 ok, modelsOk true. Delivery session 3 (this session: coordinator claude-opus-5-5 from the runtime; `proven:integrator`, `proven:clerk`, two `proven:reviewer`): `pending (driver)`.
Contract: `goal.md` revision 2; approval: mandate r10, issue rule, contract review round 1 (PASS on r1; r2 = r1 plus the round 1 minor remedies and notes only; `review.md`). The owner approved the mandate, not this contract.
Project profile revision / architecture baseline: r10 / accepted (Q-050..Q-053)
Normative input identities: contracts.md r20 (r19 plus the section "C4 maximum frame size (revision 20)", A-01, RAT-107, written by the coordinator before the code); ADR-0002; ADR-0003 r2; ADR-0007 r4; threat model r10 (T-08, T-23, T-29); after review round 2: threat model r11 (T-08 mitigation and test text only, RAT-116)
Base commit: 8621673 (code outside `proven/` = 9983be4)
Candidate: f28541a16c10bf31e9c8de8f016d8f9ae7c194df

## Interface contracts
- C4 MaxFrameSize: `proven/architecture/contracts.md` r20, section "C4 maximum frame size (revision 20)", accepted (mandate), RAT-107. The text is the A-01 text of goal r2 (reviewed in contract review round 1).
- C2 `Network.Reply`: no text change (contracts r19 = r20 for C2); the delivery makes TCP agree with it (R-04).
- Transport-internal limits A-02, A-03, A-04: private constants in `internal/transport`; no shared contract (goal §Interface contracts).

## Design
No architect and no ADR: the goal fixes the observable behavior (R-01..R-08, A-01..A-04); the boundaries C2 and C4 keep their form; the internal structure (slot count, byte budget, reply queue) is delegated to the implementer inside one package (`internal/transport`) and does not change a layer or a shared protocol (ADR-0002, ADR-0003 r2 stay sufficient). The final review examines the concurrency of the internal design.

## Threat model
No new trust boundary, asset or untrusted input: TB-1, T-08, T-23, T-29 of threat model r10 already cover the inbound connection limit, the received-frame bound and the reply path. No threat model change.

## Baseline evidence
- Plan: BASE-test-race `go test -race -count=1 ./...` in the checkout at 8621673 before the first code change (`proven-check run --kind baseline`). The vulnerability scan and the full end-to-end suite (demo-smoke, compose-smoke) ran today on code 9983be4 (evidence task regression run, `proven/tasks/evidence/evidence.json` REG.*), so the "Without CI" rule needs no extra run.

## Work assignments
- W1 `proven:integrator` (Sonnet), checkout `/Users/romanmiakotin/factory/consensus` on `factory/tcp-transport`, sole writer of `internal/transport`, `internal/types/frame.go` (+ tests), `internal/runtime` tests (C-02). Acceptance AC-01..AC-09. Worktrees: `bin/tt-base` (9983be4, base digests), `bin/tt-mut` (candidate, AC-08 mutants, never committed).

## Candidate 6ef2295 (W1 result)
- Changed code paths (`git diff --stat 9983be4 6ef2295 -- . ':!proven'`): `internal/transport/transport.go`, `internal/types/frame.go` (MaxFrameSize 2 MiB), new tests `internal/transport/tt_test.go`, `internal/types/tt_frame_test.go`. Only C-02 paths. No existing test changed (C-04).
- Design (implementer summary, delegated): the reader checks the header length (1..MaxFrameSize, else close), reserves the length from a 32 MiB budget, then allocates; a pump goroutine moves frames from the 4096-frame inbox to `In()` and releases the budget when the runtime takes the frame. Inbound slots L = 2 × peers, taken at accept, freed after the reader ended and the connection closed; refusals counted separately (`InboundRefused`), logged on 1, 2, 4, 8, …. Each connection has a 4-frame reply queue; inbound connections have a reply-writer goroutine; outbound replies go through the session loop (single writer); a reply write error closes an inbound connection.
- Recorded runs (macOS, Go of the checkout):
  - BASE-test-race `go test -race -count=1 ./...` on b741925 (code = base 8621673), exit 0.
  - CAND-test-race `go test -race -count=1 ./...` on 6ef2295, exit 0 (includes `TestInProcessCluster`, `TestStartBarrier`, `internal/archtest`).
  - CAND-check `make check` on 6ef2295, exit 0.
  - AC09-digest-compare `diff` of 60 DIGEST lines base 9983be4 / candidate (happy, loss, partition, lockprops, allFaults without and with crashes × 10 fixedSeeds), exit 0 (C-05). Worktrees `bin/tt-base`, `bin/tt-cand` with an untracked digest test file, never committed.
  - AC09-time-cand: `go test -race -count=1 ./internal/transport/ ./internal/types/ ./internal/runtime/` 20.4 s; base 24.5 s (log `evidence/AC09-time-base.log`, item dropped from the record because it ran on the dirty base worktree); transport package 1.8 s → 8.0 s, so the new tests add about 6 s (A-08 ≤ 60 s).
  - AC-08: 12 of 12 mutants killed (`evidence/AC08-mutants.md`, `evidence/mutants/`), worktree `bin/tt-mut`, never committed.
- Not run yet: the full regression run (demo-smoke, compose-smoke, vuln, secrets, fuzz, test-linux, sim-full).

- Full regression run (clerk, `proven-check regress tcp-transport`, on a1fae41 = same code): static 0, vuln 0, secrets 0, test-race 0, test-linux 0, sim-full 0, fuzz (30 s per target) 0, demo-smoke 0, compose-smoke 0.
- Review round 1 (general + security, two new Opus reviewers): CHANGES_REQUIRED, 0 blocker, 2 major (TT-R1-01 frame dropped after a full read; TT-S1-01 no body read deadline, budget held for all time). Dispositions in `review.md`. New mandate decision RAT-115 (body read deadline 5 s).

## Repair round 1 (W2)
- W2 `proven:integrator` (Sonnet), same checkout, sole writer of `internal/transport` (code and tests). Items: TT-R1-01, TT-S1-01 (RAT-115), TT-S1-03 (+ mutants T10a, T10b), TT-R1-04, TT-R1-07. Then a new candidate, CAND-* runs again, mutant run again for the touched pairings, the full regression run on the last candidate, review round 2.
- Backlog (pre-existing, outside the scope): TT-S1-05 accept loop stops on any `Accept` error.

- W2 result: code candidate 9daa027 (evidence commit 75434f0). TT-R1-01 test `TestTT_R1_01_FullFrameDeliveredAfterConnectionFails` (failed on the old reader: 4097 of 4098 frames), TT-S1-01 `TestTT_S1_01_StalledBodyReleasesBudget` (n = 10, 16 stalled connections, timeout lowered to 1 s; failed without the deadline), TT-S1-03 `TestTT_S1_03_OversizeHeaderAllocatesNothing`, TT-R1-04 AC-04 (d) stronger, TT-R1-07 comment. W2 also removed the `<-broken` wait of the outbound session exit (a session after a failed write no longer waits for a reader that is blocked on a full inbox; it redials) — no test yet. CAND-test-race 0, CAND-check 0, AC09-time-cand 0 (13.8 s), AC09-digest-compare 0, regress 9 steps 0 (test-race step 14 s: Go test cache of the same code after CAND-test-race `-count=1`; W2 ran extra `go test` load during the fuzz, demo-smoke and compose-smoke steps — the steps passed; the last candidate gets a clean run). Mutants: T3–T8, T10, T11, T10a, T13, T14 killed; T10b (allocate after the check, before the reservation) survives.

## Repair round 2 (W3)
- W3 `proven:integrator` (Sonnet), same checkout, sole writer of `internal/transport/**`: a test that kills T10b (allocation bound while the budget is full); a test for the redial of an outbound connection while the inbox is full (the removed `<-broken` wait). Then CAND-* again, the full regression run alone, review round 2.

- W3 result (session 1): code candidate f28541a (evidence commits ab87433, 9b48064): tests for T10b and the redial with a full inbox (T15); CAND-test-race, CAND-check, AC09-time-cand, AC09-digest-compare, regress 9 steps all exit 0 on f28541a; review package `review-evidence/diff-full.patch`, `diff-round2.patch`. Review round 2 not started.

## Delivery session 2 (resume, 2026-12-12)
- Reconcile: checkout switched to `factory/tcp-transport` (HEAD 9b48064, code = f28541a, clean); `proven-check project` PASS (19 warn: nested and stale worktrees, old tasks); `proven-check task --gate review` PASS on f28541a.
- Decision (coordinator): session 1 has no model confirmation, so its evidence and its review round 1 are not confirmed. The code f28541a stays the candidate input, but this session does again all work that depends on a model: every recorded run (baseline, CAND-*, AC-08 mutants, AC-09 digests and time, the full regression run with `--fresh`) by a new `proven:integrator` (W4), the review package by a new `proven:clerk`, and a full independent code review of the whole diff 9983be4..f28541a by new `proven:reviewer` agents (general and security). The authorship of the code by session 1 stays unconfirmed; the full review of the whole diff in this session is the control. Round 1 findings stay in `review.md` as history; the new reviewers check them again.
- W4 `proven:integrator` (Sonnet), checkout `/Users/romanmiakotin/factory/consensus` on `factory/tcp-transport`, no code change; worktrees: new `bin/tt-base2` at 8621673 (baseline run), `bin/tt-base` (9983be4) and `bin/tt-cand` (f28541a) for digests, `bin/tt-mut` (f28541a) for mutants, never committed. Acceptance AC-01..AC-09.

- W4 result (this session, on code f28541a; evidence commit 757ab17, then merge of `main` ebd6196, which changes only `proven/`):
  - BASE-test-race `go test -race -count=1 ./...` in `bin/tt-base2` (8621673), exit 0, 214 s.
  - CAND-test-race `go test -race -count=1 ./...`, exit 0, 204 s. CAND-check `make check`, exit 0.
  - AC-09: AC09-time-cand exit 0, 13.1 s (transport 8.7 s; base transport 1.7 s, `evidence/AC09-time-base.log`): the new tests add about 7 s (A-08 ≤ 60 s). AC09-digest-compare exit 0 (60 = 60 DIGEST lines, C-05). `evidence/AC09-diff-stat.txt`: only C-02 paths (`internal/transport/transport.go`, `internal/transport/tt_test.go`, `internal/types/frame.go`, `internal/types/tt_frame_test.go`). No existing test changed (C-04).
  - AC-08: 17 of 17 mutants killed (T1..T15, T10a, T10b), `evidence/AC08-mutants.md` §Session 2 re-run, logs `evidence/mutants/<T>.log`; `bin/tt-mut` clean.
  - Regression steps with `--fresh`: static 0, vuln 0, secrets 0, test-race 0 (13.7 s; 15 of 17 packages from the Go test cache — the table command has no `-count=1`; CAND-test-race is the uncached run of the same code), sim-full 0, fuzz 0 (552 s, 30 s per target), demo-smoke 0; test-linux 2 and compose-smoke 2: Docker daemon not available (logs `evidence/REG.test-linux.log`, `REG.compose-smoke.log`). Not a code failure; not retried.
- Gate: `proven-check task tcp-transport --gate review` FAIL (REG.test-linux, REG.compose-smoke exit 2). The reviewer is not started (delivery policy section 1).
- Note (W4): the session 1 compose-smoke pass took 8 s; the e2e test uses `-count=1` and an image that was built before, so this is possible, but it is from an unconfirmed session and is replaced by the next run.

Next (after Docker Desktop runs): `/proven:deliver tcp-transport --factory` — (1) integrator: `proven-check regress tcp-transport --step test-linux`, then `--step compose-smoke` (the other steps passed on the same code in this session); (2) `proven-check task tcp-transport --gate review` exit 0; (3) clerk: review package (full diff 9983be4..f28541a, changed paths, identity, contracts r20, evidence) and pre-review check; (4) two new `proven:reviewer` (general, security) for the full diff, with the round 1 finding IDs to check again; (5) verdict, repairs if needed, done gate, merge into `main`, smoke set.

## Delivery session 3 (resume, 2026-12-12)
- Driver record of session 2: `proven/factory/sessions/424559f6-a8e6-4a38-9372-a773e4a880b9.json`: coordinatorOk true (claude-opus-5-5), `proven:integrator` claude-sonnet-5-5 ok, modelsOk true. The W4 evidence of session 2 is confirmed. This session (3): coordinator claude-opus-5-5 from the runtime; `pending (driver)`.
- Reconcile: checkout on `factory/tcp-transport`, merge of `main` d8ae828 (only `proven/factory/` records); code outside `proven/` = f28541a; `proven-check project` PASS (0 fail, 11 warn: nested and stale worktrees, the two Docker step exits).
- W5 `proven:integrator` (Sonnet), same checkout, no code change: `proven-check regress tcp-transport --step test-linux`, then `--step compose-smoke`; then `--gate review`.
- W5 result (commit 95b2548; runs recorded on e4ae8a4, code = f28541a): REG.test-linux `make test-linux` exit 0, 212 s (Linux, pinned golang container); REG.compose-smoke `make compose-smoke` exit 0, 4.3 s (the image build used the Docker layer cache of the same source; `docker compose down -v`, `up -d`, status poll from the host; log `evidence/REG.compose-smoke.log`). All 9 regression steps now have exit 0 on code f28541a. `proven-check task tcp-transport --gate review` PASS (0 fail, 0 warn).
- Review package (new `proven:clerk`, commit dc417c6): `review-evidence/session3/` (identity, full diff 9983be4..f28541a 1484 lines, changed paths, contract line ranges, evidence summary, AC-to-test map). Identity: tree ad93d9f = `evidence.json` candidate tree; status clean; no untracked files in scope. Clerk notes: the header lines of `evidence/AC08-mutants.md` from session 1 give 12 and 14 mutants (history); the session 2 section gives 17 of 17 killed.
- Review round 2 (final, full diff): two new `proven:reviewer` (Opus), general (IDs TT-R2-*) and security (TT-S2-*), started together; no author rationale given; round 1 IDs to check again.
- Review round 2 result: general PASS (0 blocker, 0 major, 2 minor, 5 notes), security PASS (0 blocker, 0 major, 1 minor, 4 notes); combined PASS; recorded with `proven-check set --review PASS --blocker 0 --major 0 --round 2`. Dispositions in `review.md` §Round 2. Records changed (no code change): `identity.md` correction (TT-R2-01; coordinator identity check: 2e9d0e9, e4ae8a4, HEAD = f28541a outside `proven/`); RISK-34, RISK-19, RISK-11 history (`risks.md`); threat model r11 T-08 (RAT-116); three carried checks to block-sync (`plan.md`, RAT-117); requirements rows `verified`. Stays recorded: TT-R2-02 (weak `+1` case of the allocation test, minor), notes TT-R2-03/TT-S2-02, TT-R2-04, TT-R2-06, TT-R2-07.
- Security areas not applicable (security reviewer): injection, SSRF, CSRF/CORS, browser, file upload (no interpreter, HTTP or UI in the changed code); ASVS (Q-022); cryptography (C3 signatures not touched); secrets and personal data in logs (only addresses, counters and errors); migration and rollback (no release yet, ADR-0004). Security tooling: REG.vuln, REG.secrets, REG.static exit 0.
- Backlog (pre-existing, outside the scope): TT-S1-05 accept loop stops on any `Accept` error; TT-S2-05 Hello refusal log line not rate-limited.
- Done gate PASS (ca87763, then 7105026). Merge (W6 `proven:integrator`): `factory/tcp-transport` into `main` 96da457 (`--no-ff`, no conflict); `git diff --stat f28541a 96da457 -- . ':!proven'` empty. Smoke set on `main` (record `evidence/smoke-main.md`, commit 1efcfeb): `go build ./...` 0; `go vet ./...` 0; sim seed 42 determinism pair 0 (same digest); sim smoke test set (S-F stand-in, as in earlier merges) 0, 81 s; `make demo-smoke` PASS (`ok .../e2e 17.251s`). Not pushed.

## Change history
- 2026-12-12 — delivery start: branch, base, contracts r20 section (A-01), state.
- 2026-12-12 — issue session: goal r1 draft; contract review round 1 PASS (minor TT-C-01..TT-C-09, notes TT-C-10..TT-C-14); r2 `ready` under the mandate.
