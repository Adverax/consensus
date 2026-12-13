# Identity (round 1)
## git rev-parse 8880c37 8880c37^{tree} b1f0707 HEAD (4th line is HEAD)
8880c373e67aa6ba044c2f9684b4b64d8e1a9851
6b9624a0e7050e322f5c25fd0039700d747a14aa
b1f070717eab0ac99e166cee7aa9b2391f80aa4f
cdc0e593b418fad53c2fcd7cec45b98a8a4214d0
## name-status
M	CLAUDE.md
M	Makefile
M	cmd/sim/main.go
M	cmd/sim/main_test.go
A	cmd/sim/mix_test.go
A	cmd/sim/summary.go
A	internal/sim/mix.go
A	internal/sim/mix_test.go
A	internal/sim/mixbase_test.go
M	internal/sim/oracle.go
M	internal/sim/runner/runner_test.go
M	internal/sim/sim.go
A	internal/sim/workload.go
A	internal/sim/workload_test.go
## stat
 CLAUDE.md                          |   2 +-
 Makefile                           |   3 +-
 cmd/sim/main.go                    |  17 +-
 cmd/sim/main_test.go               |   7 +-
 cmd/sim/mix_test.go                | 160 +++++++++++++++++
 cmd/sim/summary.go                 |  93 ++++++++++
 internal/sim/mix.go                | 345 +++++++++++++++++++++++++++++++++++
 internal/sim/mix_test.go           | 358 +++++++++++++++++++++++++++++++++++++
 internal/sim/mixbase_test.go       |  39 ++++
 internal/sim/oracle.go             |  10 ++
 internal/sim/runner/runner_test.go |  39 +++-
 internal/sim/sim.go                |  30 +++-
 internal/sim/workload.go           | 195 ++++++++++++++++++++
 internal/sim/workload_test.go      | 218 ++++++++++++++++++++++
 14 files changed, 1503 insertions(+), 13 deletions(-)
## git status --short (proven/factory/* are driver records, not task files; bin/ is git-ignored)
 M proven/factory/denials.md
 M proven/tasks/mass-runner/state.md
?? proven/factory/sessions/3f9680a5-4632-426a-b8f4-5208b8cd53b6.json
?? proven/factory/sessions/5b775abb-b43a-4267-82fd-fe10716b846e.json
?? proven/factory/sessions/7310077a-8095-4b1a-b12e-0d76e2313294.json
?? proven/factory/sessions/7ccecc4b-50f2-4873-b1ec-09041615496c.json
?? proven/factory/sessions/90bcf731-fb25-4250-a702-bd51f441f208.json
?? proven/factory/sessions/936fccab-6548-4e4a-854f-7b7f07da51f2.json
?? proven/factory/sessions/e3ea6b77-c9fe-4fbf-9c59-ef7666583771.json
?? proven/factory/sessions/feb3a0fc-a335-4b7a-bf44-f02b6e554699.json
?? proven/tasks/mass-runner/review-evidence/
## Untracked outside proven/ and bin/
(end of list; empty = none)
## git diff --stat 8880c37 HEAD -- . :!proven (expect empty)
(end of output; empty = no code change after candidate)
