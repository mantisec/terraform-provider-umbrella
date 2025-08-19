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
	client       *APIClient
}

// NewResourceFactory creates a new resource factory
func NewResourceFactory(providerName string, client *APIClient) *ResourceFactory {
	return &ResourceFactory{
		providerName: providerName,
		client:       client,
	}
}

// CreateResource creates a resource based on the provided configuration
func (f *ResourceFactory) CreateResource(config *ResourceConfig) resource.Resource {
	resource := &GenericResource{
		client: f.client,
		config: config,
	}
	return resource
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
// Note: Configuration loading functions are implemented in config_loader.go

// -----------------------------------------------------------------------------
// Example Usage Patterns
// -----------------------------------------------------------------------------

// ExampleResourceFactoryUsage demonstrates how to use the resource factory system
func ExampleResourceFactoryUsage(providerName string, client *APIClient) []func() resource.Resource {
	// Create factory and registry
	factory := NewResourceFactory(providerName, client)
	registry := NewResourceRegistry(factory)

	// Load resource configurations from directory
	configs, err := LoadResourceConfigsFromDirectory("configs/resources")
	if err != nil {
		// Return empty slice if configs can't be loaded (e.g., during testing)
		return []func() resource.Resource{}
	}

	// Register loaded configurations
	for _, config := range configs {
		if err := registry.RegisterResource(config); err != nil {
			// In production, handle this error appropriately
			panic(fmt.Sprintf("Failed to register resource %s: %v", config.Name, err))
		}
	}

	// Return resource constructors for the provider
	return registry.GetResourceConstructors()
}
