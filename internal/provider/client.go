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
// Authentication Interface
// -----------------------------------------------------------------------------

// AuthProvider defines the interface for different authentication methods
type AuthProvider interface {
	// Authenticate applies authentication to the HTTP request
	Authenticate(ctx context.Context, req *http.Request) error
	// RefreshToken refreshes the authentication token if applicable
	RefreshToken(ctx context.Context) error
	// IsExpired checks if the current authentication is expired
	IsExpired() bool
}

// -----------------------------------------------------------------------------
// OAuth2 Client Credentials Authentication
// -----------------------------------------------------------------------------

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

// -----------------------------------------------------------------------------
// API Key Authentication
// -----------------------------------------------------------------------------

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
	// API keys don't need refreshing
	return nil
}

func (a *APIKeyAuth) IsExpired() bool {
	return false
}

// -----------------------------------------------------------------------------
// Bearer Token Authentication
// -----------------------------------------------------------------------------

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
	// Static bearer tokens don't need refreshing
	return nil
}

func (b *BearerTokenAuth) IsExpired() bool {
	return false
}

// -----------------------------------------------------------------------------
// Generic REST API Client
// -----------------------------------------------------------------------------

// ClientConfig holds configuration for the REST API client
type ClientConfig struct {
	BaseURL        string
	Timeout        time.Duration
	DefaultHeaders map[string]string
	UserAgent      string
}

// APIClient provides a generic REST API client with pluggable authentication
type APIClient struct {
	config *ClientConfig
	auth   AuthProvider
	client *http.Client
}

// NewAPIClient creates a new generic API client
func NewAPIClient(config *ClientConfig, auth AuthProvider) *APIClient {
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
// Backward Compatibility Helper
// -----------------------------------------------------------------------------

// newAPIClient creates a client using the old interface for backward compatibility
// This maintains compatibility with existing code while using the new generic system
func newAPIClient(ctx context.Context, key, secret, orgID, baseURL string) (*BackwardCompatClient, error) {
	if baseURL == "" {
		baseURL = "https://api.umbrella.com" // Default for backward compatibility
	}

	// Create OAuth2 auth provider with Umbrella-specific token URL
	tokenURL := baseURL + "/auth/v2/token"
	auth := NewOAuth2ClientCredentials(key, secret, tokenURL, nil, nil)

	// Create client config
	config := &ClientConfig{
		BaseURL: baseURL,
		Timeout: 15 * time.Second,
		DefaultHeaders: map[string]string{
			"Accept": "application/json",
		},
		UserAgent: "terraform-provider-umbrella/0.1.0", // Keep for backward compatibility
	}

	// Create the generic client
	apiClient := NewAPIClient(config, auth)

	// Wrap in backward compatibility client with orgID
	client := &BackwardCompatClient{
		APIClient: apiClient,
		orgID:     orgID,
	}

	// Perform initial token refresh
	if err := auth.RefreshToken(ctx); err != nil {
		return nil, fmt.Errorf("initial authentication failed: %w", err)
	}

	return client, nil
}

// Adapter method to maintain compatibility with existing code
func (c *APIClient) do(ctx context.Context, method, path string, body []byte) (*http.Response, error) {
	return c.Do(ctx, method, path, body)
}

// Temporary backward compatibility - store orgID in client
type BackwardCompatClient struct {
	*APIClient
	orgID string
}

func (b *BackwardCompatClient) GetOrgID() string {
	return b.orgID
}

// Helper function to extract orgID from client for backward compatibility
func getOrgID(client *APIClient) string {
	// This is a temporary workaround for backward compatibility
	// In a fully generic implementation, this would be configurable
	// For now, we'll return empty and expect the provider to handle this properly
	if bcc, ok := interface{}(client).(*BackwardCompatClient); ok {
		return bcc.GetOrgID()
	}
	return "" // This needs to be set properly in the provider configuration
}
