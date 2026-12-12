# C-02 check (goal r3, C-02)

C-02 allows product code only in `internal/evidence` (new), `internal/node`, `internal/runtime`, `internal/api`, `cmd/consensusctl`; test files and hooks also in `internal/sim` and `e2e/`.

Changed code paths, `git diff --name-status 0916b98 9983be4 -- . ':!proven'` (16 paths):

- cmd/consensusctl: evidence.go (A), evidence_test.go (A), main.go (M): inside C-02.
- internal/api: api.go (M), api_test.go (M), evidence_test.go (A): inside.
- internal/evidence: codec.go, evidence.go, verify.go, evidence_test.go (all A): inside.
- internal/node: node.go (M), evidence_test.go (A), evidence_prop_test.go (A): inside.
- internal/runtime: runtime.go (M), evidence_test.go (A): inside.
- internal/sim: evidence_test.go (A, test file only): inside (test files allowed).
- e2e/: no change.

A filter for paths outside these (`grep -v`) gave no line. No change in `internal/consensus`, `types`, `chain`, `app`, `mempool`, `wal`, `transport`, `cmd/node`, `Makefile`, `Dockerfile`, `docker-compose.yml`, `internal/archtest`.

Result: all changed code paths are inside C-02.

Contracts diff (`git diff 0916b98 HEAD -- proven/architecture/contracts.md`, 1 file, 11 insertions, 1 deletion):
- one changed line: the Status line (revision 19 text added in front of the unchanged revision 18 text and older text);
- one added section "C7 Evidence JSON clarifications (revision 19, task evidence, A-01)" (10 lines, between the C7 verifier text and "C8. Sim runner").
- No other line changed.

Result: the contracts diff adds only the C7 Evidence JSON clarifications (revision 19) section and the Status revision text.
