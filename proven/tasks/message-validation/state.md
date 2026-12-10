# Task state: message-validation

Status: done
Previous status: in-progress (delivery sessions 1 and 2, 2026-12-10)
Previous status: ready (issue session, 2026-12-10)
Last updated: 2026-12-10
Plugin version: 3.15.0
Mode: factory (`/proven:deliver message-validation --factory`), mandate profile r5 (Q-068, Q-069)
Contract: `goal.md` revision 4, approval/source mandate r5, issue rule, contract review round 3 PASS (`review.md`) (sha256 722693dc…9323e at issue)
Project profile revision / architecture baseline: r5 (Q-068, Q-069) / accepted (Q-050..Q-053)
Normative input identities: contracts.md r14 (sha256 b591a3d8…9836; r14 accepted (mandate), RAT-13..RAT-16 pending); ADR-0002 r4, ADR-0003 r2, ADR-0004 r4; threat model r9
Base commit: 7e2c3c5e92a95ce4e6d533ad2d4e9f31d409ab49 (`main`; the code is the same as at abf0f9c and 4a754a4; later commits change only `proven/`)
Candidate: 943ee54c70da96a15e14a51daab33ecf0f92577c
Machine record: `evidence.json` (written only with `proven-check set` and `proven-check run`)
Candidate identity exclusions: only `proven/`
Integration checkout/branch: `/Users/romanmiakotin/factory/consensus`, branch `factory/message-validation` (from `main` 7e2c3c5)
Protected pre-existing changes: `docs/description.md` (owner file, ignored) — do not touch. Untracked driver records in `proven/factory/` (the driver commits them) — do not add.
Linked risks: RISK-01 open (AC-06, AC-08 compare action sequences)

## Model confirmation
| Role | Expected | Actual/confirmed | Verification source |
|---|---|---|---|
| Coordinator (issue session d6d39b43) | Opus | claude-opus-5-5 | driver record `proven/factory/sessions/d6d39b43-2757-4726-9514-118a68f75f03.json` (coordinatorOk, modelsOk true) |
| Contract reviewers (issue session, 3 rounds) | Opus | claude-opus-5-5 (3 agents) | same driver record |
| Coordinator (delivery session 1, 0edf1609) | Opus | confirmed (coordinatorOk true) | driver record `proven/factory/sessions/0edf1609-4818-44d1-9168-d68e7f3b951f.json` |
| Integrator ×2 / clerk (delivery session 1) | Sonnet | claude-sonnet-5-5 (3 agents, modelsOk true) | same driver record |
| Coordinator (delivery session 2, this session) | Opus | pending (driver) | driver, delivery policy 13 |
| Reviewer / integrator (delivery session 2) | Opus / Sonnet | pending (driver) | driver, delivery policy 13 |

## Current design and decisions
- Body layouts: contracts r14 §Body layouts (A-01..A-04, RAT-13..RAT-16, mandate decisions).
- Carried checks to byzantine-nodes and evidence: `proven/plan.md` §Carried checks (RAT-17).
- No architect session and no new ADR: contracts r14 gives the exact layouts; the ingress change is private to `internal/node` and keeps the C2 node port; ADR-0002/0003/0004 cover the rest.

## Interface contracts
`proven/architecture/contracts.md` r14 (C4 bodies of `Tx`, `BlockRequest`, `BlockResponse`), accepted (mandate), pending ratification. Frozen encodings unchanged (goal C-01). The node port `OnMessage` (C2) does not change.

## Work assignment
| Worker | Model | Checkout / branch | Owns | ACs | Depends on |
|---|---|---|---|---|---|
| `proven:integrator` (sequential) | Sonnet | main checkout, `factory/message-validation` | `internal/types/**`, `internal/node/**`, `Makefile` fuzz target list | AC-01..AC-11 | base 7e2c3c5 |
Parallel work: not used. The codec and the ingress are small and the ingress depends on the codecs.

## Evidence
Environment: owner macOS laptop, factory clone; Linux through the pinned `golang` container (`make test-linux`). All runs through `proven-check run`; logs in `evidence/<ID>.log`.
| ID | Kind | Command | Identity | Exit | Result |
|---|---|---|---|---|---|
| BASE | baseline | `go test -race ./...` | base 7e2c3c5 (HEAD d23fc09, `proven/` only) | 0 | pass, no baseline failure |
| BASE.check | baseline | `make check` | base 7e2c3c5 | 0 | pass |
| TEST | check | `go test -race ./...` | 943ee54 | 0 | pass, no data race (AC-01, AC-02, AC-04..AC-10, AC-11) |
| CHECK | check | `make check` | 943ee54 | 0 | gofmt, vet, staticcheck, stdlib guard: no finding (AC-11) |
| VULN | security | `make vuln` | 943ee54 | 0 | no vulnerability |
| SECRETS | security | `make secrets` | 943ee54 | 0 | no leak |
| FUZZ30 | security | `make fuzz FUZZTIME=30s` | 943ee54 | 0 | 12 `internal/types` targets + 2 runtime targets, no crash (AC-03, between candidates) |
| LINUX | check | `make test-linux` | 943ee54 | 0 | pass (AC-11) |
| SMOKE | check | `make demo-smoke` | 943ee54 | 0 | pass (smoke set) |
| VECTORS | check | `git diff --numstat 7e2c3c5… HEAD -- internal/types/testdata/vectors.txt` | 943ee54 | 0 | `4 0`: 4 lines added, 0 removed (AC-11, C-01) |
Full regression (`proven-check regress message-validation`, ID REG) on code 943ee54 (HEAD 458e883, `proven/` only above the candidate):
- First start by the integrator (19:11): static, vuln, secrets, test-race, test-linux, sim-full recorded with exit 0; fuzz-long was terminated (`make: *** [fuzz] Terminated: 15`) when the integrator turn ended, because a subagent cannot wait for a background command (sleep and Monitor are denied in the factory) and 14 fuzz targets × 5 min is longer than one 60-min foreground call.
- Routing deviation (recorded, not silent): the coordinator started the same recorded command `proven-check regress message-validation` as a background command of the main session (re-run of the steps that did not pass: fuzz-long, demo-smoke, compose-smoke). The coordinator only starts the recorder; it does not interpret or edit output.
- Result (read in delivery session 2 from `evidence.json`, commit 93cd729): all nine steps exit 0 on code 943ee54 — static, vuln, secrets, test-race, test-linux, sim-full, fuzz-long (`make fuzz FUZZTIME=5m`, 14 targets, no crash; AC-03 last-candidate run), demo-smoke, compose-smoke.
Delivery session 2 (2026-12-10): the driver stopped run 1 because session 1 left the checkout on the task branch. Profile r6 (Q-073) changes only the permitted actions of the mandate; it changes no requirement, AC or constraint of this task, so no evidence is stale. `main` (a081044, a9994cb: `proven/` only) merged into the task branch at 5dc1004; code tree outside `proven/` = 943ee54. `proven-check project` exit 0; `--gate review` exit 0.
Review package: `review-package/manifest.md`, `review-package/diff.patch` (clerk; 7 files, +1383/−3; no untracked file outside `proven/`; review gate exit 0).
Candidate commits: a4e890f (types codecs, vectors, fuzz), 943ee54 (node ingress and tests). Changed paths: `internal/types/messages.go` (new), `internal/types/messages_test.go` (new), `internal/types/golden_test.go`, `internal/types/fuzz_test.go`, `internal/types/testdata/vectors.txt`, `internal/node/node.go`, `internal/node/ingress_test.go` (new).

## Review
Last review round 1 (new `proven:reviewer`, agent ac5c86dcc4616adff): PASS on 943ee54, 0 blocker, 0 major, 0 minor, 6 notes (MV-R-01..MV-R-06, dispositions in `review.md`). Recorded with `proven-check set --review PASS --round 1`. MV-R-06 → RISK-19 (open, reduce in the tcp-transport contract).

## Acceptance
| AC | Evidence on 943ee54 | Result |
|---|---|---|
| AC-01 | TEST, REG.test-race, REG.test-linux (round trip, canonical property, golden vectors lines 25–28) | pass |
| AC-02 | same (reject table, allocation < 1 KiB) | pass |
| AC-03 | FUZZ30 (30 s) and REG.fuzz-long (`make fuzz FUZZTIME=5m`; the 3 new targets named) | pass |
| AC-04..AC-10 | TEST, REG.test-race, REG.test-linux (`internal/node/ingress_test.go`) | pass |
| AC-11 | TEST, CHECK, LINUX, VECTORS (`4 0`) and REG steps | pass |
Not run: none. Baseline failures: none. Security areas not applicable: ASVS (Q-022); injection, authentication matrix, SSRF, LLM, data exposure (no SQL, shell, users, outbound calls, LLM or personal data in this change). Threats covered: T-01, T-02, T-03, T-04, T-08, T-09 (unit; simulation in byzantine-nodes), T-28, T-32, T-33 (ingress; "no Evidence" in evidence).
No new ADR: the change is private to `internal/node` and the codecs that contracts r14 specifies. Threat model r9 stays current: no new trust boundary, asset or input type (the frame bytes on TB-1 were already in scope).

## Blockers
none

Done gate: `proven-check task message-validation --gate done` exit 0 at 8310928 (records commit after the review); completion conditions 1–8 hold.

Merge (delivery policy 13): `proven:integrator` fast-forwarded `main` a9994cb → bde49bd (`git merge --ff-only factory/message-validation`, exit 0); code outside `proven/` = 943ee54 (empty diff); smoke set `make demo-smoke` on `main` exit 0 (TestDemoSmoke PASS). Checkout left on `main`. Branch `factory/message-validation` kept.

## Next action
None for this task. Owner: ratification OQ-40 (RAT-13..RAT-17). Next plan task: sim-faults (M1).
