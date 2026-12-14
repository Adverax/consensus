# Release v1.0.0 — release run 2 on `main` 9a9c961

Commit R: 9a9c961c89131bb80913e47abfdccf9592cdd179, tree b04300e43f1e4094f4d81278c20a652e0d4dac5e. `git status --porcelain` was empty before the build (integrator, 2026-12-14 15:39 EET); the step logs show only this untracked evidence folder and, from step 5, coordinator files under `proven/` (REL-R2-07). Raw outputs of the gate checks (diffs, blobs, ancestry, rollback, Q-158): `gate-checks.txt`; name checks: `name-checks.txt`; `proven-check` outputs: `proven-check.txt`. The coordinator wrote this file from the integrator report and examined the logs (pass lines, counts) and the hashes itself.
Host: macOS (Docker Desktop for the Linux and compose steps). The driver denied `$?`; each log has a footer "tool exit status N" that the integrator wrote from the tool result. The coordinator examined the pass lines in each log in addition.

## Build
`go build -buildvcs=true -trimpath -o bin/rel/ ./cmd/...` one time; `shasum -a 256 bin/rel/*` → `sha256.txt`; `go version -m` → `sbom-*.txt` (vcs.revision = R, vcs.modified=false, no third-party module).

## Regression steps (profile §Regression steps, one at a time)
| Step | Command | Exit | Duration | Key result | Log |
|---|---|---|---|---|---|
| static | `make check` | 0 | 7 s | gofmt, vet, staticcheck, stdlib guard: no finding | step1-check.log |
| vuln | `make vuln` | 0 | 7 s | "No vulnerabilities found." | step2-vuln.log |
| secrets | `make secrets` | 0 | 9 s | 545 commits and working tree, "no leaks found" | step3-secrets.log |
| test-race | `go test -race -count=1 ./...` | 0 | 4 min 24 s | 20 packages ok, no cached result, 0 FAIL | step4-test-race.log |
| test-linux | `make test-linux` | 0 | 4 min 38 s | 20 packages ok in the pinned golang container | step5-test-linux.log |
| sim-full | `make sim-full` | 0 | 17 s | 1000 seeds, 2836713 events, 0 invariant failures (NFR-04: ≤ 10 min) | step6-sim-full.log |
| fuzz | `make fuzz FUZZTIME=30s` | 0 | 9 min 54 s | 19 targets, 0 crashes | step7-fuzz.log |
| demo-smoke | `make demo-smoke` | 0 | 2 min 43 s | `ok github.com/adverax/consensus/e2e 157.438s` | step8-demo-smoke.log |
| compose-smoke | `make compose-smoke` | 0 | 1 min 20 s | `TestComposeSmoke` PASS, 75.240 s | step9-compose-smoke.log |

No step failed; no repeat run. The full end-to-end time (demo-smoke + compose-smoke) is about 4 min (limit 15 min).

## Long fuzzing (Q-083, Q-158)
5 min per target ran on 62a410d (`../fuzz-5m-62a410d.log`, 19 targets, exit 0). Condition of Q-158, examined by the coordinator: `git diff --stat 62a410d 9a9c961 -- . ':!proven'` changes `CLAUDE.md`, `Makefile` (new `-fuzzminimizetime=10s` flag, pre-push-maint/A-01; `make test-linux` mount path form), `README.md`, `docs/*` and `e2e/demo_test.go`. No Go file with a fuzz target and no package that a target exercises changed; the target count is 19 at both commits. The 5-minute run counts.

## Rollback rehearsal (demo stack)
After compose-smoke (its cleanup runs `docker compose down -v --remove-orphans`): `docker compose ps -a` lists no container; the integrator's `docker volume ls` filtered for `consensus_data` gave nothing; the coordinator repeated it with `docker volume ls --filter name=consensus_data` (only the header; `gate-checks.txt` §7). The volumes `consensus-gocache` and `consensus-fscheck` stay by design (tool caches of `make test-linux` and `make fscheck`).

## Infrastructure
No infrastructure as code. `Dockerfile` blob 0642961619896295fee829c724ea5f0efbb01618, `docker-compose.yml` blob 2523333e2c6b170d1231552c4904f0c9170eca0f; last change cfac8b8 (demo task, reviewed); no change since 448c367.

## Status after the run
HEAD = R. Modified during the run only coordinator files under `proven/` (threat model r16, ratification list, release record) and this folder. No code changed after the build.
