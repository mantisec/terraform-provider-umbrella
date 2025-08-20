package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// -----------------------------------------------------------------------------
// Custom Authentication Provider
// -----------------------------------------------------------------------------

// CustomAuthProvider implements extensible custom authentication logic
// that can be configured to work with proprietary or complex authentication schemes
type CustomAuthProvider struct {
	config       *CustomAuthConfig
	providerData ProviderData
	httpClient   *http.Client

	// Authentication state
	authData     map[string]interface{} // Stores auth tokens, session IDs, etc.
	expires      time.Time
	refreshAfter time.Time
	mu           sync.RWMutex

	// Health status
	healthStatus HealthStatus
	healthMu     sync.RWMutex
}

// CustomAuthConfig holds the configuration for custom authentication
type CustomAuthConfig struct {
	// Multi-step authentication
	Steps []*AuthStep `json:"steps"`

	// Final token configuration
	TokenField      string `json:"token_field"`       // Field name that contains the final token
	ExpiryField     string `json:"expiry_field"`      // Field name that contains token expiry
	HeaderFormat    string `json:"header_format"`     // Format for Authorization header (e.g., "Bearer {token}")

	// Provider field mappings
	FieldMappings   map[string]string `json:"field_mappings"` // Maps provider fields to auth step variables

	// Token refresh configuration
	RefreshConfig   *RefreshConfig `json:"refresh_config,omitempty"`

	// Global options
	Timeout         time.Duration     `json:"timeout"`
	MaxRetries      int               `json:"max_retries"`
	RetryDelay      time.Duration     `json:"retry_delay"`
	CustomHeaders   map[string]string `json:"custom_headers"`

	// Validation and transformation
	ResponseValidators []*ResponseValidator `json:"response_validators,omitempty"`
	ValueTransformers  []*ValueTransformer  `json:"value_transformers,omitempty"`
}

// AuthStep represents a single step in a multi-step authentication process
type AuthStep struct {
	Name         string            `json:"name"`
	Method       string            `json:"method"`       // HTTP method (GET, POST, PUT, etc.)
	URL          string            `json:"url"`          // Request URL (supports variable substitution)
	Headers      map[string]string `json:"headers"`      // Request headers (supports variable substitution)
	Body         string            `json:"body"`         // Request body (supports variable substitution)
	BodyFormat   string            `json:"body_format"`  // json, form, raw
	QueryParams  map[string]string `json:"query_params"` // Query parameters (supports variable substitution)

	// Response processing
	Extract      map[string]string `json:"extract"`      // Extract values from response: field_name -> JSON path
	StoreAs      map[string]string `json:"store_as"`     // Store extracted values: source_field -> storage_key

	// Step conditions
	Required     bool   `json:"required"`      // Whether this step is required to succeed
	SkipIf       string `json:"skip_if"`       // Condition to skip this step
	RetryOn      []int  `json:"retry_on"`      // HTTP status codes to retry on

	// Step-specific options
	Timeout      time.Duration `json:"timeout"`      // Override global timeout
	MaxRetries   int           `json:"max_retries"`  // Override global max retries
}

// RefreshConfig holds token refresh configuration
type RefreshConfig struct {
	Enabled       bool              `json:"enabled"`
	URL           string            `json:"url"`
	Method        string            `json:"method"`
	Headers       map[string]string `json:"headers"`
	Body          string            `json:"body"`
	BodyFormat    string            `json:"body_format"`
	TokenField    string            `json:"token_field"`
	RefreshBuffer time.Duration     `json:"refresh_buffer"`
}

// ResponseValidator defines validation rules for authentication responses
type ResponseValidator struct {
	Field     string      `json:"field"`      // JSON path to field to validate
	Required  bool        `json:"required"`   // Whether field is required
	Type      string      `json:"type"`       // Expected type (string, int, bool, etc.)
	MinLength *int        `json:"min_length,omitempty"`
	MaxLength *int        `json:"max_length,omitempty"`
	Pattern   string      `json:"pattern"`    // Regex pattern
	Values    []string    `json:"values"`     // Allowed values
}

// ValueTransformer defines transformation rules for extracted values
type ValueTransformer struct {
	Field     string `json:"field"`      // Field to transform
	Transform string `json:"transform"`  // Transformation type (base64_encode, base64_decode, upper, lower, etc.)
	Args      []string `json:"args"`     // Transformation arguments
}

// NewCustomAuthProvider creates a new custom authentication provider
func NewCustomAuthProvider() *CustomAuthProvider {
	return &CustomAuthProvider{
		authData: make(map[string]interface{}),
		healthStatus: HealthStatus{
			Healthy:     false,
			LastChecked: time.Now(),
			Message:     "Not initialized",
		},
	}
}

// GetType returns the authentication provider type
func (p *CustomAuthProvider) GetType() string {
	return "custom"
}

// Initialize initializes the Custom Auth provider with configuration
func (p *CustomAuthProvider) Initialize(ctx context.Context, config *AuthenticationConfig, providerData ProviderData) error {
	// Parse Custom Auth-specific configuration
	customConfig, err := p.parseConfig(config.Config)
	if err != nil {
		return fmt.Errorf("failed to parse Custom Auth configuration: %w", err)
	}

	p.config = customConfig
	p.providerData = providerData

	// Set defaults
	if p.config.Timeout == 0 {
		p.config.Timeout = 30 * time.Second
	}
	if p.config.MaxRetries == 0 {
		p.config.MaxRetries = 3
	}
	if p.config.RetryDelay == 0 {
		p.config.RetryDelay = 1 * time.Second
	}
	if p.config.HeaderFormat == "" {
		p.config.HeaderFormat = "Bearer {token}"
	}
	if p.config.CustomHeaders == nil {
		p.config.CustomHeaders = make(map[string]string)
	}
	if p.config.FieldMappings == nil {
		p.config.FieldMappings = make(map[string]string)
	}

	// Create HTTP client
	p.httpClient = &http.Client{
		Timeout: p.config.Timeout,
	}

	// Perform initial authentication
	if err := p.performAuthentication(ctx); err != nil {
		return fmt.Errorf("initial authentication failed: %w", err)
	}

	// Update health status
	p.updateHealthStatus(true, "Initialized successfully", "")

	return nil
}

// parseConfig parses the raw configuration into CustomAuthConfig
func (p *CustomAuthProvider) parseConfig(rawConfig map[string]interface{}) (*CustomAuthConfig, error) {
	// For simplicity, we'll use JSON marshaling/unmarshaling
	// In a production implementation, you might want more sophisticated parsing
	configJSON, err := json.Marshal(rawConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal config: %w", err)
	}

	var config CustomAuthConfig
	if err := json.Unmarshal(configJSON, &config); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	return &config, nil
}

// Validate validates the Custom Auth provider configuration
func (p *CustomAuthProvider) Validate(config *AuthenticationConfig, providerData ProviderData) error {
	if len(p.config.Steps) == 0 {
		return fmt.Errorf("at least one authentication step is required")
	}

	// Validate each step
	for i, step := range p.config.Steps {
		if step.Name == "" {
			return fmt.Errorf("step %d is missing a name", i)
		}
		if step.Method == "" {
			return fmt.Errorf("step %s is missing HTTP method", step.Name)
		}
		if step.URL == "" {
			return fmt.Errorf("step %s is missing URL", step.Name)
		}
	}

	// Validate field mappings exist in provider data
	for providerField, _ := range p.config.FieldMappings {
		if _, exists := providerData.GetString(providerField); !exists {
			return fmt.Errorf("provider field '%s' referenced in field_mappings but not available", providerField)
		}
	}

	return nil
}

// GetRequiredProviderFields returns the required provider schema fields
func (p *CustomAuthProvider) GetRequiredProviderFields() []ProviderField {
	var fields []ProviderField

	// Extract required fields from field mappings
	for providerField, _ := range p.config.FieldMappings {
		fields = append(fields, ProviderField{
			Name:        providerField,
			Type:        "string",
			Required:    true,
			Sensitive:   true, // Assume custom auth fields are sensitive
			Description: fmt.Sprintf("Custom authentication field: %s", providerField),
			EnvVar:      strings.ToUpper(providerField),
		})
	}

	return fields
}

// performAuthentication performs the multi-step authentication process
func (p *CustomAuthProvider) performAuthentication(ctx context.Context) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	// Clear previous auth data
	p.authData = make(map[string]interface{})

	// Load provider field values into auth data
	for providerField, authField := range p.config.FieldMappings {
		if value, exists := p.providerData.GetString(providerField); exists {
			p.authData[authField] = value
		}
	}

	// Execute authentication steps
	for _, step := range p.config.Steps {
		if err := p.executeStep(ctx, step); err != nil {
			if step.Required {
				return fmt.Errorf("required step %s failed: %w", step.Name, err)
			}
			// Continue with non-required steps
			continue
		}
	}

	// Extract final token and expiry
	if p.config.TokenField != "" {
		if token, exists := p.authData[p.config.TokenField]; exists {
			if tokenStr, ok := token.(string); ok && tokenStr != "" {
				// Token successfully extracted
				if p.config.ExpiryField != "" {
					if expiry, exists := p.authData[p.config.ExpiryField]; exists {
						if expiryInt, ok := expiry.(float64); ok {
							p.expires = time.Unix(int64(expiryInt), 0)
							p.refreshAfter = p.expires.Add(-5 * time.Minute) // Default 5 min buffer
						} else if expiryStr, ok := expiry.(string); ok {
							if parsedTime, err := time.Parse(time.RFC3339, expiryStr); err == nil {
								p.expires = parsedTime
								p.refreshAfter = p.expires.Add(-5 * time.Minute)
							}
						}
					}
				}
			} else {
				return fmt.Errorf("token field %s is empty or not a string", p.config.TokenField)
			}
		} else {
			return fmt.Errorf("token field %s not found in auth data", p.config.TokenField)
		}
	}

	return nil
}

// executeStep executes a single authentication step
func (p *CustomAuthProvider) executeStep(ctx context.Context, step *AuthStep) error {
	// Skip step if condition is met
	if step.SkipIf != "" {
		if p.shouldSkipStep(step.SkipIf) {
			return nil
		}
	}

	// Prepare request
	req, err := p.buildStepRequest(ctx, step)
	if err != nil {
		return fmt.Errorf("failed to build request for step %s: %w", step.Name, err)
	}

	// Execute request with retries
	maxRetries := step.MaxRetries
	if maxRetries == 0 {
		maxRetries = p.config.MaxRetries
	}

	var resp *http.Response
	var lastErr error

	for attempt := 0; attempt <= maxRetries; attempt++ {
		if attempt > 0 {
			time.Sleep(p.config.RetryDelay)
		}

		resp, lastErr = p.httpClient.Do(req)
		if lastErr == nil {
			// Check if we should retry based on status code
			shouldRetry := false
			for _, retryCode := range step.RetryOn {
				if resp.StatusCode == retryCode {
					shouldRetry = true
					break
				}
			}

			if !shouldRetry {
				break
			}
		}

		if resp != nil {
			resp.Body.Close()
		}
	}

	if lastErr != nil {
		return fmt.Errorf("request failed after %d attempts: %w", maxRetries+1, lastErr)
	}
	defer resp.Body.Close()

	// Read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response body: %w", err)
	}

	// Check for successful status code
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("request failed with status %d: %s", resp.StatusCode, string(body))
	}

	// Parse response and extract values
	if err := p.processStepResponse(step, body); err != nil {
		return fmt.Errorf("failed to process response: %w", err)
	}

	return nil
}

// buildStepRequest builds an HTTP request for an authentication step
func (p *CustomAuthProvider) buildStepRequest(ctx context.Context, step *AuthStep) (*http.Request, error) {
	// Substitute variables in URL
	url := p.substituteVariables(step.URL)

	// Prepare request body
	var body io.Reader
	if step.Body != "" {
		bodyContent := p.substituteVariables(step.Body)

		switch step.BodyFormat {
		case "json":
			body = strings.NewReader(bodyContent)
		case "form":
			// Parse as form data
			formData, err := url.ParseQuery(bodyContent)
			if err != nil {
				return nil, fmt.Errorf("failed to parse form data: %w", err)
			}
			body = strings.NewReader(formData.Encode())
		case "raw", "":
			body = strings.NewReader(bodyContent)
		default:
			return nil, fmt.Errorf("unsupported body format: %s", step.BodyFormat)
		}
	}

	// Create request
	req, err := http.NewRequestWithContext(ctx, step.Method, url, body)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Set headers
	for key, value := range step.Headers {
		req.Header.Set(key, p.substituteVariables(value))
	}

	// Set global custom headers
	for key, value := range p.config.CustomHeaders {
		req.Header.Set(key, p.substituteVariables(value))
	}

	// Set content type based on body format
	if step.Body != "" && req.Header.Get("Content-Type") == "" {
		switch step.BodyFormat {
		case "json":
			req.Header.Set("Content-Type", "application/json")
		case "form":
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		}
	}

	// Add query parameters
	if len(step.QueryParams) > 0 {
		query := req.URL.Query()
		for key, value := range step.QueryParams {
			query.Set(key, p.substituteVariables(value))
		}
		req.URL.RawQuery = query.Encode()
	}

	return req, nil
}

// processStepResponse processes the response from an authentication step
func (p *CustomAuthProvider) processStepResponse(step *AuthStep, body []byte) error {
	// Parse JSON response
	var response map[string]interface{}
	if err := json.Unmarshal(body, &response); err != nil {
		return fmt.Errorf("failed to parse JSON response: %w", err)
	}

	// Extract values using JSON paths
	for fieldName, jsonPath := range step.Extract {
		value := p.extractJSONValue(response, jsonPath)
		if value != nil {
			// Store the extracted value
			storeKey := fieldName
			if storeName, exists := step.StoreAs[fieldName]; exists {
				storeKey = storeName
			}
			p.authData[storeKey] = value
		}
	}

	return nil
}

// substituteVariables substitutes variables in a string with values from authData
func (p *CustomAuthProvider) substituteVariables(input string) string {
	result := input

	// Simple variable substitution: {variable_name}
	for key, value := range p.authData {
		placeholder := "{" + key + "}"
		if valueStr, ok := value.(string); ok {
			result = strings.ReplaceAll(result, placeholder, valueStr)
		}
	}

	return result
}

// extractJSONValue extracts a value from a JSON response using a simple JSON path
func (p *CustomAuthProvider) extractJSONValue(data map[string]interface{}, jsonPath string) interface{} {
	// Simple JSON path implementation: field1.field2.field3
	parts := strings.Split(jsonPath, ".")
	current := data

	for i, part := range parts {
		if i == len(parts)-1 {
			// Last part, return the value
			return current[part]
		}

		// Navigate to next level
		if next, ok := current[part].(map[string]interface{}); ok {
			current = next
		} else {
			return nil
		}
	}

	return nil
}

// shouldSkipStep evaluates whether a step should be skipped
func (p *CustomAuthProvider) shouldSkipStep(condition string) bool {
	// Simple condition evaluation
	// For now, just check if a field exists and is not empty
	if strings.HasPrefix(condition, "!empty(") && strings.HasSuffix(condition, ")") {
		fieldName := condition[7 : len(condition)-1] // Extract field name
		if value, exists := p.authData[fieldName]; exists {
			if valueStr, ok := value.(string); ok {
				return valueStr != ""
			}
		}
	}

	return false
}

// Authenticate applies custom authentication to an HTTP request
func (p *CustomAuthProvider) Authenticate(ctx context.Context, req *http.Request) error {
	p.mu.RLock()
	defer p.mu.RUnlock()

	// Check if authentication needs refreshing
	if p.needsRefresh() && p.config.RefreshConfig != nil && p.config.RefreshConfig.Enabled {
		p.mu.RUnlock()
		err := p.RefreshToken(ctx)
		p.mu.RLock()
		if err != nil {
			p.updateHealthStatus(false, "Token refresh failed", err.Error())
			return fmt.Errorf("failed to refresh authentication: %w", err)
		}
	}

	// Get the authentication token
	if p.config.TokenField == "" {
		p.updateHealthStatus(false, "No token field configured", "token_field is not set")
		return fmt.Errorf("no token field configured")
	}

	token, exists := p.authData[p.config.TokenField]
	if !exists {
		p.updateHealthStatus(false, "Token not available", "Token field is missing from auth data")
		return fmt.Errorf("authentication token not available")
	}

	tokenStr, ok := token.(string)
	if !ok || tokenStr == "" {
		p.updateHealthStatus(false, "Invalid token", "Token is not a string or is empty")
		return fmt.Errorf("invalid authentication token")
	}

	// Format authentication header
	authHeader := p.substituteVariables(p.config.HeaderFormat)
	authHeader = strings.ReplaceAll(authHeader, "{token}", tokenStr)

	req.Header.Set("Authorization", authHeader)

	// Add custom headers
	for key, value := range p.config.CustomHeaders {
		req.Header.Set(key, p.substituteVariables(value))
	}

	p.updateHealthStatus(true, "Authentication applied successfully", "")
	return nil
}

// RefreshToken refreshes the authentication token
func (p *CustomAuthProvider) RefreshToken(ctx context.Context) error {
	if p.config.RefreshConfig == nil || !p.config.RefreshConfig.Enabled {
		// Re-run the authentication process
		return p.performAuthentication(ctx)
	}

	// Use dedicated refresh endpoint
	return p.performTokenRefresh(ctx)
}

// performTokenRefresh performs token refresh using the refresh configuration
func (p *CustomAuthProvider) performTokenRefresh(ctx context.Context) error {
	// This would implement the refresh logic similar to executeStep
	// For brevity, we'll just re-run the full authentication process
	return p.performAuthentication(ctx)
}

// IsExpired checks if the current authentication is expired
func (p *CustomAuthProvider) IsExpired() bool {
	p.mu.RLock()
	defer p.mu.RUnlock()

	return p.needsRefresh()
}

// needsRefresh checks if authentication needs refreshing (assumes lock is held)
func (p *CustomAuthProvider) needsRefresh() bool {
	if p.config.TokenField == "" {
		return true
	}

	if _, exists := p.authData[p.config.TokenField]; !exists {
		return true
	}

	if p.expires.IsZero() {
		return false // No expiry info, assume valid
	}

	return time.Now().After(p.refreshAfter)
}

// Close cleans up the custom authentication provider
func (p *CustomAuthProvider) Close() error {
	p.mu.Lock()
	defer p.mu.Unlock()

	// Clear sensitive data
	p.authData = make(map[string]interface{})
	p.expires = time.Time{}
	p.refreshAfter = time.Time{}

	p.updateHealthStatus(false, "Closed", "")
	return nil
}

// GetHealthStatus returns the current health status
func (p *CustomAuthProvider) GetHealthStatus() HealthStatus {
	p.healthMu.RLock()
	defer p.healthMu.RUnlock()

	// Update last checked time
	status := p.healthStatus
	status.LastChecked = time.Now()

	// Check authentication state
	if p.config.TokenField == "" {
		status.Healthy = false
		status.Message = "No token field configured"
	} else if token, exists := p.authData[p.config.TokenField]; !exists {
		status.Healthy = false
		status.Message = "Authentication token not available"
	} else if tokenStr, ok := token.(string); !ok || tokenStr == "" {
		status.Healthy = false
		status.Message = "Invalid authentication token"
	} else if p.needsRefresh() && (p.config.RefreshConfig == nil || !p.config.RefreshConfig.Enabled) {
		status.Healthy = false
		status.Message = "Authentication expired and refresh not configured"
	} else {
		status.Healthy = true
		status.Message = "Authentication available"
		status.Error = ""
	}

	return status
}

// updateHealthStatus updates the health status
func (p *CustomAuthProvider) updateHealthStatus(healthy bool, message, error string) {
	p.healthMu.Lock()
	defer p.healthMu.Unlock()

	p.healthStatus = HealthStatus{
		Healthy:     healthy,
		LastChecked: time.Now(),
		Message:     message,
		Error:       error,
	}
}
