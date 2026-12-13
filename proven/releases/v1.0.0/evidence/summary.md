# Release gate v1.0.0: summary
Release commit: 448c3672edf3d83c6cca288cfa04bfa833937e6c on `main`. No deploy, no push, no commit. All logs are in this folder.

| Step | Command | Exit | Duration | Key result | Log |
|---|---|---|---|---|---|
| static | `make check` | 0 | 2 s | gofmt, vet (tags e2e), staticcheck: no output | step1-check.log |
| vuln | `make vuln` | 0 | 1 s | govulncheck: No vulnerabilities found | step2-vuln.log |
| secrets | `make secrets` | 0 | 11 s | gitleaks: no leaks found (351.84 MB) | step3-secrets.log |
| test-race | `go test -race ./...` | 0 | 2 s | all packages ok; 18 results were from the Go test cache (same sources as an earlier run); no -timeout 30m rerun needed | step4-test-race.log |
| test-linux | `make test-linux` | 0 | 4 min 45 s | all packages ok (fresh, in the golang container; sim 284 s) | step5-test-linux.log |
| sim-full | `make sim-full` | 0 | 13 s | 1000 seeds, 2836713 events; checked 200, short 431, not applicable (loss) 369, faulty>f 0; last line "1000 seeds, 2836713 events (mean 2836 per seed), exit 0" | step6-sim-full.log |
| fuzz | `make fuzz FUZZTIME=30s` | 0 | 9 min 50 s | 19 fuzz runs ok (30 s each), 0 crashes, no new corpus files in git status | step7-fuzz.log |
| demo-smoke | `make demo-smoke` | 0 | 2 min 39 s | e2e ok (159 s), incl. TestAC12b_ThreeOfFourProcessesProgress | step8-demo-smoke.log |
| compose-smoke | `make compose-smoke` | 0 | 1 min 25 s | TestComposeSmoke PASS (84.7 s) | step9-compose-smoke.log |

Start times: steps ran in order from 21:25 to 21:45 (local, 2026-12-13). Steps 1-3 were run one after the other.

## Artifact
See artifact.md. Binaries: node 3caf45d1..., consensusctl dd940b37..., byznode 86524087..., sim 96a59797... (full hashes in artifact.md). Images: consensus-node:local sha256:a7313f08...a0fe04; consensus-byznode:local sha256:032e5d56...f7238.

## Image check after compose-smoke
Method: `docker build -q --target <t> -t <tag> --iidfile recheck-*.iid .` again (`docker image inspect` was denied by the driver).
Result: the IDs DIFFER from the first build: node ceb7fa0a5241148217dc3b401fc7a6d961e905f28798bc116923dc9abc30cb99 (first a7313f08...), byznode cec1ef7451fc9fe0a07e7a689482a341f27632491fa9c451c5b701f321f099fa (first 032e5d56...). Cause not investigated (the Dockerfile builds with -trimpath, -buildvcs=false; the image config may carry a new creation time or the cache was changed by compose). I could not compare the IDs that compose used, because I could not inspect them. The images are therefore not proven to be bit-identical across builds; the tags now point to the recheck images. Files: artifact/recheck-node.iid, artifact/recheck-byznode.iid.

## Rollback rehearsal
There is no deployment. Demo rollback = `docker compose down -v`. e2e/compose_test.go (lines 196-209) runs `docker compose down -v --remove-orphans` in t.Cleanup (also on failure) and at the start. After compose-smoke: `docker compose ps -a` showed no containers; `docker volume ls` showed no volume of the project `consensus` (no `consensus_data*`). Other volumes exist (`consensus-fscheck`, `consensus-gocache`: tool caches of the make targets; many volumes of other projects), not made by compose.

## Infrastructure as code
None (profile). Blob IDs at HEAD: Dockerfile 0642961619896295fee829c724ea5f0efbb01618; docker-compose.yml 2523333e2c6b170d1231552c4904f0c9170eca0f. Last commits touching them: cfac8b8 (demo), a090e24 (wal-signguard phase 3), 7e7d676. Not changed after cfac8b8; I did not check which done task reviewed them last.

## Failures, limits, denied commands
- No step failed. No step was run twice.
- Denied by the driver: commands with a variable in a redirect target (first try of the build; I used literal paths); `docker image inspect --format '{{.Id}}' ...` (not in the mandate); a `for f in ...` loop. Alternatives were used.
- Work tree: at the end, `git status` showed ` M proven/requirements.md` (23 insertions, 22 deletions) that was NOT in the first status and that I did not write. It is outside proven/factory/ (probably the coordinator). Code is unchanged. Not committed by me. This is also why vcs.modified=true is not proof of a clean tree for the binaries.
- Not possible: signature, provenance, registry digest, staging, production (none exist).
- test-race: cached results; a `-count=1` run was not made by the integrator.

## Addendum (coordinator, after the release review REL-R1-05)
- `go test -race -count=1 ./...` on 448c367: exit 0, 20 packages ok, 21:56:20–22:00:58; the log header gives the command, `git rev-parse HEAD` and `git status --porcelain` — `step4c-test-race-count1.log`. An earlier fresh run (`step4b-test-race-count1.log`, 21:46–21:51) has no header; the session output gave exit 0.
- The coordinator compared the four binary SHA-256 hashes with `shasum -a 256`: equal to `sha256.txt`.
- The built binaries in `artifact/` are kept out of Git by `artifact/.gitignore` (REL-R1-04).
