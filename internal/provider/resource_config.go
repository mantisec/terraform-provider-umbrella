package provider

import (
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// -----------------------------------------------------------------------------
// Resource Configuration System
// -----------------------------------------------------------------------------

// ResourceConfig defines the configuration for a generic resource
type ResourceConfig struct {
	// Resource identification
	Name        string `json:"name"`        // Resource name (e.g., "tunnel")
	TypeName    string `json:"type_name"`   // Full type name (e.g., "restapi_tunnel")
	Description string `json:"description"` // Resource description

	// API configuration
	Endpoints EndpointConfig `json:"endpoints"`

	// Schema configuration
	Schema SchemaConfig `json:"schema"`

	// Field mappings between Terraform and API
	FieldMappings map[string]string `json:"field_mappings"`

	// Default values for optional fields
	Defaults map[string]interface{} `json:"defaults"`

	// Custom logic configuration
	CustomLogic CustomLogicConfig `json:"custom_logic"`
}

// CustomLogicConfig defines custom logic hooks and validators
type CustomLogicConfig struct {
	PreCreateValidator string `json:"pre_create_validator,omitempty"`
	PostCreateHook     string `json:"post_create_hook,omitempty"`
	PreUpdateValidator string `json:"pre_update_validator,omitempty"`
	PostUpdateHook     string `json:"post_update_hook,omitempty"`
	PreDeleteValidator string `json:"pre_delete_validator,omitempty"`
	PostDeleteHook     string `json:"post_delete_hook,omitempty"`
}

// EndpointConfig defines API endpoints for CRUD operations
type EndpointConfig struct {
	Create string `json:"create"` // POST endpoint template
	Read   string `json:"read"`   // GET endpoint template
	Update string `json:"update"` // PUT endpoint template
	Delete string `json:"delete"` // DELETE endpoint template
	List   string `json:"list"`   // Optional: GET endpoint for listing
}

// SchemaConfig defines the Terraform schema for the resource
type SchemaConfig struct {
	Attributes map[string]AttributeConfig `json:"attributes"`
}

// AttributeConfig defines a single schema attribute
type AttributeConfig struct {
	Type        string      `json:"type"`                   // "string", "int64", "bool", "list", etc.
	ElementType string      `json:"element_type,omitempty"` // For lists/sets
	Required    bool        `json:"required,omitempty"`
	Optional    bool        `json:"optional,omitempty"`
	Computed    bool        `json:"computed,omitempty"`
	Sensitive   bool        `json:"sensitive,omitempty"`
	Description string      `json:"description"`
	Default     interface{} `json:"default,omitempty"`
}

// -----------------------------------------------------------------------------
// Schema Generation Helpers
// -----------------------------------------------------------------------------

// GenerateTerraformSchema converts a SchemaConfig to terraform-plugin-framework schema
func (s *SchemaConfig) GenerateTerraformSchema() map[string]schema.Attribute {
	attrs := make(map[string]schema.Attribute)

	for name, config := range s.Attributes {
		attrs[name] = generateAttribute(config)
	}

	return attrs
}

// generateAttribute creates a schema.Attribute from an AttributeConfig
func generateAttribute(config AttributeConfig) schema.Attribute {
	switch config.Type {
	case "string":
		return schema.StringAttribute{
			Required:    config.Required,
			Optional:    config.Optional,
			Computed:    config.Computed,
			Sensitive:   config.Sensitive,
			Description: config.Description,
		}
	case "int64":
		return schema.Int64Attribute{
			Required:    config.Required,
			Optional:    config.Optional,
			Computed:    config.Computed,
			Description: config.Description,
		}
	case "bool":
		return schema.BoolAttribute{
			Required:    config.Required,
			Optional:    config.Optional,
			Computed:    config.Computed,
			Description: config.Description,
		}
	case "list":
		var elementType attr.Type = types.StringType
		if config.ElementType == "int64" {
			elementType = types.Int64Type
		} else if config.ElementType == "bool" {
			elementType = types.BoolType
		}

		return schema.ListAttribute{
			ElementType: elementType,
			Required:    config.Required,
			Optional:    config.Optional,
			Computed:    config.Computed,
			Description: config.Description,
		}
	default:
		// Default to string attribute for unknown types
		return schema.StringAttribute{
			Required:    config.Required,
			Optional:    config.Optional,
			Computed:    config.Computed,
			Sensitive:   config.Sensitive,
			Description: config.Description,
		}
	}
}
