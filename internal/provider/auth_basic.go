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
// Basic Authentication Provider
// -----------------------------------------------------------------------------

// BasicAuthProvider implements HTTP Basic Authentication
type BasicAuthProvider struct {
	config       *BasicAuthConfig
	providerData ProviderData

	// Health status
	healthStatus HealthStatus
	healthMu     sync.RWMutex
}

// BasicAuthConfig holds the configuration for Basic Authentication
type BasicAuthConfig struct {
	// Field mappings from provider schema
	UsernameFieldName string `json:"username_field_name"` // Field name for username in provider schema
	PasswordFieldName string `json:"password_field_name"` // Field name for password in provider schema

	// Encoding options
	Encoding          string `json:"encoding"`           // base64, raw
	CustomRealm       string `json:"custom_realm"`       // Optional realm for challenges

	// Advanced options
	CustomHeaders     map[string]string `json:"custom_headers"`
	CaseSensitive     bool              `json:"case_sensitive"`

	// Validation options
	ValidateCredentials bool   `json:"validate_credentials"` // Whether to validate credential format
	MinUsernameLength   int    `json:"min_username_length"`
	MinPasswordLength   int    `json:"min_password_length"`
	MaxUsernameLength   int    `json:"max_username_length"`
	MaxPasswordLength   int    `json:"max_password_length"`
	UsernamePattern     string `json:"username_pattern"`     // Regex pattern for username validation
	PasswordPattern     string `json:"password_pattern"`     // Regex pattern for password validation

	// Security options
	RequireHTTPS        bool `json:"require_https"`        // Enforce HTTPS for Basic Auth
	AllowEmptyPassword  bool `json:"allow_empty_password"` // Allow empty passwords (not recommended)
}

// NewBasicAuthProvider creates a new Basic Auth provider
func NewBasicAuthProvider() *BasicAuthProvider {
	return &BasicAuthProvider{
		healthStatus: HealthStatus{
			Healthy:     false,
			LastChecked: time.Now(),
			Message:     "Not initialized",
		},
	}
}

// GetType returns the authentication provider type
func (p *BasicAuthProvider) GetType() string {
	return "basic_auth"
}

// Initialize initializes the Basic Auth provider with configuration
func (p *BasicAuthProvider) Initialize(ctx context.Context, config *AuthenticationConfig, providerData ProviderData) error {
	// Parse Basic Auth-specific configuration
	basicConfig, err := p.parseConfig(config.Config)
	if err != nil {
		return fmt.Errorf("failed to parse Basic Auth configuration: %w", err)
	}

	p.config = basicConfig
	p.providerData = providerData

	// Set defaults
	if p.config.UsernameFieldName == "" {
		p.config.UsernameFieldName = "api_key" // Default to api_key for username
	}
	if p.config.PasswordFieldName == "" {
		p.config.PasswordFieldName = "api_secret" // Default to api_secret for password
	}
	if p.config.Encoding == "" {
		p.config.Encoding = "base64"
	}
	if p.config.CustomHeaders == nil {
		p.config.CustomHeaders = make(map[string]string)
	}

	// Update health status
	p.updateHealthStatus(true, "Initialized successfully", "")

	return nil
}

// parseConfig parses the raw configuration into BasicAuthConfig
func (p *BasicAuthProvider) parseConfig(rawConfig map[string]interface{}) (*BasicAuthConfig, error) {
	config := &BasicAuthConfig{
		CustomHeaders: make(map[string]string),
	}

	// Parse string fields
	if v, ok := rawConfig["username_field_name"].(string); ok {
		config.UsernameFieldName = v
	}
	if v, ok := rawConfig["password_field_name"].(string); ok {
		config.PasswordFieldName = v
	}
	if v, ok := rawConfig["encoding"].(string); ok {
		config.Encoding = v
	}
	if v, ok := rawConfig["custom_realm"].(string); ok {
		config.CustomRealm = v
	}
	if v, ok := rawConfig["username_pattern"].(string); ok {
		config.UsernamePattern = v
	}
	if v, ok := rawConfig["password_pattern"].(string); ok {
		config.PasswordPattern = v
	}

	// Parse boolean fields
	if v, ok := rawConfig["case_sensitive"].(bool); ok {
		config.CaseSensitive = v
	}
	if v, ok := rawConfig["validate_credentials"].(bool); ok {
		config.ValidateCredentials = v
	}
	if v, ok := rawConfig["require_https"].(bool); ok {
		config.RequireHTTPS = v
	}
	if v, ok := rawConfig["allow_empty_password"].(bool); ok {
		config.AllowEmptyPassword = v
	}

	// Parse int fields
	if v, ok := rawConfig["min_username_length"].(int); ok {
		config.MinUsernameLength = v
	}
	if v, ok := rawConfig["min_password_length"].(int); ok {
		config.MinPasswordLength = v
	}
	if v, ok := rawConfig["max_username_length"].(int); ok {
		config.MaxUsernameLength = v
	}
	if v, ok := rawConfig["max_password_length"].(int); ok {
		config.MaxPasswordLength = v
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

// Validate validates the Basic Auth provider configuration
func (p *BasicAuthProvider) Validate(config *AuthenticationConfig, providerData ProviderData) error {
	// Validate encoding type
	switch p.config.Encoding {
	case "base64", "raw":
		// Valid encodings
	default:
		return fmt.Errorf("invalid encoding type: %s (must be base64 or raw)", p.config.Encoding)
	}

	// Validate that username field is available
	username, exists := providerData.GetString(p.config.UsernameFieldName)
	if !exists || username == "" {
		return fmt.Errorf("username field '%s' is required but not provided", p.config.UsernameFieldName)
	}

	// Validate that password field is available
	password, exists := providerData.GetString(p.config.PasswordFieldName)
	if !exists {
		return fmt.Errorf("password field '%s' is required but not provided", p.config.PasswordFieldName)
	}

	// Check if empty password is allowed
	if password == "" && !p.config.AllowEmptyPassword {
		return fmt.Errorf("empty password not allowed (set allow_empty_password to true if needed)")
	}

	// Validate credential format if enabled
	if p.config.ValidateCredentials {
		if err := p.validateCredentials(username, password); err != nil {
			return fmt.Errorf("credential validation failed: %w", err)
		}
	}

	return nil
}

// validateCredentials validates the format of username and password
func (p *BasicAuthProvider) validateCredentials(username, password string) error {
	// Username validation
	if p.config.MinUsernameLength > 0 && len(username) < p.config.MinUsernameLength {
		return fmt.Errorf("username is too short (minimum length: %d)", p.config.MinUsernameLength)
	}
	if p.config.MaxUsernameLength > 0 && len(username) > p.config.MaxUsernameLength {
		return fmt.Errorf("username is too long (maximum length: %d)", p.config.MaxUsernameLength)
	}

	// Password validation
	if p.config.MinPasswordLength > 0 && len(password) < p.config.MinPasswordLength {
		return fmt.Errorf("password is too short (minimum length: %d)", p.config.MinPasswordLength)
	}
	if p.config.MaxPasswordLength > 0 && len(password) > p.config.MaxPasswordLength {
		return fmt.Errorf("password is too long (maximum length: %d)", p.config.MaxPasswordLength)
	}

	// Pattern validation would go here if needed
	// For now, we'll skip complex regex validation

	return nil
}

// GetRequiredProviderFields returns the required provider schema fields
func (p *BasicAuthProvider) GetRequiredProviderFields() []ProviderField {
	usernameFieldName := "api_key"
	passwordFieldName := "api_secret"

	if p.config != nil {
		if p.config.UsernameFieldName != "" {
			usernameFieldName = p.config.UsernameFieldName
		}
		if p.config.PasswordFieldName != "" {
			passwordFieldName = p.config.PasswordFieldName
		}
	}

	return []ProviderField{
		{
			Name:        usernameFieldName,
			Type:        "string",
			Required:    true,
			Sensitive:   false, // Username is typically not sensitive
			Description: "Username for Basic Authentication",
			EnvVar:      strings.ToUpper(usernameFieldName),
		},
		{
			Name:        passwordFieldName,
			Type:        "string",
			Required:    true,
			Sensitive:   true,
			Description: "Password for Basic Authentication",
			EnvVar:      strings.ToUpper(passwordFieldName),
		},
	}
}

// Authenticate applies Basic Authentication to an HTTP request
func (p *BasicAuthProvider) Authenticate(ctx context.Context, req *http.Request) error {
	// Get username and password
	username, exists := p.providerData.GetString(p.config.UsernameFieldName)
	if !exists || username == "" {
		p.updateHealthStatus(false, "Username not available", "Username field is empty")
		return fmt.Errorf("username not available")
	}

	password, exists := p.providerData.GetString(p.config.PasswordFieldName)
	if !exists {
		p.updateHealthStatus(false, "Password not available", "Password field is missing")
		return fmt.Errorf("password not available")
	}

	// Check empty password policy
	if password == "" && !p.config.AllowEmptyPassword {
		p.updateHealthStatus(false, "Empty password not allowed", "Empty passwords are not permitted")
		return fmt.Errorf("empty password not allowed")
	}

	// Check HTTPS requirement
	if p.config.RequireHTTPS && req.URL.Scheme != "https" {
		p.updateHealthStatus(false, "HTTPS required for Basic Auth", "Basic Auth requires HTTPS for security")
		return fmt.Errorf("Basic Authentication requires HTTPS")
	}

	// Create Basic Auth header
	authHeader, err := p.createBasicAuthHeader(username, password)
	if err != nil {
		p.updateHealthStatus(false, "Failed to create auth header", err.Error())
		return fmt.Errorf("failed to create Basic Auth header: %w", err)
	}

	// Set authorization header
	req.Header.Set("Authorization", authHeader)

	// Add custom headers
	for key, value := range p.config.CustomHeaders {
		req.Header.Set(key, value)
	}

	p.updateHealthStatus(true, "Authentication applied successfully", "")
	return nil
}

// createBasicAuthHeader creates the Basic Authentication header value
func (p *BasicAuthProvider) createBasicAuthHeader(username, password string) (string, error) {
	// Combine username and password
	credentials := username + ":" + password

	// Apply encoding
	switch p.config.Encoding {
	case "base64":
		encoded := base64.StdEncoding.EncodeToString([]byte(credentials))
		return "Basic " + encoded, nil
	case "raw":
		// Raw encoding (not standard, but some APIs might use it)
		return "Basic " + credentials, nil
	default:
		return "", fmt.Errorf("unsupported encoding: %s", p.config.Encoding)
	}
}

// RefreshToken is a no-op for Basic Authentication (credentials don't refresh)
func (p *BasicAuthProvider) RefreshToken(ctx context.Context) error {
	// Basic Auth credentials don't refresh, but we can validate they're still available
	username, exists := p.providerData.GetString(p.config.UsernameFieldName)
	if !exists || username == "" {
		p.updateHealthStatus(false, "Username not available", "Username field is empty")
		return fmt.Errorf("username not available")
	}

	password, exists := p.providerData.GetString(p.config.PasswordFieldName)
	if !exists {
		p.updateHealthStatus(false, "Password not available", "Password field is missing")
		return fmt.Errorf("password not available")
	}

	// Validate credentials if enabled
	if p.config.ValidateCredentials {
		if err := p.validateCredentials(username, password); err != nil {
			p.updateHealthStatus(false, "Credential validation failed", err.Error())
			return fmt.Errorf("credential validation failed: %w", err)
		}
	}

	p.updateHealthStatus(true, "Credentials validated successfully", "")
	return nil
}

// IsExpired always returns false for Basic Auth (credentials don't expire automatically)
func (p *BasicAuthProvider) IsExpired() bool {
	return false
}

// Close cleans up the Basic Auth provider
func (p *BasicAuthProvider) Close() error {
	p.updateHealthStatus(false, "Closed", "")
	return nil
}

// GetHealthStatus returns the current health status
func (p *BasicAuthProvider) GetHealthStatus() HealthStatus {
	p.healthMu.RLock()
	defer p.healthMu.RUnlock()

	// Update last checked time
	status := p.healthStatus
	status.LastChecked = time.Now()

	// Check if credentials are available
	if p.providerData != nil {
		username, usernameExists := p.providerData.GetString(p.config.UsernameFieldName)
		password, passwordExists := p.providerData.GetString(p.config.PasswordFieldName)

		if !usernameExists || username == "" {
			status.Healthy = false
			status.Message = "Username not available"
		} else if !passwordExists {
			status.Healthy = false
			status.Message = "Password not available"
		} else if password == "" && !p.config.AllowEmptyPassword {
			status.Healthy = false
			status.Message = "Empty password not allowed"
		} else {
			status.Healthy = true
			status.Message = "Credentials available"
			status.Error = ""
		}
	}

	return status
}

// updateHealthStatus updates the health status
func (p *BasicAuthProvider) updateHealthStatus(healthy bool, message, error string) {
	p.healthMu.Lock()
	defer p.healthMu.Unlock()

	p.healthStatus = HealthStatus{
		Healthy:     healthy,
		LastChecked: time.Now(),
		Message:     message,
		Error:       error,
	}
}
