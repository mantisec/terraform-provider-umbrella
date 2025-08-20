package provider

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// -----------------------------------------------------------------------------
// Legacy Authentication Implementations (for backward compatibility)
// -----------------------------------------------------------------------------

// OAuth2ClientCredentials - Legacy implementation maintained for compatibility
type OAuth2ClientCredentials struct {
	clientID     string
	clientSecret string
	tokenURL     string
	client       *http.Client
	token        string
	expires      time.Time
	extraParams  map[string]string
}

func NewOAuth2ClientCredentials(clientID, clientSecret, tokenURL string, client *http.Client, extraParams map[string]string) *OAuth2ClientCredentials {
	if client == nil {
		client = &http.Client{Timeout: 15 * time.Second}
	}
	if extraParams == nil {
		extraParams = make(map[string]string)
	}
	return &OAuth2ClientCredentials{
		clientID:     clientID,
		clientSecret: clientSecret,
		tokenURL:     tokenURL,
		client:       client,
		extraParams:  extraParams,
	}
}

func (o *OAuth2ClientCredentials) Authenticate(ctx context.Context, req *http.Request) error {
	if o.IsExpired() {
		if err := o.RefreshToken(ctx); err != nil {
			return err
		}
	}
	req.Header.Set("Authorization", "Bearer "+o.token)
	return nil
}

func (o *OAuth2ClientCredentials) RefreshToken(ctx context.Context) error {
	data := url.Values{}
	data.Set("grant_type", "client_credentials")

	// Add any extra parameters
	for k, v := range o.extraParams {
		data.Set(k, v)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, o.tokenURL, strings.NewReader(data.Encode()))
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	basic := base64.StdEncoding.EncodeToString([]byte(o.clientID + ":" + o.clientSecret))
	req.Header.Set("Authorization", "Basic "+basic)

	resp, err := o.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("token request failed: %s", resp.Status)
	}

	var tokenResponse struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&tokenResponse); err != nil {
		return err
	}

	if tokenResponse.AccessToken == "" {
		return fmt.Errorf("no access_token returned")
	}

	o.token = tokenResponse.AccessToken
	// Refresh 1 minute early to avoid expiration during requests
	o.expires = time.Now().Add(time.Duration(tokenResponse.ExpiresIn-60) * time.Second)

	return nil
}

func (o *OAuth2ClientCredentials) IsExpired() bool {
	return o.token == "" || time.Now().After(o.expires)
}

// GetType returns the authentication provider type (for compatibility)
func (o *OAuth2ClientCredentials) GetType() string {
	return "oauth2_client_credentials"
}

// Validate validates the OAuth2 provider configuration (for compatibility)
func (o *OAuth2ClientCredentials) Validate(config *AuthenticationConfig, providerData ProviderData) error {
	if o.clientID == "" || o.clientSecret == "" || o.tokenURL == "" {
		return fmt.Errorf("client ID, client secret, and token URL are required")
	}
	return nil
}

// GetRequiredProviderFields returns required provider fields (for compatibility)
func (o *OAuth2ClientCredentials) GetRequiredProviderFields() []ProviderField {
	return []ProviderField{
		{Name: "api_key", Type: "string", Required: true, Sensitive: true, Description: "OAuth2 Client ID"},
		{Name: "api_secret", Type: "string", Required: true, Sensitive: true, Description: "OAuth2 Client Secret"},
	}
}

// Initialize initializes the provider (for compatibility)
func (o *OAuth2ClientCredentials) Initialize(ctx context.Context, config *AuthenticationConfig, providerData ProviderData) error {
	return nil // Already initialized through constructor
}

// Close cleans up the provider (for compatibility)
func (o *OAuth2ClientCredentials) Close() error {
	o.token = ""
	return nil
}

// GetHealthStatus returns health status (for compatibility)
func (o *OAuth2ClientCredentials) GetHealthStatus() HealthStatus {
	healthy := !o.IsExpired()
	message := "Token is valid"
	if !healthy {
		message = "Token is expired"
	}
	return HealthStatus{
		Healthy:     healthy,
		LastChecked: time.Now(),
		Message:     message,
	}
}

// APIKeyAuth - Legacy implementation maintained for compatibility
type APIKeyAuth struct {
	key        string
	headerName string
	prefix     string
}

func NewAPIKeyAuth(key, headerName, prefix string) *APIKeyAuth {
	if headerName == "" {
		headerName = "X-API-Key"
	}
	return &APIKeyAuth{
		key:        key,
		headerName: headerName,
		prefix:     prefix,
	}
}

func (a *APIKeyAuth) Authenticate(ctx context.Context, req *http.Request) error {
	value := a.key
	if a.prefix != "" {
		value = a.prefix + " " + a.key
	}
	req.Header.Set(a.headerName, value)
	return nil
}

func (a *APIKeyAuth) RefreshToken(ctx context.Context) error {
	return nil // API keys don't need refreshing
}

func (a *APIKeyAuth) IsExpired() bool {
	return false
}

// Compatibility methods for APIKeyAuth
func (a *APIKeyAuth) GetType() string { return "api_key" }
func (a *APIKeyAuth) Validate(config *AuthenticationConfig, providerData ProviderData) error { return nil }
func (a *APIKeyAuth) GetRequiredProviderFields() []ProviderField {
	return []ProviderField{{Name: "api_key", Type: "string", Required: true, Sensitive: true, Description: "API Key"}}
}
func (a *APIKeyAuth) Initialize(ctx context.Context, config *AuthenticationConfig, providerData ProviderData) error { return nil }
func (a *APIKeyAuth) Close() error { return nil }
func (a *APIKeyAuth) GetHealthStatus() HealthStatus {
	return HealthStatus{Healthy: true, LastChecked: time.Now(), Message: "API Key available"}
}

// BearerTokenAuth - Legacy implementation maintained for compatibility
type BearerTokenAuth struct {
	token string
}

func NewBearerTokenAuth(token string) *BearerTokenAuth {
	return &BearerTokenAuth{token: token}
}

func (b *BearerTokenAuth) Authenticate(ctx context.Context, req *http.Request) error {
	req.Header.Set("Authorization", "Bearer "+b.token)
	return nil
}

func (b *BearerTokenAuth) RefreshToken(ctx context.Context) error {
	return nil // Static bearer tokens don't need refreshing
}

func (b *BearerTokenAuth) IsExpired() bool {
	return false
}

// Compatibility methods for BearerTokenAuth
func (b *BearerTokenAuth) GetType() string { return "bearer_token" }
func (b *BearerTokenAuth) Validate(config *AuthenticationConfig, providerData ProviderData) error { return nil }
func (b *BearerTokenAuth) GetRequiredProviderFields() []ProviderField {
	return []ProviderField{{Name: "api_key", Type: "string", Required: true, Sensitive: true, Description: "Bearer Token"}}
}
func (b *BearerTokenAuth) Initialize(ctx context.Context, config *AuthenticationConfig, providerData ProviderData) error { return nil }
func (b *BearerTokenAuth) Close() error { return nil }
func (b *BearerTokenAuth) GetHealthStatus() HealthStatus {
	return HealthStatus{Healthy: true, LastChecked: time.Now(), Message: "Bearer token available"}
}

// -----------------------------------------------------------------------------
// Enhanced Generic REST API Client
// -----------------------------------------------------------------------------

// EnhancedClientConfig holds configuration for the enhanced REST API client
type EnhancedClientConfig struct {
	BaseURL        string
	Timeout        time.Duration
	DefaultHeaders map[string]string
	UserAgent      string
	RetryPolicy    *RetryPolicyConfig
	TLS            *TLSConfig
	APIRef         string // Reference name for this API
}

// MultiAPIClient provides a client that can work with multiple APIs
type MultiAPIClient struct {
	clients         map[string]*EnhancedAPIClient
	authManager     *AuthenticationManager
	primaryAPIRef   string
	orgMappings     map[string]string // API ref -> org ID mapping
}

// EnhancedAPIClient provides an enhanced API client with authentication framework integration
type EnhancedAPIClient struct {
	config      *EnhancedClientConfig
	authManager *AuthenticationManager
	authMiddleware *AuthMiddleware
	client      *http.Client
	apiRef      string
}

// ClientConfig holds configuration for the REST API client (legacy compatibility)
type ClientConfig struct {
	BaseURL        string
	Timeout        time.Duration
	DefaultHeaders map[string]string
	UserAgent      string
}

// APIClient provides a generic REST API client with pluggable authentication (legacy)
type APIClient struct {
	config *ClientConfig
	auth   AuthProvider
	client *http.Client
	orgID  string
}

// NewEnhancedMultiAPIClient creates a new multi-API client with authentication framework
func NewEnhancedMultiAPIClient(
	providerConfig *ProviderConfig,
	providerData ProviderData,
) (*MultiAPIClient, error) {
	// Initialize authentication manager
	authManager := NewAuthenticationManager(&providerConfig.Authentication, providerData)
	if err := authManager.Initialize(context.Background()); err != nil {
		return nil, fmt.Errorf("failed to initialize authentication manager: %w", err)
	}

	clients := make(map[string]*EnhancedAPIClient)
	orgMappings := make(map[string]string)

	// Create clients for each API configuration
	for apiRef, apiConfig := range providerConfig.APIs {
		clientConfig := &EnhancedClientConfig{
			BaseURL:        apiConfig.BaseURL,
			Timeout:        apiConfig.Timeout,
			DefaultHeaders: apiConfig.DefaultHeaders,
			UserAgent:      "terraform-provider-enhanced/2.0.0",
			RetryPolicy:    apiConfig.RetryPolicy,
			TLS:            apiConfig.TLS,
			APIRef:         apiRef,
		}

		client, err := NewEnhancedAPIClient(clientConfig, authManager, apiRef)
		if err != nil {
			authManager.Close()
			return nil, fmt.Errorf("failed to create client for API %s: %w", apiRef, err)
		}

		clients[apiRef] = client

		// Set up org mapping - try to get org ID from provider data
		if orgID, exists := providerData.GetString("primary_org_id"); exists && apiRef == "primary" {
			orgMappings[apiRef] = orgID
		} else if orgID, exists := providerData.GetString("secondary_org_id"); exists && apiRef == "secondary" {
			orgMappings[apiRef] = orgID
		} else if orgID, exists := providerData.GetString("org_id"); exists {
			orgMappings[apiRef] = orgID
		}
	}

	// Determine primary API
	primaryAPIRef := "primary"
	if _, exists := clients["primary"]; !exists {
		// Use first available API as primary
		for apiRef := range clients {
			primaryAPIRef = apiRef
			break
		}
	}

	return &MultiAPIClient{
		clients:       clients,
		authManager:   authManager,
		primaryAPIRef: primaryAPIRef,
		orgMappings:   orgMappings,
	}, nil
}

// NewEnhancedAPIClient creates a new enhanced API client
func NewEnhancedAPIClient(
	config *EnhancedClientConfig,
	authManager *AuthenticationManager,
	apiRef string,
) (*EnhancedAPIClient, error) {
	if config.Timeout == 0 {
		config.Timeout = 30 * time.Second
	}

	if config.DefaultHeaders == nil {
		config.DefaultHeaders = make(map[string]string)
	}

	if config.UserAgent == "" {
		config.UserAgent = "terraform-provider-enhanced/2.0.0"
	}

	// Ensure Accept header is set if not provided
	if _, exists := config.DefaultHeaders["Accept"]; !exists {
		config.DefaultHeaders["Accept"] = "application/json"
	}

	// Create HTTP client with appropriate configuration
	httpClient := &http.Client{
		Timeout: config.Timeout,
	}

	// Configure TLS if specified
	if config.TLS != nil {
		// TLS configuration would be applied here
		// For now, we'll use the default client
	}

	// Create authentication middleware
	authMiddleware := NewAuthMiddleware(authManager)

	return &EnhancedAPIClient{
		config:         config,
		authManager:    authManager,
		authMiddleware: authMiddleware,
		client:         httpClient,
		apiRef:         apiRef,
	}, nil
}

// NewAPIClientWithConfig creates a new generic API client with explicit config and auth (legacy)
func NewAPIClientWithConfig(config *ClientConfig, auth AuthProvider) *APIClient {
	if config.Timeout == 0 {
		config.Timeout = 30 * time.Second
	}

	if config.DefaultHeaders == nil {
		config.DefaultHeaders = make(map[string]string)
	}

	if config.UserAgent == "" {
		config.UserAgent = "terraform-provider-restapi/1.0.0"
	}

	// Ensure Accept header is set if not provided
	if _, exists := config.DefaultHeaders["Accept"]; !exists {
		config.DefaultHeaders["Accept"] = "application/json"
	}

	return &APIClient{
		config: config,
		auth:   auth,
		client: &http.Client{Timeout: config.Timeout},
	}
}

// NewAPIClient creates a new API client with OAuth2 authentication (provider.go compatibility)
func NewAPIClient(ctx context.Context, apiKey, apiSecret, orgID, baseURL string) (*APIClient, error) {
	// Create OAuth2 authentication - assuming token URL follows standard REST API pattern
	tokenURL := strings.TrimRight(baseURL, "/") + "/auth/v2/token"

	auth := NewOAuth2ClientCredentials(apiKey, apiSecret, tokenURL, nil, nil)

	// Create client config
	config := &ClientConfig{
		BaseURL: baseURL,
		Timeout: 30 * time.Second,
		DefaultHeaders: map[string]string{
			"Accept": "application/json",
		},
		UserAgent: "terraform-provider-restapi/1.0.0",
	}

	client := &APIClient{
		config: config,
		auth:   auth,
		client: &http.Client{Timeout: config.Timeout},
		orgID:  orgID,
	}

	// Test authentication by attempting to refresh token
	if err := auth.RefreshToken(ctx); err != nil {
		return nil, fmt.Errorf("failed to authenticate: %w", err)
	}

	return client, nil
}

// GetOrgID returns the organization ID for the client
func (c *APIClient) GetOrgID() string {
	return c.orgID
}

// Do performs an HTTP request with authentication and default headers
func (c *APIClient) Do(ctx context.Context, method, path string, body []byte) (*http.Response, error) {
	// Ensure authentication is valid
	if c.auth.IsExpired() {
		if err := c.auth.RefreshToken(ctx); err != nil {
			return nil, fmt.Errorf("failed to refresh authentication: %w", err)
		}
	}

	// Build full URL
	fullURL := strings.TrimRight(c.config.BaseURL, "/") + "/" + strings.TrimLeft(path, "/")

	// Create request
	var reqBody io.Reader
	if body != nil {
		reqBody = bytes.NewReader(body)
	}

	req, err := http.NewRequestWithContext(ctx, method, fullURL, reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Set default headers
	for key, value := range c.config.DefaultHeaders {
		req.Header.Set(key, value)
	}

	// Set User-Agent
	req.Header.Set("User-Agent", c.config.UserAgent)

	// Set content type for non-GET requests with body
	if body != nil && method != http.MethodGet {
		if req.Header.Get("Content-Type") == "" {
			req.Header.Set("Content-Type", "application/json")
		}
	}

	// Apply authentication
	if err := c.auth.Authenticate(ctx, req); err != nil {
		return nil, fmt.Errorf("authentication failed: %w", err)
	}

	// Perform request
	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}

	return resp, nil
}

// Get performs a GET request
func (c *APIClient) Get(ctx context.Context, path string) (*http.Response, error) {
	return c.Do(ctx, http.MethodGet, path, nil)
}

// Post performs a POST request
func (c *APIClient) Post(ctx context.Context, path string, body []byte) (*http.Response, error) {
	return c.Do(ctx, http.MethodPost, path, body)
}

// Put performs a PUT request
func (c *APIClient) Put(ctx context.Context, path string, body []byte) (*http.Response, error) {
	return c.Do(ctx, http.MethodPut, path, body)
}

// Patch performs a PATCH request
func (c *APIClient) Patch(ctx context.Context, path string, body []byte) (*http.Response, error) {
	return c.Do(ctx, http.MethodPatch, path, body)
}

// Delete performs a DELETE request
func (c *APIClient) Delete(ctx context.Context, path string) (*http.Response, error) {
	return c.Do(ctx, http.MethodDelete, path, nil)
}

// -----------------------------------------------------------------------------
// Multi-API Client Methods
// -----------------------------------------------------------------------------

// GetAPIClient returns the API client for a specific API reference
func (m *MultiAPIClient) GetAPIClient(apiRef string) (*EnhancedAPIClient, error) {
	client, exists := m.clients[apiRef]
	if !exists {
		return nil, fmt.Errorf("API client %s not found", apiRef)
	}
	return client, nil
}

// GetPrimaryClient returns the primary API client
func (m *MultiAPIClient) GetPrimaryClient() *EnhancedAPIClient {
	if client, exists := m.clients[m.primaryAPIRef]; exists {
		return client
	}
	// Fallback to first available client
	for _, client := range m.clients {
		return client
	}
	return nil
}

// GetOrgID returns the organization ID for a specific API
func (m *MultiAPIClient) GetOrgID(apiRef string) string {
	if orgID, exists := m.orgMappings[apiRef]; exists {
		return orgID
	}
	// Fallback to primary org ID
	if orgID, exists := m.orgMappings[m.primaryAPIRef]; exists {
		return orgID
	}
	return ""
}

// Close closes all API clients and cleans up resources
func (m *MultiAPIClient) Close() error {
	var errors []error

	// Close all clients
	for name, client := range m.clients {
		if err := client.Close(); err != nil {
			errors = append(errors, fmt.Errorf("failed to close client %s: %w", name, err))
		}
	}

	// Close authentication manager
	if err := m.authManager.Close(); err != nil {
		errors = append(errors, fmt.Errorf("failed to close auth manager: %w", err))
	}

	if len(errors) > 0 {
		return fmt.Errorf("errors closing multi-API client: %v", errors)
	}

	return nil
}

// -----------------------------------------------------------------------------
// Enhanced API Client Methods
// -----------------------------------------------------------------------------

// Do performs an HTTP request with enhanced authentication and features
func (c *EnhancedAPIClient) Do(ctx context.Context, method, path string, body []byte) (*http.Response, error) {
	// Build full URL
	fullURL := strings.TrimRight(c.config.BaseURL, "/") + "/" + strings.TrimLeft(path, "/")

	// Create request
	var reqBody io.Reader
	if body != nil {
		reqBody = bytes.NewReader(body)
	}

	req, err := http.NewRequestWithContext(ctx, method, fullURL, reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Set default headers
	for key, value := range c.config.DefaultHeaders {
		req.Header.Set(key, value)
	}

	// Set User-Agent
	req.Header.Set("User-Agent", c.config.UserAgent)

	// Set content type for non-GET requests with body
	if body != nil && method != http.MethodGet {
		if req.Header.Get("Content-Type") == "" {
			req.Header.Set("Content-Type", "application/json")
		}
	}

	// Apply authentication using middleware
	if err := c.authMiddleware.ApplyAuth(ctx, req, c.apiRef); err != nil {
		return nil, fmt.Errorf("authentication failed for API %s: %w", c.apiRef, err)
	}

	// Perform request with retry logic if configured
	if c.config.RetryPolicy != nil {
		return c.doWithRetry(ctx, req)
	}

	// Perform single request
	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}

	return resp, nil
}

// doWithRetry performs a request with retry logic
func (c *EnhancedAPIClient) doWithRetry(ctx context.Context, req *http.Request) (*http.Response, error) {
	var lastErr error
	backoffDelay := c.config.RetryPolicy.InitialDelay

	for attempt := 0; attempt < c.config.RetryPolicy.MaxAttempts; attempt++ {
		if attempt > 0 {
			// Apply backoff delay
			select {
			case <-time.After(backoffDelay):
			case <-ctx.Done():
				return nil, ctx.Err()
			}

			// Increase backoff delay
			backoffDelay = time.Duration(float64(backoffDelay) * c.config.RetryPolicy.BackoffMultiplier)
			if backoffDelay > c.config.RetryPolicy.MaxDelay {
				backoffDelay = c.config.RetryPolicy.MaxDelay
			}

			// Re-apply authentication for retry
			if err := c.authMiddleware.ApplyAuth(ctx, req, c.apiRef); err != nil {
				return nil, fmt.Errorf("authentication failed on retry: %w", err)
			}
		}

		resp, err := c.client.Do(req)
		if err == nil {
			// Check if we should retry based on status code
			if resp.StatusCode >= 500 || resp.StatusCode == 429 {
				resp.Body.Close()
				lastErr = fmt.Errorf("request failed with status %d", resp.StatusCode)
				continue
			}
			return resp, nil
		}

		lastErr = err
	}

	return nil, fmt.Errorf("request failed after %d attempts: %w", c.config.RetryPolicy.MaxAttempts, lastErr)
}

// Get performs a GET request
func (c *EnhancedAPIClient) Get(ctx context.Context, path string) (*http.Response, error) {
	return c.Do(ctx, http.MethodGet, path, nil)
}

// Post performs a POST request
func (c *EnhancedAPIClient) Post(ctx context.Context, path string, body []byte) (*http.Response, error) {
	return c.Do(ctx, http.MethodPost, path, body)
}

// Put performs a PUT request
func (c *EnhancedAPIClient) Put(ctx context.Context, path string, body []byte) (*http.Response, error) {
	return c.Do(ctx, http.MethodPut, path, body)
}

// Patch performs a PATCH request
func (c *EnhancedAPIClient) Patch(ctx context.Context, path string, body []byte) (*http.Response, error) {
	return c.Do(ctx, http.MethodPatch, path, body)
}

// Delete performs a DELETE request
func (c *EnhancedAPIClient) Delete(ctx context.Context, path string) (*http.Response, error) {
	return c.Do(ctx, http.MethodDelete, path, nil)
}

// GetConfig returns the client configuration
func (c *EnhancedAPIClient) GetConfig() *EnhancedClientConfig {
	return c.config
}

// GetAuthManager returns the authentication manager
func (c *EnhancedAPIClient) GetAuthManager() *AuthenticationManager {
	return c.authManager
}

// HealthCheck performs a health check on the API
func (c *EnhancedAPIClient) HealthCheck(ctx context.Context) error {
	// Simple health check - try to make a basic request
	resp, err := c.Get(ctx, "/")
	if err != nil {
		return fmt.Errorf("health check failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 500 {
		return fmt.Errorf("health check failed with status: %d", resp.StatusCode)
	}

	return nil
}

// Close closes the enhanced API client
func (c *EnhancedAPIClient) Close() error {
	// Nothing specific to clean up for individual clients
	// The authentication manager is closed by the multi-API client
	return nil
}
