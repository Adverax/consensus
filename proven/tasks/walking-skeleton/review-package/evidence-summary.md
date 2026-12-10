# Evidence summary, walking-skeleton, candidate c1401fde2c43e36925720b473728c71e6d320db7

Items below were recorded with proven-check run in round 2 on a checkout whose HEAD is 5c8619c (differs from the candidate only in proven/). Environment: macOS (darwin) arm64 host; Docker for the Linux part of AC14. Exact commands are in evidence.json and in each log header.

| ID | Kind | Command | Exit | Observation | Log |
|---|---|---|---|---|---|
| AC14-FSCHECK | check | `sh -c 'go test -count=1 -v -run '\''^TestFilesystemAtomicReplace$'\'' ./internal/wal && make fscheck'` | 0 | darwin F_FULLFSYNC on directory returned 0; Docker volume ext4 on /fscheck: PASS | proven/tasks/walking-skeleton/evidence/AC14-FSCHECK.log |
| AC01-BUILD | check | `sh -c 'go build ./... && go vet ./... && go mod verify && test ! -e go.sum && grep -qx "go 1.27.5" go.mod && grep -q "^module github.com/adverax/consensus$" go.mod && head -3 LICENSE \| grep -q "Apache License" && curl -s "https://go.dev/VERSION?m=text" \| head -1 \| grep -qx go1.27.5'` | 0 | go build, vet, mod verify, no go.sum, go 1.27.5, module, LICENSE, go.dev VERSION checks passed | proven/tasks/walking-skeleton/evidence/AC01-BUILD.log |
| TEST-RACE | check | `go test -race -count=1 ./...` | 0 | all packages ok (e2e is behind the e2e tag, not run here) | proven/tasks/walking-skeleton/evidence/TEST-RACE.log |
| AC17-REPEAT | check | `go test -race -count=5 -v -run '^(TestInProcessCluster\|TestStartBarrier)$' ./internal/runtime` | 0 | AC-17 cases (a) and (b), 5 runs each, pass | proven/tasks/walking-skeleton/evidence/AC17-REPEAT.log |
| AC08-SIM | check | `sh -c 'go build -o /private/tmp/claude-501/wsout/ws-sim ./cmd/sim && /private/tmp/claude-501/wsout/ws-sim -seed 42 && /private/tmp/claude-501/wsout/ws-sim -nosuchflag; test $? -eq 2'` | 0 | seed 42 run PASS events=267; bad flag exit 2 (usage printed) | proven/tasks/walking-skeleton/evidence/AC08-SIM.log |
| AC09-QUICK | check | `sh -c 'time go test -race -count=1 -v -run TestQuickMode ./internal/sim/runner 2>&1 \| tail -20'` | 0 | quick mode base seed 347606350008; mean 267 events per seed; PASS | proven/tasks/walking-skeleton/evidence/AC09-QUICK.log |
| STATIC | security | `make check` | 0 | fmt-check, vet, staticcheck, stdlib-guard (-tags e2e) passed | proven/tasks/walking-skeleton/evidence/STATIC.log |
| VULN | security | `make vuln` | 0 | govulncheck: No vulnerabilities found | proven/tasks/walking-skeleton/evidence/VULN.log |
| SECRETS | security | `make secrets` | 0 | gitleaks git (28 commits) and dir: no leaks found | proven/tasks/walking-skeleton/evidence/SECRETS.log |
| AC-MUTATION | check | `sh /private/tmp/claude-501/ws-mutation.sh` | 0 | clean copy passes; x/text import, go.sum, PEM key, time.Now in consensus, go statement in node each detected | proven/tasks/walking-skeleton/evidence/AC-MUTATION.log |
| AC09-REPEAT | check | `go test -race -count=1 -v -run TestQuickMode ./internal/sim/runner -base 347606350008` | 0 | same base 347606350008 and mean 267 events per seed as AC09-QUICK; PASS | proven/tasks/walking-skeleton/evidence/AC09-REPEAT.log |
| AC05-FUZZ30 | security | `make fuzz FUZZTIME=30s` | 0 | make fuzz FUZZTIME=30s: 9 fuzz targets (runtime, types), each ran 30s, all ok, no new failing inputs; duration about 320 s | proven/tasks/walking-skeleton/evidence/AC05-FUZZ30.log |

REG.* items (REG.static, REG.vuln, REG.test-race, REG.test-linux, REG.sim-full, REG.fuzz-long, REG.demo-smoke, REG.compose-smoke, REG.secrets) were recorded on the earlier commit 478e80f and will be re-run by the full regression. REG.secrets has exit 2 there. BASE is the baseline run on c59b3f9.

AC-MUTATION uses the script /private/tmp/claude-501/ws-mutation.sh (outside the repository).
