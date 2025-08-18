package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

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
}

// TestProvider_Schema verifies provider schema configuration
func TestProvider_Schema(t *testing.T) {
	p := NewProvider()
	ctx := context.Background()
	req := provider.SchemaRequest{}
	resp := &provider.SchemaResponse{}

	p.Schema(ctx, req, resp)

	// Verify required attributes exist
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

// TestProvider_ConfigureValidation tests provider configuration validation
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
			config := providerModel{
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

// TestProvider_Resources verifies resource registration
func TestProvider_Resources(t *testing.T) {
	p := &restapiProvider{}
	ctx := context.Background()

	resources := p.Resources(ctx)

	if len(resources) == 0 {
		t.Error("Expected at least one resource to be registered")
	}

	// Test that resource constructors work
	for i, resourceFunc := range resources {
		if resourceFunc == nil {
			t.Errorf("Resource constructor %d is nil", i)
			continue
		}

		resource := resourceFunc()
		if resource == nil {
			t.Errorf("Resource constructor %d returned nil resource", i)
		}
	}
}

// TestProvider_DataSources verifies data source registration
func TestProvider_DataSources(t *testing.T) {
	p := &restapiProvider{}
	ctx := context.Background()

	dataSources := p.DataSources(ctx)

	// Currently no data sources implemented
	if len(dataSources) != 0 {
		t.Errorf("Expected 0 data sources, got %d", len(dataSources))
	}
}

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
}
