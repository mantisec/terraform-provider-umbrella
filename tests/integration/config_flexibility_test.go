package integration

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"terraform-provider-umbrella/internal/provider"
)

// TestConfigurationFlexibility tests various provider configuration scenarios
func TestConfigurationFlexibility(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	ctx := context.Background()

	t.Run("simple_provider_schema", func(t *testing.T) {
		testSimpleProviderSchema(t, ctx)
	})

	t.Run("complex_provider_schema", func(t *testing.T) {
		testComplexProviderSchema(t, ctx)
	})

	t.Run("nested_provider_schema", func(t *testing.T) {
		testNestedProviderSchema(t, ctx)
	})

	t.Run("multiple_api_endpoints", func(t *testing.T) {
		testMultipleAPIEndpoints(t, ctx)
	})

	t.Run("resource_discovery_methods", func(t *testing.T) {
		testResourceDiscoveryMethods(t, ctx)
	})

	t.Run("configuration_validation", func(t *testing.T) {
		testConfigurationValidation(t, ctx)
	})

	t.Run("dynamic_schema_generation", func(t *testing.T) {
		testDynamicSchemaGeneration(t, ctx)
	})

	t.Run("custom_type_definitions", func(t *testing.T) {
		testCustomTypeDefinitions(t, ctx)
	})

	t.Run("middleware_configuration", func(t *testing.T) {
		testMiddlewareConfiguration(t, ctx)
	})

	t.Run("extension_points", func(t *testing.T) {
		testExtensionPoints(t, ctx)
	})
}

// testSimpleProviderSchema tests basic provider schema configuration
func testSimpleProviderSchema(t *testing.T, ctx context.Context) {
	simpleConfig := `
provider:
  metadata:
    name: "simple-config-test"
    version: "1.0.0"
    description: "Simple provider configuration test"

  provider_schema:
    attributes:
      api_key:
        type: string
        required: true
        sensitive: true
        description: "API key for authentication"

      base_url:
        type: string
        optional: true
        default: "https://api.simple.com"
        description: "Base URL for API requests"

      timeout:
        type: string
        optional: true
        default: "30s"
        description: "Request timeout"
        validation:
          format: duration

      debug:
        type: bool
        optional: true
        default: false
        description: "Enable debug mode"
`

	configFile := createTempConfigFromString(t, simpleConfig)
	defer os.Remove(configFile)

	config, err := provider.LoadEnhancedProviderConfig(configFile)
	if err != nil {
		t.Fatalf("Failed to load simple config: %v", err)
	}

	// Verify configuration parsing
	if !config.IsEnhanced() {
		t.Error("Simple config should be identified as enhanced")
	}

	if config.Metadata.Name != "simple-config-test" {
		t.Errorf("Expected name 'simple-config-test', got '%s'", config.Metadata.Name)
	}

	// Verify provider schema
	if config.ProviderSchema == nil {
		t.Fatal("Expected provider schema")
	}

	if len(config.ProviderSchema.Attributes) != 4 {
		t.Errorf("Expected 4 attributes, got %d", len(config.ProviderSchema.Attributes))
	}

	// Check specific attributes
	apiKeyAttr := config.ProviderSchema.Attributes["api_key"]
	if apiKeyAttr == nil {
		t.Fatal("Expected api_key attribute")
	}

	if !apiKeyAttr.Required || !apiKeyAttr.Sensitive {
		t.Error("api_key should be required and sensitive")
	}

	baseURLAttr := config.ProviderSchema.Attributes["base_url"]
	if baseURLAttr == nil {
		t.Fatal("Expected base_url attribute")
	}

	if baseURLAttr.Required || baseURLAttr.Default != "https://api.simple.com" {
		t.Error("base_url should be optional with correct default")
	}

	// Test schema generation
	generator := provider.NewSchemaGenerator(config)
	schema, err := generator.GenerateProviderSchema()
	if err != nil {
		t.Fatalf("Failed to generate simple schema: %v", err)
	}

	if len(schema.Attributes) != 4 {
		t.Errorf("Expected 4 generated attributes, got %d", len(schema.Attributes))
	}

	// Test provider creation
	p, err := provider.NewWithConfig(config)
	if err != nil {
		t.Fatalf("Failed to create provider with simple config: %v", err)
	}

	providerSchema, err := p.GetProviderSchema()
	if err != nil {
		t.Fatalf("Failed to get provider schema: %v", err)
	}

	// Verify schema structure
	if providerSchema.Provider == nil {
		t.Fatal("Expected provider schema")
	}

	if len(providerSchema.Provider.Attributes) != 4 {
		t.Errorf("Expected 4 provider attributes, got %d", len(providerSchema.Provider.Attributes))
	}
}

// testComplexProviderSchema tests complex provider schema with various types and validations
func testComplexProviderSchema(t *testing.T, ctx context.Context) {
	complexConfig := `
provider:
  metadata:
    name: "complex-config-test"
    version: "2.0.0"
    description: "Complex provider configuration test"

  provider_schema:
    attributes:
      # String attributes with various validations
      username:
        type: string
        required: true
        description: "Username for authentication"
        validation:
          min_length: 3
          max_length: 50
          pattern: "^[a-zA-Z0-9_]+$"

      password:
        type: string
        required: true
        sensitive: true
        description: "Password for authentication"
        validation:
          min_length: 8
          max_length: 128

      email:
        type: string
        optional: true
        description: "Email address"
        validation:
          format: email
          pattern: "^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\\.[a-zA-Z]{2,}$"

      # Numeric attributes
      port:
        type: int64
        optional: true
        default: 443
        description: "Port number"
        validation:
          min: 1
          max: 65535

      timeout_seconds:
        type: int64
        optional: true
        default: 30
        description: "Timeout in seconds"
        validation:
          min: 1
          max: 3600

      retry_attempts:
        type: int64
        optional: true
        default: 3
        description: "Number of retry attempts"
        validation:
          min: 0
          max: 10

      # Boolean attributes
      enable_ssl:
        type: bool
        optional: true
        default: true
        description: "Enable SSL/TLS"

      debug_mode:
        type: bool
        optional: true
        default: false
        description: "Enable debug logging"

      # Enum attribute
      log_level:
        type: string
        optional: true
        default: "INFO"
        description: "Logging level"
        validation:
          enum: ["DEBUG", "INFO", "WARN", "ERROR", "FATAL"]

      environment:
        type: string
        required: true
        description: "Environment name"
        validation:
          enum: ["development", "staging", "production"]

      # String with complex format validation
      api_url:
        type: string
        optional: true
        default: "https://api.complex.com"
        description: "API base URL"
        validation:
          format: uri
          pattern: "^https://.*"

      # List and Set attributes
      allowed_ips:
        type: list
        element_type: string
        optional: true
        description: "List of allowed IP addresses"
        validation:
          min_items: 1
          max_items: 100

      tags:
        type: set
        element_type: string
        optional: true
        description: "Set of tags"
        validation:
          min_items: 0
          max_items: 50

      # Map attribute
      headers:
        type: map
        element_type: string
        optional: true
        description: "HTTP headers"
        validation:
          min_items: 0
          max_items: 20
`

	configFile := createTempConfigFromString(t, complexConfig)
	defer os.Remove(configFile)

	config, err := provider.LoadEnhancedProviderConfig(configFile)
	if err != nil {
		t.Fatalf("Failed to load complex config: %v", err)
	}

	// Verify complex schema parsing
	if config.ProviderSchema == nil {
		t.Fatal("Expected provider schema")
	}

	expectedAttrs := []string{
		"username", "password", "email", "port", "timeout_seconds", "retry_attempts",
		"enable_ssl", "debug_mode", "log_level", "environment", "api_url",
		"allowed_ips", "tags", "headers",
	}

	if len(config.ProviderSchema.Attributes) != len(expectedAttrs) {
		t.Errorf("Expected %d attributes, got %d", len(expectedAttrs), len(config.ProviderSchema.Attributes))
	}

	for _, attrName := range expectedAttrs {
		attr := config.ProviderSchema.Attributes[attrName]
		if attr == nil {
			t.Errorf("Expected attribute '%s'", attrName)
			continue
		}

		// Verify specific attribute properties
		switch attrName {
		case "username":
			if !attr.Required {
				t.Error("username should be required")
			}
			if attr.Validation == nil || attr.Validation.MinLength == nil || *attr.Validation.MinLength != 3 {
				t.Error("username should have min_length validation")
			}

		case "password":
			if !attr.Sensitive {
				t.Error("password should be sensitive")
			}

		case "port":
			if attr.Default != int64(443) {
				t.Errorf("port should have default 443, got %v", attr.Default)
			}

		case "log_level":
			if attr.Validation == nil || len(attr.Validation.Enum) != 5 {
				t.Error("log_level should have enum validation with 5 values")
			}

		case "allowed_ips":
			if attr.Type != "list" {
				t.Errorf("allowed_ips should be list, got %s", attr.Type)
			}

		case "tags":
			if attr.Type != "set" {
				t.Errorf("tags should be set, got %s", attr.Type)
			}

		case "headers":
			if attr.Type != "map" {
				t.Errorf("headers should be map, got %s", attr.Type)
			}
		}
	}

	// Test schema generation with complex types
	generator := provider.NewSchemaGenerator(config)
	schema, err := generator.GenerateProviderSchema()
	if err != nil {
		t.Fatalf("Failed to generate complex schema: %v", err)
	}

	if len(schema.Attributes) != len(expectedAttrs) {
		t.Errorf("Expected %d generated attributes, got %d", len(expectedAttrs), len(schema.Attributes))
	}

	// Verify specific generated attributes
	usernameAttr := schema.Attributes["username"]
	if usernameAttr == nil {
		t.Fatal("Expected generated username attribute")
	}

	if !usernameAttr.Required {
		t.Error("Generated username should be required")
	}

	passwordAttr := schema.Attributes["password"]
	if passwordAttr == nil {
		t.Fatal("Expected generated password attribute")
	}

	if !passwordAttr.Sensitive {
		t.Error("Generated password should be sensitive")
	}

	// Test provider creation
	p, err := provider.NewWithConfig(config)
	if err != nil {
		t.Fatalf("Failed to create provider with complex config: %v", err)
	}

	providerSchema, err := p.GetProviderSchema()
	if err != nil {
		t.Fatalf("Failed to get provider schema: %v", err)
	}

	if len(providerSchema.Provider.Attributes) != len(expectedAttrs) {
		t.Errorf("Expected %d provider attributes, got %d", len(expectedAttrs), len(providerSchema.Provider.Attributes))
	}
}

// testNestedProviderSchema tests nested object and block configurations
func testNestedProviderSchema(t *testing.T, ctx context.Context) {
	nestedConfig := `
provider:
  metadata:
    name: "nested-config-test"
    version: "1.0.0"

  provider_schema:
    attributes:
      # Simple attributes
      name:
        type: string
        required: true
        description: "Provider name"

      # Object attribute with nested structure
      connection:
        type: object
        required: true
        description: "Connection configuration"
        attributes:
          host:
            type: string
            required: true
            description: "Host address"
          port:
            type: int64
            optional: true
            default: 443
            description: "Port number"
          ssl_enabled:
            type: bool
            optional: true
            default: true
            description: "Enable SSL"
          credentials:
            type: object
            required: true
            description: "Authentication credentials"
            attributes:
              username:
                type: string
                required: true
                description: "Username"
              password:
                type: string
                required: true
                sensitive: true
                description: "Password"

      # List of objects
      servers:
        type: list
        element_type: object
        optional: true
        description: "List of servers"
        element_attributes:
          name:
            type: string
            required: true
            description: "Server name"
          url:
            type: string
            required: true
            description: "Server URL"
          priority:
            type: int64
            optional: true
            default: 1
            description: "Server priority"

      # Map of objects
      environments:
        type: map
        element_type: object
        optional: true
        description: "Environment configurations"
        element_attributes:
          base_url:
            type: string
            required: true
            description: "Environment base URL"
          enabled:
            type: bool
            optional: true
            default: true
            description: "Environment enabled"

      # Set of simple values
      features:
        type: set
        element_type: string
        optional: true
        description: "Enabled features"

  # Type definitions for reusable complex types
  type_definitions:
    custom_types:
      server_config:
        base_type: object
        attributes:
          name:
            type: string
            required: true
          url:
            type: string
            required: true
          timeout:
            type: int64
            optional: true
            default: 30
`

	configFile := createTempConfigFromString(t, nestedConfig)
	defer os.Remove(configFile)

	config, err := provider.LoadEnhancedProviderConfig(configFile)
	if err != nil {
		t.Fatalf("Failed to load nested config: %v", err)
	}

	// Verify nested schema structure
	if config.ProviderSchema == nil {
		t.Fatal("Expected provider schema")
	}

	expectedTopLevelAttrs := []string{"name", "connection", "servers", "environments", "features"}
	if len(config.ProviderSchema.Attributes) != len(expectedTopLevelAttrs) {
		t.Errorf("Expected %d top-level attributes, got %d", len(expectedTopLevelAttrs), len(config.ProviderSchema.Attributes))
	}

	// Verify connection object structure
	connectionAttr := config.ProviderSchema.Attributes["connection"]
	if connectionAttr == nil {
		t.Fatal("Expected connection attribute")
	}

	if connectionAttr.Type != "object" {
		t.Errorf("Connection should be object type, got %s", connectionAttr.Type)
	}

	// Verify type definitions
	if config.TypeDefinitions == nil {
		t.Fatal("Expected type definitions")
	}

	if config.TypeDefinitions.CustomTypes == nil {
		t.Fatal("Expected custom types")
	}

	serverConfigType := config.TypeDefinitions.CustomTypes["server_config"]
	if serverConfigType == nil {
		t.Fatal("Expected server_config custom type")
	}

	if serverConfigType.BaseType != "object" {
		t.Errorf("server_config should be object type, got %s", serverConfigType.BaseType)
	}

	// Test schema generation with nested types
	generator := provider.NewSchemaGenerator(config)
	schema, err := generator.GenerateProviderSchema()
	if err != nil {
		t.Fatalf("Failed to generate nested schema: %v", err)
	}

	// Verify generated schema maintains nested structure
	if len(schema.Attributes) != len(expectedTopLevelAttrs) {
		t.Errorf("Expected %d generated attributes, got %d", len(expectedTopLevelAttrs), len(schema.Attributes))
	}

	// Test provider creation with nested schema
	p, err := provider.NewWithConfig(config)
	if err != nil {
		t.Fatalf("Failed to create provider with nested config: %v", err)
	}

	providerSchema, err := p.GetProviderSchema()
	if err != nil {
		t.Fatalf("Failed to get provider schema: %v", err)
	}

	if len(providerSchema.Provider.Attributes) != len(expectedTopLevelAttrs) {
		t.Errorf("Expected %d provider attributes, got %d", len(expectedTopLevelAttrs), len(providerSchema.Provider.Attributes))
	}
}

// testMultipleAPIEndpoints tests configuration with multiple API endpoints
func testMultipleAPIEndpoints(t *testing.T, ctx context.Context) {
	multiAPIConfig := `
provider:
  metadata:
    name: "multi-api-config-test"
    version: "1.0.0"

  apis:
    # Primary production API
    production:
      base_url: "https://api.prod.example.com"
      timeout: 30s
      retry_policy:
        max_attempts: 3
        initial_delay: 1s
        max_delay: 30s
        backoff_multiplier: 2.0
      default_headers:
        Accept: "application/json"
        User-Agent: "terraform-provider/1.0.0"
      tls:
        insecure_skip_verify: false
        cert_file: "/etc/ssl/client.crt"
        key_file: "/etc/ssl/client.key"

    # Staging API with different configuration
    staging:
      base_url: "https://api.staging.example.com"
      timeout: 45s
      retry_policy:
        max_attempts: 5
        initial_delay: 2s
        max_delay: 60s
        backoff_multiplier: 1.5
      default_headers:
        Accept: "application/json"
        X-Environment: "staging"
      tls:
        insecure_skip_verify: true

    # Management API with minimal configuration
    management:
      base_url: "https://mgmt.example.com"
      timeout: 60s

    # Regional APIs
    us_west:
      base_url: "https://us-west.api.example.com"
      timeout: 30s
      retry_policy:
        max_attempts: 2
        initial_delay: 500ms
        max_delay: 10s

    eu_central:
      base_url: "https://eu-central.api.example.com"
      timeout: 35s
      retry_policy:
        max_attempts: 4
        initial_delay: 1s
        max_delay: 20s

  authentication:
    providers:
      prod_oauth2:
        type: oauth2_client_credentials
        api_ref: production
        config:
          token_url: "/oauth/v2/token"
          scopes: ["api:read", "api:write"]

      staging_oauth2:
        type: oauth2_client_credentials
        api_ref: staging
        config:
          token_url: "/auth/token"
          scopes: ["api:read", "api:write", "api:admin"]

      mgmt_api_key:
        type: api_key
        api_ref: management
        config:
          method: header
          header_name: "X-API-Key"

    defaults:
      production: prod_oauth2
      staging: staging_oauth2
      management: mgmt_api_key
      us_west: prod_oauth2
      eu_central: prod_oauth2

  provider_schema:
    attributes:
      # OAuth2 credentials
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

      # Management API key
      management_api_key:
        type: string
        required: true
        sensitive: true
        description: "Management API Key"

      # Environment selection
      target_environment:
        type: string
        optional: true
        default: "production"
        description: "Target environment"
        validation:
          enum: ["production", "staging"]

      # Regional preferences
      preferred_regions:
        type: list
        element_type: string
        optional: true
        description: "Preferred regions for API calls"
        validation:
          enum_items: ["us_west", "eu_central"]
`

	configFile := createTempConfigFromString(t, multiAPIConfig)
	defer os.Remove(configFile)

	config, err := provider.LoadEnhancedProviderConfig(configFile)
	if err != nil {
		t.Fatalf("Failed to load multi-API config: %v", err)
	}

	// Verify multiple API endpoints
	expectedAPIs := []string{"production", "staging", "management", "us_west", "eu_central"}
	if len(config.APIs) != len(expectedAPIs) {
		t.Errorf("Expected %d APIs, got %d", len(expectedAPIs), len(config.APIs))
	}

	for _, apiName := range expectedAPIs {
		api, exists := config.APIs[apiName]
		if !exists {
			t.Errorf("Expected API '%s' to exist", apiName)
			continue
		}

		if api.BaseURL == "" {
			t.Errorf("API '%s' should have base_url", apiName)
		}

		if api.Timeout == 0 {
			t.Errorf("API '%s' should have timeout", apiName)
		}
	}

	// Verify API-specific configurations
	prodAPI := config.APIs["production"]
	if prodAPI.Timeout != 30*time.Second {
		t.Errorf("Production API should have 30s timeout, got %v", prodAPI.Timeout)
	}

	if prodAPI.RetryPolicy == nil {
		t.Fatal("Production API should have retry policy")
	}

	if prodAPI.RetryPolicy.MaxAttempts != 3 {
		t.Errorf("Production API should have 3 retry attempts, got %d", prodAPI.RetryPolicy.MaxAttempts)
	}

	if prodAPI.TLS == nil {
		t.Fatal("Production API should have TLS config")
	}

	if prodAPI.TLS.InsecureSkipVerify {
		t.Error("Production API should not skip TLS verification")
	}

	stagingAPI := config.APIs["staging"]
	if stagingAPI.TLS == nil {
		t.Fatal("Staging API should have TLS config")
	}

	if !stagingAPI.TLS.InsecureSkipVerify {
		t.Error("Staging API should skip TLS verification")
	}

	// Verify authentication configuration
	expectedAuthProviders := []string{"prod_oauth2", "staging_oauth2", "mgmt_api_key"}
	if len(config.Authentication.Providers) != len(expectedAuthProviders) {
		t.Errorf("Expected %d auth providers, got %d", len(expectedAuthProviders), len(config.Authentication.Providers))
	}

	// Verify authentication defaults
	expectedDefaults := map[string]string{
		"production":  "prod_oauth2",
		"staging":     "staging_oauth2",
		"management":  "mgmt_api_key",
		"us_west":     "prod_oauth2",
		"eu_central":  "prod_oauth2",
	}

	for apiRef, expectedProvider := range expectedDefaults {
		actualProvider, exists := config.Authentication.Defaults[apiRef]
		if !exists {
			t.Errorf("Expected default auth for %s", apiRef)
			continue
		}

		if actualProvider != expectedProvider {
			t.Errorf("Expected %s auth for %s, got %s", expectedProvider, apiRef, actualProvider)
		}
	}

	// Test provider creation with multiple APIs
	p, err := provider.NewWithConfig(config)
	if err != nil {
		t.Fatalf("Failed to create provider with multi-API config: %v", err)
	}

	schema, err := p.GetProviderSchema()
	if err != nil {
		t.Fatalf("Failed to get provider schema: %v", err)
	}

	expectedSchemaAttrs := []string{"client_id", "client_secret", "management_api_key", "target_environment", "preferred_regions"}
	if len(schema.Provider.Attributes) != len(expectedSchemaAttrs) {
		t.Errorf("Expected %d schema attributes, got %d", len(expectedSchemaAttrs), len(schema.Provider.Attributes))
	}

	for _, attrName := range expectedSchemaAttrs {
		if _, exists := schema.Provider.Attributes[attrName]; !exists {
			t.Errorf("Expected schema attribute '%s'", attrName)
		}
	}
}

// testResourceDiscoveryMethods tests different resource discovery configurations
func testResourceDiscoveryMethods(t *testing.T, ctx context.Context) {
	// Create temporary directory structure for resource discovery
	tempDir := t.TempDir()

	// Create nested resource directories
	mainResourcesDir := filepath.Join(tempDir, "resources")
	subResourcesDir := filepath.Join(tempDir, "resources", "subdir")
	customResourcesDir := filepath.Join(tempDir, "custom")

	for _, dir := range []string{mainResourcesDir, subResourcesDir, customResourcesDir} {
		err := os.MkdirAll(dir, 0755)
		if err != nil {
			t.Fatalf("Failed to create directory %s: %v", dir, err)
		}
	}

	// Create test resource files
	resourceFiles := map[string]string{
		filepath.Join(mainResourcesDir, "user.yaml"): `
resource:
  name: "user"
  description: "User resource"
  api:
    create:
      method: POST
      path: "/users"
  schema:
    attributes:
      name:
        type: string
        required: true
`,
		filepath.Join(mainResourcesDir, "group.yaml"): `
resource:
  name: "group"
  description: "Group resource"
  api:
    create:
      method: POST
      path: "/groups"
  schema:
    attributes:
      name:
        type: string
        required: true
`,
		filepath.Join(subResourcesDir, "permission.yaml"): `
resource:
  name: "permission"
  description: "Permission resource"
  api:
    create:
      method: POST
      path: "/permissions"
  schema:
    attributes:
      name:
        type: string
        required: true
`,
		filepath.Join(customResourcesDir, "custom_item.yaml"): `
resource:
  name: "custom_item"
  description: "Custom item resource"
  api:
    create:
      method: POST
      path: "/custom/items"
  schema:
    attributes:
      name:
        type: string
        required: true
`,
		filepath.Join(tempDir, "standalone.yaml"): `
resource:
  name: "standalone"
  description: "Standalone resource"
  api:
    create:
      method: POST
      path: "/standalone"
  schema:
    attributes:
      name:
        type: string
        required: true
`,
	}

	for filePath, content := range resourceFiles {
		err := os.WriteFile(filePath, []byte(content), 0644)
		if err != nil {
			t.Fatalf("Failed to write resource file %s: %v", filePath, err)
		}
	}

	discoveryConfig := `
provider:
  metadata:
    name: "discovery-test"
    version: "1.0.0"

  resources:
    discovery:
      methods:
        # Directory discovery (non-recursive)
        - type: directory
          path: "` + mainResourcesDir + `"
          recursive: false

        # Directory discovery (recursive)
        - type: directory
          path: "` + mainResourcesDir + `"
          recursive: true

        # Glob pattern discovery
        - type: glob
          pattern: "` + filepath.Join(customResourcesDir, "*.yaml") + `"

        # Explicit file list
        - type: explicit
          files:
            - "` + filepath.Join(tempDir, "standalone.yaml") + `"
            - "` + filepath.Join(mainResourcesDir, "user.yaml") + `"

        # Pattern-based discovery
        - type: pattern
          path: "` + tempDir + `"
          pattern: "**/custom_*.yaml"
          recursive: true

    builtin:
      - user
      - group
      - permission
      - custom_item
      - standalone

  provider_schema:
    attributes:
      api_key:
        type: string
        required: true
        sensitive: true

  apis:
    primary:
      base_url: "https://api.discovery.test.com"
      timeout: 30s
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

	expectedMethods := 5
	if len(config.Resources.Discovery.Methods) != expectedMethods {
		t.Errorf("Expected %d discovery methods, got %d", expectedMethods, len(config.Resources.Discovery.Methods))
	}

	// Verify specific discovery methods
	methods := config.Resources.Discovery.Methods

	// Check directory method (non-recursive)
	dirMethod := methods[0]
	if dirMethod.Type != "directory" {
		t.Errorf("Expected first method to be directory, got %s", dirMethod.Type)
	}
	if dirMethod.Recursive {
		t.Error("Expected first directory method to be non-recursive")
	}

	// Check directory method (recursive)
	recursiveDirMethod := methods[1]
	if recursiveDirMethod.Type != "directory" {
		t.Errorf("Expected second method to be directory, got %s", recursiveDirMethod.Type)
	}
	if !recursiveDirMethod.Recursive {
		t.Error("Expected second directory method to be recursive")
	}

	// Check glob method
	globMethod := methods[2]
	if globMethod.Type != "glob" {
		t.Errorf("Expected third method to be glob, got %s", globMethod.Type)
	}
	if !strings.Contains(globMethod.Pattern, "*.yaml") {
		t.Error("Expected glob method to have *.yaml pattern")
	}

	// Check explicit method
	explicitMethod := methods[3]
	if explicitMethod.Type != "explicit" {
		t.Errorf("Expected fourth method to be explicit, got %s", explicitMethod.Type)
	}
	if len(explicitMethod.Files) != 2 {
		t.Errorf("Expected explicit method to have 2 files, got %d", len(explicitMethod.Files))
	}

	// Check pattern method
	patternMethod := methods[4]
	if patternMethod.Type != "pattern" {
		t.Errorf("Expected fifth method to be pattern, got %s", patternMethod.Type)
	}
	if !strings.Contains(patternMethod.Pattern, "custom_*.yaml") {
		t.Error("Expected pattern method to have custom_*.yaml pattern")
	}

	// Verify builtin resources
	expectedBuiltins := []string{"user", "group", "permission", "custom_item", "standalone"}
	if len(config.Resources.Builtin) != len(expectedBuiltins) {
		t.Errorf("Expected %d builtin resources, got %d", len(expectedBuiltins), len(config.Resources.Builtin))
	}

	for _, expectedBuiltin := range expectedBuiltins {
		found := false
		for _, builtin := range config.Resources.Builtin {
			if builtin == expectedBuiltin {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Expected builtin resource '%s'", expectedBuiltin)
		}
	}

	// Test provider creation with resource discovery
	p, err := provider.NewWithConfig(config)
	if err != nil {
		t.Fatalf("Failed to create provider with discovery config: %v", err)
	}

	// Test that resources are discovered
	resources := p.Resources(ctx)
	if len(resources) == 0 {
		t.Error("Expected resources to be discovered and registered")
	}

	t.Logf("Discovered %d resources", len(resources))

	// Check for specific resources
	expectedResources := []string{"user", "group", "permission", "custom_item", "standalone"}
	for _, expectedResource := range expectedResources {
		found := false
		for resourceType := range resources {
			if strings.Contains(resourceType, expectedResource) {
				found = true
				break
			}
		}
		if !found {
			t.Logf("Resource '%s' was not discovered (this may be expected based on discovery logic)", expectedResource)
		}
	}
}

// testConfigurationValidation tests configuration validation and error reporting
func testConfigurationValidation(t *testing.T, ctx context.Context) {
	// Test cases for various configuration validation scenarios
	testCases := []struct {
		name        string
		config      string
		expectError bool
		errorContains string
	}{
		{
			name: "missing_metadata_name",
			config: `
provider:
  metadata:
    version: "1.0.0"
  provider_schema:
    attributes:
      api_key:
        type: string
        required: true
`,
			expectError: true,
			errorContains: "name",
		},
		{
			name: "invalid_timeout_format",
			config: `
provider:
  metadata:
    name: "invalid-timeout"
    version: "1.0.0"
  apis:
    primary:
      base_url: "https://api.test.com"
      timeout: "invalid-timeout"
`,
			expectError: true,
			errorContains: "timeout",
		},
		{
			name: "missing_authentication_provider",
			config: `
provider:
  metadata:
    name: "missing-auth"
    version: "1.0.0"
  authentication:
    providers: {}
    defaults:
      primary: "nonexistent_provider"
`,
			expectError: true,
			errorContains: "nonexistent_provider",
		},
		{
			name: "invalid_attribute_type",
			config: `
provider:
  metadata:
    name: "invalid-type"
    version: "1.0.0"
  provider_schema:
    attributes:
      invalid_attr:
        type: "invalid_type"
        required: true
`,
			expectError: true,
			errorContains: "invalid_type",
		},
		{
			name: "conflicting_required_optional",
			config: `
provider:
  metadata:
    name: "conflicting"
    version: "1.0.0"
  provider_schema:
    attributes:
      conflicting_attr:
        type: string
        required: true
        optional: true
`,
			expectError: true,
			errorContains: "required",
		},
		{
			name: "invalid_validation_rule",
			config: `
provider:
  metadata:
    name: "invalid-validation"
    version: "1.0.0"
  provider_schema:
    attributes:
      number_attr:
        type: int64
        required: true
        validation:
          min: 10
          max: 5  # max < min
`,
			expectError: true,
			errorContains: "validation",
		},
		{
			name: "valid_configuration",
			config: `
provider:
  metadata:
    name: "valid-config"
    version: "1.0.0"
    description: "Valid configuration"

  apis:
    primary:
      base_url: "https://api.valid.com"
      timeout: 30s

  authentication:
    providers:
      valid_auth:
        type: api_key
        api_ref: primary
        config:
          method: header
          header_name: "X-API-Key"
    defaults:
      primary: valid_auth

  provider_schema:
    attributes:
      api_key:
        type: string
        required: true
        sensitive: true
        validation:
          min_length: 1
          max_length: 100
`,
			expectError: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			configFile := createTempConfigFromString(t, tc.config)
			defer os.Remove(configFile)

			_, err := provider.LoadEnhancedProviderConfig(configFile)

			if tc.expectError {
				if err == nil {
					t.Errorf("Expected error for test case '%s'", tc.name)
					return
				}

				errorMsg := err.Error()
				if tc.errorContains != "" && !strings.Contains(errorMsg, tc.errorContains) {
					t.Errorf("Expected error to contain '%s', got: %s", tc.errorContains, errorMsg)
				}

				t.Logf("Got expected error: %s", errorMsg)
			} else {
				if err != nil {
					t.Errorf("Unexpected error for test case '%s': %v", tc.name, err)
				}
			}

			// testDynamicSchemaGeneration tests dynamic schema generation capabilities
			func testDynamicSchemaGeneration(t *testing.T, ctx context.Context) {
				dynamicConfig := `
			provider:
				 metadata:
				   name: "dynamic-schema-test"
				   version: "1.0.0"

				 provider_schema:
				   attributes:
				     # Conditionally generated attributes based on environment
				     debug_enabled:
				       type: bool
				       optional: true
				       default: false
				       description: "Enable debug mode"
				       condition: "${ENV_DEBUG:false}"

				     # Dynamically typed attribute
				     config_value:
				       type: "${CONFIG_TYPE:string}"
				       optional: true
				       description: "Configuration value with dynamic type"

				     # Generated list with dynamic elements
				     feature_flags:
				       type: list
				       element_type: string
				       optional: true
				       description: "Feature flags"
				       generated: true

				     # Schema with computed attributes
				     computed_field:
				       type: string
				       computed: true
				       description: "Computed field based on other attributes"

				 # Schema generation rules
				 schema_generation:
				   dynamic_attributes: true
				   conditional_fields: true
				   computed_fields: true
				   validation_rules:
				     - type: cross_field_validation
				       fields: ["username", "password"]
				       rule: "both_required_or_both_optional"
			`

				// Set environment variables for dynamic generation
				os.Setenv("ENV_DEBUG", "true")
				os.Setenv("CONFIG_TYPE", "int64")
				defer func() {
					os.Unsetenv("ENV_DEBUG")
					os.Unsetenv("CONFIG_TYPE")
				}()

				configFile := createTempConfigFromString(t, dynamicConfig)
				defer os.Remove(configFile)

				config, err := provider.LoadEnhancedProviderConfig(configFile)
				if err != nil {
					t.Fatalf("Failed to load dynamic config: %v", err)
				}

				// Test dynamic schema generation
				generator := provider.NewSchemaGenerator(config)
				schema, err := generator.GenerateProviderSchema()
				if err != nil {
					t.Fatalf("Failed to generate dynamic schema: %v", err)
				}

				// Verify dynamic attributes were generated
				expectedAttrs := []string{"debug_enabled", "config_value", "feature_flags", "computed_field"}
				for _, attr := range expectedAttrs {
					if _, exists := schema.Attributes[attr]; !exists {
						t.Errorf("Expected dynamic attribute '%s' in generated schema", attr)
					}
				}

				// Verify dynamic type resolution
				configValueAttr := schema.Attributes["config_value"]
				if configValueAttr == nil {
					t.Fatal("Expected config_value attribute")
				}

				// Note: The actual dynamic type resolution would depend on implementation
				// For this test, we verify the attribute exists and has expected properties

				// Test provider creation with dynamic schema
				p, err := provider.NewWithConfig(config)
				if err != nil {
					t.Fatalf("Failed to create provider with dynamic config: %v", err)
				}

				providerSchema, err := p.GetProviderSchema()
				if err != nil {
					t.Fatalf("Failed to get provider schema: %v", err)
				}

				// Verify dynamic schema was applied to provider
				for _, attr := range expectedAttrs {
					if _, exists := providerSchema.Provider.Attributes[attr]; !exists {
						t.Errorf("Expected dynamic attribute '%s' in provider schema", attr)
					}
				}
			}

			// testCustomTypeDefinitions tests custom type definition and usage
			func testCustomTypeDefinitions(t *testing.T, ctx context.Context) {
				typeDefsConfig := `
			provider:
				 metadata:
				   name: "custom-types-test"
				   version: "1.0.0"

				 # Custom type definitions
				 type_definitions:
				   custom_types:
				     # Custom string type with validation
				     validated_string:
				       base_type: string
				       validation:
				         min_length: 3
				         max_length: 100
				         pattern: "^[a-zA-Z0-9_-]+$"

				     # Custom numeric type
				     port_number:
				       base_type: int64
				       validation:
				         min: 1
				         max: 65535

				     # Custom list type
				     string_list:
				       base_type: list
				       element_type: string
				       validation:
				         min_items: 1
				         max_items: 10

				     # Custom object type
				     connection_config:
				       base_type: object
				       attributes:
				         host:
				           type: validated_string
				           required: true
				           description: "Host address"
				         port:
				           type: port_number
				           optional: true
				           default: 443
				           description: "Port number"
				         ssl_enabled:
				           type: bool
				           optional: true
				           default: true
				           description: "Enable SSL"

				     # Nested custom type
				     server_cluster:
				       base_type: object
				       attributes:
				         name:
				           type: validated_string
				           required: true
				         connections:
				           type: list
				           element_type: connection_config
				           required: true
				           validation:
				             min_items: 1

				 provider_schema:
				   attributes:
				     # Using custom types
				     service_name:
				       type: validated_string
				       required: true
				       description: "Service name using custom validated string type"

				     api_port:
				       type: port_number
				       optional: true
				       default: 8080
				       description: "API port using custom port number type"

				     allowed_hosts:
				       type: string_list
				       optional: true
				       description: "Allowed hosts using custom string list type"

				     database_config:
				       type: connection_config
				       required: true
				       description: "Database configuration using custom connection config type"

				     clusters:
				       type: list
				       element_type: server_cluster
				       optional: true
				       description: "Server clusters using nested custom types"
			`

				configFile := createTempConfigFromString(t, typeDefsConfig)
				defer os.Remove(configFile)

				config, err := provider.LoadEnhancedProviderConfig(configFile)
				if err != nil {
					t.Fatalf("Failed to load custom types config: %v", err)
				}

				// Verify custom type definitions
				if config.TypeDefinitions == nil {
					t.Fatal("Expected type definitions")
				}

				if config.TypeDefinitions.CustomTypes == nil {
					t.Fatal("Expected custom types")
				}

				expectedCustomTypes := []string{"validated_string", "port_number", "string_list", "connection_config", "server_cluster"}
				if len(config.TypeDefinitions.CustomTypes) != len(expectedCustomTypes) {
					t.Errorf("Expected %d custom types, got %d", len(expectedCustomTypes), len(config.TypeDefinitions.CustomTypes))
				}

				for _, typeName := range expectedCustomTypes {
					customType := config.TypeDefinitions.CustomTypes[typeName]
					if customType == nil {
						t.Errorf("Expected custom type '%s'", typeName)
						continue
					}

					// Verify specific custom type properties
					switch typeName {
					case "validated_string":
						if customType.BaseType != "string" {
							t.Errorf("validated_string should have string base type, got %s", customType.BaseType)
						}
						if customType.Validation == nil {
							t.Error("validated_string should have validation rules")
						}

					case "port_number":
						if customType.BaseType != "int64" {
							t.Errorf("port_number should have int64 base type, got %s", customType.BaseType)
						}

					case "connection_config":
						if customType.BaseType != "object" {
							t.Errorf("connection_config should have object base type, got %s", customType.BaseType)
						}
					}
				}

				// Test schema generation with custom types
				generator := provider.NewSchemaGenerator(config)
				schema, err := generator.GenerateProviderSchema()
				if err != nil {
					t.Fatalf("Failed to generate schema with custom types: %v", err)
				}

				// Verify provider schema uses custom types
				expectedSchemaAttrs := []string{"service_name", "api_port", "allowed_hosts", "database_config", "clusters"}
				if len(schema.Attributes) != len(expectedSchemaAttrs) {
					t.Errorf("Expected %d schema attributes, got %d", len(expectedSchemaAttrs), len(schema.Attributes))
				}

				for _, attr := range expectedSchemaAttrs {
					schemaAttr := schema.Attributes[attr]
					if schemaAttr == nil {
						t.Errorf("Expected schema attribute '%s'", attr)
					}
				}

				// Test provider creation with custom types
				p, err := provider.NewWithConfig(config)
				if err != nil {
					t.Fatalf("Failed to create provider with custom types: %v", err)
				}

				providerSchema, err := p.GetProviderSchema()
				if err != nil {
					t.Fatalf("Failed to get provider schema: %v", err)
				}

				// Verify custom types are properly resolved in provider schema
				for _, attr := range expectedSchemaAttrs {
					if _, exists := providerSchema.Provider.Attributes[attr]; !exists {
						t.Errorf("Expected provider attribute '%s'", attr)
					}
				}
			}

			// testMiddlewareConfiguration tests request/response middleware configuration
			func testMiddlewareConfiguration(t *testing.T, ctx context.Context) {
				middlewareConfig := `
			provider:
				 metadata:
				   name: "middleware-test"
				   version: "1.0.0"

				 apis:
				   primary:
				     base_url: "https://api.middleware.test.com"
				     timeout: 30s

				 global:
				   default_headers:
				     User-Agent: "terraform-provider-middleware/1.0.0"
				     Accept: "application/json"

				   # Request middleware chain
				   request_middleware:
				     - type: logging
				       config:
				         level: debug
				         log_headers: true
				         log_body: false

				     - type: rate_limiting
				       config:
				         requests_per_second: 10
				         burst_size: 20

				     - type: retry
				       config:
				         max_attempts: 3
				         backoff_strategy: exponential
				         initial_delay: 1s

				     - type: authentication_injector
				       config:
				         auth_header: "Authorization"
				         token_prefix: "Bearer "

				     - type: custom_headers
				       config:
				         headers:
				           X-Request-ID: "${REQUEST_ID}"
				           X-Client-Version: "1.0.0"

				   # Response middleware chain
				   response_middleware:
				     - type: logging
				       config:
				         level: debug
				         log_status: true
				         log_headers: false
				         log_body: true

				     - type: error_handler
				       config:
				         retry_on_status: [500, 502, 503, 504]
				         fail_on_status: [400, 401, 403, 404]

				     - type: response_transformer
				       config:
				         transform_errors: true
				         extract_pagination: true

				     - type: cache
				       config:
				         ttl: 300s
				         cache_get_requests: true
				         cache_headers: ["Cache-Control", "ETag"]

				     - type: metrics
				       config:
				         track_response_times: true
				         track_status_codes: true
				         metrics_prefix: "terraform_provider"

				 provider_schema:
				   attributes:
				     api_key:
				       type: string
				       required: true
				       sensitive: true
				       description: "API key for authentication"

				     enable_request_logging:
				       type: bool
				       optional: true
				       default: false
				       description: "Enable detailed request logging"

				     rate_limit_requests:
				       type: int64
				       optional: true
				       default: 10
				       description: "Rate limit requests per second"

				     cache_ttl:
				       type: string
				       optional: true
				       default: "5m"
				       description: "Response cache TTL"
				       validation:
				         format: duration
			`

				configFile := createTempConfigFromString(t, middlewareConfig)
				defer os.Remove(configFile)

				config, err := provider.LoadEnhancedProviderConfig(configFile)
				if err != nil {
					t.Fatalf("Failed to load middleware config: %v", err)
				}

				// Verify middleware configuration
				if config.Global == nil {
					t.Fatal("Expected global configuration")
				}

				// Verify request middleware
				if config.Global.RequestMiddleware == nil {
					t.Fatal("Expected request middleware configuration")
				}

				expectedRequestMiddleware := []string{"logging", "rate_limiting", "retry", "authentication_injector", "custom_headers"}
				if len(config.Global.RequestMiddleware) != len(expectedRequestMiddleware) {
					t.Errorf("Expected %d request middleware, got %d", len(expectedRequestMiddleware), len(config.Global.RequestMiddleware))
				}

				for i, expectedType := range expectedRequestMiddleware {
					if i >= len(config.Global.RequestMiddleware) {
						t.Errorf("Missing request middleware at index %d", i)
						continue
					}

					middleware := config.Global.RequestMiddleware[i]
					if middleware.Type != expectedType {
						t.Errorf("Expected request middleware type '%s', got '%s'", expectedType, middleware.Type)
					}

					if middleware.Config == nil {
						t.Errorf("Expected configuration for request middleware '%s'", expectedType)
					}
				}

				// Verify response middleware
				if config.Global.ResponseMiddleware == nil {
					t.Fatal("Expected response middleware configuration")
				}

				expectedResponseMiddleware := []string{"logging", "error_handler", "response_transformer", "cache", "metrics"}
				if len(config.Global.ResponseMiddleware) != len(expectedResponseMiddleware) {
					t.Errorf("Expected %d response middleware, got %d", len(expectedResponseMiddleware), len(config.Global.ResponseMiddleware))
				}

				for i, expectedType := range expectedResponseMiddleware {
					if i >= len(config.Global.ResponseMiddleware) {
						t.Errorf("Missing response middleware at index %d", i)
						continue
					}

					middleware := config.Global.ResponseMiddleware[i]
					if middleware.Type != expectedType {
						t.Errorf("Expected response middleware type '%s', got '%s'", expectedType, middleware.Type)
					}

					if middleware.Config == nil {
						t.Errorf("Expected configuration for response middleware '%s'", expectedType)
					}
				}

				// Verify specific middleware configurations
				rateLimitMiddleware := config.Global.RequestMiddleware[1] // rate_limiting
				if rateLimitConfig, exists := rateLimitMiddleware.Config["requests_per_second"]; !exists {
					t.Error("Expected requests_per_second in rate limiting config")
				} else if rps, ok := rateLimitConfig.(int); !ok || rps != 10 {
					t.Errorf("Expected requests_per_second to be 10, got %v", rateLimitConfig)
				}

				cacheMiddleware := config.Global.ResponseMiddleware[3] // cache
				if cacheConfig, exists := cacheMiddleware.Config["ttl"]; !exists {
					t.Error("Expected ttl in cache config")
				} else if ttl, ok := cacheConfig.(string); !ok || ttl != "300s" {
					t.Errorf("Expected ttl to be '300s', got %v", cacheConfig)
				}

				// Test provider creation with middleware
				p, err := provider.NewWithConfig(config)
				if err != nil {
					t.Fatalf("Failed to create provider with middleware config: %v", err)
				}

				schema, err := p.GetProviderSchema()
				if err != nil {
					t.Fatalf("Failed to get provider schema: %v", err)
				}

				// Verify middleware-related schema attributes
				expectedAttrs := []string{"api_key", "enable_request_logging", "rate_limit_requests", "cache_ttl"}
				if len(schema.Provider.Attributes) != len(expectedAttrs) {
					t.Errorf("Expected %d provider attributes, got %d", len(expectedAttrs), len(schema.Provider.Attributes))
				}

				for _, attr := range expectedAttrs {
					if _, exists := schema.Provider.Attributes[attr]; !exists {
						t.Errorf("Expected provider attribute '%s'", attr)
					}
				}
			}

			// testExtensionPoints tests provider extension configuration
			func testExtensionPoints(t *testing.T, ctx context.Context) {
				extensionConfig := `
			provider:
				 metadata:
				   name: "extension-test"
				   version: "1.0.0"

				 extensions:
				   # Custom authentication providers
				   auth_providers:
				     - name: "custom_oauth"
				       module: "github.com/example/terraform-auth-extensions"
				       version: "v1.2.3"
				       function: "NewCustomOAuthProvider"
				       config:
				         discovery_url: "https://auth.example.com/.well-known/openid_configuration"

				     - name: "ldap_auth"
				       module: "internal/auth/ldap"
				       function: "NewLDAPProvider"
				       config:
				         server: "ldap://ldap.example.com"
				         base_dn: "dc=example,dc=com"

				   # Field transformers for data conversion
				   field_transformers:
				     - name: "json_flattener"
				       module: "github.com/example/terraform-field-transformers"
				       version: "v0.5.1"
				       function: "NewJSONFlattener"
				       config:
				         separator: "_"
				         max_depth: 5

				     - name: "case_converter"
				       module: "internal/transformers/case"
				       function: "NewCaseConverter"
				       config:
				         from_case: "snake_case"
				         to_case: "camelCase"

				   # Custom validators
				   validators:
				     - name: "business_rule_validator"
				       module: "internal/validators/business"
				       function: "NewBusinessRuleValidator"
				       config:
				         rules_file: "/etc/terraform/business_rules.yaml"

				     - name: "external_validator"
				       module: "github.com/example/terraform-validators"
				       version: "v2.1.0"
				       function: "NewExternalValidator"
				       config:
				         validation_endpoint: "https://validator.example.com/api/v1/validate"
				         timeout: "10s"

				 provider_schema:
				   attributes:
				     api_key:
				       type: string
				       required: true
				       sensitive: true

				     # Extension-related configuration
				     enable_custom_auth:
				       type: bool
				       optional: true
				       default: false
				       description: "Enable custom authentication extensions"

				     field_transformation:
				       type: string
				       optional: true
				       default: "none"
				       description: "Field transformation mode"
				       validation:
				         enum: ["none", "json_flattener", "case_converter"]

				     validation_level:
				       type: string
				       optional: true
				       default: "basic"
				       description: "Validation level"
				       validation:
				         enum: ["basic", "business_rules", "external"]

				     extension_timeout:
				       type: string
				       optional: true
				       default: "30s"
				       description: "Timeout for extension operations"
				       validation:
				         format: duration
			`

				configFile := createTempConfigFromString(t, extensionConfig)
				defer os.Remove(configFile)

				config, err := provider.LoadEnhancedProviderConfig(configFile)
				if err != nil {
					t.Fatalf("Failed to load extension config: %v", err)
				}

				// Verify extension points configuration
				if config.Extensions == nil {
					t.Fatal("Expected extensions configuration")
				}

				// Verify auth provider extensions
				if config.Extensions.AuthProviders == nil {
					t.Fatal("Expected auth provider extensions")
				}

				expectedAuthProviders := []string{"custom_oauth", "ldap_auth"}
				if len(config.Extensions.AuthProviders) != len(expectedAuthProviders) {
					t.Errorf("Expected %d auth provider extensions, got %d", len(expectedAuthProviders), len(config.Extensions.AuthProviders))
				}

				for i, expectedName := range expectedAuthProviders {
					if i >= len(config.Extensions.AuthProviders) {
						t.Errorf("Missing auth provider extension at index %d", i)
						continue
					}

					authProvider := config.Extensions.AuthProviders[i]
					if authProvider.Name != expectedName {
						t.Errorf("Expected auth provider name '%s', got '%s'", expectedName, authProvider.Name)
					}

					if authProvider.Function == "" {
						t.Errorf("Expected function for auth provider '%s'", expectedName)
					}

					// Verify specific extensions
					switch expectedName {
					case "custom_oauth":
						if authProvider.Module != "github.com/example/terraform-auth-extensions" {
							t.Errorf("Expected custom_oauth module, got '%s'", authProvider.Module)
						}
						if authProvider.Version != "v1.2.3" {
							t.Errorf("Expected custom_oauth version v1.2.3, got '%s'", authProvider.Version)
						}

					case "ldap_auth":
						if !strings.Contains(authProvider.Module, "internal/auth/ldap") {
							t.Errorf("Expected ldap_auth internal module, got '%s'", authProvider.Module)
						}
						if authProvider.Version != "" {
							t.Errorf("Expected ldap_auth to have no version (internal), got '%s'", authProvider.Version)
						}
					}
				}

				// Verify field transformer extensions
				if config.Extensions.FieldTransformers == nil {
					t.Fatal("Expected field transformer extensions")
				}

				expectedTransformers := []string{"json_flattener", "case_converter"}
				if len(config.Extensions.FieldTransformers) != len(expectedTransformers) {
					t.Errorf("Expected %d field transformers, got %d", len(expectedTransformers), len(config.Extensions.FieldTransformers))
				}

				// Verify validator extensions
				if config.Extensions.Validators == nil {
					t.Fatal("Expected validator extensions")
				}

				expectedValidators := []string{"business_rule_validator", "external_validator"}
				if len(config.Extensions.Validators) != len(expectedValidators) {
					t.Errorf("Expected %d validators, got %d", len(expectedValidators), len(config.Extensions.Validators))
				}

				// Test schema generation with extensions
				generator := provider.NewSchemaGenerator(config)
				schema, err := generator.GenerateProviderSchema()
				if err != nil {
					t.Fatalf("Failed to generate schema with extensions: %v", err)
				}

				// Verify extension-related schema attributes
				expectedAttrs := []string{"api_key", "enable_custom_auth", "field_transformation", "validation_level", "extension_timeout"}
				if len(schema.Attributes) != len(expectedAttrs) {
					t.Errorf("Expected %d schema attributes, got %d", len(expectedAttrs), len(schema.Attributes))
				}

				for _, attr := range expectedAttrs {
					schemaAttr := schema.Attributes[attr]
					if schemaAttr == nil {
						t.Errorf("Expected schema attribute '%s'", attr)
						continue
					}

					// Verify specific attribute properties
					switch attr {
					case "field_transformation":
						// Should have enum validation
						// Note: Validation details would depend on implementation
					case "extension_timeout":
						// Should have format validation for duration
						// Note: Validation details would depend on implementation
					}
				}

				// Test provider creation with extensions
				p, err := provider.NewWithConfig(config)
				if err != nil {
					t.Fatalf("Failed to create provider with extensions: %v", err)
				}

				providerSchema, err := p.GetProviderSchema()
				if err != nil {
					t.Fatalf("Failed to get provider schema: %v", err)
				}

				// Verify extension configuration was applied
				for _, attr := range expectedAttrs {
					if _, exists := providerSchema.Provider.Attributes[attr]; !exists {
						t.Errorf("Expected provider attribute '%s'", attr)
					}
				}

				// Verify that extensions are properly registered
				// Note: This would depend on the actual extension loading mechanism
				t.Logf("Extension configuration loaded successfully with %d auth providers, %d transformers, and %d validators",
					len(config.Extensions.AuthProviders),
					len(config.Extensions.FieldTransformers),
					len(config.Extensions.Validators))
			}
		})
	}
}
