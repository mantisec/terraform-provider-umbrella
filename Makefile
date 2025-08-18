# Generic Terraform Provider - Build Automation

# Variables
# Auto-detect provider name from go.mod or use environment variable with fallbacks
MODULE_NAME=$(shell go list -m 2>/dev/null | awk -F'/' '{print $$NF}' || echo "terraform-provider-unknown")
BINARY_NAME?=$(MODULE_NAME)
PROVIDER_NAME?=$(shell echo $(BINARY_NAME) | sed 's/terraform-provider-//' | sed 's/^$$/unknown/')
PROVIDER_NAMESPACE?=local
PROVIDER_ORG?=example
VERSION?=0.2.0
GOOS?=$(shell go env GOOS 2>/dev/null || echo "linux")
GOARCH?=$(shell go env GOARCH 2>/dev/null || echo "amd64")

# Default target
.PHONY: all
all: build

# Build the provider
.PHONY: build
build:
	@echo "Building $(BINARY_NAME) for $(GOOS)/$(GOARCH)"
	@if [ "$(GOOS)" = "windows" ]; then \
		GOCACHE=/tmp/gocache GOMODCACHE=/tmp/gomodcache go build -o $(BINARY_NAME).exe; \
	else \
		GOCACHE=/tmp/gocache GOMODCACHE=/tmp/gomodcache go build -o $(BINARY_NAME); \
	fi

# Build for specific OS/Architecture
.PHONY: build-cross
build-cross:
	@if [ "$(GOOS)" = "windows" ]; then \
		GOOS=$(GOOS) GOARCH=$(GOARCH) GOCACHE=/tmp/gocache GOMODCACHE=/tmp/gomodcache go build -o $(BINARY_NAME)-$(GOOS)-$(GOARCH).exe; \
	else \
		GOOS=$(GOOS) GOARCH=$(GOARCH) GOCACHE=/tmp/gocache GOMODCACHE=/tmp/gomodcache go build -o $(BINARY_NAME)-$(GOOS)-$(GOARCH); \
	fi

# Run unit tests (exclude integration tests)
.PHONY: test
test:
	@echo "Running unit tests..."
	go test -v -short ./internal/...

# Run integration tests
.PHONY: test-integration
test-integration:
	@echo "Running integration tests..."
	go test -v ./tests/integration/...

# Run all tests (unit + integration)
.PHONY: test-all
test-all:
	@echo "Running all tests..."
	go test -v ./...

# Run tests with coverage report
.PHONY: test-coverage
test-coverage:
	@echo "Running tests with coverage..."
	go test -coverprofile=coverage.out -covermode=atomic ./internal/...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"
	go tool cover -func=coverage.out

# Run tests with coverage including integration tests
.PHONY: test-coverage-all
test-coverage-all:
	@echo "Running all tests with coverage..."
	go test -coverprofile=coverage.out -covermode=atomic ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"
	go tool cover -func=coverage.out

# Run tests in CI mode (with race detection and verbose output)
.PHONY: test-ci
test-ci:
	@echo "Running tests in CI mode..."
	go test -race -v -coverprofile=coverage.out -covermode=atomic ./...
	go tool cover -func=coverage.out

# Format code
.PHONY: fmt
fmt:
	go fmt ./...

# Lint code
.PHONY: lint
lint:
	golangci-lint run

# Clean build artifacts
.PHONY: clean
clean:
	@echo "Cleaning build artifacts"
	@rm -f $(BINARY_NAME).exe $(BINARY_NAME)
	@rm -f $(BINARY_NAME)-*
	@rm -f coverage.out coverage.html
	@rm -rf tests/integration/test_*
	@echo "Clean complete"

# Install dependencies
.PHONY: deps
deps:
	go mod tidy
	go mod download

# Generate documentation
.PHONY: docs
docs:
	tfplugindocs generate

# Install the provider locally for development
.PHONY: install-local
install-local: build
	@echo "Installing provider locally: $(PROVIDER_NAMESPACE)/$(PROVIDER_ORG)/$(PROVIDER_NAME)/$(VERSION)/$(GOOS)_$(GOARCH)"
	@mkdir -p ~/.terraform.d/plugins/$(PROVIDER_NAMESPACE)/$(PROVIDER_ORG)/$(PROVIDER_NAME)/$(VERSION)/$(GOOS)_$(GOARCH)/
	@if [ "$(GOOS)" = "windows" ]; then \
		cp $(BINARY_NAME).exe ~/.terraform.d/plugins/$(PROVIDER_NAMESPACE)/$(PROVIDER_ORG)/$(PROVIDER_NAME)/$(VERSION)/$(GOOS)_$(GOARCH)/; \
	else \
		cp $(BINARY_NAME) ~/.terraform.d/plugins/$(PROVIDER_NAMESPACE)/$(PROVIDER_ORG)/$(PROVIDER_NAME)/$(VERSION)/$(GOOS)_$(GOARCH)/; \
	fi
	@echo "Provider installed successfully"

# Validate Terraform examples
.PHONY: validate-examples
validate-examples:
	@for dir in examples/*/; do \
		echo "Validating $$dir"; \
		cd $$dir && terraform init && terraform validate && cd ../..; \
	done

# Help target
.PHONY: help
help:
	@echo "Generic Terraform Provider Build System"
	@echo "Provider: $(BINARY_NAME)"
	@echo ""
	@echo "Available targets:"
	@echo "  build             - Build the provider binary"
	@echo "  build-cross       - Cross-compile for specific OS/Architecture"
	@echo "  test              - Run unit tests"
	@echo "  test-integration  - Run integration tests"
	@echo "  test-all          - Run all tests (unit + integration)"
	@echo "  test-coverage     - Run unit tests with coverage report"
	@echo "  test-coverage-all - Run all tests with coverage report"
	@echo "  test-ci           - Run tests in CI mode (with race detection)"
	@echo "  fmt               - Format Go code"
	@echo "  lint              - Run linter"
	@echo "  clean             - Clean build artifacts"
	@echo "  deps              - Install/update dependencies"
	@echo "  docs              - Generate documentation"
	@echo "  install-local     - Install provider locally for development"
	@echo "  validate-examples - Validate all Terraform examples"
	@echo "  release-test      - Test release build with GoReleaser"
	@echo "  help              - Show this help message"
	@echo ""
	@echo "Configuration:"
	@echo "  BINARY_NAME=$(BINARY_NAME)"
	@echo "  PROVIDER_NAME=$(PROVIDER_NAME)"
	@echo "  PROVIDER_NAMESPACE=$(PROVIDER_NAMESPACE)"
	@echo "  PROVIDER_ORG=$(PROVIDER_ORG)"
	@echo "  VERSION=$(VERSION)"

# Test release build with GoReleaser (requires GoReleaser to be installed)
.PHONY: release-test
release-test:
	goreleaser release --snapshot --clean

# Debug target to verify variables
.PHONY: debug-vars
debug-vars:
	@echo "=== Generic Terraform Provider Build Configuration ==="
	@echo "MODULE_NAME: $(MODULE_NAME)"
	@echo "BINARY_NAME: $(BINARY_NAME)"
	@echo "PROVIDER_NAME: $(PROVIDER_NAME)"
	@echo "PROVIDER_NAMESPACE: $(PROVIDER_NAMESPACE)"
	@echo "PROVIDER_ORG: $(PROVIDER_ORG)"
	@echo "VERSION: $(VERSION)"
	@echo "GOOS: $(GOOS)"
	@echo "GOARCH: $(GOARCH)"
