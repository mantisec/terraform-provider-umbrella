package provider

import (
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// -----------------------------------------------------------------------------
// Resource Factory System
// -----------------------------------------------------------------------------

// ResourceFactory creates resources based on configuration
type ResourceFactory struct {
	providerName string
	client       *BackwardCompatClient
}

// NewResourceFactory creates a new resource factory
func NewResourceFactory(providerName string, client *BackwardCompatClient) *ResourceFactory {
	return &ResourceFactory{
		providerName: providerName,
		client:       client,
	}
}

// CreateResource creates a resource based on the provided configuration
func (f *ResourceFactory) CreateResource(config *ResourceConfig) resource.Resource {
	return NewGenericResource(config)
}

// GetBuiltInResourceConfigs returns configurations for built-in resources
// This demonstrates how resources can be defined through configuration rather than hardcoded
func (f *ResourceFactory) GetBuiltInResourceConfigs() []*ResourceConfig {
	return []*ResourceConfig{
		GetTunnelResourceConfig(f.providerName),
		// Additional resources can be added here or loaded from external configuration
	}
}

// CreateTunnelResource creates a tunnel resource using the new generic system
// This serves as an example of how to create resources using the factory pattern
func (f *ResourceFactory) CreateTunnelResource() resource.Resource {
	config := GetTunnelResourceConfig(f.providerName)
	return f.CreateResource(config)
}

// -----------------------------------------------------------------------------
// Resource Registry for Dynamic Registration
// -----------------------------------------------------------------------------

// ResourceRegistry manages dynamic resource registration
type ResourceRegistry struct {
	factory   *ResourceFactory
	resources map[string]*ResourceConfig
}

// NewResourceRegistry creates a new resource registry
func NewResourceRegistry(factory *ResourceFactory) *ResourceRegistry {
	return &ResourceRegistry{
		factory:   factory,
		resources: make(map[string]*ResourceConfig),
	}
}

// RegisterResource registers a resource configuration
func (r *ResourceRegistry) RegisterResource(config *ResourceConfig) error {
	if config == nil {
		return fmt.Errorf("resource config cannot be nil")
	}

	if config.Name == "" {
		return fmt.Errorf("resource name cannot be empty")
	}

	// Validate the configuration
	if err := r.validateResourceConfig(config); err != nil {
		return fmt.Errorf("invalid resource config for %s: %w", config.Name, err)
	}

	r.resources[config.Name] = config
	return nil
}

// RegisterBuiltInResources registers all built-in resource configurations
func (r *ResourceRegistry) RegisterBuiltInResources() error {
	configs := r.factory.GetBuiltInResourceConfigs()

	for _, config := range configs {
		if err := r.RegisterResource(config); err != nil {
			return fmt.Errorf("failed to register built-in resource %s: %w", config.Name, err)
		}
	}

	return nil
}

// GetResourceConstructors returns resource constructor functions for Terraform
func (r *ResourceRegistry) GetResourceConstructors() []func() resource.Resource {
	var constructors []func() resource.Resource

	for _, config := range r.resources {
		// Create a closure to capture the config for each resource
		config := config // Important: capture the loop variable
		constructors = append(constructors, func() resource.Resource {
			return r.factory.CreateResource(config)
		})
	}

	return constructors
}

// GetRegisteredResources returns a map of all registered resource configurations
func (r *ResourceRegistry) GetRegisteredResources() map[string]*ResourceConfig {
	// Return a copy to prevent external modification
	result := make(map[string]*ResourceConfig)
	for k, v := range r.resources {
		result[k] = v
	}
	return result
}

// validateResourceConfig validates a resource configuration
func (r *ResourceRegistry) validateResourceConfig(config *ResourceConfig) error {
	// Validate required fields
	if config.TypeName == "" {
		return fmt.Errorf("type_name is required")
	}

	if config.Description == "" {
		return fmt.Errorf("description is required")
	}

	// Validate endpoints
	if config.Endpoints.Create == "" {
		return fmt.Errorf("create endpoint is required")
	}

	if config.Endpoints.Read == "" {
		return fmt.Errorf("read endpoint is required")
	}

	if config.Endpoints.Update == "" {
		return fmt.Errorf("update endpoint is required")
	}

	if config.Endpoints.Delete == "" {
		return fmt.Errorf("delete endpoint is required")
	}

	// Validate schema has at least an ID attribute
	if config.Schema.Attributes == nil {
		return fmt.Errorf("schema attributes are required")
	}

	idAttr, exists := config.Schema.Attributes["id"]
	if !exists {
		return fmt.Errorf("schema must include an 'id' attribute")
	}

	if !idAttr.Computed {
		return fmt.Errorf("'id' attribute must be computed")
	}

	// Validate field mappings reference valid schema attributes
	for tfField := range config.FieldMappings {
		if _, exists := config.Schema.Attributes[tfField]; !exists {
			return fmt.Errorf("field mapping references non-existent attribute: %s", tfField)
		}
	}

	return nil
}

// -----------------------------------------------------------------------------
// Configuration Loading Helpers
// -----------------------------------------------------------------------------

// LoadResourceConfigFromFile loads a resource configuration from a file
// This is a placeholder for future file-based configuration loading
func LoadResourceConfigFromFile(filepath string) (*ResourceConfig, error) {
	// TODO: Implement YAML/JSON configuration file loading
	// For now, return an error indicating this is not yet implemented
	return nil, fmt.Errorf("file-based configuration loading not yet implemented")
}

// LoadResourceConfigsFromDirectory loads all resource configurations from a directory
// This is a placeholder for future directory-based configuration loading
func LoadResourceConfigsFromDirectory(dirpath string) ([]*ResourceConfig, error) {
	// TODO: Implement directory-based configuration loading
	// For now, return an error indicating this is not yet implemented
	return nil, fmt.Errorf("directory-based configuration loading not yet implemented")
}

// -----------------------------------------------------------------------------
// Example Usage Patterns
// -----------------------------------------------------------------------------

// ExampleResourceFactoryUsage demonstrates how to use the resource factory system
func ExampleResourceFactoryUsage(providerName string, client *BackwardCompatClient) []func() resource.Resource {
	// Create factory and registry
	factory := NewResourceFactory(providerName, client)
	registry := NewResourceRegistry(factory)

	// Register built-in resources
	if err := registry.RegisterBuiltInResources(); err != nil {
		// In production, handle this error appropriately
		panic(fmt.Sprintf("Failed to register built-in resources: %v", err))
	}

	// Create custom resource configuration (example)
	customConfig := &ResourceConfig{
		Name:        "custom_resource",
		TypeName:    providerName + "_custom_resource",
		Description: "Custom resource example",
		Endpoints: EndpointConfig{
			Create: "/v1/custom/{org_id}/resources",
			Read:   "/v1/custom/{org_id}/resources/{id}",
			Update: "/v1/custom/{org_id}/resources/{id}",
			Delete: "/v1/custom/{org_id}/resources/{id}",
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
		FieldMappings: map[string]string{},
		Defaults:      map[string]interface{}{},
	}

	// Register custom resource
	if err := registry.RegisterResource(customConfig); err != nil {
		// In production, handle this error appropriately
		panic(fmt.Sprintf("Failed to register custom resource: %v", err))
	}

	// Return resource constructors for the provider
	return registry.GetResourceConstructors()
}
