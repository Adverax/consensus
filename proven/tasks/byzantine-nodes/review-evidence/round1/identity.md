# Identity (round 1 evidence package, task byzantine-nodes)

Command: `git rev-parse ca37c23 ca37c23^{tree} 99c19e8 99c19e8^{tree} HEAD HEAD^{tree}`

| Item | Value |
|---|---|
| Base commit (ca37c23) | ca37c2386e57909d51ceee75c3f6bd4bdca7e2de |
| Base tree | f752ca8cbaf7b4a12af688956f7f0be3b91667f4 |
| Candidate code commit (99c19e8) | 99c19e8323f9269c5454b7cd4e68a6e23302f5e0 |
| Candidate tree | 8ba52fe0083db311f63739d05e0a69331b54c802 |
| HEAD at preparation (bdd53b4) | bdd53b4478cb917ee15904542505db764f3c7095 |
| HEAD tree | cce44c75d8d5f864505b4fd2c733d104b64c208f |

The candidate in `proven/tasks/byzantine-nodes/evidence.json` is commit 99c19e8323f9269c5454b7cd4e68a6e23302f5e0, tree 8ba52fe0083db311f63739d05e0a69331b54c802 (same values).

Branch: `factory/byzantine-nodes`.

## Code at HEAD against the candidate

Command: `git diff --stat 99c19e8 HEAD -- . ':!proven'`
Result: empty (no output). The code outside `proven/` at HEAD (bdd53b4) is the code of the candidate 99c19e8.

## Untracked and modified files outside `proven/factory/` (from `git status --short`)

All of them are inside `proven/` (none is code):

```
 M proven/tasks/byzantine-nodes/evidence.json
 M proven/tasks/byzantine-nodes/runs.jsonl
?? proven/tasks/byzantine-nodes/evidence/REG.secrets.log
?? proven/tasks/byzantine-nodes/evidence/REG.static.log
?? proven/tasks/byzantine-nodes/evidence/REG.test-race.log
?? proven/tasks/byzantine-nodes/evidence/REG.vuln.log
```

Untracked files outside `proven/` and outside git-ignored `bin/`: none.
(The status at the time of this command also showed this package directory as new files; they are the output of this clerk task.)
