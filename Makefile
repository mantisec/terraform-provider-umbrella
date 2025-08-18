# Generic Terraform Provider - Build Automation

# Variables
# Auto-detect provider name from go.mod or use environment variable
MODULE_NAME=$(shell go mod edit -json | grep '"Path"' | sed 's/.*"github.com\/[^\/]*\/\([^"]*\)".*/\1/')
BINARY_NAME?=$(MODULE_NAME)
PROVIDER_NAME?=$(shell echo $(BINARY_NAME) | sed 's/terraform-provider-//')
PROVIDER_NAMESPACE?=local
PROVIDER_ORG?=example
VERSION?=0.2.0
GOOS?=windows
GOARCH?=amd64

# Default target
.PHONY: all
all: build

# Build the provider
.PHONY: build
build:
	go build -o $(BINARY_NAME).exe

# Build for specific OS/Architecture
.PHONY: build-cross
build-cross:
	GOOS=$(GOOS) GOARCH=$(GOARCH) go build -o $(BINARY_NAME)-$(GOOS)-$(GOARCH)

# Run tests
.PHONY: test
test:
	go test ./...

# Run tests with coverage
.PHONY: test-coverage
test-coverage:
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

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
	rm -f $(BINARY_NAME).exe
	rm -f $(BINARY_NAME)-*
	rm -f coverage.out coverage.html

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
	mkdir -p ~/.terraform.d/plugins/$(PROVIDER_NAMESPACE)/$(PROVIDER_ORG)/$(PROVIDER_NAME)/$(VERSION)/windows_amd64/
	cp $(BINARY_NAME).exe ~/.terraform.d/plugins/$(PROVIDER_NAMESPACE)/$(PROVIDER_ORG)/$(PROVIDER_NAME)/$(VERSION)/windows_amd64/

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
	@echo "  build           - Build the provider binary"
	@echo "  build-cross     - Cross-compile for specific OS/Architecture"
	@echo "  test            - Run tests"
	@echo "  test-coverage   - Run tests with coverage report"
	@echo "  fmt             - Format Go code"
	@echo "  lint            - Run linter"
	@echo "  clean           - Clean build artifacts"
	@echo "  deps            - Install/update dependencies"
	@echo "  docs            - Generate documentation"
	@echo "  install-local   - Install provider locally for development"
	@echo "  validate-examples - Validate all Terraform examples"
	@echo "  release-test    - Test release build with GoReleaser"
	@echo "  help            - Show this help message"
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
