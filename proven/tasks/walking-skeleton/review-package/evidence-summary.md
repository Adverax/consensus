# Evidence summary, walking-skeleton, candidate bb20abfe7a13139fe27711409998a8f17101035d

All items recorded with proven-check run on the candidate; environment: macOS (darwin) arm64 host, Docker for AC14 Linux part. Full commands are in evidence.json.

| ID | Command | Exit | Observation | Log |
|---|---|---|---|---|
| AC01-BUILD | go build, go vet, go mod verify, no go.sum, go 1.27.5 and module/LICENSE greps, go.dev VERSION = go1.27.5 | 0 | all steps passed | proven/tasks/walking-skeleton/evidence/AC01-BUILD.log |
| TEST-RACE | go test -race -count=1 ./... | 0 | all packages ok (e2e is behind the e2e tag, not run here) | proven/tasks/walking-skeleton/evidence/TEST-RACE.log |
| AC17-REPEAT | go test -race -count=5 -v -run '^(TestInProcessCluster\|TestStartBarrier)$' ./internal/runtime | 0 | AC-17 cases (a) and (b), 5 runs each, pass | proven/tasks/walking-skeleton/evidence/AC17-REPEAT.log |
| AC08-SIM | build cmd/sim to scratch dir; run -seed 42; run -nosuchflag expects exit 2 | 0 | seed run ok, bad flag exit 2 (usage printed) | proven/tasks/walking-skeleton/evidence/AC08-SIM.log |
| AC09-QUICK | go test -race -count=1 -v -run TestQuickMode ./internal/sim/runner | 0 | log prints quick mode base seed 899367349589; mean 267 events per seed; PASS | proven/tasks/walking-skeleton/evidence/AC09-QUICK.log |
| STATIC | make check | 0 | fmt-check, vet, staticcheck, stdlib-guard (with -tags e2e) passed | proven/tasks/walking-skeleton/evidence/STATIC.log |
| VULN | make vuln | 0 | govulncheck: No vulnerabilities found | proven/tasks/walking-skeleton/evidence/VULN.log |
| SECRETS | make secrets | 0 | gitleaks git (16 commits) and dir: no leaks found | proven/tasks/walking-skeleton/evidence/SECRETS.log |
| AC14-FSCHECK | go test -run ^TestFilesystemAtomicReplace$ ./internal/wal (darwin) && make fscheck (Docker volume) | 0 | darwin F_FULLFSYNC on dir returned 0; Docker named volume ext4 on /fscheck: PASS | proven/tasks/walking-skeleton/evidence/AC14-FSCHECK.log |
| AC-MUTATION | sh ws-mutation.sh (copy in review-package/ws-mutation.sh) on a git-archive copy of HEAD | 0 | clean copy passes; x/text import, go.sum, PEM key, time.Now in consensus, go statement in node each detected; temp copy removed | proven/tasks/walking-skeleton/evidence/AC-MUTATION.log |

Note: AC-MUTATION first run (exit 1) failed because the script's fake PEM body was not detected by gitleaks (script defect, not a candidate defect); the script was changed to a random base64 body and re-run; the recorded item is the re-run. Old exit-1 line stays in runs.jsonl.

Not run in this stage (planned for full regression): demo-smoke, compose-smoke, test-linux, sim-full, long fuzz.
