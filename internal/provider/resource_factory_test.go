package provider

import (
	"reflect"
	"testing"
)

// TestNewResourceFactory tests resource factory creation
func TestNewResourceFactory(t *testing.T) {
	providerName := "test-provider"
	client := &BackwardCompatClient{}

	factory := NewResourceFactory(providerName, client)

	if factory == nil {
		t.Fatal("NewResourceFactory returned nil")
	}

	if factory.providerName != providerName {
		t.Errorf("Expected provider name '%s', got '%s'", providerName, factory.providerName)
	}

	if factory.client != client {
		t.Error("Expected client to be set correctly")
	}
}

// TestResourceFactory_CreateResource tests resource creation from configuration
func TestResourceFactory_CreateResource(t *testing.T) {
	factory := NewResourceFactory("test", &BackwardCompatClient{})

	config := &ResourceConfig{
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
			},
		},
	}

	resource := factory.CreateResource(config)

	if resource == nil {
		t.Fatal("CreateResource returned nil")
	}

	// Verify it's a GenericResource
	if genericResource, ok := resource.(*GenericResource); ok {
		if genericResource.config != config {
			t.Error("Expected resource to have the provided configuration")
		}
	} else {
		t.Error("Expected resource to be of type *GenericResource")
	}
}

// TestResourceFactory_GetBuiltInResourceConfigs tests built-in resource configurations
func TestResourceFactory_GetBuiltInResourceConfigs(t *testing.T) {
	factory := NewResourceFactory("testprovider", &BackwardCompatClient{})

	configs := factory.GetBuiltInResourceConfigs()

	if len(configs) == 0 {
		t.Error("Expected at least one built-in resource configuration")
	}

	// Verify tunnel resource is included
	foundTunnel := false
	for _, config := range configs {
		if config.Name == "tunnel" {
			foundTunnel = true

			// Verify basic configuration structure
			if config.TypeName != "testprovider_tunnel" {
				t.Errorf("Expected tunnel type name 'testprovider_tunnel', got '%s'", config.TypeName)
			}

			if config.Description == "" {
				t.Error("Expected tunnel description to be set")
			}

			// Verify endpoints are set
			if config.Endpoints.Create == "" {
				t.Error("Expected tunnel create endpoint to be set")
			}

			// Verify schema has required attributes
			if _, exists := config.Schema.Attributes["id"]; !exists {
				t.Error("Expected tunnel schema to have 'id' attribute")
			}

			break
		}
	}

	if !foundTunnel {
		t.Error("Expected to find tunnel resource in built-in configurations")
	}
}

// TestResourceFactory_CreateTunnelResource tests tunnel resource creation
func TestResourceFactory_CreateTunnelResource(t *testing.T) {
	factory := NewResourceFactory("testprovider", &BackwardCompatClient{})

	resource := factory.CreateTunnelResource()

	if resource == nil {
		t.Fatal("CreateTunnelResource returned nil")
	}

	// Verify it's a GenericResource with tunnel configuration
	if genericResource, ok := resource.(*GenericResource); ok {
		if genericResource.config == nil {
			t.Fatal("Expected resource to have configuration")
		}

		if genericResource.config.Name != "tunnel" {
			t.Errorf("Expected resource name 'tunnel', got '%s'", genericResource.config.Name)
		}
	} else {
		t.Error("Expected resource to be of type *GenericResource")
	}
}

// TestNewResourceRegistry tests resource registry creation
func TestNewResourceRegistry(t *testing.T) {
	factory := NewResourceFactory("test", &BackwardCompatClient{})
	registry := NewResourceRegistry(factory)

	if registry == nil {
		t.Fatal("NewResourceRegistry returned nil")
	}

	if registry.factory != factory {
		t.Error("Expected registry to have the provided factory")
	}

	if registry.resources == nil {
		t.Error("Expected resources map to be initialized")
	}

	if len(registry.resources) != 0 {
		t.Error("Expected new registry to have empty resources map")
	}
}

// TestResourceRegistry_RegisterResource tests resource registration
func TestResourceRegistry_RegisterResource(t *testing.T) {
	factory := NewResourceFactory("test", &BackwardCompatClient{})
	registry := NewResourceRegistry(factory)

	// Test valid resource registration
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
		FieldMappings: map[string]string{},
		Defaults:      map[string]interface{}{},
	}

	err := registry.RegisterResource(validConfig)
	if err != nil {
		t.Fatalf("RegisterResource failed: %v", err)
	}

	// Verify resource is registered
	if len(registry.resources) != 1 {
		t.Errorf("Expected 1 registered resource, got %d", len(registry.resources))
	}

	if registeredConfig, exists := registry.resources["test_resource"]; !exists {
		t.Error("Expected resource 'test_resource' to be registered")
	} else if registeredConfig != validConfig {
		t.Error("Expected registered config to match the provided config")
	}
}

// TestResourceRegistry_RegisterResource_ValidationErrors tests validation error handling
func TestResourceRegistry_RegisterResource_ValidationErrors(t *testing.T) {
	factory := NewResourceFactory("test", &BackwardCompatClient{})
	registry := NewResourceRegistry(factory)

	tests := []struct {
		name        string
		config      *ResourceConfig
		expectError bool
		errorMsg    string
	}{
		{
			name:        "nil config",
			config:      nil,
			expectError: true,
			errorMsg:    "resource config cannot be nil",
		},
		{
			name: "empty name",
			config: &ResourceConfig{
				Name: "",
			},
			expectError: true,
			errorMsg:    "resource name cannot be empty",
		},
		{
			name: "missing type name",
			config: &ResourceConfig{
				Name:        "test_resource",
				Description: "Test resource",
			},
			expectError: true,
			errorMsg:    "type_name is required",
		},
		{
			name: "missing create endpoint",
			config: &ResourceConfig{
				Name:        "test_resource",
				TypeName:    "test_test_resource",
				Description: "Test resource",
				Endpoints: EndpointConfig{
					Read:   "/v1/test/{id}",
					Update: "/v1/test/{id}",
					Delete: "/v1/test/{id}",
				},
			},
			expectError: true,
			errorMsg:    "create endpoint is required",
		},
		{
			name: "missing id attribute",
			config: &ResourceConfig{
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
						"name": {Type: "string", Required: true},
					},
				},
			},
			expectError: true,
			errorMsg:    "schema must include an 'id' attribute",
		},
		{
			name: "invalid field mapping",
			config: &ResourceConfig{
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
						"id": {Type: "string", Computed: true},
					},
				},
				FieldMappings: map[string]string{
					"nonexistent_field": "apiField",
				},
			},
			expectError: true,
			errorMsg:    "field mapping references non-existent attribute",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := registry.RegisterResource(tt.config)

			if tt.expectError {
				if err == nil {
					t.Error("Expected validation error, got nil")
				} else if tt.errorMsg != "" && !contains(err.Error(), tt.errorMsg) {
					t.Errorf("Expected error to contain '%s', got '%s'", tt.errorMsg, err.Error())
				}
			} else {
				if err != nil {
					t.Errorf("Expected no error, got: %v", err)
				}
			}
		})
	}
}

// TestResourceRegistry_RegisterBuiltInResources tests built-in resource registration
func TestResourceRegistry_RegisterBuiltInResources(t *testing.T) {
	factory := NewResourceFactory("test", &BackwardCompatClient{})
	registry := NewResourceRegistry(factory)

	err := registry.RegisterBuiltInResources()
	if err != nil {
		t.Fatalf("RegisterBuiltInResources failed: %v", err)
	}

	// Verify built-in resources are registered
	if len(registry.resources) == 0 {
		t.Error("Expected built-in resources to be registered")
	}

	// Verify tunnel resource is registered
	if _, exists := registry.resources["tunnel"]; !exists {
		t.Error("Expected tunnel resource to be registered")
	}
}

// TestResourceRegistry_GetResourceConstructors tests constructor generation
func TestResourceRegistry_GetResourceConstructors(t *testing.T) {
	factory := NewResourceFactory("test", &BackwardCompatClient{})
	registry := NewResourceRegistry(factory)

	// Register a test resource
	config := &ResourceConfig{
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
				"id": {Type: "string", Computed: true},
			},
		},
	}

	registry.RegisterResource(config)

	constructors := registry.GetResourceConstructors()

	if len(constructors) != 1 {
		t.Errorf("Expected 1 constructor, got %d", len(constructors))
	}

	// Test that constructor works
	if len(constructors) > 0 {
		constructor := constructors[0]
		if constructor == nil {
			t.Error("Constructor function is nil")
		} else {
			resource := constructor()
			if resource == nil {
				t.Error("Constructor returned nil resource")
			}
		}
	}
}

// TestResourceRegistry_GetRegisteredResources tests getting registered resources
func TestResourceRegistry_GetRegisteredResources(t *testing.T) {
	factory := NewResourceFactory("test", &BackwardCompatClient{})
	registry := NewResourceRegistry(factory)

	// Register multiple resources
	configs := []*ResourceConfig{
		{
			Name:        "resource1",
			TypeName:    "test_resource1",
			Description: "First resource",
			Endpoints: EndpointConfig{
				Create: "/v1/resource1",
				Read:   "/v1/resource1/{id}",
				Update: "/v1/resource1/{id}",
				Delete: "/v1/resource1/{id}",
			},
			Schema: SchemaConfig{
				Attributes: map[string]AttributeConfig{
					"id": {Type: "string", Computed: true},
				},
			},
		},
		{
			Name:        "resource2",
			TypeName:    "test_resource2",
			Description: "Second resource",
			Endpoints: EndpointConfig{
				Create: "/v1/resource2",
				Read:   "/v1/resource2/{id}",
				Update: "/v1/resource2/{id}",
				Delete: "/v1/resource2/{id}",
			},
			Schema: SchemaConfig{
				Attributes: map[string]AttributeConfig{
					"id": {Type: "string", Computed: true},
				},
			},
		},
	}

	for _, config := range configs {
		registry.RegisterResource(config)
	}

	registered := registry.GetRegisteredResources()

	if len(registered) != 2 {
		t.Errorf("Expected 2 registered resources, got %d", len(registered))
	}

	// Verify both resources are returned
	if _, exists := registered["resource1"]; !exists {
		t.Error("Expected 'resource1' in registered resources")
	}

	if _, exists := registered["resource2"]; !exists {
		t.Error("Expected 'resource2' in registered resources")
	}

	// Verify returned map is a copy (modifying it shouldn't affect registry)
	delete(registered, "resource1")

	originalRegistered := registry.GetRegisteredResources()
	if len(originalRegistered) != 2 {
		t.Error("Expected original registry to be unaffected by modifications to returned map")
	}
}

// TestExampleResourceFactoryUsage tests the example usage function
func TestExampleResourceFactoryUsage(t *testing.T) {
	client := &BackwardCompatClient{}
	providerName := "test"

	// This should not panic and should return constructors
	constructors := ExampleResourceFactoryUsage(providerName, client)

	if len(constructors) == 0 {
		t.Error("Expected at least one constructor from example usage")
	}

	// Test that constructors work
	for i, constructor := range constructors {
		if constructor == nil {
			t.Errorf("Constructor %d is nil", i)
			continue
		}

		resource := constructor()
		if resource == nil {
			t.Errorf("Constructor %d returned nil resource", i)
		}
	}
}

// Helper function to check if a string contains a substring
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr ||
		(len(s) > len(substr) &&
			(s[:len(substr)] == substr ||
				s[len(s)-len(substr):] == substr ||
				findSubstring(s, substr))))
}

func findSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// TestResourceFactoryConfigurationIntegrity tests that configurations maintain integrity
func TestResourceFactoryConfigurationIntegrity(t *testing.T) {
	factory := NewResourceFactory("test", &BackwardCompatClient{})

	// Get the tunnel config
	tunnelConfig := GetTunnelResourceConfig("test")

	// Verify that creating a resource doesn't modify the original config
	originalEndpoints := tunnelConfig.Endpoints
	resource := factory.CreateResource(tunnelConfig)

	if resource == nil {
		t.Fatal("CreateResource returned nil")
	}

	// Verify endpoints are unchanged
	if !reflect.DeepEqual(tunnelConfig.Endpoints, originalEndpoints) {
		t.Error("Expected original config to remain unchanged after resource creation")
	}
}
