# Testing Guide - Terraform Provider Umbrella

This document provides comprehensive information about the test suite created for the Generic REST API Terraform Provider scaffolding.

## Test Structure Overview

The test suite follows Go testing best practices with a clear separation between unit tests and integration tests:

```
├── internal/provider/          # Unit tests alongside source code
│   ├── provider_test.go        # Provider core functionality tests
│   ├── client_test.go          # API client and authentication tests
│   ├── config_loader_test.go   # Configuration loading and validation tests
│   ├── resource_factory_test.go # Resource factory and registry tests
│   └── resource_config_test.go # Resource configuration and schema tests
└── tests/integration/          # Integration tests
    └── build_test.go           # Build process and system integration tests
```

## Unit Tests Coverage

### 1. Provider Core Tests (`provider_test.go`)

**Coverage Areas:**

- Provider metadata validation
- Provider schema configuration
- Configuration validation logic
- Resource registration functionality
- Data source registration
- Provider creation and initialization

**Key Test Functions:**

- `TestProvider_Metadata` - Verifies provider type name
- `TestProvider_Schema` - Validates provider schema attributes
- `TestProvider_ConfigureValidation` - Tests configuration validation logic
- `TestProvider_Resources` - Verifies resource registration works
- `TestProviderCreation` - Tests basic provider instantiation
- `TestDefaultConfig` - Validates default configuration values

### 2. API Client Tests (`client_test.go`)

**Coverage Areas:**

- OAuth2 Client Credentials authentication
- API Key authentication
- Bearer Token authentication
- Generic API client functionality
- HTTP request/response handling
- Error handling scenarios
- Authentication token management

**Key Test Functions:**

- `TestOAuth2ClientCredentials` - Tests OAuth2 auth flow
- `TestOAuth2ClientCredentials_ErrorHandling` - Tests auth error scenarios
- `TestAPIKeyAuth` - Tests API key authentication variants
- `TestBearerTokenAuth` - Tests bearer token authentication
- `TestAPIClient` - Tests generic API client HTTP operations
- `TestAPIClient_DefaultConfiguration` - Tests default configuration values
- `TestNewAPIClient_BackwardCompatibility` - Tests backward compatibility

### 3. Configuration Loading Tests (`config_loader_test.go`)

**Coverage Areas:**

- YAML configuration file loading
- Provider configuration validation
- Resource configuration validation
- Directory-based configuration loading
- Error handling for invalid configurations
- Default configuration generation

**Key Test Functions:**

- `TestLoadProviderConfig` - Tests provider YAML loading
- `TestLoadProviderConfig_FileNotFound` - Tests missing file handling
- `TestLoadProviderConfig_InvalidYAML` - Tests invalid YAML handling
- `TestLoadResourceConfigFromFile` - Tests resource config loading
- `TestLoadResourceConfigsFromDirectory` - Tests bulk config loading
- `TestValidateProviderConfig` - Tests provider config validation
- `TestValidateResourceConfig` - Tests resource config validation

### 4. Resource Factory Tests (`resource_factory_test.go`)

**Coverage Areas:**

- Resource factory creation and management
- Resource creation from configuration
- Built-in resource configuration generation
- Resource registry functionality
- Resource registration validation
- Constructor generation for Terraform

**Key Test Functions:**

- `TestNewResourceFactory` - Tests factory creation
- `TestResourceFactory_CreateResource` - Tests resource creation
- `TestResourceFactory_GetBuiltInResourceConfigs` - Tests built-in resources
- `TestResourceRegistry_RegisterResource` - Tests resource registration
- `TestResourceRegistry_RegisterResource_ValidationErrors` - Tests validation
- `TestResourceRegistry_GetResourceConstructors` - Tests constructor generation

### 5. Resource Configuration Tests (`resource_config_test.go`)

**Coverage Areas:**

- Tunnel resource configuration validation
- Terraform schema generation from configuration
- Attribute type conversion (string, int64, bool, list)
- Schema attribute properties (required, optional, computed, sensitive)
- Field mapping configuration
- Default value handling

**Key Test Functions:**

- `TestGetTunnelResourceConfig` - Tests tunnel resource config
- `TestSchemaConfig_GenerateTerraformSchema` - Tests schema generation
- `TestGenerateAttribute` - Tests individual attribute generation
- `TestResourceConfig_Validation` - Tests config validation logic
- `TestEndpointConfig_Structure` - Tests API endpoint configuration
- `TestAttributeConfig_Types` - Tests various attribute types

## Integration Tests Coverage

### Build and System Integration Tests (`build_test.go`)

**Coverage Areas:**

- Build process validation
- Cross-compilation testing
- Binary functionality verification
- Go module integrity
- Code quality checks (fmt, vet, lint)
- Makefile target validation
- Provider initialization testing

**Key Test Functions:**

- `TestBuildProcess` - Tests make build, cross-compilation, dependencies
- `TestProviderBinaryFunctionality` - Tests built binary functionality
- `TestGoModuleIntegrity` - Tests Go module consistency
- `TestCodeQuality` - Tests code formatting and linting
- `TestMakefileTargets` - Tests Makefile targets
- `TestProviderInitialization` - Tests provider import and initialization

## Test Targets in Makefile

The enhanced Makefile provides comprehensive test targets:

### Core Test Targets

- **`make test`** - Run unit tests only (excludes integration tests)
- **`make test-integration`** - Run integration tests only
- **`make test-all`** - Run all tests (unit + integration)

### Coverage Targets

- **`make test-coverage`** - Run unit tests with HTML coverage report
- **`make test-coverage-all`** - Run all tests with coverage report
- **`make test-ci`** - Run tests in CI mode with race detection

### Coverage Output

All coverage targets generate:

- `coverage.out` - Coverage profile data
- `coverage.html` - Interactive HTML coverage report
- Console coverage summary with percentages

## Test Coverage Summary

### Core Functionality Coverage

✅ **Provider Core** - Complete coverage of provider lifecycle
✅ **Authentication** - All auth methods (OAuth2, API Key, Bearer Token)
✅ **Configuration Loading** - YAML loading, validation, error handling
✅ **Resource Factory** - Resource creation, registration, validation
✅ **Schema Generation** - Terraform schema generation from config
✅ **API Client** - HTTP operations, error handling, defaults

### Integration Coverage

✅ **Build Process** - Make targets, cross-compilation, binary validation
✅ **Code Quality** - Formatting, linting, Go module integrity
✅ **System Integration** - Provider initialization, import validation

### Error Handling Coverage

✅ **Configuration Errors** - Invalid YAML, missing files, validation failures
✅ **Authentication Errors** - Invalid credentials, malformed responses
✅ **Registration Errors** - Invalid resource configs, missing attributes
✅ **Build Errors** - Compilation issues, dependency problems

## Recommendations for Future Test Enhancements

### 1. Acceptance Tests

**Priority: High**

- Add Terraform acceptance tests using the provider testing framework
- Test actual Terraform plan/apply/destroy cycles
- Validate resource state management and drift detection

```go
// Example structure for acceptance tests
func TestAccTunnelResource_basic(t *testing.T) {
    resource.Test(t, resource.TestCase{
        PreCheck:  func() { testAccPreCheck(t) },
        Providers: testAccProviders,
        Steps: []resource.TestStep{
            {
                Config: testAccTunnelResourceConfig_basic,
                Check: resource.ComposeTestCheckFunc(
                    testAccCheckTunnelResourceExists("restapi_tunnel.test"),
                ),
            },
        },
    })
}
```

### 2. Mock HTTP Server Tests

**Priority: High**

- Create comprehensive mock HTTP server for API testing
- Test various API response scenarios (success, errors, edge cases)
- Validate request/response handling without external dependencies

### 3. Configuration Template Tests

**Priority: Medium**

- Test loading configurations from external directories
- Validate configuration inheritance and overrides
- Test configuration validation against JSON schemas

### 4. Performance Tests

**Priority: Medium**

- Benchmark configuration loading with large numbers of resources
- Test memory usage and performance with complex schemas
- Validate build time performance

### 5. Security Tests

**Priority: High**

- Test sensitive data handling (API keys, secrets)
- Validate that sensitive fields are properly marked in schemas
- Test authentication token refresh and expiration handling

### 6. CLI Integration Tests

**Priority: Low**

- Test provider installation and local development setup
- Validate provider registry metadata and documentation generation
- Test provider upgrade scenarios

## Running the Tests

### Development Workflow

```bash
# Run unit tests during development
make test

# Run with coverage to check test effectiveness
make test-coverage

# Run all tests before committing
make test-all

# Run in CI mode for comprehensive validation
make test-ci
```

### Continuous Integration

```bash
# Recommended CI pipeline
make deps          # Install dependencies
make fmt           # Format code
make test-ci       # Run tests with race detection and coverage
make build         # Verify build works
make test-integration  # Run integration tests
```

### Coverage Goals

- **Unit Test Coverage**: Target 85%+ line coverage
- **Integration Test Coverage**: All major build and deployment paths
- **Error Path Coverage**: All error conditions should be tested

## Test Maintenance

### Adding New Tests

1. **Unit Tests**: Place alongside source code in same package
2. **Integration Tests**: Add to `tests/integration/` directory
3. **Update Documentation**: Update this guide when adding new test categories

### Test Naming Conventions

- `TestFunctionName_scenario` for unit tests
- `TestAccResourceName_scenario` for acceptance tests
- `TestIntegrationArea_scenario` for integration tests

### Mock and Test Data

- Use `httptest.NewServer()` for HTTP mocking
- Create test configuration files in temporary directories
- Clean up test artifacts in test teardown functions

This comprehensive test suite provides robust validation of the Terraform provider's core functionality, build process, and integration points, ensuring reliability and maintainability as the codebase evolves.
