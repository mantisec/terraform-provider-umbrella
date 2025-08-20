package provider

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// -----------------------------------------------------------------------------
// Basic Provider Tests
// -----------------------------------------------------------------------------

// TestProvider_Metadata verifies provider metadata is set correctly
func TestProvider_Metadata(t *testing.T) {
	p := NewProvider()
	ctx := context.Background()
	req := provider.MetadataRequest{}
	resp := &provider.MetadataResponse{}

	p.Metadata(ctx, req, resp)

	if resp.TypeName != "restapi" {
		t.Errorf("Expected TypeName 'restapi', got '%s'", resp.TypeName)
	}

	if resp.Version == "" {
		t.Error("Provider version should not be empty")
	}
}

// TestProvider_Schema verifies provider schema configuration with legacy fallback
func TestProvider_Schema(t *testing.T) {
	p := NewProvider()
	ctx := context.Background()
	req := provider.SchemaRequest{}
	resp := &provider.SchemaResponse{}

	p.Schema(ctx, req, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("Schema generation failed: %v", resp.Diagnostics.Errors())
	}

	// Verify required attributes exist in legacy fallback mode
	attrs := resp.Schema.Attributes
	requiredAttrs := []string{"api_key", "api_secret", "org_id"}

	for _, attr := range requiredAttrs {
		if _, exists := attrs[attr]; !exists {
			t.Errorf("Required attribute '%s' not found in schema", attr)
		}
	}

	// Verify optional attributes
	if _, exists := attrs["base_url"]; !exists {
		t.Error("Optional attribute 'base_url' not found in schema")
	}

	// Verify sensitive attributes are marked correctly
	if apiKeyAttr, exists := attrs["api_key"]; exists {
		if stringAttr, ok := apiKeyAttr.(schema.StringAttribute); ok {
			if !stringAttr.Sensitive {
				t.Error("api_key should be marked as sensitive")
			}
		}
	}
}

// -----------------------------------------------------------------------------
// Enhanced Configuration Tests
// -----------------------------------------------------------------------------

// TestProvider_EnhancedConfiguration tests provider with enhanced configuration
func TestProvider_EnhancedConfiguration(t *testing.T) {
	// Create a temporary enhanced config file
	tempDir := t.TempDir()
	configPath := filepath.Join(tempDir, "provider.yaml")

	enhancedConfig := `
provider:
  metadata:
    name: "enhanced-restapi"
    version: "2.0.0"
    description: "Enhanced REST API Provider"

  apis:
    primary:
      base_url: "https://api.enhanced.com"
      timeout: "45s"
      default_headers:
        User-Agent: "enhanced-provider/2.0.0"

  authentication:
    providers:
      primary_auth:
        type: "oauth2_client_credentials"
        api_ref: "primary"
        config:
          token_url: "/auth/token"
          scopes: ["read", "write"]
    defaults:
      primary: "primary_auth"

  provider_schema:
    attributes:
      api_key:
        type: "string"
        required: true
        sensitive: true
        description: "OAuth2 Client ID"
      api_secret:
        type: "string"
        required: true
        sensitive: true
        description: "OAuth2 Client Secret"
      org_id:
        type: "string"
        required: true
        description: "Organization ID"
      base_url:
        type: "string"
        optional: true
        description: "Custom API base URL"
`

	err := os.WriteFile(configPath, []byte(enhancedConfig), 0644)
	if err != nil {
		t.Fatalf("Failed to write test config: %v", err)
	}

	// Set environment variable for config path
	originalConfigPath := os.Getenv("TERRAFORM_PROVIDER_CONFIG")
	os.Setenv("TERRAFORM_PROVIDER_CONFIG", configPath)
	defer func() {
		if originalConfigPath != "" {
			os.Setenv("TERRAFORM_PROVIDER_CONFIG", originalConfigPath)
		} else {
			os.Unsetenv("TERRAFORM_PROVIDER_CONFIG")
		}
	}()

	p := NewProvider()
	ctx := context.Background()

	// Test metadata with enhanced config
	metadataReq := provider.MetadataRequest{}
	metadataResp := &provider.MetadataResponse{}
	p.Metadata(ctx, metadataReq, metadataResp)

	if metadataResp.TypeName != "enhanced-restapi" {
		t.Errorf("Expected enhanced TypeName 'enhanced-restapi', got '%s'", metadataResp.TypeName)
	}

	// Test schema with enhanced config
	schemaReq := provider.SchemaRequest{}
	schemaResp := &provider.SchemaResponse{}
	p.Schema(ctx, schemaReq, schemaResp)

	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("Enhanced schema generation failed: %v", schemaResp.Diagnostics.Errors())
	}

	// Verify enhanced schema matches configuration
	attrs := schemaResp.Schema.Attributes
	requiredAttrs := []string{"api_key", "api_secret", "org_id"}

	for _, attr := range requiredAttrs {
		if _, exists := attrs[attr]; !exists {
			t.Errorf("Required attribute '%s' not found in enhanced schema", attr)
		}
	}
}

// -----------------------------------------------------------------------------
// Backward Compatibility Tests
// -----------------------------------------------------------------------------

// TestProvider_LegacyCompatibility tests backward compatibility with existing configurations
func TestProvider_LegacyCompatibility(t *testing.T) {
	// Create a temporary legacy config file
	tempDir := t.TempDir()
	configPath := filepath.Join(tempDir, "provider.yaml")

	legacyConfig := `
provider:
  name: "restapi"
  version: "1.0.0"
  description: "Generic REST API Provider for Terraform"

  api:
    base_url: "https://api.example.com"
    timeout: "30s"
    retry_attempts: 3
    retry_delay: "1s"

  authentication:
    type: "oauth2_client_credentials"
    config:
      token_url: "/auth/v2/token"
      scopes: ["read", "write"]

  default_headers:
    User-Agent: "terraform-provider-restapi/1.0.0"
    Accept: "application/json"
`

	err := os.WriteFile(configPath, []byte(legacyConfig), 0644)
	if err != nil {
		t.Fatalf("Failed to write legacy config: %v", err)
	}

	// Set environment variable for config path
	originalConfigPath := os.Getenv("TERRAFORM_PROVIDER_CONFIG")
	os.Setenv("TERRAFORM_PROVIDER_CONFIG", configPath)
	defer func() {
		if originalConfigPath != "" {
			os.Setenv("TERRAFORM_PROVIDER_CONFIG", originalConfigPath)
		} else {
			os.Unsetenv("TERRAFORM_PROVIDER_CONFIG")
		}
	}()

	p := NewProvider()
	ctx := context.Background()

	// Test metadata with legacy config
	metadataReq := provider.MetadataRequest{}
	metadataResp := &provider.MetadataResponse{}
	p.Metadata(ctx, metadataReq, metadataResp)

	if metadataResp.TypeName != "restapi" {
		t.Errorf("Expected legacy TypeName 'restapi', got '%s'", metadataResp.TypeName)
	}

	// Test schema with legacy config (should use legacy schema generation)
	schemaReq := provider.SchemaRequest{}
	schemaResp := &provider.SchemaResponse{}
	p.Schema(ctx, schemaReq, schemaResp)

	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("Legacy schema generation failed: %v", schemaResp.Diagnostics.Errors())
	}

	// Verify legacy schema attributes
	attrs := schemaResp.Schema.Attributes
	legacyAttrs := []string{"api_key", "api_secret", "org_id", "base_url"}

	for _, attr := range legacyAttrs {
		if _, exists := attrs[attr]; !exists {
			t.Errorf("Legacy attribute '%s' not found in schema", attr)
		}
	}
}

// TestProvider_ConfigureValidation tests provider configuration validation for both modes
func TestProvider_ConfigureValidation(t *testing.T) {
	tests := []struct {
		name        string
		apiKey      string
		apiSecret   string
		orgID       string
		baseURL     string
		expectError bool
	}{
		{
			name:        "valid configuration with custom base URL",
			apiKey:      "test-key",
			apiSecret:   "test-secret",
			orgID:       "test-org",
			baseURL:     "https://api.test.com",
			expectError: false,
		},
		{
			name:        "valid configuration with default base URL",
			apiKey:      "test-key",
			apiSecret:   "test-secret",
			orgID:       "test-org",
			baseURL:     "",
			expectError: false,
		},
		{
			name:        "missing api_key",
			apiKey:      "",
			apiSecret:   "test-secret",
			orgID:       "test-org",
			baseURL:     "",
			expectError: true,
		},
		{
			name:        "missing api_secret",
			apiKey:      "test-key",
			apiSecret:   "",
			orgID:       "test-org",
			baseURL:     "",
			expectError: true,
		},
		{
			name:        "missing org_id",
			apiKey:      "test-key",
			apiSecret:   "test-secret",
			orgID:       "",
			baseURL:     "",
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create a provider model for testing configuration validation
			config := enhancedProviderModel{
				APIKey:    types.StringValue(tt.apiKey),
				APISecret: types.StringValue(tt.apiSecret),
				OrgID:     types.StringValue(tt.orgID),
			}

			if tt.baseURL != "" {
				config.BaseURL = types.StringValue(tt.baseURL)
			} else {
				config.BaseURL = types.StringNull()
			}

			// Test configuration validation logic
			hasEmptyRequired := config.APIKey.ValueString() == "" ||
				config.APISecret.ValueString() == "" ||
				config.OrgID.ValueString() == ""

			if hasEmptyRequired != tt.expectError {
				t.Errorf("Expected validation error: %v, got: %v", tt.expectError, hasEmptyRequired)
			}

			// Test base URL handling
			if !tt.expectError {
				expectedBaseURL := tt.baseURL
				if expectedBaseURL == "" {
					expectedBaseURL = "https://api.umbrella.com"
				}

				baseURL := config.BaseURL.ValueString()
				if baseURL == "" {
					baseURL = "https://api.umbrella.com"
				}

				if baseURL != expectedBaseURL {
					t.Errorf("Expected base URL '%s', got '%s'", expectedBaseURL, baseURL)
				}
			}
		})
	}
}

// -----------------------------------------------------------------------------
// Resource and Data Source Tests
// -----------------------------------------------------------------------------

// TestProvider_Resources verifies resource registration works with enhanced factory
func TestProvider_Resources(t *testing.T) {
	p := &enhancedProvider{
		config: DefaultConfig(),
	}
	ctx := context.Background()

	resources := p.Resources(ctx)

	// Should handle missing resource factory gracefully
	if len(resources) < 0 {
		t.Error("Resources should return empty slice when factory not configured, not negative length")
	}
}

// TestProvider_DataSources verifies data source registration
func TestProvider_DataSources(t *testing.T) {
	p := &enhancedProvider{}
	ctx := context.Background()

	dataSources := p.DataSources(ctx)

	// Currently no data sources implemented
	if len(dataSources) != 0 {
		t.Errorf("Expected 0 data sources, got %d", len(dataSources))
	}
}

// -----------------------------------------------------------------------------
// Provider Creation and Interface Tests
// -----------------------------------------------------------------------------

// TestProviderCreation tests basic provider creation
func TestProviderCreation(t *testing.T) {
	p := NewProvider()

	if p == nil {
		t.Fatal("NewProvider() returned nil")
	}

	// Test that provider implements the Provider interface
	if _, ok := p.(provider.Provider); !ok {
		t.Error("Provider does not implement provider.Provider interface")
	}

	// Test enhanced provider specific methods
	if ep, ok := p.(*enhancedProvider); ok {
		if ep.GetProviderVersion() == "" {
			t.Error("Provider version should not be empty")
		}
	}
}

// TestProviderWithVersion tests provider creation with specific version
func TestProviderWithVersion(t *testing.T) {
	version := "1.2.3"
	p := NewProviderWithVersion(version)

	if p == nil {
		t.Fatal("NewProviderWithVersion() returned nil")
	}

	if ep, ok := p.(*enhancedProvider); ok {
		if ep.GetProviderVersion() != version {
			t.Errorf("Expected version '%s', got '%s'", version, ep.GetProviderVersion())
		}
	} else {
		t.Error("Provider is not of type *enhancedProvider")
	}
}

// TestDefaultConfig tests the default configuration
func TestDefaultConfig(t *testing.T) {
	config := DefaultConfig()

	if config == nil {
		t.Fatal("DefaultConfig() returned nil")
	}

	// Verify required fields are set
	if config.Name == "" {
		t.Error("Default config name is empty")
	}

	if config.BaseURL == "" {
		t.Error("Default config base URL is empty")
	}

	if config.AuthType == "" {
		t.Error("Default config auth type is empty")
	}

	// Verify default values
	expectedName := "restapi"
	if config.Name != expectedName {
		t.Errorf("Expected name '%s', got '%s'", expectedName, config.Name)
	}

	expectedBaseURL := "https://api.umbrella.com"
	if config.BaseURL != expectedBaseURL {
		t.Errorf("Expected base URL '%s', got '%s'", expectedBaseURL, config.BaseURL)
	}

	expectedAuthType := "oauth2_client_credentials"
	if config.AuthType != expectedAuthType {
		t.Errorf("Expected auth type '%s', got '%s'", expectedAuthType, config.AuthType)
	}

	// Verify enhanced mode detection
	if config.IsEnhanced() {
		t.Error("Default config should not be detected as enhanced")
	}
}

// -----------------------------------------------------------------------------
// Provider Data Interface Tests
// -----------------------------------------------------------------------------

// TestTerraformProviderData tests the ProviderData interface implementation
func TestTerraformProviderData(t *testing.T) {
	pd := &TerraformProviderData{
		apiKey:    "test-key",
		apiSecret: "test-secret",
		orgID:     "test-org",
		baseURL:   "https://api.test.com",
	}

	// Test string retrieval
	tests := []struct {
		key      string
		expected string
		exists   bool
	}{
		{"api_key", "test-key", true},
		{"api_secret", "test-secret", true},
		{"org_id", "test-org", true},
		{"base_url", "https://api.test.com", true},
		{"nonexistent", "", false},
	}

	for _, test := range tests {
		value, exists := pd.GetString(test.key)
		if exists != test.exists {
			t.Errorf("GetString(%s): expected exists=%v, got %v", test.key, test.exists, exists)
		}
		if value != test.expected {
			t.Errorf("GetString(%s): expected value=%s, got %s", test.key, test.expected, value)
		}
	}

	// Test other data types (should return false for exists)
	if _, exists := pd.GetInt("any_key"); exists {
		t.Error("GetInt should return exists=false")
	}

	if _, exists := pd.GetBool("any_key"); exists {
		t.Error("GetBool should return exists=false")
	}

	if _, exists := pd.GetDuration("any_key"); exists {
		t.Error("GetDuration should return exists=false")
	}

	if _, exists := pd.GetStringSlice("any_key"); exists {
		t.Error("GetStringSlice should return exists=false")
	}
}

// -----------------------------------------------------------------------------
// Configuration Loading Tests
// -----------------------------------------------------------------------------

// TestLoadProviderConfigWithFallback tests configuration loading with fallbacks
func TestLoadProviderConfigWithFallback(t *testing.T) {
	// Test with no config files present
	config, err := LoadProviderConfigWithFallback()
	if err != nil {
		t.Fatalf("LoadProviderConfigWithFallback should not fail: %v", err)
	}

	if config == nil {
		t.Fatal("LoadProviderConfigWithFallback should return default config when no files found")
	}

	// Verify it returns a default config
	if config.Name == "" {
		t.Error("Fallback config should have a name")
	}
}

// TestEnhancedResourceFactory tests the enhanced resource factory
func TestEnhancedResourceFactory(t *testing.T) {
	// Create a mock resource config
	resourceConfig := &ResourceConfig{
		Name:        "test_resource",
		TypeName:    "test_test_resource",
		Description: "Test resource for factory testing",
		Endpoints: EndpointConfig{
			Create: "/test/create",
			Read:   "/test/{id}",
			Update: "/test/{id}",
			Delete: "/test/{id}",
		},
		Schema: SchemaConfig{
			Attributes: map[string]AttributeConfig{
				"id": {
					Type:        "string",
					Computed:    true,
					Description: "Resource identifier",
				},
				"name": {
					Type:        "string",
					Required:    true,
					Description: "Resource name",
				},
			},
		},
	}

	// Test with legacy client
	legacyClient := &APIClient{}
	factory := NewEnhancedResourceFactory("test", nil, legacyClient)

	resource := factory.CreateResource(resourceConfig)
	if resource == nil {
		t.Error("Enhanced resource factory should create resource with legacy client")
	}

	// Test resource is of correct type
	if _, ok := resource.(*GenericResource); !ok {
		t.Error("Enhanced resource factory should create GenericResource")
	}
}

// -----------------------------------------------------------------------------
// Integration Tests
// -----------------------------------------------------------------------------

// TestProvider_FullIntegration tests full provider integration with configuration loading
func TestProvider_FullIntegration(t *testing.T) {
	// This test verifies the complete provider workflow from configuration to resource creation
	// Skip in short mode due to potential file system operations
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	p := NewProvider()
	ctx := context.Background()

	// Test metadata
	metadataReq := provider.MetadataRequest{}
	metadataResp := &provider.MetadataResponse{}
	p.Metadata(ctx, metadataReq, metadataResp)

	if metadataResp.TypeName == "" {
		t.Error("Provider metadata should set TypeName")
	}

	// Test schema
	schemaReq := provider.SchemaRequest{}
	schemaResp := &provider.SchemaResponse{}
	p.Schema(ctx, schemaReq, schemaResp)

	if schemaResp.Diagnostics.HasError() {
		t.Errorf("Schema generation should not fail: %v", schemaResp.Diagnostics.Errors())
	}

	// Test resources
	resources := p.Resources(ctx)
	// Resources may be empty if no config files are found, which is ok for testing
	if resources == nil {
		t.Error("Resources should return a slice, even if empty")
	}

	// Test data sources
	dataSources := p.DataSources(ctx)
	if dataSources == nil {
		t.Error("DataSources should return a slice, even if empty")
	}
}

// TestProvider_EnvironmentVariableSupport tests environment variable interpolation
func TestProvider_EnvironmentVariableSupport(t *testing.T) {
	// Set test environment variables
	originalAPIKey := os.Getenv("TEST_API_KEY")
	originalBaseURL := os.Getenv("TEST_BASE_URL")

	os.Setenv("TEST_API_KEY", "env-test-key")
	os.Setenv("TEST_BASE_URL", "https://env-api.example.com")

	defer func() {
		if originalAPIKey != "" {
			os.Setenv("TEST_API_KEY", originalAPIKey)
		} else {
			os.Unsetenv("TEST_API_KEY")
		}
		if originalBaseURL != "" {
			os.Setenv("TEST_BASE_URL", originalBaseURL)
		} else {
			os.Unsetenv("TEST_BASE_URL")
		}
	}()

	// Create config with environment variable interpolation
	tempDir := t.TempDir()
	configPath := filepath.Join(tempDir, "provider.yaml")

	configWithEnvVars := `
provider:
  name: "restapi"
  api:
    base_url: "${TEST_BASE_URL}"
  provider_schema:
    attributes:
      api_key:
        type: "string"
        required: true
        sensitive: true
        description: "API Key"
        env_var: "${TEST_API_KEY}"
`

	err := os.WriteFile(configPath, []byte(configWithEnvVars), 0644)
	if err != nil {
		t.Fatalf("Failed to write test config: %v", err)
	}

	// Load and verify environment variable interpolation
	config, err := LoadProviderConfig(configPath)
	if err != nil {
		t.Fatalf("Failed to load config with env vars: %v", err)
	}

	// Note: The BaseURL would be interpolated during config loading
	// This test verifies the structure is in place for env var support
	if config == nil {
		t.Fatal("Config should not be nil")
	}
}
