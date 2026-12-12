# Identity, round 2

| Item | Value |
|---|---|
| Base commit | 970c7b093b801a8048463212e7ea861769e263e3 |
| Tree of 970c7b0 | bb90795c821ab08982c21b2a70b300b788f9a976 |
| Tree of 2687226 | 33a1449c6877c9edd859a40d6800a1f99ac3fdfd |
| Tree of a848662 (candidate code commit) | a02d6cd5b20d9a09a5980a9ff02ec33f1a13a095 |
| Tree of HEAD (commit before the package commit: 9a279be) | 5435140719f1ad85543d5b37fa284b1a12d95b84 |
| Record candidate in evidence.json | 1af7cf3de8d3d0149a177a1fac99c80a9b595f84 (tree def4c48dc672357e9ff7b8bd2c64d3ae6cdcb48c) |
| Commit that the recorder wrote for the round 2 items | e9eb0c5b286f2139b65bcc4950bd7365f9db1466 |
| `git diff a848662 HEAD -- . ':!proven'` | empty (checked: 0 bytes of `--stat` output) |
| goal.md blob id | c0ec45d200f4bf5b76b5a905b0431075b4f9ab7c (`git hash-object` of the file and `git rev-parse HEAD:` of the path give the same id) |
| contracts.md blob id at 970c7b0 | 68b20e1775bceb03ff23b4e90742f3ae9e1758cd |
| contracts.md blob id at HEAD | 68b20e1775bceb03ff23b4e90742f3ae9e1758cd (unchanged since 970c7b0; `git diff --stat 970c7b0 HEAD -- proven/architecture/contracts.md` is empty) |

The trees of 2687226, a848662 and HEAD are whole-repository trees. They include `proven/`, so they differ from each other by the records. The check `git diff a848662 HEAD -- . ':!proven'` covers the code.
