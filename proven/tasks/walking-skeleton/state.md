# Task state: walking-skeleton

Status: done
Previous status: review (2026-12-10; owner core review Q-066)
Previous status: in-progress (2026-12-10)
Previous status: ready (Q-059, 2026-12-10)
Last updated: 2026-12-10
Plugin version: 3.15.0
Contract: `goal.md` revision 1, approval/source owner Q-059 (sha256 af726d91…fdb79 before the status change)
Project profile revision / architecture baseline: r3 (Q-051) / accepted (Q-050..Q-053); contracts r11 accepted (Q-060), r12 (RAT-11) and r13 (RAT-12) accepted under the standing delegation, pending ratification (OQ-35)
Normative input identities: contracts.md r13; ADR-0001 r1, ADR-0002 r4, ADR-0003 r2, ADR-0004 r4, ADR-0005 r10, ADR-0006 r6, ADR-0007 r4, ADR-0008 r2; threat model r9
Base commit: c59b3f9be5 (branch `main`)
Candidate: 533e4d15059603ea1ce2651db8c19e586bd1bf53 (round 2 repairs and CLAUDE.md on top of c1401fd; earlier candidates bb20abf, c1401fd)
Machine record: `evidence.json` (written only with `proven-check set` and `proven-check run`)
Candidate identity exclusions: only `proven/` (profile: none added)
Integration checkout/branch: /Users/romanmiakotin/go/src/github.com/adverax/consensus, branch `task/walking-skeleton` (the round 2 worktree is removed)
Protected pre-existing changes: `docs/description.md` (owner file, ignored by `.gitignore`, Q-061) — do not touch
Linked risks: RISK-01 open (determinism evidence in place: AC-08, TEST-RACE determinism pair; closes at the sim-faults task with faults), RISK-08 reduced, RISK-11 open (AC-11, AC-13, AC-17 pass), RISK-12 open (baseline 267 events per seed at 10 heights), RISK-17 reduced (barrier; AC-17(b) non-vacuous), RISK-18 closed (AC14-FSCHECK on 533e4d1)

## Model confirmation
| Role | Expected | Actual/confirmed | Verification source |
|---|---|---|---|
| Coordinator | Opus | Opus (claude-opus-5-5) | session runtime metadata (system prompt model ID) |
| Integrator (S1–S3, repairs) | Sonnet | Sonnet by definition | `proven:integrator` `model: sonnet`; no `CLAUDE_CODE_SUBAGENT_MODEL_FORCE` in the environment; operator `/tasks` confirmation asked in the report |
| Reviewer (rounds 1, 2) | Opus | Opus by definition | `proven:reviewer` `model: opus`; same source |
| Clerk | Sonnet | Sonnet by definition | `proven:clerk` `model: sonnet`; same source |

## Current design and decisions
- No new architect session: contracts (now r13), ADR-0001..0008 and threat model r9 give the design. New choices: start barrier (RAT-10, ratified Q-060); encoding clarifications (contracts r12, RAT-11); `/status` height-0 hash, timeouts format, `-block-interval` pause and listen flags (contracts r13, RAT-12). No new ADR.
- Node ingress: C2 step 5 h+1 buffer (≤ 1 per validator per (R, kind), M = 4 lowest rounds) and step 6 discard counted in place of sync (coordinator correction of a wider first version; 0 of 21000 seeds fail).
- Go version: go1.27.5 = latest stable on 2026-12-10 (https://go.dev/VERSION?m=text).
- Without CI (Q-038): first govulncheck and e2e runs are on the candidate.
- History: WS-R1-01 — the local, unpushed branch history after bb20abf was rewritten without a process script (owner Q-064); old head a30ec32 stays in the reflog.

## Interface contracts
`proven/architecture/contracts.md` r13: r11 accepted (Q-060); r12, r13 accepted (delegated), pending ratification. Frozen by this task: C1, C2, C3, C4 (frame header, Proposal, Vote, Hello), C10 — golden vectors `internal/types/testdata/vectors.txt`. Used in part: C6 (`GET /status`), C7 (`keygen`), C8, C9.

## Work allocation
Sequential (task 1 is sequential; owner review of the core). One integrator at a time.
| Slice / acceptance IDs | Dependencies | Owned paths/resources | Expected base / goal rev | Actual checkout/ref | Status |
|---|---|---|---|---|---|
| S1 build, codecs, tools: AC-01..AC-05, AC-10 | — | all non-`proven/` paths | c59b3f9 / r1 | 60be770 | done |
| S2 core, node, sim: AC-06..AC-09 | S1 | same | S1 / r1 | 32f588b, e3eabc1, 376eef8 | done (C2 buffer correction; line IDs corrected) |
| S3 runtime, TCP, API, demo, Docker, fs check: AC-11..AC-15, AC-17 | S2 | same; local ports, Docker | S2 / r1 | 0af2639, b03d9aa, 7e7d676, 172cf4e | done |
| Round 1 repairs | review round 1 | same | bb20abf / r1 | 02e0159..c1401fd | done |
| Round 2 repairs (WS-R2-01..04) | review round 2 | same, in worktree; no Docker/demo ports during the regress run | dac5033 / r1 | worktree commits 7ae0a78..4eefe3e, cherry-picked as 14a2276..5759010; CLAUDE.md 533e4d1; worktree removed | done |

## Evidence
Recorded on candidate 533e4d1 (recorder commits 57b7a61, 6cd5e68, 1cb635c; `git diff --stat 533e4d1 <commit> -- . ':!proven'` is empty for each).
| AC / contract / security / regression ID | Evidence ID | Command/check + environment | Result / exit | Observation or evidence path |
|---|---|---|---|---|
| baseline | BASE | greenfield listing, macOS | pass / 0 | no go.mod, no tests |
| AC-01 | AC01-BUILD | build, vet, mod verify, no go.sum, `go 1.27.5` = go.dev latest, module path, LICENSE | pass / 0 | `evidence/AC01-BUILD.log` |
| AC-04, AC-06, AC-07, AC-10, AC-12, AC-17, NFR-03, NFR-05 | TEST-RACE | `go test -race -count=1 ./...`; macOS arm64, go1.27.5 | pass / 0 | e2e tag not in this run |
| AC-17 | AC17-REPEAT | `go test -race -count=5 -run '^(TestInProcessCluster|TestStartBarrier)$' ./internal/runtime` | pass / 0 | 5 × (a) and (b) |
| AC-08 | AC08-SIM | built `cmd/sim -seed 42` → 0; bad flag → 2 | pass / 0 | seed 42: 10 heights, 267 events, digest e251557a…6a8a (unchanged by the round 2 repairs) |
| AC-09 | AC09-QUICK, AC09-REPEAT | quick mode 100 seeds `-race` (no pipe); repeat with `-base 1008336665870` | pass / 0 | same base, 266 events per seed; quick test about 2 s (limit 2 min) |
| AC-05 | AC05-FUZZ30 | `make fuzz FUZZTIME=30s` | pass / 0 | all targets, no crash |
| AC-02, R-12 | STATIC | `make check` | pass / 0 | gofmt, vet, staticcheck, stdlib guard |
| AC-03 | VULN, SECRETS | `make vuln`, `make secrets` | pass / 0 | no vulnerability; no leak (history + tree) |
| AC-14 | AC14-FSCHECK | darwin fs test + `make fscheck` (golang container, named volume) | pass / 0 | APFS (Fstatfs `apfs`): all calls nil, direct `F_FULLFSYNC` on a directory = 0; volume ext4 (Docker Desktop VM disk): all nil |
| AC-02, AC-03, AC-10 | AC-MUTATION | mutation script (outside the repository) on a `git archive` copy | pass / 0 | 5/5 mutations detected |
| WS-R2-01..04 | R2-MUTATION | four repair mutations on a `git archive` copy (script outside the repository) | pass / 0 | each mutation fails its test (M1 first-frame bound, M2/M3 digest records, M4a/b key in logs) |
| AC-08 (C8 repeat line) | AC08-VCS | `go run -buildvcs=true -exec 'go version -m' ./cmd/sim` | pass / 0 | vcs.revision = HEAD; plain `go run` has none |
| AC-11, AC-13, AC-15, AC-05 (5 min), regression | REG.static … REG.compose-smoke | `proven-check regress walking-skeleton` on 6cd5e68 (code = 533e4d1) | pass / 0 (all 9 steps) | 3040 s total; fuzz-long 3010 s; sim-full 2 s (limit 10 min); demo-smoke 10 s + compose-smoke 9 s (limit 15 min); test-linux 4 s. Earlier runs: c1401fd all pass; bb20abf all pass except secrets (WS-R1-01) |

Baseline suite run and pre-existing failures: BASE (greenfield, nothing to run)
Final gate: full regression run (`proven-check regress`) on the last candidate
Threat model entries covered and updates: T-01, T-33 (node ingress tests with a recording test double), T-02, T-03 (bit-flip and replay properties), T-08 (size before allocation; first inbound frame bounded to the Hello size; fuzz of all decoders), T-17 (key file mode, no key in errors or logs), T-18 (loopback default; compose `127.0.0.1:` ports), T-23 (Hello chain ID and genesis hash), T-24 (stdlib guard, pinned tools), T-25 (gitleaks history and tree), T-26 (`.idea/` ignored), T-27 (`go list -deps ./cmd/node`), T-28 (non-proposer proposal). No threat model update needed: no new trust boundary beyond TB-1, TB-3, TB-4, TB-6, TB-7, TB-8. Recorded for later tasks: inbound connection limit and post-Hello inbox memory (WS-R1-04, WS-R2-07 → tcp-transport); non-loopback Host 421 (WS-R1-11 → client-api).
Security tooling results vs thresholds and exceptions: gofmt, vet, staticcheck: no finding; govulncheck: no vulnerability; gitleaks: no finding; stdlib guard: no output, no go.sum; fuzz 30 s and 5 min per target: no crash. No exceptions.
Security areas not applicable (with reason) and evidence gaps: ASVS not applicable (Q-022); browser e2e not applicable (Q-023); container scan not applicable (`scratch` image); native Linux ext4 host not available (AC-14 uses the Docker Desktop VM ext4 volume); power-loss durability not testable here (RISK-16, accepted).

## Review and minimality
Round 1 on bb20abf: CHANGES_REQUIRED (0 blocker, 2 major). Round 2 on c1401fd: PASS conditional (0 blocker, 0 major, 5 minor). Round 3 on 533e4d1 (scoped to the round 2 repairs): PASS (0 blocker, 0 major; WS-R3-01 closed by AC08-VCS, WS-R3-02 by this update); the long checks of 533e4d1 passed, so the PASS is final. Open lower-risk items recorded for later tasks: WS-R1-11 (client-api), WS-R2-06 (block-sync), WS-R2-07 and the inbound connection limit (tcp-transport), WS-R3-07 (CLAUDE.md exit-code text, next task that edits CLAUDE.md). Details: `review.md`.
Not added / removed as not necessary: unread diagnostic fields (WS-R1-09); the wider future-height buffer (S2 correction); VerifyCommit and the full `Valid` (chain-commit task).

## Checkpoints and recovery
Last durable refs: candidate 533e4d1 on `task/walking-skeleton`; records committed up to b81c331 and this update. Old pre-rewrite head a30ec32 in the reflog only.

## Blockers and next action
Done. AC-16 accepted by the owner (Q-066). Done gate exit 0 on candidate 533e4d1. Next: merge `task/walking-skeleton` into local `main` (fast-forward; no push); ratification batch OQ-35 (RAT-11, RAT-12) waits for the owner; then factory readiness (`/proven:elicit factory`, profile r4 with Q-065).

Resume: `/proven:deliver walking-skeleton` from a new Opus session in the specified checkout.
