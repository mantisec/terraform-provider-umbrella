# Developer Architecture Guide

## Overview

This guide provides a comprehensive technical overview of the Enhanced Terraform Provider Framework architecture. It is designed for developers who want to understand, extend, or contribute to the framework. The architecture is built on principles of modularity, extensibility, and maintainability.

## High-Level Architecture

### System Overview

```mermaid
graph TD
    A[Terraform Core] --> B[Enhanced Provider Interface]
    B --> C[Configuration Manager]
    B --> D[Authentication Manager]
    B --> E[Resource Manager]
    B --> F[Client Factory]

    C --> G[Config Loader]
    C --> H[Environment Interpolator]
    C --> I[Schema Generator]

    D --> J[Auth Provider Registry]
    J --> K[OAuth2 Provider]
    J --> L[API Key Provider]
    J --> M[Bearer Token Provider]
    J --> N[Custom Auth Provider]

    E --> O[Resource Factory]
    E --> P[Resource Registry]
    E --> Q[Generic Resource]
    E --> R[Custom Logic Engine]

    F --> S[Multi-API Client]
    F --> T[Middleware Pipeline]

    U[YAML Configurations] --> G
    V[Environment Variables] --> H
    W[Resource Definitions] --> O
```

### Core Components

The framework consists of several key components that work together to provide a flexible, configuration-driven experience:

1. **Configuration Manager**: Loads and validates YAML configurations
2. **Authentication Manager**: Handles multi-method authentication
3. **Resource Manager**: Manages dynamic resource creation and lifecycle
4. **Client Factory**: Creates and manages API clients with middleware
5. **Schema Generator**: Dynamically generates Terraform schemas
6. **Environment Interpolator**: Processes environment variables and functions

## Code Organization

### Directory Structure

```
internal/provider/
├── provider.go                    # Main provider interface
├── config/                        # Configuration management
│   ├── loader.go                  # Enhanced configuration loader
│   ├── parser.go                  # YAML parsing and validation
│   ├── validator.go               # Configuration validation
│   ├── interpolator.go            # Environment variable interpolation
│   └── types.go                   # Configuration type definitions
├── auth/                          # Authentication framework
│   ├── manager.go                 # Authentication manager
│   ├── registry.go                # Authentication provider registry
│   ├── providers/                 # Authentication implementations
│   │   ├── oauth2.go              # OAuth2 client credentials
│   │   ├── api_key.go             # API key authentication
│   │   ├── bearer.go              # Bearer token authentication
│   │   ├── basic.go               # Basic authentication
│   │   └── custom.go              # Custom authentication
│   └── context.go                 # Authentication context
├── client/                        # API client framework
│   ├── factory.go                 # Multi-API client factory
│   ├── multi_client.go            # Multi-API client implementation
│   ├── enhanced_client.go         # Enhanced single API client
│   ├── middleware/                # Request/response middleware
│   │   ├── auth.go                # Authentication middleware
│   │   ├── logging.go             # Request/response logging
│   │   ├── retry.go               # Retry logic
│   │   ├── metrics.go             # Metrics collection
│   │   └── cache.go               # Response caching
│   └── transport.go               # HTTP transport configuration
├── resource/                      # Resource management
│   ├── factory.go                 # Dynamic resource factory
│   ├── registry.go                # Resource registry
│   ├── generic.go                 # Generic resource implementation
│   ├── lifecycle.go               # Resource lifecycle hooks
│   ├── validator.go               # Resource validation
│   └── transformer.go             # Field transformation
├── schema/                        # Schema generation
│   ├── generator.go               # Dynamic schema generation
│   ├── types.go                   # Schema type system
│   ├── validator.go               # Schema validation
│   └── mapper.go                  # Field mapping
├── custom_logic/                  # Custom business logic
│   ├── engine.go                  # Custom logic engine
│   ├── hooks.go                   # Lifecycle hooks
│   ├── validators.go              # Custom validators
│   └── transformers.go            # Custom transformers
└── utils/                         # Shared utilities
    ├── env.go                     # Environment variable utilities
    ├── yaml.go                    # YAML processing utilities
    ├── http.go                    # HTTP utilities
    └── cache.go                   # Caching utilities
```

## Component Deep Dive

### Configuration Management

#### Config Loader Architecture

The configuration loader is responsible for loading, parsing, and validating YAML configurations:

```go
// ConfigLoader manages configuration loading and validation
type ConfigLoader struct {
    parser       *ConfigParser
    validator    *ConfigValidator
    interpolator *EnvInterpolator
    cache        *ConfigCache
}

// LoadProviderConfig loads and processes provider configuration
func (cl *ConfigLoader) LoadProviderConfig(configPath string) (*ProviderConfig, error) {
    // 1. Load raw configuration
    rawConfig, err := cl.loadRawConfig(configPath)
    if err != nil {
        return nil, fmt.Errorf("failed to load config: %w", err)
    }

    // 2. Interpolate environment variables
    interpolatedConfig, err := cl.interpolator.InterpolateConfig(rawConfig)
    if err != nil {
        return nil, fmt.Errorf("failed to interpolate config: %w", err)
    }

    // 3. Parse into structured configuration
    config, err := cl.parser.ParseConfig(interpolatedConfig)
    if err != nil {
        return nil, fmt.Errorf("failed to parse config: %w", err)
    }

    // 4. Validate configuration
    if err := cl.validator.ValidateConfig(config); err != nil {
        return nil, fmt.Errorf("config validation failed: %w", err)
    }

    // 5. Cache configuration
    cl.cache.Set(configPath, config)

    return config, nil
}
```

#### Environment Variable Interpolation

The interpolator processes environment variables with advanced features:

```go
// EnvInterpolator handles environment variable interpolation
type EnvInterpolator struct {
    syntax    *InterpolationSyntax
    functions map[string]InterpolationFunction
    cache     map[string]string
}

// InterpolationFunction defines custom interpolation functions
type InterpolationFunction func(input string, args ...string) (string, error)

// Built-in interpolation functions
var BuiltinFunctions = map[string]InterpolationFunction{
    "base64_encode": func(input string, args ...string) (string, error) {
        return base64.StdEncoding.EncodeToString([]byte(input)), nil
    },
    "base64_decode": func(input string, args ...string) (string, error) {
        data, err := base64.StdEncoding.DecodeString(input)
        return string(data), err
    },
    "default": func(input string, args ...string) (string, error) {
        if input == "" && len(args) > 0 {
            return args[0], nil
        }
        return input, nil
    },
    "upper": strings.ToUpper,
    "lower": strings.ToLower,
    "trim":  strings.TrimSpace,
}
```

### Authentication Framework

#### Authentication Provider Interface

All authentication providers implement a common interface:

```go
// AuthProvider defines the interface for authentication providers
type AuthProvider interface {
    // Authenticate adds authentication to HTTP request
    Authenticate(ctx AuthContext, req *http.Request) error

    // Refresh refreshes authentication credentials if applicable
    Refresh(ctx AuthContext) error

    // IsExpired checks if credentials are expired
    IsExpired(ctx AuthContext) bool

    // GetType returns the authentication type identifier
    GetType() string

    // Validate validates the auth provider configuration
    Validate(config AuthConfig) error

    // GetRequiredProviderFields returns required provider schema fields
    GetRequiredProviderFields() []ProviderField
}

// AuthContext provides runtime context for authentication
type AuthContext interface {
    GetProviderValue(key string) (interface{}, error)
    GetEnvVar(key string) string
    GetAPIConfig() *APIConfig
    GetTenant() string
    Logger() Logger
    Cache() Cache
}
```

#### OAuth2 Provider Implementation

Example implementation of the OAuth2 authentication provider:

```go
// OAuth2ClientCredentialsProvider implements OAuth2 client credentials flow
type OAuth2ClientCredentialsProvider struct {
    config     OAuth2Config
    httpClient *http.Client
    cache      Cache
    logger     Logger
}

func (p *OAuth2ClientCredentialsProvider) Authenticate(ctx AuthContext, req *http.Request) error {
    // Check for cached token
    token, err := p.getCachedToken(ctx)
    if err != nil || token == nil || p.isTokenExpired(token) {
        // Acquire new token
        token, err = p.acquireToken(ctx)
        if err != nil {
            return fmt.Errorf("failed to acquire OAuth2 token: %w", err)
        }

        // Cache token
        if err := p.cacheToken(ctx, token); err != nil {
            p.logger.Warn("Failed to cache OAuth2 token", "error", err)
        }
    }

    // Add token to request
    req.Header.Set("Authorization", "Bearer "+token.AccessToken)
    return nil
}

func (p *OAuth2ClientCredentialsProvider) acquireToken(ctx AuthContext) (*oauth2.Token, error) {
    clientID, err := ctx.GetProviderValue("client_id")
    if err != nil {
        return nil, fmt.Errorf("client_id not found: %w", err)
    }

    clientSecret, err := ctx.GetProviderValue("client_secret")
    if err != nil {
        return nil, fmt.Errorf("client_secret not found: %w", err)
    }

    // Prepare token request
    data := url.Values{}
    data.Set("grant_type", "client_credentials")
    data.Set("client_id", clientID.(string))
    data.Set("client_secret", clientSecret.(string))

    if len(p.config.Scopes) > 0 {
        data.Set("scope", strings.Join(p.config.Scopes, " "))
    }

    // Add extra parameters
    for key, value := range p.config.ExtraParams {
        data.Set(key, value)
    }

    // Make token request
    apiConfig := ctx.GetAPIConfig()
    tokenURL := strings.TrimRight(apiConfig.BaseURL, "/") + p.config.TokenURL

    req, err := http.NewRequest("POST", tokenURL, strings.NewReader(data.Encode()))
    if err != nil {
        return nil, err
    }

    req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
    req.Header.Set("Accept", "application/json")

    // Add custom headers
    for key, value := range p.config.CustomHeaders {
        req.Header.Set(key, value)
    }

    resp, err := p.httpClient.Do(req)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()

    if resp.StatusCode != http.StatusOK {
        body, _ := io.ReadAll(resp.Body)
        return nil, fmt.Errorf("token request failed with status %d: %s", resp.StatusCode, string(body))
    }

    var token oauth2.Token
    if err := json.NewDecoder(resp.Body).Decode(&token); err != nil {
        return nil, fmt.Errorf("failed to decode token response: %w", err)
    }

    return &token, nil
}
```

### Resource Management

#### Generic Resource Implementation

The generic resource provides CRUD operations for any API:

```go
// GenericResource implements terraform.ResourceProvider for dynamic resources
type GenericResource struct {
    config       *ResourceConfig
    client       APIClient
    customLogic  CustomLogicEngine
    fieldMapper  FieldMapper
    validator    ResourceValidator
}

func (r *GenericResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
    // 1. Extract plan data
    var plan ResourceData
    diags := req.Plan.Get(ctx, &plan)
    resp.Diagnostics.Append(diags...)
    if resp.Diagnostics.HasError() {
        return
    }

    // 2. Run pre-create hooks
    if r.config.LifecycleHooks.PreCreate != nil {
        if err := r.runPreCreateHooks(ctx, &plan); err != nil {
            resp.Diagnostics.AddError("Pre-create hook failed", err.Error())
            return
        }
    }

    // 3. Transform Terraform data to API format
    apiData, err := r.fieldMapper.TerraformToAPI(plan)
    if err != nil {
        resp.Diagnostics.AddError("Field mapping failed", err.Error())
        return
    }

    // 4. Make API request
    apiResp, err := r.client.DoWithOptions(ctx, APIRequest{
        Method: r.config.Operations.Create.Method,
        Path:   r.interpolatePath(r.config.Operations.Create.Path, plan),
        Body:   apiData,
    })
    if err != nil {
        resp.Diagnostics.AddError("API request failed", err.Error())
        return
    }

    // 5. Handle async operations
    if r.config.Operations.Create.Async {
        apiResp, err = r.handleAsyncOperation(ctx, apiResp)
        if err != nil {
            resp.Diagnostics.AddError("Async operation failed", err.Error())
            return
        }
    }

    // 6. Transform API response to Terraform format
    state, err := r.fieldMapper.APIToTerraform(apiResp.Body)
    if err != nil {
        resp.Diagnostics.AddError("Response mapping failed", err.Error())
        return
    }

    // 7. Run post-create hooks
    if r.config.LifecycleHooks.PostCreate != nil {
        if err := r.runPostCreateHooks(ctx, &state); err != nil {
            resp.Diagnostics.AddWarning("Post-create hook failed", err.Error())
        }
    }

    // 8. Set state
    diags = resp.State.Set(ctx, state)
    resp.Diagnostics.Append(diags...)
}
```

#### Dynamic Schema Generation

The schema generator creates Terraform schemas from YAML configuration:

```go
// SchemaGenerator generates Terraform schemas from configuration
type SchemaGenerator struct {
    typeSystem *TypeSystem
    validators map[string]Validator
}

func (sg *SchemaGenerator) GenerateResourceSchema(config *ResourceConfig) (schema.Schema, error) {
    attributes := make(map[string]schema.Attribute)

    for name, attrConfig := range config.Schema.Attributes {
        attr, err := sg.generateAttribute(attrConfig)
        if err != nil {
            return schema.Schema{}, fmt.Errorf("failed to generate attribute %s: %w", name, err)
        }
        attributes[name] = attr
    }

    return schema.Schema{
        Description: config.Metadata.Description,
        Attributes:  attributes,
    }, nil
}

func (sg *SchemaGenerator) generateAttribute(config *AttributeConfig) (schema.Attribute, error) {
    switch config.Type {
    case "string":
        return sg.generateStringAttribute(config)
    case "number", "int64":
        return sg.generateNumberAttribute(config)
    case "boolean":
        return sg.generateBoolAttribute(config)
    case "list":
        return sg.generateListAttribute(config)
    case "set":
        return sg.generateSetAttribute(config)
    case "map":
        return sg.generateMapAttribute(config)
    case "object":
        return sg.generateObjectAttribute(config)
    default:
        return nil, fmt.Errorf("unsupported attribute type: %s", config.Type)
    }
}

func (sg *SchemaGenerator) generateStringAttribute(config *AttributeConfig) (schema.StringAttribute, error) {
    attr := schema.StringAttribute{
        Description: config.Description,
        Required:    config.Required,
        Optional:    config.Optional,
        Computed:    config.Computed,
        Sensitive:   config.Sensitive,
    }

    // Add validators
    var validators []validator.String
    if config.Validation != nil {
        if config.Validation.MinLength != nil {
            validators = append(validators, stringvalidator.LengthAtLeast(*config.Validation.MinLength))
        }
        if config.Validation.MaxLength != nil {
            validators = append(validators, stringvalidator.LengthAtMost(*config.Validation.MaxLength))
        }
        if config.Validation.Pattern != "" {
            validators = append(validators, stringvalidator.RegexMatches(
                regexp.MustCompile(config.Validation.Pattern),
                "must match pattern "+config.Validation.Pattern,
            ))
        }
        if len(config.Validation.Enum) > 0 {
            validators = append(validators, stringvalidator.OneOf(config.Validation.Enum...))
        }
    }

    if len(validators) > 0 {
        attr.Validators = validators
    }

    // Add default value
    if config.Default != nil {
        if defaultStr, ok := config.Default.(string); ok {
            attr.Default = defaults.StaticString(defaultStr)
        }
    }

    return attr, nil
}
```

### Client Factory and Middleware

#### Multi-API Client Factory

The client factory creates and manages multiple API clients:

```go
// ClientFactory creates and manages API clients
type ClientFactory struct {
    config     *ProviderConfig
    authMgr    *AuthManager
    middleware *MiddlewareManager
    logger     Logger
    registry   *ClientRegistry
}

func (cf *ClientFactory) CreateMultiAPIClient(providerData *ProviderData) (MultiAPIClient, error) {
    clients := make(map[string]APIClient)

    for apiRef, apiConfig := range cf.config.APIs {
        // Create authentication provider
        authProvider, err := cf.authMgr.GetProviderForAPI(apiRef, providerData)
        if err != nil {
            return nil, fmt.Errorf("failed to create auth provider for %s: %w", apiRef, err)
        }

        // Create HTTP client with middleware
        httpClient := cf.createHTTPClient(apiConfig)

        // Create middleware pipeline
        pipeline, err := cf.middleware.CreatePipeline(apiConfig.Middleware)
        if err != nil {
            return nil, fmt.Errorf("failed to create middleware pipeline: %w", err)
        }

        // Create API client
        client := &EnhancedAPIClient{
            config:     apiConfig,
            httpClient: httpClient,
            auth:       authProvider,
            middleware: pipeline,
            logger:     cf.logger,
        }

        clients[apiRef] = client
    }

    return &MultiAPIClientImpl{
        clients: clients,
        primary: cf.config.PrimaryAPI,
        logger:  cf.logger,
    }, nil
}

func (cf *ClientFactory) createHTTPClient(config *APIConfig) *http.Client {
    transport := &http.Transport{
        MaxIdleConns:        config.ConnectionPool.MaxIdleConns,
        MaxIdleConnsPerHost: config.ConnectionPool.MaxIdleConnsPerHost,
        IdleConnTimeout:     config.ConnectionPool.IdleConnTimeout,
        TLSHandshakeTimeout: config.TLS.HandshakeTimeout,
        DisableKeepAlives:   false,
    }

    // Configure TLS
    if config.TLS != nil {
        transport.TLSClientConfig = &tls.Config{
            InsecureSkipVerify: config.TLS.InsecureSkipVerify,
            MinVersion:         cf.parseTLSVersion(config.TLS.MinVersion),
        }

        // Load client certificates
        if config.TLS.CertFile != "" && config.TLS.KeyFile != "" {
            cert, err := tls.LoadX509KeyPair(config.TLS.CertFile, config.TLS.KeyFile)
            if err == nil {
                transport.TLSClientConfig.Certificates = []tls.Certificate{cert}
            }
        }
    }

    return &http.Client{
        Transport: transport,
        Timeout:   config.Timeout,
    }
}
```

#### Middleware Pipeline

The middleware system provides extensible request/response processing:

```go
// MiddlewareFunc defines a middleware function
type MiddlewareFunc func(next http.RoundTripper) http.RoundTripper

// MiddlewareManager manages middleware pipelines
type MiddlewareManager struct {
    registry map[string]MiddlewareFactory
}

type MiddlewareFactory func(config map[string]interface{}) (MiddlewareFunc, error)

// Built-in middleware factories
func init() {
    RegisterMiddleware("logging", NewLoggingMiddleware)
    RegisterMiddleware("retry", NewRetryMiddleware)
    RegisterMiddleware("metrics", NewMetricsMiddleware)
    RegisterMiddleware("auth", NewAuthMiddleware)
}

// LoggingMiddleware logs requests and responses
func NewLoggingMiddleware(config map[string]interface{}) (MiddlewareFunc, error) {
    logRequests := getConfigBool(config, "log_requests", true)
    logResponses := getConfigBool(config, "log_responses", false)
    maskSensitive := getConfigBool(config, "mask_sensitive", true)

    return func(next http.RoundTripper) http.RoundTripper {
        return &loggingTransport{
            next:          next,
            logRequests:   logRequests,
            logResponses:  logResponses,
            maskSensitive: maskSensitive,
        }
    }, nil
}

type loggingTransport struct {
    next          http.RoundTripper
    logRequests   bool
    logResponses  bool
    maskSensitive bool
}

func (lt *loggingTransport) RoundTrip(req *http.Request) (*http.Response, error) {
    start := time.Now()

    if lt.logRequests {
        lt.logRequest(req)
    }

    resp, err := lt.next.RoundTrip(req)
    duration := time.Since(start)

    if err != nil {
        log.Error("HTTP request failed",
            "method", req.Method,
            "url", req.URL.String(),
            "duration", duration,
            "error", err,
        )
        return nil, err
    }

    if lt.logResponses {
        lt.logResponse(resp, duration)
    }

    return resp, nil
}
```

## Extension Points

### Custom Authentication Providers

Create custom authentication providers by implementing the [`AuthProvider`](auth_provider.go) interface:

```go
// Example: SAML SSO Authentication Provider
type SAMLSSOProvider struct {
    config SAMLConfig
    client *http.Client
    logger Logger
}

func (p *SAMLSSOProvider) Authenticate(ctx AuthContext, req *http.Request) error {
    // Implement SAML SSO flow
    samlToken, err := p.performSAMLFlow(ctx)
    if err != nil {
        return fmt.Errorf("SAML authentication failed: %w", err)
    }

    req.Header.Set("Authorization", "SAML "+samlToken)
    return nil
}

func (p *SAMLSSOProvider) GetRequiredProviderFields() []ProviderField {
    return []ProviderField{
        {Name: "saml_entity_id", Type: "string", Required: true},
        {Name: "saml_certificate", Type: "string", Required: true, Sensitive: true},
        {Name: "saml_private_key", Type: "string", Required: true, Sensitive: true},
    }
}

// Register the provider
func init() {
    RegisterAuthProvider("saml_sso", func() AuthProvider {
        return &SAMLSSOProvider{}
    })
}
```

### Custom Validation Functions

Add custom validation logic for complex business rules:

```go
// Custom validator for network overlap validation
func ValidateNetworkOverlap(value interface{}, params map[string]interface{}) error {
    networks, ok := value.([]string)
    if !ok {
        return fmt.Errorf("expected []string, got %T", value)
    }

    var cidrs []*net.IPNet
    for _, network := range networks {
        _, cidr, err := net.ParseCIDR(network)
        if err != nil {
            return fmt.Errorf("invalid CIDR %s: %w", network, err)
        }
        cidrs = append(cidrs, cidr)
    }

    // Check for overlaps
    for i, cidr1 := range cidrs {
        for j, cidr2 := range cidrs {
            if i != j && cidrsOverlap(cidr1, cidr2) {
                return fmt.Errorf("networks %s and %s overlap", networks[i], networks[j])
            }
        }
    }

    return nil
}

// Register the validator
func init() {
    RegisterValidator("network_overlap", ValidateNetworkOverlap)
}
```

### Custom Transformation Functions

Create custom field transformations:

```go
// Custom transformer for certificate chain formatting
func FormatCertificateChain(input interface{}, params map[string]interface{}) (interface{}, error) {
    certs, ok := input.([]string)
    if !ok {
        return nil, fmt.Errorf("expected []string, got %T", input)
    }

    var formattedCerts []string
    for _, cert := range certs {
        // Add PEM headers if missing
        if !strings.HasPrefix(cert, "-----BEGIN CERTIFICATE-----") {
            cert = "-----BEGIN CERTIFICATE-----\n" + cert + "\n-----END CERTIFICATE-----"
        }
        formattedCerts = append(formattedCerts, cert)
    }

    // Join certificates with newlines
    return strings.Join(formattedCerts, "\n"), nil
}

// Register the transformer
func init() {
    RegisterTransformer("format_certificate_chain", FormatCertificateChain)
}
```

### Custom Middleware

Implement custom middleware for specialized request/response processing:

```go
// Custom middleware for API versioning
func NewAPIVersionMiddleware(config map[string]interface{}) (MiddlewareFunc, error) {
    version := getConfigString(config, "version", "v1")
    header := getConfigString(config, "header", "X-API-Version")

    return func(next http.RoundTripper) http.RoundTripper {
        return &apiVersionTransport{
            next:    next,
            version: version,
            header:  header,
        }
    }, nil
}

type apiVersionTransport struct {
    next    http.RoundTripper
    version string
    header  string
}

func (avt *apiVersionTransport) RoundTrip(req *http.Request) (*http.Response, error) {
    req.Header.Set(avt.header, avt.version)
    return avt.next.RoundTrip(req)
}

// Register the middleware
func init() {
    RegisterMiddleware("api_version", NewAPIVersionMiddleware)
}
```

## Testing Framework

### Unit Testing

The framework includes comprehensive unit testing utilities:

```go
// TestProvider provides utilities for testing provider components
type TestProvider struct {
    config    *ProviderConfig
    provider  *Provider
    clients   map[string]*MockAPIClient
    tempDir   string
}

func NewTestProvider(t *testing.T) *TestProvider {
    tempDir, err := os.MkdirTemp("", "provider-test-")
    require.NoError(t, err)

    t.Cleanup(func() {
        os.RemoveAll(tempDir)
    })

    return &TestProvider{
        tempDir: tempDir,
        clients: make(map[string]*MockAPIClient),
    }
}

func (tp *TestProvider) WithConfig(config string) *TestProvider {
    configPath := filepath.Join(tp.tempDir, "provider.yaml")
    err := os.WriteFile(configPath, []byte(config), 0644)
    if err != nil {
        panic(err)
    }

    loader := NewConfigLoader()
    tp.config, err = loader.LoadProviderConfig(configPath)
    if err != nil {
        panic(err)
    }

    return tp
}

func (tp *TestProvider) WithMockClient(apiRef string, client *MockAPIClient) *TestProvider {
    tp.clients[apiRef] = client
    return tp
}

func (tp *TestProvider) Build() *Provider {
    provider := &Provider{
        config: tp.config,
    }

    // Inject mock clients
    clientFactory := &MockClientFactory{
        clients: tp.clients,
    }
    provider.clientFactory = clientFactory

    return provider
}
```

### Integration Testing

Integration tests validate end-to-end functionality:

```go
func TestResourceCRUDOperations(t *testing.T) {
    // Set up test environment
    testProvider := NewTestProvider(t).
        WithConfig(testProviderConfig).
        WithMockClient("primary", &MockAPIClient{
            responses: map[string]*http.Response{
                "POST /v2/tunnels": {
                    StatusCode: 201,
                    Body:       io.NopCloser(strings.NewReader(`{"id":"tunnel-123","name":"test-tunnel"}`)),
                },
                "GET /v2/tunnels/tunnel-123": {
                    StatusCode: 200,
                    Body:       io.NopCloser(strings.NewReader(`{"id":"tunnel-123","name":"test-tunnel"}`)),
                },
                "PUT /v2/tunnels/tunnel-123": {
                    StatusCode: 200,
                    Body:       io.NopCloser(strings.NewReader(`{"id":"tunnel-123","name":"updated-tunnel"}`)),
                },
                "DELETE /v2/tunnels/tunnel-123": {
                    StatusCode: 204,
                    Body:       io.NopCloser(strings.NewReader("")),
                },
            },
        }).
        Build()

    // Test resource creation
    t.Run("Create", func(t *testing.T) {
        resource := testProvider.GetResource("tunnel")

        req := resource.CreateRequest{
            Plan: tftypes.NewValue(tftypes.Object{
                AttributeTypes: map[string]tftypes.Type{
                    "name": tftypes.String,
                },
            }, map[string]tftypes.Value{
                "name": tftypes.NewValue(tftypes.String, "test-tunnel"),
            }),
        }

        var resp resource.CreateResponse
        resource.Create(context.Background(), req, &resp)

        assert.False(t, resp.Diagnostics.HasError())
        // Additional assertions...
    })

    // Test other CRUD operations...
}
```

### Mock Utilities

The framework provides comprehensive mocking utilities:

```go
// MockAPIClient simulates API responses for testing
type MockAPIClient struct {
    requests  []APIRequest
    responses map[string]*http.Response
    delays    map[string]time.Duration
    errors    map[string]error
}

func (m *MockAPIClient) DoWithOptions(ctx context.Context, req APIRequest) (*APIResponse, error) {
    m.requests = append(m.requests, req)

    key := fmt.Sprintf("%s %s", req.Method, req.Path)

    // Simulate delays
    if delay, exists := m.delays[key]; exists {
        select {
        case <-time.After(delay):
        case <-ctx.Done():
            return nil, ctx.Err()
        }
    }

    // Return errors
    if err, exists := m.errors[key]; exists {
        return nil, err
    }

    // Return responses
    if resp, exists := m.responses[key]; exists {
        return &APIResponse{
            StatusCode: resp.StatusCode,
            Body:       resp.Body,
            Headers:    resp.Header,
        }, nil
    }

    return nil, fmt.Errorf("no mock response configured for %s", key)
}

func (m *MockAPIClient) AssertRequestMade(t *testing.T, method, path string) {
    for _, req := range m.requests {
        if req.Method == method && req.Path == path {
            return
        }
    }
    t.Errorf("Expected request %s %s was not made", method, path)
}
```

## Performance Considerations

### Configuration Caching

The framework implements intelligent configuration caching:

```go
// ConfigCache manages configuration caching with invalidation
type ConfigCache struct {
    cache     map[string]*CachedConfig
    mutex     sync.RWMutex
    ttl       time.Duration
    maxSize   int
    onEvict   func(key string, config *CachedConfig)
}

type CachedConfig struct {
    config    *ProviderConfig
    timestamp time.Time
    hash      string
}

func (cc *ConfigCache) Get(path string) (*ProviderConfig, bool) {
    cc.mutex.RLock()
    defer cc.mutex.RUnlock()

    cached, exists := cc.cache[path]
    if !exists {
        return nil, false
    }

    // Check TTL
    if time.Since(cached.timestamp) > cc.ttl {
        go cc.evict(path) // Async eviction
        return nil, false
    }

    // Verify file hasn't changed
    currentHash, err := cc.fileHash(path)
    if err != nil || currentHash != cached.hash {
        go cc.evict(path)
        return nil, false
    }

    return cached.config, true
}
```

### Connection Pooling

Efficient connection management for high-throughput scenarios:

```go
// ConnectionPool manages HTTP connections efficiently
type ConnectionPool struct {
    transport *http.Transport
    metrics   *ConnectionMetrics
}

func NewConnectionPool(config *ConnectionPoolConfig) *ConnectionPool {
    transport := &http.Transport{
        MaxIdleConns:          config.MaxIdleConns,
        MaxIdleConnsPerHost:   config.MaxIdleConnsPerHost,
        MaxConnsPerHost:       config.MaxConnsPerHost,
        IdleConnTimeout:       config.IdleConnTimeout,
        ResponseHeaderTimeout: config.ResponseHeaderTimeout,
        ExpectContinueTimeout: config.ExpectContinueTimeout,

        // Enable HTTP/2
        ForceAttemptHTTP2: true,

        // Configure keep-alive
        DialContext: (&net.Dialer{
            Timeout:   config.DialTimeout,
            KeepAlive: config.KeepAliveTimeout,
        }).DialContext,

        // Configure TLS
        TLSHandshakeTimeout: config.TLSHandshakeTimeout,
        TLSClientConfig: &tls.Config{
            MinVersion: tls.VersionTLS12,
        },
    }

    return &ConnectionPool{
        transport: transport,
        metrics:   NewConnectionMetrics(),
    }
}
```

### Memory Management

Efficient memory usage for large-scale deployments:

```go
// ResourcePool manages resource instances efficiently
type ResourcePool struct {
    pool    sync.Pool
    metrics *MemoryMetrics
}

func NewResourcePool() *ResourcePool {
    return &ResourcePool{
        pool: sync.Pool{
            New: func() interface{} {
                return &ResourceInstance{
                    fieldMapper: NewFieldMapper(),
                    validator:   NewValidator(),
                }
            },
        },
        metrics: NewMemoryMetrics(),
    }
}

func (rp *ResourcePool) Get() *ResourceInstance {
    instance := rp.pool.Get().(*ResourceInstance)
    instance.Reset()
    rp.metrics.RecordAllocation()
    return instance
}

func (rp *ResourcePool) Put(instance *ResourceInstance) {
    instance.Reset()
    rp.pool.Put(instance)
    rp.metrics.RecordDeallocation()
}
```

## Contributing Guidelines

### Development Setup

1. **Clone the repository**:

   ```bash
   git clone https://github.com/ciscoumbrellaapi/terraform-provider-umbrella.git
   cd terraform-provider-umbrella
   ```

2. **Install dependencies**:

   ```bash
   go mod download
   go install github.com/hashicorp/terraform-plugin-docs/cmd/tfplugindocs@latest
   ```

3. **Set up development environment**:
   ```bash
   make dev-setup
   ```

### Code Standards

#### Go Code Style

- Follow standard Go formatting with `gofmt`
- Use meaningful variable and function names
- Add comprehensive documentation for public APIs
- Include examples in documentation
- Write comprehensive tests for all functionality

#### Configuration Schema

- Use clear, descriptive field names
- Provide comprehensive documentation
- Include validation rules
- Add examples for complex configurations
- Follow YAML best practices

#### Testing Requirements

- Unit tests for all components
- Integration tests for end-to-end functionality
- Performance benchmarks for critical paths
- Mock utilities for external dependencies
- Test coverage above 90%

### Pull Request Process

1. **Create feature branch**:

   ```bash
   git checkout -b feature/my-new-feature
   ```

2. **Implement changes with tests**:

   ```bash
   # Make changes
   # Add tests
   make test
   make lint
   ```

3. **Update documentation**:

   ```bash
   make docs
   ```

4. **Submit pull request**:
   - Clear description of changes
   - Reference related issues
   - Include test results
   - Update changelog

### Release Process

1. **Version Bumping**:

   ```bash
   # Update version in code
   # Update CHANGELOG.md
   # Commit changes
   git commit -m "Bump version to v2.1.0"
   ```

2. **Create Release**:

   ```bash
   git tag v2.1.0
   git push origin v2.1.0
   ```

3. **Automated Release**:
   - GitHub Actions builds binaries
   - Terraform Registry updates automatically
   - Documentation is regenerated

## Support Resources

- **Enhanced User Guide**: [`docs/enhanced-provider-guide.md`](enhanced-provider-guide.md)
- **Configuration Reference**: [`docs/enhanced-configuration-reference.md`](enhanced-configuration-reference.md)
- **Authentication Guide**: [`docs/authentication-framework.md`](authentication-framework.md)
- **Advanced Configuration**: [`docs/advanced-configuration.md`](advanced-configuration.md)
- **Best Practices**: [`docs/best-practices.md`](best-practices.md)
- **Troubleshooting**: [`docs/troubleshooting-guide.md`](troubleshooting-guide.md)

This architecture provides a solid foundation for building flexible, maintainable Terraform providers that can adapt to any API while maintaining high performance and reliability.
