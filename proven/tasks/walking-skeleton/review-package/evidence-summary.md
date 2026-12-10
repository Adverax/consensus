# Evidence summary, walking-skeleton, candidate 533e4d15059603ea1ce2651db8c19e586bd1bf53

Items below were recorded with proven-check run in round 3 on a checkout whose HEAD is 57b7a61 (differs from the candidate only in proven/). Environment: macOS (darwin) arm64 host, apfs; Docker for the Linux part of AC14. Exact commands are in evidence.json and in each log header. All 12 items below have commit 57b7a61a25 in evidence.json. BASE is the baseline run on c59b3f9. The REG.* items from c1401fd/dac5033 were dropped. The full regression was re-run and passed on 6cd5e68 (same code as candidate 533e4d1): all 9 steps exit 0, 3040 s.

| ID | Kind | Command | Exit | Observation | Log |
|---|---|---|---|---|---|
| AC14-FSCHECK | check | `sh -c 'go test -count=1 -v -run '\''^TestFilesystemAtomicReplace$'\'' ./internal/wal && make fscheck'` | 0 | darwin apfs F_FULLFSYNC on directory returned 0; Docker volume fscheck run exit 0 | proven/tasks/walking-skeleton/evidence/AC14-FSCHECK.log |
| AC01-BUILD | check | `sh -c 'go build ./... && go vet ./... && go mod verify && test ! -e go.sum && grep -qx "go 1.27.5" go.mod && grep -q "^module github.com/adverax/consensus$" go.mod && head -3 LICENSE \| grep -q "Apache License" && curl -s "https://go.dev/VERSION?m=text" \| head -1 \| grep -qx go1.27.5'` | 0 | all modules verified; chain of checks passed | proven/tasks/walking-skeleton/evidence/AC01-BUILD.log |
| TEST-RACE | check | `go test -race -count=1 ./...` | 0 | all packages ok (e2e behind the e2e tag, not run) | proven/tasks/walking-skeleton/evidence/TEST-RACE.log |
| AC17-REPEAT | check | `go test -race -count=5 -v -run '^(TestInProcessCluster\|TestStartBarrier)$' ./internal/runtime` | 0 | both tests, 5 runs each, PASS | proven/tasks/walking-skeleton/evidence/AC17-REPEAT.log |
| AC08-SIM | check | `sh -c 'go build -o /private/tmp/claude-501/wsout/ws-sim ./cmd/sim && /private/tmp/claude-501/wsout/ws-sim -seed 42 && /private/tmp/claude-501/wsout/ws-sim -nosuchflag; test $? -eq 2'` | 0 | seed 42 PASS events=267; bad flag exit 2 with usage | proven/tasks/walking-skeleton/evidence/AC08-SIM.log |
| AC09-QUICK | check | `go test -race -count=1 -v -run TestQuickMode ./internal/sim/runner` (no pipe; exit is the test exit) | 0 | base seed 1008336665870; mean 266 events per seed; PASS | proven/tasks/walking-skeleton/evidence/AC09-QUICK.log |
| STATIC | security | `make check` | 0 | fmt-check, vet, staticcheck, stdlib-guard (-tags e2e) passed | proven/tasks/walking-skeleton/evidence/STATIC.log |
| VULN | security | `make vuln` | 0 | govulncheck: No vulnerabilities found | proven/tasks/walking-skeleton/evidence/VULN.log |
| SECRETS | security | `make secrets` | 0 | gitleaks git and dir: no leaks found | proven/tasks/walking-skeleton/evidence/SECRETS.log |
| AC-MUTATION | check | `sh /private/tmp/claude-501/ws-mutation.sh` | 0 | detected cases d (time.Now in internal/consensus) and e (go statement in internal/node) and earlier cases; clean again after revert | proven/tasks/walking-skeleton/evidence/AC-MUTATION.log |
| AC09-REPEAT | check | `go test -race -count=1 -v -run TestQuickMode ./internal/sim/runner -base 1008336665870` | 0 | same base seed as AC09-QUICK; mean 266 events per seed; PASS | proven/tasks/walking-skeleton/evidence/AC09-REPEAT.log |
| AC05-FUZZ30 | security | `make fuzz FUZZTIME=30s` | 0 | 10 ok lines (runtime 2, types 8), each about 30 s, no new failing inputs; duration about 309 s | proven/tasks/walking-skeleton/evidence/AC05-FUZZ30.log |

AC-MUTATION uses the script /private/tmp/claude-501/ws-mutation.sh (outside the repository).

Patches: diff-build-e2e, diff-consensus, diff-node-chain-app-wal, diff-runtime-transport-api, diff-sim, diff-types cover c59b3f9..533e4d1 (52 paths, equal to changed-paths.txt). diff-round2-repairs.patch is `git diff c1401fd 533e4d1 -- . ':!proven'` (8 paths). diff-round1-repairs.patch was removed.

Added after round 3 (recorded on HEAD 1cb635c, code equal to candidate 533e4d1; see evidence.json for the commit):

| ID | Kind | Command | Exit | Observation | Log |
|---|---|---|---|---|---|
| AC08-VCS | check | `sh /private/tmp/claude-501/ws-vcs.sh` | 0 | `go run -buildvcs=true -exec 'go version -m' ./cmd/sim` shows vcs.revision=1cb635c5792fb7c33126534cdb2f8aa84441d4f0, equal to HEAD (vcs.modified=true: the log file being written was untracked); plain `go run -exec 'go version -m' ./cmd/sim` shows no vcs.revision line | proven/tasks/walking-skeleton/evidence/AC08-VCS.log |
| R2-MUTATION | check | `sh /private/tmp/claude-501/ws-r2-mutation.sh` | 0 | on a git-archive copy of HEAD: clean passes the 3 test commands; M1 (ReadFrame without bound), M2 (recordDecide removed), M3 (sends recorded as other), M4a (key bytes logged), M4b (hex seed logged) each fail the named test; clean again after | proven/tasks/walking-skeleton/evidence/R2-MUTATION.log |

Scripts are outside the repository: /private/tmp/claude-501/ws-vcs.sh and /private/tmp/claude-501/ws-r2-mutation.sh.
