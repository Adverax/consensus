# Smoke set on main

Date: 2026-12-13
Merge commit: 6fdcf5de7c15adf80d5f70a043cc0d6020656796 (merge of factory/design-doc, branch tip 0dcbb21)
Checks: `git diff --stat 0dcbb21 HEAD` is empty; `git diff --stat c2dec26 HEAD -- . ':!proven'` is empty.
AC-10 (b): BLOBMAIN recorded, exit 0, `git rev-parse HEAD:docs/cft-vs-bft.md` = e98089c550236e3c3a24421f3934e0176fd923fb (the approved blob).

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
| `make demo-smoke` (output in demo-smoke.txt) | 0 | e2e tests PASS (163 s). |
