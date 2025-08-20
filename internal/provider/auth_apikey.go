package provider

import (
	"context"
	"encoding/base64"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"
)

// -----------------------------------------------------------------------------
// Enhanced API Key Authentication Provider
// -----------------------------------------------------------------------------

// EnhancedAPIKeyProvider implements API Key authentication with multiple
// methods and configurable options
type EnhancedAPIKeyProvider struct {
	config       *APIKeyConfig
	providerData ProviderData

	// Health status
	healthStatus HealthStatus
	healthMu     sync.RWMutex
}

// APIKeyConfig holds the configuration for API Key authentication
type APIKeyConfig struct {
	// Key placement method
	Method string `json:"method"` // header, query_param, body, custom

	// Header-based configuration
	HeaderName string `json:"header_name"`

	// Query parameter-based configuration
	QueryParamName string `json:"query_param_name"`

	// Body-based configuration (for POST/PUT requests)
	BodyFieldName string `json:"body_field_name"`

	// Key formatting
	Prefix string `json:"prefix"` // e.g., "Bearer ", "Token ", etc.
	Suffix string `json:"suffix"` // Optional suffix
	Format string `json:"format"` // raw, base64, hex, etc.

	// Provider field mapping
	KeyFieldName string `json:"key_field_name"` // Field name in provider schema

	// Advanced options
	CaseSensitive bool              `json:"case_sensitive"`
	CustomHeaders map[string]string `json:"custom_headers"`

	// Validation options
	ValidateFormat bool   `json:"validate_format"`
	MinLength      int    `json:"min_length"`
	MaxLength      int    `json:"max_length"`
	AllowedChars   string `json:"allowed_chars"` // regex pattern
}

// NewEnhancedAPIKeyProvider creates a new enhanced API Key provider
func NewEnhancedAPIKeyProvider() *EnhancedAPIKeyProvider {
	return &EnhancedAPIKeyProvider{
		healthStatus: HealthStatus{
			Healthy:     false,
			LastChecked: time.Now(),
			Message:     "Not initialized",
		},
	}
}

// GetType returns the authentication provider type
func (p *EnhancedAPIKeyProvider) GetType() string {
	return "api_key"
}

// Initialize initializes the API Key provider with configuration
func (p *EnhancedAPIKeyProvider) Initialize(ctx context.Context, config *AuthenticationConfig, providerData ProviderData) error {
	// Parse API Key-specific configuration
	apiKeyConfig, err := p.parseConfig(config.Config)
	if err != nil {
		return fmt.Errorf("failed to parse API Key configuration: %w", err)
	}

	p.config = apiKeyConfig
	p.providerData = providerData

	// Set defaults
	if p.config.Method == "" {
		p.config.Method = "header"
	}
	if p.config.HeaderName == "" {
		p.config.HeaderName = "X-API-Key"
	}
	if p.config.KeyFieldName == "" {
		p.config.KeyFieldName = "api_key"
	}
	if p.config.Format == "" {
		p.config.Format = "raw"
	}
	if p.config.CustomHeaders == nil {
		p.config.CustomHeaders = make(map[string]string)
	}

	// Update health status
	p.updateHealthStatus(true, "Initialized successfully", "")

	return nil
}

// parseConfig parses the raw configuration into APIKeyConfig
func (p *EnhancedAPIKeyProvider) parseConfig(rawConfig map[string]interface{}) (*APIKeyConfig, error) {
	config := &APIKeyConfig{
		CustomHeaders: make(map[string]string),
	}

	// Parse string fields
	if v, ok := rawConfig["method"].(string); ok {
		config.Method = v
	}
	if v, ok := rawConfig["header_name"].(string); ok {
		config.HeaderName = v
	}
	if v, ok := rawConfig["query_param_name"].(string); ok {
		config.QueryParamName = v
	}
	if v, ok := rawConfig["body_field_name"].(string); ok {
		config.BodyFieldName = v
	}
	if v, ok := rawConfig["prefix"].(string); ok {
		config.Prefix = v
	}
	if v, ok := rawConfig["suffix"].(string); ok {
		config.Suffix = v
	}
	if v, ok := rawConfig["format"].(string); ok {
		config.Format = v
	}
	if v, ok := rawConfig["key_field_name"].(string); ok {
		config.KeyFieldName = v
	}
	if v, ok := rawConfig["allowed_chars"].(string); ok {
		config.AllowedChars = v
	}

	// Parse boolean fields
	if v, ok := rawConfig["case_sensitive"].(bool); ok {
		config.CaseSensitive = v
	}
	if v, ok := rawConfig["validate_format"].(bool); ok {
		config.ValidateFormat = v
	}

	// Parse int fields
	if v, ok := rawConfig["min_length"].(int); ok {
		config.MinLength = v
	}
	if v, ok := rawConfig["max_length"].(int); ok {
		config.MaxLength = v
	}

	// Parse map fields
	if v, ok := rawConfig["custom_headers"].(map[string]interface{}); ok {
		for key, value := range v {
			if s, ok := value.(string); ok {
				config.CustomHeaders[key] = s
			}
		}
	}

	return config, nil
}

// Validate validates the API Key provider configuration
func (p *EnhancedAPIKeyProvider) Validate(config *AuthenticationConfig, providerData ProviderData) error {
	// Validate method
	switch p.config.Method {
	case "header", "query_param", "body", "custom":
		// Valid methods
	default:
		return fmt.Errorf("invalid API Key method: %s (must be header, query_param, body, or custom)", p.config.Method)
	}

	// Validate method-specific configuration
	switch p.config.Method {
	case "header":
		if p.config.HeaderName == "" {
			return fmt.Errorf("header_name is required for header-based API Key authentication")
		}
	case "query_param":
		if p.config.QueryParamName == "" {
			return fmt.Errorf("query_param_name is required for query parameter-based API Key authentication")
		}
	case "body":
		if p.config.BodyFieldName == "" {
			return fmt.Errorf("body_field_name is required for body-based API Key authentication")
		}
	}

	// Validate that the API key field is available
	apiKey, exists := providerData.GetString(p.config.KeyFieldName)
	if !exists || apiKey == "" {
		return fmt.Errorf("API Key field '%s' is required but not provided", p.config.KeyFieldName)
	}

	// Validate API key format if enabled
	if p.config.ValidateFormat {
		if err := p.validateAPIKeyFormat(apiKey); err != nil {
			return fmt.Errorf("API Key validation failed: %w", err)
		}
	}

	return nil
}

// validateAPIKeyFormat validates the format of the API key
func (p *EnhancedAPIKeyProvider) validateAPIKeyFormat(apiKey string) error {
	// Length validation
	if p.config.MinLength > 0 && len(apiKey) < p.config.MinLength {
		return fmt.Errorf("API Key is too short (minimum length: %d)", p.config.MinLength)
	}
	if p.config.MaxLength > 0 && len(apiKey) > p.config.MaxLength {
		return fmt.Errorf("API Key is too long (maximum length: %d)", p.config.MaxLength)
	}

	// Character validation (if pattern specified)
	if p.config.AllowedChars != "" {
		// Implement regex validation if needed
		// For now, we'll skip complex regex validation
	}

	return nil
}

// GetRequiredProviderFields returns the required provider schema fields
func (p *EnhancedAPIKeyProvider) GetRequiredProviderFields() []ProviderField {
	keyFieldName := "api_key"
	if p.config != nil && p.config.KeyFieldName != "" {
		keyFieldName = p.config.KeyFieldName
	}

	return []ProviderField{
		{
			Name:        keyFieldName,
			Type:        "string",
			Required:    true,
			Sensitive:   true,
			Description: "API Key for authentication",
			EnvVar:      strings.ToUpper(keyFieldName),
		},
	}
}

// Authenticate applies API Key authentication to an HTTP request
func (p *EnhancedAPIKeyProvider) Authenticate(ctx context.Context, req *http.Request) error {
	// Get the API key
	apiKey, exists := p.providerData.GetString(p.config.KeyFieldName)
	if !exists || apiKey == "" {
		p.updateHealthStatus(false, "API Key not available", "API key field is empty")
		return fmt.Errorf("API Key not available")
	}

	// Format the API key
	formattedKey, err := p.formatAPIKey(apiKey)
	if err != nil {
		p.updateHealthStatus(false, "API Key formatting failed", err.Error())
		return fmt.Errorf("failed to format API Key: %w", err)
	}

	// Apply authentication based on method
	switch p.config.Method {
	case "header":
		p.applyHeaderAuth(req, formattedKey)
	case "query_param":
		p.applyQueryParamAuth(req, formattedKey)
	case "body":
		// Body-based auth would need to be handled during request body creation
		// For now, we'll add a custom header to indicate body auth is needed
		req.Header.Set("X-API-Key-Body-Field", p.config.BodyFieldName)
		req.Header.Set("X-API-Key-Body-Value", formattedKey)
	case "custom":
		// Custom method would be handled by custom logic
		return fmt.Errorf("custom API Key method not implemented")
	}

	// Add any custom headers
	for key, value := range p.config.CustomHeaders {
		req.Header.Set(key, value)
	}

	p.updateHealthStatus(true, "Authentication applied successfully", "")
	return nil
}

// formatAPIKey formats the API key according to configuration
func (p *EnhancedAPIKeyProvider) formatAPIKey(apiKey string) (string, error) {
	formatted := apiKey

	// Apply format transformation
	switch p.config.Format {
	case "raw":
		// No transformation
	case "base64":
		formatted = base64.StdEncoding.EncodeToString([]byte(apiKey))
	case "base64_url":
		formatted = base64.URLEncoding.EncodeToString([]byte(apiKey))
	case "hex":
		formatted = fmt.Sprintf("%x", []byte(apiKey))
	case "upper":
		formatted = strings.ToUpper(apiKey)
	case "lower":
		formatted = strings.ToLower(apiKey)
	default:
		return "", fmt.Errorf("unsupported API Key format: %s", p.config.Format)
	}

	// Apply prefix and suffix
	if p.config.Prefix != "" {
		formatted = p.config.Prefix + formatted
	}
	if p.config.Suffix != "" {
		formatted = formatted + p.config.Suffix
	}

	return formatted, nil
}

// applyHeaderAuth applies header-based authentication
func (p *EnhancedAPIKeyProvider) applyHeaderAuth(req *http.Request, formattedKey string) {
	headerName := p.config.HeaderName
	if !p.config.CaseSensitive {
		// Normalize header name to standard case
		headerName = http.CanonicalHeaderKey(headerName)
	}
	req.Header.Set(headerName, formattedKey)
}

// applyQueryParamAuth applies query parameter-based authentication
func (p *EnhancedAPIKeyProvider) applyQueryParamAuth(req *http.Request, formattedKey string) {
	query := req.URL.Query()
	query.Set(p.config.QueryParamName, formattedKey)
	req.URL.RawQuery = query.Encode()
}

// RefreshToken is a no-op for API Key authentication (keys don't refresh)
func (p *EnhancedAPIKeyProvider) RefreshToken(ctx context.Context) error {
	// API keys don't need refreshing, but we can validate they're still available
	apiKey, exists := p.providerData.GetString(p.config.KeyFieldName)
	if !exists || apiKey == "" {
		p.updateHealthStatus(false, "API Key not available", "API key field is empty")
		return fmt.Errorf("API Key not available")
	}

	// Validate format if enabled
	if p.config.ValidateFormat {
		if err := p.validateAPIKeyFormat(apiKey); err != nil {
			p.updateHealthStatus(false, "API Key format validation failed", err.Error())
			return fmt.Errorf("API Key format validation failed: %w", err)
		}
	}

	p.updateHealthStatus(true, "API Key validated successfully", "")
	return nil
}

// IsExpired always returns false for API Keys (they don't expire automatically)
func (p *EnhancedAPIKeyProvider) IsExpired() bool {
	return false
}

// Close cleans up the API Key provider
func (p *EnhancedAPIKeyProvider) Close() error {
	p.updateHealthStatus(false, "Closed", "")
	return nil
}

// GetHealthStatus returns the current health status
func (p *EnhancedAPIKeyProvider) GetHealthStatus() HealthStatus {
	p.healthMu.RLock()
	defer p.healthMu.RUnlock()

	// Update last checked time
	status := p.healthStatus
	status.LastChecked = time.Now()

	// Check if API key is available
	if p.providerData != nil {
		apiKey, exists := p.providerData.GetString(p.config.KeyFieldName)
		if !exists || apiKey == "" {
			status.Healthy = false
			status.Message = "API Key not available"
		} else {
			status.Healthy = true
			status.Message = "API Key available"
			status.Error = ""
		}
	}

	return status
}

// updateHealthStatus updates the health status
func (p *EnhancedAPIKeyProvider) updateHealthStatus(healthy bool, message, error string) {
	p.healthMu.Lock()
	defer p.healthMu.Unlock()

	p.healthStatus = HealthStatus{
		Healthy:     healthy,
		LastChecked: time.Now(),
		Message:     message,
		Error:       error,
	}
}
