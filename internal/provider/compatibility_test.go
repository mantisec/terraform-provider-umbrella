package provider

import (
	"os"
	"testing"
)

// TestExistingProviderYamlCompatibility tests that the existing provider.yaml loads correctly
func TestExistingProviderYamlCompatibility(t *testing.T) {
	// Test loading the actual provider.yaml file from the project
	config, err := LoadProviderConfig("../../configs/provider.yaml")
	if err != nil {
		t.Fatalf("Failed to load existing provider.yaml: %v", err)
	}

	// Verify basic properties are loaded correctly
	if config.Name != "restapi" {
		t.Errorf("Expected name 'restapi', got '%s'", config.Name)
	}

	if config.Version != "1.0.0" {
		t.Errorf("Expected version '1.0.0', got '%s'", config.Version)
	}

	if config.Description != "Generic REST API Provider for Terraform" {
		t.Errorf("Expected description 'Generic REST API Provider for Terraform', got '%s'", config.Description)
	}

	// Verify it's correctly identified as legacy (not enhanced)
	if config.IsEnhanced() {
		t.Error("Existing provider.yaml should not be identified as enhanced format")
	}

	// Verify API configuration can be extracted for backward compatibility
	apiConfig := config.GetPrimaryAPIConfig()
	if apiConfig == nil {
		t.Fatal("Expected to be able to extract API config from legacy format")
	}

	if apiConfig.BaseURL == "" {
		t.Error("Expected base URL to be extracted from legacy format")
	}

	// Test schema generation for legacy format
	generator := NewSchemaGenerator(config)
	schema, err := generator.GenerateProviderSchema()
	if err != nil {
		t.Fatalf("Failed to generate schema for legacy config: %v", err)
	}

	// Verify legacy schema has expected attributes
	expectedAttrs := []string{"api_key", "api_secret", "org_id", "base_url"}
	for _, attr := range expectedAttrs {
		if _, exists := schema.Attributes[attr]; !exists {
			t.Errorf("Expected legacy attribute '%s' in generated schema", attr)
		}
	}

	if schema.Description != config.Description {
		t.Errorf("Expected schema description '%s', got '%s'", config.Description, schema.Description)
	}
}

// TestEnhancedConfigurationExample tests a full enhanced configuration example
func TestEnhancedConfigurationExample(t *testing.T) {
	// Set up test environment variables
	os.Setenv("RESTAPI_CLIENT_ID", "test-client-123")
	os.Setenv("RESTAPI_CLIENT_SECRET", "test-secret-456")
	os.Setenv("RESTAPI_PRIMARY_ORG_ID", "org-test-789")
	os.Setenv("RESTAPI_BASE_URL", "https://api.test-enhanced.com")
	defer func() {
		os.Unsetenv("RESTAPI_CLIENT_ID")
		os.Unsetenv("RESTAPI_CLIENT_SECRET")
		os.Unsetenv("RESTAPI_PRIMARY_ORG_ID")
		os.Unsetenv("RESTAPI_BASE_URL")
	}()

	enhancedConfigYAML := `
provider:
  metadata:
    name: "enhanced-restapi"
    version: "2.0.0"
    description: "Enhanced REST API Provider with flexible configuration"
    namespace: "terraform-providers"

  # Multi-API Support
  apis:
    primary:
      base_url: "${RESTAPI_BASE_URL}"
      timeout: 45s
      retry_policy:
        max_attempts: 5
        initial_delay: 2s
        max_delay: 60s
        backoff_multiplier: 2.0
      default_headers:
        Accept: "application/json"
        User-Agent: "enhanced-provider/2.0.0"

    management:
      base_url: "${RESTAPI_BASE_URL:https://mgmt.api.umbrella.com}"
      timeout: 60s

  # Flexible Authentication
  authentication:
    providers:
      oauth2_primary:
        type: oauth2_client_credentials
        api_ref: primary
        timeout: 30s
        config:
          token_url: "/auth/v2/token"
          scopes: ["read", "write"]
          audience: "https://api.umbrella.com"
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

  # Dynamic Provider Schema
  provider_schema:
    attributes:
      client_id:
        type: string
        required: true
        sensitive: true
        description: "OAuth2 Client ID for authentication"
        env_var: "RESTAPI_CLIENT_ID"
        validation:
          min_length: 10
          max_length: 100

      client_secret:
        type: string
        required: true
        sensitive: true
        description: "OAuth2 Client Secret for authentication"
        env_var: "RESTAPI_CLIENT_SECRET"
        validation:
          min_length: 20

      primary_org_id:
        type: string
        required: true
        description: "Primary Organization ID"
        env_var: "RESTAPI_PRIMARY_ORG_ID"
        validation:
          pattern: "^org-[a-zA-Z0-9]+$"

      secondary_org_id:
        type: string
        optional: true
        description: "Secondary Organization ID for multi-tenant operations"
        env_var: "RESTAPI_SECONDARY_ORG_ID"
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
        description: "Number of retry attempts for failed requests"
        validation:
          min: 0
          max: 10

      debug_mode:
        type: bool
        optional: true
        default: false
        description: "Enable debug logging and verbose output"

  # Global Configuration
  global:
    default_headers:
      User-Agent: "terraform-provider-${PROVIDER_NAME}/${PROVIDER_VERSION}"
      Accept: "application/json"
      Content-Type: "application/json"

  # Environment Variable Configuration
  environment:
    variable_prefix: "RESTAPI_"
    allow_override: true
    required_vars:
      - "RESTAPI_CLIENT_ID"
      - "RESTAPI_CLIENT_SECRET"
      - "RESTAPI_PRIMARY_ORG_ID"
    interpolation:
      enabled: true
      syntax: "${VAR_NAME}"
      default_syntax: "${VAR_NAME:default}"

  # Resource Discovery
  resources:
    discovery:
      methods:
        - type: directory
          path: "${CONFIG_DIR:./configs}/resources"
          recursive: true
        - type: explicit
          files:
            - "configs/resources/tunnel.yaml"
    builtin:
      - tunnel
      - policy
`

	// Write enhanced config to temporary file
	tmpfile, err := os.CreateTemp("", "enhanced-*.yaml")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpfile.Name())

	if _, err := tmpfile.Write([]byte(enhancedConfigYAML)); err != nil {
		t.Fatal(err)
	}
	if err := tmpfile.Close(); err != nil {
		t.Fatal(err)
	}

	// Load the enhanced configuration
	config, err := LoadEnhancedProviderConfig(tmpfile.Name())
	if err != nil {
		t.Fatalf("Failed to load enhanced configuration: %v", err)
	}

	// Verify enhanced configuration features
	if !config.IsEnhanced() {
		t.Error("Configuration should be identified as enhanced")
	}

	// Verify metadata
	if config.Metadata.Name != "enhanced-restapi" {
		t.Errorf("Expected metadata name 'enhanced-restapi', got '%s'", config.Metadata.Name)
	}

	if config.Metadata.Namespace != "terraform-providers" {
		t.Errorf("Expected namespace 'terraform-providers', got '%s'", config.Metadata.Namespace)
	}

	// Verify API configuration
	if len(config.APIs) != 2 {
		t.Errorf("Expected 2 API configurations, got %d", len(config.APIs))
	}

	primaryAPI, exists := config.APIs["primary"]
	if !exists {
		t.Fatal("Expected primary API configuration")
	}

	// Verify environment variable interpolation worked
	if primaryAPI.BaseURL != "https://api.test-enhanced.com" {
		t.Errorf("Expected interpolated base URL 'https://api.test-enhanced.com', got '%s'", primaryAPI.BaseURL)
	}

	// Verify authentication configuration
	if len(config.Authentication.Providers) != 2 {
		t.Errorf("Expected 2 authentication providers, got %d", len(config.Authentication.Providers))
	}

	oauth2Provider, exists := config.Authentication.Providers["oauth2_primary"]
	if !exists {
		t.Fatal("Expected oauth2_primary authentication provider")
	}

	if oauth2Provider.Type != "oauth2_client_credentials" {
		t.Errorf("Expected oauth2_client_credentials type, got '%s'", oauth2Provider.Type)
	}

	// Verify provider schema
	if config.ProviderSchema == nil {
		t.Fatal("Expected provider schema configuration")
	}

	if len(config.ProviderSchema.Attributes) != 7 {
		t.Errorf("Expected 7 provider schema attributes, got %d", len(config.ProviderSchema.Attributes))
	}

	// Test schema generation
	generator := NewSchemaGenerator(config)
	schema, err := generator.GenerateProviderSchema()
	if err != nil {
		t.Fatalf("Failed to generate schema: %v", err)
	}

	if len(schema.Attributes) != 7 {
		t.Errorf("Expected 7 generated schema attributes, got %d", len(schema.Attributes))
	}

	// Verify environment configuration
	if config.Environment == nil {
		t.Fatal("Expected environment configuration")
	}

	if config.Environment.VariablePrefix != "RESTAPI_" {
		t.Errorf("Expected prefix 'RESTAPI_', got '%s'", config.Environment.VariablePrefix)
	}

	if len(config.Environment.RequiredVars) != 3 {
		t.Errorf("Expected 3 required variables, got %d", len(config.Environment.RequiredVars))
	}

	// Verify resource discovery configuration
	if config.Resources == nil || config.Resources.Discovery == nil {
		t.Fatal("Expected resource discovery configuration")
	}

	if len(config.Resources.Discovery.Methods) != 2 {
		t.Errorf("Expected 2 discovery methods, got %d", len(config.Resources.Discovery.Methods))
	}
}

// TestMigrationScenario tests a scenario where legacy config is gradually migrated to enhanced
func TestMigrationScenario(t *testing.T) {
	// This test simulates a gradual migration from legacy to enhanced configuration
	// by testing that enhanced configuration can co-exist with legacy fields

	mixedConfigYAML := `
provider:
  # Legacy fields (for backward compatibility)
  name: "mixed-provider"
  version: "1.5.0"
  description: "Mixed legacy and enhanced provider"
  base_url: "https://api.legacy.com"
  timeout: "30s"
  auth_type: "oauth2_client_credentials"
  default_headers:
    User-Agent: "mixed-provider/1.5.0"

  # Enhanced fields (new capabilities)
  metadata:
    namespace: "terraform-providers"

  environment:
    variable_prefix: "MIXED_"
    interpolation:
      enabled: true

  provider_schema:
    attributes:
      client_id:
        type: string
        required: true
        sensitive: true
        description: "Client ID"
        env_var: "MIXED_CLIENT_ID"
`

	tmpfile, err := os.CreateTemp("", "mixed-*.yaml")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpfile.Name())

	if _, err := tmpfile.Write([]byte(mixedConfigYAML)); err != nil {
		t.Fatal(err)
	}
	if err := tmpfile.Close(); err != nil {
		t.Fatal(err)
	}

	config, err := LoadProviderConfig(tmpfile.Name())
	if err != nil {
		t.Fatalf("Failed to load mixed configuration: %v", err)
	}

	// Verify that enhanced features are detected
	if !config.IsEnhanced() {
		t.Error("Mixed configuration should be identified as enhanced")
	}

	// Verify legacy fields still work
	if config.Name != "mixed-provider" {
		t.Errorf("Expected name 'mixed-provider', got '%s'", config.Name)
	}

	if config.GetEffectiveName() != "mixed-provider" {
		t.Errorf("Expected effective name 'mixed-provider', got '%s'", config.GetEffectiveName())
	}

	// Verify enhanced fields work
	if config.Metadata.Namespace != "terraform-providers" {
		t.Errorf("Expected namespace 'terraform-providers', got '%s'", config.Metadata.Namespace)
	}

	// Verify provider schema exists
	if config.ProviderSchema == nil {
		t.Fatal("Expected provider schema")
	}

	clientIDAttr, exists := config.ProviderSchema.Attributes["client_id"]
	if !exists {
		t.Fatal("Expected client_id attribute in provider schema")
	}

	if clientIDAttr.EnvVar != "MIXED_CLIENT_ID" {
		t.Errorf("Expected env_var 'MIXED_CLIENT_ID', got '%s'", clientIDAttr.EnvVar)
	}
}
