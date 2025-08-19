package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	pschema "github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// -----------------------------------------------------------------------------
// Provider definition
// -----------------------------------------------------------------------------

type providerModel struct {
	APIKey    types.String `tfsdk:"api_key"`
	APISecret types.String `tfsdk:"api_secret"`
	OrgID     types.String `tfsdk:"org_id"`
	BaseURL   types.String `tfsdk:"base_url"`
}

type restapiProvider struct{ client *APIClient }

func NewProvider() provider.Provider { return &restapiProvider{} }

// -----------------------------------------------------------------------------
// Provider metadata & schema
// -----------------------------------------------------------------------------
func (p *restapiProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "restapi"
}

func (p *restapiProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = pschema.Schema{
		Description: "Generic REST API Provider for Terraform.",
		Attributes: map[string]pschema.Attribute{
			"api_key":    pschema.StringAttribute{Required: true, Sensitive: true, Description: "API key for authentication (client ID)."},
			"api_secret": pschema.StringAttribute{Required: true, Sensitive: true, Description: "API secret for authentication (client secret)."},
			"org_id":     pschema.StringAttribute{Required: true, Description: "Organization ID."},
			"base_url":   pschema.StringAttribute{Optional: true, Description: "Custom API base URL."},
		},
	}
}

// -----------------------------------------------------------------------------
// Provider configuration – create API client
// -----------------------------------------------------------------------------
func (p *restapiProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var cfg providerModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &cfg)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Use custom base URL if provided, otherwise use default
	baseURL := cfg.BaseURL.ValueString()
	if baseURL == "" {
		baseURL = "https://api.umbrella.com" // Default Umbrella API URL
	}

	client, err := NewAPIClient(ctx, cfg.APIKey.ValueString(), cfg.APISecret.ValueString(), cfg.OrgID.ValueString(), baseURL)
	if err != nil {
		resp.Diagnostics.AddError("Unable to authenticate", err.Error())
		return
	}
	p.client = client
	resp.ResourceData = client
	resp.DataSourceData = client
}

// -----------------------------------------------------------------------------
// Provider resources & data-sources - Generic Resource Registration
// -----------------------------------------------------------------------------
func (p *restapiProvider) Resources(_ context.Context) []func() resource.Resource {
	// Create resource factory and registry
	factory := NewResourceFactory("restapi", p.client)
	registry := NewResourceRegistry(factory)

	// Load resource configurations from the configs/resources directory
	configs, err := LoadResourceConfigsFromDirectory("configs/resources")
	if err != nil {
		// If we can't load configs, return empty slice rather than failing
		// This allows the provider to still function even without resource configs
		return []func() resource.Resource{}
	}

	// Register loaded configurations
	for _, config := range configs {
		if err := registry.RegisterResource(config); err != nil {
			// Log error but continue with other resources
			continue
		}
	}

	// Return dynamically registered resource constructors
	return registry.GetResourceConstructors()
}

func (p *restapiProvider) DataSources(_ context.Context) []func() datasource.DataSource { return nil }
