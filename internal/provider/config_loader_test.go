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
