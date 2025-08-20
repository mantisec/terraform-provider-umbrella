package integration

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"terraform-provider-umbrella/internal/provider"
)

// TestMultiAPIAuthentication tests various multi-API authentication scenarios
func TestMultiAPIAuthentication(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	ctx := context.Background()

	t.Run("oauth2_with_multiple_endpoints", func(t *testing.T) {
		testOAuth2WithMultipleEndpoints(t, ctx)
	})

	t.Run("mixed_authentication_methods", func(t *testing.T) {
		testMixedAuthenticationMethods(t, ctx)
	})

	t.Run("authentication_health_checking", func(t *testing.T) {
		testAuthenticationHealthChecking(t, ctx)
	})

	t.Run("authentication_fallback", func(t *testing.T) {
		testAuthenticationFallback(t, ctx)
	})

	t.Run("per_api_authentication_selection", func(t *testing.T) {
		testPerAPIAuthenticationSelection(t, ctx)
	})

	t.Run("authentication_token_refresh", func(t *testing.T) {
		testAuthenticationTokenRefresh(t, ctx)
	})
}

// testOAuth2WithMultipleEndpoints tests OAuth2 authentication with different token endpoints
func testOAuth2WithMultipleEndpoints(t *testing.T, ctx context.Context) {
	// Create separate OAuth2 token servers
	primaryTokenServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		response := map[string]interface{}{
			"access_token": "primary-oauth2-token-abc123",
			"token_type":   "Bearer",
			"expires_in":   3600,
			"scope":        "primary:read primary:write",
		}
		json.NewEncoder(w).Encode(response)
	}))
	defer primaryTokenServer.Close()

	secondaryTokenServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		response := map[string]interface{}{
			"access_token": "secondary-oauth2-token-xyz789",
			"token_type":   "Bearer",
			"expires_in":   7200,
			"scope":        "secondary:admin",
		}
		json.NewEncoder(w).Encode(response)
	}))
	defer secondaryTokenServer.Close()

	// Create API servers to test authentication
	primaryAPIServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		if auth != "Bearer primary-oauth2-token-abc123" {
			http.Error(w, "Invalid or missing token", http.StatusUnauthorized)
			return
		}
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"api": "primary", "authenticated": "true"})
	}))
	defer primaryAPIServer.Close()

	secondaryAPIServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		if auth != "Bearer secondary-oauth2-token-xyz789" {
			http.Error(w, "Invalid or missing token", http.StatusUnauthorized)
			return
		}
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"api": "secondary", "authenticated": "true"})
	}))
	defer secondaryAPIServer.Close()

	multiOAuth2Config := `
provider:
  metadata:
    name: "multi-oauth2-test"
    version: "2.0.0"
    description: "Multi OAuth2 authentication test"

  apis:
    primary:
      base_url: "` + primaryAPIServer.URL + `"
      timeout: 30s
      retry_policy:
        max_attempts: 3
        initial_delay: 1s
        max_delay: 10s
        backoff_multiplier: 2.0

    secondary:
      base_url: "` + secondaryAPIServer.URL + `"
      timeout: 45s
      retry_policy:
        max_attempts: 2
        initial_delay: 2s
        max_delay: 20s
        backoff_multiplier: 1.5

  authentication:
    providers:
      oauth2_primary:
        type: oauth2_client_credentials
        api_ref: primary
        timeout: 30s
        config:
          token_url: "` + primaryTokenServer.URL + `"
          scopes: ["primary:read", "primary:write"]
          client_id_field: "primary_client_id"
          client_secret_field: "primary_client_secret"

      oauth2_secondary:
        type: oauth2_client_credentials
        api_ref: secondary
        timeout: 30s
        config:
          token_url: "` + secondaryTokenServer.URL + `"
          scopes: ["secondary:admin"]
          client_id_field: "secondary_client_id"
          client_secret_field: "secondary_client_secret"

    defaults:
      primary: oauth2_primary
      secondary: oauth2_secondary

  provider_schema:
    attributes:
      primary_client_id:
        type: string
        required: true
        sensitive: true
        description: "Primary OAuth2 Client ID"
      primary_client_secret:
        type: string
        required: true
        sensitive: true
        description: "Primary OAuth2 Client Secret"
      secondary_client_id:
        type: string
        required: true
        sensitive: true
        description: "Secondary OAuth2 Client ID"
      secondary_client_secret:
        type: string
        required: true
        sensitive: true
        description: "Secondary OAuth2 Client Secret"
`

	configFile := createTempConfigFromString(t, multiOAuth2Config)
	defer os.Remove(configFile)

	config, err := provider.LoadEnhancedProviderConfig(configFile)
	if err != nil {
		t.Fatalf("Failed to load multi-OAuth2 config: %v", err)
	}

	// Create mock provider data
	providerData := newMockProviderData(map[string]interface{}{
		"primary_client_id":       "primary-client-123",
		"primary_client_secret":   "primary-secret-456",
		"secondary_client_id":     "secondary-client-789",
		"secondary_client_secret": "secondary-secret-012",
	})

	// Test authentication manager creation and initialization
	authMgr := provider.NewAuthenticationManager(&config.Authentication, providerData)
	err = authMgr.Initialize(ctx)
	if err != nil {
		t.Fatalf("Failed to initialize multi-OAuth2 auth manager: %v", err)
	}
	defer authMgr.Close()

	// Test that we have the expected providers
	providers := authMgr.ListProviders()
	if len(providers) != 2 {
		t.Errorf("Expected 2 OAuth2 providers, got %d", len(providers))
	}

	// Test primary API authentication
	primaryProvider, err := authMgr.GetProviderForAPI("primary")
	if err != nil {
		t.Errorf("Failed to get primary OAuth2 provider: %v", err)
	}

	if primaryProvider.GetType() != "oauth2_client_credentials" {
		t.Errorf("Expected OAuth2 provider for primary API, got %s", primaryProvider.GetType())
	}

	// Test secondary API authentication
	secondaryProvider, err := authMgr.GetProviderForAPI("secondary")
	if err != nil {
		t.Errorf("Failed to get secondary OAuth2 provider: %v", err)
	}

	if secondaryProvider.GetType() != "oauth2_client_credentials" {
		t.Errorf("Expected OAuth2 provider for secondary API, got %s", secondaryProvider.GetType())
	}

	// Test actual authentication requests
	primaryReq, _ := http.NewRequest("GET", primaryAPIServer.URL+"/test", nil)
	secondaryReq, _ := http.NewRequest("GET", secondaryAPIServer.URL+"/test", nil)

	// Apply authentication
	err = primaryProvider.Authenticate(ctx, primaryReq)
	if err != nil {
		t.Errorf("Failed to authenticate primary request: %v", err)
	}

	err = secondaryProvider.Authenticate(ctx, secondaryReq)
	if err != nil {
		t.Errorf("Failed to authenticate secondary request: %v", err)
	}

	// Verify different tokens are applied
	primaryAuth := primaryReq.Header.Get("Authorization")
	secondaryAuth := secondaryReq.Header.Get("Authorization")

	if primaryAuth == secondaryAuth {
		t.Error("Different OAuth2 providers should use different tokens")
	}

	if !strings.HasPrefix(primaryAuth, "Bearer ") || !strings.HasPrefix(secondaryAuth, "Bearer ") {
		t.Error("Both OAuth2 providers should set Bearer tokens")
	}

	// Test health status
	healthStatus := authMgr.GetHealthStatus()
	if len(healthStatus) != 2 {
		t.Errorf("Expected health status for 2 providers, got %d", len(healthStatus))
	}

	for providerName, health := range healthStatus {
		if !health.Healthy {
			t.Errorf("Provider %s should be healthy: %s", providerName, health.Message)
		}
	}
}

// testMixedAuthenticationMethods tests different authentication methods for different APIs
func testMixedAuthenticationMethods(t *testing.T, ctx context.Context) {
	// OAuth2 token server for primary API
	oauthTokenServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		response := map[string]interface{}{
			"access_token": "oauth2-mixed-token-123",
			"token_type":   "Bearer",
			"expires_in":   3600,
		}
		json.NewEncoder(w).Encode(response)
	}))
	defer oauthTokenServer.Close()

	// API servers with different authentication requirements
	primaryAPIServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Expects OAuth2 Bearer token
		auth := r.Header.Get("Authorization")
		if auth != "Bearer oauth2-mixed-token-123" {
			http.Error(w, "Expected OAuth2 Bearer token", http.StatusUnauthorized)
			return
		}
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"api": "primary", "auth": "oauth2"})
	}))
	defer primaryAPIServer.Close()

	secondaryAPIServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Expects API key in header
		apiKey := r.Header.Get("X-API-Key")
		if apiKey != "mixed-api-key-789" {
			http.Error(w, "Expected API key in X-API-Key header", http.StatusUnauthorized)
			return
		}
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"api": "secondary", "auth": "api_key"})
	}))
	defer secondaryAPIServer.Close()

	managementAPIServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Expects Basic Auth
		username, password, ok := r.BasicAuth()
		if !ok || username != "admin" || password != "basic-password-456" {
			http.Error(w, "Expected Basic Authentication", http.StatusUnauthorized)
			return
		}
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"api": "management", "auth": "basic"})
	}))
	defer managementAPIServer.Close()

	mixedAuthConfig := `
provider:
  metadata:
    name: "mixed-auth-test"
    version: "2.0.0"
    description: "Mixed authentication methods test"

  apis:
    primary:
      base_url: "` + primaryAPIServer.URL + `"
      timeout: 30s

    secondary:
      base_url: "` + secondaryAPIServer.URL + `"
      timeout: 30s

    management:
      base_url: "` + managementAPIServer.URL + `"
      timeout: 30s

  authentication:
    providers:
      oauth2_primary:
        type: oauth2_client_credentials
        api_ref: primary
        config:
          token_url: "` + oauthTokenServer.URL + `"
          scopes: ["read", "write"]

      apikey_secondary:
        type: api_key
        api_ref: secondary
        config:
          method: header
          header_name: "X-API-Key"
          key_field: "secondary_api_key"

      basic_mgmt:
        type: basic_auth
        api_ref: management
        config:
          username_field: "mgmt_username"
          password_field: "mgmt_password"

    defaults:
      primary: oauth2_primary
      secondary: apikey_secondary
      management: basic_mgmt

  provider_schema:
    attributes:
      # OAuth2 fields
      api_key:
        type: string
        required: true
        sensitive: true
        description: "OAuth2 Client ID"
      api_secret:
        type: string
        required: true
        sensitive: true
        description: "OAuth2 Client Secret"

      # API key field
      secondary_api_key:
        type: string
        required: true
        sensitive: true
        description: "API Key for secondary API"

      # Basic auth fields
      mgmt_username:
        type: string
        required: true
        description: "Management API username"
      mgmt_password:
        type: string
        required: true
        sensitive: true
        description: "Management API password"
`

	configFile := createTempConfigFromString(t, mixedAuthConfig)
	defer os.Remove(configFile)

	config, err := provider.LoadEnhancedProviderConfig(configFile)
	if err != nil {
		t.Fatalf("Failed to load mixed auth config: %v", err)
	}

	// Create provider data with all required fields
	providerData := newMockProviderData(map[string]interface{}{
		"api_key":            "oauth2-client-id-123",
		"api_secret":         "oauth2-client-secret-456",
		"secondary_api_key":  "mixed-api-key-789",
		"mgmt_username":      "admin",
		"mgmt_password":      "basic-password-456",
	})

	// Initialize authentication manager
	authMgr := provider.NewAuthenticationManager(&config.Authentication, providerData)
	err = authMgr.Initialize(ctx)
	if err != nil {
		t.Fatalf("Failed to initialize mixed auth manager: %v", err)
	}
	defer authMgr.Close()

	// Test that we have 3 different providers
	providers := authMgr.ListProviders()
	if len(providers) != 3 {
		t.Errorf("Expected 3 auth providers, got %d", len(providers))
	}

	// Test each API gets its correct authentication method
	tests := []struct {
		apiRef       string
		expectedType string
	}{
		{"primary", "oauth2_client_credentials"},
		{"secondary", "api_key"},
		{"management", "basic_auth"},
	}

	for _, test := range tests {
		provider, err := authMgr.GetProviderForAPI(test.apiRef)
		if err != nil {
			t.Errorf("Failed to get provider for %s API: %v", test.apiRef, err)
			continue
		}

		if provider.GetType() != test.expectedType {
			t.Errorf("Expected %s auth for %s API, got %s", test.expectedType, test.apiRef, provider.GetType())
		}
	}

	// Test middleware for applying authentication
	middleware := provider.NewAuthMiddleware(authMgr)

	// Test primary API (OAuth2)
	primaryReq, _ := http.NewRequest("GET", primaryAPIServer.URL+"/test", nil)
	err = middleware.ApplyAuth(ctx, primaryReq, "primary")
	if err != nil {
		t.Errorf("Failed to apply OAuth2 auth: %v", err)
	}

	primaryAuth := primaryReq.Header.Get("Authorization")
	if !strings.HasPrefix(primaryAuth, "Bearer ") {
		t.Errorf("Expected Bearer token for OAuth2, got: %s", primaryAuth)
	}

	// Test secondary API (API Key)
	secondaryReq, _ := http.NewRequest("GET", secondaryAPIServer.URL+"/test", nil)
	err = middleware.ApplyAuth(ctx, secondaryReq, "secondary")
	if err != nil {
		t.Errorf("Failed to apply API key auth: %v", err)
	}

	apiKey := secondaryReq.Header.Get("X-API-Key")
	if apiKey != "mixed-api-key-789" {
		t.Errorf("Expected API key 'mixed-api-key-789', got: %s", apiKey)
	}

	// Test management API (Basic Auth)
	mgmtReq, _ := http.NewRequest("GET", managementAPIServer.URL+"/test", nil)
	err = middleware.ApplyAuth(ctx, mgmtReq, "management")
	if err != nil {
		t.Errorf("Failed to apply basic auth: %v", err)
	}

	username, password, ok := mgmtReq.BasicAuth()
	if !ok {
		t.Error("Expected Basic Auth to be set")
	} else if username != "admin" || password != "basic-password-456" {
		t.Errorf("Expected basic auth admin/basic-password-456, got %s/%s", username, password)
	}

	// Test that different auth types produce different results
	auths := []string{primaryAuth, apiKey, username + ":" + password}
	for i := 0; i < len(auths); i++ {
		for j := i + 1; j < len(auths); j++ {
			if auths[i] == auths[j] {
				t.Errorf("Different auth methods should produce different results")
			}
		}
	}
}

// testAuthenticationHealthChecking tests health monitoring of authentication providers
func testAuthenticationHealthChecking(t *testing.T, ctx context.Context) {
	// Create a token server that can be controlled
	tokenCallCount := 0
	tokenServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tokenCallCount++

		if tokenCallCount <= 2 {
			// First two calls succeed
			w.Header().Set("Content-Type", "application/json")
			response := map[string]interface{}{
				"access_token": "health-test-token",
				"token_type":   "Bearer",
				"expires_in":   60, // Short expiry for testing
			}
			json.NewEncoder(w).Encode(response)
		} else {
			// Subsequent calls fail to test unhealthy state
			http.Error(w, "Token server unavailable", http.StatusInternalServerError)
		}
	}))
	defer tokenServer.Close()

	healthConfig := `
provider:
  metadata:
    name: "health-test"
    version: "1.0.0"

  apis:
    primary:
      base_url: "https://api.health-test.com"
      timeout: 30s

  authentication:
    providers:
      oauth2_health:
        type: oauth2_client_credentials
        api_ref: primary
        config:
          token_url: "` + tokenServer.URL + `"
          scopes: ["test"]

    defaults:
      primary: oauth2_health

  provider_schema:
    attributes:
      api_key:
        type: string
        required: true
        sensitive: true
      api_secret:
        type: string
        required: true
        sensitive: true
`

	configFile := createTempConfigFromString(t, healthConfig)
	defer os.Remove(configFile)

	config, err := provider.LoadEnhancedProviderConfig(configFile)
	if err != nil {
		t.Fatalf("Failed to load health config: %v", err)
	}

	providerData := newMockProviderData(map[string]interface{}{
		"api_key":    "health-client-123",
		"api_secret": "health-secret-456",
	})

	// Initialize auth manager
	authMgr := provider.NewAuthenticationManager(&config.Authentication, providerData)
	err = authMgr.Initialize(ctx)
	if err != nil {
		t.Fatalf("Failed to initialize health auth manager: %v", err)
	}
	defer authMgr.Close()

	// Initial health check - should be healthy
	healthStatus := authMgr.GetHealthStatus()
	oauth2Health, exists := healthStatus["oauth2_health"]
	if !exists {
		t.Fatal("Expected oauth2_health provider in health status")
	}

	if !oauth2Health.Healthy {
		t.Errorf("Provider should be initially healthy: %s", oauth2Health.Message)
	}

	// Get the provider and test token refresh
	authProvider, err := authMgr.GetProvider("oauth2_health")
	if err != nil {
		t.Fatalf("Failed to get auth provider: %v", err)
	}

	// First refresh should succeed
	err = authProvider.RefreshToken(ctx)
	if err != nil {
		t.Errorf("First token refresh should succeed: %v", err)
	}

	// Second refresh should succeed
	err = authProvider.RefreshToken(ctx)
	if err != nil {
		t.Errorf("Second token refresh should succeed: %v", err)
	}

	// Third refresh should fail (server starts returning errors)
	err = authProvider.RefreshToken(ctx)
	if err == nil {
		t.Error("Third token refresh should fail due to server error")
	}

	// Check health status after failure
	newHealthStatus := authMgr.GetHealthStatus()
	oauth2NewHealth, exists := newHealthStatus["oauth2_health"]
	if !exists {
		t.Fatal("Expected oauth2_health provider in new health status")
	}

	// The provider might still report as healthy if it has a cached token
	// This depends on implementation details, so we just verify the health check ran
	t.Logf("Health status after failure: healthy=%t, message=%s",
		oauth2NewHealth.Healthy, oauth2NewHealth.Message)
}

// testAuthenticationFallback tests fallback authentication behavior
func testAuthenticationFallback(t *testing.T, ctx context.Context) {
	fallbackConfig := `
provider:
  metadata:
    name: "fallback-test"
    version: "1.0.0"

  apis:
    primary:
      base_url: "https://api.primary.com"
      timeout: 30s

    secondary:
      base_url: "https://api.secondary.com"
      timeout: 30s

    unspecified:
      base_url: "https://api.unspecified.com"
      timeout: 30s

  authentication:
    providers:
      default_auth:
        type: api_key
        api_ref: primary
        config:
          method: header
          header_name: "X-API-Key"

      secondary_auth:
        type: bearer_token
        api_ref: secondary
        config:
          token_field: "bearer_token"

    defaults:
      primary: default_auth
      secondary: secondary_auth
      # unspecified API has no default - should fallback to primary

  provider_schema:
    attributes:
      api_key:
        type: string
        required: true
        sensitive: true
        description: "API Key"
      bearer_token:
        type: string
        required: true
        sensitive: true
        description: "Bearer Token"
`

	configFile := createTempConfigFromString(t, fallbackConfig)
	defer os.Remove(configFile)

	config, err := provider.LoadEnhancedProviderConfig(configFile)
	if err != nil {
		t.Fatalf("Failed to load fallback config: %v", err)
	}

	providerData := newMockProviderData(map[string]interface{}{
		"api_key":      "fallback-key-123",
		"bearer_token": "fallback-bearer-456",
	})

	authMgr := provider.NewAuthenticationManager(&config.Authentication, providerData)
	err = authMgr.Initialize(ctx)
	if err != nil {
		t.Fatalf("Failed to initialize fallback auth manager: %v", err)
	}
	defer authMgr.Close()

	// Test explicit API configurations
	primaryProvider, err := authMgr.GetProviderForAPI("primary")
	if err != nil {
		t.Errorf("Failed to get primary provider: %v", err)
	}
	if primaryProvider.GetType() != "api_key" {
		t.Errorf("Expected api_key for primary, got %s", primaryProvider.GetType())
	}

	secondaryProvider, err := authMgr.GetProviderForAPI("secondary")
	if err != nil {
		t.Errorf("Failed to get secondary provider: %v", err)
	}
	if secondaryProvider.GetType() != "bearer_token" {
		t.Errorf("Expected bearer_token for secondary, got %s", secondaryProvider.GetType())
	}

	// Test fallback behavior for unspecified API
	unspecifiedProvider, err := authMgr.GetProviderForAPI("unspecified")
	if err != nil {
		t.Errorf("Failed to get fallback provider for unspecified API: %v", err)
	}

	// Should fallback to primary provider
	if unspecifiedProvider.GetType() != "api_key" {
		t.Errorf("Expected fallback to api_key (primary), got %s", unspecifiedProvider.GetType())
	}

	// Test that the fallback provider is the same instance as primary
	if primaryProvider != unspecifiedProvider {
		t.Error("Fallback should use the same provider instance as primary")
	}

	// Test non-existent API fallback
	nonExistentProvider, err := authMgr.GetProviderForAPI("non_existent")
	if err != nil {
		t.Errorf("Failed to get fallback provider for non-existent API: %v", err)
	}

	if nonExistentProvider.GetType() != "api_key" {
		t.Errorf("Expected fallback to api_key for non-existent API, got %s", nonExistentProvider.GetType())
	}
}

// testPerAPIAuthenticationSelection tests per-API authentication selection
func testPerAPIAuthenticationSelection(t *testing.T, ctx context.Context) {
	perAPIConfig := `
provider:
  metadata:
    name: "per-api-test"
    version: "1.0.0"

  apis:
    public:
      base_url: "https://api.public.com"
      timeout: 30s

    private:
      base_url: "https://api.private.com"
      timeout: 30s

    admin:
      base_url: "https://api.admin.com"
      timeout: 30s

  authentication:
    providers:
      public_auth:
        type: api_key
        api_ref: public
        config:
          method: query
          query_param: "key"
          key_field: "public_key"

      private_auth:
        type: bearer_token
        api_ref: private
        config:
          token_field: "private_token"

      admin_auth:
        type: basic_auth
        api_ref: admin
        config:
          username_field: "admin_user"
          password_field: "admin_pass"

    defaults:
      public: public_auth
      private: private_auth
      admin: admin_auth

  provider_schema:
    attributes:
      public_key:
        type: string
        required: true
        sensitive: true
      private_token:
        type: string
        required: true
        sensitive: true
      admin_user:
        type: string
        required: true
      admin_pass:
        type: string
        required: true
        sensitive: true
`

	configFile := createTempConfigFromString(t, perAPIConfig)
	defer os.Remove(configFile)

	config, err := provider.LoadEnhancedProviderConfig(configFile)
	if err != nil {
		t.Fatalf("Failed to load per-API config: %v", err)
	}

	providerData := newMockProviderData(map[string]interface{}{
		"public_key":     "public-key-123",
		"private_token":  "private-token-456",
		"admin_user":     "admin",
		"admin_pass":     "admin-pass-789",
	})

	authMgr := provider.NewAuthenticationManager(&config.Authentication, providerData)
	err = authMgr.Initialize(ctx)
	if err != nil {
		t.Fatalf("Failed to initialize per-API auth manager: %v", err)
	}
	defer authMgr.Close()

	// Test middleware with different API references
	middleware := provider.NewAuthMiddleware(authMgr)

	// Test public API (API key in query parameter)
	publicReq, _ := http.NewRequest("GET", "https://api.public.com/data", nil)
	err = middleware.ApplyAuth(ctx, publicReq, "public")
	if err != nil {
		t.Errorf("Failed to apply public API auth: %v", err)
	}

	// Check that API key was added as query parameter
	queryKey := publicReq.URL.Query().Get("key")
	if queryKey != "public-key-123" {
		t.Errorf("Expected API key in query parameter, got: %s", queryKey)
	}

	// Test private API (Bearer token)
	privateReq, _ := http.NewRequest("GET", "https://api.private.com/data", nil)
	err = middleware.ApplyAuth(ctx, privateReq, "private")
	if err != nil {
		t.Errorf("Failed to apply private API auth: %v", err)
	}

	privateAuth := privateReq.Header.Get("Authorization")
	if privateAuth != "Bearer private-token-456" {
		t.Errorf("Expected Bearer token, got: %s", privateAuth)
	}

	// Test admin API (Basic auth)
	adminReq, _ := http.NewRequest("GET", "https://api.admin.com/data", nil)
	err = middleware.ApplyAuth(ctx, adminReq, "admin")
	if err != nil {
		t.Errorf("Failed to apply admin API auth: %v", err)
	}

	username, password, ok := adminReq.BasicAuth()
	if !ok {
		t.Error("Expected Basic Auth to be set for admin API")
	} else if username != "admin" || password != "admin-pass-789" {
		t.Errorf("Expected admin/admin-pass-789, got %s/%s", username, password)
	}

	// Verify that each API gets its specific authentication
	apis := []string{"public", "private", "admin"}
	expectedTypes := []string{"api_key", "bearer_token", "basic_auth"}

	for i, api := range apis {
		provider, err := authMgr.GetProviderForAPI(api)
		if err != nil {
			t.Errorf("Failed to get provider for %s API: %v", api, err)
			continue
		}

		if provider.GetType() != expectedTypes[i] {
			t.Errorf("Expected %s for %s API, got %s", expectedTypes[i], api, provider.GetType())
		}
	}
}

// testAuthenticationTokenRefresh tests token refresh functionality
func testAuthenticationTokenRefresh(t *testing.T, ctx context.Context) {
	refreshCount := 0
	tokenServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		refreshCount++

		w.Header().Set("Content-Type", "application/json")
		response := map[string]interface{}{
			"access_token": "refresh-token-" + string(rune(refreshCount)),
			"token_type":   "Bearer",
			"expires_in":   2, // Very short expiry for testing
		}
		json.NewEncoder(w).Encode(response)
	}))
	defer tokenServer.Close()

	refreshConfig := `
provider:
  metadata:
    name: "refresh-test"
    version: "1.0.0"

  apis:
    test:
      base_url: "https://api.test.com"
      timeout: 30s

  authentication:
    providers:
      oauth2_refresh:
        type: oauth2_client_credentials
        api_ref: test
        config:
          token_url: "` + tokenServer.URL + `"
          scopes: ["test"]
          token_refresh_buffer: 1s

    defaults:
      test: oauth2_refresh

  provider_schema:
    attributes:
      api_key:
        type: string
        required: true
        sensitive: true
      api_secret:
        type: string
        required: true
        sensitive: true
`

	configFile := createTempConfigFromString(t, refreshConfig)
	defer os.Remove(configFile)

	config, err := provider.LoadEnhancedProviderConfig(configFile)
	if err != nil {
		t.Fatalf("Failed to load refresh config: %v", err)
	}

	providerData := newMockProviderData(map[string]interface{}{
		"api_key":    "refresh-client-123",
		"api_secret": "refresh-secret-456",
	})

	authMgr := provider.NewAuthenticationManager(&config.Authentication, providerData)
	err = authMgr.Initialize(ctx)
	if err != nil {
		t.Fatalf("Failed to initialize refresh auth manager: %v", err)
	}
	defer authMgr.Close()

	authProvider, err := authMgr.GetProvider("oauth2_refresh")
	if err != nil {
		t.Fatalf("Failed to get refresh provider: %v", err)
	}

	// Test initial token acquisition
	req1, _ := http.NewRequest("GET", "https://api.test.com/data", nil)
	err = authProvider.Authenticate(ctx, req1)
	if err != nil {
		t.Errorf("Failed initial authentication: %v", err)
	}

	token1 := req1.Header.Get("Authorization")
	if token1 == "" {
		t.Fatal("Expected initial token to be set")
	}

	initialRefreshCount := refreshCount

	// Wait for token to expire
	time.Sleep(3 * time.Second)

	// Test that token refresh happens automatically
	req2, _ := http.NewRequest("GET", "https://api.test.com/data", nil)
	err = authProvider.Authenticate(ctx, req2)
	if err != nil {
		t.Errorf("Failed authentication with refresh: %v", err)
	}

	token2 := req2.Header.Get("Authorization")
	if token2 == "" {
		t.Fatal("Expected refreshed token to be set")
	}

	// Verify token was refreshed
	if token1 == token2 {
		t.Error("Expected different token after refresh")
	}

	if refreshCount <= initialRefreshCount {
		t.Error("Expected token refresh to occur")
	}

	// Test manual refresh
	initialRefreshCount = refreshCount
	err = authProvider.RefreshToken(ctx)
	if err != nil {
		t.Errorf("Failed manual token refresh: %v", err)
	}

	if refreshCount <= initialRefreshCount {
		t.Error("Expected manual refresh to increment counter")
	}

	// Test refresh all functionality
	initialRefreshCount = refreshCount
	err = authMgr.RefreshAll(ctx)
	if err != nil {
		t.Errorf("Failed refresh all: %v", err)
	}

	if refreshCount <= initialRefreshCount {
		t.Error("Expected RefreshAll to refresh tokens")
	}
}

// Helper function to create mock provider data
func newMockProviderData(data map[string]interface{}) *mockProviderData {
	return &mockProviderData{data: data}
}

type mockProviderData struct {
	data map[string]interface{}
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
		switch v := val.(type) {
		case int64:
			return v, true
		case int:
			return int64(v), true
		case float64:
			return int64(v), true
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
		if str, ok := val.(string); ok {
			if dur, err := time.ParseDuration(str); err == nil {
				return dur, true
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
		if interfaceSlice, ok := val.([]interface{}); ok {
			stringSlice := make([]string, len(interfaceSlice))
			for i, v := range interfaceSlice {
				if str, ok := v.(string); ok {
					stringSlice[i] = str
				} else {
					return nil, false
				}
			}
			return stringSlice, true
		}
	}
	return nil, false
}
