package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
)

func TestCustomLogicRegistry(t *testing.T) {
	registry := NewCustomLogicRegistry()

	// Test registering and calling a simple pre-create validator
	testValidatorCalled := false
	testValidator := func(ctx context.Context, logicCtx *CustomLogicContext) diag.Diagnostics {
		testValidatorCalled = true
		return diag.Diagnostics{}
	}

	// Register directly on the registry instance
	registry.preCreateValidators["test_validator"] = testValidator

	// Test calling the validator
	ctx := context.Background()
	logicCtx := &CustomLogicContext{
		ResourceName: "test",
		ResourceType: "test_resource",
		Data:         map[string]interface{}{},
	}

	diags := registry.CallPreCreateValidator(ctx, "test_validator", logicCtx)

	if diags.HasError() {
		t.Errorf("Expected no errors, got: %v", diags.Errors())
	}

	if !testValidatorCalled {
		t.Error("Expected test validator to be called")
	}
}

func TestTunnelCustomLogicRegistration(t *testing.T) {
	// Test that tunnel functions are registered
	registry := GetRegistry()

	ctx := context.Background()
	logicCtx := &CustomLogicContext{
		ResourceName: "tunnel",
		ResourceType: "restapi_tunnel",
		Data: map[string]interface{}{
			"name":           "test-tunnel",
			"site_origin_id": int64(12345),
			"device_ip":      "203.0.113.10",
			"pre_shared_key": "test-strong-key-123",
			"local_networks": []interface{}{"10.0.0.0/8", "192.168.1.0/24"},
		},
	}

	// Test ValidateTunnelConfiguration
	diags := registry.CallPreCreateValidator(ctx, "ValidateTunnelConfiguration", logicCtx)
	if diags.HasError() {
		t.Errorf("ValidateTunnelConfiguration failed: %v", diags.Errors())
	}

	// Test LogTunnelCreation
	logicCtx.Data["id"] = "tunnel-123"
	logicCtx.Data["status"] = "ACTIVE"
	logicCtx.Data["tunnel_endpoint"] = "198.51.100.10"
	logicCtx.Data["created_at"] = "2023-10-15T10:30:00Z"
	logicCtx.Data["tunnel_type"] = "IPSEC"

	err := registry.CallPostCreateHook(ctx, "LogTunnelCreation", logicCtx)
	if err != nil {
		t.Errorf("LogTunnelCreation failed: %v", err)
	}
}

func TestTunnelValidationErrors(t *testing.T) {
	registry := GetRegistry()
	ctx := context.Background()

	// Test with invalid data
	logicCtx := &CustomLogicContext{
		ResourceName: "tunnel",
		ResourceType: "restapi_tunnel",
		Data: map[string]interface{}{
			"name":           "x",                           // Too short
			"site_origin_id": int64(-1),                     // Invalid
			"device_ip":      "invalid-ip",                  // Invalid IP
			"pre_shared_key": "weak",                        // Too weak
			"local_networks": []interface{}{"invalid-cidr"}, // Invalid CIDR
		},
	}

	diags := registry.CallPreCreateValidator(ctx, "ValidateTunnelConfiguration", logicCtx)
	if !diags.HasError() {
		t.Error("Expected validation errors for invalid tunnel configuration")
	}

	// Should have multiple validation errors
	if len(diags.Errors()) < 5 {
		t.Errorf("Expected at least 5 validation errors, got %d", len(diags.Errors()))
	}
}

func TestHelperFunctions(t *testing.T) {
	// Test ValidateRequired helper
	data := map[string]interface{}{
		"field1": "value1",
		"field2": "",
		// field3 missing
	}

	diags := ValidateRequired(data, []string{"field1", "field2", "field3"})

	// Should have 2 errors (field2 empty, field3 missing)
	if len(diags.Errors()) != 2 {
		t.Errorf("Expected 2 validation errors, got %d", len(diags.Errors()))
	}

	// Test ValidateStringLength helper
	data = map[string]interface{}{
		"short":  "ab",
		"long":   "this is a very long string that exceeds the maximum length",
		"normal": "normal length",
	}

	shortDiags := ValidateStringLength(data, "short", 5, 20)
	if len(shortDiags.Errors()) != 1 {
		t.Errorf("Expected 1 error for short string, got %d", len(shortDiags.Errors()))
	}

	longDiags := ValidateStringLength(data, "long", 5, 20)
	if len(longDiags.Errors()) != 1 {
		t.Errorf("Expected 1 error for long string, got %d", len(longDiags.Errors()))
	}

	normalDiags := ValidateStringLength(data, "normal", 5, 20)
	if normalDiags.HasError() {
		t.Errorf("Expected no errors for normal string, got %d", len(normalDiags.Errors()))
	}
}
