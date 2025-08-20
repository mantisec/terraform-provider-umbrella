package provider

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// -----------------------------------------------------------------------------
// Enhanced OAuth2 Client Credentials Provider
// -----------------------------------------------------------------------------

// EnhancedOAuth2Provider implements OAuth2 Client Credentials authentication
// with enhanced configuration options and features
type EnhancedOAuth2Provider struct {
	config       *OAuth2Config
	httpClient   *http.Client
	token        string
	expires      time.Time
	tokenType    string
	refreshAfter time.Time
	mu           sync.RWMutex

	// Provider data access
	providerData ProviderData

	// Health status
	healthStatus HealthStatus
	healthMu     sync.RWMutex
}

// OAuth2Config holds the configuration for OAuth2 authentication
type OAuth2Config struct {
	TokenURL            string            `json:"token_url"`
	Scopes              []string          `json:"scopes"`
	Audience            string            `json:"audience"`
	GrantType           string            `json:"grant_type"`
	TokenRefreshBuffer  time.Duration     `json:"token_refresh_buffer"`
	MaxRetries          int               `json:"max_retries"`
	BackoffStrategy     string            `json:"backoff_strategy"`
	ExtraParams         map[string]string `json:"extra_params"`
	CustomHeaders       map[string]string `json:"custom_headers"`
	Timeout             time.Duration     `json:"timeout"`

	// Field mappings from provider schema
	ClientIDField     string `json:"client_id_field"`
	ClientSecretField string `json:"client_secret_field"`
}

// OAuth2TokenResponse represents the response from an OAuth2 token request
type OAuth2TokenResponse struct {
	AccessToken  string `json:"access_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"`
	RefreshToken string `json:"refresh_token,omitempty"`
	Scope        string `json:"scope,omitempty"`
}

// NewEnhancedOAuth2Provider creates a new enhanced OAuth2 provider
func NewEnhancedOAuth2Provider() *EnhancedOAuth2Provider {
	return &EnhancedOAuth2Provider{
		healthStatus: HealthStatus{
			Healthy:     false,
			LastChecked: time.Now(),
			Message:     "Not initialized",
		},
	}
}

// GetType returns the authentication provider type
func (p *EnhancedOAuth2Provider) GetType() string {
	return "oauth2_client_credentials"
}

// Initialize initializes the OAuth2 provider with configuration
func (p *EnhancedOAuth2Provider) Initialize(ctx context.Context, config *AuthenticationConfig, providerData ProviderData) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	// Parse OAuth2-specific configuration
	oauth2Config, err := p.parseConfig(config.Config)
	if err != nil {
		return fmt.Errorf("failed to parse OAuth2 configuration: %w", err)
	}

	p.config = oauth2Config
	p.providerData = providerData

	// Set defaults
	if p.config.GrantType == "" {
		p.config.GrantType = "client_credentials"
	}
	if p.config.TokenRefreshBuffer == 0 {
		p.config.TokenRefreshBuffer = 5 * time.Minute // Default 5 minutes
	}
	if p.config.MaxRetries == 0 {
		p.config.MaxRetries = 3
	}
	if p.config.BackoffStrategy == "" {
		p.config.BackoffStrategy = "exponential"
	}
	if p.config.Timeout == 0 {
		p.config.Timeout = 30 * time.Second
	}
	if p.config.ClientIDField == "" {
		p.config.ClientIDField = "api_key"
	}
	if p.config.ClientSecretField == "" {
		p.config.ClientSecretField = "api_secret"
	}

	// Create HTTP client
	p.httpClient = &http.Client{
		Timeout: p.config.Timeout,
	}

	// Update health status
	p.updateHealthStatus(true, "Initialized successfully", "")

	return nil
}

// parseConfig parses the raw configuration into OAuth2Config
func (p *EnhancedOAuth2Provider) parseConfig(rawConfig map[string]interface{}) (*OAuth2Config, error) {
	config := &OAuth2Config{
		ExtraParams:   make(map[string]string),
		CustomHeaders: make(map[string]string),
	}

	// Parse string fields
	if v, ok := rawConfig["token_url"].(string); ok {
		config.TokenURL = v
	}
	if v, ok := rawConfig["audience"].(string); ok {
		config.Audience = v
	}
	if v, ok := rawConfig["grant_type"].(string); ok {
		config.GrantType = v
	}
	if v, ok := rawConfig["backoff_strategy"].(string); ok {
		config.BackoffStrategy = v
	}
	if v, ok := rawConfig["client_id_field"].(string); ok {
		config.ClientIDField = v
	}
	if v, ok := rawConfig["client_secret_field"].(string); ok {
		config.ClientSecretField = v
	}

	// Parse duration fields
	if v, ok := rawConfig["token_refresh_buffer"].(string); ok {
		if duration, err := time.ParseDuration(v); err == nil {
			config.TokenRefreshBuffer = duration
		}
	}
	if v, ok := rawConfig["timeout"].(string); ok {
		if duration, err := time.ParseDuration(v); err == nil {
			config.Timeout = duration
		}
	}

	// Parse int fields
	if v, ok := rawConfig["max_retries"].(int); ok {
		config.MaxRetries = v
	}

	// Parse string slice fields
	if v, ok := rawConfig["scopes"].([]interface{}); ok {
		for _, scope := range v {
			if s, ok := scope.(string); ok {
				config.Scopes = append(config.Scopes, s)
			}
		}
	}

	// Parse map fields
	if v, ok := rawConfig["extra_params"].(map[string]interface{}); ok {
		for key, value := range v {
			if s, ok := value.(string); ok {
				config.ExtraParams[key] = s
			}
		}
	}
	if v, ok := rawConfig["custom_headers"].(map[string]interface{}); ok {
		for key, value := range v {
			if s, ok := value.(string); ok {
				config.CustomHeaders[key] = s
			}
		}
	}

	return config, nil
}

// Validate validates the OAuth2 provider configuration
func (p *EnhancedOAuth2Provider) Validate(config *AuthenticationConfig, providerData ProviderData) error {
	if p.config.TokenURL == "" {
		return fmt.Errorf("token_url is required for OAuth2 authentication")
	}

	// Validate that required provider fields are available
	clientID, exists := providerData.GetString(p.config.ClientIDField)
	if !exists || clientID == "" {
		return fmt.Errorf("OAuth2 client ID field '%s' is required but not provided", p.config.ClientIDField)
	}

	clientSecret, exists := providerData.GetString(p.config.ClientSecretField)
	if !exists || clientSecret == "" {
		return fmt.Errorf("OAuth2 client secret field '%s' is required but not provided", p.config.ClientSecretField)
	}

	return nil
}

// GetRequiredProviderFields returns the required provider schema fields
func (p *EnhancedOAuth2Provider) GetRequiredProviderFields() []ProviderField {
	clientIDField := "api_key"
	clientSecretField := "api_secret"

	if p.config != nil {
		if p.config.ClientIDField != "" {
			clientIDField = p.config.ClientIDField
		}
		if p.config.ClientSecretField != "" {
			clientSecretField = p.config.ClientSecretField
		}
	}

	return []ProviderField{
		{
			Name:        clientIDField,
			Type:        "string",
			Required:    true,
			Sensitive:   true,
			Description: "OAuth2 Client ID for authentication",
			EnvVar:      strings.ToUpper(clientIDField),
		},
		{
			Name:        clientSecretField,
			Type:        "string",
			Required:    true,
			Sensitive:   true,
			Description: "OAuth2 Client Secret for authentication",
			EnvVar:      strings.ToUpper(clientSecretField),
		},
	}
}

// Authenticate applies OAuth2 authentication to an HTTP request
func (p *EnhancedOAuth2Provider) Authenticate(ctx context.Context, req *http.Request) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	// Check if token needs refreshing
	if p.needsRefresh() {
		if err := p.refreshToken(ctx); err != nil {
			p.updateHealthStatus(false, "Token refresh failed", err.Error())
			return fmt.Errorf("failed to refresh OAuth2 token: %w", err)
		}
	}

	// Apply authentication header
	if p.token == "" {
		return fmt.Errorf("no OAuth2 token available")
	}

	authHeader := "Bearer " + p.token
	if p.tokenType != "" && p.tokenType != "Bearer" {
		authHeader = p.tokenType + " " + p.token
	}

	req.Header.Set("Authorization", authHeader)

	return nil
}

// RefreshToken refreshes the OAuth2 token
func (p *EnhancedOAuth2Provider) RefreshToken(ctx context.Context) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	return p.refreshToken(ctx)
}

// refreshToken performs the actual token refresh (assumes lock is held)
func (p *EnhancedOAuth2Provider) refreshToken(ctx context.Context) error {
	clientID, exists := p.providerData.GetString(p.config.ClientIDField)
	if !exists || clientID == "" {
		return fmt.Errorf("client ID not available")
	}

	clientSecret, exists := p.providerData.GetString(p.config.ClientSecretField)
	if !exists || clientSecret == "" {
		return fmt.Errorf("client secret not available")
	}

	// Prepare form data
	data := url.Values{}
	data.Set("grant_type", p.config.GrantType)

	// Add scopes if configured
	if len(p.config.Scopes) > 0 {
		data.Set("scope", strings.Join(p.config.Scopes, " "))
	}

	// Add audience if configured
	if p.config.Audience != "" {
		data.Set("audience", p.config.Audience)
	}

	// Add extra parameters
	for key, value := range p.config.ExtraParams {
		data.Set(key, value)
	}

	// Create request
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.config.TokenURL, strings.NewReader(data.Encode()))
	if err != nil {
		return fmt.Errorf("failed to create token request: %w", err)
	}

	// Set standard headers
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")

	// Set basic auth with client credentials
	basic := base64.StdEncoding.EncodeToString([]byte(clientID + ":" + clientSecret))
	req.Header.Set("Authorization", "Basic "+basic)

	// Add custom headers
	for key, value := range p.config.CustomHeaders {
		req.Header.Set(key, value)
	}

	// Perform request with retries
	var resp *http.Response
	var lastErr error

	for attempt := 0; attempt <= p.config.MaxRetries; attempt++ {
		if attempt > 0 {
			// Apply backoff strategy
			delay := p.calculateBackoff(attempt)
			select {
			case <-time.After(delay):
			case <-ctx.Done():
				return ctx.Err()
			}
		}

		resp, lastErr = p.httpClient.Do(req)
		if lastErr == nil && resp.StatusCode == http.StatusOK {
			break
		}

		if resp != nil {
			resp.Body.Close()
		}

		if lastErr == nil {
			lastErr = fmt.Errorf("token request failed with status %d", resp.StatusCode)
		}
	}

	if lastErr != nil {
		return fmt.Errorf("token request failed after %d attempts: %w", p.config.MaxRetries+1, lastErr)
	}

	defer resp.Body.Close()

	// Parse response
	var tokenResponse OAuth2TokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&tokenResponse); err != nil {
		return fmt.Errorf("failed to parse token response: %w", err)
	}

	if tokenResponse.AccessToken == "" {
		return fmt.Errorf("no access_token in response")
	}

	// Update token information
	p.token = tokenResponse.AccessToken
	p.tokenType = tokenResponse.TokenType
	if p.tokenType == "" {
		p.tokenType = "Bearer"
	}

	// Calculate expiration time
	expiresIn := time.Duration(tokenResponse.ExpiresIn) * time.Second
	if expiresIn == 0 {
		expiresIn = 1 * time.Hour // Default to 1 hour if not specified
	}

	p.expires = time.Now().Add(expiresIn)
	p.refreshAfter = p.expires.Add(-p.config.TokenRefreshBuffer)

	// Update health status
	p.updateHealthStatus(true, "Token refreshed successfully", "")

	return nil
}

// IsExpired checks if the current token is expired
func (p *EnhancedOAuth2Provider) IsExpired() bool {
	p.mu.RLock()
	defer p.mu.RUnlock()

	return p.needsRefresh()
}

// needsRefresh checks if token needs refreshing (assumes lock is held)
func (p *EnhancedOAuth2Provider) needsRefresh() bool {
	if p.token == "" {
		return true
	}
	return time.Now().After(p.refreshAfter)
}

// calculateBackoff calculates the backoff delay for retries
func (p *EnhancedOAuth2Provider) calculateBackoff(attempt int) time.Duration {
	switch p.config.BackoffStrategy {
	case "exponential":
		return time.Duration(1<<uint(attempt)) * time.Second
	case "linear":
		return time.Duration(attempt) * time.Second
	case "fixed":
		return 1 * time.Second
	default:
		return time.Duration(1<<uint(attempt)) * time.Second
	}
}

// Close cleans up the OAuth2 provider
func (p *EnhancedOAuth2Provider) Close() error {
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
func (p *EnhancedOAuth2Provider) GetHealthStatus() HealthStatus {
	p.healthMu.RLock()
	defer p.healthMu.RUnlock()

	// Update last checked time and health based on token status
	now := time.Now()
	status := p.healthStatus
	status.LastChecked = now

	if p.token != "" && !p.needsRefresh() {
		status.Healthy = true
		status.Message = "Token is valid"
		status.Error = ""
	} else if p.token != "" && p.needsRefresh() {
		status.Healthy = true
		status.Message = "Token needs refresh"
		status.Error = ""
	} else {
		status.Healthy = false
		status.Message = "No token available"
	}

	return status
}

// updateHealthStatus updates the health status (assumes appropriate lock is held)
func (p *EnhancedOAuth2Provider) updateHealthStatus(healthy bool, message, error string) {
	p.healthMu.Lock()
	defer p.healthMu.Unlock()

	p.healthStatus = HealthStatus{
		Healthy:     healthy,
		LastChecked: time.Now(),
		Message:     message,
		Error:       error,
	}
}
