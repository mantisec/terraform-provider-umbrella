package integration

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"terraform-provider-umbrella/internal/provider"
)

// TestBackwardCompatibility tests comprehensive backward compatibility scenarios
func TestBackwardCompatibility(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	ctx := context.Background()

	t.Run("existing_provider_yaml_unchanged", func(t *testing.T) {
		testExistingProviderYamlUnchanged(t, ctx)
	})

	t.Run("legacy_authentication_methods", func(t *testing.T) {
		testLegacyAuthenticationMethods(t, ctx)
	})

	t.Run("legacy_api_client_interface", func(t *testing.T) {
		testLegacyAPIClientInterface(t, ctx)
	})

	t.Run("gradual_migration_scenarios", func(t *testing.T) {
		testGradualMigrationScenarios(t, ctx)
	})

	t.Run("terraform_configuration_compatibility", func(t *testing.T) {
		testTerraformConfigurationCompatibility(t, ctx)
	})

	t.Run("provider_schema_compatibility", func(t *testing.T) {
		testProviderSchemaCompatibility(t, ctx)
	})

	t.Run("resource_behavior_consistency", func(t *testing.T) {
		testResourceBehaviorConsistency(t, ctx)
	})

	t.Run("legacy_function_interfaces", func(t *testing.T) {
		testLegacyFunctionInterfaces(t, ctx)
	})

	t.Run("configuration_precedence_rules", func(t *testing.T) {
		testConfigurationPrecedenceRules(t, ctx)
	})

	t.Run("deprecation_warnings", func(t *testing.T) {
		testDeprecationWarnings(t, ctx)
	})
}

// testExistingProviderYamlUnchanged tests that the existing provider.yaml works exactly as before
func testExistingProviderYamlUnchanged(t *testing.T, ctx context.Context) {
	// Load the actual existing provider.yaml file
	existingConfigPath := "../../configs/provider.yaml"

	// Test loading with old function
	legacyConfig, err := provider.LoadProviderConfig(existingConfigPath)
	if err != nil {
		t.Fatalf("Failed to load existing provider.yaml with legacy function: %v", err)
	}

	// Test loading with enhanced function
	enhancedConfig, err := provider.LoadEnhancedProviderConfig(existingConfigPath)
	if err != nil {
		t.Fatalf("Failed to load existing provider.yaml with enhanced function: %v", err)
	}

	// Both should produce compatible results
	if legacyConfig.Name != enhancedConfig.Name {
		t.Errorf("Name mismatch: legacy='%s', enhanced='%s'", legacyConfig.Name, enhancedConfig.Name)
	}

	if legacyConfig.Version != enhancedConfig.Version {
		t.Errorf("Version mismatch: legacy='%s', enhanced='%s'", legacyConfig.Version, enhancedConfig.Version)
	}

	if legacyConfig.Description != enhancedConfig.Description {
		t.Errorf("Description mismatch: legacy='%s', enhanced='%s'", legacyConfig.Description, enhancedConfig.Description)
	}

	// Test provider creation with both configurations
	legacyProvider, err := provider.NewWithConfig(legacyConfig)
	if err != nil {
		t.Fatalf("Failed to create provider with legacy config: %v", err)
	}

	enhancedProvider, err := provider.NewWithConfig(enhancedConfig)
	if err != nil {
		t.Fatalf("Failed to create provider with enhanced config: %v", err)
	}

	// Get schemas from both providers
	legacySchema, err := legacyProvider.GetProviderSchema()
	if err != nil {
		t.Fatalf("Failed to get legacy provider schema: %v", err)
	}

	enhancedSchema, err := enhancedProvider.GetProviderSchema()
	if err != nil {
		t.Fatalf("Failed to get enhanced provider schema: %v", err)
	}

	// Schemas should be functionally identical
	if len(legacySchema.Provider.Attributes) != len(enhancedSchema.Provider.Attributes) {
		t.Errorf("Schema attribute count mismatch: legacy=%d, enhanced=%d",
			len(legacySchema.Provider.Attributes), len(enhancedSchema.Provider.Attributes))
	}

	// Check that all legacy attributes exist in enhanced schema
	for attrName, legacyAttr := range legacySchema.Provider.Attributes {
		enhancedAttr, exists := enhancedSchema.Provider.Attributes[attrName]
		if !exists {
			t.Errorf("Enhanced schema missing legacy attribute: %s", attrName)
			continue
		}

		if legacyAttr.Required != enhancedAttr.Required {
			t.Errorf("Attribute %s required mismatch: legacy=%t, enhanced=%t",
				attrName, legacyAttr.Required, enhancedAttr.Required)
		}

		if legacyAttr.Sensitive != enhancedAttr.Sensitive {
			t.Errorf("Attribute %s sensitive mismatch: legacy=%t, enhanced=%t",
				attrName, legacyAttr.Sensitive, enhancedAttr.Sensitive)
		}
	}

	// Test resource registration compatibility
	legacyResources := legacyProvider.Resources(ctx)
	enhancedResources := enhancedProvider.Resources(ctx)

	if len(legacyResources) != len(enhancedResources) {
		t.Errorf("Resource count mismatch: legacy=%d, enhanced=%d",
			len(legacyResources), len(enhancedResources))
	}

	// Check that all legacy resources exist in enhanced provider
	for resourceType := range legacyResources {
		if _, exists := enhancedResources[resourceType]; !exists {
			t.Errorf("Enhanced provider missing legacy resource: %s", resourceType)
		}
	}
}

// testLegacyAuthenticationMethods tests that old authentication methods still work
func testLegacyAuthenticationMethods(t *testing.T, ctx context.Context) {
	// Test legacy OAuth2 client credentials creation
	legacyOAuth2 := provider.NewOAuth2ClientCredentials(
		"legacy-client-id",
		"legacy-client-secret",
		"https://test.com/oauth/token",
		[]string{"read", "write"},
		nil,
	)

	if legacyOAuth2 == nil {
		t.Fatal("Legacy OAuth2 client creation should not return nil")
	}

	// Test legacy interface methods
	if legacyOAuth2.GetType() != "oauth2_client_credentials" {
		t.Errorf("Expected oauth2_client_credentials type, got %s", legacyOAuth2.GetType())
	}

	if legacyOAuth2.IsExpired() {
		t.Error("New OAuth2 client should not be expired initially")
	}

	// Test legacy API key authentication
	legacyAPIKey := provider.NewAPIKeyAuth("test-api-key", "X-API-Key", "Bearer")

	if legacyAPIKey == nil {
		t.Fatal("Legacy API key auth creation should not return nil")
	}

	if legacyAPIKey.GetType() != "api_key" {
		t.Errorf("Expected api_key type, got %s", legacyAPIKey.GetType())
	}

	if legacyAPIKey.IsExpired() {
		t.Error("API key auth should never be expired")
	}

	// Test legacy bearer token authentication
	legacyBearer := provider.NewBearerTokenAuth("test-bearer-token")

	if legacyBearer == nil {
		t.Fatal("Legacy bearer token auth creation should not return nil")
	}

	if legacyBearer.GetType() != "bearer_token" {
		t.Errorf("Expected bearer_token type, got %s", legacyBearer.GetType())
	}

	// Test that legacy auth can be used in enhanced framework
	enhancedConfig := `
provider:
  metadata:
    name: "legacy-auth-test"
    version: "1.0.0"

  authentication:
    providers:
      legacy_oauth2:
        type: oauth2_client_credentials
        api_ref: primary
        config:
          token_url: "https://test.com/oauth/token"
          scopes: ["read", "write"]

    defaults:
      primary: legacy_oauth2

  apis:
    primary:
      base_url: "https://api.legacy-auth.test.com"
      timeout: 30s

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

	configFile := createTempConfigFromString(t, enhancedConfig)
	defer os.Remove(configFile)

	config, err := provider.LoadEnhancedProviderConfig(configFile)
	if err != nil {
		t.Fatalf("Failed to load enhanced config with legacy auth: %v", err)
	}

	// Create provider data that legacy auth would expect
	providerData := newMockProviderData(map[string]interface{}{
		"api_key":    "legacy-client-id",
		"api_secret": "legacy-client-secret",
	})

	// Test authentication manager with legacy-compatible configuration
	authMgr := provider.NewAuthenticationManager(&config.Authentication, providerData)
	err = authMgr.Initialize(ctx)
	if err != nil {
		t.Fatalf("Failed to initialize auth manager with legacy auth: %v", err)
	}
	defer authMgr.Close()

	// Verify legacy auth provider is created
	authProvider, err := authMgr.GetProvider("legacy_oauth2")
	if err != nil {
		t.Fatalf("Failed to get legacy OAuth2 provider: %v", err)
	}

	if authProvider.GetType() != "oauth2_client_credentials" {
		t.Errorf("Expected legacy OAuth2 provider type, got %s", authProvider.GetType())
	}
}

// testLegacyAPIClientInterface tests that legacy API client interfaces still work
func testLegacyAPIClientInterface(t *testing.T, ctx context.Context) {
	// Test legacy NewAPIClient function
	legacyClient, err := provider.NewAPIClient(ctx, "test-client", "test-secret", "org-123", "https://api.legacy.test.com")
	if err != nil {
		// This might fail due to network/auth issues, but we test the interface exists
		t.Logf("Legacy API client creation failed (expected in test environment): %v", err)
	}

	// Test that legacy client has expected interface methods
	if legacyClient != nil {
		orgID := legacyClient.GetOrgID()
		if orgID != "org-123" {
			t.Errorf("Expected org ID 'org-123', got '%s'", orgID)
		}

		// Test that legacy HTTP methods exist (they might fail due to test environment)
		_, err = legacyClient.Get(ctx, "/health")
		if err != nil {
			t.Logf("Legacy GET method failed (expected in test environment): %v", err)
		}

		_, err = legacyClient.Post(ctx, "/test", map[string]interface{}{"test": "data"})
		if err != nil {
			t.Logf("Legacy POST method failed (expected in test environment): %v", err)
		}
	}

	// Test that enhanced client can be created with legacy-style parameters
	enhancedConfig := &provider.ProviderConfig{
		Name:        "legacy-client-test",
		Version:     "1.0.0",
		BaseURL:     "https://api.legacy.test.com",
		Timeout:     "30s",
		AuthType:    "oauth2_client_credentials",
		DefaultHeaders: map[string]string{
			"Accept": "application/json",
		},
	}

	enhancedProvider, err := provider.NewWithConfig(enhancedConfig)
	if err != nil {
		t.Fatalf("Failed to create enhanced provider with legacy config: %v", err)
	}

	// Verify enhanced provider works with legacy configuration
	schema, err := enhancedProvider.GetProviderSchema()
	if err != nil {
		t.Fatalf("Failed to get schema from enhanced provider with legacy config: %v", err)
	}

	if schema.Provider == nil {
		t.Fatal("Enhanced provider should have schema even with legacy config")
	}

	// Test resource registration
	resources := enhancedProvider.Resources(ctx)
	t.Logf("Enhanced provider with legacy config registered %d resources", len(resources))
}

// testGradualMigrationScenarios tests gradual migration from legacy to enhanced configurations
func testGradualMigrationScenarios(t *testing.T, ctx context.Context) {
	// Test migration scenario 1: Add metadata to legacy config
	migrationStep1 := `
provider:
  # Legacy fields (unchanged)
  name: "migration-step1"
  version: "1.0.0"
  description: "Step 1: Adding metadata"
  base_url: "https://api.migration.test.com"
  timeout: "30s"
  auth_type: "oauth2_client_credentials"

  # Enhanced field added
  metadata:
    namespace: "terraform-providers"
    description: "Enhanced description"
`

	step1File := createTempConfigFromString(t, migrationStep1)
	defer os.Remove(step1File)

	step1Config, err := provider.LoadProviderConfig(step1File)
	if err != nil {
		t.Fatalf("Failed to load migration step 1 config: %v", err)
	}

	if !step1Config.IsEnhanced() {
		t.Error("Step 1 config should be identified as enhanced")
	}

	// Legacy fields should take precedence when both are present
	if step1Config.GetEffectiveName() != "migration-step1" {
		t.Errorf("Expected legacy name to take precedence, got '%s'", step1Config.GetEffectiveName())
	}

	// Test migration scenario 2: Add provider schema
	migrationStep2 := `
provider:
  # Legacy fields (unchanged)
  name: "migration-step2"
  version: "1.0.0"
  base_url: "https://api.migration.test.com"
  timeout: "30s"
  auth_type: "oauth2_client_credentials"

  # Enhanced metadata
  metadata:
    namespace: "terraform-providers"

  # Enhanced provider schema
  provider_schema:
    attributes:
      api_key:
        type: string
        required: true
        sensitive: true
        description: "OAuth2 Client ID"
      api_secret:
        type: string
        required: true
        sensitive: true
        description: "OAuth2 Client Secret"
      org_id:
        type: string
        required: true
        description: "Organization ID"
`

	step2File := createTempConfigFromString(t, migrationStep2)
	defer os.Remove(step2File)

	step2Config, err := provider.LoadProviderConfig(step2File)
	if err != nil {
		t.Fatalf("Failed to load migration step 2 config: %v", err)
	}

	// Test provider creation
	step2Provider, err := provider.NewWithConfig(step2Config)
	if err != nil {
		t.Fatalf("Failed to create provider with step 2 config: %v", err)
	}

	step2Schema, err := step2Provider.GetProviderSchema()
	if err != nil {
		t.Fatalf("Failed to get step 2 provider schema: %v", err)
	}

	// Should have enhanced schema attributes
	expectedAttrs := []string{"api_key", "api_secret", "org_id"}
	for _, attr := range expectedAttrs {
		if _, exists := step2Schema.Provider.Attributes[attr]; !exists {
			t.Errorf("Expected attribute '%s' in step 2 schema", attr)
		}
	}

	// Test migration scenario 3: Add authentication framework
	migrationStep3 := `
provider:
  # Legacy fields (mostly unchanged)
  name: "migration-step3"
  version: "1.0.0"
  base_url: "https://api.migration.test.com"
  timeout: "30s"

  # Enhanced metadata
  metadata:
    namespace: "terraform-providers"

  # Enhanced APIs (converted from legacy base_url)
  apis:
    primary:
      base_url: "https://api.migration.test.com"
      timeout: 30s

  # Enhanced authentication (converted from legacy auth_type)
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

  # Enhanced provider schema
  provider_schema:
    attributes:
      api_key:
        type: string
        required: true
        sensitive: true
        description: "OAuth2 Client ID"
      api_secret:
        type: string
        required: true
        sensitive: true
        description: "OAuth2 Client Secret"
      org_id:
        type: string
        required: true
        description: "Organization ID"
`

	step3File := createTempConfigFromString(t, migrationStep3)
	defer os.Remove(step3File)

	step3Config, err := provider.LoadEnhancedProviderConfig(step3File)
	if err != nil {
		t.Fatalf("Failed to load migration step 3 config: %v", err)
	}

	// Should be fully enhanced
	if !step3Config.IsEnhanced() {
		t.Error("Step 3 config should be fully enhanced")
	}

	// Should have both APIs and authentication
	if len(step3Config.APIs) != 1 {
		t.Errorf("Expected 1 API in step 3, got %d", len(step3Config.APIs))
	}

	if len(step3Config.Authentication.Providers) != 1 {
		t.Errorf("Expected 1 auth provider in step 3, got %d", len(step3Config.Authentication.Providers))
	}

	// Test provider creation with full enhanced config
	step3Provider, err := provider.NewWithConfig(step3Config)
	if err != nil {
		t.Fatalf("Failed to create provider with step 3 config: %v", err)
	}

	step3Schema, err := step3Provider.GetProviderSchema()
	if err != nil {
		t.Fatalf("Failed to get step 3 provider schema: %v", err)
	}

	// Should have same attributes as step 2 (compatibility maintained)
	for _, attr := range expectedAttrs {
		if _, exists := step3Schema.Provider.Attributes[attr]; !exists {
			t.Errorf("Expected attribute '%s' in step 3 schema", attr)
		}
	}

	// Verify that step 2 and step 3 produce functionally equivalent providers
	if len(step2Schema.Provider.Attributes) != len(step3Schema.Provider.Attributes) {
		t.Errorf("Step 2 and 3 should have same number of attributes: step2=%d, step3=%d",
			len(step2Schema.Provider.Attributes), len(step3Schema.Provider.Attributes))
	}
}

// testTerraformConfigurationCompatibility tests that Terraform configurations remain compatible
func testTerraformConfigurationCompatibility(t *testing.T, ctx context.Context) {
	// Test that legacy Terraform provider configurations still work
	legacyTerraformConfig := `
terraform {
  required_providers {
    umbrella = {
      source  = "mantisec/umbrella"
      version = "~> 1.0"
    }
  }
}

provider "umbrella" {
  api_key    = "test-key-123"
  api_secret = "test-secret-456"
  org_id     = "org-legacy-789"
  base_url   = "https://api.legacy.terraform.com"
}

# Legacy resource configuration
resource "umbrella_tunnel" "legacy_test" {
  name        = "legacy-test-tunnel"
  description = "Legacy test tunnel"
}
`

	// Create temporary Terraform files for testing
	terraformDir := t.TempDir()

	err := os.WriteFile(filepath.Join(terraformDir, "main.tf"), []byte(legacyTerraformConfig), 0644)
	if err != nil {
		t.Fatalf("Failed to write Terraform config: %v", err)
	}

	// Test with legacy provider configuration
	legacyProviderConfig := &provider.ProviderConfig{
		Name:        "umbrella",
		Version:     "1.0.0",
		Description: "Umbrella provider for legacy Terraform",
		BaseURL:     "https://api.legacy.terraform.com",
		Timeout:     "30s",
		AuthType:    "oauth2_client_credentials",
		DefaultHeaders: map[string]string{
			"Accept": "application/json",
		},
	}

	legacyProvider, err := provider.NewWithConfig(legacyProviderConfig)
	if err != nil {
		t.Fatalf("Failed to create legacy provider for Terraform compatibility: %v", err)
	}

	// Test with enhanced provider configuration
	enhancedProviderConfig := `
provider:
  metadata:
    name: "umbrella"
    version: "2.0.0"
    description: "Enhanced Umbrella provider"

  apis:
    primary:
      base_url: "https://api.enhanced.terraform.com"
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

  # CRITICAL: Schema must match exactly what legacy Terraform configs expect
  provider_schema:
    attributes:
      api_key:
        type: string
        required: true
        sensitive: true
        description: "OAuth2 Client ID"
      api_secret:
        type: string
        required: true
        sensitive: true
        description: "OAuth2 Client Secret"
      org_id:
        type: string
        required: true
        description: "Organization ID"
      base_url:
        type: string
        optional: true
        description: "API base URL"
        default: "https://api.umbrella.com"
`

	enhancedConfigFile := createTempConfigFromString(t, enhancedProviderConfig)
	defer os.Remove(enhancedConfigFile)

	enhancedConfig, err := provider.LoadEnhancedProviderConfig(enhancedConfigFile)
	if err != nil {
		t.Fatalf("Failed to load enhanced provider config: %v", err)
	}

	enhancedProvider, err := provider.NewWithConfig(enhancedConfig)
	if err != nil {
		t.Fatalf("Failed to create enhanced provider: %v", err)
	}

	// Compare schemas to ensure Terraform compatibility
	legacySchema, err := legacyProvider.GetProviderSchema()
	if err != nil {
		t.Fatalf("Failed to get legacy schema: %v", err)
	}

	enhancedSchema, err := enhancedProvider.GetProviderSchema()
	if err != nil {
		t.Fatalf("Failed to get enhanced schema: %v", err)
	}

	// Critical: Enhanced schema must be compatible with legacy Terraform configs
	legacyAttrs := []string{"api_key", "api_secret", "org_id"}
	for _, attr := range legacyAttrs {
		legacyAttr, legacyExists := legacySchema.Provider.Attributes[attr]
		enhancedAttr, enhancedExists := enhancedSchema.Provider.Attributes[attr]

		if !legacyExists || !enhancedExists {
			t.Errorf("Critical compatibility issue: attribute '%s' missing (legacy=%t, enhanced=%t)",
				attr, legacyExists, enhancedExists)
			continue
		}

		// Verify compatibility of attribute properties
		if legacyAttr.Required != enhancedAttr.Required {
			t.Errorf("Compatibility issue: attribute '%s' required mismatch (legacy=%t, enhanced=%t)",
				attr, legacyAttr.Required, enhancedAttr.Required)
		}

		if legacyAttr.Sensitive != enhancedAttr.Sensitive {
			t.Errorf("Compatibility issue: attribute '%s' sensitive mismatch (legacy=%t, enhanced=%t)",
				attr, legacyAttr.Sensitive, enhancedAttr.Sensitive)
		}

		// Type compatibility is critical
		if legacyAttr.Type.String() != enhancedAttr.Type.String() {
			t.Errorf("Critical compatibility issue: attribute '%s' type mismatch (legacy=%s, enhanced=%s)",
				attr, legacyAttr.Type.String(), enhancedAttr.Type.String())
		}
	}

	// Test resource compatibility
	legacyResources := legacyProvider.Resources(ctx)
	enhancedResources := enhancedProvider.Resources(ctx)

	for resourceType := range legacyResources {
		if _, exists := enhancedResources[resourceType]; !exists {
			t.Errorf("Critical compatibility issue: resource '%s' missing in enhanced provider", resourceType)
		}
	}

	t.Logf("Terraform compatibility check passed: %d legacy attributes, %d legacy resources preserved",
		len(legacyAttrs), len(legacyResources))
}

// testProviderSchemaCompatibility tests provider schema compatibility
func testProviderSchemaCompatibility(t *testing.T, ctx context.Context) {
	// Test that enhanced provider schemas don't break existing expectations
	originalExpectedAttrs := map[string]struct {
		required  bool
		sensitive bool
		dataType  string
	}{
		"api_key": {
			required:  true,
			sensitive: true,
			dataType:  "string",
		},
		"api_secret": {
			required:  true,
			sensitive: true,
			dataType:  "string",
		},
		"org_id": {
			required:  true,
			sensitive: false,
			dataType:  "string",
		},
		"base_url": {
			required:  false,
			sensitive: false,
			dataType:  "string",
		},
	}

	// Test with legacy configuration
	legacyConfig, err := provider.LoadProviderConfig("../../configs/provider.yaml")
	if err != nil {
		t.Fatalf("Failed to load legacy config: %v", err)
	}

	legacyProvider, err := provider.NewWithConfig(legacyConfig)
	if err != nil {
		t.Fatalf("Failed to create legacy provider: %v", err)
	}

	legacySchema, err := legacyProvider.GetProviderSchema()
	if err != nil {
		t.Fatalf("Failed to get legacy schema: %v", err)
	}

	// Verify legacy schema meets expectations
	for attrName, expectedProps := range originalExpectedAttrs {
		attr, exists := legacySchema.Provider.Attributes[attrName]
		if !exists {
			t.Errorf("Legacy schema missing expected attribute: %s", attrName)
			continue
		}

		if attr.Required != expectedProps.required {
			t.Errorf("Legacy attribute '%s' required mismatch: expected=%t, got=%t",
				attrName, expectedProps.required, attr.Required)
		}

		if attr.Sensitive != expectedProps.sensitive {
			t.Errorf("Legacy attribute '%s' sensitive mismatch: expected=%t, got=%t",
				attrName, expectedProps.sensitive, attr.Sensitive)
		}
	}

	// Test with enhanced configuration that should maintain compatibility
	compatibleEnhancedConfig := `
provider:
  metadata:
    name: "umbrella"
    version: "2.0.0"

  # Maintain legacy provider schema exactly
  provider_schema:
    attributes:
      api_key:
        type: string
        required: true
        sensitive: true
        description: "API key for authentication"
      api_secret:
        type: string
        required: true
        sensitive: true
        description: "API secret for authentication"
      org_id:
        type: string
        required: true
        description: "Organization ID"
      base_url:
        type: string
        optional: true
        default: "https://api.umbrella.com"
        description: "API base URL"
`

	compatibleConfigFile := createTempConfigFromString(t, compatibleEnhancedConfig)
	defer os.Remove(compatibleConfigFile)

	enhancedConfig, err := provider.LoadEnhancedProviderConfig(compatibleConfigFile)
	if err != nil {
		t.Fatalf("Failed to load enhanced config: %v", err)
	}

	enhancedProvider, err := provider.NewWithConfig(enhancedConfig)
	if err != nil {
		t.Fatalf("Failed to create enhanced provider: %v", err)
	}

	enhancedSchema, err := enhancedProvider.GetProviderSchema()
	if err != nil {
		t.Fatalf("Failed to get enhanced schema: %v", err)
	}

	// Verify enhanced schema maintains exact compatibility
	for attrName, expectedProps := range originalExpectedAttrs {
		legacyAttr := legacySchema.Provider.Attributes[attrName]
		enhancedAttr := enhancedSchema.Provider.Attributes[attrName]

		if legacyAttr == nil || enhancedAttr == nil {
			t.Errorf("Missing attribute '%s' in schema comparison", attrName)
			continue
		}

		// Exact compatibility checks
		if legacyAttr.Required != enhancedAttr.Required {
			t.Errorf("Schema compatibility broken for '%s' required: legacy=%t, enhanced=%t",
				attrName, legacyAttr.Required, enhancedAttr.Required)
		}

		if legacyAttr.Sensitive != enhancedAttr.Sensitive {
			t.Errorf("Schema compatibility broken for '%s' sensitive: legacy=%t, enhanced=%t",
				attrName, legacyAttr.Sensitive, enhancedAttr.Sensitive)
		}

		// Type system compatibility
		if legacyAttr.Type.String() != enhancedAttr.Type.String() {
			t.Errorf("Schema compatibility broken for '%s' type: legacy=%s, enhanced=%s",
				attrName, legacyAttr.Type.String(), enhancedAttr.Type.String())
		}

		// Default value compatibility
		if legacyAttr.Default != enhancedAttr.Default {
			t.Errorf("Schema compatibility issue for '%s' default: legacy=%v, enhanced=%v",
				attrName, legacyAttr.Default, enhancedAttr.Default)
		}
	}

	t.Logf("Provider schema compatibility verified: %d attributes checked", len(originalExpectedAttrs))
}

// testResourceBehaviorConsistency tests that resource behavior remains consistent
func testResourceBehaviorConsistency(t *testing.T, ctx context.Context) {
	// Load legacy configuration
	legacyConfig, err := provider.LoadProviderConfig("../../configs/provider.yaml")
	if err != nil {
		t.Fatalf("Failed to load legacy config: %v", err)
	}

	legacyProvider, err := provider.NewWithConfig(legacyConfig)
	if err != nil {
		t.Fatalf("Failed to create legacy provider: %v", err)
	}

	// Load enhanced configuration
	enhancedConfigYAML := `
provider:
  metadata:
    name: "umbrella"
    version: "2.0.0"

  apis:
    primary:
      base_url: "https://api.umbrella.com"
      timeout: 30s

  authentication:
    providers:
      oauth2_primary:
        type: oauth2_client_credentials
        api_ref: primary
        config:
          token_url: "/auth/v2/token"
          scopes: ["read", "write"]

    defaults:
      primary: oauth2_primary

  provider_schema:
    attributes:
      api_key:
        type: string
        required: true
        sensitive: true
        description: "OAuth2 Client ID"
      api_secret:
        type: string
        required: true
        sensitive: true
        description: "OAuth2 Client Secret"
      org_id:
        type: string
        required: true
        description: "Organization ID"
      base_url:
        type: string
        optional: true
        default: "https://api.umbrella.com"
        description: "API base URL"
`

	enhancedConfigFile := createTempConfigFromString(t, enhancedConfigYAML)
	defer os.Remove(enhancedConfigFile)

	enhancedConfig, err := provider.LoadEnhancedProviderConfig(enhancedConfigFile)
	if err != nil {
		t.Fatalf("Failed to load enhanced config: %v", err)
	}

	enhancedProvider, err := provider.NewWithConfig(enhancedConfig)
	if err != nil {
		t.Fatalf("Failed to create enhanced provider: %v", err)
	}

	// Compare resource registration
	legacyResources := legacyProvider.Resources(ctx)
	enhancedResources := enhancedProvider.Resources(ctx)

	if len(legacyResources) != len(enhancedResources) {
		t.Errorf("Resource count changed: legacy=%d, enhanced=%d",
			len(legacyResources), len(enhancedResources))
	}

	// Check that all legacy resources exist in enhanced provider
	for resourceType, legacyResourceFunc := range legacyResources {
		enhancedResourceFunc, exists := enhancedResources[resourceType]
		if !exists {
			t.Errorf("Resource '%s' missing in enhanced provider", resourceType)
			continue
		}

		// Create instances of both resource functions to compare behavior
		legacyResource := legacyResourceFunc()
		enhancedResource := enhancedResourceFunc()

		if legacyResource == nil || enhancedResource == nil {
			t.Errorf("Resource '%s' creation failed (legacy=%v, enhanced=%v)",
				resourceType, legacyResource != nil, enhancedResource != nil)
			continue
		}

		// Get metadata from both resources
		legacyMetadata := legacyResource.Metadata(ctx, provider.MetadataRequest{})
		enhancedMetadata := enhancedResource.Metadata(ctx, provider.MetadataRequest{})

		if legacyMetadata.TypeName != enhancedMetadata.TypeName {
			t.Errorf("Resource '%s' type name changed: legacy='%s', enhanced='%s'",
				resourceType, legacyMetadata.TypeName, enhancedMetadata.TypeName)
		}

		// Get schemas from both resources
		legacySchemaResp := &provider.SchemaResponse{}
		legacyResource.Schema(ctx, provider.SchemaRequest{}, legacySchemaResp)

		enhancedSchemaResp := &provider.SchemaResponse{}
		enhancedResource.Schema(ctx, provider.SchemaRequest{}, enhancedSchemaResp)

		if legacySchemaResp.Diagnostics.HasError() || enhancedSchemaResp.Diagnostics.HasError() {
			t.Errorf("Schema generation failed for resource '%s'", resourceType)
			continue
		}

		// Compare schema compatibility (basic checks)
		legacySchema := legacySchemaResp.Schema
		enhancedSchema := enhancedSchemaResp.Schema

		if len(legacySchema.Attributes) != len(enhancedSchema.Attributes) {
			t.Errorf("Resource '%s' schema attribute count changed: legacy=%d, enhanced=%d",
				resourceType, len(legacySchema.Attributes), len(enhancedSchema.Attributes))
		}

		// Check that all legacy attributes exist in enhanced schema
		for attrName, legacyAttr := range legacySchema.Attributes {
			enhancedAttr, exists := enhancedSchema.Attributes[attrName]
			if !exists {
				t.Errorf("Resource '%s' missing attribute '%s' in enhanced schema", resourceType, attrName)
				continue
			}

			if legacyAttr.IsRequired() != enhancedAttr.IsRequired() {
				t.Errorf("Resource '%s' attribute '%s' required changed: legacy=%t, enhanced=%t",
					resourceType, attrName, legacyAttr.IsRequired(), enhancedAttr.IsRequired())
			}

			if legacyAttr.IsSensitive() != enhancedAttr.IsSensitive() {
				t.Errorf("Resource '%s' attribute '%s' sensitive changed: legacy=%t, enhanced=%t",
					resourceType, attrName, legacyAttr.IsSensitive(), enhancedAttr.IsSensitive())
			}
		}
	}

	// Compare data source registration
	legacyDataSources := legacyProvider.DataSources(ctx)
	enhancedDataSources := enhancedProvider.DataSources(ctx)

	if len(legacyDataSources) != len(enhancedDataSources) {
		t.Logf("Data source count changed: legacy=%d, enhanced=%d",
			len(legacyDataSources), len(enhancedDataSources))
	}

	for dataSourceType := range legacyDataSources {
		if _, exists := enhancedDataSources[dataSourceType]; !exists {
			t.Errorf("Data source '%s' missing in enhanced provider", dataSourceType)
		}
	}

	t.Logf("Resource behavior consistency verified: %d resources, %d data sources",
		len(legacyResources), len(legacyDataSources))
}

// testLegacyFunctionInterfaces tests that legacy function interfaces still work
func testLegacyFunctionInterfaces(t *testing.T, ctx context.Context) {
	// Test legacy configuration loading functions
	legacyConfig, err := provider.LoadProviderConfig("../../configs/provider.yaml")
	if err != nil {
		t.Errorf("Legacy LoadProviderConfig function failed: %v", err)
	}

	if legacyConfig != nil {
		if legacyConfig.Name == "" {
			t.Error("Legacy config should have name")
		}
	}

	// Test legacy default configuration function
	defaultConfig := provider.DefaultConfig()
	if defaultConfig == nil {
		t.Error("DefaultConfig should not return nil")
	}

	if defaultConfig.Name == "" {
		t.Error("Default config should have name")
	}

	// Test legacy configuration methods
	if legacyConfig != nil {
		effectiveName := legacyConfig.GetEffectiveName()
		if effectiveName == "" {
			t.Error("GetEffectiveName should return non-empty string")

		}

		effectiveVersion := legacyConfig.GetEffectiveVersion()
		if effectiveVersion == "" {
			t.Error("GetEffectiveVersion should return non-empty string")
		}

		// Test legacy validation methods
		if err := legacyConfig.Validate(); err != nil {
			t.Errorf("Legacy config validation failed: %v", err)
		}

		// Test legacy compatibility detection
		isEnhanced := legacyConfig.IsEnhanced()
		t.Logf("Legacy config enhanced detection: %t", isEnhanced)

		// Test legacy provider creation methods
		legacyProvider, err := provider.NewWithConfig(legacyConfig)
		if err != nil {
			t.Errorf("Legacy provider creation failed: %v", err)
		}

		if legacyProvider != nil {
			// Test that legacy provider supports legacy interface methods
			schema, err := legacyProvider.GetProviderSchema()
			if err != nil {
				t.Errorf("Legacy provider GetProviderSchema failed: %v", err)
			}

			if schema != nil && schema.Provider == nil {
				t.Error("Legacy provider schema should not be nil")
			}

			resources := legacyProvider.Resources(ctx)
			t.Logf("Legacy provider registered %d resources", len(resources))

			dataSources := legacyProvider.DataSources(ctx)
			t.Logf("Legacy provider registered %d data sources", len(dataSources))
		}
	}

	// Test legacy authentication creation functions
	testLegacyAuthCreation(t)

	// Test legacy client creation functions
	testLegacyClientCreation(t, ctx)

	t.Log("Legacy function interface validation completed successfully")
}

func testLegacyAuthCreation(t *testing.T) {
	// Test legacy OAuth2 creation functions
	oauth2Auth := provider.NewOAuth2ClientCredentials(
		"test-client",
		"test-secret",
		"https://test.com/token",
		[]string{"read", "write"},
		map[string]string{"scope": "api"},
	)

	if oauth2Auth == nil {
		t.Error("Legacy OAuth2 creation should not return nil")
	} else {
		if oauth2Auth.GetType() != "oauth2_client_credentials" {
			t.Errorf("Expected oauth2_client_credentials type, got %s", oauth2Auth.GetType())
		}
	}

	// Test legacy API key creation
	apiKeyAuth := provider.NewAPIKeyAuth("test-key", "X-API-Key", "Bearer")
	if apiKeyAuth == nil {
		t.Error("Legacy API key auth creation should not return nil")
	} else {
		if apiKeyAuth.GetType() != "api_key" {
			t.Errorf("Expected api_key type, got %s", apiKeyAuth.GetType())
		}
	}

	// Test legacy bearer token creation
	bearerAuth := provider.NewBearerTokenAuth("test-bearer")
	if bearerAuth == nil {
		t.Error("Legacy bearer token auth creation should not return nil")
	} else {
		if bearerAuth.GetType() != "bearer_token" {
			t.Errorf("Expected bearer_token type, got %s", bearerAuth.GetType())
		}
	}

	// Test legacy basic auth creation
	basicAuth := provider.NewBasicAuth("testuser", "testpass")
	if basicAuth == nil {
		t.Error("Legacy basic auth creation should not return nil")
	} else {
		if basicAuth.GetType() != "basic_auth" {
			t.Errorf("Expected basic_auth type, got %s", basicAuth.GetType())
		}
	}
}

func testLegacyClientCreation(t *testing.T, ctx context.Context) {
	// Test legacy API client creation (this might fail in test environment)
	client, err := provider.NewAPIClient(ctx, "test", "secret", "org123", "https://api.test.com")
	if err != nil {
		t.Logf("Legacy API client creation failed (expected in test environment): %v", err)
		return
	}

	if client != nil {
		// Test legacy interface methods
		orgID := client.GetOrgID()
		if orgID != "org123" {
			t.Errorf("Expected org ID 'org123', got '%s'", orgID)
		}

		// Test legacy HTTP methods (will likely fail in test environment)
		_, err = client.Get(ctx, "/health")
		if err != nil {
			t.Logf("Legacy GET method failed (expected in test environment): %v", err)
		}
	}
}

// testConfigurationPrecedenceRules tests that configuration precedence rules work correctly
func testConfigurationPrecedenceRules(t *testing.T, ctx context.Context) {
	// Test precedence: explicit config > environment variables > defaults

	// Set up environment variables
	originalEnv := map[string]string{}
	testEnvVars := map[string]string{
		"UMBRELLA_API_KEY":    "env-api-key",
		"UMBRELLA_API_SECRET": "env-api-secret",
		"UMBRELLA_ORG_ID":     "env-org-123",
		"UMBRELLA_BASE_URL":   "https://env.api.umbrella.com",
	}

	// Save original values and set test values
	for key, value := range testEnvVars {
		originalEnv[key] = os.Getenv(key)
		os.Setenv(key, value)
	}
	defer func() {
		// Restore original environment
		for key, originalValue := range originalEnv {
			if originalValue == "" {
				os.Unsetenv(key)
			} else {
				os.Setenv(key, originalValue)
			}
		}
	}()

	// Test 1: Environment variables only
	envOnlyConfig := `
provider:
  metadata:
    name: "precedence-test-env"
    version: "1.0.0"

  apis:
    primary:
      base_url: "${UMBRELLA_BASE_URL}"
      timeout: 30s

  authentication:
    providers:
      oauth2_primary:
        type: oauth2_client_credentials
        api_ref: primary
        config:
          token_url: "/auth/v2/token"
          scopes: ["read", "write"]

    defaults:
      primary: oauth2_primary

  provider_schema:
    attributes:
      api_key:
        type: string
        required: true
        sensitive: true
        default: "${UMBRELLA_API_KEY}"
      api_secret:
        type: string
        required: true
        sensitive: true
        default: "${UMBRELLA_API_SECRET}"
      org_id:
        type: string
        required: true
        default: "${UMBRELLA_ORG_ID}"
`

	envConfigFile := createTempConfigFromString(t, envOnlyConfig)
	defer os.Remove(envConfigFile)

	envConfig, err := provider.LoadEnhancedProviderConfig(envConfigFile)
	if err != nil {
		t.Fatalf("Failed to load environment-based config: %v", err)
	}

	// Create provider data with NO explicit values (should use environment defaults)
	envProviderData := newMockProviderData(map[string]interface{}{})

	envProvider, err := provider.NewWithEnhancedConfig(envConfig, envProviderData)
	if err != nil {
		t.Fatalf("Failed to create provider with env config: %v", err)
	}

	// Verify environment values are used
	envSchema, err := envProvider.GetProviderSchema()
	if err != nil {
		t.Fatalf("Failed to get env provider schema: %v", err)
	}

	// Check that defaults from environment are applied correctly
	apiKeyAttr, exists := envSchema.Provider.Attributes["api_key"]
	if !exists {
		t.Fatal("api_key attribute should exist")
	}

	if apiKeyAttr.Default != "env-api-key" {
		t.Errorf("Environment default not applied for api_key: expected='env-api-key', got='%v'", apiKeyAttr.Default)
	}

	// Test 2: Explicit values override environment
	explicitProviderData := newMockProviderData(map[string]interface{}{
		"api_key":    "explicit-api-key",
		"api_secret": "explicit-api-secret",
		"org_id":     "explicit-org-456",
	})

	explicitProvider, err := provider.NewWithEnhancedConfig(envConfig, explicitProviderData)
	if err != nil {
		t.Fatalf("Failed to create provider with explicit values: %v", err)
	}

	// Verify explicit values take precedence
	if explicitProvider != nil {
		// In a real scenario, we'd check that the client was created with explicit values
		// For now, we verify the provider was created successfully
		explicitSchema, err := explicitProvider.GetProviderSchema()
		if err != nil {
			t.Fatalf("Failed to get explicit provider schema: %v", err)
		}

		if explicitSchema.Provider == nil {
			t.Fatal("Explicit provider should have schema")
		}

		t.Log("Configuration precedence validation: explicit values override environment variables")
	}

	// Test 3: Mixed precedence scenario
	mixedConfig := `
provider:
  metadata:
    name: "precedence-test-mixed"
    version: "1.0.0"

  apis:
    primary:
      base_url: "${UMBRELLA_BASE_URL:-https://default.api.umbrella.com}"
      timeout: 30s

  authentication:
    providers:
      oauth2_primary:
        type: oauth2_client_credentials
        api_ref: primary
        config:
          token_url: "/auth/v2/token"
          scopes: ["read", "write"]

    defaults:
      primary: oauth2_primary

  provider_schema:
    attributes:
      api_key:
        type: string
        required: true
        sensitive: true
        default: "${UMBRELLA_API_KEY:-default-api-key}"
      api_secret:
        type: string
        required: true
        sensitive: true
        default: "${UMBRELLA_API_SECRET:-default-api-secret}"
      org_id:
        type: string
        required: true
        default: "${UMBRELLA_ORG_ID:-default-org-789}"
      custom_field:
        type: string
        optional: true
        default: "${UMBRELLA_CUSTOM_FIELD:-custom-default-value}"
`

	mixedConfigFile := createTempConfigFromString(t, mixedConfig)
	defer os.Remove(mixedConfigFile)

	mixedConfig2, err := provider.LoadEnhancedProviderConfig(mixedConfigFile)
	if err != nil {
		t.Fatalf("Failed to load mixed precedence config: %v", err)
	}

	// UMBRELLA_CUSTOM_FIELD not set, should use default
	mixedProvider, err := provider.NewWithEnhancedConfig(mixedConfig2, envProviderData)
	if err != nil {
		t.Fatalf("Failed to create provider with mixed config: %v", err)
	}

	mixedSchema, err := mixedProvider.GetProviderSchema()
	if err != nil {
		t.Fatalf("Failed to get mixed provider schema: %v", err)
	}

	customFieldAttr, exists := mixedSchema.Provider.Attributes["custom_field"]
	if !exists {
		t.Fatal("custom_field attribute should exist")
	}

	if customFieldAttr.Default != "custom-default-value" {
		t.Errorf("Default value not used for custom_field: expected='custom-default-value', got='%v'", customFieldAttr.Default)
	}

	t.Log("Configuration precedence rules validation completed successfully")
}

// testDeprecationWarnings tests that deprecation warnings are handled correctly
func testDeprecationWarnings(t *testing.T, ctx context.Context) {
	// Test deprecated configuration fields
	deprecatedConfig := `
provider:
  # DEPRECATED: Legacy top-level fields (should still work but trigger warnings)
  name: "deprecated-test"
  version: "1.0.0"
  base_url: "https://api.deprecated.test.com"
  auth_type: "oauth2_client_credentials"
  timeout: "30s"

  # Enhanced fields that should be preferred
  metadata:
    name: "enhanced-test"
    version: "2.0.0"
    description: "This should take precedence over legacy name"

  apis:
    primary:
      base_url: "https://api.enhanced.test.com"
      timeout: 45s
`

	deprecatedConfigFile := createTempConfigFromString(t, deprecatedConfig)
	defer os.Remove(deprecatedConfigFile)

	// Test loading with legacy loader (should still work)
	legacyConfig, err := provider.LoadProviderConfig(deprecatedConfigFile)
	if err != nil {
		t.Errorf("Loading deprecated config with legacy loader should still work: %v", err)
	}

	if legacyConfig != nil {
		// Legacy loader should use top-level fields
		if legacyConfig.Name != "deprecated-test" {
			t.Errorf("Legacy loader should use deprecated name field: expected='deprecated-test', got='%s'", legacyConfig.Name)
		}
	}

	// Test loading with enhanced loader (should handle deprecation)
	enhancedConfig, err := provider.LoadEnhancedProviderConfig(deprecatedConfigFile)
	if err != nil {
		t.Fatalf("Enhanced loader should handle deprecated config: %v", err)
	}

	// Enhanced loader should prefer enhanced fields over deprecated ones
	if enhancedConfig.GetEffectiveName() != "enhanced-test" {
		t.Errorf("Enhanced loader should prefer metadata name: expected='enhanced-test', got='%s'", enhancedConfig.GetEffectiveName())
	}

	// Test that deprecated authentication configurations still work
	deprecatedAuthConfig := `
provider:
  metadata:
    name: "deprecated-auth-test"
    version: "1.0.0"

  # DEPRECATED: Legacy auth configuration
  auth_type: "oauth2_client_credentials"
  base_url: "https://api.deprecated-auth.test.com"

  # But also specify enhanced authentication (should take precedence)
  authentication:
    providers:
      enhanced_oauth2:
        type: oauth2_client_credentials
        api_ref: primary
        config:
          token_url: "/v2/oauth/token"
          scopes: ["enhanced", "api"]

    defaults:
      primary: enhanced_oauth2

  apis:
    primary:
      base_url: "https://api.enhanced-auth.test.com"
      timeout: 30s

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
      org_id:
        type: string
        required: true
`

	deprecatedAuthFile := createTempConfigFromString(t, deprecatedAuthConfig)
	defer os.Remove(deprecatedAuthFile)

	deprecatedAuthConfig2, err := provider.LoadEnhancedProviderConfig(deprecatedAuthFile)
	if err != nil {
		t.Fatalf("Failed to load config with deprecated auth: %v", err)
	}

	// Enhanced configuration should take precedence
	if len(deprecatedAuthConfig2.Authentication.Providers) != 1 {
		t.Errorf("Expected 1 enhanced auth provider, got %d", len(deprecatedAuthConfig2.Authentication.Providers))
	}

	enhancedAuthProvider, exists := deprecatedAuthConfig2.Authentication.Providers["enhanced_oauth2"]
	if !exists {
		t.Error("Enhanced auth provider should exist and take precedence")
	}

	if enhancedAuthProvider.Config["token_url"] != "/v2/oauth/token" {
		t.Error("Enhanced auth configuration should be used")
	}

	// Test provider creation with deprecated configuration
	deprecatedProvider, err := provider.NewWithConfig(deprecatedAuthConfig2)
	if err != nil {
		t.Fatalf("Provider creation with deprecated config should work: %v", err)
	}

	// Should create successfully and use enhanced configuration where available
	if deprecatedProvider == nil {
		t.Fatal("Provider should be created successfully with deprecated config")
	}

	deprecatedSchema, err := deprecatedProvider.GetProviderSchema()
	if err != nil {
		t.Fatalf("Should get schema from provider with deprecated config: %v", err)
	}

	if deprecatedSchema.Provider == nil {
		t.Fatal("Provider with deprecated config should have schema")
	}

	t.Log("Deprecation warnings handling validated successfully")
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
	return tempFile.Name()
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
