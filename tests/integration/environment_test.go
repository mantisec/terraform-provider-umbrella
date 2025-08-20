package integration

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"terraform-provider-umbrella/internal/provider"
)

// TestEnvironmentVariableIntegration tests environment variable handling
func TestEnvironmentVariableIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	ctx := context.Background()

	t.Run("basic_interpolation", func(t *testing.T) {
		testBasicInterpolation(t, ctx)
	})

	t.Run("default_values", func(t *testing.T) {
		testDefaultValues(t, ctx)
	})

	t.Run("required_variables", func(t *testing.T) {
		testRequiredVariables(t, ctx)
	})

	t.Run("validation_and_transformation", func(t *testing.T) {
		testValidationAndTransformation(t, ctx)
	})

	t.Run("secure_handling", func(t *testing.T) {
		testSecureHandling(t, ctx)
	})

	t.Run("complex_interpolation", func(t *testing.T) {
		testComplexInterpolation(t, ctx)
	})

	t.Run("provider_schema_env_vars", func(t *testing.T) {
		testProviderSchemaEnvVars(t, ctx)
	})

	t.Run("missing_variables_handling", func(t *testing.T) {
		testMissingVariablesHandling(t, ctx)
	})
}

// testBasicInterpolation tests basic environment variable interpolation
func testBasicInterpolation(t *testing.T, ctx context.Context) {
	// Set up test environment variables
	testEnvVars := map[string]string{
		"TEST_BASE_URL":    "https://api.interpolation.test.com",
		"TEST_TIMEOUT":     "45s",
		"TEST_CLIENT_ID":   "interp-client-123",
		"TEST_CLIENT_SEC":  "interp-secret-456",
		"TEST_ORG_ID":      "org-interp-789",
		"TEST_USER_AGENT":  "test-provider/2.0.0",
		"TEST_API_VERSION": "v2",
	}

	for key, value := range testEnvVars {
		os.Setenv(key, value)
	}
	defer func() {
		for key := range testEnvVars {
			os.Unsetenv(key)
		}
	}()

	// Configuration with environment variable interpolation
	interpConfig := `
provider:
  metadata:
    name: "interpolation-test"
    version: "2.0.0"
    description: "Environment variable interpolation test"

  apis:
    primary:
      base_url: "${TEST_BASE_URL}"
      timeout: "${TEST_TIMEOUT}"
      default_headers:
        User-Agent: "${TEST_USER_AGENT}"
        Accept: "application/json"
        API-Version: "${TEST_API_VERSION}"

  authentication:
    providers:
      oauth2_primary:
        type: oauth2_client_credentials
        api_ref: primary
        config:
          token_url: "${TEST_BASE_URL}/oauth/token"
          scopes: ["read", "write"]

    defaults:
      primary: oauth2_primary

  provider_schema:
    attributes:
      client_id:
        type: string
        required: true
        sensitive: true
        description: "OAuth2 Client ID"
        env_var: "TEST_CLIENT_ID"
      client_secret:
        type: string
        required: true
        sensitive: true
        description: "OAuth2 Client Secret"
        env_var: "TEST_CLIENT_SEC"
      org_id:
        type: string
        required: true
        description: "Organization ID"
        env_var: "TEST_ORG_ID"

  environment:
    variable_prefix: "TEST_"
    allow_override: true
    interpolation:
      enabled: true
      syntax: "${VAR_NAME}"
`

	configFile := createTempConfigFromString(t, interpConfig)
	defer os.Remove(configFile)

	// Load and validate configuration
	config, err := provider.LoadEnhancedProviderConfig(configFile)
	if err != nil {
		t.Fatalf("Failed to load interpolation config: %v", err)
	}

	// Verify environment variable interpolation worked
	primaryAPI, exists := config.APIs["primary"]
	if !exists {
		t.Fatal("Expected primary API configuration")
	}

	if primaryAPI.BaseURL != "https://api.interpolation.test.com" {
		t.Errorf("Expected interpolated base URL 'https://api.interpolation.test.com', got '%s'", primaryAPI.BaseURL)
	}

	if primaryAPI.Timeout != 45*time.Second {
		t.Errorf("Expected interpolated timeout 45s, got %v", primaryAPI.Timeout)
	}

	expectedHeaders := map[string]string{
		"User-Agent":  "test-provider/2.0.0",
		"Accept":      "application/json",
		"API-Version": "v2",
	}

	for key, expectedValue := range expectedHeaders {
		if actualValue := primaryAPI.DefaultHeaders[key]; actualValue != expectedValue {
			t.Errorf("Expected header %s='%s', got '%s'", key, expectedValue, actualValue)
		}
	}

	// Test OAuth2 token URL interpolation
	oauth2Provider, exists := config.Authentication.Providers["oauth2_primary"]
	if !exists {
		t.Fatal("Expected oauth2_primary provider")
	}

	tokenURL, exists := oauth2Provider.Config["token_url"]
	if !exists {
		t.Fatal("Expected token_url in OAuth2 config")
	}

	expectedTokenURL := "https://api.interpolation.test.com/oauth/token"
	if tokenURL != expectedTokenURL {
		t.Errorf("Expected interpolated token URL '%s', got '%s'", expectedTokenURL, tokenURL)
	}

	// Test provider creation with interpolated values
	p, err := provider.NewWithConfig(config)
	if err != nil {
		t.Fatalf("Failed to create provider with interpolated config: %v", err)
	}

	schema, err := p.GetProviderSchema()
	if err != nil {
		t.Fatalf("Failed to get provider schema: %v", err)
	}

	// Verify provider schema attributes are properly configured
	expectedAttrs := []string{"client_id", "client_secret", "org_id"}
	for _, attr := range expectedAttrs {
		if _, exists := schema.Provider.Attributes[attr]; !exists {
			t.Errorf("Expected attribute '%s' in provider schema", attr)
		}
	}
}

// testDefaultValues tests environment variable interpolation with default values
func testDefaultValues(t *testing.T, ctx context.Context) {
	// Set only some environment variables, leaving others to use defaults
	os.Setenv("DEFAULT_TEST_BASE_URL", "https://api.defaults.test.com")
	os.Setenv("DEFAULT_TEST_CLIENT_ID", "default-client-123")
	defer func() {
		os.Unsetenv("DEFAULT_TEST_BASE_URL")
		os.Unsetenv("DEFAULT_TEST_CLIENT_ID")
		os.Unsetenv("DEFAULT_TEST_TIMEOUT")        // This should not be set
		os.Unsetenv("DEFAULT_TEST_CLIENT_SECRET")  // This should not be set
	}()

	defaultsConfig := `
provider:
  metadata:
    name: "defaults-test"
    version: "1.0.0"

  apis:
    primary:
      base_url: "${DEFAULT_TEST_BASE_URL}"
      timeout: "${DEFAULT_TEST_TIMEOUT:30s}"  # Default to 30s if not set
      retry_policy:
        max_attempts: "${DEFAULT_TEST_RETRIES:3}"  # Default to 3
        initial_delay: "${DEFAULT_TEST_DELAY:1s}"  # Default to 1s
        backoff_multiplier: "${DEFAULT_TEST_BACKOFF:2.0}"  # Default to 2.0

  authentication:
    providers:
      oauth2_primary:
        type: oauth2_client_credentials
        api_ref: primary
        config:
          token_url: "${DEFAULT_TEST_TOKEN_URL:${DEFAULT_TEST_BASE_URL}/oauth/token}"
          scopes: ["${DEFAULT_TEST_SCOPES:read,write}"]

    defaults:
      primary: oauth2_primary

  provider_schema:
    attributes:
      client_id:
        type: string
        required: true
        sensitive: true
        env_var: "DEFAULT_TEST_CLIENT_ID"
      client_secret:
        type: string
        required: true
        sensitive: true
        env_var: "DEFAULT_TEST_CLIENT_SECRET"
        default: "default-secret-value"  # Schema-level default
      timeout:
        type: string
        optional: true
        default: "${DEFAULT_TEST_TIMEOUT:30s}"

  environment:
    interpolation:
      enabled: true
      syntax: "${VAR_NAME}"
      default_syntax: "${VAR_NAME:default_value}"
`

	configFile := createTempConfigFromString(t, defaultsConfig)
	defer os.Remove(configFile)

	config, err := provider.LoadEnhancedProviderConfig(configFile)
	if err != nil {
		t.Fatalf("Failed to load defaults config: %v", err)
	}

	// Verify that set variables are interpolated correctly
	primaryAPI := config.APIs["primary"]
	if primaryAPI.BaseURL != "https://api.defaults.test.com" {
		t.Errorf("Expected set base URL, got '%s'", primaryAPI.BaseURL)
	}

	// Verify that unset variables use default values
	if primaryAPI.Timeout != 30*time.Second {
		t.Errorf("Expected default timeout 30s, got %v", primaryAPI.Timeout)
	}

	if primaryAPI.RetryPolicy.MaxAttempts != 3 {
		t.Errorf("Expected default retry attempts 3, got %d", primaryAPI.RetryPolicy.MaxAttempts)
	}

	if primaryAPI.RetryPolicy.BackoffMultiplier != 2.0 {
		t.Errorf("Expected default backoff multiplier 2.0, got %f", primaryAPI.RetryPolicy.BackoffMultiplier)
	}

	// Test nested interpolation with defaults
	oauth2Provider := config.Authentication.Providers["oauth2_primary"]
	tokenURL := oauth2Provider.Config["token_url"].(string)
	expectedTokenURL := "https://api.defaults.test.com/oauth/token"
	if tokenURL != expectedTokenURL {
		t.Errorf("Expected nested interpolated token URL '%s', got '%s'", expectedTokenURL, tokenURL)
	}

	// Test provider creation
	p, err := provider.NewWithConfig(config)
	if err != nil {
		t.Fatalf("Failed to create provider with defaults: %v", err)
	}

	schema, err := p.GetProviderSchema()
	if err != nil {
		t.Fatalf("Failed to get provider schema: %v", err)
	}

	// Verify provider schema defaults
	timeoutAttr, exists := schema.Provider.Attributes["timeout"]
	if !exists {
		t.Fatal("Expected timeout attribute in provider schema")
	}

	// Check that the default value was interpolated
	if timeoutAttr.Default == nil {
		t.Error("Expected default value for timeout attribute")
	}
}

// testRequiredVariables tests required environment variable validation
func testRequiredVariables(t *testing.T, ctx context.Context) {
	requiredConfig := `
provider:
  metadata:
    name: "required-vars-test"
    version: "1.0.0"

  apis:
    primary:
      base_url: "${REQUIRED_BASE_URL}"
      timeout: 30s

  authentication:
    providers:
      oauth2_primary:
        type: oauth2_client_credentials
        api_ref: primary
        config:
          token_url: "${REQUIRED_TOKEN_URL}"
          scopes: ["read"]

    defaults:
      primary: oauth2_primary

  provider_schema:
    attributes:
      client_id:
        type: string
        required: true
        sensitive: true
        env_var: "REQUIRED_CLIENT_ID"
      client_secret:
        type: string
        required: true
        sensitive: true
        env_var: "REQUIRED_CLIENT_SECRET"

  environment:
    variable_prefix: "REQUIRED_"
    allow_override: true
    required_vars:
      - "REQUIRED_BASE_URL"
      - "REQUIRED_TOKEN_URL"
      - "REQUIRED_CLIENT_ID"
      - "REQUIRED_CLIENT_SECRET"
    interpolation:
      enabled: true
`

	configFile := createTempConfigFromString(t, requiredConfig)
	defer os.Remove(configFile)

	// Test with missing required variables - should fail
	_, err := provider.LoadEnhancedProviderConfig(configFile)
	if err == nil {
		t.Error("Expected error when required environment variables are missing")
	}

	// The error should mention missing variables
	errorMsg := err.Error()
	expectedMissing := []string{"REQUIRED_BASE_URL", "REQUIRED_TOKEN_URL", "REQUIRED_CLIENT_ID", "REQUIRED_CLIENT_SECRET"}
	for _, missing := range expectedMissing {
		if !strings.Contains(errorMsg, missing) {
			t.Errorf("Error should mention missing variable '%s': %s", missing, errorMsg)
		}
	}

	// Test with some required variables set
	os.Setenv("REQUIRED_BASE_URL", "https://api.required.test.com")
	os.Setenv("REQUIRED_CLIENT_ID", "required-client-123")
	defer func() {
		os.Unsetenv("REQUIRED_BASE_URL")
		os.Unsetenv("REQUIRED_CLIENT_ID")
	}()

	// Should still fail because other required vars are missing
	_, err = provider.LoadEnhancedProviderConfig(configFile)
	if err == nil {
		t.Error("Expected error when some required environment variables are missing")
	}

	// Set all required variables
	os.Setenv("REQUIRED_TOKEN_URL", "https://api.required.test.com/oauth/token")
	os.Setenv("REQUIRED_CLIENT_SECRET", "required-secret-456")
	defer func() {
		os.Unsetenv("REQUIRED_TOKEN_URL")
		os.Unsetenv("REQUIRED_CLIENT_SECRET")
	}()

	// Should now succeed
	config, err := provider.LoadEnhancedProviderConfig(configFile)
	if err != nil {
		t.Fatalf("Should succeed when all required variables are set: %v", err)
	}

	// Verify interpolation worked
	if config.APIs["primary"].BaseURL != "https://api.required.test.com" {
		t.Errorf("Expected required base URL to be interpolated")
	}

	// Test provider creation
	p, err := provider.NewWithConfig(config)
	if err != nil {
		t.Fatalf("Failed to create provider with required vars: %v", err)
	}

	schema, err := p.GetProviderSchema()
	if err != nil {
		t.Fatalf("Failed to get provider schema: %v", err)
	}

	if len(schema.Provider.Attributes) != 2 {
		t.Errorf("Expected 2 provider attributes, got %d", len(schema.Provider.Attributes))
	}
}

// testValidationAndTransformation tests environment variable validation and transformation
func testValidationAndTransformation(t *testing.T, ctx context.Context) {
	// Set up test environment variables with various formats
	testVars := map[string]string{
		"VALID_URL":         "https://api.valid.test.com",
		"VALID_DURATION":    "45s",
		"VALID_NUMBER":      "123",
		"VALID_BOOLEAN":     "true",
		"VALID_PATTERN":     "test-pattern-123",
		"VALID_ENUM":        "production",
		"COMMA_SEPARATED":   "read,write,admin",
		"JSON_CONFIG":       `{"key": "value", "number": 42}`,
	}

	for key, value := range testVars {
		os.Setenv(key, value)
	}
	defer func() {
		for key := range testVars {
			os.Unsetenv(key)
		}
	}()

	validationConfig := `
provider:
  metadata:
    name: "validation-test"
    version: "1.0.0"

  apis:
    primary:
      base_url: "${VALID_URL}"
      timeout: "${VALID_DURATION}"

  provider_schema:
    attributes:
      # URL validation
      api_url:
        type: string
        required: true
        description: "API URL"
        env_var: "VALID_URL"
        validation:
          format: uri

      # Duration validation
      timeout:
        type: string
        optional: true
        description: "Request timeout"
        env_var: "VALID_DURATION"
        validation:
          format: duration

      # Numeric validation
      max_retries:
        type: int64
        optional: true
        description: "Maximum retry attempts"
        env_var: "VALID_NUMBER"
        validation:
          min: 1
          max: 10

      # Boolean validation
      debug_enabled:
        type: bool
        optional: true
        description: "Enable debug mode"
        env_var: "VALID_BOOLEAN"

      # Pattern validation
      resource_name:
        type: string
        optional: true
        description: "Resource name pattern"
        env_var: "VALID_PATTERN"
        validation:
          pattern: "^test-[a-zA-Z0-9]+-[0-9]+$"

      # Enum validation
      environment:
        type: string
        optional: true
        description: "Environment type"
        env_var: "VALID_ENUM"
        validation:
          enum: ["development", "staging", "production"]

      # List transformation (comma-separated)
      scopes:
        type: list
        optional: true
        description: "OAuth2 scopes"
        env_var: "COMMA_SEPARATED"

  environment:
    interpolation:
      enabled: true
    transformations:
      comma_separated_to_list: true
      json_parsing: true
`

	configFile := createTempConfigFromString(t, validationConfig)
	defer os.Remove(configFile)

	config, err := provider.LoadEnhancedProviderConfig(configFile)
	if err != nil {
		t.Fatalf("Failed to load validation config: %v", err)
	}

	// Test schema generation with validated environment variables
	generator := provider.NewSchemaGenerator(config)
	schema, err := generator.GenerateProviderSchema()
	if err != nil {
		t.Fatalf("Failed to generate schema with validation: %v", err)
	}

	// Verify all attributes are present
	expectedAttrs := []string{"api_url", "timeout", "max_retries", "debug_enabled", "resource_name", "environment", "scopes"}
	for _, attr := range expectedAttrs {
		if _, exists := schema.Attributes[attr]; !exists {
			t.Errorf("Expected attribute '%s' in generated schema", attr)
		}
	}

	// Test provider creation
	p, err := provider.NewWithConfig(config)
	if err != nil {
		t.Fatalf("Failed to create provider with validation: %v", err)
	}

	providerSchema, err := p.GetProviderSchema()
	if err != nil {
		t.Fatalf("Failed to get provider schema: %v", err)
	}

	// Verify schema attributes have correct types and validation
	apiURLAttr := providerSchema.Provider.Attributes["api_url"]
	if apiURLAttr == nil {
		t.Fatal("Expected api_url attribute")
	}

	if !apiURLAttr.Required {
		t.Error("api_url should be required")
	}

	// Test with invalid environment variables
	os.Setenv("INVALID_URL", "not-a-valid-url")
	os.Setenv("INVALID_PATTERN", "invalid-pattern")
	os.Setenv("INVALID_ENUM", "invalid-environment")
	defer func() {
		os.Unsetenv("INVALID_URL")
		os.Unsetenv("INVALID_PATTERN")
		os.Unsetenv("INVALID_ENUM")
	}()

	invalidConfig := `
provider:
  metadata:
    name: "invalid-test"
    version: "1.0.0"

  provider_schema:
    attributes:
      bad_url:
        type: string
        required: true
        env_var: "INVALID_URL"
        validation:
          format: uri
      bad_pattern:
        type: string
        required: true
        env_var: "INVALID_PATTERN"
        validation:
          pattern: "^test-[a-zA-Z0-9]+-[0-9]+$"
      bad_enum:
        type: string
        required: true
        env_var: "INVALID_ENUM"
        validation:
          enum: ["development", "staging", "production"]

  environment:
    interpolation:
      enabled: true
`

	invalidConfigFile := createTempConfigFromString(t, invalidConfig)
	defer os.Remove(invalidConfigFile)

	// This should fail validation
	_, err = provider.LoadEnhancedProviderConfig(invalidConfigFile)
	if err == nil {
		t.Error("Expected validation errors for invalid environment variables")
	}

	// Check that the error message mentions validation failures
	errorMsg := err.Error()
	if !strings.Contains(errorMsg, "validation") {
		t.Errorf("Error should mention validation failures: %s", errorMsg)
	}
}

// testSecureHandling tests secure handling of sensitive environment variables
func testSecureHandling(t *testing.T, ctx context.Context) {
	// Set up sensitive environment variables
	sensitiveVars := map[string]string{
		"SECRET_API_KEY":      "super-secret-key-123",
		"SECRET_PASSWORD":     "super-secret-password-456",
		"SECRET_TOKEN":        "super-secret-token-789",
		"SECRET_CLIENT_ID":    "secret-client-012",
		"SECRET_CLIENT_SEC":   "secret-client-secret-345",
	}

	for key, value := range sensitiveVars {
		os.Setenv(key, value)
	}
	defer func() {
		for key := range sensitiveVars {
			os.Unsetenv(key)
		}
	}()

	secureConfig := `
provider:
  metadata:
    name: "secure-test"
    version: "1.0.0"

  apis:
    primary:
      base_url: "https://api.secure.test.com"
      timeout: 30s

  authentication:
    providers:
      oauth2_secure:
        type: oauth2_client_credentials
        api_ref: primary
        config:
          token_url: "/oauth/token"
          scopes: ["secure"]

    defaults:
      primary: oauth2_secure

  provider_schema:
    attributes:
      # Sensitive API key
      api_key:
        type: string
        required: true
        sensitive: true
        description: "API key (sensitive)"
        env_var: "SECRET_API_KEY"

      # Sensitive password
      password:
        type: string
        required: true
        sensitive: true
        description: "Password (sensitive)"
        env_var: "SECRET_PASSWORD"

      # Sensitive OAuth2 client credentials
      client_id:
        type: string
        required: true
        sensitive: true
        description: "OAuth2 Client ID (sensitive)"
        env_var: "SECRET_CLIENT_ID"

      client_secret:
        type: string
        required: true
        sensitive: true
        description: "OAuth2 Client Secret (sensitive)"
        env_var: "SECRET_CLIENT_SEC"

      # Non-sensitive field for comparison
      org_id:
        type: string
        required: true
        sensitive: false
        description: "Organization ID (not sensitive)"
        default: "org-test-123"

  environment:
    interpolation:
      enabled: true
    security:
      mask_sensitive_logs: true
      redact_env_vars: true
`

	configFile := createTempConfigFromString(t, secureConfig)
	defer os.Remove(configFile)

	config, err := provider.LoadEnhancedProviderConfig(configFile)
	if err != nil {
		t.Fatalf("Failed to load secure config: %v", err)
	}

	// Test schema generation
	generator := provider.NewSchemaGenerator(config)
	schema, err := generator.GenerateProviderSchema()
	if err != nil {
		t.Fatalf("Failed to generate secure schema: %v", err)
	}

	// Verify sensitive attributes are marked as sensitive
	sensitiveAttrs := []string{"api_key", "password", "client_id", "client_secret"}
	for _, attr := range sensitiveAttrs {
		schemaAttr, exists := schema.Attributes[attr]
		if !exists {
			t.Errorf("Expected sensitive attribute '%s' in schema", attr)
			continue
		}

		if !schemaAttr.Sensitive {
			t.Errorf("Attribute '%s' should be marked as sensitive", attr)
		}
	}

	// Verify non-sensitive attributes are not marked as sensitive
	orgIDAttr, exists := schema.Attributes["org_id"]
	if !exists {
		t.Fatal("Expected org_id attribute")
	}

	if orgIDAttr.Sensitive {
		t.Error("org_id should not be marked as sensitive")
	}

	// Test provider creation with sensitive data
	p, err := provider.NewWithConfig(config)
	if err != nil {
		t.Fatalf("Failed to create provider with secure config: %v", err)
	}

	providerSchema, err := p.GetProviderSchema()
	if err != nil {
		t.Fatalf("Failed to get secure provider schema: %v", err)
	}

	// Verify all sensitive attributes are properly configured in provider schema
	for _, attr := range sensitiveAttrs {
		providerAttr := providerSchema.Provider.Attributes[attr]
		if providerAttr == nil {
			t.Errorf("Expected sensitive attribute '%s' in provider schema", attr)
			continue
		}

		if !providerAttr.Sensitive {
			t.Errorf("Provider attribute '%s' should be sensitive", attr)
		}
	}

	// Test that sensitive values are not exposed in string representations
	configStr := config.String()
	for _, sensitiveValue := range sensitiveVars {
		if strings.Contains(configStr, sensitiveValue) {
			t.Errorf("Sensitive value should not appear in config string representation: %s", sensitiveValue)
		}
	}
}

// testComplexInterpolation tests complex environment variable interpolation scenarios
func testComplexInterpolation(t *testing.T, ctx context.Context) {
	// Set up complex environment variables
	complexVars := map[string]string{
		"COMPLEX_PROTOCOL":    "https",
		"COMPLEX_DOMAIN":      "api.complex.test.com",
		"COMPLEX_PORT":        "8443",
		"COMPLEX_PATH":        "/v2",
		"COMPLEX_ENV":         "staging",
		"COMPLEX_REGION":      "us-west-2",
		"COMPLEX_VERSION":     "2.0.0",
		"COMPLEX_FEATURE":     "enabled",
	}

	for key, value := range complexVars {
		os.Setenv(key, value)
	}
	defer func() {
		for key := range complexVars {
			os.Unsetenv(key)
		}
	}()

	complexConfig := `
provider:
  metadata:
    name: "complex-interpolation-test"
    version: "${COMPLEX_VERSION}"
    description: "Complex interpolation test for ${COMPLEX_ENV} environment"

  apis:
    primary:
      # Complex URL construction
      base_url: "${COMPLEX_PROTOCOL}://${COMPLEX_DOMAIN}:${COMPLEX_PORT}${COMPLEX_PATH}"
      timeout: "${COMPLEX_TIMEOUT:30s}"
      default_headers:
        User-Agent: "terraform-provider-complex/${COMPLEX_VERSION}"
        X-Environment: "${COMPLEX_ENV}"
        X-Region: "${COMPLEX_REGION}"
        X-Features: "${COMPLEX_FEATURE_LIST:basic,${COMPLEX_FEATURE}}"

    # Regional API endpoint
    regional:
      base_url: "${COMPLEX_PROTOCOL}://${COMPLEX_REGION}.${COMPLEX_DOMAIN}${COMPLEX_PATH}"
      timeout: 45s

  authentication:
    providers:
      oauth2_primary:
        type: oauth2_client_credentials
        api_ref: primary
        config:
          token_url: "${COMPLEX_PROTOCOL}://${COMPLEX_DOMAIN}:${COMPLEX_PORT}/oauth/${COMPLEX_ENV}/token"
          scopes: ["${COMPLEX_ENV}:read", "${COMPLEX_ENV}:write"]
          audience: "${COMPLEX_PROTOCOL}://${COMPLEX_DOMAIN}"

    defaults:
      primary: oauth2_primary
      regional: oauth2_primary

  provider_schema:
    attributes:
      # Interpolated descriptions and defaults
      environment:
        type: string
        optional: true
        default: "${COMPLEX_ENV}"
        description: "Environment (current: ${COMPLEX_ENV})"

      region:
        type: string
        optional: true
        default: "${COMPLEX_REGION}"
        description: "Region (current: ${COMPLEX_REGION})"

      api_version:
        type: string
        optional: true
        default: "${COMPLEX_VERSION}"
        description: "API version (current: ${COMPLEX_VERSION})"

      # Conditional interpolation
      debug_mode:
        type: bool
        optional: true
        default: "${COMPLEX_DEBUG:false}"
        description: "Enable debug mode (dev: true, staging/prod: false)"

  environment:
    variable_prefix: "COMPLEX_"
    interpolation:
      enabled: true
      nested_interpolation: true
      conditional_defaults: true
`

	configFile := createTempConfigFromString(t, complexConfig)
	defer os.Remove(configFile)

	config, err := provider.LoadEnhancedProviderConfig(configFile)
	if err != nil {
		t.Fatalf("Failed to load complex config: %v", err)
	}

	// Verify complex URL construction
	primaryAPI := config.APIs["primary"]
	expectedURL := "https://api.complex.test.com:8443/v2"
	if primaryAPI.BaseURL != expectedURL {
		t.Errorf("Expected complex base URL '%s', got '%s'", expectedURL, primaryAPI.BaseURL)
	}

	// Verify regional API URL
	regionalAPI := config.APIs["regional"]
	expectedRegionalURL := "https://us-west-2.api.complex.test.com/v2"
	if regionalAPI.BaseURL != expectedRegionalURL {
		t.Errorf("Expected regional URL '%s', got '%s'", expectedRegionalURL, regionalAPI.BaseURL)
	}

	// Verify complex headers
	expectedHeaders := map[string]string{
		"User-Agent":    "terraform-provider-complex/2.0.0",
		"X-Environment": "staging",
		"X-Region":      "us-west-2",
		"X-Features":    "basic,enabled",
	}

	for key, expectedValue := range expectedHeaders {
		actualValue := primaryAPI.DefaultHeaders[key]
		if actualValue != expectedValue {
			t.Errorf("Expected header %s='%s', got '%s'", key, expectedValue, actualValue)
		}
	}

	// Verify OAuth2 configuration with complex token URL
	oauth2Provider := config.Authentication.Providers["oauth2_primary"]
	expectedTokenURL := "https://api.complex.test.com:8443/oauth/staging/token"
	actualTokenURL := oauth2Provider.Config["token_url"].(string)
	if actualTokenURL != expectedTokenURL {
		t.Errorf("Expected complex token URL '%s', got '%s'", expectedTokenURL, actualTokenURL)
	}

	// Verify scopes with environment interpolation
	scopes := oauth2Provider.Config["scopes"].([]interface{})
	expectedScopes := []string{"staging:read", "staging:write"}
	if len(scopes) != len(expectedScopes) {
		t.Errorf("Expected %d scopes, got %d", len(expectedScopes), len(scopes))
	}

	for i, expectedScope := range expectedScopes {
		if i < len(scopes) && scopes[i] != expectedScope {
			t.Errorf("Expected scope '%s', got '%s'", expectedScope, scopes[i])
		}
	}

	// Test provider creation with complex interpolation
	p, err := provider.NewWithConfig(config)
	if err != nil {
		t.Fatalf("Failed to create provider with complex config: %v", err)
	}

	schema, err := p.GetProviderSchema()
	if err != nil {
		t.Fatalf("Failed to get provider schema: %v", err)
	}

	// Verify interpolated descriptions in schema
	envAttr := schema.Provider.Attributes["environment"]
	if envAttr == nil {
		t.Fatal("Expected environment attribute")
	}

	expectedDesc := "Environment (current: staging)"
	if envAttr.Description != expectedDesc {
		t.Errorf("Expected interpolated description '%s', got '%s'", expectedDesc, envAttr.Description)
	}
}

// testProviderSchemaEnvVars tests environment variables in provider schema
func testProviderSchemaEnvVars(t *testing.T, ctx context.Context) {
	// Set up provider schema environment variables
	schemaVars := map[string]string{
		"SCHEMA_CLIENT_ID":     "schema-client-123",
		"SCHEMA_CLIENT_SECRET": "schema-secret-456",
		"SCHEMA_ORG_ID":        "org-schema-789",
		"SCHEMA_TIMEOUT":       "45s",
		"SCHEMA_RETRY_COUNT":   "5",
		"SCHEMA_DEBUG_MODE":    "true",
	}

	for key, value := range schemaVars {
		os.Setenv(key, value)
	}
	defer func() {
		for key := range schemaVars {
			os.Unsetenv(key)
		}
	}()

	schemaEnvConfig := `
provider:
  metadata:
    name: "schema-env-test"
    version: "1.0.0"

  provider_schema:
    attributes:
      # String from environment
      client_id:
        type: string
        required: true
        sensitive: true
        description: "Client ID from environment"
        env_var: "SCHEMA_CLIENT_ID"

      # String with validation from environment
      client_secret:
        type: string
        required: true
        sensitive: true
        description: "Client secret from environment"
        env_var: "SCHEMA_CLIENT_SECRET"
        validation:
          min_length: 10

      # String with pattern validation
      org_id:
        type: string
        required: true
        description: "Organization ID"
        env_var: "SCHEMA_ORG_ID"
        validation:
          pattern: "^org-[a-zA-Z0-9]+-[0-9]+$"

      # Duration from environment
      timeout:
        type: string
        optional: true
        description: "Request timeout"
        env_var: "SCHEMA_TIMEOUT"
        validation:
          format: duration

      # Integer from environment
      retry_count:
        type: int64
        optional: true
        description: "Retry count"
        env_var: "SCHEMA_RETRY_COUNT"
        validation:
          min: 1
          max: 10

      # Boolean from environment
      debug_mode:
        type: bool
        optional: true
        description: "Debug mode"
        env_var: "SCHEMA_DEBUG_MODE"

      # Optional with default (no env var set)
      max_connections:
        type: int64
        optional: true
        default: 100
        description: "Maximum connections"
        env_var: "SCHEMA_MAX_CONNECTIONS"

  environment:
    variable_prefix: "SCHEMA_"
    interpolation:
      enabled: true
`

	configFile := createTempConfigFromString(t, schemaEnvConfig)
	defer os.Remove(configFile)

	config, err := provider.LoadEnhancedProviderConfig(configFile)
	if err != nil {
		t.Fatalf("Failed to load schema env config: %v", err)
	}

	// Test schema generation
	generator := provider.NewSchemaGenerator(config)
	schema, err := generator.GenerateProviderSchema()
	if err != nil {
		t.Fatalf("Failed to generate schema with env vars: %v", err)
	}

	// Verify all attributes are present
	expectedAttrs := []string{"client_id", "client_secret", "org_id", "timeout", "retry_count", "debug_mode", "max_connections"}
	if len(schema.Attributes) != len(expectedAttrs) {
		t.Errorf("Expected %d attributes, got %d", len(expectedAttrs), len(schema.Attributes))
	}

	for _, attr := range expectedAttrs {
		if _, exists := schema.Attributes[attr]; !exists {
			t.Errorf("Expected attribute '%s' in schema", attr)
		}
	}

	// Test provider creation
	p, err := provider.NewWithConfig(config)
	if err != nil {
		t.Fatalf("Failed to create provider with schema env vars: %v", err)
	}

	providerSchema, err := p.GetProviderSchema()
	if err != nil {
		t.Fatalf("Failed to get provider schema: %v", err)
	}

	// Test that sensitive attributes are properly marked
	clientIDAttr := providerSchema.Provider.Attributes["client_id"]
	if clientIDAttr == nil {
		t.Fatal("Expected client_id attribute")
	}

	if !clientIDAttr.Sensitive {
		t.Error("client_id should be sensitive")
	}

	if !clientIDAttr.Required {
		t.Error("client_id should be required")
	}

	// Test that optional attributes have correct properties
	debugAttr := providerSchema.Provider.Attributes["debug_mode"]
	if debugAttr == nil {
		t.Fatal("Expected debug_mode attribute")
	}

	if debugAttr.Required {
		t.Error("debug_mode should not be required")
	}

	// Test provider data integration
	providerData := newMockProviderData(map[string]interface{}{
		"client_id":      "schema-client-123",
		"client_secret":  "schema-secret-456",
		"org_id":         "org-schema-789",
		"timeout":        "45s",
		"retry_count":    int64(5),
		"debug_mode":     true,
		"max_connections": int64(100),
	})

	// Test that provider data can be accessed correctly
	if clientID, exists := providerData.GetString("client_id"); !exists || clientID != "schema-client-123" {
		t.Errorf("Expected client_id 'schema-client-123', got '%s' (exists: %t)", clientID, exists)
	}

	if retryCount, exists := providerData.GetInt("retry_count"); !exists || retryCount != 5 {
		t.Errorf("Expected retry_count 5, got %d (exists: %t)", retryCount, exists)
	}

	if debugMode, exists := providerData.GetBool("debug_mode"); !exists || !debugMode {
		t.Errorf("Expected debug_mode true, got %t (exists: %t)", debugMode, exists)
	}
}

// testMissingVariablesHandling tests handling of missing environment variables
func testMissingVariablesHandling(t *testing.T, ctx context.Context) {
	// Ensure test environment variables are not set
	missingVars := []string{
		"MISSING_BASE_URL",
		"MISSING_CLIENT_ID",
		"MISSING_CLIENT_SECRET",
		"MISSING_TOKEN_URL",
	}

	for _, varName := range missingVars {
		os.Unsetenv(varName)
	}

	missingVarsConfig := `
provider:
	 metadata:
	   name: "missing-vars-test"
	   version: "1.0.0"

	 apis:
	   primary:
	     base_url: "${MISSING_BASE_URL}"
	     timeout: 30s

	 authentication:
	   providers:
	     oauth2_missing:
	       type: oauth2_client_credentials
	       api_ref: primary
	       config:
	         token_url: "${MISSING_TOKEN_URL}"
	         scopes: ["read"]

	   defaults:
	     primary: oauth2_missing

	 provider_schema:
	   attributes:
	     client_id:
	       type: string
	       required: true
	       sensitive: true
	       env_var: "MISSING_CLIENT_ID"
	     client_secret:
	       type: string
	       required: true
	       sensitive: true
	       env_var: "MISSING_CLIENT_SECRET"

	 environment:
	   interpolation:
	     enabled: true
	   error_on_missing: true  # Should error on missing variables
`

	configFile := createTempConfigFromString(t, missingVarsConfig)
	defer os.Remove(configFile)

	// Should fail due to missing environment variables
	_, err := provider.LoadEnhancedProviderConfig(configFile)
	if err == nil {
		t.Error("Expected error when environment variables are missing")
	}

	// Error should mention the missing variables
	errorMsg := err.Error()
	for _, varName := range missingVars {
		if !strings.Contains(errorMsg, varName) {
			t.Errorf("Error should mention missing variable '%s': %s", varName, errorMsg)
		}
	}

	// Test with graceful handling of missing variables
	gracefulConfig := `
provider:
	 metadata:
	   name: "graceful-missing-test"
	   version: "1.0.0"

	 apis:
	   primary:
	     base_url: "${MISSING_BASE_URL:https://api.default.com}"
	     timeout: "${MISSING_TIMEOUT:30s}"

	 provider_schema:
	   attributes:
	     optional_field:
	       type: string
	       optional: true
	       env_var: "MISSING_OPTIONAL"
	       default: "default-value"

	 environment:
	   interpolation:
	     enabled: true
	   error_on_missing: false  # Should not error on missing variables with defaults
`

	gracefulConfigFile := createTempConfigFromString(t, gracefulConfig)
	defer os.Remove(gracefulConfigFile)

	// Should succeed with default values
	gracefulProviderConfig, err := provider.LoadEnhancedProviderConfig(gracefulConfigFile)
	if err != nil {
		t.Fatalf("Should succeed with graceful missing variable handling: %v", err)
	}

	// Verify defaults were used
	primaryAPI := gracefulProviderConfig.APIs["primary"]
	if primaryAPI.BaseURL != "https://api.default.com" {
		t.Errorf("Expected default base URL, got '%s'", primaryAPI.BaseURL)
	}

	if primaryAPI.Timeout != 30*time.Second {
		t.Errorf("Expected default timeout 30s, got %v", primaryAPI.Timeout)
	}

	// Test provider creation with graceful handling
	p, err := provider.NewWithConfig(gracefulProviderConfig)
	if err != nil {
		t.Fatalf("Failed to create provider with graceful config: %v", err)
	}

	schema, err := p.GetProviderSchema()
	if err != nil {
		t.Fatalf("Failed to get provider schema: %v", err)
	}

	optionalAttr := schema.Provider.Attributes["optional_field"]
	if optionalAttr == nil {
		t.Fatal("Expected optional_field attribute")
	}

	if optionalAttr.Required {
		t.Error("optional_field should not be required")
	}

	if optionalAttr.Default == nil {
		t.Error("optional_field should have a default value")
	}
}
