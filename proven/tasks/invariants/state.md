# Task state: invariants

Status: done
Previous status: in-progress (delivery session 1); ready (issue session 2026-12-12); planned (plan; M6 after sim-faults, kv-app)
Last updated: 2026-12-12 (delivery session 1, `/proven:deliver invariants --factory`)
Branch: `factory/invariants` from `main` 970c7b0 (code outside `proven/` = 42d4bdc)
Plugin version: 3.15.0
Mode: factory, mandate profile r10 (mandate Q-068, Q-069, Q-073; budget Q-081; fuzz times Q-083; checkpoints Q-088; Q-089)
Model confirmation: issue session (3f9680a5): driver record `modelsOk: true` (coordinator, architect, two reviewers claude-opus-5-5). Delivery session 1: coordinator claude-opus-5-5 (runtime); subagents `pending (driver)`.
Contract: `goal.md` revision 3; approval: mandate r10, issue rule, contract review round 2 (PASS on r2; r3 = r2 plus the round 2 minor remedies and notes only; round 1 FAIL on r1; `review.md`). The owner approved the mandate, not this contract.
Project profile revision / architecture baseline: r10 / accepted (Q-050..Q-053)
Normative input identities: contracts.md r20 (no change in this task, C-01); ADR-0002 r4; ADR-0003 r2; ADR-0007 r4; skeleton.md DRV-23; threat model r12 (no change)
Base commit for delivery: 970c7b0 (`main`; code outside `proven/` = 42d4bdc; `git diff 42d4bdc 970c7b0 -- . ':!proven'` is empty)
Candidate: 1af7cf3 (code commit a848662; `git diff a848662 1af7cf3 -- . ':!proven'` is empty)
Previous candidate: 8ba631f (code 2687226; code review round 1 INSUFFICIENT_EVIDENCE)

## Work log (session 1)
- Integrator slice 1 (`proven:integrator`, Sonnet; agent af00f785c3008d191): oracles 9aa63af, tests ca7ea65, evidence ba4c02d. Baseline runs on c061952 (code = base): BASE-test-race, BASE-sim-test-race (164.4 s), BASE-quick (2.9 s), BASE-sim-full (2.0 s), all exit 0. Mutants M1..M19 killed (`evidence-notes/mutants.md`, on ca7ea65).
- Coordinator acceptance of slice 1: three gaps — seed counts reduced under A-07 without the >90 s condition; unused test option `noTimeBound`; no R-06 part attribution of the existing `liveness` tests (goal §Verification, RISK-37).
- Integrator repair (agent a7c3ceea6e299ec94): code 2687226 (contract seed counts, `noTimeBound` removed, `logLiveness` log lines in existing tests, no assertion change; `TestINV_FullModeRatio` behind the test flag `-inv.fullratio`), evidence 8ba631f. Liveness attribution: 63 `liveness` runs, all part (a), none part (b). Full-mode ratio: largest gap/bound 0.00185 (seed 620), all 1000 seeds `short`. Mutants not run again: the repair changed no assertion of a paired test (note in `mutants.md`).
- Clerk (agent a34a75538815092ca): candidate checks on 8ba631f — CAND-test-race 0 (181 s), CAND-sim-test-race 0 (238.5 s; +74.1 s over base, AC-11 limit 90 s), CAND-quick 0 (6.5 s), CAND-check 0, CAND-seed42 0, CAND-golden-diff 0, CAND-ac06a-table 0, CAND-sim-full 0 (4.4 s); CAND-liveness-attribution and CAND-fullmode-ratio on 2687226 (same code) 0. Full regression `proven-check regress invariants`: static, vuln, secrets, test-race, test-linux, sim-full, fuzz, demo-smoke, compose-smoke all exit 0 (the step test-race used the Go test cache: same inputs as CAND-test-race, which ran without the cache). Evidence a3c709a; review package `review-evidence/round1/` (240a45d).
- Code review round 1 (new `proven:reviewer`, Opus; agent a075f74f5529c4516): INSUFFICIENT_EVIDENCE, 0 blocker, 1 major (INV-R1-01 stale mutant evidence), 6 minor, 5 notes (`review.md`).
- Integrator repair round 1 (agent a75cdf92317b368b7): code a848662 (INV-R1-05, -06, -08, -10, -11), evidence 1af7cf3: M1..M19 killed on a848662 with patch and log each (`evidence-notes/mutants/`); CAND-ac06e, CAND-ac06i, BASE-ac06b-third (worktree `bin/inv-base2` at 970c7b0 with one temporary test file, never committed), BASE-sim-test-race again (clean worktree `bin/inv-base3`, 177.5 s). AC-11 candidate timings vary with host load (+4 s, +40 s, +147 s); a paired recorded measurement follows.
- Clerk run 2 (agent ad49fdf9565c88d88), on code a848662: AC-11 pair on a quiet host — BASE-sim-test-race 189.7 s (worktree `bin/inv-base3` at 970c7b0), CAND-sim-test-race 203.2 s, +13.6 s (limit 90 s); CAND-test-race, CAND-quick (3.3 s; base 2.9 s), CAND-check, CAND-seed42, CAND-golden-diff, CAND-sim-full (1.8 s; base 2.0 s), CAND-ac06a-table, CAND-liveness-attribution, CAND-fullmode-ratio, CAND-ac06e, CAND-ac06i all exit 0. Full regression, steps one at a time: static, vuln, secrets, test-race (198 s, no cache), test-linux, sim-full, fuzz, demo-smoke, compose-smoke all exit 0. Evidence 9a279be; round 2 package `review-evidence/round2/` (1fcb404).
- BASE-ac06b-third ran on the base plus one temporary test file (a dirty tree), so it is not a base run of the gate. The coordinator removed it from `evidence.json` (`proven-check set --drop`); its log `evidence/BASE-ac06b-third.log` and the test copy `evidence-notes/base-ac06b-third_test.go.txt` stay as the AC-06 (b) base calibration evidence (10/10 `liveness` with retransmission off, 10/10 pass with it on). Review gate: PASS.
- Code review round 2 (new `proven:reviewer`, Opus; agent ae9a6fd2cc2463de7) on candidate 1af7cf3 (code a848662): PASS, 0 blocker, 0 major, 2 minor (INV-R2-01 open, carried to byzantine-nodes, RAT-140; INV-R2-02 fixed in the note), 3 notes (INV-R2-03 fixed; INV-R2-04 carried; INV-R2-05 open, design choice). Identity confirmed before and after: `git diff a848662 HEAD -- . ':!proven'` empty.
- Completion: AC-01..AC-12 pass on the candidate (`evidence-notes/ac-evidence.md`, `mutants.md`); C-01 (no contract change), C-02 (paths `internal/sim`, `cmd/sim` tests), C-03 (golden diff empty, full mode 267317 events at base and candidate), C-04, C-05, C-06 (AC-11: sim package +13.6 s, quick 3.3 s, full mode 1.8 s; `go test -race ./...` exit 0). Security: no new trust boundary; untrusted frames into the equivocation oracle give no violation and no panic (AC-05 (d), M10); threat model unchanged (r12). No ADR (no architecture decision; the internal boundary is goal r3 §Interface contracts). Registers: invariants rows `verified`; F-13, NFR-01, NFR-02 `partial`; RISK-13 open (reduce delivered), RISK-37 monitor, no trigger; RAT-140, Q-119; OQ-67 (ratification RAT-131..RAT-140), OQ-68 (worktrees). `proven-check task invariants --gate done`: PASS.
- Temporary worktrees of this task (not removable by the driver rules; OQ-68): `bin/inv-base`, `bin/inv-mut`, `bin/inv-mut2`, `bin/inv-base2`, `bin/inv-base3`.
- Environment: macOS developer laptop, Go 1.27.5, local Docker; no CI (Q-038).

## Delivery plan (session 1)
- Design: no architect run. The contract gives the oracles, the honest-set field, the counts and the bound formula (R-01..R-10, A-01..A-09); the Go form is delegated (§Interface contracts). No ADR: no new boundary outside `internal/sim`, no change of an accepted decision. Contract-first: the internal boundary terms are goal r3 §Interface contracts, R-07, A-02, A-03, A-08; C1–C11 do not change (C-01).
- Work: one `proven:integrator` (Sonnet), sequential, in this checkout on `factory/invariants`; write paths `internal/sim/**`, `cmd/sim/*_test.go`; no other writer. Parallel work is not useful: all oracles share the sim recorder in one package.
- Baseline: the block-sync full regression run (`proven/tasks/block-sync/evidence.json`, steps static..compose-smoke, exit 0, 2026-12-12T17:30–17:43Z) is on candidate 051b84a; `git diff 051b84a 970c7b0 -- . ':!proven'` is empty, same tools, same day (delivery policy §4, recorded base run). This session records a baseline run of `go test -race ./...` and the AC-11 base durations on 970c7b0 before the code changes.

## Work and checks
- Liveness bound analysis (profile §Deferred topics, NFR-02): `proven:architect`, this session; corrected by the contract review round 1 (A-05; RISK-37).
- Contract review round 1 on r1 (new `proven:reviewer`, Opus): FAIL, 7 major (IN-C-01..IN-C-07), 7 minor, 1 note; remedies in r2.
- Round 2 on r2 (new reviewer): PASS, 0 blocker, 0 major, 9 minor, 5 notes; minor remedies and notes in r3; status `ready`.
- Registers: requirements invariants/R, C, A rows (`approved` / `assumed`, delivery `not started`); answers Q-117, Q-118; RAT-131..RAT-139 pending; RISK-37 new (monitor); RISK-13 (response in progress), RISK-21 history entries; plan row `ready`, carried check block-sync → invariants marked taken, two new carried checks (byzantine-nodes, mass-runner); profile task sequence row `ready`.
- Notes for the delivery: the reviewer of round 2 proposes two probes at the start (IN-C2-01: the AC-06 (b) third configuration; IN-C2-07: the AC-06 (e) faults that reach R0 ≥ 1); both are calibrations that the contract gives to the delivery (A-07).

Merge: `proven:integrator` (agent a1459c38777de3eab) merged `factory/invariants` into the local `main` (merge commit 67d287f, `--no-ff`, from 970c7b0); smoke set on 67d287f: `go build ./...` 0, `go vet ./...` 0, `go run -buildvcs=true ./cmd/sim -seed 42` two times 0 with equal lines (digest bb372b41…8a89, 267 events), `make demo-smoke` 0 (4 tests). No push.

Next: the driver selects byzantine-nodes (carried checks RAT-139, RAT-140).

## Change history
- 2026-12-12 — issue session: goal r1 draft; contract review round 1 FAIL (r1), round 2 PASS on r2; r3 `ready` under the mandate.
