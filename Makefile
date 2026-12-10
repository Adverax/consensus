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

.PHONY: all build tools check fmt-check vet staticcheck stdlib-guard vuln secrets test fuzz \
	sim-full demo demo-smoke compose-smoke test-linux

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
	$(GO) vet ./...

staticcheck:
	$(call need_tool,staticcheck,-version,$(STATICCHECK_VERSION))
	staticcheck ./...

# PC-13: no package outside the standard library and this module (test
# dependencies included), no go.sum, no require or replace line in go.mod.
# `go list -e` lists an unresolved import, so that the filter prints its name.
stdlib-guard:
	@out="$$($(GO) list -e -deps -test -f '{{if not .Standard}}{{.ImportPath}}{{end}}' ./...)" || { echo "stdlib guard: go list failed"; exit 1; }; \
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
		$(GO) test "./$$dir" -run='^$$' -fuzz="^$$name\$$" -fuzztime=$(FUZZTIME) || exit 1; \
	done

# Full mode (NFR-04): 1000 seeds, each to height 10, without the race detector.
sim-full:
	$(GO) run ./cmd/sim -mode full

# Later slices replace these targets.
demo demo-smoke compose-smoke test-linux:
	@echo "make $@: implemented in slice S2/S3 (not part of slice S1)"; exit 1
