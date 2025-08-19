package provider

import (
	"context"
	"fmt"
	"net"
	"regexp"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/diag"
)

// -----------------------------------------------------------------------------
// Tunnel Resource Custom Logic Functions
// -----------------------------------------------------------------------------

// init registers the tunnel-specific custom logic functions
func init() {
	RegisterPreCreateValidator("ValidateTunnelConfiguration", ValidateTunnelConfiguration)
	RegisterPostCreateHook("LogTunnelCreation", LogTunnelCreation)
}

// ValidateTunnelConfiguration validates tunnel configuration before creation
func ValidateTunnelConfiguration(ctx context.Context, logicCtx *CustomLogicContext) diag.Diagnostics {
	var diags diag.Diagnostics

	LogInfo("Validating tunnel configuration for resource: %s", logicCtx.ResourceName)

	// Validate required fields
	requiredFields := []string{"name", "site_origin_id", "device_ip", "pre_shared_key", "local_networks"}
	diags.Append(ValidateRequired(logicCtx.Data, requiredFields)...)

	if diags.HasError() {
		return diags
	}

	// Validate tunnel name
	if nameValidationDiags := validateTunnelName(logicCtx.Data); nameValidationDiags.HasError() {
		diags.Append(nameValidationDiags...)
	}

	// Validate device IP address
	if ipValidationDiags := validateDeviceIP(logicCtx.Data); ipValidationDiags.HasError() {
		diags.Append(ipValidationDiags...)
	}

	// Validate pre-shared key strength
	if pskValidationDiags := validatePreSharedKey(logicCtx.Data); pskValidationDiags.HasError() {
		diags.Append(pskValidationDiags...)
	}

	// Validate local networks
	if networkValidationDiags := validateLocalNetworks(logicCtx.Data); networkValidationDiags.HasError() {
		diags.Append(networkValidationDiags...)
	}

	// Validate site origin ID
	if siteValidationDiags := validateSiteOriginID(logicCtx.Data); siteValidationDiags.HasError() {
		diags.Append(siteValidationDiags...)
	}

	if diags.HasError() {
		LogError("Tunnel configuration validation failed for resource: %s", logicCtx.ResourceName)
	} else {
		LogInfo("Tunnel configuration validation passed for resource: %s", logicCtx.ResourceName)
	}

	return diags
}

// LogTunnelCreation logs tunnel creation details after successful creation
func LogTunnelCreation(ctx context.Context, logicCtx *CustomLogicContext) error {
	LogInfo("Tunnel creation completed successfully")

	// Extract key information for logging
	tunnelName, _ := logicCtx.Data["name"].(string)
	tunnelID, _ := logicCtx.Data["id"].(string)
	deviceIP, _ := logicCtx.Data["device_ip"].(string)
	tunnelType, _ := logicCtx.Data["tunnel_type"].(string)
	status, _ := logicCtx.Data["status"].(string)
	tunnelEndpoint, _ := logicCtx.Data["tunnel_endpoint"].(string)

	// Log structured tunnel information
	LogInfo("Tunnel Details:")
	LogInfo("  - Name: %s", tunnelName)
	LogInfo("  - ID: %s", tunnelID)
	LogInfo("  - Type: %s", tunnelType)
	LogInfo("  - Status: %s", status)
	LogInfo("  - Device IP: %s", deviceIP)
	LogInfo("  - Tunnel Endpoint: %s", tunnelEndpoint)

	// Log local networks if present
	if localNetworks, exists := logicCtx.Data["local_networks"]; exists {
		if networks, ok := localNetworks.([]interface{}); ok {
			LogInfo("  - Local Networks:")
			for _, network := range networks {
				LogInfo("    * %v", network)
			}
		}
	}

	// Log creation timestamp if available
	if createdAt, exists := logicCtx.Data["created_at"]; exists {
		LogInfo("  - Created At: %v", createdAt)
	}

	// Log additional security information
	LogInfo("Tunnel Security Notes:")
	LogInfo("  - Pre-shared key configured (not logged for security)")
	LogInfo("  - Device IP %s will be used for tunnel establishment", deviceIP)
	LogInfo("  - Configure firewall rules to allow UDP 500, 4500, and ESP traffic")

	return nil
}

// -----------------------------------------------------------------------------
// Private validation helper functions
// -----------------------------------------------------------------------------

// validateTunnelName validates the tunnel name format and constraints
func validateTunnelName(data map[string]interface{}) diag.Diagnostics {
	var diags diag.Diagnostics

	name, exists := data["name"]
	if !exists {
		return diags
	}

	nameStr, ok := name.(string)
	if !ok {
		diags.AddError("Validation Error", "Tunnel name must be a string")
		return diags
	}

	// Check length constraints
	if len(nameStr) < 3 {
		diags.AddError("Validation Error", "Tunnel name must be at least 3 characters long")
	}

	if len(nameStr) > 64 {
		diags.AddError("Validation Error", "Tunnel name must be no more than 64 characters long")
	}

	// Check for valid characters (alphanumeric, hyphens, underscores)
	validNameRegex := regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)
	if !validNameRegex.MatchString(nameStr) {
		diags.AddError(
			"Validation Error",
			"Tunnel name can only contain alphanumeric characters, hyphens, and underscores",
		)
	}

	// Ensure it doesn't start or end with hyphen or underscore
	if strings.HasPrefix(nameStr, "-") || strings.HasSuffix(nameStr, "-") ||
		strings.HasPrefix(nameStr, "_") || strings.HasSuffix(nameStr, "_") {
		diags.AddError(
			"Validation Error",
			"Tunnel name cannot start or end with hyphens or underscores",
		)
	}

	return diags
}

// validateDeviceIP validates the device IP address
func validateDeviceIP(data map[string]interface{}) diag.Diagnostics {
	var diags diag.Diagnostics

	deviceIP, exists := data["device_ip"]
	if !exists {
		return diags
	}

	deviceIPStr, ok := deviceIP.(string)
	if !ok {
		diags.AddError("Validation Error", "Device IP must be a string")
		return diags
	}

	// Parse IP address
	ip := net.ParseIP(deviceIPStr)
	if ip == nil {
		diags.AddError("Validation Error", fmt.Sprintf("Invalid IP address format: %s", deviceIPStr))
		return diags
	}

	// Ensure it's IPv4 (tunnel service typically uses IPv4)
	if ip.To4() == nil {
		diags.AddError("Validation Error", "Device IP must be a valid IPv4 address")
		return diags
	}

	// Check if it's a public IP (not private/reserved)
	if isPrivateIP(ip) {
		diags.AddWarning(
			"IP Address Warning",
			fmt.Sprintf("Device IP %s appears to be a private address. Ensure it's reachable from the tunnel service.", deviceIPStr),
		)
	}

	// Check for reserved addresses
	if isReservedIP(ip) {
		diags.AddError(
			"Validation Error",
			fmt.Sprintf("Device IP %s is a reserved address and cannot be used for tunnels", deviceIPStr),
		)
	}

	return diags
}

// validatePreSharedKey validates the pre-shared key strength
func validatePreSharedKey(data map[string]interface{}) diag.Diagnostics {
	var diags diag.Diagnostics

	psk, exists := data["pre_shared_key"]
	if !exists {
		return diags
	}

	pskStr, ok := psk.(string)
	if !ok {
		diags.AddError("Validation Error", "Pre-shared key must be a string")
		return diags
	}

	// Check minimum length for security
	if len(pskStr) < 12 {
		diags.AddError(
			"Security Validation Error",
			"Pre-shared key must be at least 12 characters long for security",
		)
	}

	// Check maximum length (some systems have limits)
	if len(pskStr) > 256 {
		diags.AddError(
			"Validation Error",
			"Pre-shared key must be no more than 256 characters long",
		)
	}

	// Check for common weak patterns
	if isWeakPreSharedKey(pskStr) {
		diags.AddWarning(
			"Security Warning",
			"Pre-shared key appears to be weak. Consider using a stronger, randomly generated key",
		)
	}

	return diags
}

// validateLocalNetworks validates the local networks CIDR blocks
func validateLocalNetworks(data map[string]interface{}) diag.Diagnostics {
	var diags diag.Diagnostics

	networks, exists := data["local_networks"]
	if !exists {
		return diags
	}

	networkList, ok := networks.([]interface{})
	if !ok {
		diags.AddError("Validation Error", "Local networks must be a list of strings")
		return diags
	}

	if len(networkList) == 0 {
		diags.AddError("Validation Error", "At least one local network must be specified")
		return diags
	}

	if len(networkList) > 50 {
		diags.AddError("Validation Error", "Too many local networks specified (maximum 50 allowed)")
		return diags
	}

	// Validate each CIDR block
	for i, network := range networkList {
		networkStr, ok := network.(string)
		if !ok {
			diags.AddError("Validation Error", fmt.Sprintf("Local network at index %d must be a string", i))
			continue
		}

		if cidrDiags := validateCIDRBlock(networkStr, i); cidrDiags.HasError() {
			diags.Append(cidrDiags...)
		}
	}

	return diags
}

// validateSiteOriginID validates the site origin ID
func validateSiteOriginID(data map[string]interface{}) diag.Diagnostics {
	var diags diag.Diagnostics

	siteID, exists := data["site_origin_id"]
	if !exists {
		return diags
	}

	// Handle different numeric types
	var siteIDInt int64
	switch v := siteID.(type) {
	case int:
		siteIDInt = int64(v)
	case int32:
		siteIDInt = int64(v)
	case int64:
		siteIDInt = v
	case float64:
		siteIDInt = int64(v)
	default:
		diags.AddError("Validation Error", "Site origin ID must be a number")
		return diags
	}

	// Validate range (assuming positive integers)
	if siteIDInt <= 0 {
		diags.AddError("Validation Error", "Site origin ID must be a positive integer")
	}

	// Check for reasonable upper bound (adjust based on your API limits)
	if siteIDInt > 999999999 {
		diags.AddError("Validation Error", "Site origin ID is too large")
	}

	return diags
}

// validateCIDRBlock validates a single CIDR block
func validateCIDRBlock(cidr string, index int) diag.Diagnostics {
	var diags diag.Diagnostics

	_, ipNet, err := net.ParseCIDR(cidr)
	if err != nil {
		diags.AddError(
			"Validation Error",
			fmt.Sprintf("Invalid CIDR block at index %d: %s (%s)", index, cidr, err.Error()),
		)
		return diags
	}

	// Check for valid subnet sizes
	ones, bits := ipNet.Mask.Size()
	if ones < 8 {
		diags.AddWarning(
			"Network Size Warning",
			fmt.Sprintf("CIDR block %s has a very large subnet (/%d). Ensure this is intentional.", cidr, ones),
		)
	}

	if ones > 30 && bits == 32 {
		diags.AddWarning(
			"Network Size Warning",
			fmt.Sprintf("CIDR block %s has a very small subnet (/%d). Consider using a larger subnet.", cidr, ones),
		)
	}

	return diags
}

// isPrivateIP checks if an IP address is in private ranges
func isPrivateIP(ip net.IP) bool {
	private := []string{
		"10.0.0.0/8",
		"172.16.0.0/12",
		"192.168.0.0/16",
	}

	for _, p := range private {
		_, privateNet, _ := net.ParseCIDR(p)
		if privateNet.Contains(ip) {
			return true
		}
	}

	return false
}

// isReservedIP checks if an IP address is in reserved ranges
func isReservedIP(ip net.IP) bool {
	reserved := []string{
		"0.0.0.0/8",      // "This" Network
		"127.0.0.0/8",    // Loopback
		"169.254.0.0/16", // Link Local
		"224.0.0.0/4",    // Multicast
		"240.0.0.0/4",    // Reserved for future use
	}

	for _, r := range reserved {
		_, reservedNet, _ := net.ParseCIDR(r)
		if reservedNet.Contains(ip) {
			return true
		}
	}

	return false
}

// isWeakPreSharedKey checks for common weak PSK patterns
func isWeakPreSharedKey(psk string) bool {
	weakPatterns := []string{
		"password", "123456", "qwerty", "admin", "root",
		"test", "temp", "default", "secret", "key",
	}

	lowerPSK := strings.ToLower(psk)
	for _, pattern := range weakPatterns {
		if strings.Contains(lowerPSK, pattern) {
			return true
		}
	}

	// Check if it's just repeated characters
	if len(psk) > 0 {
		firstChar := psk[0]
		allSame := true
		for _, char := range psk {
			if byte(char) != firstChar {
				allSame = false
				break
			}
		}
		if allSame {
			return true
		}
	}

	// Check for simple patterns (e.g., "123123123")
	if len(psk) >= 6 {
		pattern := psk[:3]
		repeated := ""
		for i := 0; i < len(psk)/3; i++ {
			repeated += pattern
		}
		if strings.HasPrefix(psk, repeated) {
			return true
		}
	}

	return false
}
