package provider

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"time"
)

// -----------------------------------------------------------------------------
// Enhanced Authentication Framework Interfaces
// -----------------------------------------------------------------------------

// AuthProvider defines the interface for different authentication methods
// This extends the existing interface to support enhanced features
type AuthProvider interface {
	// Authenticate applies authentication to the HTTP request
	Authenticate(ctx context.Context, req *http.Request) error

	// RefreshToken refreshes the authentication token if applicable
	RefreshToken(ctx context.Context) error

	// IsExpired checks if the current authentication is expired
	IsExpired() bool

	// GetType returns the authentication provider type identifier
	GetType() string

	// Validate validates the authentication provider configuration
	Validate(config *AuthenticationConfig, providerData ProviderData) error

	// GetRequiredProviderFields returns required provider schema fields for this auth type
	GetRequiredProviderFields() []ProviderField

	// Initialize initializes the auth provider with configuration and provider data
	Initialize(ctx context.Context, config *AuthenticationConfig, providerData ProviderData) error

	// Close cleans up any resources used by the auth provider
	Close() error

	// GetHealthStatus returns the current health status of the auth provider
	GetHealthStatus() HealthStatus
}

// ProviderField represents a required field in the provider schema
type ProviderField struct {
	Name        string `json:"name"`
	Type        string `json:"type"`
	Required    bool   `json:"required"`
	Sensitive   bool   `json:"sensitive"`
	Description string `json:"description"`
	EnvVar      string `json:"env_var,omitempty"`
}

// HealthStatus represents the health status of an auth provider
type HealthStatus struct {
	Healthy     bool      `json:"healthy"`
	LastChecked time.Time `json:"last_checked"`
	Message     string    `json:"message,omitempty"`
	Error       string    `json:"error,omitempty"`
}

// ProviderData interface for accessing provider configuration values
type ProviderData interface {
	GetString(key string) (string, bool)
	GetInt(key string) (int64, bool)
	GetBool(key string) (bool, bool)
	GetDuration(key string) (time.Duration, bool)
	GetStringSlice(key string) ([]string, bool)
}

// -----------------------------------------------------------------------------
// Authentication Manager
// -----------------------------------------------------------------------------

// AuthenticationManager manages multiple authentication providers and provides
// a centralized interface for authentication operations
type AuthenticationManager struct {
	providers     map[string]AuthProvider
	defaults      map[string]string // API reference -> auth provider name mapping
	config        *AuthenticationFramework
	providerData  ProviderData
	mu            sync.RWMutex
	healthChecker *HealthChecker
}

// NewAuthenticationManager creates a new authentication manager
func NewAuthenticationManager(config *AuthenticationFramework, providerData ProviderData) *AuthenticationManager {
	return &AuthenticationManager{
		providers:     make(map[string]AuthProvider),
		defaults:      make(map[string]string),
		config:        config,
		providerData:  providerData,
		healthChecker: NewHealthChecker(),
	}
}

// Initialize initializes all configured authentication providers
func (am *AuthenticationManager) Initialize(ctx context.Context) error {
	am.mu.Lock()
	defer am.mu.Unlock()

	// Initialize all auth providers
	for providerName, authConfig := range am.config.Providers {
		provider, err := am.createAuthProvider(authConfig.Type)
		if err != nil {
			return fmt.Errorf("failed to create auth provider %s: %w", providerName, err)
		}

		// Initialize the provider
		if err := provider.Initialize(ctx, authConfig, am.providerData); err != nil {
			return fmt.Errorf("failed to initialize auth provider %s: %w", providerName, err)
		}

		// Validate the provider configuration
		if err := provider.Validate(authConfig, am.providerData); err != nil {
			return fmt.Errorf("auth provider %s validation failed: %w", providerName, err)
		}

		am.providers[providerName] = provider
	}

	// Set up default mappings
	for apiRef, providerName := range am.config.Defaults {
		if _, exists := am.providers[providerName]; !exists {
			return fmt.Errorf("default auth provider %s for API %s does not exist", providerName, apiRef)
		}
		am.defaults[apiRef] = providerName
	}

	// Start health checking
	am.healthChecker.Start(am.providers)

	return nil
}

// GetProviderForAPI returns the authentication provider for a specific API
func (am *AuthenticationManager) GetProviderForAPI(apiRef string) (AuthProvider, error) {
	am.mu.RLock()
	defer am.mu.RUnlock()

	// Get the default auth provider for this API
	providerName, exists := am.defaults[apiRef]
	if !exists {
		// Use primary as fallback
		providerName, exists = am.defaults["primary"]
		if !exists {
			return nil, fmt.Errorf("no authentication provider configured for API %s", apiRef)
		}
	}

	provider, exists := am.providers[providerName]
	if !exists {
		return nil, fmt.Errorf("authentication provider %s not found", providerName)
	}

	return provider, nil
}

// GetProvider returns a specific authentication provider by name
func (am *AuthenticationManager) GetProvider(name string) (AuthProvider, error) {
	am.mu.RLock()
	defer am.mu.RUnlock()

	provider, exists := am.providers[name]
	if !exists {
		return nil, fmt.Errorf("authentication provider %s not found", name)
	}

	return provider, nil
}

// ListProviders returns a list of all configured provider names
func (am *AuthenticationManager) ListProviders() []string {
	am.mu.RLock()
	defer am.mu.RUnlock()

	var names []string
	for name := range am.providers {
		names = append(names, name)
	}
	return names
}

// GetAllProviderFields returns all required provider fields for all auth providers
func (am *AuthenticationManager) GetAllProviderFields() []ProviderField {
	am.mu.RLock()
	defer am.mu.RUnlock()

	var allFields []ProviderField
	seen := make(map[string]bool)

	for _, provider := range am.providers {
		fields := provider.GetRequiredProviderFields()
		for _, field := range fields {
			if !seen[field.Name] {
				allFields = append(allFields, field)
				seen[field.Name] = true
			}
		}
	}

	return allFields
}

// RefreshAll refreshes authentication for all providers that support it
func (am *AuthenticationManager) RefreshAll(ctx context.Context) error {
	am.mu.RLock()
	defer am.mu.RUnlock()

	var errors []error
	for name, provider := range am.providers {
		if err := provider.RefreshToken(ctx); err != nil {
			errors = append(errors, fmt.Errorf("refresh failed for provider %s: %w", name, err))
		}
	}

	if len(errors) > 0 {
		return fmt.Errorf("authentication refresh failed: %v", errors)
	}

	return nil
}

// Close closes all authentication providers
func (am *AuthenticationManager) Close() error {
	am.mu.Lock()
	defer am.mu.Unlock()

	// Stop health checker
	if am.healthChecker != nil {
		am.healthChecker.Stop()
	}

	var errors []error
	for name, provider := range am.providers {
		if err := provider.Close(); err != nil {
			errors = append(errors, fmt.Errorf("failed to close provider %s: %w", name, err))
		}
	}

	if len(errors) > 0 {
		return fmt.Errorf("errors closing auth providers: %v", errors)
	}

	return nil
}

// GetHealthStatus returns the health status of all authentication providers
func (am *AuthenticationManager) GetHealthStatus() map[string]HealthStatus {
	am.mu.RLock()
	defer am.mu.RUnlock()

	status := make(map[string]HealthStatus)
	for name, provider := range am.providers {
		status[name] = provider.GetHealthStatus()
	}
	return status
}

// -----------------------------------------------------------------------------
// Authentication Provider Factory
// -----------------------------------------------------------------------------

// createAuthProvider creates an authentication provider based on type
func (am *AuthenticationManager) createAuthProvider(providerType string) (AuthProvider, error) {
	switch providerType {
	case "oauth2_client_credentials", "oauth2":
		return NewEnhancedOAuth2Provider(), nil
	case "api_key":
		return NewEnhancedAPIKeyProvider(), nil
	case "bearer_token":
		return NewEnhancedBearerTokenProvider(), nil
	case "basic_auth":
		return NewBasicAuthProvider(), nil
	case "custom":
		return NewCustomAuthProvider(), nil
	default:
		return nil, fmt.Errorf("unsupported authentication provider type: %s", providerType)
	}
}

// -----------------------------------------------------------------------------
// Health Checker
// -----------------------------------------------------------------------------

// HealthChecker monitors the health of authentication providers
type HealthChecker struct {
	interval time.Duration
	stopCh   chan struct{}
	mu       sync.RWMutex
}

// NewHealthChecker creates a new health checker
func NewHealthChecker() *HealthChecker {
	return &HealthChecker{
		interval: 5 * time.Minute, // Check every 5 minutes
		stopCh:   make(chan struct{}),
	}
}

// Start starts the health checking routine
func (hc *HealthChecker) Start(providers map[string]AuthProvider) {
	go func() {
		ticker := time.NewTicker(hc.interval)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				hc.checkHealth(providers)
			case <-hc.stopCh:
				return
			}
		}
	}()
}

// Stop stops the health checking routine
func (hc *HealthChecker) Stop() {
	close(hc.stopCh)
}

// checkHealth performs health checks on all providers
func (hc *HealthChecker) checkHealth(providers map[string]AuthProvider) {
	hc.mu.Lock()
	defer hc.mu.Unlock()

	for name, provider := range providers {
		status := provider.GetHealthStatus()
		if !status.Healthy {
			// Log unhealthy provider (implement logging as needed)
			fmt.Printf("Auth provider %s is unhealthy: %s\n", name, status.Message)
		}
	}
}

// -----------------------------------------------------------------------------
// Authentication Middleware
// -----------------------------------------------------------------------------

// AuthMiddleware provides request middleware that automatically applies authentication
type AuthMiddleware struct {
	authManager *AuthenticationManager
}

// NewAuthMiddleware creates a new authentication middleware
func NewAuthMiddleware(authManager *AuthenticationManager) *AuthMiddleware {
	return &AuthMiddleware{
		authManager: authManager,
	}
}

// ApplyAuth applies authentication to an HTTP request for a specific API
func (am *AuthMiddleware) ApplyAuth(ctx context.Context, req *http.Request, apiRef string) error {
	provider, err := am.authManager.GetProviderForAPI(apiRef)
	if err != nil {
		return fmt.Errorf("failed to get auth provider for API %s: %w", apiRef, err)
	}

	// Check if authentication is expired and refresh if needed
	if provider.IsExpired() {
		if err := provider.RefreshToken(ctx); err != nil {
			return fmt.Errorf("failed to refresh authentication for API %s: %w", apiRef, err)
		}
	}

	// Apply authentication to the request
	if err := provider.Authenticate(ctx, req); err != nil {
		return fmt.Errorf("failed to authenticate request for API %s: %w", apiRef, err)
	}

	return nil
}
