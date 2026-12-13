# Smoke set on main

Date: 2026-12-13
Merge commit: 673bfb706e08f2b0b0aaeee34ae718f3427dd9a6 (merge of factory/readme, code candidate 3363afa)
Scope diff: `git diff --stat 3363afa HEAD -- . ':!proven'` is empty (exit 0).

| Command | Exit | Result |
|---|---|---|
| `go build ./...` | 0 | Build passed. |
| `go vet ./...` | 0 | No findings. |
| `go run -buildvcs=true ./cmd/sim -seed 42 -scenario sf1-equivocating-proposer` | 0 | PASS, events=949 |
| `... -scenario sf2-double-vote` | 0 | PASS, events=322 |
| `... -scenario sf3-silent` | 0 | PASS, events=528 |
| `... -scenario sf4-bad-signatures` | 0 | PASS, events=966 |
| `... -scenario sf5-partition` | 0 | PASS, events=715 |
| `... -scenario sf6-crash-restart` | 0 | PASS, events=3388 |
| `go run -buildvcs=true ./cmd/sim -seed 7` (twice, det-a.txt and det-b.txt) | 0, 0 | PASS, digest 201e4a34... in both runs |
| `diff det-a.txt det-b.txt` | 0 | Files are identical (determinism pair). |
| `make demo-smoke` | 0 | 6 e2e tests PASS (164 s). |
