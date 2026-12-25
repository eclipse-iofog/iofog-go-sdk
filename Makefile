SHELL = /bin/bash
OS = $(shell uname -s | tr '[:upper:]' '[:lower:]')

GOBIN ?= $(shell go env GOBIN)
ifeq ($(GOBIN),)
GOBIN := $(shell go env GOPATH)/bin
endif

export PATH := $(GOBIN):$(PATH)

# golangci-lint — pinned version; override with GOLANGCI_LINT_VERSION=vX.Y.Z
GOLANGCI_LINT_VERSION ?= v2.16.0
GOLANGCI_LINT         := $(GOBIN)/golangci-lint

# Security tooling — gosec runs outside golangci-lint (edgelet pattern)
GOVULNCHECK_VERSION ?= v1.11.0
GOSEC_VERSION       ?= v2.30.0
GOSEC_SCOPE         := ./pkg/...

# SBOM generator — pinned version; see sbom.json
LICENSEGEN_VERSION ?= v1.0.0
LICENSEGEN         := go run github.com/Datasance/license-gen/cmd/license-gen@$(LICENSEGEN_VERSION)

# Build variables
VERSION ?= $(shell git tag | tail -1 | sed "s|v||g")-dev
COMMIT ?= $(shell git rev-parse HEAD 2>/dev/null)
BUILD_DATE ?= $(shell date +%FT%T%z)
REPORTS_DIR ?= reports
TEST_RESULTS ?= TEST-iofog-go-sdk.txt
TEST_REPORT ?= TEST-iofog-go-sdk.xml

.PHONY: init
init: ## Init git repository
	@cp gitHooks/* .git/hooks/

.PHONY: all
all: test ## Generate code and run tests

.PHONY: clean
clean: ## Clean the working area and the project
	rm -rf $(REPORTS_DIR)

# Import path for pkg/apps (must match go.mod module)
APPS_IMPORT_PATH = github.com/eclipse-iofog/iofog-go-sdk/v3/pkg/apps

# Pin deepcopy-gen; v0.32 cannot parse the Go 1.27 standard library
DEEPCOPY_GEN_VERSION ?= v0.37.4

.PHONY: install-tools
install-tools: ## Install deepcopy-gen (pinned to DEEPCOPY_GEN_VERSION)
	go install -v k8s.io/code-generator/cmd/deepcopy-gen@$(DEEPCOPY_GEN_VERSION)

.PHONY: gen gen-darwin gen-linux gen-check gen-deepcopy-run
gen: install-tools ## Generate deepcopy (auto-selects darwin vs linux sed)
ifeq ($(OS),darwin)
	@$(MAKE) gen-darwin
else
	@$(MAKE) gen-linux
endif

gen-darwin: install-tools ## Generate deepcopy for pkg/apps (macOS BSD sed)
	@sed -i '' -E 's|//(.*// \+k8s:deepcopy-gen=ignore)|\1|g' pkg/apps/types.go
	@sed -i '' -E 's|(.*// \+k8s:deepcopy-gen=ignore)|//\1|g' pkg/apps/types.go
	@$(MAKE) gen-deepcopy-run
	@sed -i '' -E 's|//(.*// \+k8s:deepcopy-gen=ignore)|\1|g' pkg/apps/types.go

gen-linux: install-tools ## Generate deepcopy for pkg/apps (GNU sed; use in CI)
	@sed -i -E 's|//(.*// \+k8s:deepcopy-gen=ignore)|\1|g' pkg/apps/types.go
	@sed -i -E 's|(.*// \+k8s:deepcopy-gen=ignore)|//\1|g' pkg/apps/types.go
	@$(MAKE) gen-deepcopy-run
	@sed -i -E 's|//(.*// \+k8s:deepcopy-gen=ignore)|\1|g' pkg/apps/types.go

gen-deepcopy-run:
	cd pkg/apps && deepcopy-gen \
		--output-file=deepcopy_generated.go \
		--go-header-file=../../boilerplate.go.txt \
		$(APPS_IMPORT_PATH)

gen-check: gen ## Fail if pkg/apps/deepcopy_generated.go drift
	@git diff --exit-code pkg/apps/deepcopy_generated.go pkg/apps/types.go \
		|| (echo "ERROR: deepcopy drift — run 'make gen' (or 'make gen-linux' on CI) and commit" && exit 1)
	@echo "pkg/apps/deepcopy_generated.go is up to date"

.PHONY: $(GOLANGCI_LINT)
$(GOLANGCI_LINT):
	@if [ "$$($(GOLANGCI_LINT) version --short 2>/dev/null)" != "$(GOLANGCI_LINT_VERSION:v%=%)" ]; then \
		echo "Installing golangci-lint $(GOLANGCI_LINT_VERSION) -> $(GOBIN)..."; \
		curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh \
			| sh -s -- -b $(GOBIN) $(GOLANGCI_LINT_VERSION); \
	fi

.PHONY: install-lint
install-lint: $(GOLANGCI_LINT) ## Install golangci-lint (pinned to GOLANGCI_LINT_VERSION)
	@$(GOLANGCI_LINT) version

.PHONY: lint
lint: $(GOLANGCI_LINT) ## Run linters (auto-installs golangci-lint if needed)
	@echo "Running golangci-lint $(GOLANGCI_LINT_VERSION)..."
	@$(GOLANGCI_LINT) run --config .golangci.yaml ./pkg/...

.PHONY: lint-fix
lint-fix: $(GOLANGCI_LINT) ## Run linters and auto-fix issues where possible
	@echo "Running golangci-lint $(GOLANGCI_LINT_VERSION) with --fix..."
	@$(GOLANGCI_LINT) run --config .golangci.yaml ./pkg/... --fix

.PHONY: fmt
fmt: ## Format the source
	@gofmt -s -w .

.PHONY: security-code
security-code: ## Static Go security analysis (gosec; not in golangci-lint)
	@echo "🔍 Running Go static security analysis..."
	@echo "Installing gosec $(GOSEC_VERSION) with $$(go env GOVERSION)..."
	@go install github.com/securego/gosec/v2/cmd/gosec@$(GOSEC_VERSION)
	@gosec -exclude-dir=reports -exclude-generated $(GOSEC_SCOPE)

.PHONY: vulncheck
vulncheck: ## Run dependency vulnerability scan (govulncheck + go mod verify)
	@echo "🔐 Running govulncheck..."
	@echo "Installing govulncheck $(GOVULNCHECK_VERSION) with $$(go env GOVERSION)..."
	@go install golang.org/x/vuln/cmd/govulncheck@$(GOVULNCHECK_VERSION)
	@chmod +x scripts/vulncheck.sh
	@scripts/vulncheck.sh
	@echo "🔍 Verifying module integrity..."
	@go mod verify

.PHONY: sbom sbom-check
sbom: ## Regenerate SBOM.md, LICENSE-3RD-PARTY.md, sbom.cdx.json and sbom.spdx.json
	$(LICENSEGEN) -config sbom.json

sbom-check: ## Fail if the committed SBOM files are stale
	$(LICENSEGEN) -config sbom.json -check

.PHONY: quality
quality: lint security-code vulncheck sbom-check ## Full Plan 4 quality gate

.PHONY: test
test: gen fmt ## Run unit tests
	mkdir -p $(REPORTS_DIR)
	rm -f $(REPORTS_DIR)/*
	set -o pipefail; go list ./pkg/... | xargs -n1 go test -ldflags "$(LDFLAGS)" -v -parallel 1 2>&1 | tee $(REPORTS_DIR)/$(TEST_RESULTS)

.PHONY: list
list: ## List all make targets
	@$(MAKE) -pRrn : -f $(MAKEFILE_LIST) 2>/dev/null | awk -v RS= -F: '/^# File/,/^# Finished Make data base/ {if ($$1 !~ "^[#.]") {print $$1}}' | egrep -v -e '^[^[:alnum:]]' -e '^$@$$' | sort

.PHONY: help
.DEFAULT_GOAL := help
help: ## Get help output
	@grep -h -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-30s\033[0m %s\n", $$1, $$2}'

# Variable outputting/exporting rules
var-%: ; @echo $($*)
varexport-%: ; @echo $*=$($*)
