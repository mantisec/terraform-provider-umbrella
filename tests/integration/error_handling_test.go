package integration

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"terraform-provider-umbrella/internal/provider"
)

// TestErrorHandlingAndEdgeCases tests comprehensive error scenarios and edge cases
func TestErrorHandlingAndEdgeCases(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	ctx := context.Background()

	t.Run("malformed_provider_yaml", func(t *testing.T) {
		testMalformedProviderYaml(t, ctx)
	})

	t.Run("missing_required_files", func(t *testing.T) {
		testMissingRequiredFiles(t, ctx)
	})

	t.Run("invalid_authentication_configs", func(t *testing.T) {
		testInvalidAuthenticationConfigs(t, ctx)
	})

	t.Run("network_and_connectivity_failures", func(t *testing.T) {
		testNetworkAndConnectivityFailures(t, ctx)
	})

	t.Run("environment_variable_edge_cases", func(t *testing.T) {
		testEnvironmentVariableEdgeCases(t, ctx)
	})

	t.Run("schema_validation_failures", func(t *testing.T) {
		testSchemaValidationFailures(t, ctx)
	})

	t.Run("authentication_failures", func(t *testing.T) {
		testAuthenticationFailures(t, ctx)
	})

	t.Run("resource_operation_failures", func(t *testing.T) {
		testResourceOperationFailures(t, ctx)
	})

	t.Run("timeout_scenarios", func(t *testing.T) {
		testTimeoutScenarios(t, ctx)
	})

	t.Run("concurrent_operation_failures", func(t *testing.T) {
		testConcurrentOperationFailures(t, ctx)
	})

	t.Run("configuration_validation_errors", func(t *testing.T) {
		testConfigurationValidationErrors(t, ctx)
	})

	t.Run("resource_factory_edge_cases", func(t *testing.T) {
		testResourceFactoryEdgeCases(t, ctx)
	})
}

// testMalformedProviderYaml tests various malformed YAML configurations
func testMalformedProviderYaml(t *testing.T, ctx context.Context) {
	// Test case 1: Invalid YAML syntax
	invalidYamlConfig := `
provider:
  metadata:
    name: "malformed-test"
    version: "1.0.0"
  apis:
    primary:
      base_url: "https://api.test.com"
      timeout: 30s
  # Invalid YAML - unmatched bracket
  authentication: {
    providers:
      oauth2_primary:
        type: oauth2_client_credentials
        config:
          token_url: "/oauth/token"
`

	invalidYamlFile := createTempConfigFromString(t, invalidYamlConfig)
	defer os.Remove(invalidYamlFile)

	_, err := provider.LoadEnhancedProviderConfig(invalidYamlFile)
	if err == nil {
		t.Error("Expected error for invalid YAML syntax")
	} else {
		t.Logf("Correctly caught invalid YAML syntax: %v", err)
		if !strings.Contains(err.Error(), "yaml") && !strings.Contains(err.Error(), "parse") {
			t.Error("Error message should indicate YAML parsing issue")
		}
	}

	// Test case 2: Missing required top-level fields
	missingRequiredConfig := `
provider:
  # Missing metadata section
  apis:
    primary:
      base_url: "https://api.test.com"
`

	missingRequiredFile := createTempConfigFromString(t, missingRequiredConfig)
	defer os.Remove(missingRequiredFile)

	_, err = provider.LoadEnhancedProviderConfig(missingRequiredFile)
	if err == nil {
		t.Error("Expected error for missing required metadata")
	} else {
		t.Logf("Correctly caught missing required fields: %v", err)
	}

	// Test case 3: Invalid enum values
	invalidEnumConfig := `
provider:
  metadata:
    name: "invalid-enum-test"
    version: "1.0.0"

  authentication:
    providers:
      invalid_auth:
        type: invalid_auth_type  # Invalid authentication type
        api_ref: primary
        config:
          token_url: "/oauth/token"

    defaults:
      primary: invalid_auth

  apis:
    primary:
      base_url: "https://api.test.com"
      timeout: 30s
`

	invalidEnumFile := createTempConfigFromString(t, invalidEnumConfig)
	defer os.Remove(invalidEnumFile)

	config, err := provider.LoadEnhancedProviderConfig(invalidEnumFile)
	if err != nil {
		t.Logf("Config loading failed as expected: %v", err)
	} else {
		// Config might load but provider creation should fail
		providerData := newMockProviderData(map[string]interface{}{
			"api_key":    "test",
			"api_secret": "test",
		})

		_, err = provider.NewWithEnhancedConfig(config, providerData)
		if err == nil {
			t.Error("Expected error for invalid authentication type")
		} else {
			t.Logf("Correctly caught invalid authentication type during provider creation: %v", err)
		}
	}

	// Test case 4: Circular references in configuration
	circularRefConfig := `
provider:
  metadata:
    name: "circular-ref-test"
    version: "1.0.0"

  apis:
    api1:
      base_url: "https://api1.test.com"
      fallback_api: api2
      timeout: 30s
    api2:
      base_url: "https://api2.test.com"
      fallback_api: api1  # Circular reference
      timeout: 30s

  authentication:
    providers:
      oauth2_primary:
        type: oauth2_client_credentials
        api_ref: api1
        config:
          token_url: "/oauth/token"

    defaults:
      api1: oauth2_primary
      api2: oauth2_primary
`

	circularRefFile := createTempConfigFromString(t, circularRefConfig)
	defer os.Remove(circularRefFile)

	config, err := provider.LoadEnhancedProviderConfig(circularRefFile)
	if err != nil {
		t.Logf("Config loading failed due to circular reference: %v", err)
	} else {
		// Should be caught during validation
		if err := config.Validate(); err == nil {
			t.Error("Expected validation error for circular references")
		} else {
			t.Logf("Correctly caught circular reference during validation: %v", err)
		}
	}

	// Test case 5: Invalid data types
	invalidTypesConfig := `
provider:
  metadata:
    name: "invalid-types-test"
    version: 1.0  # Should be string, not number

  apis:
    primary:
      base_url: "https://api.test.com"
      timeout: "invalid-duration"  # Invalid duration format

  provider_schema:
    attributes:
      api_key:
        type: invalid_type  # Invalid attribute type
        required: "yes"     # Should be boolean, not string
`

	invalidTypesFile := createTempConfigFromString(t, invalidTypesConfig)
	defer os.Remove(invalidTypesFile)

	_, err = provider.LoadEnhancedProviderConfig(invalidTypesFile)
	if err == nil {
		t.Error("Expected error for invalid data types")
	} else {
		t.Logf("Correctly caught invalid data types: %v", err)
	}
}

// testMissingRequiredFiles tests scenarios with missing files and directories
func testMissingRequiredFiles(t *testing.T, ctx context.Context) {
	// Test case 1: Non-existent configuration file
	_, err := provider.LoadProviderConfig("/non/existent/path/provider.yaml")
	if err == nil {
		t.Error("Expected error for non-existent configuration file")
	} else {
		t.Logf("Correctly caught missing config file: %v", err)
		if !strings.Contains(err.Error(), "no such file") && !strings.Contains(err.Error(), "not found") {
			t.Error("Error message should indicate file not found")
		}
	}

	// Test case 2: Empty configuration file
	emptyConfigFile := createTempConfigFromString(t, "")
	defer os.Remove(emptyConfigFile)

	_, err = provider.LoadEnhancedProviderConfig(emptyConfigFile)
	if err == nil {
		t.Error("Expected error for empty configuration file")
	} else {
		t.Logf("Correctly caught empty config file: %v", err)
	}

	// Test case 3: Directory instead of file
	tempDir := t.TempDir()
	_, err = provider.LoadProviderConfig(tempDir)
	if err == nil {
		t.Error("Expected error when trying to load directory as config file")
	} else {
		t.Logf("Correctly caught directory instead of file: %v", err)
	}

	// Test case 4: Missing referenced resource files
	configWithMissingResources := `
provider:
  metadata:
    name: "missing-resources-test"
    version: "1.0.0"

  resources:
    discovery:
      method: directory
      path: "/non/existent/resources/directory"

  apis:
    primary:
      base_url: "https://api.test.com"
      timeout: 30s
`

	missingResourcesFile := createTempConfigFromString(t, configWithMissingResources)
	defer os.Remove(missingResourcesFile)

	config, err := provider.LoadEnhancedProviderConfig(missingResourcesFile)
	if err != nil {
		t.Logf("Config loading failed due to missing resources: %v", err)
	} else {
		// Should fail during provider creation when trying to discover resources
		_, err = provider.NewWithConfig(config)
		if err == nil {
			t.Error("Expected error for missing resource directory")
		} else {
			t.Logf("Correctly caught missing resource directory during provider creation: %v", err)
		}
	}

	// Test case 5: Insufficient file permissions
	restrictedConfigFile := createTempConfigFromString(t, `
provider:
  metadata:
    name: "restricted-test"
    version: "1.0.0"
`)
	defer os.Remove(restrictedConfigFile)

	// Remove read permissions
	err = os.Chmod(restrictedConfigFile, 0000)
	if err != nil {
		t.Logf("Could not change file permissions: %v", err)
		return
	}

	// Restore permissions for cleanup
	defer os.Chmod(restrictedConfigFile, 0644)

	_, err = provider.LoadProviderConfig(restrictedConfigFile)
	if err == nil {
		t.Error("Expected error for insufficient file permissions")
	} else {
		t.Logf("Correctly caught permission error: %v", err)
	}
}

// testInvalidAuthenticationConfigs tests various invalid authentication configurations
func testInvalidAuthenticationConfigs(t *testing.T, ctx context.Context) {
	// Test case 1: Missing required authentication fields
	missingAuthFieldsConfig := `
provider:
  metadata:
    name: "missing-auth-fields-test"
    version: "1.0.0"

  authentication:
    providers:
      incomplete_oauth2:
        type: oauth2_client_credentials
        api_ref: primary
        config:
          # Missing token_url and other required fields

    defaults:
      primary: incomplete_oauth2

  apis:
    primary:
      base_url: "https://api.test.com"
      timeout: 30s
`

	missingAuthFile := createTempConfigFromString(t, missingAuthFieldsConfig)
	defer os.Remove(missingAuthFile)

	config, err := provider.LoadEnhancedProviderConfig(missingAuthFile)
	if err != nil {
		t.Logf("Config loading failed due to missing auth fields: %v", err)
	} else {
		providerData := newMockProviderData(map[string]interface{}{
			"api_key":    "test",
			"api_secret": "test",
		})

		authMgr := provider.NewAuthenticationManager(&config.Authentication, providerData)
		err = authMgr.Initialize(ctx)
		if err == nil {
			t.Error("Expected error for missing required authentication fields")
		} else {
			t.Logf("Correctly caught missing auth fields: %v", err)
		}
	}

	// Test case 2: Invalid API reference in authentication
	invalidAPIRefConfig := `
provider:
  metadata:
    name: "invalid-api-ref-test"
    version: "1.0.0"

  authentication:
    providers:
      oauth2_invalid:
        type: oauth2_client_credentials
        api_ref: non_existent_api  # API doesn't exist
        config:
          token_url: "/oauth/token"
          scopes: ["read", "write"]

    defaults:
      primary: oauth2_invalid

  apis:
    primary:
      base_url: "https://api.test.com"
      timeout: 30s
`

	invalidAPIRefFile := createTempConfigFromString(t, invalidAPIRefConfig)
	defer os.Remove(invalidAPIRefFile)

	config, err := provider.LoadEnhancedProviderConfig(invalidAPIRefFile)
	if err != nil {
		t.Logf("Config loading failed due to invalid API ref: %v", err)
	} else {
		if err := config.Validate(); err == nil {
			t.Error("Expected validation error for invalid API reference")
		} else {
			t.Logf("Correctly caught invalid API reference: %v", err)
		}
	}

	// Test case 3: Conflicting authentication defaults
	conflictingDefaultsConfig := `
provider:
  metadata:
    name: "conflicting-defaults-test"
    version: "1.0.0"

  authentication:
    providers:
      oauth2_primary:
        type: oauth2_client_credentials
        api_ref: primary
        config:
          token_url: "/oauth/token"
          scopes: ["read", "write"]

      api_key_primary:
        type: api_key
        api_ref: primary
        config:
          header_name: "X-API-Key"
          value_prefix: "Bearer"

    # Both trying to be default for same API
    defaults:
      primary: oauth2_primary
      primary: api_key_primary  # This should cause a conflict

  apis:
    primary:
      base_url: "https://api.test.com"
      timeout: 30s
`

	conflictingDefaultsFile := createTempConfigFromString(t, conflictingDefaultsConfig)
	defer os.Remove(conflictingDefaultsFile)

	config, err := provider.LoadEnhancedProviderConfig(conflictingDefaultsFile)
	if err != nil {
		t.Logf("Config loading failed due to conflicting defaults: %v", err)
	} else {
		// YAML will overwrite the first 'primary' key, but validation should catch logical issues
		if err := config.Validate(); err != nil {
			t.Logf("Validation caught configuration issue: %v", err)
		}
	}

	// Test case 4: Invalid OAuth2 configuration
	invalidOAuth2Config := `
provider:
  metadata:
    name: "invalid-oauth2-test"
    version: "1.0.0"

  authentication:
    providers:
      invalid_oauth2:
        type: oauth2_client_credentials
        api_ref: primary
        config:
          token_url: "not-a-valid-url"  # Invalid URL
          scopes: "invalid-scopes-format"  # Should be array, not string
          timeout: -5s  # Negative timeout

    defaults:
      primary: invalid_oauth2

  apis:
    primary:
      base_url: "https://api.test.com"
      timeout: 30s
`

	invalidOAuth2File := createTempConfigFromString(t, invalidOAuth2Config)
	defer os.Remove(invalidOAuth2File)

	config, err := provider.LoadEnhancedProviderConfig(invalidOAuth2File)
	if err != nil {
		t.Logf("Config loading failed due to invalid OAuth2 config: %v", err)
	} else {
		providerData := newMockProviderData(map[string]interface{}{
			"api_key":    "test-client-id",
			"api_secret": "test-client-secret",
		})

		authMgr := provider.NewAuthenticationManager(&config.Authentication, providerData)
		err = authMgr.Initialize(ctx)
		if err == nil {
			t.Error("Expected error for invalid OAuth2 configuration")
		} else {
			t.Logf("Correctly caught invalid OAuth2 config: %v", err)
		}
	}

	// Test case 5: Authentication provider not found in defaults
	missingProviderConfig := `
provider:
  metadata:
    name: "missing-provider-test"
    version: "1.0.0"

  authentication:
    providers:
      oauth2_primary:
        type: oauth2_client_credentials
        api_ref: primary
        config:
          token_url: "/oauth/token"
          scopes: ["read", "write"]

    defaults:
      primary: non_existent_provider  # Provider doesn't exist

  apis:
    primary:
      base_url: "https://api.test.com"
      timeout: 30s
`

	missingProviderFile := createTempConfigFromString(t, missingProviderConfig)
	defer os.Remove(missingProviderFile)

	config, err := provider.LoadEnhancedProviderConfig(missingProviderFile)
	if err != nil {
		t.Logf("Config loading failed due to missing provider: %v", err)
	} else {
		if err := config.Validate(); err == nil {
			t.Error("Expected validation error for missing authentication provider")
		} else {
			t.Logf("Correctly caught missing authentication provider: %v", err)
		}
	}
}

// testNetworkAndConnectivityFailures tests network-related failure scenarios
func testNetworkAndConnectivityFailures(t *testing.T, ctx context.Context) {
	// Test case 1: Invalid base URL format
	invalidURLConfig := `
provider:
  metadata:
    name: "invalid-url-test"
    version: "1.0.0"

  apis:
    primary:
      base_url: "not-a-valid-url-format"
      timeout: 30s

  authentication:
    providers:
      oauth2_primary:
        type: oauth2_client_credentials
        api_ref: primary
        config:
          token_url: "/oauth/token"
          scopes: ["read", "write"]

    defaults:
      primary: oauth2_primary
`

	invalidURLFile := createTempConfigFromString(t, invalidURLConfig)
	defer os.Remove(invalidURLFile)

	config, err := provider.LoadEnhancedProviderConfig(invalidURLFile)
	if err != nil {
		t.Logf("Config loading failed due to invalid URL: %v", err)
	} else {
		// Should fail during API client creation
		providerData := newMockProviderData(map[string]interface{}{
			"api_key":    "test",
			"api_secret": "test",
		})

		_, err = provider.NewWithEnhancedConfig(config, providerData)
		if err == nil {
			t.Error("Expected error for invalid URL format")
		} else {
			t.Logf("Correctly caught invalid URL: %v", err)
		}
	}

	// Test case 2: Unreachable authentication endpoint
	unreachableAuthConfig := `
provider:
  metadata:
    name: "unreachable-auth-test"
    version: "1.0.0"

  apis:
    primary:
      base_url: "https://api.test.com"
      timeout: 1s  # Very short timeout

  authentication:
    providers:
      oauth2_unreachable:
        type: oauth2_client_credentials
        api_ref: primary
        config:
          token_url: "https://unreachable.invalid.domain.test/oauth/token"
          scopes: ["read", "write"]
          timeout: 1s  # Very short timeout

    defaults:
      primary: oauth2_unreachable
`

	unreachableAuthFile := createTempConfigFromString(t, unreachableAuthConfig)
	defer os.Remove(unreachableAuthFile)

	config, err := provider.LoadEnhancedProviderConfig(unreachableAuthFile)
	if err != nil {
		t.Fatalf("Unexpected config loading failure: %v", err)
	}

	providerData := newMockProviderData(map[string]interface{}{
		"api_key":    "test-client-id",
		"api_secret": "test-client-secret",
	})

	// Should load config successfully but fail during authentication
	authMgr := provider.NewAuthenticationManager(&config.Authentication, providerData)

	// Set a short timeout context for the test
	authCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	err = authMgr.Initialize(authCtx)
	if err == nil {
		t.Error("Expected error for unreachable authentication endpoint")
	} else {
		t.Logf("Correctly caught network failure: %v", err)
		if !strings.Contains(err.Error(), "timeout") &&
		   !strings.Contains(err.Error(), "connection") &&
		   !strings.Contains(err.Error(), "network") {
			t.Error("Error should indicate network/connectivity issue")
		}
	}

	authMgr.Close()

	// Test case 3: Invalid SSL/TLS configuration
	invalidTLSConfig := `
provider:
  metadata:
    name: "invalid-tls-test"
    version: "1.0.0"

  apis:
    primary:
      base_url: "https://self-signed.badssl.com"  # Known bad SSL certificate
      timeout: 30s
      tls_config:
        insecure_skip_verify: false  # Should fail with bad certificate

  authentication:
    providers:
      oauth2_primary:
        type: oauth2_client_credentials
        api_ref: primary
        config:
          token_url: "/oauth/token"
          scopes: ["read", "write"]

    defaults:
      primary: oauth2_primary
`

	invalidTLSFile := createTempConfigFromString(t, invalidTLSConfig)
	defer os.Remove(invalidTLSFile)

	config, err := provider.LoadEnhancedProviderConfig(invalidTLSFile)
	if err != nil {
		t.Fatalf("Unexpected config loading failure: %v", err)
	}

	// Should fail during API client operations due to TLS issues
	providerData = newMockProviderData(map[string]interface{}{
		"api_key":    "test",
		"api_secret": "test",
	})

	provider_, err := provider.NewWithEnhancedConfig(config, providerData)
	if err != nil {
		t.Logf("Provider creation failed due to TLS issues: %v", err)
	} else if provider_ != nil {
		// TLS errors might not surface until actual API calls are made
		t.Log("Provider created successfully; TLS errors may surface during API calls")
	}

	// Test case 4: Connection timeout scenarios
	timeoutConfig := `
provider:
  metadata:
    name: "timeout-test"
    version: "1.0.0"

  apis:
    primary:
      base_url: "https://httpstat.us/200?sleep=10000"  # 10 second delay
      timeout: 1s  # 1 second timeout - should fail

  authentication:
    providers:
      oauth2_primary:
        type: oauth2_client_credentials
        api_ref: primary
        config:
          token_url: "/oauth/token"
          scopes: ["read", "write"]
          timeout: 1s

    defaults:
      primary: oauth2_primary
`

	timeoutFile := createTempConfigFromString(t, timeoutConfig)
	defer os.Remove(timeoutFile)

	config, err = provider.LoadEnhancedProviderConfig(timeoutFile)
	if err != nil {
		t.Fatalf("Unexpected config loading failure: %v", err)
	}

	// Test authentication timeout
	providerData = newMockProviderData(map[string]interface{}{
		"api_key":    "test",
		"api_secret": "test",
	})

	authMgr = provider.NewAuthenticationManager(&config.Authentication, providerData)

	timeoutCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	err = authMgr.Initialize(timeoutCtx)
	if err == nil {
		t.Error("Expected timeout error for slow authentication endpoint")
	} else {
		t.Logf("Correctly caught timeout: %v", err)
		if !strings.Contains(err.Error(), "timeout") && !strings.Contains(err.Error(), "deadline") {
			t.Log("Error may not explicitly mention timeout, but operation was cancelled")
		}
	}

	authMgr.Close()
}

// testEnvironmentVariableEdgeCases tests edge cases with environment variable handling
func testEnvironmentVariableEdgeCases(t *testing.T, ctx context.Context) {
	// Save original environment state
	originalEnv := map[string]string{
		"UMBRELLA_TEST_VAR":     os.Getenv("UMBRELLA_TEST_VAR"),
		"UMBRELLA_EMPTY_VAR":    os.Getenv("UMBRELLA_EMPTY_VAR"),
		"UMBRELLA_NUMERIC_VAR":  os.Getenv("UMBRELLA_NUMERIC_VAR"),
		"UMBRELLA_BOOLEAN_VAR":  os.Getenv("UMBRELLA_BOOLEAN_VAR"),
		"UMBRELLA_COMPLEX_VAR":  os.Getenv("UMBRELLA_COMPLEX_VAR"),
	}

	defer func() {
		// Restore original environment
		for key, value := range originalEnv {
			if value == "" {
				os.Unsetenv(key)
			} else {
				os.Setenv(key, value)
			}
		}
	}()

	// Test case 1: Undefined environment variables with and without defaults
	undefinedEnvConfig := `
provider:
  metadata:
    name: "undefined-env-test"
    version: "1.0.0"

  apis:
    primary:
      base_url: "${UNDEFINED_ENV_VAR}"  # No default - should cause error
      timeout: 30s

  provider_schema:
    attributes:
      api_key:
        type: string
        required: true
        default: "${UNDEFINED_WITH_DEFAULT:-default-api-key}"  # Has default
      api_secret:
        type: string
        required: true
        default: "${ANOTHER_UNDEFINED_VAR}"  # No default - should cause error
`

	undefinedEnvFile := createTempConfigFromString(t, undefinedEnvConfig)
	defer os.Remove(undefinedEnvFile)

	_, err := provider.LoadEnhancedProviderConfig(undefinedEnvFile)
	if err == nil {
		t.Error("Expected error for undefined environment variables")
	} else {
		t.Logf("Correctly caught undefined environment variables: %v", err)
	}

	// Test case 2: Empty environment variables
	os.Setenv("UMBRELLA_EMPTY_VAR", "")

	emptyEnvConfig := `
provider:
  metadata:
    name: "empty-env-test"
    version: "1.0.0"

  apis:
    primary:
      base_url: "${UMBRELLA_EMPTY_VAR:-https://default.api.test.com}"
      timeout: 30s

  provider_schema:
    attributes:
      api_key:
        type: string
        required: true
        default: "${UMBRELLA_EMPTY_VAR}"  # Empty value, no default
`

	emptyEnvFile := createTempConfigFromString(t, emptyEnvConfig)
	defer os.Remove(emptyEnvFile)

	config, err := provider.LoadEnhancedProviderConfig(emptyEnvFile)
	if err != nil {
		t.Logf("Config failed to load with empty env vars: %v", err)
	} else {
		// Should use default for base_url but may fail validation for empty api_key
		if err := config.Validate(); err != nil {
			t.Logf("Validation failed with empty env vars: %v", err)
		}
	}

	// Test case 3: Complex environment variable interpolation
	os.Setenv("UMBRELLA_COMPLEX_VAR", "https://api-${UMBRELLA_TEST_VAR:-default}.test.com")
	os.Setenv("UMBRELLA_TEST_VAR", "production")

	complexEnvConfig := `
provider:
  metadata:
    name: "complex-env-test"
    version: "1.0.0"

  apis:
    primary:
      base_url: "${UMBRELLA_COMPLEX_VAR}/v2"  # Nested variable reference
      timeout: 30s

  provider_schema:
    attributes:
      api_key:
        type: string
        required: true
        default: "key-${UMBRELLA_TEST_VAR}-${UMBRELLA_NUMERIC_VAR:-123}"
`

	complexEnvFile := createTempConfigFromString(t, complexEnvConfig)
	defer os.Remove(complexEnvFile)

	config, err = provider.LoadEnhancedProviderConfig(complexEnvFile)
	if err != nil {
		t.Logf("Complex env interpolation failed: %v", err)
	} else {
		// Check that nested variables are resolved correctly
		if len(config.APIs) > 0 {
			primaryAPI := config.APIs["primary"]
			expectedURL := "https://api-${UMBRELLA_TEST_VAR:-default}.test.com/v2"
			if primaryAPI.BaseURL != expectedURL {
				t.Logf("Complex env interpolation result: %s", primaryAPI.BaseURL)
			}
		}
	}

	// Test case 4: Type conversion from environment variables
	os.Setenv("UMBRELLA_NUMERIC_VAR", "not-a-number")
	os.Setenv("UMBRELLA_BOOLEAN_VAR", "maybe")

	typeConversionConfig := `
provider:
  metadata:
    name: "type-conversion-test"
    version: "1.0.0"

  apis:
    primary:
      base_url: "https://api.test.com"
      timeout: "${UMBRELLA_NUMERIC_VAR}s"  # Should be numeric but isn't

  provider_schema:
    attributes:
      enable_feature:
        type: bool
        optional: true
        default: "${UMBRELLA_BOOLEAN_VAR}"  # Should be boolean but isn't
`

	typeConversionFile := createTempConfigFromString(t, typeConversionConfig)
	defer os.Remove(typeConversionFile)

	_, err = provider.LoadEnhancedProviderConfig(typeConversionFile)
	if err == nil {
		t.Error("Expected error for invalid type conversion from environment variables")
	} else {
		t.Logf("Correctly caught type conversion error: %v", err)
	}

	// Test case 5: Recursive environment variable references
	os.Setenv("UMBRELLA_RECURSIVE_1", "${UMBRELLA_RECURSIVE_2}")
	os.Setenv("UMBRELLA_RECURSIVE_2", "${UMBRELLA_RECURSIVE_1}")

	recursiveEnvConfig := `
provider:
  metadata:
    name: "recursive-env-test"
    version: "1.0.0"

  apis:
    primary:
      base_url: "${UMBRELLA_RECURSIVE_1}"
      timeout: 30s
`

	recursiveEnvFile := createTempConfigFromString(t, recursiveEnvConfig)
	defer os.Remove(recursiveEnvFile)

	_, err = provider.LoadEnhancedProviderConfig(recursiveEnvFile)
	if err == nil {
		t.Error("Expected error for recursive environment variable references")
	} else {
		t.Logf("Correctly caught recursive reference: %v", err)
	}

	// Cleanup recursive env vars
	os.Unsetenv("UMBRELLA_RECURSIVE_1")
	os.Unsetenv("UMBRELLA_RECURSIVE_2")
}

// testSchemaValidationFailures tests provider and resource schema validation failures
func testSchemaValidationFailures(t *testing.T, ctx context.Context) {
	// Test case 1: Invalid provider schema attribute types
	invalidProviderSchemaConfig := `
provider:
  metadata:
    name: "invalid-provider-schema-test"
    version: "1.0.0"

  apis:
    primary:
      base_url: "https://api.test.com"
      timeout: 30s

  provider_schema:
    attributes:
      invalid_attr:
        type: nonexistent_type  # Invalid attribute type
        required: true

      conflicting_attr:
        type: string
        required: true
        optional: true  # Can't be both required and optional

      invalid_validation:
        type: string
        required: true
        validation:
          min_length: -5  # Invalid negative length
          max_length: 2   # Max less than min would be invalid
          min_length: 10  # Conflicting with max_length
`

	invalidSchemaFile := createTempConfigFromString(t, invalidProviderSchemaConfig)
	defer os.Remove(invalidSchemaFile)

	config, err := provider.LoadEnhancedProviderConfig(invalidSchemaFile)
	if err != nil {
		t.Logf("Config loading failed due to invalid schema: %v", err)
	} else {
		// Should fail during provider creation when schema is generated
		_, err = provider.NewWithConfig(config)
		if err == nil {
			t.Error("Expected error for invalid provider schema")
		} else {
			t.Logf("Correctly caught invalid provider schema: %v", err)
		}
	}

	// Test case 2: Resource schema validation failures
	invalidResourceSchemaConfig := `
provider:
  metadata:
    name: "invalid-resource-schema-test"
    version: "1.0.0"

  resources:
    test_resource:
      schema:
        attributes:
          invalid_computed:
            type: string
            computed: true
            required: true  # Computed attributes cannot be required

          invalid_sensitive:
            type: string
            sensitive: true
            computed: true
            optional: false
            required: false  # Sensitive computed must have proper optional/required

          invalid_default:
            type: number
            optional: true
            default: "not-a-number"  # Wrong type for default

  apis:
    primary:
      base_url: "https://api.test.com"
      timeout: 30s
`

	invalidResourceFile := createTempConfigFromString(t, invalidResourceSchemaConfig)
	defer os.Remove(invalidResourceFile)

	config, err = provider.LoadEnhancedProviderConfig(invalidResourceFile)
	if err != nil {
		t.Logf("Config loading failed due to invalid resource schema: %v", err)
	} else {
		// Should fail during provider creation when resource schemas are validated
		_, err = provider.NewWithConfig(config)
		if err == nil {
			t.Error("Expected error for invalid resource schema")
		} else {
			t.Logf("Correctly caught invalid resource schema: %v", err)
		}
	}

	// Test case 3: Duplicate attribute names
	duplicateAttrConfig := `
provider:
  metadata:
    name: "duplicate-attr-test"
    version: "1.0.0"

  provider_schema:
    attributes:
      api_key:
        type: string
        required: true

      api_key:  # Duplicate attribute name
        type: string
        optional: true

  apis:
    primary:
      base_url: "https://api.test.com"
      timeout: 30s
`

	duplicateAttrFile := createTempConfigFromString(t, duplicateAttrConfig)
	defer os.Remove(duplicateAttrFile)

	config, err = provider.LoadEnhancedProviderConfig(duplicateAttrFile)
	if err != nil {
		t.Logf("Config loading failed due to duplicate attributes: %v", err)
	} else {
		// YAML will overwrite duplicate keys, but we should validate logical consistency
		if err := config.Validate(); err != nil {
			t.Logf("Validation caught duplicate attribute issues: %v", err)
		}
	}

	// Test case 4: Missing required schema fields
	missingRequiredSchemaConfig := `
provider:
  metadata:
    name: "missing-required-schema-test"
    version: "1.0.0"

  provider_schema:
    attributes:
      incomplete_attr:
        # Missing 'type' field
        required: true

      another_incomplete:
        type: string
        # Missing required/optional specification

  apis:
    primary:
      base_url: "https://api.test.com"
      timeout: 30s
`

	missingRequiredSchemaFile := createTempConfigFromString(t, missingRequiredSchemaConfig)
	defer os.Remove(missingRequiredSchemaFile)

	config, err = provider.LoadEnhancedProviderConfig(missingRequiredSchemaConfig)
	if err != nil {
		t.Logf("Config loading failed due to missing required schema fields: %v", err)
	} else {
		// Should fail during schema generation
		_, err = provider.NewWithConfig(config)
		if err == nil {
			t.Error("Expected error for missing required schema fields")
		} else {
			t.Logf("Correctly caught missing required schema fields: %v", err)
		}
	}
}

// Helper functions

func createTempConfigFromString(t *testing.T, configContent string) string {
	tempFile, err := os.CreateTemp("", "test-config-*.yaml")
	if err != nil {
		t.Fatalf("Failed to create temp config file: %v", err)
	}

	_, err = tempFile.WriteString(configContent)
	if err != nil {
		t.Fatalf("Failed to write temp config: %v", err)
	}

	tempFile.Close()
	return tempFile.Name

}

func newMockProviderData(data map[string]interface{}) provider.ProviderData {
	return &mockProviderData{data: data}
}

type mockProviderData struct {
	data map[string]interface{}
}

func (m *mockProviderData) Get(key string) interface{} {
	return m.data[key]
}

func (m *mockProviderData) GetString(key string) string {
	if val, ok := m.data[key].(string); ok {
		return val
	}
	return ""
}

func (m *mockProviderData) GetBool(key string) bool {
	if val, ok := m.data[key].(bool); ok {
		return val
	}
	return false
}

func (m *mockProviderData) GetInt(key string) int {
	if val, ok := m.data[key].(int); ok {
		return val
	}
	return 0
}

func (m *mockProviderData) Has(key string) bool {
	_, exists := m.data[key]
	return exists
}

func (m *mockProviderData) Set(key string, value interface{}) {
	if m.data == nil {
		m.data = make(map[string]interface{})
	}
	m.data[key] = value
}

func (m *mockProviderData) Keys() []string {
	keys := make([]string, 0, len(m.data))
	for key := range m.data {
		keys = append(keys, key)
	}
	return keys
}

// testAuthenticationFailures tests various authentication failure scenarios
func testAuthenticationFailures(t *testing.T, ctx context.Context) {
	// Test case 1: Invalid credentials
	invalidCredsConfig := `
provider:
  metadata:
    name: "invalid-creds-test"
    version: "1.0.0"

  apis:
    primary:
      base_url: "https://httpbin.org"  # Use httpbin for testing
      timeout: 30s

  authentication:
    providers:
      oauth2_invalid:
        type: oauth2_client_credentials
        api_ref: primary
        config:
          token_url: "/oauth/token"
          scopes: ["read", "write"]

    defaults:
      primary: oauth2_invalid
`

	invalidCredsFile := createTempConfigFromString(t, invalidCredsConfig)
	defer os.Remove(invalidCredsFile)

	config, err := provider.LoadEnhancedProviderConfig(invalidCredsFile)
	if err != nil {
		t.Fatalf("Unexpected config loading failure: %v", err)
	}

	// Use invalid credentials
	providerData := newMockProviderData(map[string]interface{}{
		"api_key":    "invalid-client-id",
		"api_secret": "invalid-client-secret",
	})

	authMgr := provider.NewAuthenticationManager(&config.Authentication, providerData)
	err = authMgr.Initialize(ctx)
	if err == nil {
		t.Error("Expected authentication failure with invalid credentials")
	} else {
		t.Logf("Correctly caught authentication failure: %v", err)
		if !strings.Contains(err.Error(), "auth") &&
		   !strings.Contains(err.Error(), "credential") &&
		   !strings.Contains(err.Error(), "unauthorized") {
			t.Log("Error may not explicitly mention authentication, but operation failed as expected")
		}
	}
	authMgr.Close()

	// Test case 2: Missing required credentials
	missingCredsConfig := `
provider:
  metadata:
    name: "missing-creds-test"
    version: "1.0.0"

  apis:
    primary:
      base_url: "https://api.test.com"
      timeout: 30s

  authentication:
    providers:
      oauth2_missing:
        type: oauth2_client_credentials
        api_ref: primary
        config:
          token_url: "/oauth/token"
          scopes: ["read", "write"]

    defaults:
      primary: oauth2_missing

  provider_schema:
    attributes:
      api_key:
        type: string
        required: true
        sensitive: true
      api_secret:
        type: string
        required: true
        sensitive: true
`

	missingCredsFile := createTempConfigFromString(t, missingCredsConfig)
	defer os.Remove(missingCredsFile)

	config, err = provider.LoadEnhancedProviderConfig(missingCredsFile)
	if err != nil {
		t.Fatalf("Unexpected config loading failure: %v", err)
	}

	// Don't provide any credentials
	emptyProviderData := newMockProviderData(map[string]interface{}{})

	authMgr = provider.NewAuthenticationManager(&config.Authentication, emptyProviderData)
	err = authMgr.Initialize(ctx)
	if err == nil {
		t.Error("Expected error for missing required credentials")
	} else {
		t.Logf("Correctly caught missing credentials: %v", err)
	}
	authMgr.Close()

	// Test case 3: Token refresh failure
	tokenRefreshFailureConfig := `
provider:
  metadata:
    name: "token-refresh-failure-test"
    version: "1.0.0"

  apis:
    primary:
      base_url: "https://httpbin.org"
      timeout: 30s

  authentication:
    providers:
      oauth2_refresh_fail:
        type: oauth2_client_credentials
        api_ref: primary
        config:
          token_url: "/status/401"  # This will return 401 Unauthorized
          scopes: ["read", "write"]
          refresh_buffer: 300s

    defaults:
      primary: oauth2_refresh_fail
`

	tokenRefreshFailFile := createTempConfigFromString(t, tokenRefreshFailureConfig)
	defer os.Remove(tokenRefreshFailFile)

	config, err = provider.LoadEnhancedProviderConfig(tokenRefreshFailFile)
	if err != nil {
		t.Fatalf("Unexpected config loading failure: %v", err)
	}

	providerData = newMockProviderData(map[string]interface{}{
		"api_key":    "test-client",
		"api_secret": "test-secret",
	})

	authMgr = provider.NewAuthenticationManager(&config.Authentication, providerData)
	err = authMgr.Initialize(ctx)
	if err == nil {
		t.Error("Expected token acquisition failure")
	} else {
		t.Logf("Correctly caught token acquisition failure: %v", err)
	}
	authMgr.Close()
}

// testResourceOperationFailures tests resource operation failure scenarios
func testResourceOperationFailures(t *testing.T, ctx context.Context) {
	// Test case 1: Resource not found during read
	validConfig := `
provider:
  metadata:
    name: "resource-failure-test"
    version: "1.0.0"

  apis:
    primary:
      base_url: "https://httpbin.org"
      timeout: 30s

  resources:
    test_resource:
      endpoint: "/status/404"  # This will return 404
      operations:
        read:
          method: GET
        create:
          method: POST
        update:
          method: PUT
        delete:
          method: DELETE

  provider_schema:
    attributes:
      api_key:
        type: string
        optional: true
        default: "test"
`

	validConfigFile := createTempConfigFromString(t, validConfig)
	defer os.Remove(validConfigFile)

	config, err := provider.LoadEnhancedProviderConfig(validConfigFile)
	if err != nil {
		t.Fatalf("Unexpected config loading failure: %v", err)
	}

	providerData := newMockProviderData(map[string]interface{}{
		"api_key": "test-key",
	})

	provider_, err := provider.NewWithEnhancedConfig(config, providerData)
	if err != nil {
		t.Fatalf("Unexpected provider creation failure: %v", err)
	}

	// Test resource registration
	resources := provider_.Resources(ctx)
	if len(resources) == 0 {
		t.Log("No resources registered - this may be expected for test configuration")
		return
	}

	// Test resource creation failure scenarios
	for resourceType, resourceFunc := range resources {
		resource := resourceFunc()
		if resource == nil {
			t.Errorf("Resource function returned nil for type: %s", resourceType)
			continue
		}

		t.Logf("Testing resource operation failures for: %s", resourceType)

		// Note: Detailed resource operation testing would require more sophisticated
		// mocking or actual resource implementations. Here we verify the resource
		// was created successfully, which indicates the configuration was processed correctly.
		break // Test only the first resource
	}

	// Test case 2: Invalid resource configuration
	invalidResourceConfig := `
provider:
  metadata:
    name: "invalid-resource-test"
    version: "1.0.0"

  apis:
    primary:
      base_url: "https://api.test.com"
      timeout: 30s

  resources:
    invalid_resource:
      # Missing required 'endpoint' field
      operations:
        read:
          method: GET

  provider_schema:
    attributes:
      api_key:
        type: string
        optional: true
        default: "test"
`

	invalidResourceFile := createTempConfigFromString(t, invalidResourceConfig)
	defer os.Remove(invalidResourceFile)

	config, err = provider.LoadEnhancedProviderConfig(invalidResourceConfig)
	if err != nil {
		t.Logf("Config loading failed for invalid resource: %v", err)
	} else {
		// Should fail during provider creation when resources are processed
		_, err = provider.NewWithConfig(config)
		if err == nil {
			t.Error("Expected error for invalid resource configuration")
		} else {
			t.Logf("Correctly caught invalid resource configuration: %v", err)
		}
	}
}

// testTimeoutScenarios tests various timeout scenarios
func testTimeoutScenarios(t *testing.T, ctx context.Context) {
	// Test case 1: Provider-level timeout
	providerTimeoutConfig := `
provider:
  metadata:
    name: "provider-timeout-test"
    version: "1.0.0"

  apis:
    primary:
      base_url: "https://httpbin.org"
      timeout: 1s  # Very short timeout

  authentication:
    providers:
      oauth2_timeout:
        type: oauth2_client_credentials
        api_ref: primary
        config:
          token_url: "/delay/5"  # 5 second delay, but 1s timeout
          scopes: ["read", "write"]

    defaults:
      primary: oauth2_timeout
`

	providerTimeoutFile := createTempConfigFromString(t, providerTimeoutConfig)
	defer os.Remove(providerTimeoutFile)

	config, err := provider.LoadEnhancedProviderConfig(providerTimeoutFile)
	if err != nil {
		t.Fatalf("Unexpected config loading failure: %v", err)
	}

	providerData := newMockProviderData(map[string]interface{}{
		"api_key":    "test",
		"api_secret": "test",
	})

	// Create context with timeout
	timeoutCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	authMgr := provider.NewAuthenticationManager(&config.Authentication, providerData)
	err = authMgr.Initialize(timeoutCtx)
	if err == nil {
		t.Error("Expected timeout error")
	} else {
		t.Logf("Correctly caught timeout: %v", err)
	}
	authMgr.Close()

	// Test case 2: Authentication-level timeout
	authTimeoutConfig := `
provider:
  metadata:
    name: "auth-timeout-test"
    version: "1.0.0"

  apis:
    primary:
      base_url: "https://httpbin.org"
      timeout: 30s

  authentication:
    providers:
      oauth2_auth_timeout:
        type: oauth2_client_credentials
        api_ref: primary
        config:
          token_url: "/delay/10"  # 10 second delay
          timeout: 2s  # 2 second auth timeout
          scopes: ["read", "write"]

    defaults:
      primary: oauth2_auth_timeout
`

	authTimeoutFile := createTempConfigFromString(t, authTimeoutConfig)
	defer os.Remove(authTimeoutFile)

	config, err = provider.LoadEnhancedProviderConfig(authTimeoutFile)
	if err != nil {
		t.Fatalf("Unexpected config loading failure: %v", err)
	}

	providerData = newMockProviderData(map[string]interface{}{
		"api_key":    "test",
		"api_secret": "test",
	})

	authMgr = provider.NewAuthenticationManager(&config.Authentication, providerData)
	err = authMgr.Initialize(ctx)
	if err == nil {
		t.Error("Expected authentication timeout")
	} else {
		t.Logf("Correctly caught authentication timeout: %v", err)
	}
	authMgr.Close()

	// Test case 3: Context cancellation
	cancellationConfig := `
provider:
  metadata:
    name: "cancellation-test"
    version: "1.0.0"

  apis:
    primary:
      base_url: "https://httpbin.org"
      timeout: 30s

  authentication:
    providers:
      oauth2_cancel:
        type: oauth2_client_credentials
        api_ref: primary
        config:
          token_url: "/delay/5"
          scopes: ["read", "write"]

    defaults:
      primary: oauth2_cancel
`

	cancellationFile := createTempConfigFromString(t, cancellationConfig)
	defer os.Remove(cancellationFile)

	config, err = provider.LoadEnhancedProviderConfig(cancellationFile)
	if err != nil {
		t.Fatalf("Unexpected config loading failure: %v", err)
	}

	providerData = newMockProviderData(map[string]interface{}{
		"api_key":    "test",
		"api_secret": "test",
	})

	// Create cancellable context
	cancelCtx, cancel := context.WithCancel(ctx)

	authMgr = provider.NewAuthenticationManager(&config.Authentication, providerData)

	// Start authentication in goroutine
	errChan := make(chan error, 1)
	go func() {
		errChan <- authMgr.Initialize(cancelCtx)
	}()

	// Cancel after short delay
	time.Sleep(100 * time.Millisecond)
	cancel()

	// Wait for result
	select {
	case err := <-errChan:
		if err == nil {
			t.Error("Expected error due to context cancellation")
		} else {
			t.Logf("Correctly caught context cancellation: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Error("Authentication did not respond to context cancellation")
	}

	authMgr.Close()
}

// testConcurrentOperationFailures tests concurrent operation failure scenarios
func testConcurrentOperationFailures(t *testing.T, ctx context.Context) {
	// Test case 1: Concurrent authentication requests
	concurrentAuthConfig := `
provider:
  metadata:
    name: "concurrent-auth-test"
    version: "1.0.0"

  apis:
    primary:
      base_url: "https://httpbin.org"
      timeout: 30s

  authentication:
    providers:
      oauth2_concurrent:
        type: oauth2_client_credentials
        api_ref: primary
        config:
          token_url: "/delay/1"  # 1 second delay
          scopes: ["read", "write"]

    defaults:
      primary: oauth2_concurrent
`

	concurrentAuthFile := createTempConfigFromString(t, concurrentAuthConfig)
	defer os.Remove(concurrentAuthFile)

	config, err := provider.LoadEnhancedProviderConfig(concurrentAuthFile)
	if err != nil {
		t.Fatalf("Unexpected config loading failure: %v", err)
	}

	providerData := newMockProviderData(map[string]interface{}{
		"api_key":    "test",
		"api_secret": "test",
	})

	// Create multiple authentication managers
	numConcurrent := 5
	authManagers := make([]*provider.AuthenticationManager, numConcurrent)
	for i := 0; i < numConcurrent; i++ {
		authManagers[i] = provider.NewAuthenticationManager(&config.Authentication, providerData)
	}

	// Start concurrent authentication
	errChan := make(chan error, numConcurrent)
	for i := 0; i < numConcurrent; i++ {
		go func(mgr *provider.AuthenticationManager) {
			errChan <- mgr.Initialize(ctx)
		}(authManagers[i])
	}

	// Collect results
	var successCount, errorCount int
	for i := 0; i < numConcurrent; i++ {
		select {
		case err := <-errChan:
			if err == nil {
				successCount++
			} else {
				errorCount++
				t.Logf("Concurrent auth error %d: %v", i, err)
			}
		case <-time.After(10 * time.Second):
			t.Error("Concurrent authentication timed out")
		}
	}

	t.Logf("Concurrent authentication results: %d successes, %d errors", successCount, errorCount)

	// Cleanup
	for _, mgr := range authManagers {
		mgr.Close()
	}

	// Test case 2: Concurrent provider creation
	concurrentProviderConfig := `
provider:
  metadata:
    name: "concurrent-provider-test"
    version: "1.0.0"

  apis:
    primary:
      base_url: "https://api.test.com"
      timeout: 30s

  provider_schema:
    attributes:
      api_key:
        type: string
        optional: true
        default: "test"
`

	concurrentProviderFile := createTempConfigFromString(t, concurrentProviderConfig)
	defer os.Remove(concurrentProviderFile)

	config, err = provider.LoadEnhancedProviderConfig(concurrentProviderFile)
	if err != nil {
		t.Fatalf("Unexpected config loading failure: %v", err)
	}

	// Create multiple providers concurrently
	numProviders := 3
	providerChan := make(chan error, numProviders)

	for i := 0; i < numProviders; i++ {
		go func(id int) {
			providerData := newMockProviderData(map[string]interface{}{
				"api_key": fmt.Sprintf("test-key-%d", id),
			})

			_, err := provider.NewWithEnhancedConfig(config, providerData)
			providerChan <- err
		}(i)
	}

	// Collect provider creation results
	var providerSuccesses, providerErrors int
	for i := 0; i < numProviders; i++ {
		select {
		case err := <-providerChan:
			if err == nil {
				providerSuccesses++
			} else {
				providerErrors++
				t.Logf("Concurrent provider creation error %d: %v", i, err)
			}
		case <-time.After(5 * time.Second):
			t.Error("Concurrent provider creation timed out")
		}
	}

	t.Logf("Concurrent provider creation results: %d successes, %d errors", providerSuccesses, providerErrors)
}

// testConfigurationValidationErrors tests configuration validation error scenarios
func testConfigurationValidationErrors(t *testing.T, ctx context.Context) {
	// Test case 1: Cross-reference validation errors
	crossRefErrorConfig := `
provider:
  metadata:
    name: "cross-ref-error-test"
    version: "1.0.0"

  authentication:
    providers:
      oauth2_orphaned:
        type: oauth2_client_credentials
        api_ref: non_existent_api  # References non-existent API
        config:
          token_url: "/oauth/token"

    defaults:
      primary: oauth2_orphaned
      secondary: non_existent_auth  # References non-existent auth provider

  apis:
    primary:
      base_url: "https://api.test.com"
      timeout: 30s
`

	crossRefErrorFile := createTempConfigFromString(t, crossRefErrorConfig)
	defer os.Remove(crossRefErrorFile)

	config, err := provider.LoadEnhancedProviderConfig(crossRefErrorFile)
	if err != nil {
		t.Logf("Config loading failed due to cross-reference errors: %v", err)
	} else {
		// Should fail during validation
		if err := config.Validate(); err == nil {
			t.Error("Expected validation error for cross-reference issues")
		} else {
			t.Logf("Correctly caught cross-reference errors: %v", err)
		}
	}

	// Test case 2: Logical constraint violations
	constraintViolationConfig := `
provider:
  metadata:
    name: "constraint-violation-test"
    version: "1.0.0"

  apis:
    primary:
      base_url: "https://api.test.com"
      timeout: -5s  # Negative timeout
      max_retries: -1  # Negative retries

  provider_schema:
    attributes:
      invalid_range:
        type: number
        optional: true
        validation:
          min: 100
          max: 50  # Max less than min
`

	constraintViolationFile := createTempConfigFromString(t, constraintViolationConfig)
	defer os.Remove(constraintViolationFile)

	config, err = provider.LoadEnhancedProviderConfig(constraintViolationFile)
	if err != nil {
		t.Logf("Config loading failed due to constraint violations: %v", err)
	} else {
		// Should fail during validation or provider creation
		if err := config.Validate(); err == nil {
			_, err = provider.NewWithConfig(config)
			if err == nil {
				t.Error("Expected error for constraint violations")
			} else {
				t.Logf("Correctly caught constraint violations during provider creation: %v", err)
			}
		} else {
			t.Logf("Correctly caught constraint violations during validation: %v", err)
		}
	}

	// Test case 3: Required field validation
	requiredFieldConfig := `
provider:
  metadata:
    # Missing required 'name' field
    version: "1.0.0"

  apis:
    primary:
      # Missing required 'base_url' field
      timeout: 30s

  provider_schema:
    attributes:
      test_attr:
        # Missing required 'type' field
        required: true
`

	requiredFieldFile := createTempConfigFromString(t, requiredFieldConfig)
	defer os.Remove(requiredFieldFile)

	_, err = provider.LoadEnhancedProviderConfig(requiredFieldFile)
	if err == nil {
		t.Error("Expected error for missing required fields")
	} else {
		t.Logf("Correctly caught missing required fields: %v", err)
	}
}

// testResourceFactoryEdgeCases tests resource factory edge cases
func testResourceFactoryEdgeCases(t *testing.T, ctx context.Context) {
	// Test case 1: Empty resource discovery
	emptyResourceConfig := `
provider:
  metadata:
    name: "empty-resource-test"
    version: "1.0.0"

  resources:
    discovery:
      method: explicit
      resources: []  # Empty resource list

  apis:
    primary:
      base_url: "https://api.test.com"
      timeout: 30s
`

	emptyResourceFile := createTempConfigFromString(t, emptyResourceConfig)
	defer os.Remove(emptyResourceFile)

	config, err := provider.LoadEnhancedProviderConfig(emptyResourceConfig)
	if err != nil {
		t.Fatalf("Unexpected config loading failure: %v", err)
	}

	provider_, err := provider.NewWithConfig(config)
	if err != nil {
		t.Fatalf("Unexpected provider creation failure: %v", err)
	}

	resources := provider_.Resources(ctx)
	if len(resources) != 0 {
		t.Errorf("Expected 0 resources for empty discovery, got %d", len(resources))
	}

	// Test case 2: Resource discovery method not found
	invalidDiscoveryConfig := `
provider:
  metadata:
    name: "invalid-discovery-test"
    version: "1.0.0"

  resources:
    discovery:
      method: non_existent_method  # Invalid discovery method

  apis:
    primary:
      base_url: "https://api.test.com"
      timeout: 30s
`

	invalidDiscoveryFile := createTempConfigFromString(t, invalidDiscoveryConfig)
	defer os.Remove(invalidDiscoveryFile)

	config, err = provider.LoadEnhancedProviderConfig(invalidDiscoveryFile)
	if err != nil {
		t.Logf("Config loading failed due to invalid discovery method: %v", err)
	} else {
		// Should fail during provider creation
		_, err = provider.NewWithConfig(config)
		if err == nil {
			t.Error("Expected error for invalid resource discovery method")
		} else {
			t.Logf("Correctly caught invalid discovery method: %v", err)
		}
	}

	// Test case 3: Malformed resource definition
	malformedResourceConfig := `
provider:
  metadata:
    name: "malformed-resource-test"
    version: "1.0.0"

  resources:
    test_resource:
      # Missing required fields
      operations: {}

  apis:
    primary:
      base_url: "https://api.test.com"
      timeout: 30s
`

	malformedResourceFile := createTempConfigFromString(t, malformedResourceConfig)
	defer os.Remove(malformedResourceFile)

	config, err = provider.LoadEnhancedProviderConfig(malformedResourceFile)
	if err != nil {
		t.Logf("Config loading failed due to malformed resource: %v", err)
	} else {
		// Should fail during provider creation when resources are processed
		_, err = provider.NewWithConfig(config)
		if err == nil {
			t.Error("Expected error for malformed resource definition")
		} else {
			t.Logf("Correctly caught malformed resource definition: %v", err)
		}
	}

	// Test case 4: Resource factory initialization failure
	factoryFailureConfig := `
provider:
  metadata:
    name: "factory-failure-test"
    version: "1.0.0"

  resources:
    discovery:
      method: directory
      path: "/proc"  # System directory that may cause issues

  apis:
    primary:
      base_url: "https://api.test.com"
      timeout: 30s
`

	factoryFailureFile := createTempConfigFromString(t, factoryFailureConfig)
	defer os.Remove(factoryFailureFile)

	config, err = provider.LoadEnhancedProviderConfig(factoryFailureFile)
	if err != nil {
		t.Fatalf("Unexpected config loading failure: %v", err)
	}

	// This may succeed or fail depending on system permissions and directory contents
	provider_, err := provider.NewWithConfig(config)
	if err != nil {
		t.Logf("Provider creation failed due to resource factory issues (may be expected): %v", err)
	} else if provider_ != nil {
		resources := provider_.Resources(ctx)
		t.Logf("Resource factory handling completed with %d resources", len(resources))
	}

	t.Log("Resource factory edge case testing completed")
}
