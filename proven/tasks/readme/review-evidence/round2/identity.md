# Identity, round 2 (task readme)

- Base: 1d7e553bfd030d48f0054f4f99d971e5cc2a3c98
- Candidate: 3363afaeecc23723b2256d8eb7887b0fa54133de
- Tree of candidate (`git rev-parse 3363afa^{tree}`): d1bc557b9c5b2abf3062c68ea97834531e91c53a
- Previous candidate (round 1): ab41b4a. Round 0 diff base: bcd7944.
- HEAD: 44367d6886df69a5af44d9c5783d71f7d97e9101
- `git diff --stat 3363afa HEAD -- . ':!proven'`: empty (no output).

## `git diff --name-status 1d7e553 3363afa -- . ':!proven'`

```
M	README.md
A	docs/readme_test.go
```

## `git status --short` (at the time of writing, before this package was added)

```
 M proven/factory/denials.md
?? proven/factory/sessions/0e5bf1a6-8330-4d64-828d-01da6eeca40f.json
?? proven/factory/sessions/45ea4756-fb86-4c67-b11d-86ee3018c746.json
?? proven/factory/sessions/a74fff7c-2626-4f41-a834-3d37b0c9a44f.json
?? proven/factory/sessions/dd1ddb19-9ecb-48d1-ae5d-65de7fc25525.json
?? proven/factory/sessions/ea13c853-700e-4172-b072-2f8f0d2a9967.json
?? proven/factory/sessions/eb104da2-57bc-4802-9308-ca0d96c0744a.json
?? proven/tasks/demo/evidence-notes/e2e_head.tmp
?? proven/tasks/readme/review-evidence/round2/
```

All listed paths are under `proven/`.

## sha256 of the patches

```
78e7f7afabc382946e1184c986b42c0378cd6c531db2ed5e09d6f41f24f35655  diff-full.patch  (1d7e553..3363afa)
e882698d9f1ed2067574fc758c921e9f865c141d7e839158da5217d76299b8a7  diff-r1.patch    (ab41b4a..3363afa)
fbfbe682fa8bf432458563026c71e5dd86dc82223c358d2baa2e401c68856af8  diff-r0.patch    (bcd7944..ab41b4a)
```

All patches exclude `proven/` (`-- . ':!proven'`).
