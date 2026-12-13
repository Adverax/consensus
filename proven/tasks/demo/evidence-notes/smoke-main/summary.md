# smoke-main for task demo
Merge commit: 5b39d15 (main, merge of factory/demo; main base 7e35dbb)
Durations: not recorded (time builtin is denied by the driver). demo-smoke e2e package took 154.798s.
Commands, all exit 0:
- go build ./... (build.log)
- go vet ./... (vet.log)
- go run ./cmd/sim -seed 42 -scenario sf1-equivocating-proposer (sf1.log)
- go run ./cmd/sim -seed 42 -scenario sf2-double-vote (sf2.log)
- go run ./cmd/sim -seed 42 -scenario sf3-silent (sf3.log)
- go run ./cmd/sim -seed 42 -scenario sf4-bad-signatures (sf4.log)
- go run ./cmd/sim -seed 42 -scenario sf5-partition (sf5.log)
- go run ./cmd/sim -seed 42 -scenario sf6-crash-restart (sf6.log)
- determinism pair: go run ./cmd/sim -seed 7 -scenario sf1-equivocating-proposer twice (det1.log, det2.log): identical lines, digest 84ecbfc0...a8ca49, MATCH
- make demo-smoke (demo-smoke.log)
