# Demo task: development run notes (not recorded evidence)

All numbers come from plain development runs on one macOS host (Docker Desktop), base HEAD 7ea9d77 plus the working tree.

## Durations (C-08)
- `make demo-smoke` (6 tests): 142.3 s in the Go test run (TestDemoSmoke 83.0 s, TestDemo_AC01_MakeDemo 15.8 s, TestWS_AC13a 0.9 s, TestWS_AC13b 6.8 s, TestDemoAC06 26.9 s, TestAC12b 8.7 s); about 2.4 min with the build.
- `make compose-smoke`: 72.1 s and 77.8 s (Docker layers cached; `up -d --build` 2 s and 7 s). A cold image build is not measured.
- Sum of the two: about 3.7 min. The sim scenario commands are not run here.
- `go test -race ./...`: 47 s (internal/runtime 46.8 s is the longest package).

## AC-01 (`make demo`, RISK-33 data)
- Height >= 1 on the honest nodes at about 0.1 s after the first log line; the first detection at about 0.04 s after that.
- Load line of the run: `load: submitted=200 accepted=200 rejected=0 committed=200 duration_s=12.00 tps=16.67 mean_commit_ms=1683`.
- At about 16 s after the start (the point of the SIGINT): Evidence items per honest node 20, 18, 18 (earlier runs: 19/17/20, 19/21/19); log sizes node0 22277, node1 20471, node2 20467, node3 (Byzantine) 4405 bytes; `equivocation_detected` lines equal the Evidence items. The rate is about 1 item per second per honest node: about 3600 items and 1.3 MB of log per hour per honest node (linear extrapolation, not measured).

## AC-02..AC-05 (TestDemoSmoke)
- Evidence items on the 3 honest nodes: 9 (at the time of the check, about 1 s after height 1).
- Load: `submitted=200 accepted=200 rejected=0 committed=200 duration_s=11.70 tps=17.09 mean_commit_ms=1704`.

## Compose (AC-07)
- Key service last line after stop and up: `keygen: every genesis.json and node.key exists in /vol: wrote nothing`.
- Partial set (validator 2 without node.key): `keygen: an incomplete set of files, wrote nothing; missing: /vol/2/node.key` (stderr, exit 1).
- New `consensusctl keygen` flags: `--volumes` (bool) and `--host-prefix <p>`; both optional.
