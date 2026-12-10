# Makefile for Verda Terraform Provider
#
# Usage:
#   make help          - Show this help
#   make build         - Build the provider
#   make install       - Install provider locally for testing
#   make test          - Run unit tests
#   make test-integration - Run integration tests
#   make pre-commit    - Run all configured pre-commit hooks
#   make lint          - Run Go linting
#   make security      - Run security scan (gitleaks + gosec)
#   make fmt           - Format Go and Terraform code
#   make license       - Add Apache 2.0 headers to Go files (google/addlicense)
#   make license-check - Verify Go files have license headers (CI)
#   make clean         - Clean build artifacts
#   make changelog     - Preview changelog entries since the last release (git-cliff)
#   make release VERSION=vX.Y.Z - Prepend the release section to CHANGELOG.md (git-cliff)
#

.PHONY: help build install test test-integration pre-commit lint security fmt license license-check clean clean-test changelog check-git-cliff release

# Default target
.DEFAULT_GOAL := help

# Variables
BINARY_NAME := terraform-provider-verda
VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
GO := go
GOFMT := gofmt
GOFLAGS := -ldflags "-s -w -X main.version=$(VERSION)"

# Colors
CYAN := \033[36m
GREEN := \033[32m
YELLOW := \033[33m
RED := \033[31m
RESET := \033[0m

# Help target
help:
	@echo ""
	@echo "$(CYAN)Verda Terraform Provider$(RESET)"
	@echo ""
	@echo "$(GREEN)Build & Install:$(RESET)"
	@echo "  make build           Build the provider binary"
	@echo "  make install         Install provider locally for testing"
	@echo ""
	@echo "$(GREEN)Testing:$(RESET)"
	@echo "  make test            Run unit tests"
	@echo "  make test-integration Run integration tests (requires .env with credentials)"
	@echo ""
	@echo "$(GREEN)Code Quality:$(RESET)"
	@echo "  make pre-commit      Run all configured pre-commit hooks"
	@echo "  make lint            Run Go linting (golangci-lint)"
	@echo "  make security        Run security scans (gitleaks + gosec)"
	@echo "  make fmt             Format Go and Terraform code"
	@echo "  make license         Add Apache 2.0 headers to *.go (excludes vendor/)"
	@echo "  make license-check   Fail if any *.go is missing a license header"
	@echo ""
	@echo "$(GREEN)Maintenance:$(RESET)"
	@echo "  make clean           Clean build artifacts"
	@echo "  make deps            Download dependencies"
	@echo ""
	@echo "$(GREEN)Release:$(RESET)"
	@echo "  make changelog       Preview changelog entries since the last release (git-cliff)"
	@echo "  make release VERSION=vX.Y.Z  Prepend the vX.Y.Z section to CHANGELOG.md (git-cliff)"
	@echo "                       Releases normally run from the Release workflow; see README."
	@echo ""

# Build the provider
build:
	@echo "$(CYAN)Building $(BINARY_NAME)...$(RESET)"
	$(GO) build $(GOFLAGS) -o $(BINARY_NAME) .
	@echo "$(GREEN)Build complete: $(BINARY_NAME)$(RESET)"

# Install provider locally for testing
install: build
	@echo "$(CYAN)Installing provider locally...$(RESET)"
	@mkdir -p ~/.terraform.d/plugins/verda-cloud/verda/99.0.0/$$($(GO) env GOOS)_$$($(GO) env GOARCH)
	@cp $(BINARY_NAME) ~/.terraform.d/plugins/verda-cloud/verda/99.0.0/$$($(GO) env GOOS)_$$($(GO) env GOARCH)/
	@echo "$(GREEN)Provider installed to ~/.terraform.d/plugins/verda-cloud/verda/99.0.0/$(RESET)"

# Run unit tests
test:
	@echo "$(CYAN)Running unit tests...$(RESET)"
	$(GO) test -v -short ./...

# Run integration tests
test-integration:
	@echo "$(CYAN)Running integration tests...$(RESET)"
	@if [ -f .env ]; then \
		echo "$(YELLOW)Loading environment from .env...$(RESET)"; \
		set -a && . ./.env && set +a && ./scripts/run-integration-tests.sh; \
	else \
		echo "$(YELLOW)No .env file found, running without additional env vars...$(RESET)"; \
		./scripts/run-integration-tests.sh; \
	fi

# Run all configured pre-commit hooks
pre-commit:
	@echo "$(CYAN)Running pre-commit hooks...$(RESET)"
	@command -v pre-commit >/dev/null 2>&1 || (echo "$(RED)pre-commit is not installed. Install it with pipx/pip/brew and rerun.$(RESET)" && exit 1)
	pre-commit run --all-files

# Run Go linting only
lint:
	@echo "$(CYAN)Running golangci-lint...$(RESET)"
	golangci-lint run --timeout=5m

# Run security scans
security:
	@echo "$(CYAN)Running security scans...$(RESET)"
	@echo ""
	@echo "$(YELLOW)Gitleaks (secret detection):$(RESET)"
	gitleaks detect --source . --config .gitleaks.toml --verbose
	@echo ""
	@echo "$(YELLOW)Gosec (Go security scanner):$(RESET)"
	gosec -exclude-dir=test ./...

# Format code
fmt:
	@echo "$(CYAN)Formatting code...$(RESET)"
	@echo "$(YELLOW)Formatting Go code...$(RESET)"
	$(GOFMT) -w .
	$(GO) mod tidy
	@echo "$(YELLOW)Formatting Terraform code...$(RESET)"
	terraform fmt -recursive examples/ test/ 2>/dev/null || true
	@echo "$(GREEN)Formatting complete$(RESET)"

# Add Apache 2.0 file headers to Go sources only (does not touch YAML/shell/etc.)
license:
	@echo "$(CYAN)Adding license headers to Go files...$(RESET)"
	find . -name '*.go' -not -path './vendor/*' -print0 | xargs -0 $(GO) run github.com/google/addlicense@v1.2.0 -c "Verda Cloud Oy" -l apache -y 2026 -v
	@echo "$(GREEN)License headers updated$(RESET)"

license-check:
	@echo "$(CYAN)Checking license headers on Go files...$(RESET)"
	find . -name '*.go' -not -path './vendor/*' -print0 | xargs -0 $(GO) run github.com/google/addlicense@v1.2.0 -c "Verda Cloud Oy" -l apache -y 2026 -check
	@echo "$(GREEN)All Go files have license headers$(RESET)"

# Download dependencies
deps:
	@echo "$(CYAN)Downloading dependencies...$(RESET)"
	$(GO) mod download
	$(GO) mod tidy
	@echo "$(GREEN)Dependencies updated$(RESET)"

# Clean build artifacts
clean:
	@echo "$(CYAN)Cleaning build artifacts...$(RESET)"
	rm -f $(BINARY_NAME)
	rm -rf dist/
	$(GO) clean
	@echo "$(GREEN)Clean complete$(RESET)"

# Clean test resources
clean-test:
	@echo "$(CYAN)Cleaning test resources...$(RESET)"
	./scripts/run-integration-tests.sh --cleanup-only

# Release management (git-cliff, config in cliff.toml)
# VERSION has a git-describe default above, so `release` checks its format, not emptiness.
check-git-cliff:
	@command -v git-cliff >/dev/null 2>&1 || { \
		echo "$(RED)Error: git-cliff is not installed$(RESET)"; \
		echo "Install: pip install git-cliff==2.13.1  OR  brew install git-cliff"; \
		exit 1; \
	}

changelog: check-git-cliff
	@git-cliff --unreleased --strip header

release: check-git-cliff
	@if ! echo "$(VERSION)" | grep -Eq '^v[0-9]+\.[0-9]+\.[0-9]+$$'; then \
		echo "$(RED)Error: VERSION must be vX.Y.Z (got '$(VERSION)')$(RESET)"; \
		echo "Usage: make release VERSION=v1.0.0"; \
		exit 1; \
	fi
	@if git rev-parse -q --verify "refs/tags/$(VERSION)" >/dev/null; then \
		echo "$(RED)Error: tag $(VERSION) already exists$(RESET)"; \
		exit 1; \
	fi
	@PREV_TAG=$$(git tag --list 'v*' --sort=-v:refname | head -n1); \
	if [ -z "$$PREV_TAG" ]; then \
		echo "$(RED)Error: no previous v* tag found$(RESET)"; \
		exit 1; \
	fi; \
	if [ "$$(printf '%s\n%s\n' "$$PREV_TAG" "$(VERSION)" | sort -V | tail -n1)" != "$(VERSION)" ]; then \
		echo "$(RED)Error: $(VERSION) is not newer than the latest tag $$PREV_TAG$(RESET)"; \
		exit 1; \
	fi; \
	if ! git-cliff "$$PREV_TAG..HEAD" --tag "$(VERSION)" --strip header 2>/dev/null | grep -q '^- '; then \
		echo "$(RED)Error: no changelog entries since $$PREV_TAG (only skipped or no commits)$(RESET)"; \
		exit 1; \
	fi; \
	echo "$(CYAN)Prepending $(VERSION) ($$PREV_TAG..HEAD) to CHANGELOG.md...$(RESET)"; \
	git-cliff "$$PREV_TAG..HEAD" --tag "$(VERSION)" --prepend CHANGELOG.md
	@echo "$(GREEN)CHANGELOG.md updated for $(VERSION). Review it before committing.$(RESET)"
