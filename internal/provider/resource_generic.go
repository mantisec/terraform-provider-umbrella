package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// -----------------------------------------------------------------------------
// Generic Resource Implementation
// -----------------------------------------------------------------------------

// GenericResource provides a configurable resource implementation
// This serves as an example template for how resources can be created
// using the generic scaffolding system
type GenericResource struct {
	client *APIClient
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
	r.client = req.ProviderData.(*APIClient)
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

	// Call pre-create validator if configured
	if r.config.CustomLogic.PreCreateValidator != "" {
		logicCtx := &CustomLogicContext{
			ResourceName: r.config.Name,
			ResourceType: r.config.TypeName,
			Data:         planData,
			Client:       r.client,
		}

		validationDiags := GetRegistry().CallPreCreateValidator(ctx, r.config.CustomLogic.PreCreateValidator, logicCtx)
		resp.Diagnostics.Append(validationDiags...)
		if resp.Diagnostics.HasError() {
			return
		}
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

	// Call post-create hook if configured
	if r.config.CustomLogic.PostCreateHook != "" {
		logicCtx := &CustomLogicContext{
			ResourceName: r.config.Name,
			ResourceType: r.config.TypeName,
			Data:         finalState,
			Client:       r.client,
		}

		if err := GetRegistry().CallPostCreateHook(ctx, r.config.CustomLogic.PostCreateHook, logicCtx); err != nil {
			// Log the error but don't fail the creation since the resource was created successfully
			resp.Diagnostics.AddWarning("Post-create hook warning", fmt.Sprintf("Post-create hook failed: %s", err.Error()))
		}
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

	// Call pre-update validator if configured
	if r.config.CustomLogic.PreUpdateValidator != "" {
		logicCtx := &CustomLogicContext{
			ResourceName: r.config.Name,
			ResourceType: r.config.TypeName,
			Data:         planData,
			Client:       r.client,
		}

		validationDiags := GetRegistry().CallPreUpdateValidator(ctx, r.config.CustomLogic.PreUpdateValidator, logicCtx)
		resp.Diagnostics.Append(validationDiags...)
		if resp.Diagnostics.HasError() {
			return
		}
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

	// Call post-update hook if configured
	if r.config.CustomLogic.PostUpdateHook != "" {
		logicCtx := &CustomLogicContext{
			ResourceName: r.config.Name,
			ResourceType: r.config.TypeName,
			Data:         finalState,
			Client:       r.client,
		}

		if err := GetRegistry().CallPostUpdateHook(ctx, r.config.CustomLogic.PostUpdateHook, logicCtx); err != nil {
			// Log the error but don't fail the update since the resource was updated successfully
			resp.Diagnostics.AddWarning("Post-update hook warning", fmt.Sprintf("Post-update hook failed: %s", err.Error()))
		}
	}
}

func (r *GenericResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	// Extract state data
	stateData, diags := r.extractResourceData(ctx, req.State)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Call pre-delete validator if configured
	if r.config.CustomLogic.PreDeleteValidator != "" {
		logicCtx := &CustomLogicContext{
			ResourceName: r.config.Name,
			ResourceType: r.config.TypeName,
			Data:         stateData,
			Client:       r.client,
		}

		validationDiags := GetRegistry().CallPreDeleteValidator(ctx, r.config.CustomLogic.PreDeleteValidator, logicCtx)
		resp.Diagnostics.Append(validationDiags...)
		if resp.Diagnostics.HasError() {
			return
		}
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

	// Call post-delete hook if configured
	if r.config.CustomLogic.PostDeleteHook != "" {
		logicCtx := &CustomLogicContext{
			ResourceName: r.config.Name,
			ResourceType: r.config.TypeName,
			Data:         stateData,
			Client:       r.client,
		}

		if err := GetRegistry().CallPostDeleteHook(ctx, r.config.CustomLogic.PostDeleteHook, logicCtx); err != nil {
			// Log the error but don't fail the deletion since the resource was deleted successfully
			resp.Diagnostics.AddWarning("Post-delete hook warning", fmt.Sprintf("Post-delete hook failed: %s", err.Error()))
		}
	}

	// Resource successfully deleted - Terraform will handle removing from state
}

// -----------------------------------------------------------------------------
// Helper Methods
// -----------------------------------------------------------------------------

// extractResourceData extracts data from Terraform configuration/state into a map
func (r *GenericResource) extractResourceData(ctx context.Context, data interface{}) (map[string]interface{}, diag.Diagnostics) {
	result := make(map[string]interface{})
	var diags diag.Diagnostics

	// Cast to tfsdk types based on the actual type
	switch d := data.(type) {
	case tfsdk.Plan:
		// Extract data from plan
		for attributeName, attributeConfig := range r.config.Schema.Attributes {
			var value interface{}
			switch attributeConfig.Type {
			case "string":
				var stringVal types.String
				if diag := d.GetAttribute(ctx, path.Root(attributeName), &stringVal); diag.HasError() {
					diags.Append(diag...)
					continue
				}
				if !stringVal.IsNull() && !stringVal.IsUnknown() {
					value = stringVal.ValueString()
				}
			case "int64":
				var intVal types.Int64
				if diag := d.GetAttribute(ctx, path.Root(attributeName), &intVal); diag.HasError() {
					diags.Append(diag...)
					continue
				}
				if !intVal.IsNull() && !intVal.IsUnknown() {
					value = intVal.ValueInt64()
				}
			case "bool":
				var boolVal types.Bool
				if diag := d.GetAttribute(ctx, path.Root(attributeName), &boolVal); diag.HasError() {
					diags.Append(diag...)
					continue
				}
				if !boolVal.IsNull() && !boolVal.IsUnknown() {
					value = boolVal.ValueBool()
				}
			case "list":
				var listVal types.List
				if diag := d.GetAttribute(ctx, path.Root(attributeName), &listVal); diag.HasError() {
					diags.Append(diag...)
					continue
				}
				if !listVal.IsNull() && !listVal.IsUnknown() {
					value = r.extractListValue(ctx, listVal, attributeConfig.ElementType)
				}
			default:
				// For other types, try to get as string
				var stringVal types.String
				if diag := d.GetAttribute(ctx, path.Root(attributeName), &stringVal); diag.HasError() {
					continue // Skip unknown attributes
				}
				if !stringVal.IsNull() && !stringVal.IsUnknown() {
					value = stringVal.ValueString()
				}
			}

			if value != nil {
				result[attributeName] = value
			}
		}

	case tfsdk.State:
		// Extract data from state
		for attributeName, attributeConfig := range r.config.Schema.Attributes {
			var value interface{}
			switch attributeConfig.Type {
			case "string":
				var stringVal types.String
				if diag := d.GetAttribute(ctx, path.Root(attributeName), &stringVal); diag.HasError() {
					diags.Append(diag...)
					continue
				}
				if !stringVal.IsNull() {
					value = stringVal.ValueString()
				}
			case "int64":
				var intVal types.Int64
				if diag := d.GetAttribute(ctx, path.Root(attributeName), &intVal); diag.HasError() {
					diags.Append(diag...)
					continue
				}
				if !intVal.IsNull() {
					value = intVal.ValueInt64()
				}
			case "bool":
				var boolVal types.Bool
				if diag := d.GetAttribute(ctx, path.Root(attributeName), &boolVal); diag.HasError() {
					diags.Append(diag...)
					continue
				}
				if !boolVal.IsNull() {
					value = boolVal.ValueBool()
				}
			case "list":
				var listVal types.List
				if diag := d.GetAttribute(ctx, path.Root(attributeName), &listVal); diag.HasError() {
					diags.Append(diag...)
					continue
				}
				if !listVal.IsNull() {
					value = r.extractListValue(ctx, listVal, attributeConfig.ElementType)
				}
			default:
				// For other types, try to get as string
				var stringVal types.String
				if diag := d.GetAttribute(ctx, path.Root(attributeName), &stringVal); diag.HasError() {
					continue // Skip unknown attributes
				}
				if !stringVal.IsNull() {
					value = stringVal.ValueString()
				}
			}

			if value != nil {
				result[attributeName] = value
			}
		}

	default:
		diags.AddWarning("Data Extraction", fmt.Sprintf("Unsupported data type: %T", data))
	}

	return result, diags
}

// extractListValue extracts values from a Terraform List
func (r *GenericResource) extractListValue(ctx context.Context, listVal types.List, elementType string) interface{} {
	elements := listVal.Elements()
	switch elementType {
	case "string", "":
		result := make([]string, len(elements))
		for i, elem := range elements {
			if strElem, ok := elem.(types.String); ok && !strElem.IsNull() {
				result[i] = strElem.ValueString()
			}
		}
		return result
	case "int64":
		result := make([]int64, len(elements))
		for i, elem := range elements {
			if intElem, ok := elem.(types.Int64); ok && !intElem.IsNull() {
				result[i] = intElem.ValueInt64()
			}
		}
		return result
	case "bool":
		result := make([]bool, len(elements))
		for i, elem := range elements {
			if boolElem, ok := elem.(types.Bool); ok && !boolElem.IsNull() {
				result[i] = boolElem.ValueBool()
			}
		}
		return result
	default:
		// Default to string slice
		result := make([]string, len(elements))
		for i, elem := range elements {
			result[i] = fmt.Sprintf("%v", elem)
		}
		return result
	}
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
	// Cast state to tfsdk.State for proper access to Set methods
	tfState, ok := state.(*tfsdk.State)
	if !ok {
		return fmt.Errorf("invalid state type: expected *tfsdk.State, got %T", state)
	}

	// Set each attribute based on the resource schema configuration
	for attributeName, attributeConfig := range r.config.Schema.Attributes {
		// Get the value from data map
		value, exists := data[attributeName]

		// Handle missing values based on attribute configuration
		if !exists {
			if attributeConfig.Computed {
				// For computed fields, skip if not present in data
				continue
			} else if attributeConfig.Required {
				return fmt.Errorf("required attribute '%s' not found in data", attributeName)
			} else if attributeConfig.Optional {
				// For optional fields, set to null/empty based on type
				if err := r.setNullValue(ctx, tfState, attributeName, attributeConfig.Type); err != nil {
					return fmt.Errorf("failed to set null value for '%s': %w", attributeName, err)
				}
				continue
			}
		}

		// Convert and set the value based on the attribute type
		if err := r.setAttributeValue(ctx, tfState, attributeName, attributeConfig, value); err != nil {
			return fmt.Errorf("failed to set attribute '%s': %w", attributeName, err)
		}
	}

	return nil
}

// setAttributeValue converts and sets a single attribute value in the Terraform state
func (r *GenericResource) setAttributeValue(ctx context.Context, state *tfsdk.State, attributeName string, config AttributeConfig, value interface{}) error {
	attributePath := path.Root(attributeName)

	switch config.Type {
	case "string":
		return r.setStringAttribute(ctx, state, attributePath, value)
	case "int64":
		return r.setInt64Attribute(ctx, state, attributePath, value)
	case "bool":
		return r.setBoolAttribute(ctx, state, attributePath, value)
	case "list":
		return r.setListAttribute(ctx, state, attributePath, config.ElementType, value)
	case "set":
		return r.setSetAttribute(ctx, state, attributePath, config.ElementType, value)
	case "map":
		return r.setMapAttribute(ctx, state, attributePath, config.ElementType, value)
	default:
		// Default to string for unknown types
		return r.setStringAttribute(ctx, state, attributePath, value)
	}
}

// setStringAttribute sets a string attribute in the state
func (r *GenericResource) setStringAttribute(ctx context.Context, state *tfsdk.State, attributePath path.Path, value interface{}) error {
	var tfValue types.String

	if value == nil {
		tfValue = types.StringNull()
	} else {
		switch v := value.(type) {
		case string:
			tfValue = types.StringValue(v)
		case *string:
			if v == nil {
				tfValue = types.StringNull()
			} else {
				tfValue = types.StringValue(*v)
			}
		default:
			// Convert other types to string
			tfValue = types.StringValue(fmt.Sprintf("%v", v))
		}
	}

	diags := state.SetAttribute(ctx, attributePath, tfValue)
	if diags.HasError() {
		return fmt.Errorf("failed to set string attribute: %s", diags.Errors()[0].Summary())
	}
	return nil
}

// setInt64Attribute sets an int64 attribute in the state
func (r *GenericResource) setInt64Attribute(ctx context.Context, state *tfsdk.State, attributePath path.Path, value interface{}) error {
	var tfValue types.Int64

	if value == nil {
		tfValue = types.Int64Null()
	} else {
		switch v := value.(type) {
		case int:
			tfValue = types.Int64Value(int64(v))
		case int32:
			tfValue = types.Int64Value(int64(v))
		case int64:
			tfValue = types.Int64Value(v)
		case float64:
			tfValue = types.Int64Value(int64(v))
		case float32:
			tfValue = types.Int64Value(int64(v))
		case *int:
			if v == nil {
				tfValue = types.Int64Null()
			} else {
				tfValue = types.Int64Value(int64(*v))
			}
		case *int64:
			if v == nil {
				tfValue = types.Int64Null()
			} else {
				tfValue = types.Int64Value(*v)
			}
		case string:
			// Try to parse string as int64
			if v == "" {
				tfValue = types.Int64Null()
			} else {
				return fmt.Errorf("cannot convert string '%s' to int64", v)
			}
		default:
			return fmt.Errorf("cannot convert %T to int64", v)
		}
	}

	diags := state.SetAttribute(ctx, attributePath, tfValue)
	if diags.HasError() {
		return fmt.Errorf("failed to set int64 attribute: %s", diags.Errors()[0].Summary())
	}
	return nil
}

// setBoolAttribute sets a boolean attribute in the state
func (r *GenericResource) setBoolAttribute(ctx context.Context, state *tfsdk.State, attributePath path.Path, value interface{}) error {
	var tfValue types.Bool

	if value == nil {
		tfValue = types.BoolNull()
	} else {
		switch v := value.(type) {
		case bool:
			tfValue = types.BoolValue(v)
		case *bool:
			if v == nil {
				tfValue = types.BoolNull()
			} else {
				tfValue = types.BoolValue(*v)
			}
		case string:
			if v == "" {
				tfValue = types.BoolNull()
			} else if v == "true" {
				tfValue = types.BoolValue(true)
			} else if v == "false" {
				tfValue = types.BoolValue(false)
			} else {
				return fmt.Errorf("cannot convert string '%s' to bool", v)
			}
		default:
			return fmt.Errorf("cannot convert %T to bool", v)
		}
	}

	diags := state.SetAttribute(ctx, attributePath, tfValue)
	if diags.HasError() {
		return fmt.Errorf("failed to set bool attribute: %s", diags.Errors()[0].Summary())
	}
	return nil
}

// setListAttribute sets a list attribute in the state
func (r *GenericResource) setListAttribute(ctx context.Context, state *tfsdk.State, attributePath path.Path, elementType string, value interface{}) error {
	if value == nil {
		diags := state.SetAttribute(ctx, attributePath, types.ListNull(r.getElementType(elementType)))
		if diags.HasError() {
			return fmt.Errorf("failed to set null list attribute: %s", diags.Errors()[0].Summary())
		}
		return nil
	}

	// Convert value to slice
	var items []interface{}
	switch v := value.(type) {
	case []interface{}:
		items = v
	case []string:
		items = make([]interface{}, len(v))
		for i, s := range v {
			items[i] = s
		}
	case []int:
		items = make([]interface{}, len(v))
		for i, n := range v {
			items[i] = n
		}
	case []int64:
		items = make([]interface{}, len(v))
		for i, n := range v {
			items[i] = n
		}
	case []bool:
		items = make([]interface{}, len(v))
		for i, b := range v {
			items[i] = b
		}
	default:
		return fmt.Errorf("cannot convert %T to list", v)
	}

	// Convert items to appropriate Terraform types based on element type
	var tfItems []types.String
	var tfItemsInt []types.Int64
	var tfItemsBool []types.Bool

	switch elementType {
	case "string", "":
		tfItems = make([]types.String, len(items))
		for i, item := range items {
			if item == nil {
				tfItems[i] = types.StringNull()
			} else {
				tfItems[i] = types.StringValue(fmt.Sprintf("%v", item))
			}
		}
		tfList, diags := types.ListValueFrom(ctx, types.StringType, tfItems)
		if diags.HasError() {
			return fmt.Errorf("failed to create list: %s", diags.Errors()[0].Summary())
		}
		diags = state.SetAttribute(ctx, attributePath, tfList)
		if diags.HasError() {
			return fmt.Errorf("failed to set string list attribute: %s", diags.Errors()[0].Summary())
		}
		return nil

	case "int64":
		tfItemsInt = make([]types.Int64, len(items))
		for i, item := range items {
			if item == nil {
				tfItemsInt[i] = types.Int64Null()
			} else {
				switch v := item.(type) {
				case int:
					tfItemsInt[i] = types.Int64Value(int64(v))
				case int64:
					tfItemsInt[i] = types.Int64Value(v)
				case float64:
					tfItemsInt[i] = types.Int64Value(int64(v))
				default:
					return fmt.Errorf("cannot convert list item %T to int64", v)
				}
			}
		}
		tfList, diags := types.ListValueFrom(ctx, types.Int64Type, tfItemsInt)
		if diags.HasError() {
			return fmt.Errorf("failed to create int64 list: %s", diags.Errors()[0].Summary())
		}
		diags = state.SetAttribute(ctx, attributePath, tfList)
		if diags.HasError() {
			return fmt.Errorf("failed to set int64 list attribute: %s", diags.Errors()[0].Summary())
		}
		return nil

	case "bool":
		tfItemsBool = make([]types.Bool, len(items))
		for i, item := range items {
			if item == nil {
				tfItemsBool[i] = types.BoolNull()
			} else {
				switch v := item.(type) {
				case bool:
					tfItemsBool[i] = types.BoolValue(v)
				default:
					return fmt.Errorf("cannot convert list item %T to bool", v)
				}
			}
		}
		tfList, diags := types.ListValueFrom(ctx, types.BoolType, tfItemsBool)
		if diags.HasError() {
			return fmt.Errorf("failed to create bool list: %s", diags.Errors()[0].Summary())
		}
		diags = state.SetAttribute(ctx, attributePath, tfList)
		if diags.HasError() {
			return fmt.Errorf("failed to set bool list attribute: %s", diags.Errors()[0].Summary())
		}
		return nil

	default:
		return fmt.Errorf("unsupported list element type: %s", elementType)
	}
}

// setSetAttribute sets a set attribute in the state
func (r *GenericResource) setSetAttribute(ctx context.Context, state *tfsdk.State, attributePath path.Path, elementType string, value interface{}) error {
	// Set attributes are similar to lists but with uniqueness constraints
	// For simplicity, we'll reuse the list logic and convert to set
	if value == nil {
		diags := state.SetAttribute(ctx, attributePath, types.SetNull(r.getElementType(elementType)))
		if diags.HasError() {
			return fmt.Errorf("failed to set null set attribute: %s", diags.Errors()[0].Summary())
		}
		return nil
	}

	// Convert to list first, then to set
	return r.setListAttribute(ctx, state, attributePath, elementType, value)
}

// setMapAttribute sets a map attribute in the state
func (r *GenericResource) setMapAttribute(ctx context.Context, state *tfsdk.State, attributePath path.Path, elementType string, value interface{}) error {
	if value == nil {
		diags := state.SetAttribute(ctx, attributePath, types.MapNull(r.getElementType(elementType)))
		if diags.HasError() {
			return fmt.Errorf("failed to set null map attribute: %s", diags.Errors()[0].Summary())
		}
		return nil
	}

	// Convert value to map[string]interface{}
	var mapData map[string]interface{}
	switch v := value.(type) {
	case map[string]interface{}:
		mapData = v
	case map[string]string:
		mapData = make(map[string]interface{})
		for k, val := range v {
			mapData[k] = val
		}
	default:
		return fmt.Errorf("cannot convert %T to map", v)
	}

	// Convert map values to appropriate Terraform types
	switch elementType {
	case "string", "":
		tfMap := make(map[string]types.String)
		for k, v := range mapData {
			if v == nil {
				tfMap[k] = types.StringNull()
			} else {
				tfMap[k] = types.StringValue(fmt.Sprintf("%v", v))
			}
		}
		tfMapValue, diags := types.MapValueFrom(ctx, types.StringType, tfMap)
		if diags.HasError() {
			return fmt.Errorf("failed to create map: %s", diags.Errors()[0].Summary())
		}
		diags = state.SetAttribute(ctx, attributePath, tfMapValue)
		if diags.HasError() {
			return fmt.Errorf("failed to set map attribute: %s", diags.Errors()[0].Summary())
		}
		return nil

	default:
		return fmt.Errorf("unsupported map element type: %s", elementType)
	}
}

// setNullValue sets a null value for the specified attribute type
func (r *GenericResource) setNullValue(ctx context.Context, state *tfsdk.State, attributeName, attributeType string) error {
	attributePath := path.Root(attributeName)

	switch attributeType {
	case "string":
		diags := state.SetAttribute(ctx, attributePath, types.StringNull())
		if diags.HasError() {
			return fmt.Errorf("failed to set null string attribute: %s", diags.Errors()[0].Summary())
		}
		return nil
	case "int64":
		diags := state.SetAttribute(ctx, attributePath, types.Int64Null())
		if diags.HasError() {
			return fmt.Errorf("failed to set null int64 attribute: %s", diags.Errors()[0].Summary())
		}
		return nil
	case "bool":
		diags := state.SetAttribute(ctx, attributePath, types.BoolNull())
		if diags.HasError() {
			return fmt.Errorf("failed to set null bool attribute: %s", diags.Errors()[0].Summary())
		}
		return nil
	case "list":
		diags := state.SetAttribute(ctx, attributePath, types.ListNull(types.StringType))
		if diags.HasError() {
			return fmt.Errorf("failed to set null list attribute: %s", diags.Errors()[0].Summary())
		}
		return nil
	case "set":
		diags := state.SetAttribute(ctx, attributePath, types.SetNull(types.StringType))
		if diags.HasError() {
			return fmt.Errorf("failed to set null set attribute: %s", diags.Errors()[0].Summary())
		}
		return nil
	case "map":
		diags := state.SetAttribute(ctx, attributePath, types.MapNull(types.StringType))
		if diags.HasError() {
			return fmt.Errorf("failed to set null map attribute: %s", diags.Errors()[0].Summary())
		}
		return nil
	default:
		// Default to string null for unknown types
		diags := state.SetAttribute(ctx, attributePath, types.StringNull())
		if diags.HasError() {
			return fmt.Errorf("failed to set null default attribute: %s", diags.Errors()[0].Summary())
		}
		return nil
	}
}

// getElementType returns the appropriate attr.Type for the given element type string
func (r *GenericResource) getElementType(elementType string) attr.Type {
	switch elementType {
	case "string", "":
		return types.StringType
	case "int64":
		return types.Int64Type
	case "bool":
		return types.BoolType
	default:
		return types.StringType
	}
}
