package provider

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	pschema "github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// -----------------------------------------------------------------------------
// Enhanced Provider Implementation with Flexible Architecture
// -----------------------------------------------------------------------------

// enhancedProviderModel represents the enhanced provider configuration model
type enhancedProviderModel struct {
	// Legacy fields for backward compatibility
	APIKey    types.String `tfsdk:"api_key"`
	APISecret types.String `tfsdk:"api_secret"`
	OrgID     types.String `tfsdk:"org_id"`
	BaseURL   types.String `tfsdk:"base_url"`

	// Enhanced fields (dynamically populated based on configuration)
	// These will be populated dynamically based on the provider schema configuration
}

// enhancedProvider represents the enhanced terraform provider with flexible architecture
type enhancedProvider struct {
	// Enhanced components
	config          *ProviderConfig
	multiAPIClient  *MultiAPIClient
	authManager     *AuthenticationManager
	schemaGenerator *SchemaGenerator
	resourceFactory *EnhancedResourceFactory

	// Legacy compatibility
	legacyClient *APIClient

	// Provider metadata
	version string
}

// EnhancedResourceFactory extends the resource factory for multi-API support
type EnhancedResourceFactory struct {
	providerName   string
	multiAPIClient *MultiAPIClient
	legacyClient   *APIClient // For backward compatibility
}

// NewEnhancedResourceFactory creates a new enhanced resource factory
func NewEnhancedResourceFactory(providerName string, multiAPIClient *MultiAPIClient, legacyClient *APIClient) *EnhancedResourceFactory {
	return &EnhancedResourceFactory{
		providerName:   providerName,
		multiAPIClient: multiAPIClient,
		legacyClient:   legacyClient,
	}
}

// CreateResource creates a resource with the appropriate client
func (f *EnhancedResourceFactory) CreateResource(config *ResourceConfig) resource.Resource {
	// Use enhanced multi-API client if available, otherwise fallback to legacy client
	if f.multiAPIClient != nil {
		return &GenericResource{
			config:         config,
			multiAPIClient: f.multiAPIClient,
		}
	} else {
		return &GenericResource{
			client: f.legacyClient,
			config: config,
		}
	}
}

// NewProvider creates a new enhanced terraform provider instance
func NewProvider() provider.Provider {
	return NewProviderWithVersion("dev")
}

// NewProviderWithVersion creates a new provider with a specific version
func NewProviderWithVersion(version string) provider.Provider {
	return &enhancedProvider{
		version: version,
	}
}

// -----------------------------------------------------------------------------
// Provider Implementation - Terraform Plugin Framework Integration
// -----------------------------------------------------------------------------

// Metadata sets the provider type name and version
func (p *enhancedProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	// Load configuration to get provider name, use default if loading fails
	configPath := "configs/provider.yaml"
	if envPath := os.Getenv("TERRAFORM_PROVIDER_CONFIG"); envPath != "" {
		configPath = envPath
	}

	if config, err := LoadProviderConfig(configPath); err == nil {
		resp.TypeName = config.GetEffectiveName()
		resp.Version = p.version
		// Store config for use in other methods
		p.config = config
	} else {
		// Fallback to default values for backward compatibility
		resp.TypeName = "restapi"
		resp.Version = p.version
		p.config = DefaultConfig()
	}
}

// Schema defines the provider schema using dynamic generation
func (p *enhancedProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	// Ensure config is loaded
	if p.config == nil {
		configPath := "configs/provider.yaml"
		if envPath := os.Getenv("TERRAFORM_PROVIDER_CONFIG"); envPath != "" {
			configPath = envPath
		}

		config, err := LoadProviderConfig(configPath)
		if err != nil {
			// Use default config for backward compatibility
			config = DefaultConfig()
		}
		p.config = config
	}

	// Create schema generator
	p.schemaGenerator = NewSchemaGenerator(p.config)

	// Validate schema configuration before generation
	if err := p.schemaGenerator.ValidateSchemaConfig(); err != nil {
		resp.Diagnostics.AddError("Schema Configuration Validation Failed",
			fmt.Sprintf("Provider schema configuration is invalid: %s", err.Error()))
		return
	}

	// Generate schema dynamically from configuration
	schema, err := p.schemaGenerator.GenerateProviderSchema()
	if err != nil {
		resp.Diagnostics.AddError("Schema Generation Failed",
			fmt.Sprintf("Failed to generate provider schema: %s", err.Error()))
		return
	}

	resp.Schema = schema
}

// Configure initializes the provider with enhanced configuration and client factory
func (p *enhancedProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	// Parse provider configuration
	var cfg enhancedProviderModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &cfg)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Create provider data interface for configuration access
	providerData := &TerraformProviderData{
		apiKey:    cfg.APIKey.ValueString(),
		apiSecret: cfg.APISecret.ValueString(),
		orgID:     cfg.OrgID.ValueString(),
		baseURL:   cfg.BaseURL.ValueString(),
	}

	// Determine if we're using enhanced or legacy configuration
	if p.config.IsEnhanced() {
		// Enhanced configuration path
		if err := p.configureEnhancedProvider(ctx, providerData, resp); err != nil {
			resp.Diagnostics.AddError("Enhanced Provider Configuration Failed", err.Error())
			return
		}
	} else {
		// Legacy configuration path for backward compatibility
		if err := p.configureLegacyProvider(ctx, providerData, resp); err != nil {
			resp.Diagnostics.AddError("Legacy Provider Configuration Failed", err.Error())
			return
		}
	}
}

// configureEnhancedProvider sets up the provider using the enhanced architecture
func (p *enhancedProvider) configureEnhancedProvider(ctx context.Context, providerData ProviderData, resp *provider.ConfigureResponse) error {
	// Create multi-API client with authentication framework
	multiAPIClient, err := NewEnhancedMultiAPIClient(p.config, providerData)
	if err != nil {
		return fmt.Errorf("failed to create enhanced multi-API client: %w", err)
	}

	// Store enhanced client and auth manager
	p.multiAPIClient = multiAPIClient
	p.authManager = multiAPIClient.authManager

	// Create enhanced resource factory
	p.resourceFactory = NewEnhancedResourceFactory(
		p.config.GetEffectiveName(),
		p.multiAPIClient,
		nil, // No legacy client in enhanced mode
	)

	// Set resource and data source data to the multi-API client
	resp.ResourceData = multiAPIClient
	resp.DataSourceData = multiAPIClient

	// Perform health checks on all APIs
	if err := p.performHealthChecks(ctx); err != nil {
		resp.Diagnostics.AddWarning("API Health Check Warning",
			fmt.Sprintf("Some APIs may not be fully functional: %s", err.Error()))
	}

	return nil
}

// configureLegacyProvider sets up the provider using legacy configuration for backward compatibility
func (p *enhancedProvider) configureLegacyProvider(ctx context.Context, providerData ProviderData, resp *provider.ConfigureResponse) error {
	// Extract legacy configuration values
	apiKey, _ := providerData.GetString("api_key")
	apiSecret, _ := providerData.GetString("api_secret")
	orgID, _ := providerData.GetString("org_id")
	baseURL, _ := providerData.GetString("base_url")

	// Use default base URL if not provided
	if baseURL == "" {
		if p.config.BaseURL != "" {
			baseURL = p.config.BaseURL
		} else {
			baseURL = "https://api.umbrella.com" // Default Umbrella API URL
		}
	}

	// Create legacy API client
	legacyClient, err := NewAPIClient(ctx, apiKey, apiSecret, orgID, baseURL)
	if err != nil {
		return fmt.Errorf("failed to create legacy API client: %w", err)
	}

	// Store legacy client
	p.legacyClient = legacyClient

	// Create resource factory with legacy client
	p.resourceFactory = NewEnhancedResourceFactory(
		p.config.GetEffectiveName(),
		nil, // No multi-API client in legacy mode
		legacyClient,
	)

	// Set resource and data source data to legacy client for backward compatibility
	resp.ResourceData = legacyClient
	resp.DataSourceData = legacyClient

	return nil
}

// performHealthChecks performs health checks on all configured APIs
func (p *enhancedProvider) performHealthChecks(ctx context.Context) error {
	if p.multiAPIClient == nil {
		return nil // No health checks needed for legacy mode
	}

	var errors []error

	// Check each API endpoint
	for apiRef, client := range p.multiAPIClient.clients {
		if err := client.HealthCheck(ctx); err != nil {
			errors = append(errors, fmt.Errorf("API %s health check failed: %w", apiRef, err))
		}
	}

	if len(errors) > 0 {
		return fmt.Errorf("health check failures: %v", errors)
	}

	return nil
}

// Resources returns the list of resources supported by this provider using configurable discovery
func (p *enhancedProvider) Resources(_ context.Context) []func() resource.Resource {
	if p.resourceFactory == nil {
		// Provider not configured yet, return empty list
		return []func() resource.Resource{}
	}

	// Create resource registry
	registry := NewResourceRegistry(&ResourceFactory{
		providerName: p.config.GetEffectiveName(),
		client:       p.legacyClient, // For backward compatibility with existing registry
	})

	// Determine resource discovery paths
	resourcePaths := p.getResourceDiscoveryPaths()

	// Load resources from all discovery paths
	var allConfigs []*ResourceConfig
	for _, path := range resourcePaths {
		if configs, err := p.loadResourcesFromPath(path); err == nil {
			allConfigs = append(allConfigs, configs...)
		}
		// Continue loading other paths even if one fails
	}

	// Register loaded configurations
	for _, config := range allConfigs {
		if err := registry.RegisterResource(config); err != nil {
			// Log error but continue with other resources
			continue
		}
	}

	// Return enhanced resource constructors
	var constructors []func() resource.Resource
	for _, config := range allConfigs {
		config := config // Capture loop variable
		constructors = append(constructors, func() resource.Resource {
			return p.resourceFactory.CreateResource(config)
		})
	}

	return constructors
}

// getResourceDiscoveryPaths returns the paths to discover resources from
func (p *enhancedProvider) getResourceDiscoveryPaths() []string {
	var paths []string

	// Enhanced configuration resource discovery
	if p.config.Resources != nil && p.config.Resources.Discovery != nil {
		for _, method := range p.config.Resources.Discovery.Methods {
			switch method.Type {
			case "directory":
				paths = append(paths, method.Path)
			case "explicit":
				paths = append(paths, method.Files...)
			}
		}
	}

	// Fallback to default path if no enhanced discovery configured
	if len(paths) == 0 {
		paths = append(paths, "configs/resources")
	}

	return paths
}

// loadResourcesFromPath loads resource configurations from a specific path
func (p *enhancedProvider) loadResourcesFromPath(path string) ([]*ResourceConfig, error) {
	// Check if path is a directory or file
	info, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("failed to access path %s: %w", path, err)
	}

	if info.IsDir() {
		return LoadResourceConfigsFromDirectory(path)
	} else if filepath.Ext(path) == ".yaml" || filepath.Ext(path) == ".yml" {
		config, err := LoadResourceConfigFromFile(path)
		if err != nil {
			return nil, err
		}
		return []*ResourceConfig{config}, nil
	}

	return nil, fmt.Errorf("unsupported resource configuration path: %s", path)
}

// DataSources returns the list of data sources supported by this provider
func (p *enhancedProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	// Data sources not implemented yet, but structure is ready for future enhancement
	return nil
}

// -----------------------------------------------------------------------------
// Provider Data Implementation for Enhanced Architecture
// -----------------------------------------------------------------------------

// TerraformProviderData implements the ProviderData interface for terraform values
type TerraformProviderData struct {
	apiKey    string
	apiSecret string
	orgID     string
	baseURL   string
}

// GetString retrieves a string value from provider data
func (pd *TerraformProviderData) GetString(key string) (string, bool) {
	switch key {
	case "api_key":
		return pd.apiKey, pd.apiKey != ""
	case "api_secret":
		return pd.apiSecret, pd.apiSecret != ""
	case "org_id", "primary_org_id":
		return pd.orgID, pd.orgID != ""
	case "base_url":
		return pd.baseURL, pd.baseURL != ""
	default:
		return "", false
	}
}

// GetInt retrieves an int64 value from provider data
func (pd *TerraformProviderData) GetInt(key string) (int64, bool) {
	// No int values in current provider data
	return 0, false
}

// GetBool retrieves a bool value from provider data
func (pd *TerraformProviderData) GetBool(key string) (bool, bool) {
	// No bool values in current provider data
	return false, false
}

// GetDuration retrieves a duration value from provider data
func (pd *TerraformProviderData) GetDuration(key string) (time.Duration, bool) {
	// No duration values in current provider data
	return 0, false
}

// GetStringSlice retrieves a string slice value from provider data
func (pd *TerraformProviderData) GetStringSlice(key string) ([]string, bool) {
	// No string slice values in current provider data
	return nil, false
}

// -----------------------------------------------------------------------------
// Configuration Loading Helpers
// -----------------------------------------------------------------------------

// LoadProviderConfigWithFallback loads provider configuration with multiple fallback options
func LoadProviderConfigWithFallback() (*ProviderConfig, error) {
	// Try environment variable first
	if configPath := os.Getenv("TERRAFORM_PROVIDER_CONFIG"); configPath != "" {
		if config, err := LoadProviderConfig(configPath); err == nil {
			return config, nil
		}
	}

	// Try default location
	if config, err := LoadProviderConfig("configs/provider.yaml"); err == nil {
		return config, nil
	}

	// Try alternative locations
	alternatives := []string{
		"provider.yaml",
		"config/provider.yaml",
		".terraform/provider.yaml",
	}

	for _, path := range alternatives {
		if config, err := LoadProviderConfig(path); err == nil {
			return config, nil
		}
	}

	// Return default configuration as last resort
	return DefaultConfig(), nil
}

// -----------------------------------------------------------------------------
// Utility Functions
// -----------------------------------------------------------------------------

// GetProviderVersion returns the current provider version
func (p *enhancedProvider) GetProviderVersion() string {
	return p.version
}

// GetProviderConfig returns the loaded provider configuration
func (p *enhancedProvider) GetProviderConfig() *ProviderConfig {
	return p.config
}

// IsEnhancedMode returns true if the provider is running in enhanced mode
func (p *enhancedProvider) IsEnhancedMode() bool {
	return p.config != nil && p.config.IsEnhanced()
}

// GetAuthManager returns the authentication manager (enhanced mode only)
func (p *enhancedProvider) GetAuthManager() *AuthenticationManager {
	return p.authManager
}

// GetMultiAPIClient returns the multi-API client (enhanced mode only)
func (p *enhancedProvider) GetMultiAPIClient() *MultiAPIClient {
	return p.multiAPIClient
}

// GetLegacyClient returns the legacy client (legacy mode only)
func (p *enhancedProvider) GetLegacyClient() *APIClient {
	return p.legacyClient
}
