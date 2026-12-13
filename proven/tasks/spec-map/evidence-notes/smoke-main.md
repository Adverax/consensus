# Smoke set on main (merge 0c66f33)

Checkout: main at 0c66f33 (merge of factory/spec-map). `git diff --stat 56599c9 HEAD -- . ':!proven'` is empty.

| Command | Exit | Result |
|---|---|---|
| go build ./... | 0 | ok |
| go vet ./... | 0 | ok |
| go run -buildvcs=true ./cmd/sim -seed 42 -scenario sf1-equivocating-proposer | 0 | PASS, digest 8bd04fda...17cc3e2 |
| ... sf2-double-vote | 0 | PASS, digest c006a608...6eee7 |
| ... sf3-silent | 0 | PASS, digest e07c7041...c2fdd |
| ... sf4-bad-signatures | 0 | PASS, digest 8c905a22...3b4 |
| ... sf5-partition | 0 | PASS, digest 4629da04...bb8 |
| ... sf6-crash-restart | 0 | PASS, digest 45eb1afe...48d |
| determinism pair, seed 7, sf1-equivocating-proposer, twice | 0, 0 | identical line, digest 84ecbfc0...a8ca49, MATCH |
| make demo-smoke | 0 | PASS, e2e package 157.2 s |

Durations were not measured per command (the driver does not allow timing wrappers); the only measured value is the e2e package time above.
