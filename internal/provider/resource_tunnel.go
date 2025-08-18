package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// -----------------------------------------------------------------------------
// Example Resource Implementation using Generic Scaffolding
// This serves as both a working tunnel resource and a template for creating
// other resources using the generic system
// -----------------------------------------------------------------------------

// TunnelResource demonstrates how to use the generic resource system
// It can be configured with different resource configurations
type TunnelResource struct {
	client *BackwardCompatClient
	config *ResourceConfig
}

// TunnelModel represents the Terraform state/plan structure for tunnel resources
// This specific model is maintained for backward compatibility and as an example
type TunnelModel struct {
	ID             types.String `tfsdk:"id"`
	Name           types.String `tfsdk:"name"`
	SiteOriginID   types.Int64  `tfsdk:"site_origin_id"`
	DeviceIP       types.String `tfsdk:"device_ip"`
	PreSharedKey   types.String `tfsdk:"pre_shared_key"`
	LocalNetworks  types.List   `tfsdk:"local_networks"`
	TunnelType     types.String `tfsdk:"tunnel_type"`
	Status         types.String `tfsdk:"status"`
	TunnelEndpoint types.String `tfsdk:"tunnel_endpoint"`
	CreatedAt      types.String `tfsdk:"created_at"`
	UpdatedAt      types.String `tfsdk:"updated_at"`
}

// NewTunnelResource creates a new tunnel resource using the configurable approach
// This demonstrates how resources can be created with different configurations
func NewTunnelResource() resource.Resource {
	// Use the built-in tunnel configuration as an example
	// In a fully generic system, this would come from external configuration
	config := GetTunnelResourceConfig("restapi")

	return &TunnelResource{
		config: config,
	}
}

// NewConfigurableTunnelResource creates a tunnel resource with custom configuration
// This shows how the same resource type can be configured differently
func NewConfigurableTunnelResource(providerName string, config *ResourceConfig) resource.Resource {
	if config == nil {
		// Fall back to default tunnel configuration
		config = GetTunnelResourceConfig(providerName)
	}

	return &TunnelResource{
		config: config,
	}
}

func (r *TunnelResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	// Use configurable type name instead of hardcoded "umbrella_tunnel"
	resp.TypeName = r.config.TypeName
}

func (r *TunnelResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		resp.Diagnostics.AddError("Missing provider data", "internal: no client configured")
		return
	}
	r.client = req.ProviderData.(*BackwardCompatClient)
}

func (r *TunnelResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: r.config.Description,
		Attributes:  r.config.Schema.GenerateTerraformSchema(),
	}
}

// ------------------ CRUD Operations ------------------
// This implementation demonstrates how the original hardcoded resource logic
// can be adapted to work with the generic configuration system

func (r *TunnelResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan TunnelModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Extract local networks from the list
	var localNetworks []string
	resp.Diagnostics.Append(plan.LocalNetworks.ElementsAs(ctx, &localNetworks, false)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Apply defaults using configuration (instead of hardcoded values)
	tunnelType := plan.TunnelType.ValueString()
	if tunnelType == "" {
		if defaultType, exists := r.config.Defaults["tunnel_type"]; exists {
			tunnelType = defaultType.(string)
		} else {
			tunnelType = "IPSEC" // Fallback for backward compatibility
		}
	}

	// Build payload using field mappings from configuration
	payload := r.buildCreatePayload(plan, localNetworks, tunnelType)
	body, _ := json.Marshal(payload)

	// Use configurable endpoint instead of hardcoded path
	endpoint := r.buildEndpointURL(r.config.Endpoints.Create, map[string]string{
		"org_id": r.client.GetOrgID(),
	})

	apiResp, err := r.client.Post(ctx, endpoint, body)
	if err != nil {
		resp.Diagnostics.AddError("API error", err.Error())
		return
	}
	defer apiResp.Body.Close()

	if apiResp.StatusCode != http.StatusCreated && apiResp.StatusCode != http.StatusOK {
		resp.Diagnostics.AddError("Create failed", fmt.Sprintf("HTTP %s", apiResp.Status))
		return
	}

	var data struct {
		ID             string   `json:"id"`
		Name           string   `json:"name"`
		SiteOriginID   int64    `json:"siteOriginId"`
		DeviceIP       string   `json:"deviceIp"`
		LocalNetworks  []string `json:"localNetworks"`
		TunnelType     string   `json:"tunnelType"`
		Status         string   `json:"status"`
		TunnelEndpoint string   `json:"tunnelEndpoint"`
		CreatedAt      string   `json:"createdAt"`
		UpdatedAt      string   `json:"updatedAt"`
	}
	if err := json.NewDecoder(apiResp.Body).Decode(&data); err != nil {
		resp.Diagnostics.AddError("decode", err.Error())
		return
	}

	// Convert local networks back to types.List
	localNetworksList, diags := types.ListValueFrom(ctx, types.StringType, data.LocalNetworks)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	plan.ID = types.StringValue(data.ID)
	plan.SiteOriginID = types.Int64Value(data.SiteOriginID)
	plan.LocalNetworks = localNetworksList
	plan.TunnelType = types.StringValue(data.TunnelType)
	plan.Status = types.StringValue(data.Status)
	plan.TunnelEndpoint = types.StringValue(data.TunnelEndpoint)
	plan.CreatedAt = types.StringValue(data.CreatedAt)
	plan.UpdatedAt = types.StringValue(data.UpdatedAt)

	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *TunnelResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state TunnelModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Use configurable endpoint instead of hardcoded path
	endpoint := r.buildEndpointURL(r.config.Endpoints.Read, map[string]string{
		"org_id": r.client.GetOrgID(),
		"id":     state.ID.ValueString(),
	})

	apiResp, err := r.client.Get(ctx, endpoint)
	if err != nil {
		resp.Diagnostics.AddError("API error", err.Error())
		return
	}
	defer apiResp.Body.Close()

	if apiResp.StatusCode == http.StatusNotFound {
		resp.State.RemoveResource(ctx)
		return
	}

	if apiResp.StatusCode != http.StatusOK {
		resp.Diagnostics.AddError("Read failed", fmt.Sprintf("HTTP %s", apiResp.Status))
		return
	}

	var tunnel struct {
		ID             string   `json:"id"`
		Name           string   `json:"name"`
		SiteOriginID   int64    `json:"siteOriginId"`
		DeviceIP       string   `json:"deviceIp"`
		LocalNetworks  []string `json:"localNetworks"`
		TunnelType     string   `json:"tunnelType"`
		Status         string   `json:"status"`
		TunnelEndpoint string   `json:"tunnelEndpoint"`
		CreatedAt      string   `json:"createdAt"`
		UpdatedAt      string   `json:"updatedAt"`
	}
	if err := json.NewDecoder(apiResp.Body).Decode(&tunnel); err != nil {
		resp.Diagnostics.AddError("decode", err.Error())
		return
	}

	// Convert local networks to types.List
	localNetworksList, diags := types.ListValueFrom(ctx, types.StringType, tunnel.LocalNetworks)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	state.Name = types.StringValue(tunnel.Name)
	state.SiteOriginID = types.Int64Value(tunnel.SiteOriginID)
	state.DeviceIP = types.StringValue(tunnel.DeviceIP)
	state.LocalNetworks = localNetworksList
	state.TunnelType = types.StringValue(tunnel.TunnelType)
	state.Status = types.StringValue(tunnel.Status)
	state.TunnelEndpoint = types.StringValue(tunnel.TunnelEndpoint)
	state.CreatedAt = types.StringValue(tunnel.CreatedAt)
	state.UpdatedAt = types.StringValue(tunnel.UpdatedAt)

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *TunnelResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state TunnelModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Check if any updateable fields have changed
	if plan.Name != state.Name || plan.SiteOriginID != state.SiteOriginID || plan.DeviceIP != state.DeviceIP ||
		plan.PreSharedKey != state.PreSharedKey || !plan.LocalNetworks.Equal(state.LocalNetworks) ||
		plan.TunnelType != state.TunnelType {

		// Extract local networks from the list
		var localNetworks []string
		resp.Diagnostics.Append(plan.LocalNetworks.ElementsAs(ctx, &localNetworks, false)...)
		if resp.Diagnostics.HasError() {
			return
		}

		// Apply defaults using configuration
		tunnelType := plan.TunnelType.ValueString()
		if tunnelType == "" {
			if defaultType, exists := r.config.Defaults["tunnel_type"]; exists {
				tunnelType = defaultType.(string)
			} else {
				tunnelType = "IPSEC" // Fallback for backward compatibility
			}
		}

		// Build payload using field mappings
		payload := r.buildCreatePayload(plan, localNetworks, tunnelType)
		body, _ := json.Marshal(payload)

		// Use configurable endpoint instead of hardcoded path
		endpoint := r.buildEndpointURL(r.config.Endpoints.Update, map[string]string{
			"org_id": r.client.GetOrgID(),
			"id":     state.ID.ValueString(),
		})

		apiResp, err := r.client.Put(ctx, endpoint, body)
		if err != nil {
			resp.Diagnostics.AddError("update resource", err.Error())
			return
		}
		defer apiResp.Body.Close()

		if apiResp.StatusCode != http.StatusOK {
			resp.Diagnostics.AddError("Update failed", fmt.Sprintf("HTTP %s", apiResp.Status))
			return
		}

		var data struct {
			ID             string   `json:"id"`
			Name           string   `json:"name"`
			SiteOriginID   int64    `json:"siteOriginId"`
			DeviceIP       string   `json:"deviceIp"`
			LocalNetworks  []string `json:"localNetworks"`
			TunnelType     string   `json:"tunnelType"`
			Status         string   `json:"status"`
			TunnelEndpoint string   `json:"tunnelEndpoint"`
			CreatedAt      string   `json:"createdAt"`
			UpdatedAt      string   `json:"updatedAt"`
		}
		if err := json.NewDecoder(apiResp.Body).Decode(&data); err != nil {
			resp.Diagnostics.AddError("decode", err.Error())
			return
		}

		// Convert local networks back to types.List
		localNetworksList, diags := types.ListValueFrom(ctx, types.StringType, data.LocalNetworks)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}

		plan.SiteOriginID = types.Int64Value(data.SiteOriginID)
		plan.LocalNetworks = localNetworksList
		plan.TunnelType = types.StringValue(data.TunnelType)
		plan.Status = types.StringValue(data.Status)
		plan.TunnelEndpoint = types.StringValue(data.TunnelEndpoint)
		plan.UpdatedAt = types.StringValue(data.UpdatedAt)
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *TunnelResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state TunnelModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Use configurable endpoint instead of hardcoded path
	endpoint := r.buildEndpointURL(r.config.Endpoints.Delete, map[string]string{
		"org_id": r.client.GetOrgID(),
		"id":     state.ID.ValueString(),
	})

	apiResp, err := r.client.Delete(ctx, endpoint)
	if err != nil {
		resp.Diagnostics.AddError("delete", err.Error())
		return
	}
	defer apiResp.Body.Close()

	if apiResp.StatusCode != http.StatusNoContent && apiResp.StatusCode != http.StatusOK {
		resp.Diagnostics.AddError("Delete failed", fmt.Sprintf("HTTP %s", apiResp.Status))
	}
}

// -----------------------------------------------------------------------------
// Helper Methods for Generic Resource Pattern
// -----------------------------------------------------------------------------

// buildCreatePayload builds the API payload for create/update operations
// This demonstrates how field mappings can be applied in the resource logic
func (r *TunnelResource) buildCreatePayload(plan TunnelModel, localNetworks []string, tunnelType string) map[string]interface{} {
	// Build base payload
	payload := map[string]interface{}{
		"name":          plan.Name.ValueString(),
		"siteOriginId":  plan.SiteOriginID.ValueInt64(),
		"deviceIp":      plan.DeviceIP.ValueString(),
		"preSharedKey":  plan.PreSharedKey.ValueString(),
		"localNetworks": localNetworks,
		"tunnelType":    tunnelType,
	}

	// Apply field mappings from configuration if this was a fully generic implementation
	// For now, this maintains backward compatibility with the existing API format
	return payload
}

// buildEndpointURL builds API endpoint URLs with parameter substitution
// This helper method demonstrates the configurable endpoint pattern
func (r *TunnelResource) buildEndpointURL(template string, params map[string]string) string {
	endpoint := template
	for key, value := range params {
		placeholder := fmt.Sprintf("{%s}", key)
		endpoint = strings.ReplaceAll(endpoint, placeholder, value)
	}
	return endpoint
}
