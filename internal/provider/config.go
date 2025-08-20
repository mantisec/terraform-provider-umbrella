package provider

import "time"

// Enhanced configuration structures supporting the flexible architecture design

// ProviderConfig holds the enhanced provider configuration structure
type ProviderConfig struct {
	// Provider identity
	Metadata ProviderMetadata `json:"metadata" yaml:"metadata"`

	// Multi-API support
	APIs map[string]*APIEndpointConfig `json:"apis" yaml:"apis"`

	// Authentication framework
	Authentication AuthenticationFramework `json:"authentication" yaml:"authentication"`

	// Configuration-driven provider schema
	ProviderSchema *ProviderSchemaConfig `json:"provider_schema" yaml:"provider_schema"`

	// Extended type system
	TypeDefinitions *TypeDefinitions `json:"type_definitions" yaml:"type_definitions"`

	// Flexible resource discovery
	Resources *ResourcesConfig `json:"resources" yaml:"resources"`

	// Global configuration
	Global *GlobalConfig `json:"global" yaml:"global"`

	// Environment variable configuration
	Environment *EnvironmentConfig `json:"environment" yaml:"environment"`

	// Extension points
	Extensions *ExtensionsConfig `json:"extensions" yaml:"extensions"`

	// Legacy fields for backward compatibility
	Name           string            `json:"name,omitempty" yaml:"name,omitempty"`
	Version        string            `json:"version,omitempty" yaml:"version,omitempty"`
	Description    string            `json:"description,omitempty" yaml:"description,omitempty"`
	BaseURL        string            `json:"base_url,omitempty" yaml:"base_url,omitempty"`
	Timeout        string            `json:"timeout,omitempty" yaml:"timeout,omitempty"`
	AuthType       string            `json:"auth_type,omitempty" yaml:"auth_type,omitempty"`
	DefaultHeaders map[string]string `json:"default_headers,omitempty" yaml:"default_headers,omitempty"`
}

// ProviderMetadata contains provider identity information
type ProviderMetadata struct {
	Name        string `json:"name" yaml:"name"`
	Version     string `json:"version" yaml:"version"`
	Description string `json:"description" yaml:"description"`
	Namespace   string `json:"namespace,omitempty" yaml:"namespace,omitempty"`
}

// APIEndpointConfig represents configuration for a single API endpoint
type APIEndpointConfig struct {
	BaseURL      string            `json:"base_url" yaml:"base_url"`
	Timeout      time.Duration     `json:"timeout" yaml:"timeout"`
	RetryPolicy  *RetryPolicyConfig `json:"retry_policy,omitempty" yaml:"retry_policy,omitempty"`
	DefaultHeaders map[string]string `json:"default_headers,omitempty" yaml:"default_headers,omitempty"`
	TLS          *TLSConfig        `json:"tls,omitempty" yaml:"tls,omitempty"`
}

// RetryPolicyConfig defines retry behavior for API requests
type RetryPolicyConfig struct {
	MaxAttempts        int           `json:"max_attempts" yaml:"max_attempts"`
	InitialDelay       time.Duration `json:"initial_delay" yaml:"initial_delay"`
	MaxDelay           time.Duration `json:"max_delay" yaml:"max_delay"`
	BackoffMultiplier  float64       `json:"backoff_multiplier" yaml:"backoff_multiplier"`
}

// TLSConfig defines TLS-specific configuration
type TLSConfig struct {
	InsecureSkipVerify bool   `json:"insecure_skip_verify,omitempty" yaml:"insecure_skip_verify,omitempty"`
	CertFile           string `json:"cert_file,omitempty" yaml:"cert_file,omitempty"`
	KeyFile            string `json:"key_file,omitempty" yaml:"key_file,omitempty"`
	CAFile             string `json:"ca_file,omitempty" yaml:"ca_file,omitempty"`
}

// AuthenticationFramework contains all authentication configuration
type AuthenticationFramework struct {
	Providers map[string]*AuthenticationConfig `json:"providers" yaml:"providers"`
	Defaults  map[string]string                `json:"defaults" yaml:"defaults"`
}

// AuthenticationConfig represents a single authentication provider configuration
type AuthenticationConfig struct {
	Type      string                 `json:"type" yaml:"type"`
	APIRef    string                 `json:"api_ref" yaml:"api_ref"`
	Config    map[string]interface{} `json:"config" yaml:"config"`
	Timeout   time.Duration          `json:"timeout,omitempty" yaml:"timeout,omitempty"`
}

// ProviderSchemaConfig defines the dynamic provider schema
type ProviderSchemaConfig struct {
	Attributes map[string]*ProviderAttribute `json:"attributes" yaml:"attributes"`
}

// ProviderAttribute defines a single provider schema attribute
type ProviderAttribute struct {
	Type        string                 `json:"type" yaml:"type"`
	Required    bool                   `json:"required,omitempty" yaml:"required,omitempty"`
	Optional    bool                   `json:"optional,omitempty" yaml:"optional,omitempty"`
	Sensitive   bool                   `json:"sensitive,omitempty" yaml:"sensitive,omitempty"`
	Description string                 `json:"description" yaml:"description"`
	EnvVar      string                 `json:"env_var,omitempty" yaml:"env_var,omitempty"`
	Default     interface{}            `json:"default,omitempty" yaml:"default,omitempty"`
	Validation  *AttributeValidation   `json:"validation,omitempty" yaml:"validation,omitempty"`
}

// AttributeValidation defines validation rules for provider attributes
type AttributeValidation struct {
	MinLength *int    `json:"min_length,omitempty" yaml:"min_length,omitempty"`
	MaxLength *int    `json:"max_length,omitempty" yaml:"max_length,omitempty"`
	Min       *int64  `json:"min,omitempty" yaml:"min,omitempty"`
	Max       *int64  `json:"max,omitempty" yaml:"max,omitempty"`
	Pattern   string  `json:"pattern,omitempty" yaml:"pattern,omitempty"`
	Format    string  `json:"format,omitempty" yaml:"format,omitempty"`
	Enum      []string `json:"enum,omitempty" yaml:"enum,omitempty"`
}

// TypeDefinitions contains custom type definitions
type TypeDefinitions struct {
	CustomTypes map[string]*CustomType `json:"custom_types,omitempty" yaml:"custom_types,omitempty"`
}

// CustomType defines a custom type with validation
type CustomType struct {
	BaseType   string               `json:"base_type" yaml:"base_type"`
	ElementType string              `json:"element_type,omitempty" yaml:"element_type,omitempty"`
	Validation *AttributeValidation `json:"validation,omitempty" yaml:"validation,omitempty"`
}

// ResourcesConfig defines resource discovery and registration
type ResourcesConfig struct {
	Discovery *ResourceDiscovery `json:"discovery,omitempty" yaml:"discovery,omitempty"`
	Builtin   []string           `json:"builtin,omitempty" yaml:"builtin,omitempty"`
}

// ResourceDiscovery defines methods for discovering resources
type ResourceDiscovery struct {
	Methods []*DiscoveryMethod `json:"methods,omitempty" yaml:"methods,omitempty"`
}

// DiscoveryMethod defines a single resource discovery method
type DiscoveryMethod struct {
	Type      string   `json:"type" yaml:"type"` // directory, glob, explicit
	Path      string   `json:"path,omitempty" yaml:"path,omitempty"`
	Pattern   string   `json:"pattern,omitempty" yaml:"pattern,omitempty"`
	Recursive bool     `json:"recursive,omitempty" yaml:"recursive,omitempty"`
	Files     []string `json:"files,omitempty" yaml:"files,omitempty"`
}

// GlobalConfig contains global provider settings
type GlobalConfig struct {
	DefaultHeaders      map[string]string    `json:"default_headers,omitempty" yaml:"default_headers,omitempty"`
	RequestMiddleware   []*MiddlewareConfig  `json:"request_middleware,omitempty" yaml:"request_middleware,omitempty"`
	ResponseMiddleware  []*MiddlewareConfig  `json:"response_middleware,omitempty" yaml:"response_middleware,omitempty"`
}

// MiddlewareConfig defines middleware configuration
type MiddlewareConfig struct {
	Type   string                 `json:"type" yaml:"type"`
	Config map[string]interface{} `json:"config,omitempty" yaml:"config,omitempty"`
}

// EnvironmentConfig defines environment variable handling
type EnvironmentConfig struct {
	VariablePrefix string            `json:"variable_prefix,omitempty" yaml:"variable_prefix,omitempty"`
	AllowOverride  bool              `json:"allow_override,omitempty" yaml:"allow_override,omitempty"`
	RequiredVars   []string          `json:"required_vars,omitempty" yaml:"required_vars,omitempty"`
	Interpolation  *InterpolationConfig `json:"interpolation,omitempty" yaml:"interpolation,omitempty"`
}

// InterpolationConfig defines environment variable interpolation settings
type InterpolationConfig struct {
	Enabled       bool   `json:"enabled" yaml:"enabled"`
	Syntax        string `json:"syntax,omitempty" yaml:"syntax,omitempty"`
	DefaultSyntax string `json:"default_syntax,omitempty" yaml:"default_syntax,omitempty"`
}

// ExtensionsConfig defines extension points
type ExtensionsConfig struct {
	AuthProviders      []*ExtensionConfig `json:"auth_providers,omitempty" yaml:"auth_providers,omitempty"`
	FieldTransformers  []*ExtensionConfig `json:"field_transformers,omitempty" yaml:"field_transformers,omitempty"`
	Validators         []*ExtensionConfig `json:"validators,omitempty" yaml:"validators,omitempty"`
}

// ExtensionConfig defines a single extension
type ExtensionConfig struct {
	Name     string `json:"name" yaml:"name"`
	Module   string `json:"module,omitempty" yaml:"module,omitempty"`
	Version  string `json:"version,omitempty" yaml:"version,omitempty"`
	Function string `json:"function,omitempty" yaml:"function,omitempty"`
}

// DefaultConfig returns a basic default configuration for backward compatibility
func DefaultConfig() *ProviderConfig {
	return &ProviderConfig{
		Name:        "restapi",
		Version:     "1.0.0",
		Description: "Generic REST API Provider for Terraform",
		BaseURL:     "https://api.umbrella.com", // Default Umbrella API URL
		Timeout:     "30s",
		AuthType:    "oauth2_client_credentials",
		DefaultHeaders: map[string]string{
			"User-Agent": "terraform-provider-restapi/1.0.0",
			"Accept":     "application/json",
		},
	}
}

// IsEnhanced returns true if this configuration uses the new enhanced format
func (c *ProviderConfig) IsEnhanced() bool {
	return c.Metadata.Name != "" || len(c.APIs) > 0 || len(c.Authentication.Providers) > 0
}

// GetEffectiveName returns the provider name, preferring enhanced metadata
func (c *ProviderConfig) GetEffectiveName() string {
	if c.Metadata.Name != "" {
		return c.Metadata.Name
	}
	return c.Name
}

// GetEffectiveVersion returns the provider version, preferring enhanced metadata
func (c *ProviderConfig) GetEffectiveVersion() string {
	if c.Metadata.Version != "" {
		return c.Metadata.Version
	}
	return c.Version
}

// GetEffectiveDescription returns the provider description, preferring enhanced metadata
func (c *ProviderConfig) GetEffectiveDescription() string {
	if c.Metadata.Description != "" {
		return c.Metadata.Description
	}
	return c.Description
}

// GetPrimaryAPIConfig returns the primary API configuration
func (c *ProviderConfig) GetPrimaryAPIConfig() *APIEndpointConfig {
	if len(c.APIs) > 0 {
		if primary, exists := c.APIs["primary"]; exists {
			return primary
		}
		// Return first API if no primary defined
		for _, api := range c.APIs {
			return api
		}
	}
	// Fallback to legacy configuration
	if c.BaseURL != "" {
		timeout, _ := time.ParseDuration(c.Timeout)
		if timeout == 0 {
			timeout = 30 * time.Second
		}
		return &APIEndpointConfig{
			BaseURL: c.BaseURL,
			Timeout: timeout,
			DefaultHeaders: c.DefaultHeaders,
		}
	}
	return nil
}
