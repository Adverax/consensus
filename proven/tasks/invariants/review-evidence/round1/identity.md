# Identity: invariants, review round 1 (clerk draft)

## Code identity
| Item | Commit | Tree |
|---|---|---|
| Base (`base.commit` of `evidence.json`) | 970c7b093b801a8048463212e7ea861769e263e3 | bb90795c821ab08982c21b2a70b300b788f9a976 |
| Candidate code commit | 2687226 | 33a1449c6877c9edd859a40d6800a1f99ac3fdfd |
| Candidate of `evidence.json` (`candidate.commit`) | 8ba631f4d339bc5ababb0c1995d6b96b15190d2f | a0f25692c82ef27c858fb6df4d981e3051215ac6 |
| HEAD at the time of writing (evidence commit) | a3c709a8d3f4454d95d24977ff281e45a8bde260 | f41f2c7af1efdaedff9b11e2c80318d64613cc20 |

- `git diff 2687226 HEAD --stat -- . ':!proven'` gives no output: the code is the same at 2687226 and at HEAD.
- `git diff c061952 970c7b0 --stat -- . ':!proven'` gives no output. The baseline items (`BASE-*`) ran on c0619527b66c804751e9d1c0407e8a05fdbf8dd1; the base of the record is 970c7b0.
- The items `CAND-liveness-attribution` and `CAND-fullmode-ratio` ran on 26872269a5acb9c123c02ad71889494ba2e94192. All other `CAND-*` items and the `REG.*` items ran on 8ba631f4d339bc5ababb0c1995d6b96b15190d2f.

## Diff
- Code diff: `proven/tasks/invariants/review-evidence/round1/diff-code.patch` (`git diff 970c7b0 2687226 -- . ':!proven'`).
- Changed paths and stat: `proven/tasks/invariants/review-evidence/round1/changed-paths.txt`.

## Contract and decisions
| Item | Path | Revision | Blob id at HEAD |
|---|---|---|---|
| Task contract | `proven/tasks/invariants/goal.md` | 3 (line 4: "Contract revision: 3") | c0ec45d200f4bf5b76b5a905b0431075b4f9ab7c |
| Interface contracts | `proven/architecture/contracts.md` | 20 (line 3: "accepted ... revision 20") | 68b20e1775bceb03ff23b4e90742f3ae9e1758cd |
| ADR-0002 | `proven/architecture/adr/ADR-0002-execution-model.md` | 4 | f45937229a5be385e8ceaf5f6e9e402af5e62c28 |
| ADR-0003 | `proven/architecture/adr/ADR-0003-bounded-contexts.md` | 2 | 4ca3163f91fa43abfd0601888c868f66d646ee99 |
| ADR-0007 | `proven/architecture/adr/ADR-0007-retransmission-block-sync.md` | 4 | be55d27130de08c9cbf7974412199240df6ed35c |

- `git diff 970c7b0 HEAD -- proven/architecture/contracts.md` gives no output: `contracts.md` did not change between the base and HEAD.

## Evidence notes
- `proven/tasks/invariants/evidence-notes/ac-evidence.md` (blob 53911f6e62f4db4019194211275e78f01e5107d8)
- `proven/tasks/invariants/evidence-notes/mutants.md` (blob ed2fc8e02f8fbb793f59e7bfcdd625547ceca961)
