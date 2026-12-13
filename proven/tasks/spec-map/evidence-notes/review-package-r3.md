# Review package r3 (spec-map)

## git rev-parse 56599c9 56599c9^{tree} HEAD

```
56599c9dd348e430b75bff56ad7c6cafee3f5fb3
8097fc7969422560b92ea2433817763868ce8be8
67e12517f7c568a1c8ed22e65b7dc4dacfdb8bdc
```

## git diff --stat 56599c9 HEAD -- . ':!proven'

```
(empty)
```

## git diff --name-status 652f82d 56599c9 -- . ':!proven'

```
A	docs/spec-map.md
A	docs/specmap_test.go
A	internal/consensus/specmap_facts_test.go
```

## Evidence items (proven/tasks/spec-map/evidence.json)

| id | kind | step | exit | commit |
|---|---|---|---|---|
| BASE | baseline | - | 0 | f966c2822d9ccb19e381add6e209e3b70369993b |
| REG.static | full-regression | static | 0 | a31f45988166651b78f949225ebed515490113b6 |
| REG.vuln | full-regression | vuln | 0 | a31f45988166651b78f949225ebed515490113b6 |
| REG.secrets | full-regression | secrets | 0 | a31f45988166651b78f949225ebed515490113b6 |
| REG.test-race | full-regression | test-race | 0 | a31f45988166651b78f949225ebed515490113b6 |
| REG.test-linux | full-regression | test-linux | 0 | a31f45988166651b78f949225ebed515490113b6 |
| REG.sim-full | full-regression | sim-full | 0 | a31f45988166651b78f949225ebed515490113b6 |
| REG.fuzz | full-regression | fuzz | 0 | a31f45988166651b78f949225ebed515490113b6 |
| REG.demo-smoke | full-regression | demo-smoke | 0 | a31f45988166651b78f949225ebed515490113b6 |
| REG.compose-smoke | full-regression | compose-smoke | 0 | a31f45988166651b78f949225ebed515490113b6 |

Other commit fields in the file (not evidence items): 652f82d116d8b8ea855ebe5e3bc6deacbf5a799a, 56599c9dd348e430b75bff56ad7c6cafee3f5fb3, f8be7301e619d5b886a51205c55a9c69f0958efa.

## proven-check task spec-map --gate review

```
proven-check task spec-map --gate review: PASS (0 fail, 0 warn)
```
Exit code 0.
