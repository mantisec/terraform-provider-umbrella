package provider

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// -----------------------------------------------------------------------------
// Mock Provider Data for Testing
// -----------------------------------------------------------------------------

type mockProviderData struct {
	data map[string]interface{}
}

func newMockProviderData(data map[string]interface{}) *mockProviderData {
	return &mockProviderData{data: data}
}

func (m *mockProviderData) GetString(key string) (string, bool) {
	if val, exists := m.data[key]; exists {
		if str, ok := val.(string); ok {
			return str, true
		}
	}
	return "", false
}

func (m *mockProviderData) GetInt(key string) (int64, bool) {
	if val, exists := m.data[key]; exists {
		if i, ok := val.(int64); ok {
			return i, true
		}
		if i, ok := val.(int); ok {
			return int64(i), true
		}
	}
	return 0, false
}

func (m *mockProviderData) GetBool(key string) (bool, bool) {
	if val, exists := m.data[key]; exists {
		if b, ok := val.(bool); ok {
			return b, true
		}
	}
	return false, false
}

func (m *mockProviderData) GetDuration(key string) (time.Duration, bool) {
	if val, exists := m.data[key]; exists {
		if d, ok := val.(time.Duration); ok {
			return d, true
		}
		if s, ok := val.(string); ok {
			if d, err := time.ParseDuration(s); err == nil {
				return d, true
			}
		}
	}
	return 0, false
}

func (m *mockProviderData) GetStringSlice(key string) ([]string, bool) {
	if val, exists := m.data[key]; exists {
		if slice, ok := val.([]string); ok {
			return slice, true
		}
	}
	return nil, false
}

// -----------------------------------------------------------------------------
// Authentication Manager Tests
// -----------------------------------------------------------------------------

func TestAuthenticationManager_Initialize(t *testing.T) {
	tests := []struct {
		name          string
		config        *AuthenticationFramework
		providerData  ProviderData
		expectError   bool
		expectedProviders int
	}{
		{
			name: "successful initialization with OAuth2",
			config: &AuthenticationFramework{
				Providers: map[string]*AuthenticationConfig{
					"oauth2_test": {
						Type: "oauth2_client_credentials",
						Config: map[string]interface{}{
							"token_url": "https://test.com/token",
							"scopes":    []interface{}{"read", "write"},
						},
					},
				},
				Defaults: map[string]string{
					"primary": "oauth2_test",
				},
			},
			providerData: newMockProviderData(map[string]interface{}{
				"api_key":    "test-client-id",
				"api_secret": "test-client-secret",
			}),
			expectError:       false,
			expectedProviders: 1,
		},
		{
			name: "successful initialization with API Key",
			config: &AuthenticationFramework{
				Providers: map[string]*AuthenticationConfig{
					"api_key_test": {
						Type: "api_key",
						Config: map[string]interface{}{
							"method":      "header",
							"header_name": "X-API-Key",
						},
					},
				},
				Defaults: map[string]string{
					"primary": "api_key_test",
				},
			},
			providerData: newMockProviderData(map[string]interface{}{
				"api_key": "test-api-key-123",
			}),
			expectError:       false,
			expectedProviders: 1,
		},
		{
			name: "multiple providers",
			config: &AuthenticationFramework{
				Providers: map[string]*AuthenticationConfig{
					"oauth2_primary": {
						Type: "oauth2_client_credentials",
						Config: map[string]interface{}{
							"token_url": "https://test.com/token",
						},
					},
					"api_key_secondary": {
						Type: "api_key",
						Config: map[string]interface{}{
							"method": "header",
						},
					},
				},
				Defaults: map[string]string{
					"primary":   "oauth2_primary",
					"secondary": "api_key_secondary",
				},
			},
			providerData: newMockProviderData(map[string]interface{}{
				"api_key":    "test-client-id",
				"api_secret": "test-client-secret",
			}),
			expectError:       false,
			expectedProviders: 2,
		},
		{
			name: "missing provider credentials",
			config: &AuthenticationFramework{
				Providers: map[string]*AuthenticationConfig{
					"oauth2_test": {
						Type: "oauth2_client_credentials",
						Config: map[string]interface{}{
							"token_url": "https://test.com/token",
						},
					},
				},
				Defaults: map[string]string{
					"primary": "oauth2_test",
				},
			},
			providerData: newMockProviderData(map[string]interface{}{}), // No credentials
			expectError:  true,
		},
		{
			name: "invalid default reference",
			config: &AuthenticationFramework{
				Providers: map[string]*AuthenticationConfig{
					"oauth2_test": {
						Type: "oauth2_client_credentials",
						Config: map[string]interface{}{
							"token_url": "https://test.com/token",
						},
					},
				},
				Defaults: map[string]string{
					"primary": "nonexistent_provider",
				},
			},
			providerData: newMockProviderData(map[string]interface{}{
				"api_key":    "test-client-id",
				"api_secret": "test-client-secret",
			}),
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			authMgr := NewAuthenticationManager(tt.config, tt.providerData)

			err := authMgr.Initialize(context.Background())

			if tt.expectError && err == nil {
				t.Errorf("expected error but got none")
			}
			if !tt.expectError && err != nil {
				t.Errorf("unexpected error: %v", err)
			}

			if !tt.expectError {
				providers := authMgr.ListProviders()
				if len(providers) != tt.expectedProviders {
					t.Errorf("expected %d providers, got %d", tt.expectedProviders, len(providers))
				}
			}

			// Cleanup
			authMgr.Close()
		})
	}
}

func TestAuthenticationManager_GetProviderForAPI(t *testing.T) {
	config := &AuthenticationFramework{
		Providers: map[string]*AuthenticationConfig{
			"oauth2_primary": {
				Type: "oauth2_client_credentials",
				Config: map[string]interface{}{
					"token_url": "https://test.com/token",
				},
			},
			"api_key_secondary": {
				Type: "api_key",
				Config: map[string]interface{}{
					"method": "header",
				},
			},
		},
		Defaults: map[string]string{
			"primary":   "oauth2_primary",
			"secondary": "api_key_secondary",
		},
	}

	providerData := newMockProviderData(map[string]interface{}{
		"api_key":    "test-client-id",
		"api_secret": "test-client-secret",
	})

	authMgr := NewAuthenticationManager(config, providerData)
	err := authMgr.Initialize(context.Background())
	if err != nil {
		t.Fatalf("failed to initialize auth manager: %v", err)
	}
	defer authMgr.Close()

	tests := []struct {
		name         string
		apiRef       string
		expectError  bool
		expectedType string
	}{
		{
			name:         "get primary API provider",
			apiRef:       "primary",
			expectError:  false,
			expectedType: "oauth2_client_credentials",
		},
		{
			name:         "get secondary API provider",
			apiRef:       "secondary",
			expectError:  false,
			expectedType: "api_key",
		},
		{
			name:         "get provider for unknown API with fallback",
			apiRef:       "unknown",
			expectError:  false,
			expectedType: "oauth2_client_credentials", // Should fallback to primary
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			provider, err := authMgr.GetProviderForAPI(tt.apiRef)

			if tt.expectError && err == nil {
				t.Errorf("expected error but got none")
			}
			if !tt.expectError && err != nil {
				t.Errorf("unexpected error: %v", err)
			}

			if !tt.expectError && provider != nil {
				if provider.GetType() != tt.expectedType {
					t.Errorf("expected provider type %s, got %s", tt.expectedType, provider.GetType())
				}
			}
		})
	}
}

// -----------------------------------------------------------------------------
// OAuth2 Provider Tests
// -----------------------------------------------------------------------------

func TestEnhancedOAuth2Provider(t *testing.T) {
	// Create a mock OAuth2 server
	tokenServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/token" {
			http.Error(w, "Not found", http.StatusNotFound)
			return
		}

		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		// Check authorization header
		authHeader := r.Header.Get("Authorization")
		if !strings.HasPrefix(authHeader, "Basic ") {
			http.Error(w, "Missing basic auth", http.StatusUnauthorized)
			return
		}

		// Return a token response
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{
			"access_token": "test-access-token-123",
			"token_type": "Bearer",
			"expires_in": 3600
		}`)
	}))
	defer tokenServer.Close()

	provider := NewEnhancedOAuth2Provider()

	config := &AuthenticationConfig{
		Type: "oauth2_client_credentials",
		Config: map[string]interface{}{
			"token_url": tokenServer.URL + "/token",
			"scopes":    []interface{}{"read", "write"},
		},
	}

	providerData := newMockProviderData(map[string]interface{}{
		"api_key":    "test-client-id",
		"api_secret": "test-client-secret",
	})

	// Test initialization
	err := provider.Initialize(context.Background(), config, providerData)
	if err != nil {
		t.Fatalf("failed to initialize OAuth2 provider: %v", err)
	}
	defer provider.Close()

	// Test validation
	err = provider.Validate(config, providerData)
	if err != nil {
		t.Errorf("OAuth2 provider validation failed: %v", err)
	}

	// Test authentication
	req, _ := http.NewRequest(http.MethodGet, "https://api.test.com/users", nil)
	err = provider.Authenticate(context.Background(), req)
	if err != nil {
		t.Errorf("OAuth2 authentication failed: %v", err)
	}

	// Check that Authorization header was set
	authHeader := req.Header.Get("Authorization")
	if !strings.HasPrefix(authHeader, "Bearer ") {
		t.Errorf("expected Bearer token, got: %s", authHeader)
	}

	// Test token refresh
	err = provider.RefreshToken(context.Background())
	if err != nil {
		t.Errorf("token refresh failed: %v", err)
	}

	// Test health status
	health := provider.GetHealthStatus()
	if !health.Healthy {
		t.Errorf("expected healthy provider, got: %v", health)
	}
}

// -----------------------------------------------------------------------------
// API Key Provider Tests
// -----------------------------------------------------------------------------

func TestEnhancedAPIKeyProvider(t *testing.T) {
	tests := []struct {
		name         string
		config       map[string]interface{}
		providerData map[string]interface{}
		expectError  bool
	}{
		{
			name: "header-based API key",
			config: map[string]interface{}{
				"method":      "header",
				"header_name": "X-API-Key",
				"prefix":      "Bearer",
			},
			providerData: map[string]interface{}{
				"api_key": "test-api-key-123",
			},
			expectError: false,
		},
		{
			name: "query parameter API key",
			config: map[string]interface{}{
				"method":           "query_param",
				"query_param_name": "api_key",
			},
			providerData: map[string]interface{}{
				"api_key": "test-api-key-456",
			},
			expectError: false,
		},
		{
			name: "missing API key",
			config: map[string]interface{}{
				"method": "header",
			},
			providerData: map[string]interface{}{}, // No API key
			expectError:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			provider := NewEnhancedAPIKeyProvider()

			config := &AuthenticationConfig{
				Type:   "api_key",
				Config: tt.config,
			}

			providerData := newMockProviderData(tt.providerData)

			// Test initialization
			err := provider.Initialize(context.Background(), config, providerData)
			if tt.expectError && err == nil {
				t.Errorf("expected error but got none")
				return
			}
			if !tt.expectError && err != nil {
				t.Errorf("unexpected initialization error: %v", err)
				return
			}

			if !tt.expectError {
				defer provider.Close()

				// Test validation
				err = provider.Validate(config, providerData)
				if err != nil {
					t.Errorf("API Key provider validation failed: %v", err)
				}

				// Test authentication
				req, _ := http.NewRequest(http.MethodGet, "https://api.test.com/users", nil)
				err = provider.Authenticate(context.Background(), req)
				if err != nil {
					t.Errorf("API Key authentication failed: %v", err)
				}

				// Check that authentication was applied correctly
				method := tt.config["method"].(string)
				switch method {
				case "header":
					headerName := tt.config["header_name"].(string)
					authHeader := req.Header.Get(headerName)
					if authHeader == "" {
						t.Errorf("expected %s header to be set", headerName)
					}
					if prefix, exists := tt.config["prefix"]; exists {
						expectedPrefix := prefix.(string) + " "
						if !strings.HasPrefix(authHeader, expectedPrefix) {
							t.Errorf("expected header to start with '%s', got: %s", expectedPrefix, authHeader)
						}
					}
				case "query_param":
					queryParamName := tt.config["query_param_name"].(string)
					queryValue := req.URL.Query().Get(queryParamName)
					if queryValue == "" {
						t.Errorf("expected query parameter %s to be set", queryParamName)
					}
				}

				// Test health status
				health := provider.GetHealthStatus()
				if !health.Healthy {
					t.Errorf("expected healthy provider, got: %v", health)
				}
			}
		})
	}
}

// -----------------------------------------------------------------------------
// Bearer Token Provider Tests
// -----------------------------------------------------------------------------

func TestEnhancedBearerTokenProvider(t *testing.T) {
	tests := []struct {
		name         string
		config       map[string]interface{}
		providerData map[string]interface{}
		expectError  bool
	}{
		{
			name: "config-sourced bearer token",
			config: map[string]interface{}{
				"token_source":     "config",
				"token_field_name": "bearer_token",
				"token_prefix":     "Bearer",
			},
			providerData: map[string]interface{}{
				"bearer_token": "test-bearer-token-123",
			},
			expectError: false,
		},
		{
			name: "JWT bearer token with validation",
			config: map[string]interface{}{
				"token_source":   "config",
				"token_format":   "jwt",
				"validate_token": true,
			},
			providerData: map[string]interface{}{
				"api_key": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxMjM0NTY3ODkwIiwibmFtZSI6IkpvaG4gRG9lIiwiaWF0IjoxNTE2MjM5MDIyfQ.SflKxwRJSMeKKF2QT4fwpMeJf36POk6yJV_adQssw5c",
			},
			expectError: false,
		},
		{
			name: "missing bearer token",
			config: map[string]interface{}{
				"token_source": "config",
			},
			providerData: map[string]interface{}{}, // No token
			expectError:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			provider := NewEnhancedBearerTokenProvider()

			config := &AuthenticationConfig{
				Type:   "bearer_token",
				Config: tt.config,
			}

			providerData := newMockProviderData(tt.providerData)

			// Test initialization
			err := provider.Initialize(context.Background(), config, providerData)
			if tt.expectError && err == nil {
				t.Errorf("expected error but got none")
				return
			}
			if !tt.expectError && err != nil {
				t.Errorf("unexpected initialization error: %v", err)
				return
			}

			if !tt.expectError {
				defer provider.Close()

				// Test validation
				err = provider.Validate(config, providerData)
				if err != nil {
					t.Errorf("Bearer Token provider validation failed: %v", err)
				}

				// Test authentication
				req, _ := http.NewRequest(http.MethodGet, "https://api.test.com/users", nil)
				err = provider.Authenticate(context.Background(), req)
				if err != nil {
					t.Errorf("Bearer Token authentication failed: %v", err)
				}

				// Check that Authorization header was set
				authHeader := req.Header.Get("Authorization")
				if !strings.HasPrefix(authHeader, "Bearer ") {
					t.Errorf("expected Bearer token, got: %s", authHeader)
				}

				// Test health status
				health := provider.GetHealthStatus()
				if !health.Healthy {
					t.Errorf("expected healthy provider, got: %v", health)
				}
			}
		})
	}
}

// -----------------------------------------------------------------------------
// Basic Auth Provider Tests
// -----------------------------------------------------------------------------

func TestBasicAuthProvider(t *testing.T) {
	provider := NewBasicAuthProvider()

	config := &AuthenticationConfig{
		Type: "basic_auth",
		Config: map[string]interface{}{
			"username_field_name": "username",
			"password_field_name": "password",
			"encoding":            "base64",
		},
	}

	providerData := newMockProviderData(map[string]interface{}{
		"username": "test-user",
		"password": "test-password",
	})

	// Test initialization
	err := provider.Initialize(context.Background(), config, providerData)
	if err != nil {
		t.Fatalf("failed to initialize Basic Auth provider: %v", err)
	}
	defer provider.Close()

	// Test validation
	err = provider.Validate(config, providerData)
	if err != nil {
		t.Errorf("Basic Auth provider validation failed: %v", err)
	}

	// Test authentication
	req, _ := http.NewRequest(http.MethodGet, "https://api.test.com/users", nil)
	err = provider.Authenticate(context.Background(), req)
	if err != nil {
		t.Errorf("Basic Auth authentication failed: %v", err)
	}

	// Check that Authorization header was set with proper Basic auth
	authHeader := req.Header.Get("Authorization")
	if !strings.HasPrefix(authHeader, "Basic ") {
		t.Errorf("expected Basic auth header, got: %s", authHeader)
	}

	// Test health status
	health := provider.GetHealthStatus()
	if !health.Healthy {
		t.Errorf("expected healthy provider, got: %v", health)
	}
}

// -----------------------------------------------------------------------------
// Authentication Middleware Tests
// -----------------------------------------------------------------------------

func TestAuthMiddleware(t *testing.T) {
	config := &AuthenticationFramework{
		Providers: map[string]*AuthenticationConfig{
			"oauth2_primary": {
				Type: "oauth2_client_credentials",
				Config: map[string]interface{}{
					"token_url": "https://test.com/token",
				},
			},
			"api_key_secondary": {
				Type: "api_key",
				Config: map[string]interface{}{
					"method": "header",
				},
			},
		},
		Defaults: map[string]string{
			"primary":   "oauth2_primary",
			"secondary": "api_key_secondary",
		},
	}

	providerData := newMockProviderData(map[string]interface{}{
		"api_key":    "test-client-id",
		"api_secret": "test-client-secret",
	})

	authMgr := NewAuthenticationManager(config, providerData)
	err := authMgr.Initialize(context.Background())
	if err != nil {
		t.Fatalf("failed to initialize auth manager: %v", err)
	}
	defer authMgr.Close()

	middleware := NewAuthMiddleware(authMgr)

	// Test applying authentication for different APIs
	req, _ := http.NewRequest(http.MethodGet, "https://api.test.com/users", nil)

	err = middleware.ApplyAuth(context.Background(), req, "secondary")
	if err != nil {
		t.Errorf("failed to apply auth for secondary API: %v", err)
	}

	// Check that the correct authentication was applied (API key should set X-API-Key header)
	if req.Header.Get("X-API-Key") == "" {
		t.Errorf("expected X-API-Key header to be set for API key auth")
	}
}

// -----------------------------------------------------------------------------
// Integration Tests
// -----------------------------------------------------------------------------

func TestMultiAPIAuthentication(t *testing.T) {
	// This test would verify that multiple APIs can use different authentication methods
	// In a real implementation, this would create actual HTTP clients and verify
	// that requests to different APIs use the correct authentication

	providerConfig := &ProviderConfig{
		APIs: map[string]*APIEndpointConfig{
			"primary": {
				BaseURL: "https://api.primary.com",
				Timeout: 30 * time.Second,
			},
			"secondary": {
				BaseURL: "https://api.secondary.com",
				Timeout: 30 * time.Second,
			},
		},
		Authentication: AuthenticationFramework{
			Providers: map[string]*AuthenticationConfig{
				"oauth2_primary": {
					Type: "oauth2_client_credentials",
					Config: map[string]interface{}{
						"token_url": "https://primary.com/token",
					},
				},
				"api_key_secondary": {
					Type: "api_key",
					Config: map[string]interface{}{
						"method": "header",
					},
				},
			},
			Defaults: map[string]string{
				"primary":   "oauth2_primary",
				"secondary": "api_key_secondary",
			},
		},
	}

	providerData := newMockProviderData(map[string]interface{}{
		"api_key":    "test-client-id",
		"api_secret": "test-client-secret",
	})

	// Test multi-API client creation
	multiClient, err := NewEnhancedMultiAPIClient(providerConfig, providerData)
	if err != nil {
		t.Fatalf("failed to create multi-API client: %v", err)
	}
	defer multiClient.Close()

	// Test getting specific API clients
	primaryClient, err := multiClient.GetAPIClient("primary")
	if err != nil {
		t.Errorf("failed to get primary API client: %v", err)
	}

	secondaryClient, err := multiClient.GetAPIClient("secondary")
	if err != nil {
		t.Errorf("failed to get secondary API client: %v", err)
	}

	// Verify clients have correct configurations
	if primaryClient.GetConfig().BaseURL != "https://api.primary.com" {
		t.Errorf("primary client has incorrect base URL")
	}

	if secondaryClient.GetConfig().BaseURL != "https://api.secondary.com" {
		t.Errorf("secondary client has incorrect base URL")
	}

	// Test getting primary client
	primaryClient2 := multiClient.GetPrimaryClient()
	if primaryClient2 == nil {
		t.Errorf("failed to get primary client")
	}

	// Test organization ID mapping
	orgID := multiClient.GetOrgID("primary")
	if orgID == "" {
		// This might be expected if no org ID mapping is configured
		t.Logf("no org ID configured for primary API")
	}
}
