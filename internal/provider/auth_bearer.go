package provider

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"
)

// -----------------------------------------------------------------------------
// Enhanced Bearer Token Authentication Provider
// -----------------------------------------------------------------------------

// EnhancedBearerTokenProvider implements Bearer Token authentication
// with enhanced features including JWT validation and token refresh
type EnhancedBearerTokenProvider struct {
	config       *BearerTokenConfig
	providerData ProviderData
	httpClient   *http.Client

	// Token state
	token        string
	tokenType    string
	expires      time.Time
	refreshAfter time.Time
	mu           sync.RWMutex

	// Health status
	healthStatus HealthStatus
	healthMu     sync.RWMutex
}

// BearerTokenConfig holds the configuration for Bearer Token authentication
type BearerTokenConfig struct {
	// Token source configuration
	TokenSource      string `json:"token_source"`       // config, environment, file, url
	TokenFieldName   string `json:"token_field_name"`   // Field name in provider schema
	EnvVarName       string `json:"env_var_name"`       // Environment variable name
	TokenFilePath    string `json:"token_file_path"`    // Path to token file
	TokenURL         string `json:"token_url"`          // URL to fetch token from

	// Token format and validation
	TokenFormat      string `json:"token_format"`       // raw, jwt, base64
	ValidateToken    bool   `json:"validate_token"`     // Whether to validate token format
	TokenPrefix      string `json:"token_prefix"`       // Optional prefix (default: "Bearer")

	// JWT-specific configuration
	JWTValidation    *JWTValidationConfig `json:"jwt_validation,omitempty"`

	// Token refresh configuration
	RefreshEnabled   bool          `json:"refresh_enabled"`
	RefreshURL       string        `json:"refresh_url"`
	RefreshMethod    string        `json:"refresh_method"`    // GET, POST, PUT
	RefreshHeaders   map[string]string `json:"refresh_headers"`
	RefreshBody      string        `json:"refresh_body"`
	RefreshBuffer    time.Duration `json:"refresh_buffer"`

	// HTTP client configuration
	Timeout          time.Duration     `json:"timeout"`
	CustomHeaders    map[string]string `json:"custom_headers"`

	// Validation options
	MinLength        int    `json:"min_length"`
	MaxLength        int    `json:"max_length"`
	RequiredClaims   []string `json:"required_claims"` // For JWT tokens
}

// JWTValidationConfig holds JWT validation configuration
type JWTValidationConfig struct {
	VerifySignature  bool     `json:"verify_signature"`
	VerifyExpiry     bool     `json:"verify_expiry"`
	VerifyIssuer     bool     `json:"verify_issuer"`
	VerifyAudience   bool     `json:"verify_audience"`
	ExpectedIssuer   string   `json:"expected_issuer"`
	ExpectedAudience []string `json:"expected_audience"`
	SigningKey       string   `json:"signing_key"`      // For HMAC verification
	SigningKeyFile   string   `json:"signing_key_file"` // Path to signing key file
}

// NewEnhancedBearerTokenProvider creates a new enhanced Bearer Token provider
func NewEnhancedBearerTokenProvider() *EnhancedBearerTokenProvider {
	return &EnhancedBearerTokenProvider{
		healthStatus: HealthStatus{
			Healthy:     false,
			LastChecked: time.Now(),
			Message:     "Not initialized",
		},
	}
}

// GetType returns the authentication provider type
func (p *EnhancedBearerTokenProvider) GetType() string {
	return "bearer_token"
}

// Initialize initializes the Bearer Token provider with configuration
func (p *EnhancedBearerTokenProvider) Initialize(ctx context.Context, config *AuthenticationConfig, providerData ProviderData) error {
	// Parse Bearer Token-specific configuration
	bearerConfig, err := p.parseConfig(config.Config)
	if err != nil {
		return fmt.Errorf("failed to parse Bearer Token configuration: %w", err)
	}

	p.config = bearerConfig
	p.providerData = providerData

	// Set defaults
	if p.config.TokenSource == "" {
		p.config.TokenSource = "config"
	}
	if p.config.TokenFieldName == "" {
		p.config.TokenFieldName = "api_key"
	}
	if p.config.TokenFormat == "" {
		p.config.TokenFormat = "raw"
	}
	if p.config.TokenPrefix == "" {
		p.config.TokenPrefix = "Bearer"
	}
	if p.config.RefreshMethod == "" {
		p.config.RefreshMethod = "POST"
	}
	if p.config.RefreshBuffer == 0 {
		p.config.RefreshBuffer = 5 * time.Minute
	}
	if p.config.Timeout == 0 {
		p.config.Timeout = 30 * time.Second
	}
	if p.config.CustomHeaders == nil {
		p.config.CustomHeaders = make(map[string]string)
	}
	if p.config.RefreshHeaders == nil {
		p.config.RefreshHeaders = make(map[string]string)
	}

	// Create HTTP client if refresh is enabled
	if p.config.RefreshEnabled {
		p.httpClient = &http.Client{
			Timeout: p.config.Timeout,
		}
	}

	// Load initial token
	if err := p.loadToken(ctx); err != nil {
		return fmt.Errorf("failed to load initial token: %w", err)
	}

	// Update health status
	p.updateHealthStatus(true, "Initialized successfully", "")

	return nil
}

// parseConfig parses the raw configuration into BearerTokenConfig
func (p *EnhancedBearerTokenProvider) parseConfig(rawConfig map[string]interface{}) (*BearerTokenConfig, error) {
	config := &BearerTokenConfig{
		CustomHeaders: make(map[string]string),
		RefreshHeaders: make(map[string]string),
	}

	// Parse string fields
	if v, ok := rawConfig["token_source"].(string); ok {
		config.TokenSource = v
	}
	if v, ok := rawConfig["token_field_name"].(string); ok {
		config.TokenFieldName = v
	}
	if v, ok := rawConfig["env_var_name"].(string); ok {
		config.EnvVarName = v
	}
	if v, ok := rawConfig["token_file_path"].(string); ok {
		config.TokenFilePath = v
	}
	if v, ok := rawConfig["token_url"].(string); ok {
		config.TokenURL = v
	}
	if v, ok := rawConfig["token_format"].(string); ok {
		config.TokenFormat = v
	}
	if v, ok := rawConfig["token_prefix"].(string); ok {
		config.TokenPrefix = v
	}
	if v, ok := rawConfig["refresh_url"].(string); ok {
		config.RefreshURL = v
	}
	if v, ok := rawConfig["refresh_method"].(string); ok {
		config.RefreshMethod = v
	}
	if v, ok := rawConfig["refresh_body"].(string); ok {
		config.RefreshBody = v
	}

	// Parse duration fields
	if v, ok := rawConfig["refresh_buffer"].(string); ok {
		if duration, err := time.ParseDuration(v); err == nil {
			config.RefreshBuffer = duration
		}
	}
	if v, ok := rawConfig["timeout"].(string); ok {
		if duration, err := time.ParseDuration(v); err == nil {
			config.Timeout = duration
		}
	}

	// Parse boolean fields
	if v, ok := rawConfig["validate_token"].(bool); ok {
		config.ValidateToken = v
	}
	if v, ok := rawConfig["refresh_enabled"].(bool); ok {
		config.RefreshEnabled = v
	}

	// Parse int fields
	if v, ok := rawConfig["min_length"].(int); ok {
		config.MinLength = v
	}
	if v, ok := rawConfig["max_length"].(int); ok {
		config.MaxLength = v
	}

	// Parse string slice fields
	if v, ok := rawConfig["required_claims"].([]interface{}); ok {
		for _, claim := range v {
			if s, ok := claim.(string); ok {
				config.RequiredClaims = append(config.RequiredClaims, s)
			}
		}
	}

	// Parse map fields
	if v, ok := rawConfig["custom_headers"].(map[string]interface{}); ok {
		for key, value := range v {
			if s, ok := value.(string); ok {
				config.CustomHeaders[key] = s
			}
		}
	}
	if v, ok := rawConfig["refresh_headers"].(map[string]interface{}); ok {
		for key, value := range v {
			if s, ok := value.(string); ok {
				config.RefreshHeaders[key] = s
			}
		}
	}

	// Parse JWT validation configuration
	if v, ok := rawConfig["jwt_validation"].(map[string]interface{}); ok {
		jwtConfig := &JWTValidationConfig{}

		if verify, ok := v["verify_signature"].(bool); ok {
			jwtConfig.VerifySignature = verify
		}
		if verify, ok := v["verify_expiry"].(bool); ok {
			jwtConfig.VerifyExpiry = verify
		}
		if verify, ok := v["verify_issuer"].(bool); ok {
			jwtConfig.VerifyIssuer = verify
		}
		if verify, ok := v["verify_audience"].(bool); ok {
			jwtConfig.VerifyAudience = verify
		}
		if issuer, ok := v["expected_issuer"].(string); ok {
			jwtConfig.ExpectedIssuer = issuer
		}
		if key, ok := v["signing_key"].(string); ok {
			jwtConfig.SigningKey = key
		}
		if keyFile, ok := v["signing_key_file"].(string); ok {
			jwtConfig.SigningKeyFile = keyFile
		}

		if audience, ok := v["expected_audience"].([]interface{}); ok {
			for _, aud := range audience {
				if s, ok := aud.(string); ok {
					jwtConfig.ExpectedAudience = append(jwtConfig.ExpectedAudience, s)
				}
			}
		}

		config.JWTValidation = jwtConfig
	}

	return config, nil
}

// loadToken loads the token from the configured source
func (p *EnhancedBearerTokenProvider) loadToken(ctx context.Context) error {
	switch p.config.TokenSource {
	case "config":
		return p.loadTokenFromConfig()
	case "environment":
		return p.loadTokenFromEnvironment()
	case "file":
		return p.loadTokenFromFile()
	case "url":
		return p.loadTokenFromURL(ctx)
	default:
		return fmt.Errorf("unsupported token source: %s", p.config.TokenSource)
	}
}

// loadTokenFromConfig loads token from provider configuration
func (p *EnhancedBearerTokenProvider) loadTokenFromConfig() error {
	token, exists := p.providerData.GetString(p.config.TokenFieldName)
	if !exists || token == "" {
		return fmt.Errorf("token field '%s' not found in provider configuration", p.config.TokenFieldName)
	}

	return p.setToken(token)
}

// loadTokenFromEnvironment loads token from environment variable
func (p *EnhancedBearerTokenProvider) loadTokenFromEnvironment() error {
	// This would require access to environment variables
	// For now, we'll return an error indicating this needs implementation
	return fmt.Errorf("environment token source not yet implemented")
}

// loadTokenFromFile loads token from a file
func (p *EnhancedBearerTokenProvider) loadTokenFromFile() error {
	// This would require file system access
	// For now, we'll return an error indicating this needs implementation
	return fmt.Errorf("file token source not yet implemented")
}

// loadTokenFromURL loads token from a URL
func (p *EnhancedBearerTokenProvider) loadTokenFromURL(ctx context.Context) error {
	if p.config.TokenURL == "" {
		return fmt.Errorf("token_url is required for URL token source")
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, p.config.TokenURL, nil)
	if err != nil {
		return fmt.Errorf("failed to create token request: %w", err)
	}

	// Add custom headers
	for key, value := range p.config.CustomHeaders {
		req.Header.Set(key, value)
	}

	resp, err := p.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to fetch token: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("token request failed with status: %s", resp.Status)
	}

	var tokenResponse map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&tokenResponse); err != nil {
		return fmt.Errorf("failed to parse token response: %w", err)
	}

	token, ok := tokenResponse["access_token"].(string)
	if !ok {
		return fmt.Errorf("no access_token in response")
	}

	return p.setToken(token)
}

// setToken sets the token and performs validation
func (p *EnhancedBearerTokenProvider) setToken(token string) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	// Validate token format
	if p.config.ValidateToken {
		if err := p.validateToken(token); err != nil {
			return fmt.Errorf("token validation failed: %w", err)
		}
	}

	// Extract expiry from JWT if applicable
	if p.config.TokenFormat == "jwt" {
		if exp, err := p.extractJWTExpiry(token); err == nil && !exp.IsZero() {
			p.expires = exp
			p.refreshAfter = exp.Add(-p.config.RefreshBuffer)
		}
	}

	p.token = token
	p.tokenType = p.config.TokenPrefix

	return nil
}

// validateToken validates the token format
func (p *EnhancedBearerTokenProvider) validateToken(token string) error {
	// Length validation
	if p.config.MinLength > 0 && len(token) < p.config.MinLength {
		return fmt.Errorf("token is too short (minimum length: %d)", p.config.MinLength)
	}
	if p.config.MaxLength > 0 && len(token) > p.config.MaxLength {
		return fmt.Errorf("token is too long (maximum length: %d)", p.config.MaxLength)
	}

	// JWT-specific validation
	if p.config.TokenFormat == "jwt" {
		return p.validateJWT(token)
	}

	return nil
}

// validateJWT validates JWT token format and claims
func (p *EnhancedBearerTokenProvider) validateJWT(token string) error {
	// Basic JWT format check (three parts separated by dots)
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return fmt.Errorf("invalid JWT format: expected 3 parts, got %d", len(parts))
	}

	// Decode and validate payload if JWT validation is configured
	if p.config.JWTValidation != nil {
		return p.validateJWTClaims(token)
	}

	return nil
}

// validateJWTClaims validates JWT claims
func (p *EnhancedBearerTokenProvider) validateJWTClaims(token string) error {
	// Parse JWT payload
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return fmt.Errorf("invalid JWT format")
	}

	// Decode payload (base64url)
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return fmt.Errorf("failed to decode JWT payload: %w", err)
	}

	var claims map[string]interface{}
	if err := json.Unmarshal(payload, &claims); err != nil {
		return fmt.Errorf("failed to parse JWT claims: %w", err)
	}

	// Validate expiry
	if p.config.JWTValidation.VerifyExpiry {
		if exp, ok := claims["exp"].(float64); ok {
			expTime := time.Unix(int64(exp), 0)
			if time.Now().After(expTime) {
				return fmt.Errorf("JWT token is expired")
			}
		}
	}

	// Validate issuer
	if p.config.JWTValidation.VerifyIssuer && p.config.JWTValidation.ExpectedIssuer != "" {
		if iss, ok := claims["iss"].(string); !ok || iss != p.config.JWTValidation.ExpectedIssuer {
			return fmt.Errorf("JWT issuer validation failed")
		}
	}

	// Validate required claims
	for _, requiredClaim := range p.config.RequiredClaims {
		if _, exists := claims[requiredClaim]; !exists {
			return fmt.Errorf("required claim '%s' missing from JWT", requiredClaim)
		}
	}

	return nil
}

// extractJWTExpiry extracts expiry time from JWT token
func (p *EnhancedBearerTokenProvider) extractJWTExpiry(token string) (time.Time, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return time.Time{}, fmt.Errorf("invalid JWT format")
	}

	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return time.Time{}, fmt.Errorf("failed to decode JWT payload: %w", err)
	}

	var claims map[string]interface{}
	if err := json.Unmarshal(payload, &claims); err != nil {
		return time.Time{}, fmt.Errorf("failed to parse JWT claims: %w", err)
	}

	if exp, ok := claims["exp"].(float64); ok {
		return time.Unix(int64(exp), 0), nil
	}

	return time.Time{}, fmt.Errorf("no exp claim in JWT")
}

// Validate validates the Bearer Token provider configuration
func (p *EnhancedBearerTokenProvider) Validate(config *AuthenticationConfig, providerData ProviderData) error {
	// Validate token source
	switch p.config.TokenSource {
	case "config", "environment", "file", "url":
		// Valid sources
	default:
		return fmt.Errorf("invalid token source: %s", p.config.TokenSource)
	}

	// Validate config-specific requirements
	if p.config.TokenSource == "config" {
		token, exists := providerData.GetString(p.config.TokenFieldName)
		if !exists || token == "" {
			return fmt.Errorf("token field '%s' is required but not provided", p.config.TokenFieldName)
		}
	}

	if p.config.TokenSource == "url" && p.config.TokenURL == "" {
		return fmt.Errorf("token_url is required for URL token source")
	}

	if p.config.TokenSource == "file" && p.config.TokenFilePath == "" {
		return fmt.Errorf("token_file_path is required for file token source")
	}

	if p.config.TokenSource == "environment" && p.config.EnvVarName == "" {
		return fmt.Errorf("env_var_name is required for environment token source")
	}

	return nil
}

// GetRequiredProviderFields returns the required provider schema fields
func (p *EnhancedBearerTokenProvider) GetRequiredProviderFields() []ProviderField {
	if p.config.TokenSource != "config" {
		return nil // No provider fields required for other token sources
	}

	tokenFieldName := "api_key"
	if p.config != nil && p.config.TokenFieldName != "" {
		tokenFieldName = p.config.TokenFieldName
	}

	return []ProviderField{
		{
			Name:        tokenFieldName,
			Type:        "string",
			Required:    true,
			Sensitive:   true,
			Description: "Bearer Token for authentication",
			EnvVar:      strings.ToUpper(tokenFieldName),
		},
	}
}

// Authenticate applies Bearer Token authentication to an HTTP request
func (p *EnhancedBearerTokenProvider) Authenticate(ctx context.Context, req *http.Request) error {
	p.mu.RLock()
	defer p.mu.RUnlock()

	if p.token == "" {
		p.updateHealthStatus(false, "No token available", "Token is empty")
		return fmt.Errorf("no bearer token available")
	}

	// Check if token needs refreshing
	if p.needsRefresh() && p.config.RefreshEnabled {
		p.mu.RUnlock()
		err := p.RefreshToken(ctx)
		p.mu.RLock()
		if err != nil {
			p.updateHealthStatus(false, "Token refresh failed", err.Error())
			return fmt.Errorf("failed to refresh bearer token: %w", err)
		}
	}

	// Apply authentication header
	authHeader := p.tokenType + " " + p.token
	req.Header.Set("Authorization", authHeader)

	// Add custom headers
	for key, value := range p.config.CustomHeaders {
		req.Header.Set(key, value)
	}

	p.updateHealthStatus(true, "Authentication applied successfully", "")
	return nil
}

// RefreshToken refreshes the bearer token if refresh is enabled
func (p *EnhancedBearerTokenProvider) RefreshToken(ctx context.Context) error {
	if !p.config.RefreshEnabled {
		// For static tokens, just reload from source
		return p.loadToken(ctx)
	}

	if p.config.RefreshURL == "" {
		return fmt.Errorf("refresh_url is required for token refresh")
	}

	// Implement token refresh logic
	return p.performTokenRefresh(ctx)
}

// performTokenRefresh performs the actual token refresh
func (p *EnhancedBearerTokenProvider) performTokenRefresh(ctx context.Context) error {
	var req *http.Request
	var err error

	if p.config.RefreshBody != "" {
		req, err = http.NewRequestWithContext(ctx, p.config.RefreshMethod, p.config.RefreshURL, strings.NewReader(p.config.RefreshBody))
	} else {
		req, err = http.NewRequestWithContext(ctx, p.config.RefreshMethod, p.config.RefreshURL, nil)
	}

	if err != nil {
		return fmt.Errorf("failed to create refresh request: %w", err)
	}

	// Add refresh headers
	for key, value := range p.config.RefreshHeaders {
		req.Header.Set(key, value)
	}

	// Add current token for refresh
	if p.token != "" {
		req.Header.Set("Authorization", p.tokenType+" "+p.token)
	}

	resp, err := p.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("refresh request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("refresh request failed with status: %s", resp.Status)
	}

	var tokenResponse map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&tokenResponse); err != nil {
		return fmt.Errorf("failed to parse refresh response: %w", err)
	}

	token, ok := tokenResponse["access_token"].(string)
	if !ok {
		return fmt.Errorf("no access_token in refresh response")
	}

	return p.setToken(token)
}

// IsExpired checks if the current token is expired
func (p *EnhancedBearerTokenProvider) IsExpired() bool {
	p.mu.RLock()
	defer p.mu.RUnlock()

	return p.needsRefresh()
}

// needsRefresh checks if token needs refreshing (assumes lock is held)
func (p *EnhancedBearerTokenProvider) needsRefresh() bool {
	if p.token == "" {
		return true
	}

	if p.expires.IsZero() {
		return false // No expiry information, assume token is valid
	}

	return time.Now().After(p.refreshAfter)
}

// Close cleans up the Bearer Token provider
func (p *EnhancedBearerTokenProvider) Close() error {
	p.mu.Lock()
	defer p.mu.Unlock()

	// Clear sensitive data
	p.token = ""
	p.expires = time.Time{}
	p.refreshAfter = time.Time{}

	p.updateHealthStatus(false, "Closed", "")
	return nil
}

// GetHealthStatus returns the current health status
func (p *EnhancedBearerTokenProvider) GetHealthStatus() HealthStatus {
	p.healthMu.RLock()
	defer p.healthMu.RUnlock()

	// Update last checked time
	status := p.healthStatus
	status.LastChecked = time.Now()

	// Check token availability and expiry
	if p.token == "" {
		status.Healthy = false
		status.Message = "No token available"
	} else if p.needsRefresh() && !p.config.RefreshEnabled {
		status.Healthy = false
		status.Message = "Token expired and refresh not enabled"
	} else if p.needsRefresh() && p.config.RefreshEnabled {
		status.Healthy = true
		status.Message = "Token needs refresh but refresh is enabled"
	} else {
		status.Healthy = true
		status.Message = "Token is valid"
		status.Error = ""
	}

	return status
}

// updateHealthStatus updates the health status
func (p *EnhancedBearerTokenProvider) updateHealthStatus(healthy bool, message, error string) {
	p.healthMu.Lock()
	defer p.healthMu.Unlock()

	p.healthStatus = HealthStatus{
		Healthy:     healthy,
		LastChecked: time.Now(),
		Message:     message,
		Error:       error,
	}
}
