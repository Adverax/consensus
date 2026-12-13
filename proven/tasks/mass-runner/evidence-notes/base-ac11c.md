# AC-11 (c) at the base (MR-R1-02)

Worktree `bin/mr-base-c` (detached, base b1f0707, not committed). The file `internal/sim/mixbase_test.go` is a byte-for-byte copy of the candidate file. No helper was added: `mpSetup` and `mpTarget` exist at the base in `mempool_test.go`, and `git diff b1f0707 HEAD -- internal/sim/mempool_test.go internal/sim/scenario.go internal/sim/ws_test.go` is empty, so the test computes the same configurations.

Command: `go test -C bin/mr-base-c -count=1 -v -run TestMR_AC11c ./internal/sim` (log: `base-ac11c.log`). Exit 0, PASS, with the same literal events and digests as the candidate test.
