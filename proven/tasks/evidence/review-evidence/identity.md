# Identity (task evidence)

- Base: 0916b98ac8f4047a996003624995e5f897ea659c (code = f577141)
- Candidate (code commit): 9983be4f9fd370ac098efb360af9eda06d19e9be
- Candidate tree (`git rev-parse 9983be4^{tree}`): 5119ba76ad4bdd6b43d973b84ec5358051fb0e90
- HEAD at the regression run: 30af050df3148c803480fc8d43059e981ef9400d
- `git diff --stat 9983be4 HEAD -- . ':!proven'`: empty (commits after 9983be4 change only `proven/`).
- Contract: goal r3, approval "mandate r10, issue rule, contract review round 2"; contracts.md r19.

## Runs in `proven/tasks/evidence/evidence.json`

| id | kind | exit | commit |
|---|---|---|---|
| BASE-test-race | baseline | 0 | f5771411fec9a219ac8a841a9e563039998e6eb9 |
| CAND-test-race | check | 0 | 3a07b5340b0563cc855423803cef2ae36872db94 |
| CAND-check | check | 0 | 3a07b5340b0563cc855423803cef2ae36872db94 |
| CAND-fuzz-short | security | 0 | 3a07b5340b0563cc855423803cef2ae36872db94 |
| AC05b-digest-compare | check | 0 | 3a07b5340b0563cc855423803cef2ae36872db94 |
| REG.static | full-regression (static) | 0 | 30af050df3148c803480fc8d43059e981ef9400d |
| REG.vuln | full-regression (vuln) | 0 | 30af050df3148c803480fc8d43059e981ef9400d |
| REG.secrets | full-regression (secrets) | 0 | 30af050df3148c803480fc8d43059e981ef9400d |
| REG.test-race | full-regression (test-race) | 0 | 30af050df3148c803480fc8d43059e981ef9400d |
| REG.test-linux | full-regression (test-linux) | 0 | 30af050df3148c803480fc8d43059e981ef9400d |
| REG.sim-full | full-regression (sim-full) | 0 | 30af050df3148c803480fc8d43059e981ef9400d |
| REG.fuzz | full-regression (fuzz) | 0 | 30af050df3148c803480fc8d43059e981ef9400d |
| REG.demo-smoke | full-regression (demo-smoke) | 0 | 30af050df3148c803480fc8d43059e981ef9400d |
| REG.compose-smoke | full-regression (compose-smoke) | 0 | 30af050df3148c803480fc8d43059e981ef9400d |

The "commit" column is the commit that `proven-check` recorded as the checkout HEAD at the start of the run. The candidate code is the same at 3a07b53 and 30af050 (only `proven/` changed after 9983be4).

## Files in this directory
- diff-code.patch: `git diff 0916b98 9983be4 -- . ':!proven'`
- diff-contracts.patch: `git diff 0916b98 HEAD -- proven/architecture/contracts.md`
- changed-paths.txt: diff stat (code) and name-status (all paths) 0916b98..9983be4
- explanation-check.md, c02-check.md
