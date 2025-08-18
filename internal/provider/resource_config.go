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
// Built-in Resource Configurations
// -----------------------------------------------------------------------------

// GetTunnelResourceConfig returns the configuration for tunnel resources
// This serves as an example of how resources can be defined through configuration
func GetTunnelResourceConfig(providerName string) *ResourceConfig {
	return &ResourceConfig{
		Name:        "tunnel",
		TypeName:    providerName + "_tunnel",
		Description: "Manages API tunnels for secure connectivity",

		Endpoints: EndpointConfig{
			Create: "/v2/organizations/{org_id}/secureinternetgateway/ipsec/sites",
			Read:   "/v2/organizations/{org_id}/secureinternetgateway/ipsec/sites/{id}",
			Update: "/v2/organizations/{org_id}/secureinternetgateway/ipsec/sites/{id}",
			Delete: "/v2/organizations/{org_id}/secureinternetgateway/ipsec/sites/{id}",
		},

		Schema: SchemaConfig{
			Attributes: map[string]AttributeConfig{
				"id": {
					Type:        "string",
					Computed:    true,
					Description: "Unique identifier of the resource",
				},
				"name": {
					Type:        "string",
					Required:    true,
					Description: "Name of the resource",
				},
				"site_origin_id": {
					Type:        "int64",
					Required:    true,
					Description: "Site origin ID to associate with the resource",
				},
				"device_ip": {
					Type:        "string",
					Required:    true,
					Description: "IP address of the device",
				},
				"pre_shared_key": {
					Type:        "string",
					Required:    true,
					Sensitive:   true,
					Description: "Pre-shared key for authentication",
				},
				"local_networks": {
					Type:        "list",
					ElementType: "string",
					Required:    true,
					Description: "List of local network CIDR blocks",
				},
				"tunnel_type": {
					Type:        "string",
					Optional:    true,
					Computed:    true,
					Description: "Type of tunnel (default: IPSEC)",
					Default:     "IPSEC",
				},
				"status": {
					Type:        "string",
					Computed:    true,
					Description: "Current status of the resource",
				},
				"tunnel_endpoint": {
					Type:        "string",
					Computed:    true,
					Description: "Endpoint IP address for configuration",
				},
				"created_at": {
					Type:        "string",
					Computed:    true,
					Description: "Creation timestamp in ISO 8601 format",
				},
				"updated_at": {
					Type:        "string",
					Computed:    true,
					Description: "Last update timestamp in ISO 8601 format",
				},
			},
		},

		FieldMappings: map[string]string{
			"site_origin_id":  "siteOriginId",
			"device_ip":       "deviceIp",
			"pre_shared_key":  "preSharedKey",
			"local_networks":  "localNetworks",
			"tunnel_type":     "tunnelType",
			"tunnel_endpoint": "tunnelEndpoint",
			"created_at":      "createdAt",
			"updated_at":      "updatedAt",
		},

		Defaults: map[string]interface{}{
			"tunnel_type": "IPSEC",
		},
	}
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
