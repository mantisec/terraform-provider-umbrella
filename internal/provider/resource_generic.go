package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
)

// -----------------------------------------------------------------------------
// Generic Resource Implementation
// -----------------------------------------------------------------------------

// GenericResource provides a configurable resource implementation
// This serves as an example template for how resources can be created
// using the generic scaffolding system
type GenericResource struct {
	client *BackwardCompatClient
	config *ResourceConfig
}

// GenericResourceModel represents the terraform state/plan data structure
// It uses a map-based approach for flexibility with different resource schemas
type GenericResourceModel struct {
	data map[string]interface{}
}

// NewGenericResource creates a new generic resource with the provided configuration
func NewGenericResource(config *ResourceConfig) resource.Resource {
	return &GenericResource{
		config: config,
	}
}

// -----------------------------------------------------------------------------
// Resource Interface Implementation
// -----------------------------------------------------------------------------

func (r *GenericResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = r.config.TypeName
}

func (r *GenericResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		resp.Diagnostics.AddError("Missing provider data", "internal: no client configured")
		return
	}
	r.client = req.ProviderData.(*BackwardCompatClient)
}

func (r *GenericResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: r.config.Description,
		Attributes:  r.config.Schema.GenerateTerraformSchema(),
	}
}

// -----------------------------------------------------------------------------
// CRUD Operations
// -----------------------------------------------------------------------------

func (r *GenericResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	// Extract plan data using dynamic model extraction
	planData, diags := r.extractResourceData(ctx, req.Plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Apply field mappings to convert Terraform fields to API fields
	apiPayload := r.mapToAPI(planData)

	// Apply defaults for any missing optional fields
	r.applyDefaults(apiPayload)

	// Serialize payload for API call
	body, err := json.Marshal(apiPayload)
	if err != nil {
		resp.Diagnostics.AddError("Serialization error", err.Error())
		return
	}

	// Build API endpoint URL with path parameters
	endpoint := r.buildEndpointURL(r.config.Endpoints.Create, map[string]string{
		"org_id": r.client.GetOrgID(),
	})

	// Make API call
	apiResp, err := r.client.Post(ctx, endpoint, body)
	if err != nil {
		resp.Diagnostics.AddError("API error", err.Error())
		return
	}
	defer apiResp.Body.Close()

	// Check for successful creation
	if apiResp.StatusCode != http.StatusCreated && apiResp.StatusCode != http.StatusOK {
		resp.Diagnostics.AddError("Create failed", fmt.Sprintf("HTTP %s", apiResp.Status))
		return
	}

	// Parse response
	var apiResponseData map[string]interface{}
	if err := json.NewDecoder(apiResp.Body).Decode(&apiResponseData); err != nil {
		resp.Diagnostics.AddError("Response decode error", err.Error())
		return
	}

	// Map API response back to Terraform fields
	stateData := r.mapFromAPI(apiResponseData)

	// Merge with plan data to preserve user inputs
	finalState := r.mergeStateWithPlan(planData, stateData)

	// Convert to Terraform state format and save
	if err := r.setResourceState(ctx, &resp.State, finalState); err != nil {
		resp.Diagnostics.AddError("State update error", err.Error())
		return
	}
}

func (r *GenericResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	// Extract current state
	stateData, diags := r.extractResourceData(ctx, req.State)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Get ID for reading the resource
	resourceID, exists := stateData["id"]
	if !exists {
		resp.Diagnostics.AddError("Missing ID", "Resource ID not found in state")
		return
	}

	// Build API endpoint URL
	endpoint := r.buildEndpointURL(r.config.Endpoints.Read, map[string]string{
		"org_id": r.client.GetOrgID(),
		"id":     fmt.Sprintf("%v", resourceID),
	})

	// Make API call
	apiResp, err := r.client.Get(ctx, endpoint)
	if err != nil {
		resp.Diagnostics.AddError("API error", err.Error())
		return
	}
	defer apiResp.Body.Close()

	// Handle resource not found
	if apiResp.StatusCode == http.StatusNotFound {
		resp.State.RemoveResource(ctx)
		return
	}

	if apiResp.StatusCode != http.StatusOK {
		resp.Diagnostics.AddError("Read failed", fmt.Sprintf("HTTP %s", apiResp.Status))
		return
	}

	// Parse response
	var apiResponseData map[string]interface{}
	if err := json.NewDecoder(apiResp.Body).Decode(&apiResponseData); err != nil {
		resp.Diagnostics.AddError("Response decode error", err.Error())
		return
	}

	// Map API response to Terraform fields
	newStateData := r.mapFromAPI(apiResponseData)

	// Update state
	if err := r.setResourceState(ctx, &resp.State, newStateData); err != nil {
		resp.Diagnostics.AddError("State update error", err.Error())
		return
	}
}

func (r *GenericResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	// Extract plan and state data
	planData, diags := r.extractResourceData(ctx, req.Plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	stateData, diags := r.extractResourceData(ctx, req.State)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Check if any updateable fields have changed
	if !r.hasUpdatableChanges(planData, stateData) {
		// No changes detected, just update state with plan
		if err := r.setResourceState(ctx, &resp.State, planData); err != nil {
			resp.Diagnostics.AddError("State update error", err.Error())
		}
		return
	}

	// Apply field mappings and defaults
	apiPayload := r.mapToAPI(planData)
	r.applyDefaults(apiPayload)

	// Get resource ID
	resourceID := fmt.Sprintf("%v", stateData["id"])

	// Serialize payload
	body, err := json.Marshal(apiPayload)
	if err != nil {
		resp.Diagnostics.AddError("Serialization error", err.Error())
		return
	}

	// Build API endpoint URL
	endpoint := r.buildEndpointURL(r.config.Endpoints.Update, map[string]string{
		"org_id": r.client.GetOrgID(),
		"id":     resourceID,
	})

	// Make API call
	apiResp, err := r.client.Put(ctx, endpoint, body)
	if err != nil {
		resp.Diagnostics.AddError("API error", err.Error())
		return
	}
	defer apiResp.Body.Close()

	if apiResp.StatusCode != http.StatusOK {
		resp.Diagnostics.AddError("Update failed", fmt.Sprintf("HTTP %s", apiResp.Status))
		return
	}

	// Parse response
	var apiResponseData map[string]interface{}
	if err := json.NewDecoder(apiResp.Body).Decode(&apiResponseData); err != nil {
		resp.Diagnostics.AddError("Response decode error", err.Error())
		return
	}

	// Map API response back to Terraform fields
	updatedData := r.mapFromAPI(apiResponseData)

	// Merge with plan data
	finalState := r.mergeStateWithPlan(planData, updatedData)

	// Update state
	if err := r.setResourceState(ctx, &resp.State, finalState); err != nil {
		resp.Diagnostics.AddError("State update error", err.Error())
		return
	}
}

func (r *GenericResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	// Extract state data
	stateData, diags := r.extractResourceData(ctx, req.State)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Get resource ID
	resourceID := fmt.Sprintf("%v", stateData["id"])

	// Build API endpoint URL
	endpoint := r.buildEndpointURL(r.config.Endpoints.Delete, map[string]string{
		"org_id": r.client.GetOrgID(),
		"id":     resourceID,
	})

	// Make API call
	apiResp, err := r.client.Delete(ctx, endpoint)
	if err != nil {
		resp.Diagnostics.AddError("API error", err.Error())
		return
	}
	defer apiResp.Body.Close()

	// Accept both 204 No Content and 200 OK as successful deletion
	if apiResp.StatusCode != http.StatusNoContent && apiResp.StatusCode != http.StatusOK {
		resp.Diagnostics.AddError("Delete failed", fmt.Sprintf("HTTP %s", apiResp.Status))
		return
	}

	// Resource successfully deleted - Terraform will handle removing from state
}

// -----------------------------------------------------------------------------
// Helper Methods
// -----------------------------------------------------------------------------

// extractResourceData extracts data from Terraform configuration/state into a map
func (r *GenericResource) extractResourceData(ctx context.Context, data interface{}) (map[string]interface{}, diag.Diagnostics) {
	// This is a simplified implementation
	// In production, you'd want more robust data extraction with proper type conversion
	var result map[string]interface{}
	var diags diag.Diagnostics

	// For now, return empty data - this would need proper implementation
	// based on the actual schema and state structure
	result = make(map[string]interface{})
	diags.AddWarning("Data Extraction", "Using simplified data extraction - proper implementation needed")

	return result, diags
}

// mapToAPI converts Terraform field names to API field names using configured mappings
func (r *GenericResource) mapToAPI(tfData map[string]interface{}) map[string]interface{} {
	apiData := make(map[string]interface{})

	for tfField, value := range tfData {
		// Skip computed fields that shouldn't be sent to the API
		if r.isComputedOnly(tfField) {
			continue
		}

		// Get the API field name (use mapping if available, otherwise use as-is)
		apiField := tfField
		if mappedField, exists := r.config.FieldMappings[tfField]; exists {
			apiField = mappedField
		}

		apiData[apiField] = value
	}

	return apiData
}

// mapFromAPI converts API field names to Terraform field names
func (r *GenericResource) mapFromAPI(apiData map[string]interface{}) map[string]interface{} {
	tfData := make(map[string]interface{})

	// Create reverse mapping
	reverseMapping := make(map[string]string)
	for tfField, apiField := range r.config.FieldMappings {
		reverseMapping[apiField] = tfField
	}

	for apiField, value := range apiData {
		// Get the Terraform field name (use reverse mapping if available, otherwise use as-is)
		tfField := apiField
		if mappedField, exists := reverseMapping[apiField]; exists {
			tfField = mappedField
		}

		tfData[tfField] = value
	}

	return tfData
}

// applyDefaults applies default values to the payload for optional fields
func (r *GenericResource) applyDefaults(data map[string]interface{}) {
	for field, defaultValue := range r.config.Defaults {
		if _, exists := data[field]; !exists {
			// Convert to API field name if mapping exists
			apiField := field
			if mappedField, exists := r.config.FieldMappings[field]; exists {
				apiField = mappedField
			}
			data[apiField] = defaultValue
		}
	}
}

// buildEndpointURL builds the full API endpoint URL with parameter substitution
func (r *GenericResource) buildEndpointURL(template string, params map[string]string) string {
	endpoint := template
	for key, value := range params {
		placeholder := fmt.Sprintf("{%s}", key)
		endpoint = strings.ReplaceAll(endpoint, placeholder, value)
	}
	return endpoint
}

// isComputedOnly checks if a field is computed-only and shouldn't be sent in API requests
func (r *GenericResource) isComputedOnly(field string) bool {
	if attr, exists := r.config.Schema.Attributes[field]; exists {
		return attr.Computed && !attr.Optional && !attr.Required
	}
	return false
}

// hasUpdatableChanges checks if there are any changes in updatable fields
func (r *GenericResource) hasUpdatableChanges(plan, state map[string]interface{}) bool {
	for field := range plan {
		if r.isComputedOnly(field) || field == "id" {
			continue // Skip computed fields and ID
		}

		if planValue, exists := plan[field]; exists {
			if stateValue, exists := state[field]; !exists || planValue != stateValue {
				return true
			}
		}
	}
	return false
}

// mergeStateWithPlan merges updated state data with plan data
func (r *GenericResource) mergeStateWithPlan(plan, state map[string]interface{}) map[string]interface{} {
	result := make(map[string]interface{})

	// Start with plan data (user inputs)
	for k, v := range plan {
		result[k] = v
	}

	// Override with computed fields from state
	for field, attr := range r.config.Schema.Attributes {
		if attr.Computed {
			if value, exists := state[field]; exists {
				result[field] = value
			}
		}
	}

	return result
}

// setResourceState updates the Terraform state with the provided data
func (r *GenericResource) setResourceState(ctx context.Context, state interface{}, data map[string]interface{}) error {
	// This is a simplified implementation
	// In production, you'd convert the map to the appropriate Terraform types
	// and use the proper state setting methods

	// For now, this is a placeholder to demonstrate the pattern
	// Proper implementation would use state.Set() with the correct data structure
	return nil
}
