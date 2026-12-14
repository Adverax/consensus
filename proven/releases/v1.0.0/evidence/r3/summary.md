# Release v1.0.0 — third release run (r3), evidence summary

Commit R: `main` ec7bed577566ca1af9b0f86dd2da55ff9e12f4a5, tree b04300e43f1e4094f4d81278c20a652e0d4dac5e. R replaces 9a9c961 after the owner rewrote the commit identities (Q-179); the tree is the same (`gate-checks.txt` §1, §2). The integrator made a clean detached worktree of R at `bin/rel3/wt` (`git status --porcelain` empty) and ran each step there one time, 2026-12-14. The coordinator wrote this file from the integrator report, and examined the hashes, the binary stamps and the pass lines itself.
Host: macOS (Docker Desktop for the Linux and compose steps). The driver denied `time`, `docker ps -a` and `git worktree remove`; the integrator measured the time with `date +%s` before and after each step.

## Build
`go build -buildvcs=true -trimpath -o ../out/ ./cmd/...` one time (output `bin/rel3/out/`). `shasum -a 256` → `sha256.txt`; `go version -m` → `sbom-*.txt`. The coordinator ran `shasum -a 256 bin/rel3/out/*` again (equal to `sha256.txt`) and `go version -m` of the four binaries: `vcs.revision` = R, `vcs.modified=false`, no third-party module.

| Binary | SHA-256 |
|---|---|
| node | d0c653030722bac6fa78765729c4d4269a17e41d0b0a5707a39a6c234e280c23 |
| consensusctl | 8db02e2813b82927f893d0cf97caf2199407fd69f8afb0b3106ca444ee910143 |
| byznode | 67a555852c2a9a0812d1960ef99368949bfbb5ed64edd4c23fd4881853c19534 |
| sim | b7bee3c743fa94a2eb05e137c1ca53a5ec9d4a9f076b27a0aed47e7de16ef9a1 |

The hashes differ from r2 because the binaries stamp the commit ID; the source tree is the same.

## Steps
| Step | Command | Exit | Time | Key result | Log |
|---|---|---|---|---|---|
| 1 | `make check` | 0 | 2 s | no finding | step1-check.log |
| 2 | `make vuln` | 0 | 1 s | no vulnerabilities found | step2-vuln.log |
| 3 | `make secrets` | 0 | 2 s | 1096 commits scanned (with the local archive refs of the rewrite), no leaks | step3-secrets.log |
| 4 | `go test -race -count=1 ./...` | 0 | 265 s | 20 packages ok, 0 FAIL | step4-test-race.log |
| 5 | `make test-linux` | 0 | 272 s | 20 packages ok, 0 FAIL | step5-test-linux.log |
| 6 | `make sim-full` | 0 | 11 s | 1000 seeds, 0 invariant failures (NFR-04: ≤ 10 min) | step6-sim-full.log |
| 7 | `make fuzz FUZZTIME=30s` | 0 | 590 s | 19 targets, 0 crashes | step7-fuzz.log |
| 8 | `make demo-smoke` | 0 | 155 s | e2e ok, first run, no repeat (RISK-46 monitor) | step8-demo-smoke.log |
| 9 | `make compose-smoke` | 0 | 76 s | `--- PASS: TestComposeSmoke (75.24s)` | step9-compose-smoke.log |

Short times of steps 1–3 and 6 come from warm build and tool caches.

## Five-minute fuzz (Q-083, Q-158)
The 5-minute run on old 62a410d (`../fuzz-5m-62a410d.log`) counts for R: 62a410d maps to f0a54062, same tree; no path under `internal/` or `cmd/` changed from f0a54062 to R; the four changed `*_test.go` files have no fuzz target; 19 targets at both commits (`gate-checks.txt` §5).

## Rollback rehearsal (demo stack)
Evidence: step (h) of `TestComposeSmoke` (`e2e/compose_test.go:503-507`) runs `docker compose down -v --remove-orphans` and fails if a volume with the label `com.docker.compose.project=consensus-smoke-<n>` is left; the test passed (step9-compose-smoke.log). After the run, the coordinator ran `docker volume ls -q --filter name=consensus-smoke | wc -l` → 0. (The first check of the coordinator, `docker compose ps -a` and `--filter name=consensus_data`, looked at the project `consensus`, not at the test project; release review REL-R5-04.) Pass.
Step logs: no header with the commit, the worktree status and the exit code (REL-R5-05; the driver denied `$?`, command substitution and `time`); the exit codes come from the integrator report.

## Infrastructure
No infrastructure as code. At HEAD: `Dockerfile` blob 0642961619896295fee829c724ea5f0efbb01618, `docker-compose.yml` blob 2523333e2c6b170d1231552c4904f0c9170eca0f, equal to r2; last change 30c6bf1 (demo task, old ID in `proven/history/commit-map.txt`).

## Left over
The clean worktree `bin/rel3/wt` stays (the driver denied `git worktree remove`; owner row OQ-115). `proven-check project` warns `worktree.nested` and `worktree.stale` for it.
