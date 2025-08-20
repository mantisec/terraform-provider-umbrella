package provider

import (
	"fmt"
	"regexp"
	"strconv"

	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/mapvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
)

// SchemaGenerator converts YAML configuration to Terraform schema
type SchemaGenerator struct {
	config *ProviderConfig
}

// NewSchemaGenerator creates a new schema generator
func NewSchemaGenerator(config *ProviderConfig) *SchemaGenerator {
	return &SchemaGenerator{
		config: config,
	}
}

// GenerateProviderSchema generates the provider schema from configuration
func (sg *SchemaGenerator) GenerateProviderSchema() (schema.Schema, error) {
	if sg.config.ProviderSchema == nil {
		// Generate legacy schema for backward compatibility
		return sg.generateLegacyProviderSchema(), nil
	}

	attributes := make(map[string]schema.Attribute)

	for attrName, attrConfig := range sg.config.ProviderSchema.Attributes {
		attr, err := sg.generateAttribute(attrConfig)
		if err != nil {
			return schema.Schema{}, fmt.Errorf("error generating attribute %s: %w", attrName, err)
		}
		attributes[attrName] = attr
	}

	return schema.Schema{
		Description: sg.config.GetEffectiveDescription(),
		Attributes:  attributes,
	}, nil
}

// generateAttribute generates a single attribute from configuration
func (sg *SchemaGenerator) generateAttribute(attrConfig *ProviderAttribute) (schema.Attribute, error) {
	switch attrConfig.Type {
	case "string":
		return sg.generateStringAttribute(attrConfig)
	case "int64":
		return sg.generateInt64Attribute(attrConfig)
	case "bool":
		return sg.generateBoolAttribute(attrConfig)
	case "list":
		return sg.generateListAttribute(attrConfig)
	case "set":
		return sg.generateSetAttribute(attrConfig)
	case "map":
		return sg.generateMapAttribute(attrConfig)
	case "object":
		return sg.generateObjectAttribute(attrConfig)
	default:
		return nil, fmt.Errorf("unsupported attribute type: %s", attrConfig.Type)
	}
}

// generateStringAttribute generates a string attribute
func (sg *SchemaGenerator) generateStringAttribute(attrConfig *ProviderAttribute) (schema.Attribute, error) {
	attr := schema.StringAttribute{
		Description: attrConfig.Description,
		Optional:    attrConfig.Optional,
		Required:    attrConfig.Required,
		Sensitive:   attrConfig.Sensitive,
	}

	// Set default value
	if attrConfig.Default != nil {
		if defaultStr, ok := attrConfig.Default.(string); ok {
			attr.Default = types.StringValue(defaultStr)
		}
	}

	// Add validators
	if attrConfig.Validation != nil {
		validators, err := sg.generateStringValidators(attrConfig.Validation)
		if err != nil {
			return nil, fmt.Errorf("error generating string validators: %w", err)
		}
		attr.Validators = validators
	}

	return attr, nil
}

// generateInt64Attribute generates an int64 attribute
func (sg *SchemaGenerator) generateInt64Attribute(attrConfig *ProviderAttribute) (schema.Attribute, error) {
	attr := schema.Int64Attribute{
		Description: attrConfig.Description,
		Optional:    attrConfig.Optional,
		Required:    attrConfig.Required,
		Sensitive:   attrConfig.Sensitive,
	}

	// Set default value
	if attrConfig.Default != nil {
		switch v := attrConfig.Default.(type) {
		case int64:
			attr.Default = types.Int64Value(v)
		case int:
			attr.Default = types.Int64Value(int64(v))
		case float64: // JSON numbers are float64
			attr.Default = types.Int64Value(int64(v))
		}
	}

	// Add validators
	if attrConfig.Validation != nil {
		validators, err := sg.generateInt64Validators(attrConfig.Validation)
		if err != nil {
			return nil, fmt.Errorf("error generating int64 validators: %w", err)
		}
		attr.Validators = validators
	}

	return attr, nil
}

// generateBoolAttribute generates a bool attribute
func (sg *SchemaGenerator) generateBoolAttribute(attrConfig *ProviderAttribute) (schema.Attribute, error) {
	attr := schema.BoolAttribute{
		Description: attrConfig.Description,
		Optional:    attrConfig.Optional,
		Required:    attrConfig.Required,
		Sensitive:   attrConfig.Sensitive,
	}

	// Set default value
	if attrConfig.Default != nil {
		if defaultBool, ok := attrConfig.Default.(bool); ok {
			attr.Default = types.BoolValue(defaultBool)
		}
	}

	return attr, nil
}

// generateListAttribute generates a list attribute
func (sg *SchemaGenerator) generateListAttribute(attrConfig *ProviderAttribute) (schema.Attribute, error) {
	// For list attributes, we need to determine the element type
	// This is a simplified implementation - in practice, you might need more complex logic
	attr := schema.ListAttribute{
		Description:  attrConfig.Description,
		Optional:     attrConfig.Optional,
		Required:     attrConfig.Required,
		Sensitive:    attrConfig.Sensitive,
		ElementType:  types.StringType, // Default to string, could be configurable
	}

	// Add validators
	if attrConfig.Validation != nil {
		validators, err := sg.generateListValidators(attrConfig.Validation)
		if err != nil {
			return nil, fmt.Errorf("error generating list validators: %w", err)
		}
		attr.Validators = validators
	}

	return attr, nil
}

// generateSetAttribute generates a set attribute
func (sg *SchemaGenerator) generateSetAttribute(attrConfig *ProviderAttribute) (schema.Attribute, error) {
	attr := schema.SetAttribute{
		Description:  attrConfig.Description,
		Optional:     attrConfig.Optional,
		Required:     attrConfig.Required,
		Sensitive:    attrConfig.Sensitive,
		ElementType:  types.StringType, // Default to string, could be configurable
	}

	// Add validators
	if attrConfig.Validation != nil {
		validators, err := sg.generateSetValidators(attrConfig.Validation)
		if err != nil {
			return nil, fmt.Errorf("error generating set validators: %w", err)
		}
		attr.Validators = validators
	}

	return attr, nil
}

// generateMapAttribute generates a map attribute
func (sg *SchemaGenerator) generateMapAttribute(attrConfig *ProviderAttribute) (schema.Attribute, error) {
	attr := schema.MapAttribute{
		Description:  attrConfig.Description,
		Optional:     attrConfig.Optional,
		Required:     attrConfig.Required,
		Sensitive:    attrConfig.Sensitive,
		ElementType:  types.StringType, // Default to string, could be configurable
	}

	// Add validators
	if attrConfig.Validation != nil {
		validators, err := sg.generateMapValidators(attrConfig.Validation)
		if err != nil {
			return nil, fmt.Errorf("error generating map validators: %w", err)
		}
		attr.Validators = validators
	}

	return attr, nil
}

// generateObjectAttribute generates an object attribute (complex nested structure)
func (sg *SchemaGenerator) generateObjectAttribute(attrConfig *ProviderAttribute) (schema.Attribute, error) {
	// Object attributes require nested attribute definitions
	// This is a placeholder for complex object support
	// In practice, you'd need to parse nested attributes from configuration

	attr := schema.SingleNestedAttribute{
		Description: attrConfig.Description,
		Optional:    attrConfig.Optional,
		Required:    attrConfig.Required,
		Sensitive:   attrConfig.Sensitive,
		Attributes:  make(map[string]schema.Attribute), // Would be populated from nested config
	}

	return attr, nil
}

// generateStringValidators creates validators for string attributes
func (sg *SchemaGenerator) generateStringValidators(validation *AttributeValidation) ([]validator.String, error) {
	var validators []validator.String

	// Length validators
	if validation.MinLength != nil && validation.MaxLength != nil {
		validators = append(validators, stringvalidator.LengthBetween(*validation.MinLength, *validation.MaxLength))
	} else if validation.MinLength != nil {
		validators = append(validators, stringvalidator.LengthAtLeast(*validation.MinLength))
	} else if validation.MaxLength != nil {
		validators = append(validators, stringvalidator.LengthAtMost(*validation.MaxLength))
	}

	// Pattern validator
	if validation.Pattern != "" {
		if regex, err := regexp.Compile(validation.Pattern); err == nil {
			validators = append(validators, stringvalidator.RegexMatches(regex, "must match pattern: "+validation.Pattern))
		}
	}

	// Enum validator
	if len(validation.Enum) > 0 {
		validators = append(validators, stringvalidator.OneOf(validation.Enum...))
	}

	// Format validators
	switch validation.Format {
	case "url":
		validators = append(validators, stringvalidator.RegexMatches(
			regexp.MustCompile(`^https?://[^\s/$.?#].[^\s]*$`),
			"must be a valid URL",
		))
	case "email":
		validators = append(validators, stringvalidator.RegexMatches(
			regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`),
			"must be a valid email address",
		))
	case "cidr":
		validators = append(validators, stringvalidator.RegexMatches(
			regexp.MustCompile(`^([0-9]{1,3}\.){3}[0-9]{1,3}(\/([0-9]|[1-2][0-9]|3[0-2]))?$`),
			"must be a valid CIDR block",
		))
	case "ipv4":
		validators = append(validators, stringvalidator.RegexMatches(
			regexp.MustCompile(`^([0-9]{1,3}\.){3}[0-9]{1,3}$`),
			"must be a valid IPv4 address",
		))
	case "duration":
		// Custom duration validator could be implemented here
		validators = append(validators, stringvalidator.RegexMatches(
			regexp.MustCompile(`^([0-9]+(\.[0-9]+)?(ns|us|µs|ms|s|m|h))+$`),
			"must be a valid duration (e.g., 30s, 5m, 1h)",
		))
	}

	return validators, nil
}

// generateInt64Validators creates validators for int64 attributes
func (sg *SchemaGenerator) generateInt64Validators(validation *AttributeValidation) ([]validator.Int64, error) {
	var validators []validator.Int64

	// Range validators
	if validation.Min != nil && validation.Max != nil {
		validators = append(validators, int64validator.Between(*validation.Min, *validation.Max))
	} else if validation.Min != nil {
		validators = append(validators, int64validator.AtLeast(*validation.Min))
	} else if validation.Max != nil {
		validators = append(validators, int64validator.AtMost(*validation.Max))
	}

	return validators, nil
}

// generateListValidators creates validators for list attributes
func (sg *SchemaGenerator) generateListValidators(validation *AttributeValidation) ([]validator.List, error) {
	var validators []validator.List

	// Size validators
	if validation.MinLength != nil && validation.MaxLength != nil {
		validators = append(validators, listvalidator.SizeBetween(*validation.MinLength, *validation.MaxLength))
	} else if validation.MinLength != nil {
		validators = append(validators, listvalidator.SizeAtLeast(*validation.MinLength))
	} else if validation.MaxLength != nil {
		validators = append(validators, listvalidator.SizeAtMost(*validation.MaxLength))
	}

	return validators, nil
}

// generateSetValidators creates validators for set attributes
func (sg *SchemaGenerator) generateSetValidators(validation *AttributeValidation) ([]validator.Set, error) {
	var validators []validator.Set

	// Size validators
	if validation.MinLength != nil && validation.MaxLength != nil {
		validators = append(validators, setvalidator.SizeBetween(*validation.MinLength, *validation.MaxLength))
	} else if validation.MinLength != nil {
		validators = append(validators, setvalidator.SizeAtLeast(*validation.MinLength))
	} else if validation.MaxLength != nil {
		validators = append(validators, setvalidator.SizeAtMost(*validation.MaxLength))
	}

	return validators, nil
}

// generateMapValidators creates validators for map attributes
func (sg *SchemaGenerator) generateMapValidators(validation *AttributeValidation) ([]validator.Map, error) {
	var validators []validator.Map

	// Size validators
	if validation.MinLength != nil && validation.MaxLength != nil {
		validators = append(validators, mapvalidator.SizeBetween(*validation.MinLength, *validation.MaxLength))
	} else if validation.MinLength != nil {
		validators = append(validators, mapvalidator.SizeAtLeast(*validation.MinLength))
	} else if validation.MaxLength != nil {
		validators = append(validators, mapvalidator.SizeAtMost(*validation.MaxLength))
	}

	return validators, nil
}

// generateLegacyProviderSchema generates a hardcoded schema for backward compatibility
func (sg *SchemaGenerator) generateLegacyProviderSchema() schema.Schema {
	return schema.Schema{
		Description: sg.config.GetEffectiveDescription(),
		Attributes: map[string]schema.Attribute{
			"api_key": schema.StringAttribute{
				Required:    true,
				Sensitive:   true,
				Description: "API key for authentication (client ID).",
			},
			"api_secret": schema.StringAttribute{
				Required:    true,
				Sensitive:   true,
				Description: "API secret for authentication (client secret).",
			},
			"org_id": schema.StringAttribute{
				Required:    true,
				Description: "Organization ID.",
			},
			"base_url": schema.StringAttribute{
				Optional:    true,
				Description: "Custom API base URL.",
			},
		},
	}
}

// GenerateResourceSchema generates a resource schema from configuration
func (sg *SchemaGenerator) GenerateResourceSchema(resourceConfig *ResourceConfig) (schema.Schema, error) {
	attributes := make(map[string]schema.Attribute)

	for attrName, attrConfig := range resourceConfig.Schema.Attributes {
		var attr schema.Attribute
		var err error

		switch attrConfig.Type {
		case "string":
			attr = schema.StringAttribute{
				Description: attrConfig.Description,
				Required:    attrConfig.Required,
				Optional:    attrConfig.Optional,
				Computed:    attrConfig.Computed,
				Sensitive:   attrConfig.Sensitive,
			}
		case "int64":
			attr = schema.Int64Attribute{
				Description: attrConfig.Description,
				Required:    attrConfig.Required,
				Optional:    attrConfig.Optional,
				Computed:    attrConfig.Computed,
				Sensitive:   attrConfig.Sensitive,
			}
		case "bool":
			attr = schema.BoolAttribute{
				Description: attrConfig.Description,
				Required:    attrConfig.Required,
				Optional:    attrConfig.Optional,
				Computed:    attrConfig.Computed,
				Sensitive:   attrConfig.Sensitive,
			}
		case "list":
			attr = schema.ListAttribute{
				Description: attrConfig.Description,
				Required:    attrConfig.Required,
				Optional:    attrConfig.Optional,
				Computed:    attrConfig.Computed,
				Sensitive:   attrConfig.Sensitive,
				ElementType: sg.getElementType(attrConfig.ElementType),
			}
		default:
			return schema.Schema{}, fmt.Errorf("unsupported resource attribute type: %s", attrConfig.Type)
		}

		if err != nil {
			return schema.Schema{}, fmt.Errorf("error generating resource attribute %s: %w", attrName, err)
		}

		attributes[attrName] = attr
	}

	return schema.Schema{
		Description: resourceConfig.Description,
		Attributes:  attributes,
	}, nil
}

// getElementType converts string element type to Terraform type
func (sg *SchemaGenerator) getElementType(elementType string) types.Type {
	switch elementType {
	case "string":
		return types.StringType
	case "int64":
		return types.Int64Type
	case "bool":
		return types.BoolType
	default:
		return types.StringType // Default to string
	}
}

// ValidateSchemaConfig validates schema configuration before generation
func (sg *SchemaGenerator) ValidateSchemaConfig() error {
	if sg.config.ProviderSchema == nil {
		return nil // No validation needed for legacy schema
	}

	for attrName, attrConfig := range sg.config.ProviderSchema.Attributes {
		if attrConfig.Type == "" {
			return fmt.Errorf("attribute %s: type is required", attrName)
		}

		if !attrConfig.Required && !attrConfig.Optional {
			return fmt.Errorf("attribute %s: must be either required or optional", attrName)
		}

		if attrConfig.Required && attrConfig.Optional {
			return fmt.Errorf("attribute %s: cannot be both required and optional", attrName)
		}

		// Validate specific type constraints
		switch attrConfig.Type {
		case "list", "set", "map":
			// These types might need element type specification in the future
		case "object":
			// Object types need nested attribute definitions
		case "string", "int64", "bool":
			// Basic types are always valid
		default:
			return fmt.Errorf("attribute %s: unsupported type %s", attrName, attrConfig.Type)
		}

		// Validate validation rules
		if attrConfig.Validation != nil {
			if err := sg.validateValidationRules(attrName, attrConfig); err != nil {
				return err
			}
		}
	}

	return nil
}

// validateValidationRules validates the validation configuration
func (sg *SchemaGenerator) validateValidationRules(attrName string, attrConfig *ProviderAttribute) error {
	validation := attrConfig.Validation

	// String-specific validations
	if attrConfig.Type == "string" {
		if validation.MinLength != nil && *validation.MinLength < 0 {
			return fmt.Errorf("attribute %s: min_length must be non-negative", attrName)
		}
		if validation.MaxLength != nil && *validation.MaxLength < 0 {
			return fmt.Errorf("attribute %s: max_length must be non-negative", attrName)
		}
		if validation.MinLength != nil && validation.MaxLength != nil && *validation.MinLength > *validation.MaxLength {
			return fmt.Errorf("attribute %s: min_length cannot be greater than max_length", attrName)
		}
		if validation.Pattern != "" {
			if _, err := regexp.Compile(validation.Pattern); err != nil {
				return fmt.Errorf("attribute %s: invalid regex pattern %s: %w", attrName, validation.Pattern, err)
			}
		}
	}

	// Numeric-specific validations
	if attrConfig.Type == "int64" {
		if validation.Min != nil && validation.Max != nil && *validation.Min > *validation.Max {
			return fmt.Errorf("attribute %s: min cannot be greater than max", attrName)
		}
	}

	return nil
}
