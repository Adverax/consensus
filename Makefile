# Build, check and test commands. Tools are pinned here and installed outside
# go.mod with `go install <pkg>@<version>` (`make tools`). Product code uses the
# standard library only (PC-13).

GO ?= go
MODULE := github.com/adverax/consensus

STATICCHECK_PKG := honnef.co/go/tools/cmd/staticcheck
STATICCHECK_VERSION := v0.8.2
GOVULNCHECK_PKG := golang.org/x/vuln/cmd/govulncheck
GOVULNCHECK_VERSION := v1.10.0
GITLEAKS_PKG := github.com/gitleaks/gitleaks/v8
GITLEAKS_VERSION := v8.30.1

FUZZTIME ?= 30s
FUZZMINIMIZETIME ?= 10s

# The e2e build tag adds the process tests of e2e/ to vet, staticcheck and the stdlib guard.
TAGS := -tags e2e

# The pinned builder image (ADR-0001): the same tag and digest as the Dockerfile.
GOLANG_IMAGE := golang:1.27.5@sha256:6db9523eb7ed8157357b9730693b4f860d7b087b22b3beda68c31f222a90f3c4

# Built binaries go to bin/; the demo keys and logs go to .demo/. Both are
# ignored by Git (keys are never committed: C-04, T-17).
BIN_DIR := bin

.PHONY: all build tools check fmt-check vet staticcheck stdlib-guard vuln secrets test fuzz \
	sim-full demo demo-smoke compose-smoke test-linux fscheck

all: build check test

build:
	$(GO) build ./...

# Install the pinned tools. The binaries go to $(go env GOPATH)/bin.
tools:
	$(GO) install $(STATICCHECK_PKG)@$(STATICCHECK_VERSION)
	$(GO) install $(GOVULNCHECK_PKG)@$(GOVULNCHECK_VERSION)
	$(GO) install $(GITLEAKS_PKG)@$(GITLEAKS_VERSION)

# Each tool must be installed at its pinned version.
# Arguments: tool name, version command, pinned version.
define need_tool
@command -v $(1) >/dev/null 2>&1 || { echo "$(1) is not installed: run 'make tools'"; exit 1; }
@$(1) $(2) 2>&1 | grep -qF '$(patsubst v%,%,$(3))' || { echo "$(1) is not at the pinned version $(3): run 'make tools'"; exit 1; }
endef

# Security tooling baseline, static part: format, vet, staticcheck, stdlib guard.
check: fmt-check vet staticcheck stdlib-guard

fmt-check:
	@bad="$$(gofmt -l .)"; if [ -n "$$bad" ]; then echo "gofmt: these files need formatting:"; echo "$$bad"; exit 1; fi

vet:
	$(GO) vet $(TAGS) ./...

staticcheck:
	$(call need_tool,staticcheck,-version,$(STATICCHECK_VERSION))
	staticcheck $(TAGS) ./...

# PC-13: no package outside the standard library and this module (test
# dependencies included), no go.sum, no require or replace line in go.mod.
# `go list -e` lists an unresolved import, so that the filter prints its name.
stdlib-guard:
	@out="$$($(GO) list $(TAGS) -e -deps -test -f '{{if not .Standard}}{{.ImportPath}}{{end}}' ./...)" || { echo "stdlib guard: go list failed"; exit 1; }; \
	bad="$$(printf '%s\n' "$$out" | grep -v '^$$' | grep -E -v '^github\.com/adverax/consensus([/ .[]|$$)' || true)"; \
	if [ -n "$$bad" ]; then echo "stdlib guard: packages outside the standard library and $(MODULE):"; echo "$$bad"; exit 1; fi; \
	if [ -e go.sum ]; then echo "stdlib guard: go.sum exists"; exit 1; fi; \
	if grep -qE '^[[:space:]]*(require|replace)' go.mod; then echo "stdlib guard: go.mod has require or replace"; exit 1; fi

vuln:
	$(call need_tool,govulncheck,-version,$(GOVULNCHECK_VERSION))
	govulncheck ./...

# Secret scan: Git history and working tree.
secrets:
	$(call need_tool,gitleaks,version,$(GITLEAKS_VERSION))
	gitleaks git --no-banner --redact .
	gitleaks dir --no-banner --redact .

test:
	$(GO) test -race ./...

# One invocation per fuzz target; -fuzz accepts one match only.
fuzz:
	@set -e; grep -rHo '^func Fuzz[A-Za-z0-9_]*' --include='*_test.go' internal cmd | sort | while IFS=: read -r file decl; do \
		dir=$$(dirname "$$file"); name=$${decl#func }; \
		echo "== fuzz $$dir $$name ($(FUZZTIME))"; \
		$(GO) test "./$$dir" -run='^$$' -fuzz="^$$name\$$" -fuzztime=$(FUZZTIME) -fuzzminimizetime=$(FUZZMINIMIZETIME) || exit 1; \
	done

# Full mode (NFR-04): 1000 seeds of the scenario mix (each seed selects a fault
# category, A-01 of task mass-runner), without the race detector.
sim-full:
	$(GO) run -buildvcs=true ./cmd/sim -mode full

# `make demo`: fresh keys and genesis in the ignored demo directory, and 4
# validator processes on 127.0.0.1: indexes 0..2 run bin/node, index 3 runs
# bin/byznode (the Byzantine validator: it signs two conflicting votes for each
# own vote). All use the default block interval (1 s). Then the client step: one
# `put`, a `get` from each honest node, and `consensusctl load` against the four
# validators. A failure of the client step prints the error, stops all processes
# and exits with a non-zero code. Then it runs until Ctrl-C.
# Logs: .demo/node<i>.log (look for `equivocation_detected` and `decided`).
# Status: curl 127.0.0.1:27000/status (ports 27000..27003).
# Data: .demo/node<i> holds the WAL and the blocks of node i (ignored by Git).
demo:
	$(GO) build -o $(BIN_DIR)/node ./cmd/node
	$(GO) build -o $(BIN_DIR)/byznode ./cmd/byznode
	$(GO) build -o $(BIN_DIR)/consensusctl ./cmd/consensusctl
	rm -rf .demo
	$(BIN_DIR)/consensusctl keygen --n 4 --out .demo
	@pids=""; \
	stopall() { trap - INT TERM EXIT; kill $$pids 2>/dev/null; wait; }; \
	trap 'stopall; exit 130' INT TERM; trap 'stopall' EXIT; \
	fail() { echo "make demo: $$1" >&2; exit 1; }; \
	ctl=$(BIN_DIR)/consensusctl; \
	for i in 0 1 2; do \
		$(BIN_DIR)/node -genesis .demo/genesis.json -key .demo/node$$i.key -index $$i -data .demo/node$$i 2> .demo/node$$i.log & \
		pids="$$pids $$!"; \
	done; \
	$(BIN_DIR)/byznode -genesis .demo/genesis.json -key .demo/node3.key -index 3 -data .demo/node3 2> .demo/node3.log & \
	pids="$$pids $$!"; \
	echo "4 validators run (3 honest, validator 3 is Byzantine); logs in .demo/node<i>.log; Ctrl-C stops"; \
	n=0; ready=""; \
	while [ $$n -lt 60 ] && [ -z "$$ready" ]; do \
		ready=1; \
		for i in 0 1 2; do \
			$$ctl status --addr 127.0.0.1:$$((27000+i)) 2>/dev/null | grep -Eq '"height": *[1-9]' || ready=""; \
		done; \
		[ -n "$$ready" ] || { n=$$((n+1)); sleep 1; }; \
	done; \
	[ -n "$$ready" ] || fail "the honest validators did not reach height 1 within 60 s (see .demo/node<i>.log)"; \
	$$ctl put --addr 127.0.0.1:27000 demo-key demo-value || fail "put failed"; \
	for i in 0 1 2; do \
		n=0; got=""; \
		while [ $$n -lt 30 ] && [ -z "$$got" ]; do \
			got="$$($$ctl get --addr 127.0.0.1:$$((27000+i)) demo-key 2>/dev/null)" || { got=""; n=$$((n+1)); sleep 1; }; \
		done; \
		[ -n "$$got" ] || fail "get demo-key from node $$i: not committed within 30 s"; \
		echo "$$got"; \
	done; \
	$$ctl load || fail "load failed"; \
	echo "demo runs; Ctrl-C stops"; \
	wait

# Process end-to-end tests (task demo): the real `make demo` (default ports; AC-01), the
# demo composition with a Byzantine process (TestDemoSmoke: AC-02..AC-05), the restart
# with the default pause (AC-06), and the earlier process tests. The timeout is a guard:
# it is not less than the sum of the worst-case bounds of the tests (C-08).
demo-smoke:
	$(GO) test $(TAGS) -count=1 -timeout 35m -v -run '^(TestDemo_AC01_MakeDemo|TestDemoSmoke|TestDemoAC06_KillRestartCatchUp|TestWS_AC13a_NoDataFlag|TestWS_AC13b_KillRestart|TestAC12b_ThreeOfFourProcessesProgress)$$' ./e2e

# Compose end-to-end test (AC-07): needs only Docker: build, up, checks, stop and up, partial set, down -v.
compose-smoke:
	$(GO) test $(TAGS) -count=1 -timeout 30m -v -run '^TestComposeSmoke$$' ./e2e

# All tests on Linux, in the pinned golang container (NFR-09). The repository is
# mounted read-only; the build cache and the file system check volume are named volumes.
test-linux:
	docker volume create consensus-gocache >/dev/null
	docker volume create consensus-fscheck >/dev/null
	docker run --rm -v "$$(pwd)":/src:ro -v consensus-gocache:/gocache -v consensus-fscheck:/fscheck \
		-e GOCACHE=/gocache -e FSCHECK_DIR=/fscheck -w /src $(GOLANG_IMAGE) go test -race -count=1 ./...

# The file system check of ADR-0005 on a Docker named volume (AC-14). It prints
# the file system type of the volume. The target fails if the test did not pass.
fscheck:
	docker volume create consensus-gocache >/dev/null
	docker volume create consensus-fscheck >/dev/null
	@out="$$(docker run --rm -v "$(CURDIR)":/src:ro -v consensus-gocache:/gocache -v consensus-fscheck:/fscheck \
		-e GOCACHE=/gocache -e FSCHECK_DIR=/fscheck -w /src $(GOLANG_IMAGE) \
		go test -count=1 -v -run '^TestFilesystemAtomicReplace$$' ./internal/wal 2>&1)" || { echo "$$out"; exit 1; }; \
	echo "$$out"; echo "$$out" | grep -q -- '--- PASS: TestFilesystemAtomicReplace' || { echo "fscheck: the test did not pass"; exit 1; }
