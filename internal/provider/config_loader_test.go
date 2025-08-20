package provider

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// TestLoadProviderConfig tests provider configuration loading from YAML
func TestLoadProviderConfig(t *testing.T) {
	// Create temporary test configuration
	testYAML := `
provider:
  name: "test-provider"
  version: "1.0.0"
  description: "Test provider for unit tests"
  api:
    base_url: "https://api.test.com"
    timeout: "30s"
    retry_attempts: 3
    retry_delay: "1s"
  authentication:
    type: "oauth2_client_credentials"
    config:
      token_url: "/oauth/token"
      scopes: ["read", "write"]
  default_headers:
    User-Agent: "test-provider/1.0.0"
    Accept: "application/json"
  resources:
    config_directory: "configs/resources"
    builtin: ["tunnel"]
`

	// Create temporary file
	tmpfile, err := os.CreateTemp("", "provider-config-*.yaml")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpfile.Name())

	if _, err := tmpfile.Write([]byte(testYAML)); err != nil {
		t.Fatal(err)
	}
	if err := tmpfile.Close(); err != nil {
		t.Fatal(err)
	}

	// Load configuration
	config, err := LoadProviderConfig(tmpfile.Name())
	if err != nil {
		t.Fatalf("LoadProviderConfig failed: %v", err)
	}

	// Verify configuration values
	if config.Name != "test-provider" {
		t.Errorf("Expected name 'test-provider', got '%s'", config.Name)
	}

	if config.Version != "1.0.0" {
		t.Errorf("Expected version '1.0.0', got '%s'", config.Version)
	}

	if config.BaseURL != "https://api.test.com" {
		t.Errorf("Expected base URL 'https://api.test.com', got '%s'", config.BaseURL)
	}

	if config.AuthType != "oauth2_client_credentials" {
		t.Errorf("Expected auth type 'oauth2_client_credentials', got '%s'", config.AuthType)
	}

	// Verify default headers
	if config.DefaultHeaders == nil {
		t.Fatal("Expected default headers to be initialized")
	}

	if userAgent, exists := config.DefaultHeaders["User-Agent"]; !exists || userAgent != "test-provider/1.0.0" {
		t.Errorf("Expected User-Agent header 'test-provider/1.0.0', got '%s'", userAgent)
	}
}

// TestLoadProviderConfig_FileNotFound tests error handling for missing files
func TestLoadProviderConfig_FileNotFound(t *testing.T) {
	_, err := LoadProviderConfig("nonexistent-file.yaml")
	if err == nil {
		t.Error("Expected error for nonexistent file, got nil")
	}

	if !strings.Contains(err.Error(), "failed to read provider config file") {
		t.Errorf("Expected file read error, got: %v", err)
	}
}

// TestLoadProviderConfig_InvalidYAML tests error handling for invalid YAML
func TestLoadProviderConfig_InvalidYAML(t *testing.T) {
	invalidYAML := `
provider:
  name: "test-provider"
  invalid_structure: [
    - missing_close
`

	tmpfile, err := os.CreateTemp("", "invalid-config-*.yaml")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpfile.Name())

	tmpfile.Write([]byte(invalidYAML))
	tmpfile.Close()

	_, err = LoadProviderConfig(tmpfile.Name())
	if err == nil {
		t.Error("Expected error for invalid YAML, got nil")
	}

	if !strings.Contains(err.Error(), "failed to parse provider config YAML") {
		t.Errorf("Expected YAML parse error, got: %v", err)
	}
}

// TestLoadResourceConfigFromFile tests resource configuration loading
func TestLoadResourceConfigFromFile(t *testing.T) {
	testYAML := `
resource:
  name: "test_resource"
  type_name: "testprovider_test_resource"
  description: "Test resource for unit tests"
  api:
    endpoints:
      create:
        method: "POST"
        path: "/v1/resources"
      read:
        method: "GET"
        path: "/v1/resources/{id}"
      update:
        method: "PUT"
        path: "/v1/resources/{id}"
      delete:
        method: "DELETE"
        path: "/v1/resources/{id}"
  schema:
    attributes:
      id:
        type: "string"
        computed: true
        description: "Resource ID"
      name:
        type: "string"
        required: true
        description: "Resource name"
      enabled:
        type: "bool"
        optional: true
        description: "Whether resource is enabled"
        default: true
      tags:
        type: "list"
        element_type: "string"
        optional: true
        description: "Resource tags"
  field_mappings:
    enabled: "isEnabled"
  defaults:
    enabled: true
`

	tmpfile, err := os.CreateTemp("", "resource-config-*.yaml")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpfile.Name())

	tmpfile.Write([]byte(testYAML))
	tmpfile.Close()

	// Load configuration
	config, err := LoadResourceConfigFromFile(tmpfile.Name())
	if err != nil {
		t.Fatalf("LoadResourceConfigFromFile failed: %v", err)
	}

	// Verify basic properties
	if config.Name != "test_resource" {
		t.Errorf("Expected name 'test_resource', got '%s'", config.Name)
	}

	if config.TypeName != "testprovider_test_resource" {
		t.Errorf("Expected type name 'testprovider_test_resource', got '%s'", config.TypeName)
	}

	// Verify endpoints
	if config.Endpoints.Create != "/v1/resources" {
		t.Errorf("Expected create endpoint '/v1/resources', got '%s'", config.Endpoints.Create)
	}

	if config.Endpoints.Read != "/v1/resources/{id}" {
		t.Errorf("Expected read endpoint '/v1/resources/{id}', got '%s'", config.Endpoints.Read)
	}

	// Verify schema attributes
	if config.Schema.Attributes == nil {
		t.Fatal("Expected schema attributes to be initialized")
	}

	idAttr, exists := config.Schema.Attributes["id"]
	if !exists {
		t.Fatal("Expected 'id' attribute in schema")
	}

	if idAttr.Type != "string" || !idAttr.Computed {
		t.Error("Expected 'id' attribute to be computed string type")
	}

	nameAttr, exists := config.Schema.Attributes["name"]
	if !exists {
		t.Fatal("Expected 'name' attribute in schema")
	}

	if nameAttr.Type != "string" || !nameAttr.Required {
		t.Error("Expected 'name' attribute to be required string type")
	}

	// Verify field mappings
	if mapping, exists := config.FieldMappings["enabled"]; !exists || mapping != "isEnabled" {
		t.Errorf("Expected field mapping 'enabled' -> 'isEnabled', got '%s'", mapping)
	}

	// Verify defaults
	if defaultVal, exists := config.Defaults["enabled"]; !exists || defaultVal != true {
		t.Errorf("Expected default value for 'enabled' to be true, got %v", defaultVal)
	}
}

// TestLoadResourceConfigsFromDirectory tests loading multiple resource configurations
func TestLoadResourceConfigsFromDirectory(t *testing.T) {
	// Create temporary directory
	tmpdir, err := os.MkdirTemp("", "resource-configs-*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpdir)

	// Create multiple resource config files
	configs := map[string]string{
		"resource1.yaml": `
resource:
  name: "resource_one"
  type_name: "test_resource_one"
  description: "First test resource"
  api:
    endpoints:
      create:
        method: "POST"
        path: "/v1/resource-one"
      read:
        method: "GET"
        path: "/v1/resource-one/{id}"
      update:
        method: "PUT"
        path: "/v1/resource-one/{id}"
      delete:
        method: "DELETE"
        path: "/v1/resource-one/{id}"
  schema:
    attributes:
      id:
        type: "string"
        computed: true
        description: "Resource ID"
      name:
        type: "string"
        required: true
        description: "Resource name"
  field_mappings: {}
  defaults: {}
`,
		"resource2.yaml": `
resource:
  name: "resource_two"
  type_name: "test_resource_two"
  description: "Second test resource"
  api:
    endpoints:
      create:
        method: "POST"
        path: "/v1/resource-two"
      read:
        method: "GET"
        path: "/v1/resource-two/{id}"
      update:
        method: "PUT"
        path: "/v1/resource-two/{id}"
      delete:
        method: "DELETE"
        path: "/v1/resource-two/{id}"
  schema:
    attributes:
      id:
        type: "string"
        computed: true
        description: "Resource ID"
      value:
        type: "int64"
        required: true
        description: "Resource value"
  field_mappings: {}
  defaults: {}
`,
		"non-yaml-file.txt": "This should be ignored",
	}

	// Write config files
	for filename, content := range configs {
		filepath := filepath.Join(tmpdir, filename)
		err := os.WriteFile(filepath, []byte(content), 0644)
		if err != nil {
			t.Fatal(err)
		}
	}

	// Load configurations
	loadedConfigs, err := LoadResourceConfigsFromDirectory(tmpdir)
	if err != nil {
		t.Fatalf("LoadResourceConfigsFromDirectory failed: %v", err)
	}

	// Should load 2 YAML files, ignore the .txt file
	if len(loadedConfigs) != 2 {
		t.Errorf("Expected 2 configurations, got %d", len(loadedConfigs))
	}

	// Verify configurations are loaded correctly
	names := make([]string, len(loadedConfigs))
	for i, config := range loadedConfigs {
		names[i] = config.Name
	}

	expectedNames := []string{"resource_one", "resource_two"}
	for _, expected := range expectedNames {
		found := false
		for _, name := range names {
			if name == expected {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Expected to find resource '%s' in loaded configurations", expected)
		}
	}
}

// TestValidateProviderConfig tests provider configuration validation
func TestValidateProviderConfig(t *testing.T) {
	tests := []struct {
		name        string
		config      *ProviderConfig
		expectError bool
		errorMsg    string
	}{
		{
			name: "valid configuration",
			config: &ProviderConfig{
				Name:     "test-provider",
				BaseURL:  "https://api.test.com",
				AuthType: "oauth2_client_credentials",
			},
			expectError: false,
		},
		{
			name: "missing name",
			config: &ProviderConfig{
				BaseURL:  "https://api.test.com",
				AuthType: "oauth2_client_credentials",
			},
			expectError: true,
			errorMsg:    "provider name is required",
		},
		{
			name: "missing base_url",
			config: &ProviderConfig{
				Name:     "test-provider",
				AuthType: "oauth2_client_credentials",
			},
			expectError: true,
			errorMsg:    "provider base_url is required",
		},
		{
			name: "missing auth_type",
			config: &ProviderConfig{
				Name:    "test-provider",
				BaseURL: "https://api.test.com",
			},
			expectError: true,
			errorMsg:    "provider auth_type is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateProviderConfig(tt.config)

			if tt.expectError {
				if err == nil {
					t.Error("Expected validation error, got nil")
				} else if !strings.Contains(err.Error(), tt.errorMsg) {
					t.Errorf("Expected error message to contain '%s', got '%s'", tt.errorMsg, err.Error())
				}
			} else {
				if err != nil {
					t.Errorf("Expected no error, got: %v", err)
				}
			}
		})
	}
}

// TestValidateResourceConfig tests resource configuration validation
func TestValidateResourceConfig(t *testing.T) {
	tests := []struct {
		name        string
		config      *ResourceConfig
		expectError bool
		errorMsg    string
	}{
		{
			name: "valid configuration",
			config: &ResourceConfig{
				Name:     "test_resource",
				TypeName: "test_test_resource",
				Endpoints: EndpointConfig{
					Create: "/v1/resources",
					Read:   "/v1/resources/{id}",
					Update: "/v1/resources/{id}",
					Delete: "/v1/resources/{id}",
				},
				Schema: SchemaConfig{
					Attributes: map[string]AttributeConfig{
						"id": {
							Type:     "string",
							Computed: true,
						},
					},
				},
			},
			expectError: false,
		},
		{
			name: "missing name",
			config: &ResourceConfig{
				TypeName: "test_test_resource",
				Endpoints: EndpointConfig{
					Create: "/v1/resources",
					Read:   "/v1/resources/{id}",
					Update: "/v1/resources/{id}",
					Delete: "/v1/resources/{id}",
				},
				Schema: SchemaConfig{
					Attributes: map[string]AttributeConfig{
						"id": {Type: "string", Computed: true},
					},
				},
			},
			expectError: true,
			errorMsg:    "resource name is required",
		},
		{
			name: "missing id attribute",
			config: &ResourceConfig{
				Name:     "test_resource",
				TypeName: "test_test_resource",
				Endpoints: EndpointConfig{
					Create: "/v1/resources",
					Read:   "/v1/resources/{id}",
					Update: "/v1/resources/{id}",
					Delete: "/v1/resources/{id}",
				},
				Schema: SchemaConfig{
					Attributes: map[string]AttributeConfig{
						"name": {Type: "string", Required: true},
					},
				},
			},
			expectError: true,
			errorMsg:    "resource schema must include an 'id' attribute",
		},
		{
			name: "id attribute not computed",
			config: &ResourceConfig{
				Name:     "test_resource",
				TypeName: "test_test_resource",
				Endpoints: EndpointConfig{
					Create: "/v1/resources",
					Read:   "/v1/resources/{id}",
					Update: "/v1/resources/{id}",
					Delete: "/v1/resources/{id}",
				},
				Schema: SchemaConfig{
					Attributes: map[string]AttributeConfig{
						"id": {Type: "string", Required: true}, // Should be computed, not required
					},
				},
			},
			expectError: true,
			errorMsg:    "'id' attribute must be computed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateResourceConfig(tt.config)

			if tt.expectError {
				if err == nil {
					t.Error("Expected validation error, got nil")
				} else if !strings.Contains(err.Error(), tt.errorMsg) {
					t.Errorf("Expected error message to contain '%s', got '%s'", tt.errorMsg, err.Error())
				}
			} else {
				if err != nil {
					t.Errorf("Expected no error, got: %v", err)
				}
			}
		})
	}
}

// TestLoadResourceConfigsFromDirectory_NonexistentDirectory tests error handling
func TestLoadResourceConfigsFromDirectory_NonexistentDirectory(t *testing.T) {
	_, err := LoadResourceConfigsFromDirectory("/nonexistent/directory")
	if err == nil {
		t.Error("Expected error for nonexistent directory, got nil")
	}

	if !strings.Contains(err.Error(), "failed to read directory") {
		t.Errorf("Expected directory read error, got: %v", err)
	}
}

// TestDefaultConfig_Values tests the default configuration values
func TestDefaultConfig_Values(t *testing.T) {
	config := DefaultConfig()

	expectedDefaults := map[string]interface{}{
		"Name":        "restapi",
		"Version":     "1.0.0",
		"BaseURL":     "https://api.umbrella.com",
		"AuthType":    "oauth2_client_credentials",
		"Timeout":     "30s",
		"Description": "Generic REST API Provider for Terraform",
	}

	// Use reflection to check struct fields
	configValue := reflect.ValueOf(config).Elem()
	configType := configValue.Type()

	for i := 0; i < configValue.NumField(); i++ {
		field := configType.Field(i)
		fieldValue := configValue.Field(i)

		if expectedVal, exists := expectedDefaults[field.Name]; exists {
			actualVal := fieldValue.Interface()
			if actualVal != expectedVal {
				t.Errorf("Expected %s to be '%v', got '%v'", field.Name, expectedVal, actualVal)
			}
		}
	}

	// Verify default headers are set
	if config.DefaultHeaders == nil {
		t.Fatal("Expected default headers to be initialized")
	}

	expectedHeaders := map[string]string{
		"User-Agent": "terraform-provider-restapi/1.0.0",
		"Accept":     "application/json",
	}

	for key, expectedValue := range expectedHeaders {
		if actualValue, exists := config.DefaultHeaders[key]; !exists || actualValue != expectedValue {
			t.Errorf("Expected header '%s' to be '%s', got '%s'", key, expectedValue, actualValue)
		}
	}
}

// -----------------------------------------------------------------------------
// Enhanced Configuration Tests
// -----------------------------------------------------------------------------

// TestEnvInterpolator tests environment variable interpolation
func TestEnvInterpolator(t *testing.T) {
	interpolator := NewEnvInterpolator()

	// Set up test environment variables
	os.Setenv("TEST_VAR", "test_value")
	os.Setenv("TEST_URL", "https://api.test.com")
	os.Setenv("TEST_UPPER", "lowercase")
	defer func() {
		os.Unsetenv("TEST_VAR")
		os.Unsetenv("TEST_URL")
		os.Unsetenv("TEST_UPPER")
	}()

	tests := []struct {
		name     string
		input    string
		expected string
		hasError bool
	}{
		{
			name:     "simple variable",
			input:    "${TEST_VAR}",
			expected: "test_value",
			hasError: false,
		},
		{
			name:     "variable with default (exists)",
			input:    "${TEST_VAR:default_value}",
			expected: "test_value",
			hasError: false,
		},
		{
			name:     "variable with default (not exists)",
			input:    "${NONEXISTENT:default_value}",
			expected: "default_value",
			hasError: false,
		},
		{
			name:     "required variable (exists)",
			input:    "${TEST_VAR!}",
			expected: "test_value",
			hasError: false,
		},
		{
			name:     "required variable (not exists)",
			input:    "${REQUIRED_MISSING!}",
			expected: "",
			hasError: true,
		},
		{
			name:     "function call (upper)",
			input:    "${upper(TEST_UPPER)}",
			expected: "LOWERCASE",
			hasError: false,
		},
		{
			name:     "mixed interpolation",
			input:    "https://${TEST_VAR}.example.com/api",
			expected: "https://test_value.example.com/api",
			hasError: false,
		},
		{
			name:     "no interpolation",
			input:    "static_value",
			expected: "static_value",
			hasError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := interpolator.InterpolateString(tt.input)

			if tt.hasError {
				if err == nil {
					t.Errorf("Expected error for input '%s', got nil", tt.input)
				}
			} else {
				if err != nil {
					t.Errorf("Expected no error for input '%s', got: %v", tt.input, err)
				}
				if result != tt.expected {
					t.Errorf("Expected '%s', got '%s'", tt.expected, result)
				}
			}
		})
	}
}

// TestLoadEnhancedProviderConfig tests loading enhanced provider configuration
func TestLoadEnhancedProviderConfig(t *testing.T) {
	// Set up test environment variables
	os.Setenv("TEST_CLIENT_ID", "test-client-id")
	os.Setenv("TEST_BASE_URL", "https://api.enhanced.com")
	defer func() {
		os.Unsetenv("TEST_CLIENT_ID")
		os.Unsetenv("TEST_BASE_URL")
	}()

	enhancedYAML := `
provider:
		metadata:
		  name: "enhanced-provider"
		  version: "2.0.0"
		  description: "Enhanced provider configuration"

		apis:
		  primary:
		    base_url: "${TEST_BASE_URL}"
		    timeout: "45s"
		    retry_policy:
		      max_attempts: 3
		      initial_delay: "1s"
		      max_delay: "30s"
		      backoff_multiplier: 2.0

		authentication:
		  providers:
		    oauth2_primary:
		      type: "oauth2_client_credentials"
		      api_ref: "primary"
		      config:
		        token_url: "/auth/v2/token"
		        scopes: ["read", "write"]
		  defaults:
		    primary: "oauth2_primary"

		provider_schema:
		  attributes:
		    client_id:
		      type: "string"
		      required: true
		      sensitive: true
		      description: "OAuth2 Client ID"
		      env_var: "TEST_CLIENT_ID"
		      validation:
		        min_length: 10
		    client_secret:
		      type: "string"
		      required: true
		      sensitive: true
		      description: "OAuth2 Client Secret"
		      validation:
		        min_length: 20
		    org_id:
		      type: "string"
		      required: true
		      description: "Organization ID"
		      validation:
		        pattern: "^org-[a-zA-Z0-9]+$"
		    timeout:
		      type: "string"
		      optional: true
		      default: "30s"
		      description: "Request timeout"
		      validation:
		        format: "duration"

		global:
		  default_headers:
		    User-Agent: "enhanced-provider/2.0.0"
		    Accept: "application/json"

		environment:
		  variable_prefix: "TEST_"
		  allow_override: true
		  required_vars:
		    - "TEST_CLIENT_ID"
		  interpolation:
		    enabled: true
		    syntax: "${VAR_NAME}"
		    default_syntax: "${VAR_NAME:default}"
`

	// Create temporary file
	tmpfile, err := os.CreateTemp("", "enhanced-config-*.yaml")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpfile.Name())

	if _, err := tmpfile.Write([]byte(enhancedYAML)); err != nil {
		t.Fatal(err)
	}
	if err := tmpfile.Close(); err != nil {
		t.Fatal(err)
	}

	// Load enhanced configuration
	config, err := LoadEnhancedProviderConfig(tmpfile.Name())
	if err != nil {
		t.Fatalf("LoadEnhancedProviderConfig failed: %v", err)
	}

	// Verify enhanced configuration
	if !config.IsEnhanced() {
		t.Error("Expected configuration to be identified as enhanced")
	}

	if config.GetEffectiveName() != "enhanced-provider" {
		t.Errorf("Expected name 'enhanced-provider', got '%s'", config.GetEffectiveName())
	}

	if config.GetEffectiveVersion() != "2.0.0" {
		t.Errorf("Expected version '2.0.0', got '%s'", config.GetEffectiveVersion())
	}

	// Verify API configuration with environment interpolation
	primaryAPI := config.GetPrimaryAPIConfig()
	if primaryAPI == nil {
		t.Fatal("Expected primary API configuration")
	}

	if primaryAPI.BaseURL != "https://api.enhanced.com" {
		t.Errorf("Expected interpolated base URL 'https://api.enhanced.com', got '%s'", primaryAPI.BaseURL)
	}

	// Verify authentication configuration
	if len(config.Authentication.Providers) == 0 {
		t.Fatal("Expected authentication providers")
	}

	oauthProvider, exists := config.Authentication.Providers["oauth2_primary"]
	if !exists {
		t.Fatal("Expected oauth2_primary authentication provider")
	}

	if oauthProvider.Type != "oauth2_client_credentials" {
		t.Errorf("Expected auth type 'oauth2_client_credentials', got '%s'", oauthProvider.Type)
	}

	// Verify provider schema
	if config.ProviderSchema == nil {
		t.Fatal("Expected provider schema configuration")
	}

	clientIDAttr, exists := config.ProviderSchema.Attributes["client_id"]
	if !exists {
		t.Fatal("Expected client_id attribute in provider schema")
	}

	if clientIDAttr.Type != "string" || !clientIDAttr.Required || !clientIDAttr.Sensitive {
		t.Error("client_id attribute not configured correctly")
	}

	if clientIDAttr.EnvVar != "TEST_CLIENT_ID" {
		t.Errorf("Expected env_var 'TEST_CLIENT_ID', got '%s'", clientIDAttr.EnvVar)
	}

	// Verify environment configuration
	if config.Environment == nil {
		t.Fatal("Expected environment configuration")
	}

	if config.Environment.VariablePrefix != "TEST_" {
		t.Errorf("Expected variable prefix 'TEST_', got '%s'", config.Environment.VariablePrefix)
	}
}

// TestSchemaGenerator tests dynamic schema generation
func TestSchemaGenerator(t *testing.T) {
	// Create a test configuration with provider schema
	config := &ProviderConfig{
		Metadata: ProviderMetadata{
			Name:        "test-provider",
			Description: "Test provider for schema generation",
		},
		ProviderSchema: &ProviderSchemaConfig{
			Attributes: map[string]*ProviderAttribute{
				"api_key": {
					Type:        "string",
					Required:    true,
					Sensitive:   true,
					Description: "API key for authentication",
					EnvVar:      "API_KEY",
					Validation: &AttributeValidation{
						MinLength: intPtr(10),
						MaxLength: intPtr(100),
					},
				},
				"timeout": {
					Type:        "string",
					Optional:    true,
					Description: "Request timeout",
					Default:     "30s",
					Validation: &AttributeValidation{
						Format: "duration",
					},
				},
				"retry_attempts": {
					Type:        "int64",
					Optional:    true,
					Description: "Number of retry attempts",
					Default:     int64(3),
					Validation: &AttributeValidation{
						Min: int64Ptr(0),
						Max: int64Ptr(10),
					},
				},
				"enabled": {
					Type:        "bool",
					Optional:    true,
					Description: "Whether the provider is enabled",
					Default:     true,
				},
			},
		},
	}

	generator := NewSchemaGenerator(config)

	// Validate schema config
	if err := generator.ValidateSchemaConfig(); err != nil {
		t.Fatalf("Schema validation failed: %v", err)
	}

	// Generate provider schema
	schema, err := generator.GenerateProviderSchema()
	if err != nil {
		t.Fatalf("Schema generation failed: %v", err)
	}

	// Verify schema structure
	if schema.Description != "Test provider for schema generation" {
		t.Errorf("Expected description 'Test provider for schema generation', got '%s'", schema.Description)
	}

	if len(schema.Attributes) != 4 {
		t.Errorf("Expected 4 attributes, got %d", len(schema.Attributes))
	}

	// Verify api_key attribute
	if _, exists := schema.Attributes["api_key"]; !exists {
		t.Error("Expected api_key attribute in generated schema")
	}
}

// TestBackwardCompatibility tests that legacy configurations still work
func TestBackwardCompatibility(t *testing.T) {
	legacyYAML := `
provider:
		name: "legacy-provider"
		version: "1.0.0"
		description: "Legacy provider configuration"
		api:
		  base_url: "https://api.legacy.com"
		  timeout: "30s"
		  retry_attempts: 3
		  retry_delay: "1s"
		authentication:
		  type: "oauth2_client_credentials"
		  config:
		    token_url: "/oauth/token"
		    scopes: ["read", "write"]
		default_headers:
		  User-Agent: "legacy-provider/1.0.0"
		  Accept: "application/json"
		resources:
		  config_directory: "configs/resources"
		  builtin: ["tunnel"]
`

	// Create temporary file
	tmpfile, err := os.CreateTemp("", "legacy-config-*.yaml")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpfile.Name())

	if _, err := tmpfile.Write([]byte(legacyYAML)); err != nil {
		t.Fatal(err)
	}
	if err := tmpfile.Close(); err != nil {
		t.Fatal(err)
	}

	// Load legacy configuration
	config, err := LoadProviderConfig(tmpfile.Name())
	if err != nil {
		t.Fatalf("LoadProviderConfig failed: %v", err)
	}

	// Verify legacy configuration works
	if config.IsEnhanced() {
		t.Error("Legacy configuration should not be identified as enhanced")
	}

	if config.Name != "legacy-provider" {
		t.Errorf("Expected name 'legacy-provider', got '%s'", config.Name)
	}

	if config.BaseURL != "https://api.legacy.com" {
		t.Errorf("Expected base URL 'https://api.legacy.com', got '%s'", config.BaseURL)
	}

	if config.AuthType != "oauth2_client_credentials" {
		t.Errorf("Expected auth type 'oauth2_client_credentials', got '%s'", config.AuthType)
	}

	// Test with schema generator (should generate legacy schema)
	generator := NewSchemaGenerator(config)
	schema, err := generator.GenerateProviderSchema()
	if err != nil {
		t.Fatalf("Legacy schema generation failed: %v", err)
	}

	// Verify legacy schema has expected attributes
	expectedAttrs := []string{"api_key", "api_secret", "org_id", "base_url"}
	for _, attr := range expectedAttrs {
		if _, exists := schema.Attributes[attr]; !exists {
			t.Errorf("Expected legacy attribute '%s' in generated schema", attr)
		}
	}
}

// TestEnvironmentVariableValidation tests validation of required environment variables
func TestEnvironmentVariableValidation(t *testing.T) {
	config := &ProviderConfig{
		Environment: &EnvironmentConfig{
			RequiredVars: []string{"REQUIRED_VAR_1", "REQUIRED_VAR_2"},
		},
	}

	// Test with missing required variables
	err := ValidateEnhancedProviderConfig(config)
	if err == nil {
		t.Error("Expected validation error for missing required environment variables")
	}

	// Set required variables and test again
	os.Setenv("REQUIRED_VAR_1", "value1")
	os.Setenv("REQUIRED_VAR_2", "value2")
	defer func() {
		os.Unsetenv("REQUIRED_VAR_1")
		os.Unsetenv("REQUIRED_VAR_2")
	}()

	// Add minimal required configuration
	config.Metadata.Name = "test"
	config.BaseURL = "https://api.test.com"
	config.AuthType = "oauth2"

	err = ValidateEnhancedProviderConfig(config)
	if err != nil {
		t.Errorf("Expected no validation error with required variables set, got: %v", err)
	}
}

// TestComplexInterpolation tests complex environment variable interpolation scenarios
func TestComplexInterpolation(t *testing.T) {
	interpolator := NewEnvInterpolator()

	// Set up complex test environment
	os.Setenv("API_HOST", "api.example.com")
	os.Setenv("API_VERSION", "v2")
	os.Setenv("API_KEY_RAW", "secret123")
	defer func() {
		os.Unsetenv("API_HOST")
		os.Unsetenv("API_VERSION")
		os.Unsetenv("API_KEY_RAW")
	}()

	complexValue := map[string]interface{}{
		"base_url": "https://${API_HOST}/${API_VERSION}",
		"headers": map[string]interface{}{
			"Authorization": "${upper(API_KEY_RAW)}",
			"User-Agent":    "provider-${API_VERSION}",
		},
		"endpoints": []interface{}{
			"${API_HOST}/auth",
			"${API_HOST}/resources",
		},
	}

	result, err := interpolator.InterpolateInterface(complexValue)
	if err != nil {
		t.Fatalf("Complex interpolation failed: %v", err)
	}

	resultMap, ok := result.(map[string]interface{})
	if !ok {
		t.Fatal("Expected result to be a map")
	}

	// Verify base_url interpolation
	if resultMap["base_url"] != "https://api.example.com/v2" {
		t.Errorf("Expected base_url 'https://api.example.com/v2', got '%v'", resultMap["base_url"])
	}

	// Verify nested map interpolation
	headers, ok := resultMap["headers"].(map[string]interface{})
	if !ok {
		t.Fatal("Expected headers to be a map")
	}

	if headers["Authorization"] != "SECRET123" {
		t.Errorf("Expected Authorization 'SECRET123', got '%v'", headers["Authorization"])
	}

	// Verify array interpolation
	endpoints, ok := resultMap["endpoints"].([]interface{})
	if !ok {
		t.Fatal("Expected endpoints to be an array")
	}

	if endpoints[0] != "api.example.com/auth" {
		t.Errorf("Expected first endpoint 'api.example.com/auth', got '%v'", endpoints[0])
	}
}

// Helper functions for test data
func intPtr(i int) *int {
	return &i
}

func int64Ptr(i int64) *int64 {
	return &i
}
