package integration

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"

	"terraform-provider-umbrella/internal/provider"
)

// TestEnhancedProviderIntegration tests end-to-end integration of the enhanced provider
func TestEnhancedProviderIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	ctx := context.Background()

	t.Run("legacy_configuration_initialization", func(t *testing.T) {
		testLegacyConfigurationInitialization(t, ctx)
	})

	t.Run("enhanced_configuration_initialization", func(t *testing.T) {
		testEnhancedConfigurationInitialization(t, ctx)
	})

	t.Run("mixed_configuration_initialization", func(t *testing.T) {
		testMixedConfigurationInitialization(t, ctx)
	})

	t.Run("multi_api_configuration", func(t *testing.T) {
		testMultiAPIConfiguration(t, ctx)
	})

	t.Run("dynamic_schema_generation", func(t *testing.T) {
		testDynamicSchemaGeneration(t, ctx)
	})

	t.Run("resource_discovery", func(t *testing.T) {
		testResourceDiscovery(t, ctx)
	})
}

// testLegacyConfigurationInitialization tests that existing provider.yaml works
func testLegacyConfigurationInitialization(t *testing.T, ctx context.Context) {
	// Load the existing provider.yaml file
	configPath := filepath.Join("../../configs/provider.yaml")
	config, err := provider.LoadProviderConfig(configPath)
	if err != nil {
		t.Fatalf("Failed to load legacy config: %v", err)
	}

	// Verify it's identified as legacy (not enhanced)
	if config.IsEnhanced() {
		t.Error("Legacy configuration should not be identified as enhanced")
	}

	// Test provider initialization with legacy config
	p, err := provider.NewWithConfig(config)
	if err != nil {
		t.Fatalf("Failed to create provider with legacy config: %v", err)
	}

	// Test that the provider can generate its schema
	schema, err := p.GetProviderSchema()
	if err != nil {
		t.Fatalf("Failed to get provider schema: %v", err)
	}

	// Verify expected legacy schema attributes
	expectedAttrs := []string{"api_key", "api_secret", "org_id", "base_url"}
	for _, attr := range expectedAttrs {
		if _, exists := schema.Provider.Attributes[attr]; !exists {
			t.Errorf("Expected legacy attribute '%s' in provider schema", attr)
		}
	}

	// Test resource registration
	resources := p.Resources(ctx)
	if len(resources) == 0 {
		t.Error("Expected at least one resource to be registered")
	}

	// Test data sources registration
	dataSources := p.DataSources(ctx)
	if len(dataSources) == 0 {
		t.Log("No data sources registered (this is expected for basic test)")
	}
}

// testEnhancedConfigurationInitialization tests enhanced provider configuration
func testEnhancedConfigurationInitialization(t *testing.T, ctx context.Context) {
	// Set up test environment variables
	setupTestEnvVars(t)
	defer cleanupTestEnvVars()

	// Create enhanced configuration
	enhancedConfig := createTestEnhancedConfig()

	// Write enhanced config to temporary file
	tmpfile := createTempConfig(t, enhancedConfig)
	defer os.Remove(tmpfile)

	// Load enhanced configuration
	config, err := provider.LoadEnhancedProviderConfig(tmpfile)
	if err != nil {
		t.Fatalf("Failed to load enhanced config: %v", err)
	}

	// Verify it's identified as enhanced
	if !config.IsEnhanced() {
		t.Error("Enhanced configuration should be identified as enhanced")
	}

	// Test provider initialization with enhanced config
	p, err := provider.NewWithConfig(config)
	if err != nil {
		t.Fatalf("Failed to create provider with enhanced config: %v", err)
	}

	// Test schema generation with enhanced configuration
	schema, err := p.GetProviderSchema()
	if err != nil {
		t.Fatalf("Failed to get enhanced provider schema: %v", err)
	}

	// Verify enhanced schema attributes
	expectedAttrs := []string{"client_id", "client_secret", "primary_org_id", "timeout", "retry_attempts", "debug_mode"}
	for _, attr := range expectedAttrs {
		if _, exists := schema.Provider.Attributes[attr]; !exists {
			t.Errorf("Expected enhanced attribute '%s' in provider schema", attr)
		}
	}

	// Test multi-API configuration
	if len(config.APIs) != 2 {
		t.Errorf("Expected 2 APIs in enhanced config, got %d", len(config.APIs))
	}

	// Test authentication configuration
	if len(config.Authentication.Providers) != 2 {
		t.Errorf("Expected 2 auth providers in enhanced config, got %d", len(config.Authentication.Providers))
	}

	// Test resource registration with enhanced config
	resources := p.Resources(ctx)
	if len(resources) == 0 {
		t.Error("Expected at least one resource to be registered with enhanced config")
	}
}

// testMixedConfigurationInitialization tests mixed legacy/enhanced configuration
func testMixedConfigurationInitialization(t *testing.T, ctx context.Context) {
	mixedConfig := `
provider:
  # Legacy fields
  name: "mixed-test-provider"
  version: "1.5.0"
  description: "Mixed legacy and enhanced provider"
  base_url: "https://api.mixed-test.com"
  timeout: "30s"
  auth_type: "oauth2_client_credentials"

  # Enhanced fields
  metadata:
    namespace: "integration-test"

  provider_schema:
    attributes:
      client_id:
        type: string
        required: true
        sensitive: true
        description: "OAuth2 Client ID"
        env_var: "TEST_CLIENT_ID"
`

	tmpfile := createTempConfigFromString(t, mixedConfig)
	defer os.Remove(tmpfile)

	// Set required environment variable
	os.Setenv("TEST_CLIENT_ID", "mixed-test-client-id")
	defer os.Unsetenv("TEST_CLIENT_ID")

	config, err := provider.LoadProviderConfig(tmpfile)
	if err != nil {
		t.Fatalf("Failed to load mixed config: %v", err)
	}

	// Should be identified as enhanced due to presence of enhanced fields
	if !config.IsEnhanced() {
		t.Error("Mixed configuration should be identified as enhanced")
	}

	// Legacy fields should still work
	if config.Name != "mixed-test-provider" {
		t.Errorf("Expected name 'mixed-test-provider', got '%s'", config.Name)
	}

	// Enhanced fields should also work
	if config.Metadata.Namespace != "integration-test" {
		t.Errorf("Expected namespace 'integration-test', got '%s'", config.Metadata.Namespace)
	}

	// Test provider creation
	p, err := provider.NewWithConfig(config)
	if err != nil {
		t.Fatalf("Failed to create provider with mixed config: %v", err)
	}

	// Test schema generation
	schema, err := p.GetProviderSchema()
	if err != nil {
		t.Fatalf("Failed to get mixed provider schema: %v", err)
	}

	// Should have enhanced attributes
	if _, exists := schema.Provider.Attributes["client_id"]; !exists {
		t.Error("Expected client_id attribute in mixed provider schema")
	}
}

// testMultiAPIConfiguration tests multi-API endpoint configuration
func testMultiAPIConfiguration(t *testing.T, ctx context.Context) {
	multiAPIConfig := `
provider:
  metadata:
    name: "multi-api-test"
    version: "2.0.0"
    description: "Multi-API test provider"

  apis:
    primary:
      base_url: "https://api.primary.test.com"
      timeout: 30s
      retry_policy:
        max_attempts: 3
        initial_delay: 1s
        max_delay: 30s
        backoff_multiplier: 2.0
      default_headers:
        Accept: "application/json"

    secondary:
      base_url: "https://api.secondary.test.com"
      timeout: 45s
      retry_policy:
        max_attempts: 5
        initial_delay: 2s
        max_delay: 60s
        backoff_multiplier: 2.5

  authentication:
    providers:
      oauth2_primary:
        type: oauth2_client_credentials
        api_ref: primary
        config:
          token_url: "/oauth/token"
          scopes: ["read", "write"]

      api_key_secondary:
        type: api_key
        api_ref: secondary
        config:
          method: header
          header_name: "X-API-Key"

    defaults:
      primary: oauth2_primary
      secondary: api_key_secondary

  provider_schema:
    attributes:
      client_id:
        type: string
        required: true
        sensitive: true
        description: "OAuth2 Client ID"
      client_secret:
        type: string
        required: true
        sensitive: true
        description: "OAuth2 Client Secret"
      api_key:
        type: string
        required: true
        sensitive: true
        description: "API Key for secondary API"
`

	tmpfile := createTempConfigFromString(t, multiAPIConfig)
	defer os.Remove(tmpfile)

	config, err := provider.LoadEnhancedProviderConfig(tmpfile)
	if err != nil {
		t.Fatalf("Failed to load multi-API config: %v", err)
	}

	// Verify multi-API configuration
	if len(config.APIs) != 2 {
		t.Fatalf("Expected 2 APIs, got %d", len(config.APIs))
	}

	primaryAPI, exists := config.APIs["primary"]
	if !exists {
		t.Fatal("Expected primary API configuration")
	}

	if primaryAPI.BaseURL != "https://api.primary.test.com" {
		t.Errorf("Expected primary base URL 'https://api.primary.test.com', got '%s'", primaryAPI.BaseURL)
	}

	if primaryAPI.Timeout != 30*time.Second {
		t.Errorf("Expected primary timeout 30s, got %v", primaryAPI.Timeout)
	}

	secondaryAPI, exists := config.APIs["secondary"]
	if !exists {
		t.Fatal("Expected secondary API configuration")
	}

	if secondaryAPI.BaseURL != "https://api.secondary.test.com" {
		t.Errorf("Expected secondary base URL 'https://api.secondary.test.com', got '%s'", secondaryAPI.BaseURL)
	}

	// Verify authentication configuration
	if len(config.Authentication.Providers) != 2 {
		t.Errorf("Expected 2 auth providers, got %d", len(config.Authentication.Providers))
	}

	oauth2Provider, exists := config.Authentication.Providers["oauth2_primary"]
	if !exists {
		t.Fatal("Expected oauth2_primary auth provider")
	}

	if oauth2Provider.Type != "oauth2_client_credentials" {
		t.Errorf("Expected oauth2_client_credentials, got '%s'", oauth2Provider.Type)
	}

	if oauth2Provider.APIRef != "primary" {
		t.Errorf("Expected oauth2_primary to reference 'primary' API, got '%s'", oauth2Provider.APIRef)
	}

	// Test provider creation (this will test the auth manager setup)
	p, err := provider.NewWithConfig(config)
	if err != nil {
		t.Fatalf("Failed to create multi-API provider: %v", err)
	}

	// Test schema generation
	schema, err := p.GetProviderSchema()
	if err != nil {
		t.Fatalf("Failed to get multi-API provider schema: %v", err)
	}

	expectedAttrs := []string{"client_id", "client_secret", "api_key"}
	for _, attr := range expectedAttrs {
		if _, exists := schema.Provider.Attributes[attr]; !exists {
			t.Errorf("Expected attribute '%s' in multi-API provider schema", attr)
		}
	}
}

// testDynamicSchemaGeneration tests dynamic provider schema generation
func testDynamicSchemaGeneration(t *testing.T, ctx context.Context) {
	schemaConfig := `
provider:
  metadata:
    name: "schema-test"
    version: "1.0.0"

  provider_schema:
    attributes:
      # String with validation
      username:
        type: string
        required: true
        description: "Username for authentication"
        validation:
          min_length: 3
          max_length: 50
          pattern: "^[a-zA-Z0-9_]+$"

      # Integer with range validation
      timeout_seconds:
        type: int64
        optional: true
        default: 30
        description: "Request timeout in seconds"
        validation:
          min: 1
          max: 300

      # Boolean with default
      enable_debug:
        type: bool
        optional: true
        default: false
        description: "Enable debug logging"

      # String with enum validation
      log_level:
        type: string
        optional: true
        default: "INFO"
        description: "Logging level"
        validation:
          enum: ["DEBUG", "INFO", "WARN", "ERROR"]

      # Sensitive string with environment variable
      secret_key:
        type: string
        required: true
        sensitive: true
        description: "Secret key for authentication"
        env_var: "TEST_SECRET_KEY"

      # String with format validation
      api_url:
        type: string
        optional: true
        default: "https://api.example.com"
        description: "API base URL"
        validation:
          format: "uri"
`

	tmpfile := createTempConfigFromString(t, schemaConfig)
	defer os.Remove(tmpfile)

	// Set environment variable for testing
	os.Setenv("TEST_SECRET_KEY", "test-secret-123")
	defer os.Unsetenv("TEST_SECRET_KEY")

	config, err := provider.LoadEnhancedProviderConfig(tmpfile)
	if err != nil {
		t.Fatalf("Failed to load schema config: %v", err)
	}

	// Test schema generation
	generator := provider.NewSchemaGenerator(config)
	schema, err := generator.GenerateProviderSchema()
	if err != nil {
		t.Fatalf("Failed to generate schema: %v", err)
	}

	// Verify all attributes are generated
	expectedAttrs := []string{"username", "timeout_seconds", "enable_debug", "log_level", "secret_key", "api_url"}
	if len(schema.Attributes) != len(expectedAttrs) {
		t.Errorf("Expected %d attributes, got %d", len(expectedAttrs), len(schema.Attributes))
	}

	for _, attr := range expectedAttrs {
		if _, exists := schema.Attributes[attr]; !exists {
			t.Errorf("Expected attribute '%s' in generated schema", attr)
		}
	}

	// Test specific attribute properties
	usernameAttr, exists := schema.Attributes["username"]
	if !exists {
		t.Fatal("Expected username attribute")
	}

	if !usernameAttr.Required {
		t.Error("Username should be required")
	}

	secretKeyAttr, exists := schema.Attributes["secret_key"]
	if !exists {
		t.Fatal("Expected secret_key attribute")
	}

	if !secretKeyAttr.Sensitive {
		t.Error("Secret key should be sensitive")
	}

	// Test provider creation with generated schema
	p, err := provider.NewWithConfig(config)
	if err != nil {
		t.Fatalf("Failed to create provider with schema config: %v", err)
	}

	providerSchema, err := p.GetProviderSchema()
	if err != nil {
		t.Fatalf("Failed to get provider schema: %v", err)
	}

	// Verify schema was properly applied to provider
	for _, attr := range expectedAttrs {
		if _, exists := providerSchema.Provider.Attributes[attr]; !exists {
			t.Errorf("Expected attribute '%s' in provider schema", attr)
		}
	}
}

// testResourceDiscovery tests resource discovery functionality
func testResourceDiscovery(t *testing.T, ctx context.Context) {
	// Create test resource configuration files
	tempDir := t.TempDir()

	// Create resources directory structure
	resourcesDir := filepath.Join(tempDir, "resources")
	err := os.MkdirAll(resourcesDir, 0755)
	if err != nil {
		t.Fatalf("Failed to create resources directory: %v", err)
	}

	// Create test resource config
	testResourceConfig := `
resource:
  name: "test_item"
  description: "Test item resource"

  api:
    create:
      method: POST
      path: "/items"
    read:
      method: GET
      path: "/items/{id}"
    update:
      method: PUT
      path: "/items/{id}"
    delete:
      method: DELETE
      path: "/items/{id}"

  schema:
    attributes:
      name:
        type: string
        required: true
        description: "Item name"
      description:
        type: string
        optional: true
        description: "Item description"
`

	resourceFile := filepath.Join(resourcesDir, "test_item.yaml")
	err = os.WriteFile(resourceFile, []byte(testResourceConfig), 0644)
	if err != nil {
		t.Fatalf("Failed to write resource config: %v", err)
	}

	// Create provider config with resource discovery
	discoveryConfig := `
provider:
  metadata:
    name: "discovery-test"
    version: "1.0.0"

  resources:
    discovery:
      methods:
        - type: directory
          path: "` + resourcesDir + `"
          recursive: true
        - type: explicit
          files:
            - "` + resourceFile + `"
    builtin:
      - test_item

  provider_schema:
    attributes:
      api_key:
        type: string
        required: true
        sensitive: true
        description: "API key"
`

	configFile := createTempConfigFromString(t, discoveryConfig)
	defer os.Remove(configFile)

	config, err := provider.LoadEnhancedProviderConfig(configFile)
	if err != nil {
		t.Fatalf("Failed to load discovery config: %v", err)
	}

	// Verify resource discovery configuration
	if config.Resources == nil {
		t.Fatal("Expected resources configuration")
	}

	if config.Resources.Discovery == nil {
		t.Fatal("Expected resource discovery configuration")
	}

	if len(config.Resources.Discovery.Methods) != 2 {
		t.Errorf("Expected 2 discovery methods, got %d", len(config.Resources.Discovery.Methods))
	}

	// Test provider creation with resource discovery
	p, err := provider.NewWithConfig(config)
	if err != nil {
		t.Fatalf("Failed to create provider with resource discovery: %v", err)
	}

	// Test that resources are discovered and registered
	resources := p.Resources(ctx)
	if len(resources) == 0 {
		t.Error("Expected discovered resources to be registered")
	}

	// Look for our test resource
	found := false
	for resourceType := range resources {
		if resourceType == "test_item" {
			found = true
			break
		}
	}

	if !found {
		t.Error("Expected test_item resource to be discovered and registered")
	}
}

// Helper functions

func setupTestEnvVars(t *testing.T) {
	envVars := map[string]string{
		"ENHANCED_CLIENT_ID":        "test-client-id-123",
		"ENHANCED_CLIENT_SECRET":    "test-client-secret-456",
		"ENHANCED_PRIMARY_ORG_ID":   "org-test-789",
		"ENHANCED_BASE_URL":         "https://api.test-enhanced.com",
		"ENHANCED_SECONDARY_ORG_ID": "org-secondary-123",
	}

	for key, value := range envVars {
		os.Setenv(key, value)
	}

	t.Cleanup(func() {
		for key := range envVars {
			os.Unsetenv(key)
		}
	})
}

func cleanupTestEnvVars() {
	envVars := []string{
		"ENHANCED_CLIENT_ID",
		"ENHANCED_CLIENT_SECRET",
		"ENHANCED_PRIMARY_ORG_ID",
		"ENHANCED_BASE_URL",
		"ENHANCED_SECONDARY_ORG_ID",
	}

	for _, key := range envVars {
		os.Unsetenv(key)
	}
}

func createTestEnhancedConfig() string {
	return `
provider:
  metadata:
    name: "enhanced-integration-test"
    version: "2.0.0"
    description: "Enhanced provider integration test"
    namespace: "terraform-providers"

  apis:
    primary:
      base_url: "${ENHANCED_BASE_URL}"
      timeout: 45s
      retry_policy:
        max_attempts: 5
        initial_delay: 2s
        max_delay: 60s
        backoff_multiplier: 2.0
      default_headers:
        Accept: "application/json"
        User-Agent: "enhanced-test/2.0.0"

    management:
      base_url: "${ENHANCED_BASE_URL:https://mgmt.api.test.com}"
      timeout: 60s

  authentication:
    providers:
      oauth2_primary:
        type: oauth2_client_credentials
        api_ref: primary
        timeout: 30s
        config:
          token_url: "/auth/v2/token"
          scopes: ["read", "write"]
          audience: "https://api.test.com"
          token_refresh_buffer: 300s

      api_key_mgmt:
        type: api_key
        api_ref: management
        config:
          method: header
          header_name: "X-API-Key"
          prefix: "Bearer "

    defaults:
      primary: oauth2_primary
      management: api_key_mgmt

  provider_schema:
    attributes:
      client_id:
        type: string
        required: true
        sensitive: true
        description: "OAuth2 Client ID"
        env_var: "ENHANCED_CLIENT_ID"
        validation:
          min_length: 10
          max_length: 100

      client_secret:
        type: string
        required: true
        sensitive: true
        description: "OAuth2 Client Secret"
        env_var: "ENHANCED_CLIENT_SECRET"
        validation:
          min_length: 20

      primary_org_id:
        type: string
        required: true
        description: "Primary Organization ID"
        env_var: "ENHANCED_PRIMARY_ORG_ID"
        validation:
          pattern: "^org-[a-zA-Z0-9]+$"

      secondary_org_id:
        type: string
        optional: true
        description: "Secondary Organization ID"
        env_var: "ENHANCED_SECONDARY_ORG_ID"
        validation:
          pattern: "^org-[a-zA-Z0-9]+$"

      timeout:
        type: string
        optional: true
        default: "30s"
        description: "Global request timeout"
        validation:
          format: duration

      retry_attempts:
        type: int64
        optional: true
        default: 3
        description: "Number of retry attempts"
        validation:
          min: 0
          max: 10

      debug_mode:
        type: bool
        optional: true
        default: false
        description: "Enable debug logging"

  environment:
    variable_prefix: "ENHANCED_"
    allow_override: true
    required_vars:
      - "ENHANCED_CLIENT_ID"
      - "ENHANCED_CLIENT_SECRET"
      - "ENHANCED_PRIMARY_ORG_ID"
    interpolation:
      enabled: true
      syntax: "${VAR_NAME}"
      default_syntax: "${VAR_NAME:default}"

  global:
    default_headers:
      User-Agent: "terraform-provider-enhanced-test/2.0.0"
      Accept: "application/json"
      Content-Type: "application/json"
`
}

func createTempConfig(t *testing.T, content string) string {
	tmpfile, err := os.CreateTemp("", "integration-test-*.yaml")
	if err != nil {
		t.Fatal(err)
	}

	if _, err := tmpfile.Write([]byte(content)); err != nil {
		t.Fatal(err)
	}

	if err := tmpfile.Close(); err != nil {
		t.Fatal(err)
	}

	return tmpfile.Name()
}

func createTempConfigFromString(t *testing.T, content string) string {
	return createTempConfig(t, content)
}

// TestProviderFactoryIntegration tests the provider factory with various configurations
func TestProviderFactoryIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	tests := []struct {
		name        string
		config      string
		expectError bool
		envVars     map[string]string
	}{
		{
			name: "minimal_configuration",
			config: `
provider:
  metadata:
    name: "minimal-test"
    version: "1.0.0"
  provider_schema:
    attributes:
      api_key:
        type: string
        required: true
        sensitive: true
`,
			expectError: false,
			envVars:     map[string]string{},
		},
		{
			name: "full_enhanced_configuration",
			config: createTestEnhancedConfig(),
			expectError: false,
			envVars: map[string]string{
				"ENHANCED_CLIENT_ID":      "test-client-123",
				"ENHANCED_CLIENT_SECRET":  "test-secret-456",
				"ENHANCED_PRIMARY_ORG_ID": "org-test-789",
				"ENHANCED_BASE_URL":       "https://api.test.com",
			},
		},
		{
			name: "invalid_configuration",
			config: `
provider:
  metadata:
    name: "" # Invalid empty name
`,
			expectError: true,
			envVars:     map[string]string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Set environment variables
			for key, value := range tt.envVars {
				os.Setenv(key, value)
			}
			defer func() {
				for key := range tt.envVars {
					os.Unsetenv(key)
				}
			}()

			// Create temporary config file
			configFile := createTempConfigFromString(t, tt.config)
			defer os.Remove(configFile)

			// Load configuration
			config, err := provider.LoadEnhancedProviderConfig(configFile)
			if tt.expectError && err != nil {
				return // Expected error, test passed
			}
			if err != nil {
				t.Fatalf("Unexpected error loading config: %v", err)
			}

			// Create provider
			p, err := provider.NewWithConfig(config)
			if tt.expectError && err != nil {
				return // Expected error, test passed
			}
			if err != nil {
				t.Fatalf("Unexpected error creating provider: %v", err)
			}

			// Test provider operations
			ctx := context.Background()

			// Get provider schema
			schema, err := p.GetProviderSchema()
			if err != nil {
				t.Fatalf("Failed to get provider schema: %v", err)
			}

			if schema.Provider == nil {
				t.Error("Expected provider schema to be defined")
			}

			// Get resources
			resources := p.Resources(ctx)
			t.Logf("Provider registered %d resources", len(resources))

			// Get data sources
			dataSources := p.DataSources(ctx)
			t.Logf("Provider registered %d data sources", len(dataSources))
		})
	}
}

// BenchmarkProviderInitialization benchmarks provider initialization performance
func BenchmarkProviderInitialization(b *testing.B) {
	// Set up test environment
	os.Setenv("BENCH_CLIENT_ID", "bench-client-123")
	os.Setenv("BENCH_CLIENT_SECRET", "bench-secret-456")
	os.Setenv("BENCH_ORG_ID", "org-bench-789")
	defer func() {
		os.Unsetenv("BENCH_CLIENT_ID")
		os.Unsetenv("BENCH_CLIENT_SECRET")
		os.Unsetenv("BENCH_ORG_ID")
	}()

	benchConfig := `
provider:
  metadata:
    name: "bench-test"
    version: "1.0.0"

  provider_schema:
    attributes:
      client_id:
        type: string
        required: true
        sensitive: true
        env_var: "BENCH_CLIENT_ID"
      client_secret:
        type: string
        required: true
        sensitive: true
        env_var: "BENCH_CLIENT_SECRET"
      org_id:
        type: string
        required: true
        env_var: "BENCH_ORG_ID"
`

	configFile := createTempConfig(b, benchConfig)
	defer os.Remove(configFile)

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		config, err := provider.LoadEnhancedProviderConfig(configFile)
		if err != nil {
			b.Fatalf("Failed to load config: %v", err)
		}

		p, err := provider.NewWithConfig(config)
		if err != nil {
			b.Fatalf("Failed to create provider: %v", err)
		}

		// Simulate some provider operations
		_, err = p.GetProviderSchema()
		if err != nil {
			b.Fatalf("Failed to get schema: %v", err)
		}

		ctx := context.Background()
		_ = p.Resources(ctx)
		_ = p.DataSources(ctx)
	}
}
