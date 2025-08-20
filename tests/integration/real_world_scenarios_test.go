package integration

import (
	"context"
	"os"
	"testing"
	"time"

	"terraform-provider-umbrella/internal/provider"
)

// TestRealWorldScenarios tests realistic deployment scenarios
func TestRealWorldScenarios(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping real-world scenario tests in short mode")
	}

	ctx := context.Background()

	t.Run("single_api_oauth2_production", func(t *testing.T) {
		testSingleAPIOAuth2Production(t, ctx)
	})

	t.Run("multi_api_different_auth", func(t *testing.T) {
		testMultiAPIDifferentAuth(t, ctx)
	})

	t.Run("environment_heavy_configuration", func(t *testing.T) {
		testEnvironmentHeavyConfiguration(t, ctx)
	})

	t.Run("complex_enterprise_setup", func(t *testing.T) {
		testComplexEnterpriseSetup(t, ctx)
	})

	t.Run("mixed_resource_sources", func(t *testing.T) {
		testMixedResourceSources(t, ctx)
	})

	t.Run("disaster_recovery_setup", func(t *testing.T) {
		testDisasterRecoverySetup(t, ctx)
	})

	t.Run("development_vs_production", func(t *testing.T) {
		testDevelopmentVsProduction(t, ctx)
	})

	t.Run("microservices_architecture", func(t *testing.T) {
		testMicroservicesArchitecture(t, ctx)
	})

	t.Run("compliance_and_security", func(t *testing.T) {
		testComplianceAndSecurity(t, ctx)
	})

	t.Run("migration_scenario", func(t *testing.T) {
		testMigrationScenario(t, ctx)
	})
}

// testSingleAPIOAuth2Production tests a typical production OAuth2 setup
func testSingleAPIOAuth2Production(t *testing.T, ctx context.Context) {
	// Set up realistic production environment variables
	productionEnvVars := map[string]string{
		"UMBRELLA_CLIENT_ID":         "prod-client-id-12345",
		"UMBRELLA_CLIENT_SECRET":     "prod-client-secret-abcde-67890",
		"UMBRELLA_ORG_ID":           "org-production-999",
		"UMBRELLA_API_BASE_URL":     "https://api.umbrella.com",
		"UMBRELLA_TOKEN_URL":        "https://auth.umbrella.com/auth/v2/token",
		"UMBRELLA_ENVIRONMENT":      "production",
		"UMBRELLA_LOG_LEVEL":        "info",
		"UMBRELLA_TIMEOUT":          "30",
		"UMBRELLA_MAX_RETRIES":      "3",
	}

	// Set environment variables
	for key, value := range productionEnvVars {
		os.Setenv(key, value)
	}
	defer func() {
		for key := range productionEnvVars {
			os.Unsetenv(key)
		}
	}()

	productionConfig := `
provider:
  metadata:
    name: "umbrella"
    version: "2.1.0"
    description: "Cisco Umbrella Provider - Production Configuration"

  apis:
    primary:
      base_url: "${UMBRELLA_API_BASE_URL}"
      timeout: "${UMBRELLA_TIMEOUT}s"
      max_retries: ${UMBRELLA_MAX_RETRIES}
      retry_delay: 2s
      default_headers:
        Accept: "application/json"
        Content-Type: "application/json"
        User-Agent: "terraform-provider-umbrella/2.1.0"

  authentication:
    providers:
      oauth2_production:
        type: oauth2_client_credentials
        api_ref: primary
        config:
          token_url: "${UMBRELLA_TOKEN_URL}"
          scopes: ["policy:read", "policy:write", "destinations:read", "destinations:write", "reports:read"]
          timeout: 10s
          refresh_buffer: 300s
          retry_attempts: 3

    defaults:
      primary: oauth2_production

  provider_schema:
    attributes:
      client_id:
        type: string
        required: true
        sensitive: true
        description: "OAuth2 Client ID for Umbrella API"
        default: "${UMBRELLA_CLIENT_ID}"
        validation:
          min_length: 10
          max_length: 100

      client_secret:
        type: string
        required: true
        sensitive: true
        description: "OAuth2 Client Secret for Umbrella API"
        default: "${UMBRELLA_CLIENT_SECRET}"
        validation:
          min_length: 20
          max_length: 200

      org_id:
        type: string
        required: true
        description: "Umbrella Organization ID"
        default: "${UMBRELLA_ORG_ID}"
        validation:
          pattern: "^org-[a-zA-Z0-9-]+$"

      base_url:
        type: string
        optional: true
        description: "Override for Umbrella API base URL"
        default: "${UMBRELLA_API_BASE_URL}"
        validation:
          pattern: "^https://.*$"

      environment:
        type: string
        optional: true
        description: "Deployment environment (dev, staging, prod)"
        default: "${UMBRELLA_ENVIRONMENT:-production}"
        validation:
          allowed_values: ["development", "staging", "production"]

      log_level:
        type: string
        optional: true
        description: "Logging level for provider operations"
        default: "${UMBRELLA_LOG_LEVEL:-info}"
        validation:
          allowed_values: ["debug", "info", "warn", "error"]

      timeout:
        type: number
        optional: true
        description: "Default timeout for API requests in seconds"
        default: ${UMBRELLA_TIMEOUT:-30}
        validation:
          min: 5
          max: 300

      max_retries:
        type: number
        optional: true
        description: "Maximum number of retry attempts for failed requests"
        default: ${UMBRELLA_MAX_RETRIES:-3}
        validation:
          min: 0
          max: 10

      enable_request_logging:
        type: bool
        optional: true
        description: "Enable detailed request/response logging"
        default: false

      rate_limit_requests_per_second:
        type: number
        optional: true
        description: "Rate limit for API requests per second"
        default: 10
        validation:
          min: 1
          max: 100

  resources:
    discovery:
      method: explicit
      resources:
        - name: policy
          type: umbrella_policy
        - name: destination_list
          type: umbrella_destination_list
        - name: network_device
          type: umbrella_network_device
        - name: internal_network
          type: umbrella_internal_network
        - name: policy_rule
          type: umbrella_policy_rule
        - name: dns_policy
          type: umbrella_dns_policy

  middleware:
    request:
      - type: logging
        config:
          level: "${UMBRELLA_LOG_LEVEL:-info}"
          include_headers: false
          include_body: false
      - type: retry
        config:
          max_attempts: ${UMBRELLA_MAX_RETRIES:-3}
          backoff: exponential
          initial_delay: 1s
          max_delay: 30s
      - type: rate_limit
        config:
          requests_per_second: 10
          burst: 20

    response:
      - type: logging
        config:
          level: debug
          include_headers: false
          include_body: false
      - type: metrics
        config:
          enabled: true
          histogram_buckets: [0.1, 0.25, 0.5, 1.0, 2.5, 5.0, 10.0]

  extensions:
    field_transformers:
      - name: timestamp_transformer
        type: timestamp
        config:
          input_format: "2006-01-02T15:04:05Z"
          output_format: "2006-01-02 15:04:05"

    validators:
      - name: ip_validator
        type: ip_address
        config:
          allow_ipv4: true
          allow_ipv6: true
          require_cidr: false

      - name: domain_validator
        type: domain_name
        config:
          allow_wildcards: true
          require_tld: true
`

	configFile := createTempConfigFromString(t, productionConfig)
	defer os.Remove(configFile)

	// Test configuration loading
	config, err := provider.LoadEnhancedProviderConfig(configFile)
	if err != nil {
		t.Fatalf("Failed to load production config: %v", err)
	}

	// Validate configuration structure
	if config.GetEffectiveName() != "umbrella" {
		t.Errorf("Expected provider name 'umbrella', got '%s'", config.GetEffectiveName())
	}

	if len(config.APIs) != 1 {
		t.Errorf("Expected 1 API, got %d", len(config.APIs))
	}

	if len(config.Authentication.Providers) != 1 {
		t.Errorf("Expected 1 auth provider, got %d", len(config.Authentication.Providers))
	}

	// Test provider creation with production data
	providerData := newMockProviderData(map[string]interface{}{
		"client_id":                        productionEnvVars["UMBRELLA_CLIENT_ID"],
		"client_secret":                    productionEnvVars["UMBRELLA_CLIENT_SECRET"],
		"org_id":                          productionEnvVars["UMBRELLA_ORG_ID"],
		"environment":                      "production",
		"log_level":                       "info",
		"timeout":                         30,
		"max_retries":                     3,
		"enable_request_logging":          false,
		"rate_limit_requests_per_second":  10,
	})

	provider_, err := provider.NewWithEnhancedConfig(config, providerData)
	if err != nil {
		t.Fatalf("Failed to create production provider: %v", err)
	}

	// Test provider schema generation
	schema, err := provider_.GetProviderSchema()
	if err != nil {
		t.Fatalf("Failed to get production provider schema: %v", err)
	}

	// Validate critical attributes exist
	requiredAttrs := []string{"client_id", "client_secret", "org_id"}
	for _, attr := range requiredAttrs {
		if _, exists := schema.Provider.Attributes[attr]; !exists {
			t.Errorf("Required production attribute '%s' missing from schema", attr)
		}
	}

	// Test resource discovery
	resources := provider_.Resources(ctx)
	expectedResources := []string{"umbrella_policy", "umbrella_destination_list", "umbrella_network_device"}

	t.Logf("Production scenario registered %d resources", len(resources))

	// Verify critical resources are available
	for _, expectedResource := range expectedResources {
		found := false
		for resourceType := range resources {
			if resourceType == expectedResource {
				found = true
				break
			}
		}
		if !found {
			t.Logf("Expected resource '%s' not found in production setup", expectedResource)
		}
	}

	t.Log("Single API OAuth2 production scenario validation completed")
}

// testMultiAPIDifferentAuth tests multiple APIs with different authentication methods
func testMultiAPIDifferentAuth(t *testing.T, ctx context.Context) {
	// Set up environment variables for multi-API scenario
	multiAPIEnvVars := map[string]string{
		"PRIMARY_CLIENT_ID":         "primary-oauth2-client-12345",
		"PRIMARY_CLIENT_SECRET":     "primary-oauth2-secret-abcde",
		"SECONDARY_API_KEY":         "secondary-api-key-xyz789",
		"TERTIARY_TOKEN":           "tertiary-bearer-token-456def",
		"MONITORING_USERNAME":       "monitoring-user",
		"MONITORING_PASSWORD":       "monitoring-pass-secret",
		"PRIMARY_ORG_ID":           "org-primary-001",
		"ENVIRONMENT_TYPE":         "staging",
	}

	for key, value := range multiAPIEnvVars {
		os.Setenv(key, value)
	}
	defer func() {
		for key := range multiAPIEnvVars {
			os.Unsetenv(key)
		}
	}()

	multiAPIConfig := `
provider:
  metadata:
    name: "umbrella-multi-api"
    version: "2.1.0"
    description: "Multi-API Umbrella Configuration with Different Authentication"

  apis:
    primary:
      base_url: "https://api.umbrella.com"
      timeout: 45s
      max_retries: 5
      retry_delay: 3s
      default_headers:
        Accept: "application/json"
        Content-Type: "application/json"

    secondary:
      base_url: "https://reporting.umbrella.com"
      timeout: 60s
      max_retries: 3
      retry_delay: 2s
      default_headers:
        Accept: "application/json"

    tertiary:
      base_url: "https://enforcement.umbrella.com"
      timeout: 30s
      max_retries: 2
      retry_delay: 1s

    monitoring:
      base_url: "https://monitoring.umbrella.com"
      timeout: 90s
      max_retries: 1
      retry_delay: 5s

  authentication:
    providers:
      primary_oauth2:
        type: oauth2_client_credentials
        api_ref: primary
        config:
          token_url: "https://auth.umbrella.com/auth/v2/token"
          scopes: ["policy:read", "policy:write", "destinations:read", "destinations:write"]
          timeout: 15s
          refresh_buffer: 600s

      secondary_apikey:
        type: api_key
        api_ref: secondary
        config:
          header_name: "X-API-Key"
          value_prefix: "Bearer"

      tertiary_bearer:
        type: bearer_token
        api_ref: tertiary
        config:
          header_name: "Authorization"

      monitoring_basic:
        type: basic_auth
        api_ref: monitoring
        config:
          header_name: "Authorization"

    defaults:
      primary: primary_oauth2
      secondary: secondary_apikey
      tertiary: tertiary_bearer
      monitoring: monitoring_basic

  provider_schema:
    attributes:
      # Primary API (OAuth2) credentials
      primary_client_id:
        type: string
        required: true
        sensitive: true
        description: "OAuth2 Client ID for primary API"
        default: "${PRIMARY_CLIENT_ID}"

      primary_client_secret:
        type: string
        required: true
        sensitive: true
        description: "OAuth2 Client Secret for primary API"
        default: "${PRIMARY_CLIENT_SECRET}"

      primary_org_id:
        type: string
        required: true
        description: "Organization ID for primary API"
        default: "${PRIMARY_ORG_ID}"

      # Secondary API (API Key) credentials
      secondary_api_key:
        type: string
        required: true
        sensitive: true
        description: "API Key for secondary (reporting) API"
        default: "${SECONDARY_API_KEY}"

      # Tertiary API (Bearer Token) credentials
      tertiary_token:
        type: string
        required: true
        sensitive: true
        description: "Bearer Token for tertiary (enforcement) API"
        default: "${TERTIARY_TOKEN}"

      # Monitoring API (Basic Auth) credentials
      monitoring_username:
        type: string
        optional: true
        description: "Username for monitoring API"
        default: "${MONITORING_USERNAME:-}"

      monitoring_password:
        type: string
        optional: true
        sensitive: true
        description: "Password for monitoring API"
        default: "${MONITORING_PASSWORD:-}"

      # Global settings
      environment:
        type: string
        optional: true
        description: "Environment type"
        default: "${ENVIRONMENT_TYPE:-staging}"
        validation:
          allowed_values: ["development", "staging", "production"]

      enable_all_apis:
        type: bool
        optional: true
        description: "Enable all API endpoints"
        default: true

      primary_timeout:
        type: number
        optional: true
        description: "Timeout for primary API in seconds"
        default: 45
        validation:
          min: 10
          max: 300

      reporting_enabled:
        type: bool
        optional: true
        description: "Enable reporting API features"
        default: true

      enforcement_mode:
        type: string
        optional: true
        description: "Enforcement API mode"
        default: "monitor"
        validation:
          allowed_values: ["monitor", "block", "redirect"]

  resources:
    discovery:
      method: explicit
      resources:
        # Primary API resources
        - name: policy
          type: umbrella_policy
          api_ref: primary
        - name: destination_list
          type: umbrella_destination_list
          api_ref: primary
        - name: network_device
          type: umbrella_network_device
          api_ref: primary

        # Secondary API resources (reporting)
        - name: report
          type: umbrella_report
          api_ref: secondary
        - name: analytics
          type: umbrella_analytics
          api_ref: secondary

        # Tertiary API resources (enforcement)
        - name: enforcement_rule
          type: umbrella_enforcement_rule
          api_ref: tertiary
        - name: block_list
          type: umbrella_block_list
          api_ref: tertiary

        # Monitoring API resources
        - name: health_check
          type: umbrella_health_check
          api_ref: monitoring

  middleware:
    request:
      - type: logging
        config:
          level: info
          apis: ["primary", "secondary", "tertiary", "monitoring"]
      - type: retry
        config:
          max_attempts: 3
          apis: ["primary", "secondary"]
      - type: timeout_override
        config:
          primary: 45s
          secondary: 60s
          tertiary: 30s
          monitoring: 90s

    response:
      - type: metrics
        config:
          enabled: true
          apis: ["primary", "secondary", "tertiary", "monitoring"]

  extensions:
    api_health_checks:
      - api_ref: primary
        endpoint: "/health"
        interval: 60s
      - api_ref: secondary
        endpoint: "/status"
        interval: 120s
      - api_ref: monitoring
        endpoint: "/ping"
        interval: 30s

    failover:
      primary:
        fallback_api: secondary
        health_check: true
      secondary:
        fallback_api: primary
        health_check: true
`

	configFile := createTempConfigFromString(t, multiAPIConfig)
	defer os.Remove(configFile)

	// Test configuration loading
	config, err := provider.LoadEnhancedProviderConfig(configFile)
	if err != nil {
		t.Fatalf("Failed to load multi-API config: %v", err)
	}

	// Validate multi-API structure
	expectedAPIs := []string{"primary", "secondary", "tertiary", "monitoring"}
	if len(config.APIs) != len(expectedAPIs) {
		t.Errorf("Expected %d APIs, got %d", len(expectedAPIs), len(config.APIs))
	}

	for _, apiName := range expectedAPIs {
		if _, exists := config.APIs[apiName]; !exists {
			t.Errorf("Expected API '%s' not found", apiName)
		}
	}

	// Validate authentication providers
	expectedAuthProviders := []string{"primary_oauth2", "secondary_apikey", "tertiary_bearer", "monitoring_basic"}
	if len(config.Authentication.Providers) != len(expectedAuthProviders) {
		t.Errorf("Expected %d auth providers, got %d", len(expectedAuthProviders), len(config.Authentication.Providers))
	}

	// Test provider creation
	providerData := newMockProviderData(map[string]interface{}{
		"primary_client_id":      multiAPIEnvVars["PRIMARY_CLIENT_ID"],
		"primary_client_secret":  multiAPIEnvVars["PRIMARY_CLIENT_SECRET"],
		"primary_org_id":        multiAPIEnvVars["PRIMARY_ORG_ID"],
		"secondary_api_key":     multiAPIEnvVars["SECONDARY_API_KEY"],
		"tertiary_token":        multiAPIEnvVars["TERTIARY_TOKEN"],
		"monitoring_username":   multiAPIEnvVars["MONITORING_USERNAME"],
		"monitoring_password":   multiAPIEnvVars["MONITORING_PASSWORD"],
		"environment":           "staging",
		"enable_all_apis":       true,
		"reporting_enabled":     true,
		"enforcement_mode":      "monitor",
	})

	provider_, err := provider.NewWithEnhancedConfig(config, providerData)
	if err != nil {
		t.Fatalf("Failed to create multi-API provider: %v", err)
	}

	// Test provider schema
	schema, err := provider_.GetProviderSchema()
	if err != nil {
		t.Fatalf("Failed to get multi-API provider schema: %v", err)
	}

	// Validate schema has all required attributes
	requiredAttrs := []string{"primary_client_id", "primary_client_secret", "primary_org_id",
		"secondary_api_key", "tertiary_token"}
	for _, attr := range requiredAttrs {
		if _, exists := schema.Provider.Attributes[attr]; !exists {
			t.Errorf("Required multi-API attribute '%s' missing from schema", attr)
		}
	}

	// Test authentication manager with multiple providers
	authMgr := provider.NewAuthenticationManager(&config.Authentication, providerData)
	defer authMgr.Close()

	// Initialize with timeout
	initCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	err = authMgr.Initialize(initCtx)
	if err != nil {
		t.Logf("Multi-API auth manager initialization failed (expected in test environment): %v", err)
	}

	// Test that we can get different auth providers
	authProviders := []string{"primary_oauth2", "secondary_apikey", "tertiary_bearer", "monitoring_basic"}
	for _, providerName := range authProviders {
		_, err := authMgr.GetProvider(providerName)
		if err != nil {
			t.Logf("Could not get auth provider '%s': %v", providerName, err)
		}
	}

	// Test resource discovery
	resources := provider_.Resources(ctx)
	t.Logf("Multi-API scenario registered %d resources", len(resources))

	t.Log("Multi-API different authentication scenario validation completed")
}

// testEnvironmentHeavyConfiguration tests environment variable heavy setup
func testEnvironmentHeavyConfiguration(t *testing.T, ctx context.Context) {
	// Set up extensive environment variables
	envHeavyVars := map[string]string{
		// Core configuration
		"UMBRELLA_PROVIDER_NAME":        "umbrella-env-heavy",
		"UMBRELLA_PROVIDER_VERSION":     "3.0.0",
		"UMBRELLA_PROVIDER_DESCRIPTION": "Environment Variable Heavy Configuration",

		// API configuration
		"UMBRELLA_PRIMARY_BASE_URL":     "https://api.umbrella-env.com",
		"UMBRELLA_PRIMARY_TIMEOUT":      "60",
		"UMBRELLA_PRIMARY_MAX_RETRIES":  "5",
		"UMBRELLA_PRIMARY_RETRY_DELAY":  "3",

		// Authentication
		"UMBRELLA_AUTH_TYPE":           "oauth2_client_credentials",
		"UMBRELLA_TOKEN_URL":           "https://auth.umbrella-env.com/oauth/token",
		"UMBRELLA_AUTH_SCOPES":         "read,write,admin",
		"UMBRELLA_AUTH_TIMEOUT":        "20",
		"UMBRELLA_AUTH_REFRESH_BUFFER": "900",

		// Provider schema defaults
		"UMBRELLA_CLIENT_ID":              "env-client-id-67890",
		"UMBRELLA_CLIENT_SECRET":          "env-client-secret-abcdef",
		"UMBRELLA_ORG_ID":                "env-org-12345",
		"UMBRELLA_DEFAULT_ENVIRONMENT":    "environment-heavy",
		"UMBRELLA_DEFAULT_LOG_LEVEL":      "debug",
		"UMBRELLA_DEFAULT_TIMEOUT":        "45",
		"UMBRELLA_DEFAULT_MAX_RETRIES":    "4",
		"UMBRELLA_DEFAULT_ENABLE_DEBUG":   "true",
		"UMBRELLA_DEFAULT_ENABLE_METRICS": "true",

		// Resource discovery
		"UMBRELLA_RESOURCE_DISCOVERY_METHOD": "explicit",
		"UMBRELLA_RESOURCE_COUNT":           "12",

		// Middleware configuration
		"UMBRELLA_MIDDLEWARE_LOGGING_LEVEL":       "debug",
		"UMBRELLA_MIDDLEWARE_RETRY_MAX_ATTEMPTS":  "5",
		"UMBRELLA_MIDDLEWARE_RETRY_BACKOFF":       "exponential",
		"UMBRELLA_MIDDLEWARE_METRICS_ENABLED":     "true",

		// Rate limiting
		"UMBRELLA_RATE_LIMIT_RPS":    "25",
		"UMBRELLA_RATE_LIMIT_BURST":  "50",

		// Custom extensions
		"UMBRELLA_EXTENSIONS_FIELD_TRANSFORM_ENABLED": "true",
		"UMBRELLA_EXTENSIONS_VALIDATION_ENABLED":      "true",
		"UMBRELLA_EXTENSIONS_CUSTOM_HEADERS":          "X-Custom-Header:custom-value,X-Environment:${UMBRELLA_DEFAULT_ENVIRONMENT}",

		// Feature flags
		"UMBRELLA_FEATURE_ADVANCED_RETRY":     "enabled",
		"UMBRELLA_FEATURE_HEALTH_CHECKS":      "enabled",
		"UMBRELLA_FEATURE_CIRCUIT_BREAKER":    "disabled",
		"UMBRELLA_FEATURE_REQUEST_CACHING":    "enabled",
		"UMBRELLA_FEATURE_RESPONSE_VALIDATION": "enabled",

		// Advanced configuration
		"UMBRELLA_CONNECTION_POOL_MAX_IDLE":        "20",
		"UMBRELLA_CONNECTION_POOL_MAX_PER_HOST":    "50",
		"UMBRELLA_CONNECTION_POOL_IDLE_TIMEOUT":    "120",
		"UMBRELLA_TLS_INSECURE_SKIP_VERIFY":       "false",
		"UMBRELLA_TLS_MIN_VERSION":                "1.2",
		"UMBRELLA_USER_AGENT":                     "terraform-provider-umbrella-env/${UMBRELLA_PROVIDER_VERSION}",
	}

	for key, value := range envHeavyVars {
		os.Setenv(key, value)
	}
	defer func() {
		for key := range envHeavyVars {
			os.Unsetenv(key)
		}
	}()

	envHeavyConfig := `
provider:
  metadata:
    name: "${UMBRELLA_PROVIDER_NAME}"
    version: "${UMBRELLA_PROVIDER_VERSION}"
    description: "${UMBRELLA_PROVIDER_DESCRIPTION}"
    namespace: "terraform-providers"
    author: "Environment Heavy Configuration"

  apis:
    primary:
      base_url: "${UMBRELLA_PRIMARY_BASE_URL}"
      timeout: "${UMBRELLA_PRIMARY_TIMEOUT}s"
      max_retries: ${UMBRELLA_PRIMARY_MAX_RETRIES}
      retry_delay: "${UMBRELLA_PRIMARY_RETRY_DELAY}s"
      user_agent: "${UMBRELLA_USER_AGENT}"
      default_headers:
        Accept: "application/json"
        Content-Type: "application/json"
        X-Provider-Version: "${UMBRELLA_PROVIDER_VERSION}"
        X-Environment: "${UMBRELLA_DEFAULT_ENVIRONMENT}"
      tls_config:
        insecure_skip_verify: ${UMBRELLA_TLS_INSECURE_SKIP_VERIFY:-false}
        min_version: "${UMBRELLA_TLS_MIN_VERSION}"
      connection_pool:
        max_idle_conns: ${UMBRELLA_CONNECTION_POOL_MAX_IDLE}
        max_conns_per_host: ${UMBRELLA_CONNECTION_POOL_MAX_PER_HOST}
        idle_conn_timeout: "${UMBRELLA_CONNECTION_POOL_IDLE_TIMEOUT}s"

  authentication:
    providers:
      env_oauth2:
        type: "${UMBRELLA_AUTH_TYPE}"
        api_ref: primary
        config:
          token_url: "${UMBRELLA_TOKEN_URL}"
          scopes: [${UMBRELLA_AUTH_SCOPES}]
          timeout: "${UMBRELLA_AUTH_TIMEOUT}s"
          refresh_buffer: "${UMBRELLA_AUTH_REFRESH_BUFFER}s"
          retry_attempts: ${UMBRELLA_PRIMARY_MAX_RETRIES}

    defaults:
      primary: env_oauth2

  provider_schema:
    attributes:
      client_id:
        type: string
        required: true
        sensitive: true
        description: "Client ID from environment"
        default: "${UMBRELLA_CLIENT_ID}"
        validation:
          min_length: 5
          max_length: 200

      client_secret:
        type: string
        required: true
        sensitive: true
        description: "Client Secret from environment"
        default: "${UMBRELLA_CLIENT_SECRET}"
        validation:
          min_length: 10
          max_length: 500

      org_id:
        type: string
        required: true
        description: "Organization ID from environment"
        default: "${UMBRELLA_ORG_ID}"
        validation:
          pattern: "^env-org-[0-9]+$"

      environment:
        type: string
        optional: true
        description: "Environment name"
        default: "${UMBRELLA_DEFAULT_ENVIRONMENT}"

      log_level:
        type: string
        optional: true
        description: "Logging level"
        default: "${UMBRELLA_DEFAULT_LOG_LEVEL}"
        validation:
          allowed_values: ["trace", "debug", "info", "warn", "error"]

      timeout:
        type: number
        optional: true
        description: "Default timeout in seconds"
        default: ${UMBRELLA_DEFAULT_TIMEOUT}
        validation:
          min: 1
          max: 600

      max_retries:
        type: number
        optional: true
        description: "Maximum retry attempts"
        default: ${UMBRELLA_DEFAULT_MAX_RETRIES}
        validation:
          min: 0
          max: 20

      enable_debug:
        type: bool
        optional: true
        description: "Enable debug mode"
        default: ${UMBRELLA_DEFAULT_ENABLE_DEBUG}

      enable_metrics:
        type: bool
        optional: true
        description: "Enable metrics collection"
        default: ${UMBRELLA_DEFAULT_ENABLE_METRICS}

      rate_limit_rps:
        type: number
        optional: true
        description: "Rate limit requests per second"
        default: ${UMBRELLA_RATE_LIMIT_RPS}
        validation:
          min: 1
          max: 1000

      rate_limit_burst:
        type: number
        optional: true
        description: "Rate limit burst size"
        default: ${UMBRELLA_RATE_LIMIT_BURST}
        validation:
          min: 1
          max: 2000

      feature_advanced_retry:
        type: bool
        optional: true
        description: "Enable advanced retry logic"
        default: "${{ if eq .UMBRELLA_FEATURE_ADVANCED_RETRY 'enabled' }}true{{ else }}false{{ end }}"

      feature_health_checks:
        type: bool
        optional: true
        description: "Enable health check monitoring"
        default: "${{ if eq .UMBRELLA_FEATURE_HEALTH_CHECKS 'enabled' }}true{{ else }}false{{ end }}"

      feature_request_caching:
        type: bool
        optional: true
        description: "Enable request response caching"
        default: "${{ if eq .UMBRELLA_FEATURE_REQUEST_CACHING 'enabled' }}true{{ else }}false{{ end }}"

  resources:
    discovery:
      method: "${UMBRELLA_RESOURCE_DISCOVERY_METHOD}"
      resources:
        - name: policy
          type: umbrella_policy
        - name: destination_list
          type: umbrella_destination_list
        - name: network_device
          type: umbrella_network_device
        - name: internal_network
          type: umbrella_internal_network
        - name: policy_rule
          type: umbrella_policy_rule
        - name: dns_policy
          type: umbrella_dns_policy
        - name: web_policy
          type: umbrella_web_policy
        - name: application_settings
          type: umbrella_application_settings
        - name: site_list
          type: umbrella_site_list
        - name: tunnel
          type: umbrella_tunnel
        - name: network_tunnel
          type: umbrella_network_tunnel
        - name: roaming_computer
          type: umbrella_roaming_computer

  middleware:
    request:
      - type: logging
        config:
          level: "${UMBRELLA_MIDDLEWARE_LOGGING_LEVEL}"
          include_headers: ${UMBRELLA_DEFAULT_ENABLE_DEBUG}
          include_body: ${UMBRELLA_DEFAULT_ENABLE_DEBUG}
      - type: retry
        config:
          max_attempts: ${UMBRELLA_MIDDLEWARE_RETRY_MAX_ATTEMPTS}
          backoff: "${UMBRELLA_MIDDLEWARE_RETRY_BACKOFF}"
          initial_delay: 1s
          max_delay: 60s
      - type: rate_limit
        config:
          requests_per_second: ${UMBRELLA_RATE_LIMIT_RPS}
          burst: ${UMBRELLA_RATE_LIMIT_BURST}
      - type: user_agent
        config:
          value: "${UMBRELLA_USER_AGENT}"

    response:
      - type: logging
        config:
          level: "${UMBRELLA_MIDDLEWARE_LOGGING_LEVEL}"
          include_headers: false
          include_body: false
      - type: metrics
        config:
          enabled: ${UMBRELLA_MIDDLEWARE_METRICS_ENABLED}
          histogram_buckets: [0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10]
      - type: validation
        config:
          enabled: "${{ if eq .UMBRELLA_FEATURE_RESPONSE_VALIDATION 'enabled' }}true{{ else }}false{{ end }}"

  extensions:
    field_transformers:
      - name: timestamp_transformer
        type: timestamp
        enabled: ${UMBRELLA_EXTENSIONS_FIELD_TRANSFORM_ENABLED}
        config:
          input_format: "2006-01-02T15:04:05Z"
          output_format: "2006-01-02 15:04:05"
          timezone: "UTC"

      - name: case_transformer
        type: string_case
        enabled: ${UMBRELLA_EXTENSIONS_FIELD_TRANSFORM_ENABLED}
        config:
          transformation: "lower"
          fields: ["name", "description"]

    validators:
      - name: comprehensive_ip_validator
        type: ip_address
        enabled: ${UMBRELLA_EXTENSIONS_VALIDATION_ENABLED}
        config:
          allow_ipv4: true
          allow_ipv6: true
          require_cidr: false
          private_only: false

      - name: comprehensive_domain_validator
        type: domain_name
        enabled: ${UMBRELLA_EXTENSIONS_VALIDATION_ENABLED}
        config:
          allow_wildcards: true
          require_tld: true
          max_length: 253
          allow_internationalized: true

      - name: url_validator
        type: url_format
        enabled: ${UMBRELLA_EXTENSIONS_VALIDATION_ENABLED}
        config:
          allowed_schemes: ["https", "http"]
          require_host: true
          allow_query_params: true

    health_checks:
      - api_ref: primary
        endpoint: "/health"
        interval: "${UMBRELLA_CONNECTION_POOL_IDLE_TIMEOUT}s"
        timeout: "10s"
        enabled: "${{ if eq .UMBRELLA_FEATURE_HEALTH_CHECKS 'enabled' }}true{{ else }}false{{ end }}"

    custom_headers:
      X-Provider-Environment: "${UMBRELLA_DEFAULT_ENVIRONMENT}"
      X-Provider-Version: "${UMBRELLA_PROVIDER_VERSION}"
      X-Provider-Features: "env-heavy,advanced-retry,health-checks"
`

	configFile := createTempConfigFromString(t, envHeavyConfig)
	defer os.Remove(configFile)

	// Test configuration loading with heavy environment usage
	config, err := provider.LoadEnhancedProviderConfig(configFile)
	if err != nil {
		t.Fatalf("Failed to load environment-heavy config: %v", err)
	}

	// Validate that environment variables were properly resolved
	if config.GetEffectiveName() != "umbrella-env-heavy" {
		t.Errorf("Expected provider name 'umbrella-env-heavy', got '%s'", config.GetEffectiveName())
	}

	if config.GetEffectiveVersion() != "3.0.0" {
		t.Errorf("Expected provider version '3.0.0', got '%s'", config.GetEffectiveVersion())
	}

	// Test API configuration from environment
	if len(config.APIs) != 1 {
		t.Errorf("Expected 1 API, got %d", len(config.APIs))
	}

	primaryAPI, exists := config.APIs["primary"]
	if !exists {
		t.Fatal("Primary API not found")
	}

	if primaryAPI.BaseURL != "https://api.umbrella-env.com" {
		t.Errorf("Expected base URL from env var, got '%s'", primaryAPI.BaseURL)
	}

	// Test provider creation with environment data
	providerData := newMockProviderData(map[string]interface{}{
		"client_id":              envHeavyVars["UMBRELLA_CLIENT_ID"],
		"client_secret":          envHeavyVars["UMBRELLA_CLIENT_SECRET"],
		"org_id":                envHeavyVars["UMBRELLA_ORG_ID"],
		"environment":           "environment-heavy",
		"log_level":             "debug",
		"timeout":               45,
		"max_retries":           4,
		"enable_debug":          true,
		"enable_metrics":        true,
		"rate_limit_rps":        25,
		"rate_limit_burst":      50,
		"feature_advanced_retry": true,
		"

feature_health_checks":   true,
		"feature_request_caching": true,
	})

	provider_, err := provider.NewWithEnhancedConfig(config, providerData)
	if err != nil {
		t.Fatalf("Failed to create environment-heavy provider: %v", err)
	}

	// Test provider schema generation
	schema, err := provider_.GetProviderSchema()
	if err != nil {
		t.Fatalf("Failed to get environment-heavy provider schema: %v", err)
	}

	// Validate that all environment-based attributes are present
	envBasedAttrs := []string{
		"client_id", "client_secret", "org_id", "environment", "log_level",
		"timeout", "max_retries", "enable_debug", "enable_metrics",
		"rate_limit_rps", "rate_limit_burst",
	}

	for _, attr := range envBasedAttrs {
		if _, exists := schema.Provider.Attributes[attr]; !exists {
			t.Errorf("Environment-based attribute '%s' missing from schema", attr)
		}
	}

	// Test that defaults were properly resolved from environment variables
	clientIDAttr := schema.Provider.Attributes["client_id"]
	if clientIDAttr != nil && clientIDAttr.Default != "env-client-id-67890" {
		t.Errorf("client_id default not resolved from environment: expected 'env-client-id-67890', got '%v'", clientIDAttr.Default)
	}

	// Test resource discovery with environment variables
	resources := provider_.Resources(ctx)
	expectedResourceCount := 12 // From UMBRELLA_RESOURCE_COUNT env var
	if len(resources) != expectedResourceCount {
		t.Logf("Expected %d resources from env config, got %d", expectedResourceCount, len(resources))
	}

	t.Log("Environment-heavy configuration scenario validation completed")
}

// Helper functions (same as other test files)
func createTempConfigFromString(t *testing.T, configContent string) string {
	tempFile, err := os.CreateTemp("", "real-world-config-*.yaml")
	if err != nil {
		t.Fatalf("Failed to create temp config file: %v", err)
	}

	_, err = tempFile.WriteString(configContent)
	if err != nil {
		t.Fatalf("Failed to write temp config: %v", err)
	}

	tempFile.Close()
	return tempFile.Name()
}

func newMockProviderData(data map[string]interface{}) provider.ProviderData {
	return &mockProviderData{data: data}
}

type mockProviderData struct {
	data map[string]interface{}
}

func (m *mockProviderData) Get(key string) interface{} {
	return m.data[key]
}

func (m *mockProviderData) GetString(key string) string {
	if val, ok := m.data[key].(string); ok {
		return val
	}
	return ""
}

func (m *mockProviderData) GetBool(key string) bool {
	if val, ok := m.data[key].(bool); ok {
		return val
	}
	return false
}

func (m *mockProviderData) GetInt(key string) int {
	if val, ok := m.data[key].(int); ok {
		return val
	}
	return 0
}

func (m *mockProviderData) Has(key string) bool {
	_, exists := m.data[key]
	return exists
}

func (m *mockProviderData) Set(key string, value interface{}) {
	if m.data == nil {
		m.data = make(map[string]interface{})
	}
	m.data[key] = value
}

func (m *mockProviderData) Keys() []string {
	keys := make([]string, 0, len(m.data))
	for key := range m.data {
		keys = append(keys, key)
	}
	return keys
}

// testComplexEnterpriseSetup tests a realistic enterprise configuration
func testComplexEnterpriseSetup(t *testing.T, ctx context.Context) {
	// Enterprise environment setup
	enterpriseVars := map[string]string{
		"ENTERPRISE_CLIENT_ID":       "enterprise-client-abc123def456",
		"ENTERPRISE_CLIENT_SECRET":   "enterprise-secret-789ghi012jkl",
		"ENTERPRISE_ORG_ID":         "org-enterprise-001",
		"ENTERPRISE_ENVIRONMENT":    "production",
		"ENTERPRISE_REGION":         "us-east-1",
		"ENTERPRISE_COMPLIANCE":     "sox,hipaa,gdpr",
		"ENTERPRISE_AUDIT_ENABLED":  "true",
		"ENTERPRISE_ENCRYPTION_KEY": "enterprise-encryption-key-345",
	}

	for key, value := range enterpriseVars {
		os.Setenv(key, value)
	}
	defer func() {
		for key := range enterpriseVars {
			os.Unsetenv(key)
		}
	}()

	enterpriseConfig := `
provider:
  metadata:
    name: "umbrella-enterprise"
    version: "2.5.0"
    description: "Enterprise Umbrella Configuration with Compliance and Security"
    tags: ["enterprise", "production", "compliance"]

  apis:
    primary:
      base_url: "https://api-${ENTERPRISE_REGION}.umbrella.enterprise.com"
      timeout: 90s
      max_retries: 5
      retry_delay: 5s
      circuit_breaker:
        enabled: true
        failure_threshold: 10
        recovery_timeout: 60s
      default_headers:
        Accept: "application/json"
        Content-Type: "application/json"
        X-Enterprise-Region: "${ENTERPRISE_REGION}"
        X-Compliance-Requirements: "${ENTERPRISE_COMPLIANCE}"

    audit:
      base_url: "https://audit-${ENTERPRISE_REGION}.umbrella.enterprise.com"
      timeout: 120s
      max_retries: 3
      retry_delay: 10s

    backup:
      base_url: "https://backup-${ENTERPRISE_REGION}.umbrella.enterprise.com"
      timeout: 180s
      max_retries: 2
      retry_delay: 30s

  authentication:
    providers:
      enterprise_oauth2:
        type: oauth2_client_credentials
        api_ref: primary
        config:
          token_url: "https://auth-${ENTERPRISE_REGION}.umbrella.enterprise.com/oauth/v2/token"
          scopes: ["enterprise:read", "enterprise:write", "enterprise:admin", "audit:read", "backup:read"]
          timeout: 30s
          refresh_buffer: 1800s
          encryption_key: "${ENTERPRISE_ENCRYPTION_KEY}"

      audit_oauth2:
        type: oauth2_client_credentials
        api_ref: audit
        config:
          token_url: "https://auth-${ENTERPRISE_REGION}.umbrella.enterprise.com/oauth/v2/token"
          scopes: ["audit:read", "audit:write"]
          timeout: 45s
          refresh_buffer: 3600s

      backup_oauth2:
        type: oauth2_client_credentials
        api_ref: backup
        config:
          token_url: "https://auth-${ENTERPRISE_REGION}.umbrella.enterprise.com/oauth/v2/token"
          scopes: ["backup:read"]
          timeout: 60s
          refresh_buffer: 7200s

    defaults:
      primary: enterprise_oauth2
      audit: audit_oauth2
      backup: backup_oauth2

  provider_schema:
    attributes:
      client_id:
        type: string
        required: true
        sensitive: true
        description: "Enterprise OAuth2 Client ID"
        default: "${ENTERPRISE_CLIENT_ID}"
        validation:
          min_length: 20
          max_length: 100
          pattern: "^enterprise-client-[a-zA-Z0-9]+$"

      client_secret:
        type: string
        required: true
        sensitive: true
        description: "Enterprise OAuth2 Client Secret"
        default: "${ENTERPRISE_CLIENT_SECRET}"
        validation:
          min_length: 30
          max_length: 200
          pattern: "^enterprise-secret-[a-zA-Z0-9]+$"

      org_id:
        type: string
        required: true
        description: "Enterprise Organization ID"
        default: "${ENTERPRISE_ORG_ID}"
        validation:
          pattern: "^org-enterprise-[0-9]+$"

      environment:
        type: string
        required: true
        description: "Enterprise deployment environment"
        default: "${ENTERPRISE_ENVIRONMENT}"
        validation:
          allowed_values: ["development", "staging", "production"]

      region:
        type: string
        required: true
        description: "Enterprise deployment region"
        default: "${ENTERPRISE_REGION}"
        validation:
          allowed_values: ["us-east-1", "us-west-1", "eu-west-1", "ap-southeast-1"]

      compliance_requirements:
        type: list
        element_type: string
        optional: true
        description: "Compliance requirements for enterprise deployment"
        default: [${ENTERPRISE_COMPLIANCE}]
        validation:
          allowed_values: ["sox", "hipaa", "gdpr", "pci", "iso27001"]

      audit_enabled:
        type: bool
        optional: true
        description: "Enable comprehensive audit logging"
        default: ${ENTERPRISE_AUDIT_ENABLED}

      encryption_at_rest:
        type: bool
        optional: true
        description: "Enable encryption at rest for all data"
        default: true

      encryption_in_transit:
        type: bool
        optional: true
        description: "Enforce encryption in transit"
        default: true

      backup_enabled:
        type: bool
        optional: true
        description: "Enable automated backup"
        default: true

      disaster_recovery_enabled:
        type: bool
        optional: true
        description: "Enable disaster recovery features"
        default: true

      high_availability_mode:
        type: bool
        optional: true
        description: "Enable high availability mode"
        default: true

      monitoring_level:
        type: string
        optional: true
        description: "Enterprise monitoring level"
        default: "comprehensive"
        validation:
          allowed_values: ["basic", "standard", "comprehensive", "enterprise"]

      sla_tier:
        type: string
        optional: true
        description: "Service Level Agreement tier"
        default: "enterprise"
        validation:
          allowed_values: ["standard", "premium", "enterprise"]

  resources:
    discovery:
      method: explicit
      resources:
        # Core enterprise resources
        - name: enterprise_policy
          type: umbrella_enterprise_policy
          api_ref: primary
        - name: enterprise_rule
          type: umbrella_enterprise_rule
          api_ref: primary
        - name: enterprise_user_group
          type: umbrella_enterprise_user_group
          api_ref: primary
        - name: enterprise_device_group
          type: umbrella_enterprise_device_group
          api_ref: primary
        - name: enterprise_network
          type: umbrella_enterprise_network
          api_ref: primary

        # Compliance and audit resources
        - name: audit_log
          type: umbrella_audit_log
          api_ref: audit
        - name: compliance_report
          type: umbrella_compliance_report
          api_ref: audit
        - name: security_event
          type: umbrella_security_event
          api_ref: audit

        # Backup and recovery resources
        - name: backup_policy
          type: umbrella_backup_policy
          api_ref: backup
        - name: recovery_point
          type: umbrella_recovery_point
          api_ref: backup

  middleware:
    request:
      - type: enterprise_logging
        config:
          level: info
          audit_enabled: ${ENTERPRISE_AUDIT_ENABLED}
          include_sensitive_data: false
          compliance_logging: true
      - type: enterprise_retry
        config:
          max_attempts: 5
          backoff: exponential
          jitter: true
      - type: enterprise_encryption
        config:
          enabled: true
          algorithm: "AES-256-GCM"
          key_rotation_interval: "24h"
      - type: enterprise_rate_limit
        config:
          requests_per_second: 50
          burst: 100
          per_client_limit: true

    response:
      - type: enterprise_audit
        config:
          enabled: ${ENTERPRISE_AUDIT_ENABLED}
          log_all_responses: true
          include_performance_metrics: true
      - type: enterprise_validation
        config:
          enabled: true
          strict_mode: true
          compliance_validation: true
      - type: enterprise_metrics
        config:
          enabled: true
          detailed_metrics: true
          compliance_metrics: true

  extensions:
    compliance:
      sox:
        enabled: "${{ contains .ENTERPRISE_COMPLIANCE 'sox' }}"
        audit_retention: "7y"
        data_classification: "confidential"
      hipaa:
        enabled: "${{ contains .ENTERPRISE_COMPLIANCE 'hipaa' }}"
        phi_detection: true
        encryption_required: true
      gdpr:
        enabled: "${{ contains .ENTERPRISE_COMPLIANCE 'gdpr' }}"
        data_retention: "6y"
        right_to_deletion: true

    security:
      threat_detection:
        enabled: true
        sensitivity: "high"
        alert_threshold: "medium"
      vulnerability_scanning:
        enabled: true
        schedule: "daily"
        auto_remediation: false
      access_control:
        rbac_enabled: true
        mfa_required: true
        session_timeout: "8h"

    disaster_recovery:
      enabled: true
      backup_frequency: "1h"
      cross_region_replication: true
      recovery_time_objective: "15m"
      recovery_point_objective: "5m"

    monitoring:
      health_checks:
        - api_ref: primary
          endpoint: "/health/enterprise"
          interval: 30s
          timeout: 10s
        - api_ref: audit
          endpoint: "/health"
          interval: 60s
          timeout: 15s
        - api_ref: backup
          endpoint: "/status"
          interval: 300s
          timeout: 30s

      alerting:
        enabled: true
        channels: ["email", "slack", "pagerduty"]
        escalation_policy: "enterprise"

    performance:
      caching:
        enabled: true
        ttl: "5m"
        max_size: "1GB"
      connection_pooling:
        enabled: true
        max_connections: 100
        idle_timeout: "10m"
      compression:
        enabled: true
        algorithm: "gzip"
        min_size: "1KB"
`

	configFile := createTempConfigFromString(t, enterpriseConfig)
	defer os.Remove(configFile)

	// Test enterprise configuration loading
	config, err := provider.LoadEnhancedProviderConfig(configFile)
	if err != nil {
		t.Fatalf("Failed to load enterprise config: %v", err)
	}

	// Validate enterprise configuration structure
	if config.GetEffectiveName() != "umbrella-enterprise" {
		t.Errorf("Expected enterprise provider name, got '%s'", config.GetEffectiveName())
	}

	if len(config.APIs) != 3 {
		t.Errorf("Expected 3 enterprise APIs, got %d", len(config.APIs))
	}

	if len(config.Authentication.Providers) != 3 {
		t.Errorf("Expected 3 enterprise auth providers, got %d", len(config.Authentication.Providers))
	}

	// Test enterprise provider creation
	providerData := newMockProviderData(map[string]interface{}{
		"client_id":                   enterpriseVars["ENTERPRISE_CLIENT_ID"],
		"client_secret":               enterpriseVars["ENTERPRISE_CLIENT_SECRET"],
		"org_id":                     enterpriseVars["ENTERPRISE_ORG_ID"],
		"environment":                "production",
		"region":                     "us-east-1",
		"compliance_requirements":     []string{"sox", "hipaa", "gdpr"},
		"audit_enabled":              true,
		"encryption_at_rest":         true,
		"encryption_in_transit":      true,
		"backup_enabled":             true,
		"disaster_recovery_enabled":  true,
		"high_availability_mode":     true,
		"monitoring_level":           "comprehensive",
		"sla_tier":                  "enterprise",
	})

	provider_, err := provider.NewWithEnhancedConfig(config, providerData)
	if err != nil {
		t.Fatalf("Failed to create enterprise provider: %v", err)
	}

	// Test enterprise schema
	schema, err := provider_.GetProviderSchema()
	if err != nil {
		t.Fatalf("Failed to get enterprise provider schema: %v", err)
	}

	// Validate enterprise-specific attributes
	enterpriseAttrs := []string{
		"client_id", "client_secret", "org_id", "environment", "region",
		"compliance_requirements", "audit_enabled", "encryption_at_rest",
		"disaster_recovery_enabled", "monitoring_level", "sla_tier",
	}

	for _, attr := range enterpriseAttrs {
		if _, exists := schema.Provider.Attributes[attr]; !exists {
			t.Errorf("Enterprise attribute '%s' missing from schema", attr)
		}
	}

	// Test resource discovery
	resources := provider_.Resources(ctx)
	t.Logf("Enterprise setup registered %d resources", len(resources))

	// Validate critical enterprise resources are available
	enterpriseResources := []string{"umbrella_enterprise_policy", "umbrella_audit_log", "umbrella_backup_policy"}
	for _, expectedResource := range enterpriseResources {
		found := false
		for resourceType := range resources {
			if resourceType == expectedResource {
				found = true
				break
			}
		}
		if !found {
			t.Logf("Expected enterprise resource '%s' not found", expectedResource)
		}
	}

	t.Log("Complex enterprise setup scenario validation completed")
}

// testMixedResourceSources tests mixed resource discovery methods
func testMixedResourceSources(t *testing.T, ctx context.Context) {
	// Create temporary directory with resource files
	tempResourceDir := t.TempDir()

	// Create some resource files
	for i := 1; i <= 3; i++ {
		resourceContent := `
resource:
  name: "dynamic_resource_%d"
  type: "umbrella_dynamic_resource"
  endpoint: "/dynamic/resource/%d"
  operations:
    read:
      method: GET
      path: "/{id}"
    create:
      method: POST
      path: ""
    update:
      method: PUT
      path: "/{id}"
    delete:
      method: DELETE
      path: "/{id}"
`
		resourceFile := fmt.Sprintf("%s/dynamic_resource_%d.yaml", tempResourceDir, i)
		err := os.WriteFile(resourceFile, []byte(fmt.Sprintf(resourceContent, i, i)), 0644)
		if err != nil {
			t.Fatalf("Failed to create dynamic resource file: %v", err)
		}
	}

	mixedResourceConfig := fmt.Sprintf(`
provider:
  metadata:
    name: "umbrella-mixed-resources"
    version: "2.0.0"
    description: "Mixed Resource Sources Configuration"

  apis:
    primary:
      base_url: "https://api.mixed-resources.com"
      timeout: 60s

  authentication:
    providers:
      oauth2_mixed:
        type: oauth2_client_credentials
        api_ref: primary
        config:
          token_url: "/oauth/token"
          scopes: ["read", "write"]

    defaults:
      primary: oauth2_mixed

  provider_schema:
    attributes:
      client_id:
        type: string
        required: true
        default: "mixed-client-id"
      client_secret:
        type: string
        required: true
        default: "mixed-client-secret"

  # Mixed resource discovery combining multiple methods
  resources:
    # Explicit resources
    explicit_resources:
      - name: explicit_policy
        type: umbrella_explicit_policy
      - name: explicit_rule
        type: umbrella_explicit_rule

    # Directory-based resources
    directory_discovery:
      method: directory
      path: "%s"
      pattern: "*.yaml"

    # Pattern-based resources
    pattern_resources:
      method: glob
      pattern: "umbrella_*_resource"
      exclude_patterns: ["*_test_*", "*_deprecated_*"]

    # Combined discovery method
    discovery:
      method: combined
      sources:
        - type: explicit
          resources:
            - name: combined_policy
              type: umbrella_combined_policy
            - name: combined_destination
              type: umbrella_combined_destination
        - type: directory
          path: "%s"
          pattern: "dynamic_*.yaml"
        - type: pattern
          pattern: "umbrella_mixed_*"

  middleware:
    request:
      - type: logging
        config:
          level: info
          log_resources: true
      - type: resource_validation
        config:
          validate_on_discovery: true

    response:
      - type: resource_metrics
        config:
          track_resource_usage: true
`, tempResourceDir, tempResourceDir)

	configFile := createTempConfigFromString(t, mixedResourceConfig)
	defer os.Remove(configFile)

	// Test mixed resource configuration loading
	config, err := provider.LoadEnhancedProviderConfig(configFile)
	if err != nil {
		t.Fatalf("Failed to load mixed resource config: %v", err)
	}

	// Test provider creation
	providerData := newMockProviderData(map[string]interface{}{
		"client_id":     "mixed-client-id",
		"client_secret": "mixed-client-secret",
	})

	provider_, err := provider.NewWithEnhancedConfig(config, providerData)
	if err != nil {
		t.Fatalf("Failed to create mixed resource provider: %v", err)
	}

	// Test resource discovery from mixed sources
	resources := provider_.Resources(ctx)
	t.Logf("Mixed resource sources registered %d resources", len(resources))

	// Validate different types of resources were discovered
	expectedResourceTypes := []string{
		"umbrella_explicit_policy",    // From explicit
		"umbrella_explicit_rule",      // From explicit
		"umbrella_combined_policy",    // From combined explicit
		"umbrella_dynamic_resource",   // From directory discovery
	}

	discoveredTypes := make([]string, 0, len(resources))
	for resourceType := range resources {
		discoveredTypes = append(discoveredTypes, resourceType)
	}

	t.Logf("Discovered resource types: %v", discoveredTypes)

	for _, expectedType := range expectedResourceTypes {
		found := false
		for _, discoveredType := range discoveredTypes {
			if strings.Contains(discoveredType, strings.Replace(expectedType, "umbrella_", "", 1)) {
				found = true
				break
			}
		}
		if !found {
			t.Logf("Expected resource type '%s' pattern not found in discovered resources", expectedType)
		}
	}

	t.Log("Mixed resource sources scenario validation completed")
}

// testDisasterRecoverySetup tests disaster recovery configuration
func testDisasterRecoverySetup(t *testing.T, ctx context.Context) {
	drVars := map[string]string{
		"DR_PRIMARY_REGION":       "us-east-1",
		"DR_SECONDARY_REGION":     "us-west-2",
		"DR_CLIENT_ID":           "dr-client-id-789",
		"DR_CLIENT_SECRET":       "dr-client-secret-abc",
		"DR_ORG_ID":             "org-dr-001",
		"DR_FAILOVER_ENABLED":    "true",
		"DR_BACKUP_INTERVAL":     "300",
		"DR_HEALTH_CHECK_FREQ":   "30",
	}

	for key, value := range drVars {
		os.Setenv(key, value)
	}
	defer func() {
		for key := range drVars {
			os.Unsetenv(key)
		}
	}()

	drConfig := `
provider:
  metadata:
    name: "umbrella-disaster-recovery"
    version: "2.0.0"
    description: "Disaster Recovery Configuration with Failover"

  apis:
    primary:
      base_url: "https://api-${DR_PRIMARY_REGION}.umbrella.com"
      timeout: 45s
      max_retries: 3
      health_check:
        endpoint: "/health"
        interval: "${DR_HEALTH_CHECK_FREQ}s"
        timeout: 10s

    secondary:
      base_url: "https://api-${DR_SECONDARY_REGION}.umbrella.com"
      timeout: 60s
      max_retries: 5
      health_check:
        endpoint: "/health"
        interval: "${DR_HEALTH_CHECK_FREQ}s"
        timeout: 15s

    backup:
      base_url: "https://backup.umbrella.com"
      timeout: 120s
      max_retries: 2

  authentication:
    providers:
      primary_auth:
        type: oauth2_client_credentials
        api_ref: primary
        config:
          token_url: "https://auth-${DR_PRIMARY_REGION}.umbrella.com/oauth/token"
          scopes: ["read", "write", "admin"]

      secondary_auth:
        type: oauth2_client_credentials
        api_ref: secondary
        config:
          token_url: "https://auth-${DR_SECONDARY_REGION}.umbrella.com/oauth/token"
          scopes: ["read", "write", "admin"]

      backup_auth:
        type: oauth2_client_credentials
        api_ref: backup
        config:
          token_url: "https://backup-auth.umbrella.com/oauth/token"
          scopes: ["backup:read", "backup:write"]

    defaults:
      primary: primary_auth
      secondary: secondary_auth
      backup: backup_auth

    failover:
      enabled: ${DR_FAILOVER_ENABLED}
      strategy: "round_robin"
      health_check_required: true
      failback_delay: "300s"
      circuit_breaker:
        failure_threshold: 5
        recovery_timeout: "60s"

  provider_schema:
    attributes:
      client_id:
        type: string
        required: true
        sensitive: true
        default: "${DR_CLIENT_ID}"
      client_secret:
        type: string
        required: true
        sensitive: true
        default: "${DR_CLIENT_SECRET}"
      org_id:
        type: string
        required: true
        default: "${DR_ORG_ID}"
      primary_region:
        type: string
        required: true
        default: "${DR_PRIMARY_REGION}"
      secondary_region:
        type: string
        required: true
        default: "${DR_SECONDARY_REGION}"
      failover_enabled:
        type: bool
        optional: true
        default: ${DR_FAILOVER_ENABLED}
      backup_interval_seconds:
        type: number
        optional: true
        default: ${DR_BACKUP_INTERVAL}
      health_check_frequency:
        type: number
        optional: true
        default: ${DR_HEALTH_CHECK_FREQ}
      auto_recovery:
        type: bool
        optional: true
        default: true
      cross_region_sync:
        type: bool
        optional: true
        default: true

  resources:
    discovery:
      method: explicit
      resources:
        - name: dr_policy
          type: umbrella_dr_policy
          api_refs: ["primary", "secondary"]
        - name: backup_schedule
          type: umbrella_backup_schedule
          api_ref: backup
        - name: failover_rule
          type: umbrella_failover_rule
          api_refs: ["primary", "secondary"]

  middleware:
    request:
      - type: disaster_recovery
        config:
          enabled: ${DR_FAILOVER_ENABLED}
          primary_api: primary
          secondary_api: secondary
          failover_timeout: 30s
      - type: backup_logging
        config:
          enabled: true
          backup_api: backup
          log_interval: "${DR_BACKUP_INTERVAL}s"

    response:
      - type: health_monitoring
        config:
          enabled: true
          apis: ["primary", "secondary", "backup"]
          alert_on_failure: true

  extensions:
    disaster_recovery:
      enabled: ${DR_FAILOVER_ENABLED}
      primary_region: "${DR_PRIMARY_REGION}"
      secondary_region: "${DR_SECONDARY_REGION}"
      backup_configuration:
        enabled: true
        interval: "${DR_BACKUP_INTERVAL}s"
        retention: "30d"
        cross_region: true
      monitoring:
        health_checks: true
        performance_metrics: true
        availability_tracking: true
      alerting:
        enabled: true
        channels: ["email", "webhook"]
        escalation: true
`

	configFile := createTempConfigFromString(t, drConfig)
	defer os.Remove(configFile)

	// Test DR configuration loading
	config, err := provider.LoadEnhancedProviderConfig(configFile)
	if err != nil {
		t.Fatalf("Failed to load DR config: %v", err)
	}

	// Validate DR configuration
	if len(config.APIs) != 3 {
		t.Errorf("Expected 3 DR APIs, got %d", len(config.APIs))
	}

	// Test provider creation
	providerData := newMockProviderData(map[string]interface{}{
		"client_id":               drVars["DR_CLIENT_ID"],
		"client_secret":           drVars["DR_CLIENT_SECRET"],
		"org_id":                 drVars["DR_ORG_ID"],
		"primary_region":         "us-east-1",
		"secondary_region":       "us-west-2",
		"failover_enabled":       true,
		"backup_interval_seconds": 300,
		"health_check_frequency":  30,
		"auto_recovery":          true,
		"cross_region_sync":      true,
	})

	provider_, err := provider.NewWithEnhancedConfig(config, providerData)
	if err != nil {
		t.Fatalf("Failed to create DR provider: %v", err)
	}

	// Test schema
	schema, err := provider_.GetProviderSchema()
	if err != nil {
		t.Fatalf("Failed to get DR provider schema: %v", err)
	}

	// Validate DR-specific attributes
	drAttrs := []string{
		"primary_region", "secondary_region", "failover_enabled",
		"backup_interval_seconds", "auto_recovery", "cross_region_sync",
	}

	for _, attr := range drAttrs {
		if _, exists := schema.Provider.Attributes[attr]; !exists {
			t.Errorf("DR attribute '%s' missing from schema", attr)
		}
	}

	// Test resource discovery
	resources := provider_.Resources(ctx)
	t.Logf("DR setup registered %d resources", len(resources))

	t.Log("Disaster recovery setup scenario validation completed")
}

// testDevelopmentVsProduction tests different configurations for dev vs prod
func testDevelopmentVsProduction(t *testing.T, ctx context.Context) {
	// Development configuration
	devConfig := `
provider:
  metadata:
    name: "umbrella-development"
    version: "2.0.0-dev"
    description: "Development Environment Configuration"

  apis:
    primary:
      base_url: "https://api-dev.umbrella.com"
      timeout: 30s
      max_retries: 1
      debug_mode: true

  authentication:
    providers:
      dev_auth:
        type: oauth2_client_credentials
        api_ref: primary
        config:
          token_url: "/oauth/token"
          scopes: ["dev:read", "dev:write"]
          timeout: 10s

    defaults:
      primary: dev_auth

  provider_schema:
    attributes:
      client_id:
        type: string
        required: true
        default: "dev-client-id"
      client_secret:
        type: string
        required: true
        default: "dev-client-secret"
      debug_enabled:
        type: bool
        optional: true
        default: true
      log_level:
        type: string
        optional: true
        default: "debug"

  middleware:
    request:
      - type: development_logging
        config:
          level: debug
          verbose: true
    response:
      - type: development_debugging
        config:
          include_stack_traces: true
`

	// Production configuration
	prodConfig := `
provider:
  metadata:
    name: "umbrella-production"
    version: "2.0.0"
    description: "Production Environment Configuration"

  apis:
    primary:
      base_url: "https://api.umbrella.com"
      timeout: 60s
      max_retries: 5
      circuit_breaker:
        enabled: true
        failure_threshold: 10

  authentication:
    providers:
      prod_auth:
        type: oauth2_client_credentials
        api_ref: primary
        config:
          token_url: "/oauth/v2/token"
          scopes: ["policy:read", "policy:write", "admin:read"]
          timeout: 30s
          refresh_buffer: 600s

    defaults:
      primary: prod_auth

  provider_schema:
    attributes:
      client_id:
        type: string
        required: true
        default: "prod-client-id"
      client_secret:
        type: string
        required: true
        default: "prod-client-secret"
      debug_enabled:
        type: bool
        optional: true
        default: false
      log_level:
        type: string
        optional: true
        default: "info"
      monitoring_enabled:
        type: bool
        optional: true
        default: true

  middleware:
    request:
      - type: production_logging
        config:
          level: info
          audit_enabled: true
      - type: production_retry
        config:
          max_attempts: 5
          backoff: exponential
    response:
      - type: production_monitoring
        config:
          metrics_enabled: true
          alerting_enabled: true
`

	// Test development configuration
	devConfigFile := createTempConfigFromString(t, devConfig)
	defer os.Remove(devConfigFile)

	devLoadedConfig, err := provider.LoadEnhancedProviderConfig(devConfigFile)
	if err != nil {
		t.Fatalf("Failed to load dev config: %v", err)
	}

	devProviderData := newMockProviderData(map[string]interface{}{
		"client_id":      "dev-client-id",
		"client_secret":  "dev-client-secret",
		"debug_enabled":  true,
		"log_level":      "debug",
	})

	devProvider, err := provider.NewWithEnhancedConfig(devLoadedConfig, devProviderData)
	if err != nil {
		t.Fatalf("Failed to create dev provider: %v", err)
	}

	// Test production configuration
	prodConfigFile := createTempConfigFromString(t, prodConfig)
	defer os.Remove(prodConfigFile)

	prodLoadedConfig, err := provider.LoadEnhancedProviderConfig(prodConfigFile)
	if err != nil {
		t.Fatalf("Failed to load prod config: %v", err)
	}

	prodProviderData := newMockProviderData(map[string]interface{}{
		"client_id":          "prod-client-id",
		"client_secret":      "prod-client-secret",
		"debug_enabled":      false,
		"log_level":          "info",
		"monitoring_enabled": true,
	})

	prodProvider, err := provider.NewWithEnhancedConfig(prodLoadedConfig, prodProviderData)
	if err != nil {
		t.Fatalf("Failed to create prod provider: %v", err)
	}

	// Compare configurations
	devSchema, err := devProvider.GetProviderSchema()
	if err != nil {
		t.Fatalf("Failed to get dev schema: %v", err)
	}

	prodSchema, err := prodProvider.GetProviderSchema()
	if err != nil {
		t.Fatalf("Failed to get prod schema: %v", err)
	}

	// Validate differences
	devDebugAttr := devSchema.Provider.Attributes["debug_enabled"]
	prodDebugAttr := prodSchema.Provider.Attributes["debug_enabled"]

	if devDebugAttr.Default != true || prodDebugAttr.Default != false {
		t.Errorf("Debug settings differ as expected between dev and prod")
	}

	// Validate common attributes exist in both
	commonAttrs := []string{"client_id", "client_secret", "log_level"}
	for _, attr := range commonAttrs {
		if _, devExists := devSchema.Provider.Attributes[attr]; !devExists {
			t.Errorf("Common attribute '%s' missing from dev schema", attr)
		}
		if _, prodExists := prodSchema.Provider.Attributes[attr]; !prodExists {
			t.Errorf("Common attribute '%s' missing from prod schema", attr)
		}
	}

	t.Log("Development vs Production configuration validation completed")
}

// testMicroservicesArchitecture tests microservices-style configuration
func testMicroservicesArchitecture(t *testing.T, ctx context.Context) {
	microservicesConfig := `
provider:
  metadata:
    name: "umbrella-microservices"
    version: "2.0.0"
    description: "Microservices Architecture Configuration"

  apis:
    auth_service:
      base_url: "https://auth-service.umbrella.internal"
      timeout: 15s
      service_discovery:
        enabled: true
        registry: "consul"

    policy_service:
      base_url: "https://policy-service.umbrella.internal"
      timeout: 30s
      load_balancer:
        algorithm: "round_robin"
        health_check: true

    reporting_service:
      base_url: "https://reporting-service.umbrella.internal"
      timeout: 60s
      circuit_breaker:
        enabled: true
        failure_threshold: 5

    user_service:
      base_url: "https://user-service.umbrella.internal"
      timeout: 20s

    notification_service:
      base_url: "https://notification-service.umbrella.internal"
      timeout: 10s

  authentication:
    providers:
      service_auth:
        type: oauth2_client_credentials
        api_ref: auth_service
        config:
          token_url: "/v1/oauth/token"
          scopes: ["service:read", "service:write"]

    defaults:
      auth_service: service_auth
      policy_service: service_auth
      reporting_service: service_auth
      user_service: service_auth
      notification_service: service_auth

  provider_schema:
    attributes:
      service_client_id:
        type: string
        required: true
        default

: "microservices-client-id"
      service_client_secret:
        type: string
        required: true
        sensitive: true
        default: "microservices-client-secret"
      service_registry:
        type: string
        optional: true
        default: "consul"
        validation:
          allowed_values: ["consul", "etcd", "kubernetes"]
      load_balancer_enabled:
        type: bool
        optional: true
        default: true
      circuit_breaker_enabled:
        type: bool
        optional: true
        default: true
      distributed_tracing:
        type: bool
        optional: true
        default: true

  resources:
    discovery:
      method: service_discovery
      registry: "consul"
      services:
        - name: policy_service
          resources: ["policy", "rule", "exception"]
        - name: user_service
          resources: ["user", "group", "role"]
        - name: reporting_service
          resources: ["report", "dashboard", "alert"]

  middleware:
    request:
      - type: service_mesh
        config:
          enabled: true
          tracing: true
          metrics: true
      - type: load_balancing
        config:
          algorithm: "round_robin"
          health_check: true
    response:
      - type: distributed_tracing
        config:
          enabled: true
          trace_id_header: "X-Trace-ID"
      - type: service_monitoring
        config:
          enabled: true
          service_map: true
`

	configFile := createTempConfigFromString(t, microservicesConfig)
	defer os.Remove(configFile)

	// Test microservices configuration
	config, err := provider.LoadEnhancedProviderConfig(configFile)
	if err != nil {
		t.Fatalf("Failed to load microservices config: %v", err)
	}

	// Validate microservices structure
	expectedServices := []string{"auth_service", "policy_service", "reporting_service", "user_service", "notification_service"}
	if len(config.APIs) != len(expectedServices) {
		t.Errorf("Expected %d microservices, got %d", len(expectedServices), len(config.APIs))
	}

	// Test provider creation
	providerData := newMockProviderData(map[string]interface{}{
		"service_client_id":       "microservices-client-id",
		"service_client_secret":   "microservices-client-secret",
		"service_registry":        "consul",
		"load_balancer_enabled":   true,
		"circuit_breaker_enabled": true,
		"distributed_tracing":     true,
	})

	provider_, err := provider.NewWithEnhancedConfig(config, providerData)
	if err != nil {
		t.Fatalf("Failed to create microservices provider: %v", err)
	}

	// Test resource discovery
	resources := provider_.Resources(ctx)
	t.Logf("Microservices architecture registered %d resources", len(resources))

	t.Log("Microservices architecture scenario validation completed")
}

// testComplianceAndSecurity tests compliance and security focused configuration
func testComplianceAndSecurity(t *testing.T, ctx context.Context) {
	complianceVars := map[string]string{
		"COMPLIANCE_CLIENT_ID":     "compliance-client-secured-123",
		"COMPLIANCE_CLIENT_SECRET": "compliance-secret-encrypted-456",
		"COMPLIANCE_ORG_ID":        "org-compliance-001",
		"COMPLIANCE_ENVIRONMENT":   "production",
		"COMPLIANCE_AUDIT_LOG":     "enabled",
		"COMPLIANCE_ENCRYPTION":    "enabled",
		"COMPLIANCE_STANDARDS":     "sox,gdpr,hipaa,pci",
	}

	for key, value := range complianceVars {
		os.Setenv(key, value)
	}
	defer func() {
		for key := range complianceVars {
			os.Unsetenv(key)
		}
	}()

	complianceConfig := `
provider:
  metadata:
    name: "umbrella-compliance"
    version: "2.0.0"
    description: "Compliance and Security Focused Configuration"
    compliance_level: "enterprise"

  apis:
    primary:
      base_url: "https://secure-api.umbrella.com"
      timeout: 60s
      tls_config:
        min_version: "1.3"
        cipher_suites: ["TLS_AES_256_GCM_SHA384", "TLS_CHACHA20_POLY1305_SHA256"]
        certificate_validation: strict
      security_headers:
        X-Content-Type-Options: "nosniff"
        X-Frame-Options: "DENY"
        X-XSS-Protection: "1; mode=block"
        Strict-Transport-Security: "max-age=31536000; includeSubDomains"

  authentication:
    providers:
      secure_oauth2:
        type: oauth2_client_credentials
        api_ref: primary
        config:
          token_url: "https://secure-auth.umbrella.com/oauth/token"
          scopes: ["compliance:read", "compliance:write", "audit:read"]
          encryption:
            enabled: ${COMPLIANCE_ENCRYPTION}
            algorithm: "AES-256-GCM"
            key_rotation: "24h"
          security:
            require_pkce: true
            token_binding: true
            proof_key_length: 128

    defaults:
      primary: secure_oauth2

  provider_schema:
    attributes:
      client_id:
        type: string
        required: true
        sensitive: true
        description: "Secure Client ID"
        default: "${COMPLIANCE_CLIENT_ID}"
        validation:
          min_length: 20
          max_length: 100
          pattern: "^compliance-client-[a-zA-Z0-9-]+$"
        encryption:
          at_rest: true
          in_transit: true

      client_secret:
        type: string
        required: true
        sensitive: true
        description: "Secure Client Secret"
        default: "${COMPLIANCE_CLIENT_SECRET}"
        validation:
          min_length: 30
          max_length: 200
          pattern: "^compliance-secret-[a-zA-Z0-9-]+$"
        encryption:
          at_rest: true
          in_transit: true
          key_derivation: "PBKDF2"

      org_id:
        type: string
        required: true
        description: "Compliance Organization ID"
        default: "${COMPLIANCE_ORG_ID}"
        validation:
          pattern: "^org-compliance-[0-9]+$"

      environment:
        type: string
        required: true
        description: "Compliance environment"
        default: "${COMPLIANCE_ENVIRONMENT}"
        validation:
          allowed_values: ["development", "staging", "production"]

      compliance_standards:
        type: list
        element_type: string
        required: true
        description: "Applicable compliance standards"
        default: [${COMPLIANCE_STANDARDS}]
        validation:
          allowed_values: ["sox", "gdpr", "hipaa", "pci", "iso27001", "fips"]

      audit_logging:
        type: bool
        optional: true
        description: "Enable comprehensive audit logging"
        default: "${{ if eq .COMPLIANCE_AUDIT_LOG 'enabled' }}true{{ else }}false{{ end }}"

      data_classification:
        type: string
        optional: true
        description: "Data classification level"
        default: "confidential"
        validation:
          allowed_values: ["public", "internal", "confidential", "restricted"]

      encryption_at_rest:
        type: bool
        optional: true
        description: "Enable encryption at rest"
        default: "${{ if eq .COMPLIANCE_ENCRYPTION 'enabled' }}true{{ else }}false{{ end }}"

      encryption_in_transit:
        type: bool
        optional: true
        description: "Enforce encryption in transit"
        default: true

      access_logging:
        type: bool
        optional: true
        description: "Enable detailed access logging"
        default: true

      data_retention_days:
        type: number
        optional: true
        description: "Data retention period in days"
        default: 2555  # 7 years for SOX compliance
        validation:
          min: 1
          max: 3650

      anonymization_enabled:
        type: bool
        optional: true
        description: "Enable data anonymization for GDPR"
        default: true

      right_to_deletion:
        type: bool
        optional: true
        description: "Support right to deletion (GDPR)"
        default: true

  resources:
    discovery:
      method: explicit
      resources:
        - name: compliance_policy
          type: umbrella_compliance_policy
          classification: "confidential"
        - name: audit_log
          type: umbrella_audit_log
          classification: "restricted"
        - name: data_subject
          type: umbrella_data_subject
          classification: "restricted"
        - name: consent_record
          type: umbrella_consent_record
          classification: "confidential"

  middleware:
    request:
      - type: compliance_logging
        config:
          level: "comprehensive"
          include_pii_detection: true
          anonymize_sensitive_data: true
          audit_trail: true
      - type: data_classification
        config:
          enabled: true
          auto_classify: true
          enforce_policies: true
      - type: encryption
        config:
          enabled: ${COMPLIANCE_ENCRYPTION}
          algorithm: "AES-256-GCM"
          key_management: "hsm"
      - type: access_control
        config:
          rbac_enabled: true
          attribute_based_access: true
          principle_of_least_privilege: true

    response:
      - type: compliance_validation
        config:
          enabled: true
          validate_data_retention: true
          check_consent: true
          anonymization_rules: true
      - type: audit_response
        config:
          enabled: true
          log_all_responses: true
          include_data_flow: true
      - type: data_loss_prevention
        config:
          enabled: true
          scan_responses: true
          block_sensitive_data: true

  extensions:
    compliance:
      sox:
        enabled: "${{ contains .COMPLIANCE_STANDARDS 'sox' }}"
        financial_controls: true
        audit_retention: "7y"
        automated_controls: true
        segregation_of_duties: true

      gdpr:
        enabled: "${{ contains .COMPLIANCE_STANDARDS 'gdpr' }}"
        lawful_basis_tracking: true
        consent_management: true
        data_portability: true
        breach_notification: true
        privacy_by_design: true

      hipaa:
        enabled: "${{ contains .COMPLIANCE_STANDARDS 'hipaa' }}"
        phi_detection: true
        access_controls: true
        audit_logging: true
        risk_assessments: true
        breach_procedures: true

      pci:
        enabled: "${{ contains .COMPLIANCE_STANDARDS 'pci' }}"
        cardholder_data_protection: true
        secure_transmission: true
        access_restrictions: true
        network_monitoring: true
        vulnerability_management: true

    security:
      threat_detection:
        enabled: true
        ml_based_detection: true
        behavioral_analysis: true
        real_time_monitoring: true

      vulnerability_management:
        enabled: true
        continuous_scanning: true
        auto_patching: false
        risk_scoring: true

      incident_response:
        enabled: true
        automated_response: true
        escalation_procedures: true
        forensic_logging: true

      data_governance:
        enabled: true
        data_catalog: true
        lineage_tracking: true
        quality_monitoring: true
        retention_policies: true

    monitoring:
      security_metrics:
        enabled: true
        threat_indicators: true
        compliance_score: true
        risk_assessment: true

      alerting:
        enabled: true
        security_events: true
        compliance_violations: true
        data_breaches: true
        channels: ["siem", "email", "webhook"]
`

	configFile := createTempConfigFromString(t, complianceConfig)
	defer os.Remove(configFile)

	// Test compliance configuration
	config, err := provider.LoadEnhancedProviderConfig(configFile)
	if err != nil {
		t.Fatalf("Failed to load compliance config: %v", err)
	}

	// Test provider creation
	providerData := newMockProviderData(map[string]interface{}{
		"client_id":             complianceVars["COMPLIANCE_CLIENT_ID"],
		"client_secret":         complianceVars["COMPLIANCE_CLIENT_SECRET"],
		"org_id":               complianceVars["COMPLIANCE_ORG_ID"],
		"environment":          "production",
		"compliance_standards": []string{"sox", "gdpr", "hipaa", "pci"},
		"audit_logging":        true,
		"data_classification":  "confidential",
		"encryption_at_rest":   true,
		"encryption_in_transit": true,
		"access_logging":       true,
		"data_retention_days":  2555,
		"anonymization_enabled": true,
		"right_to_deletion":    true,
	})

	provider_, err := provider.NewWithEnhancedConfig(config, providerData)
	if err != nil {
		t.Fatalf("Failed to create compliance provider: %v", err)
	}

	// Test schema
	schema, err := provider_.GetProviderSchema()
	if err != nil {
		t.Fatalf("Failed to get compliance provider schema: %v", err)
	}

	// Validate compliance attributes
	complianceAttrs := []string{
		"compliance_standards", "audit_logging", "data_classification",
		"encryption_at_rest", "right_to_deletion", "data_retention_days",
	}

	for _, attr := range complianceAttrs {
		if _, exists := schema.Provider.Attributes[attr]; !exists {
			t.Errorf("Compliance attribute '%s' missing from schema", attr)
		}
	}

	// Test resource discovery
	resources := provider_.Resources(ctx)
	t.Logf("Compliance setup registered %d resources", len(resources))

	t.Log("Compliance and security scenario validation completed")
}

// testMigrationScenario tests migration from legacy to enhanced configuration
func testMigrationScenario(t *testing.T, ctx context.Context) {
	// Phase 1: Legacy configuration
	legacyConfig := &provider.ProviderConfig{
		Name:        "umbrella",
		Version:     "1.5.0",
		Description: "Legacy Umbrella Provider",
		BaseURL:     "https://api.umbrella.com",
		Timeout:     "30s",
		AuthType:    "oauth2_client_credentials",
		DefaultHeaders: map[string]string{
			"Accept": "application/json",
		},
	}

	// Test legacy provider
	legacyProvider, err := provider.NewWithConfig(legacyConfig)
	if err != nil {
		t.Fatalf("Failed to create legacy provider: %v", err)
	}

	legacySchema, err := legacyProvider.GetProviderSchema()
	if err != nil {
		t.Fatalf("Failed to get legacy schema: %v", err)
	}

	legacyResources := legacyProvider.Resources(ctx)
	t.Logf("Legacy provider has %d resources", len(legacyResources))

	// Phase 2: Hybrid configuration (legacy + some enhanced features)
	hybridConfig := `
provider:
  # Legacy fields (backward compatibility)
  name: "umbrella"
  version: "1.5.0"
  base_url: "https://api.umbrella.com"
  timeout: "30s"
  auth_type: "oauth2_client_credentials"

  # Enhanced metadata
  metadata:
    name: "umbrella-enhanced"
    version: "2.0.0"
    description: "Hybrid configuration during migration"
    migration_phase: "hybrid"

  # Enhanced provider schema
  provider_schema:
    attributes:
      client_id:
        type: string
        required: true
        sensitive: true
        description: "OAuth2 Client ID"
        default: "hybrid-client-id"
      client_secret:
        type: string
        required: true
        sensitive: true
        description: "OAuth2 Client Secret"
        default: "hybrid-client-secret"
      org_id:
        type: string
        required: true
        description: "Organization ID"
        default: "hybrid-org-123"
      migration_mode:
        type: bool
        optional: true
        description: "Enable migration compatibility mode"
        default: true
`

	hybridConfigFile := createTempConfigFromString(t, hybridConfig)
	defer os.Remove(hybridConfigFile)

	// Test hybrid configuration
	hybridLoadedConfig, err := provider.LoadProviderConfig(hybridConfigFile)
	if err != nil {
		t.Fatalf("Failed to load hybrid config: %v", err)
	}

	// Verify hybrid config uses enhanced name when available
	if !hybridLoadedConfig.IsEnhanced() {
		t.Error("Hybrid config should be detected as enhanced")
	}

	hybridProviderData := newMockProviderData(map[string]interface{}{
		"client_id":      "hybrid-client-id",
		"client_secret":  "hybrid-client-secret",
		"org_id":         "hybrid-org-123",
		"migration_mode": true,
	})

	hybridProvider, err := provider.NewWithEnhancedConfig(hybridLoadedConfig, hybridProviderData)
	if err != nil {
		t.Fatalf("Failed to create hybrid provider: %v", err)
	}

	hybridSchema, err := hybridProvider.GetProviderSchema()
	if err != nil {
		t.Fatalf("Failed to get hybrid schema: %v", err)
	}

	hybridResources := hybridProvider.Resources(ctx)
	t.Logf("Hybrid provider has %d resources", len(hybridResources))

	// Phase 3: Fully enhanced configuration
	enhancedConfig := `
provider:
  metadata:
    name: "umbrella-enhanced"
    version: "2.0.0"
    description: "Fully Enhanced Umbrella Provider"
    migration_phase: "complete"

  apis:
    primary:
      base_url: "https://api.umbrella.com"
      timeout: 45s
      max_retries: 3

  authentication:
    providers:
      enhanced_oauth2:
        type: oauth2_client_credentials
        api_ref: primary
        config:
          token_url: "/auth/v2/token"
          scopes: ["enhanced:read", "enhanced:write", "enhanced:admin"]
          timeout: 15s
          refresh_buffer: 600s

    defaults:
      primary: enhanced_oauth2

  provider_schema:
    attributes:
      client_id:
        type: string
        required: true
        sensitive: true
        description: "Enhanced OAuth2 Client ID"
        default: "enhanced-client-id"
        validation:
          min_length: 10
          max_length: 100

      client_secret:
        type: string
        required: true
        sensitive: true
        description: "Enhanced OAuth2 Client Secret"
        default: "enhanced-client-secret"
        validation:
          min_length: 20
          max_length: 200

      org_id:
        type: string
        required: true
        description: "Enhanced Organization ID"
        default: "enhanced-org-456"
        validation:
          pattern: "^enhanced-org-[0-9]+$"

      enhanced_features:
        type: bool
        optional: true
        description: "Enable all enhanced features"
        default: true

      backward_compatibility:
        type: bool
        optional: true
        description: "Maintain backward compatibility"
        default: false

  resources:
    discovery:
      method: explicit
      resources:
        - name: enhanced_policy
          type: umbrella_enhanced_policy
        - name: enhanced_rule
          type: umbrella_enhanced_rule
        - name: enhanced_user
          type: umbrella_enhanced_user

  middleware:
    request:
      - type: enhanced_logging
        config:
          level: info
          migration_tracking: true
    response:
      - type: enhanced_metrics
        config:
          enabled: true
          migration_metrics: true

  extensions:
    migration:
      enabled: false  # Migration complete
      legacy_support: false
      compatibility_mode: false
`

	enhancedConfigFile := createTempConfigFromString(t, enhancedConfig)
	defer os.Remove(enhancedConfigFile)

	enhancedLoadedConfig, err := provider.LoadEnhancedProviderConfig(enhancedConfigFile)
	if err != nil {
		t.Fatalf("Failed to load enhanced config: %v", err)
	}

	enhancedProviderData := newMockProviderData(map[string]interface{}{
		"client_id":             "enhanced-client-id",
		"client_secret":         "enhanced-client-secret",
		"org_id":                "enhanced-org-456",
		"enhanced_features":     true,
		"backward_compatibility": false,
	})

	enhancedProvider, err := provider.NewWithEnhancedConfig(enhancedLoadedConfig, enhancedProviderData)
	if err != nil {
		t.Fatalf("Failed to create enhanced provider: %v", err)
	}

	enhancedSchema, err := enhancedProvider.GetProviderSchema()
	if err != nil {
		t.Fatalf("Failed to get enhanced schema: %v", err)
	}

	enhancedResources := enhancedProvider.Resources(ctx)
	t.Logf("Enhanced provider has %d resources", len(enhancedResources))

	// Validate migration progression
	t.Logf("Migration validation:")
	t.Logf("  Legacy resources: %d", len(legacyResources))
	t.Logf("  Hybrid resources: %d", len(hybridResources))
	t.Logf("  Enhanced resources: %d", len(enhancedResources))

	t.Logf("  Legacy attributes: %d", len(legacySchema.Provider.Attributes))
	t.Logf("  Hybrid attributes: %d", len(hybridSchema.Provider.Attributes))
	t.Logf("  Enhanced attributes: %d", len(enhancedSchema.Provider.Attributes))

	// Validate that core attributes are maintained throughout migration
	coreAttrs := []string{"client_id", "client_secret", "org_id"}
	for _, attr := range coreAttrs {
		if _, legacyExists := legacySchema.Provider.Attributes[attr]; !legacyExists {
			t.Errorf("Core attribute '%s' missing from legacy schema", attr)
		}
		if _, hybridExists := hybridSchema.Provider.Attributes[attr]; !hybridExists {
			t.Errorf("Core attribute '%s' missing from hybrid schema", attr)
		}
		if _, enhancedExists := enhancedSchema.Provider.Attributes[attr]; !enhancedExists {
			t.Errorf("Core attribute '%s' missing from enhanced schema", attr)
		}
	}

	// Validate that enhanced features are only in final phase
	enhancedOnlyAttrs := []string{"enhanced_features", "backward_compatibility"}
	for _, attr := range enhancedOnlyAttrs {
		if _, enhancedExists := enhancedSchema.Provider.Attributes[attr]; !enhancedExists {
			t.Errorf("Enhanced-only attribute '%s' missing from enhanced schema", attr)
		}
	}

	t.Log("Migration scenario validation completed successfully")
}
