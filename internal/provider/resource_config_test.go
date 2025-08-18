package provider

import (
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// TestGetTunnelResourceConfig tests the tunnel resource configuration
func TestGetTunnelResourceConfig(t *testing.T) {
	providerName := "testprovider"
	config := GetTunnelResourceConfig(providerName)

	if config == nil {
		t.Fatal("GetTunnelResourceConfig returned nil")
	}

	// Test basic properties
	if config.Name != "tunnel" {
		t.Errorf("Expected name 'tunnel', got '%s'", config.Name)
	}

	expectedTypeName := providerName + "_tunnel"
	if config.TypeName != expectedTypeName {
		t.Errorf("Expected type name '%s', got '%s'", expectedTypeName, config.TypeName)
	}

	if config.Description == "" {
		t.Error("Expected description to be set")
	}

	// Test endpoints
	endpoints := config.Endpoints
	if endpoints.Create == "" {
		t.Error("Expected create endpoint to be set")
	}
	if endpoints.Read == "" {
		t.Error("Expected read endpoint to be set")
	}
	if endpoints.Update == "" {
		t.Error("Expected update endpoint to be set")
	}
	if endpoints.Delete == "" {
		t.Error("Expected delete endpoint to be set")
	}

	// Verify endpoint patterns contain expected parameters
	expectedParams := []string{"{org_id}", "{id}"}
	endpointPaths := []string{endpoints.Read, endpoints.Update, endpoints.Delete}

	for _, path := range endpointPaths {
		for _, param := range expectedParams {
			if !strings.Contains(path, param) {
				t.Errorf("Expected endpoint '%s' to contain parameter '%s'", path, param)
			}
		}
	}

	// Test schema attributes
	attrs := config.Schema.Attributes
	requiredAttributes := []string{"id", "name", "site_origin_id", "device_ip", "pre_shared_key", "local_networks"}

	for _, attrName := range requiredAttributes {
		if _, exists := attrs[attrName]; !exists {
			t.Errorf("Expected attribute '%s' to exist in schema", attrName)
		}
	}

	// Test id attribute properties
	idAttr := attrs["id"]
	if idAttr.Type != "string" {
		t.Errorf("Expected id attribute type 'string', got '%s'", idAttr.Type)
	}
	if !idAttr.Computed {
		t.Error("Expected id attribute to be computed")
	}

	// Test required attributes
	requiredAttrs := map[string]string{
		"name":           "string",
		"site_origin_id": "int64",
		"device_ip":      "string",
		"pre_shared_key": "string",
		"local_networks": "list",
	}

	for attrName, expectedType := range requiredAttrs {
		attr := attrs[attrName]
		if attr.Type != expectedType {
			t.Errorf("Expected %s attribute type '%s', got '%s'", attrName, expectedType, attr.Type)
		}
		if !attr.Required {
			t.Errorf("Expected %s attribute to be required", attrName)
		}
	}

	// Test sensitive attribute
	pskAttr := attrs["pre_shared_key"]
	if !pskAttr.Sensitive {
		t.Error("Expected pre_shared_key attribute to be sensitive")
	}

	// Test list attribute
	localNetworksAttr := attrs["local_networks"]
	if localNetworksAttr.ElementType != "string" {
		t.Errorf("Expected local_networks element type 'string', got '%s'", localNetworksAttr.ElementType)
	}

	// Test optional and computed attributes
	optionalComputedAttrs := []string{"tunnel_type", "status", "tunnel_endpoint", "created_at", "updated_at"}
	for _, attrName := range optionalComputedAttrs {
		if attr, exists := attrs[attrName]; exists {
			if attrName == "tunnel_type" {
				if !attr.Optional || !attr.Computed {
					t.Errorf("Expected %s to be optional and computed", attrName)
				}
			} else {
				if !attr.Computed {
					t.Errorf("Expected %s to be computed", attrName)
				}
			}
		}
	}

	// Test field mappings
	expectedMappings := map[string]string{
		"site_origin_id":  "siteOriginId",
		"device_ip":       "deviceIp",
		"pre_shared_key":  "preSharedKey",
		"local_networks":  "localNetworks",
		"tunnel_type":     "tunnelType",
		"tunnel_endpoint": "tunnelEndpoint",
		"created_at":      "createdAt",
		"updated_at":      "updatedAt",
	}

	for tfField, apiField := range expectedMappings {
		if mapping, exists := config.FieldMappings[tfField]; !exists {
			t.Errorf("Expected field mapping for '%s'", tfField)
		} else if mapping != apiField {
			t.Errorf("Expected field mapping '%s' -> '%s', got '%s'", tfField, apiField, mapping)
		}
	}

	// Test defaults
	if defaultTunnelType, exists := config.Defaults["tunnel_type"]; !exists {
		t.Error("Expected default value for tunnel_type")
	} else if defaultTunnelType != "IPSEC" {
		t.Errorf("Expected default tunnel_type 'IPSEC', got '%v'", defaultTunnelType)
	}
}

// TestSchemaConfig_GenerateTerraformSchema tests schema generation
func TestSchemaConfig_GenerateTerraformSchema(t *testing.T) {
	schemaConfig := SchemaConfig{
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
			"count": {
				Type:        "int64",
				Optional:    true,
				Description: "Resource count",
			},
			"enabled": {
				Type:        "bool",
				Required:    true,
				Description: "Whether resource is enabled",
			},
			"tags": {
				Type:        "list",
				ElementType: "string",
				Optional:    true,
				Description: "Resource tags",
			},
			"secret": {
				Type:        "string",
				Required:    true,
				Sensitive:   true,
				Description: "Secret value",
			},
		},
	}

	terraformSchema := schemaConfig.GenerateTerraformSchema()

	// Verify all attributes are converted
	if len(terraformSchema) != len(schemaConfig.Attributes) {
		t.Errorf("Expected %d attributes in terraform schema, got %d",
			len(schemaConfig.Attributes), len(terraformSchema))
	}

	// Test string attribute
	if stringAttr, ok := terraformSchema["name"].(schema.StringAttribute); ok {
		if !stringAttr.Required {
			t.Error("Expected 'name' to be required")
		}
		if stringAttr.Description != "Resource name" {
			t.Errorf("Expected description 'Resource name', got '%s'", stringAttr.Description)
		}
	} else {
		t.Error("Expected 'name' to be StringAttribute")
	}

	// Test int64 attribute
	if int64Attr, ok := terraformSchema["count"].(schema.Int64Attribute); ok {
		if !int64Attr.Optional {
			t.Error("Expected 'count' to be optional")
		}
	} else {
		t.Error("Expected 'count' to be Int64Attribute")
	}

	// Test bool attribute
	if boolAttr, ok := terraformSchema["enabled"].(schema.BoolAttribute); ok {
		if !boolAttr.Required {
			t.Error("Expected 'enabled' to be required")
		}
	} else {
		t.Error("Expected 'enabled' to be BoolAttribute")
	}

	// Test list attribute
	if listAttr, ok := terraformSchema["tags"].(schema.ListAttribute); ok {
		if !listAttr.Optional {
			t.Error("Expected 'tags' to be optional")
		}
		if listAttr.ElementType != types.StringType {
			t.Error("Expected 'tags' element type to be StringType")
		}
	} else {
		t.Error("Expected 'tags' to be ListAttribute")
	}

	// Test sensitive attribute
	if sensitiveAttr, ok := terraformSchema["secret"].(schema.StringAttribute); ok {
		if !sensitiveAttr.Sensitive {
			t.Error("Expected 'secret' to be sensitive")
		}
	} else {
		t.Error("Expected 'secret' to be StringAttribute")
	}

	// Test computed attribute
	if computedAttr, ok := terraformSchema["id"].(schema.StringAttribute); ok {
		if !computedAttr.Computed {
			t.Error("Expected 'id' to be computed")
		}
	} else {
		t.Error("Expected 'id' to be StringAttribute")
	}
}

// TestGenerateAttribute tests individual attribute generation
func TestGenerateAttribute(t *testing.T) {
	tests := []struct {
		name           string
		config         AttributeConfig
		expectedType   string
		checkSensitive bool
		checkRequired  bool
		checkOptional  bool
		checkComputed  bool
	}{
		{
			name: "required string",
			config: AttributeConfig{
				Type:        "string",
				Required:    true,
				Description: "Test string",
			},
			expectedType:  "StringAttribute",
			checkRequired: true,
		},
		{
			name: "optional int64",
			config: AttributeConfig{
				Type:        "int64",
				Optional:    true,
				Description: "Test int64",
			},
			expectedType:  "Int64Attribute",
			checkOptional: true,
		},
		{
			name: "computed bool",
			config: AttributeConfig{
				Type:        "bool",
				Computed:    true,
				Description: "Test bool",
			},
			expectedType:  "BoolAttribute",
			checkComputed: true,
		},
		{
			name: "sensitive string",
			config: AttributeConfig{
				Type:        "string",
				Required:    true,
				Sensitive:   true,
				Description: "Test sensitive",
			},
			expectedType:   "StringAttribute",
			checkSensitive: true,
			checkRequired:  true,
		},
		{
			name: "list of strings",
			config: AttributeConfig{
				Type:        "list",
				ElementType: "string",
				Optional:    true,
				Description: "Test list",
			},
			expectedType:  "ListAttribute",
			checkOptional: true,
		},
		{
			name: "list of int64",
			config: AttributeConfig{
				Type:        "list",
				ElementType: "int64",
				Required:    true,
				Description: "Test int64 list",
			},
			expectedType:  "ListAttribute",
			checkRequired: true,
		},
		{
			name: "unknown type defaults to string",
			config: AttributeConfig{
				Type:        "unknown_type",
				Required:    true,
				Description: "Test unknown",
			},
			expectedType:  "StringAttribute",
			checkRequired: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			attr := generateAttribute(tt.config)

			// Check type
			switch tt.expectedType {
			case "StringAttribute":
				if stringAttr, ok := attr.(schema.StringAttribute); ok {
					if tt.checkRequired && !stringAttr.Required {
						t.Error("Expected attribute to be required")
					}
					if tt.checkOptional && !stringAttr.Optional {
						t.Error("Expected attribute to be optional")
					}
					if tt.checkComputed && !stringAttr.Computed {
						t.Error("Expected attribute to be computed")
					}
					if tt.checkSensitive && !stringAttr.Sensitive {
						t.Error("Expected attribute to be sensitive")
					}
					if stringAttr.Description != tt.config.Description {
						t.Errorf("Expected description '%s', got '%s'", tt.config.Description, stringAttr.Description)
					}
				} else {
					t.Errorf("Expected StringAttribute, got %T", attr)
				}

			case "Int64Attribute":
				if int64Attr, ok := attr.(schema.Int64Attribute); ok {
					if tt.checkRequired && !int64Attr.Required {
						t.Error("Expected attribute to be required")
					}
					if tt.checkOptional && !int64Attr.Optional {
						t.Error("Expected attribute to be optional")
					}
					if tt.checkComputed && !int64Attr.Computed {
						t.Error("Expected attribute to be computed")
					}
				} else {
					t.Errorf("Expected Int64Attribute, got %T", attr)
				}

			case "BoolAttribute":
				if boolAttr, ok := attr.(schema.BoolAttribute); ok {
					if tt.checkRequired && !boolAttr.Required {
						t.Error("Expected attribute to be required")
					}
					if tt.checkOptional && !boolAttr.Optional {
						t.Error("Expected attribute to be optional")
					}
					if tt.checkComputed && !boolAttr.Computed {
						t.Error("Expected attribute to be computed")
					}
				} else {
					t.Errorf("Expected BoolAttribute, got %T", attr)
				}

			case "ListAttribute":
				if listAttr, ok := attr.(schema.ListAttribute); ok {
					if tt.checkRequired && !listAttr.Required {
						t.Error("Expected attribute to be required")
					}
					if tt.checkOptional && !listAttr.Optional {
						t.Error("Expected attribute to be optional")
					}
					if tt.checkComputed && !listAttr.Computed {
						t.Error("Expected attribute to be computed")
					}

					// Check element type
					var expectedElementType interface{}
					expectedElementType = types.StringType
					if tt.config.ElementType == "int64" {
						expectedElementType = types.Int64Type
					} else if tt.config.ElementType == "bool" {
						expectedElementType = types.BoolType
					}

					if listAttr.ElementType != expectedElementType {
						t.Errorf("Expected element type %v, got %v", expectedElementType, listAttr.ElementType)
					}
				} else {
					t.Errorf("Expected ListAttribute, got %T", attr)
				}
			}
		})
	}
}

// TestResourceConfig_Validation tests resource configuration validation logic
func TestResourceConfig_Validation(t *testing.T) {
	// Test valid configuration
	validConfig := &ResourceConfig{
		Name:        "test_resource",
		TypeName:    "test_test_resource",
		Description: "Test resource",
		Endpoints: EndpointConfig{
			Create: "/v1/test",
			Read:   "/v1/test/{id}",
			Update: "/v1/test/{id}",
			Delete: "/v1/test/{id}",
		},
		Schema: SchemaConfig{
			Attributes: map[string]AttributeConfig{
				"id": {
					Type:     "string",
					Computed: true,
				},
				"name": {
					Type:     "string",
					Required: true,
				},
			},
		},
		FieldMappings: map[string]string{
			"name": "resourceName",
		},
		Defaults: map[string]interface{}{
			"enabled": true,
		},
	}

	// This configuration should be valid for registration
	if validConfig.Name == "" {
		t.Error("Valid configuration should have name set")
	}

	if validConfig.TypeName == "" {
		t.Error("Valid configuration should have type name set")
	}

	if len(validConfig.Schema.Attributes) == 0 {
		t.Error("Valid configuration should have schema attributes")
	}

	// Verify id attribute exists and is computed
	if idAttr, exists := validConfig.Schema.Attributes["id"]; exists {
		if !idAttr.Computed {
			t.Error("ID attribute should be computed")
		}
	} else {
		t.Error("Valid configuration should have id attribute")
	}
}

// TestEndpointConfig_Structure tests endpoint configuration structure
func TestEndpointConfig_Structure(t *testing.T) {
	endpoints := EndpointConfig{
		Create: "/v1/resources",
		Read:   "/v1/resources/{id}",
		Update: "/v1/resources/{id}",
		Delete: "/v1/resources/{id}",
		List:   "/v1/resources",
	}

	// Verify all CRUD operations are defined
	if endpoints.Create == "" {
		t.Error("Create endpoint should be defined")
	}
	if endpoints.Read == "" {
		t.Error("Read endpoint should be defined")
	}
	if endpoints.Update == "" {
		t.Error("Update endpoint should be defined")
	}
	if endpoints.Delete == "" {
		t.Error("Delete endpoint should be defined")
	}

	// List endpoint is optional
	if endpoints.List == "" {
		t.Log("List endpoint is not defined (this is optional)")
	}

	// Verify parameterized endpoints contain {id} placeholder
	parameterizedEndpoints := []string{endpoints.Read, endpoints.Update, endpoints.Delete}
	for i, endpoint := range parameterizedEndpoints {
		if !strings.Contains(endpoint, "{id}") {
			operations := []string{"Read", "Update", "Delete"}
			t.Errorf("%s endpoint should contain {id} parameter: %s", operations[i], endpoint)
		}
	}
}

// TestAttributeConfig_Types tests various attribute configuration types
func TestAttributeConfig_Types(t *testing.T) {
	testCases := []struct {
		name   string
		config AttributeConfig
		valid  bool
	}{
		{
			name: "string attribute",
			config: AttributeConfig{
				Type:        "string",
				Required:    true,
				Description: "String field",
			},
			valid: true,
		},
		{
			name: "int64 attribute",
			config: AttributeConfig{
				Type:        "int64",
				Optional:    true,
				Description: "Integer field",
			},
			valid: true,
		},
		{
			name: "bool attribute",
			config: AttributeConfig{
				Type:        "bool",
				Computed:    true,
				Description: "Boolean field",
			},
			valid: true,
		},
		{
			name: "list attribute",
			config: AttributeConfig{
				Type:        "list",
				ElementType: "string",
				Optional:    true,
				Description: "List field",
			},
			valid: true,
		},
		{
			name: "sensitive string",
			config: AttributeConfig{
				Type:        "string",
				Required:    true,
				Sensitive:   true,
				Description: "Sensitive field",
			},
			valid: true,
		},
		{
			name: "computed with default",
			config: AttributeConfig{
				Type:        "string",
				Computed:    true,
				Description: "Computed field",
				Default:     "default_value",
			},
			valid: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Test that the configuration has expected properties
			if tc.config.Type == "" {
				t.Error("Attribute type should not be empty")
			}

			if tc.config.Description == "" {
				t.Error("Attribute description should not be empty")
			}

			// Test mutual exclusivity of Required/Optional/Computed
			flags := []bool{tc.config.Required, tc.config.Optional, tc.config.Computed}
			trueCount := 0
			for _, flag := range flags {
				if flag {
					trueCount++
				}
			}

			// At least one should be true, but typically not more than two
			// (Computed can be combined with Optional)
			if trueCount == 0 {
				t.Error("At least one of Required, Optional, or Computed should be true")
			}

			// Verify list attributes have element type
			if tc.config.Type == "list" && tc.config.ElementType == "" {
				t.Error("List attributes should have ElementType specified")
			}
		})
	}
}
