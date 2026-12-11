# Identity of the vote-conflicts candidate

- Base commit: 55463b6e9d072aeb4caddaedb82d96b7a5b59542
- Candidate code commit: 1991146d5fc0532fae1fa9e10fff2d3b3ebeded7
- Candidate tree (`git rev-parse 1991146^{tree}`): 656324be65527cd66dcfaec8c071577540f3b72c
- HEAD at the time of writing: ac694114cd1054d4aaa68a51a491c055799bd9a3 (branch factory/vote-conflicts)
- Commits after 1991146 change only `proven/`: `git diff --stat 1991146 HEAD -- . ':!proven'` gives empty output (0 lines).
- Untracked or modified files in scope (`git status --short`, excluding `proven/factory/`): only these paths, all under `proven/tasks/vote-conflicts/`:
  - modified: evidence.json, runs.jsonl
  - untracked: evidence/REG.*.log (regression logs), evidence/review-package/
  - No file outside `proven/` is modified or untracked.
- Changed code paths: see `paths.txt`. Full diff: `diff.patch` (1143 lines; not split).
