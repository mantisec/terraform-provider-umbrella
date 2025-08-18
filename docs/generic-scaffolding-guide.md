# Generic Terraform Provider Scaffolding Guide

This comprehensive guide explains how to use the generic scaffolding system to create configurable Terraform providers that work with any REST API. Instead of writing custom code for each resource, you define resources through YAML configuration files that drive a powerful generic implementation.

## Table of Contents

1. [Overview](#overview)
2. [Architecture Components](#architecture-components)
3. [Quick Start Tutorial](#quick-start-tutorial)
4. [Configuration Reference](#configuration-reference)
5. [Advanced Usage Patterns](#advanced-usage-patterns)
6. [Migration from Hardcoded Providers](#migration-from-hardcoded-providers)
7. [Testing and Validation](#testing-and-validation)
8. [Best Practices](#best-practices)
9. [Troubleshooting](#troubleshooting)
10. [Performance Considerations](#performance-considerations)

## Overview

The generic scaffolding system transforms hardcoded Terraform providers into flexible, configuration-driven frameworks that can work with any REST API. This approach provides several key benefits:

### Key Benefits

- **Rapid Development**: Create new resources in minutes instead of hours
- **Consistency**: All resources follow standardized patterns and behaviors
- **Maintainability**: Central configuration makes updates and changes easy
- **Extensibility**: Plugin architecture supports custom logic when needed
- **Type Safety**: Strong typing throughout with automatic validation
- **Testing**: Built-in testing utilities and patterns

### When to Use This Scaffolding

✅ **Good Fit:**

- REST APIs with consistent patterns
- CRUD-based resource management
- Standard authentication methods
- Simple to moderate complexity APIs
- Teams wanting rapid provider development

❌ **Not Ideal For:**

- GraphQL APIs (though could be adapted)
- Complex state management requirements
- APIs with irregular patterns
- Providers requiring extensive custom logic

## Architecture Components

### 1. Resource Configuration System (`resource_config.go`)

The foundation of the scaffolding, defining how resources are configured:

```go
// ResourceConfig defines the complete configuration for a resource
type ResourceConfig struct {
    Name        string            // Resource name (e.g., "tunnel")
    TypeName    string            // Full type name (e.g., "myapi_tunnel")
    Description string            // Resource description
    Endpoints   EndpointConfig    // API endpoints for CRUD operations
    Schema      SchemaConfig      // Terraform schema definition
    FieldMappings map[string]string // Terraform field -> API field mappings
    Defaults    map[string]interface{} // Default values
}
```

**Key Features:**

- Declarative resource definition
- Automatic validation of configuration structure
- Support for complex field mappings and transformations
- Built-in default value handling

### 2. Generic Resource Implementation (`resource_generic.go`)

Provides a fully configurable resource implementation that works with any API:

```go
type GenericResource struct {
    client *BackwardCompatClient
    config *ResourceConfig
}
```

**Capabilities:**

- Dynamic schema generation from configuration
- Configurable API endpoints with parameter substitution
- Field mapping between Terraform and API formats
- Automatic default value application
- Standard CRUD operations with error handling
- Import support for existing resources

### 3. Resource Factory System (`resource_factory.go`)

Manages dynamic resource creation and registration:

```go
// ResourceFactory creates resources from configurations
type ResourceFactory struct {
    providerName string
    client       *BackwardCompatClient
}

// ResourceRegistry manages resource registration
type ResourceRegistry struct {
    factory   *ResourceFactory
    resources map[string]*ResourceConfig
}
```

**Features:**

- Dynamic resource creation from configuration
- Validation of resource configurations
- Built-in resource management
- Extension points for custom resources

### 4. Example Implementation (`resource_tunnel.go`)

Shows how to adapt existing hardcoded resources to use the generic system while maintaining backward compatibility:

```go
// Demonstrates configuration-based resource implementation
func GetTunnelResourceConfig(providerName string) *ResourceConfig {
    return &ResourceConfig{
        Name:        "tunnel",
        TypeName:    providerName + "_tunnel",
        Description: "Manages API tunnels for secure connectivity",
        // ... configuration details
    }
}
```

## Quick Start Tutorial

### Step 1: Set Up Provider Configuration

Create your provider configuration file:

```yaml
# configs/provider.yaml
provider:
  name: "myapi"
  version: "1.0.0"
  description: "My Custom API Provider"

  api:
    base_url: "https://api.example.com"
    timeout: "30s"
    retry_attempts: 3
    retry_delay: "1s"

  authentication:
    type: "oauth2_client_credentials"
    config:
      token_url: "/oauth/token"
      scopes: ["read", "write"]

  provider_schema:
    attributes:
      api_key:
        type: "string"
        required: true
        sensitive: true
        description: "API Key for authentication"
      api_secret:
        type: "string"
        required: true
        sensitive: true
        description: "API Secret for authentication"
      org_id:
        type: "string"
        required: true
        description: "Organization ID"

  default_headers:
    User-Agent: "terraform-provider-myapi/1.0.0"
    Accept: "application/json"
    Content-Type: "application/json"
```

### Step 2: Define Your First Resource

Create a resource configuration file:

```yaml
# configs/resources/user.yaml
resource:
  name: "user"
  type_name: "myapi_user"
  description: "Manages API users"

  api:
    endpoints:
      create:
        method: "POST"
        path: "/v1/organizations/{org_id}/users"
      read:
        method: "GET"
        path: "/v1/organizations/{org_id}/users/{id}"
      update:
        method: "PUT"
        path: "/v1/organizations/{org_id}/users/{id}"
      delete:
        method: "DELETE"
        path: "/v1/organizations/{org_id}/users/{id}"
      list:
        method: "GET"
        path: "/v1/organizations/{org_id}/users"

  schema:
    attributes:
      id:
        type: "string"
        computed: true
        description: "User ID"
      email:
        type: "string"
        required: true
        description: "User email address"
        validators:
          - type: "email_format"
      name:
        type: "string"
        required: true
        description: "User display name"
      role:
        type: "string"
        optional: true
        description: "User role"
        default: "user"
      active:
        type: "bool"
        optional: true
        computed: true
        description: "Whether user is active"
      created_at:
        type: "string"
        computed: true
        description: "Creation timestamp"
      updated_at:
        type: "string"
        computed: true
        description: "Last update timestamp"

  field_mappings:
    # Terraform field -> API field
    display_name: "displayName"
    is_active: "isActive"
    created_at: "createdAt"
    updated_at: "updatedAt"

  defaults:
    role: "user"
    active: true
```

### Step 3: Register Resources in Your Provider

Update your provider code to use the resource factory:

```go
// internal/provider/provider.go
func (p *MyProvider) Resources(_ context.Context) []func() resource.Resource {
    factory := NewResourceFactory("myapi", p.client)
    registry := NewResourceRegistry(factory)

    // Register built-in resources
    if err := registry.RegisterBuiltInResources(); err != nil {
        panic(fmt.Sprintf("Failed to register built-in resources: %v", err))
    }

    // Load and register resources from configuration files
    configs, err := LoadResourceConfigsFromDirectory("./configs/resources")
    if err != nil {
        panic(fmt.Sprintf("Failed to load resource configs: %v", err))
    }

    for _, config := range configs {
        if err := registry.RegisterResource(config); err != nil {
            panic(fmt.Sprintf("Failed to register resource %s: %v", config.Name, err))
        }
    }

    return registry.GetResourceConstructors()
}
```

### Step 4: Build and Test

```bash
# Build the provider
make build

# Install locally for testing
make install-local

# Test configuration
terraform init
terraform plan
```

### Step 5: Use in Terraform

```hcl
terraform {
  required_providers {
    myapi = {
      source  = "local/myorg/myapi"
      version = "1.0.0"
    }
  }
}

provider "myapi" {
  api_key    = var.api_key
  api_secret = var.api_secret
  org_id     = var.org_id
}

resource "myapi_user" "admin" {
  name  = "Administrator"
  email = "admin@example.com"
  role  = "admin"
}
```

## Configuration Reference

### Provider Configuration Schema

```yaml
provider:
  name: string              # Provider name (required)
  version: string           # Provider version (optional)
  description: string       # Provider description (optional)

  api:
    base_url: string        # API base URL (required)
    timeout: string         # Request timeout (default: "30s")
    retry_attempts: int     # Retry attempts (default: 3)
    retry_delay: string     # Retry delay (default: "1s")

  authentication:
    type: string            # Auth type (required)
    config: map             # Auth-specific configuration

  provider_schema:
    attributes: map         # Provider schema attributes

  default_headers: map      # Default HTTP headers

  resources:
    config_directory: string  # Directory containing resource configs
    builtin: []string        # List of built-in resource names
```

### Resource Configuration Schema

```yaml
resource:
  name: string # Resource name (required)
  type_name: string # Full Terraform type name (required)
  description: string # Resource description (required)

  api:
    endpoints: # API endpoints (all required)
      create:
        method: string # HTTP method
        path: string # URL path with parameters
      read:
        method: string
        path: string
      update:
        method: string
        path: string
      delete:
        method: string
        path: string
      list: # Optional list endpoint
        method: string
        path: string

  schema:
    attributes: map # Schema attribute definitions

  field_mappings: map # Terraform -> API field mappings
  defaults: map # Default values for optional fields

  custom_logic: # Optional custom logic hooks
    pre_create: string
    post_create: string
    pre_update: string
    post_update: string
    validator: string
```

### Attribute Configuration Schema

```yaml
attribute_name:
  type: string # "string", "int64", "bool", "list", "map"
  element_type: string # For list/map types
  required: bool # Required field
  optional: bool # Optional field
  computed: bool # Computed by API
  sensitive: bool # Sensitive data
  description: string # Field description
  default: any # Default value
  validators: # Custom validators
    - type: string
      config: map
```

## Advanced Usage Patterns

### Custom Authentication Providers

Implement custom authentication methods:

```go
// Custom authentication provider
type CustomAuthProvider struct{}

func (p *CustomAuthProvider) Authenticate(ctx context.Context, client *http.Client, config AuthConfig) (*AuthToken, error) {
    // Custom authentication logic
    return &AuthToken{
        Token:     "custom-token",
        ExpiresAt: time.Now().Add(1 * time.Hour),
    }, nil
}

// Register the custom provider
func init() {
    auth.DefaultRegistry.Register("custom", &CustomAuthProvider{})
}
```

Configuration:

```yaml
authentication:
  type: "custom"
  config:
    api_endpoint: "/custom/auth"
    custom_header: "X-Custom-Auth"
```

### Complex Field Transformations

Handle complex field transformations:

```go
type CustomFieldMapper struct {
    *DefaultFieldMapper
}

func (m *CustomFieldMapper) MapToAPI(tfData map[string]interface{}) (map[string]interface{}, error) {
    // Apply base mappings first
    apiData, err := m.DefaultFieldMapper.MapToAPI(tfData)
    if err != nil {
        return nil, err
    }

    // Apply custom transformations
    if timestamp, exists := apiData["timestamp"]; exists {
        // Convert to ISO 8601 format
        if t, ok := timestamp.(string); ok {
            apiData["timestamp"] = formatISO8601(t)
        }
    }

    if ipAddr, exists := apiData["ip_address"]; exists {
        // Validate and normalize IP address
        if ip := net.ParseIP(ipAddr.(string)); ip != nil {
            apiData["ipAddress"] = ip.String()
        }
    }

    return apiData, nil
}
```

### Custom Validation Logic

Implement domain-specific validators:

```go
type IPAddressValidator struct{}

func (v *IPAddressValidator) Validate(value interface{}) error {
    str, ok := value.(string)
    if !ok {
        return fmt.Errorf("expected string, got %T", value)
    }

    if net.ParseIP(str) == nil {
        return fmt.Errorf("invalid IP address: %s", str)
    }

    return nil
}

type CIDRBlocksValidator struct{}

func (v *CIDRBlocksValidator) Validate(value interface{}) error {
    blocks, ok := value.([]interface{})
    if !ok {
        return fmt.Errorf("expected list, got %T", value)
    }

    for _, block := range blocks {
        str, ok := block.(string)
        if !ok {
            return fmt.Errorf("expected string in list, got %T", block)
        }

        if _, _, err := net.ParseCIDR(str); err != nil {
            return fmt.Errorf("invalid CIDR block: %s", str)
        }
    }

    return nil
}
```

### Resource Lifecycle Hooks

Add custom logic at different stages:

```go
type ResourceLifecycleHooks struct{}

func (h *ResourceLifecycleHooks) PreCreate(ctx context.Context, plan *GenericResourceData) error {
    // Pre-creation validation or setup
    if plan.Get("name") == "" {
        return fmt.Errorf("name cannot be empty")
    }

    // Add computed values
    plan.Set("created_by", "terraform")
    return nil
}

func (h *ResourceLifecycleHooks) PostCreate(ctx context.Context, state *GenericResourceData) error {
    // Post-creation actions (logging, notifications, etc.)
    log.Printf("Resource %s created with ID: %s", state.Get("name"), state.Get("id"))

    // Send notification
    return h.sendNotification("resource_created", state)
}
```

### Dynamic Resource Discovery

Automatically discover and register resources from API metadata:

```go
func (f *ResourceFactory) DiscoverResourcesFromAPI(ctx context.Context) error {
    // Get API schema from metadata endpoint
    schema, err := f.client.GetAPISchema(ctx)
    if err != nil {
        return err
    }

    // Generate resource configurations from schema
    for _, endpoint := range schema.Endpoints {
        config := &ResourceConfig{
            Name:        endpoint.ResourceName,
            TypeName:    f.providerName + "_" + endpoint.ResourceName,
            Description: endpoint.Description,
            Endpoints:   endpoint.ToEndpointConfig(),
            Schema:      endpoint.ToSchemaConfig(),
        }

        if err := f.registry.RegisterResource(config); err != nil {
            return fmt.Errorf("failed to register discovered resource %s: %w", config.Name, err)
        }
    }

    return nil
}
```

## Migration from Hardcoded Providers

### Step-by-Step Migration Process

#### 1. Extract Hardcoded Configuration

**Before:**

```go
func (r *TunnelResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
    resp.TypeName = "umbrella_tunnel"
}

func (r *TunnelResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
    resp.Schema = schema.Schema{
        Description: "Manages IPSec tunnels",
        Attributes: map[string]schema.Attribute{
            "id": schema.StringAttribute{
                Computed:    true,
                Description: "Tunnel ID",
            },
            "name": schema.StringAttribute{
                Required:    true,
                Description: "Tunnel name",
            },
            // ... more attributes
        },
    }
}
```

**After:**

```yaml
# configs/resources/tunnel.yaml
resource:
  name: "tunnel"
  type_name: "umbrella_tunnel"
  description: "Manages IPSec tunnels"
  schema:
    attributes:
      id:
        type: "string"
        computed: true
        description: "Tunnel ID"
      name:
        type: "string"
        required: true
        description: "Tunnel name"
```

#### 2. Replace Manual Field Transformations

**Before:**

```go
func (r *TunnelResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
    var plan TunnelResourceModel
    resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)

    payload := map[string]interface{}{
        "deviceIp":     plan.DeviceIP.ValueString(),
        "siteOriginId": plan.SiteOriginID.ValueInt64(),
        "preSharedKey": plan.PreSharedKey.ValueString(),
        "localNetworks": extractStringList(plan.LocalNetworks),
    }

    // Make API call...
}
```

**After:**

```yaml
field_mappings:
  device_ip: "deviceIp"
  site_origin_id: "siteOriginId"
  pre_shared_key: "preSharedKey"
  local_networks: "localNetworks"
```

The generic implementation handles the transformation automatically.

#### 3. Centralize Default Values

**Before:**

```go
if tunnelType == "" {
    tunnelType = "IPSEC"
}
if status == "" {
    status = "INACTIVE"
}
```

**After:**

```yaml
defaults:
  tunnel_type: "IPSEC"
  status: "INACTIVE"
```

#### 4. Standardize API Endpoints

**Before:**

```go
createURL := fmt.Sprintf("/v2/organizations/%s/secureinternetgateway/ipsec/sites", orgID)
readURL := fmt.Sprintf("/v2/organizations/%s/secureinternetgateway/ipsec/sites/%s", orgID, resourceID)
```

**After:**

```yaml
api:
  endpoints:
    create:
      method: "POST"
      path: "/v2/organizations/{org_id}/secureinternetgateway/ipsec/sites"
    read:
      method: "GET"
      path: "/v2/organizations/{org_id}/secureinternetgateway/ipsec/sites/{id}"
```

### Maintaining Backward Compatibility

During migration, maintain backward compatibility:

```go
// Hybrid approach during migration
func (p *Provider) Resources(_ context.Context) []func() resource.Resource {
    resources := []func() resource.Resource{}

    // Legacy hardcoded resources (during transition)
    resources = append(resources, func() resource.Resource {
        return &LegacyTunnelResource{client: p.client}
    })

    // New generic resources
    factory := NewResourceFactory("umbrella", p.client)
    registry := NewResourceRegistry(factory)
    registry.RegisterBuiltInResources()

    resources = append(resources, registry.GetResourceConstructors()...)

    return resources
}
```

## Testing and Validation

### Configuration Validation

Validate configurations before runtime:

```go
func ValidateResourceConfig(config *ResourceConfig) error {
    if config.Name == "" {
        return fmt.Errorf("resource name is required")
    }

    if config.TypeName == "" {
        return fmt.Errorf("resource type_name is required")
    }

    // Validate endpoints
    if config.Endpoints.Create == "" || config.Endpoints.Read == "" {
        return fmt.Errorf("create and read endpoints are required")
    }

    // Validate schema has ID attribute
    if _, hasID := config.Schema.Attributes["id"]; !hasID {
        return fmt.Errorf("schema must include an 'id' attribute")
    }

    return nil
}
```

### Unit Testing

Test resource configurations and behavior:

```go
func TestTunnelResourceConfig(t *testing.T) {
    config := GetTunnelResourceConfig("test")

    // Test configuration validity
    assert.NotEmpty(t, config.Name)
    assert.NotEmpty(t, config.TypeName)
    assert.NotEmpty(t, config.Description)

    // Test endpoints
    assert.Contains(t, config.Endpoints.Create, "{org_id}")
    assert.Contains(t, config.Endpoints.Read, "{id}")

    // Test schema
    idAttr := config.Schema.Attributes["id"]
    assert.True(t, idAttr.Computed)
    assert.False(t, idAttr.Required)
}

func TestGenericResourceCRUD(t *testing.T) {
    // Mock client
    mockClient := &MockClient{}
    config := GetTestResourceConfig()

    resource := NewGenericResource(config)
    resource.Configure(context.Background(), resource.ConfigureRequest{
        ProviderData: mockClient,
    }, &resource.ConfigureResponse{})

    // Test Create operation
    createReq := resource.CreateRequest{
        Plan: getTestPlan(),
    }
    createResp := &resource.CreateResponse{}

    resource.Create(context.Background(), createReq, createResp)

    assert.False(t, createResp.Diagnostics.HasError())
    // ... additional assertions
}
```

### Integration Testing

Test against real APIs:

```go
func TestRealAPIIntegration(t *testing.T) {
    if testing.Short() {
        t.Skip("skipping integration test")
    }

    // Set up real client with test credentials
    client := setupTestClient(t)
    config := GetTunnelResourceConfig("test")
    resource := NewGenericResource(config)

    // Test full CRUD lifecycle
    testResourceLifecycle(t, resource, client)
}
```

### Performance Testing

Test provider performance with multiple resources:

```go
func BenchmarkResourceCreation(b *testing.B) {
    factory := NewResourceFactory("test", mockClient)
    registry := NewResourceRegistry(factory)

    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        config := generateTestConfig(i)
        registry.RegisterResource(config)
    }
}
```

## Best Practices

### 1. Configuration Management

**✅ Do:**

- Use version control for configuration files
- Validate configurations during CI/CD
- Provide clear error messages for invalid configs
- Use consistent naming conventions
- Document configuration changes

**❌ Don't:**

- Hard-code values that could be configurable
- Skip validation in production
- Use unclear or inconsistent field names
- Mix configuration concerns in single files

### 2. Field Mappings and Transformations

**✅ Do:**

- Use consistent naming conventions (snake_case for Terraform, camelCase for APIs)
- Document field transformation logic
- Handle edge cases in transformations
- Provide meaningful validation errors
- Test field mappings thoroughly

**❌ Don't:**

- Create complex transformation logic in configuration
- Ignore data type conversions
- Skip validation of transformed data
- Use ambiguous field mappings

### 3. Error Handling

**✅ Do:**

- Provide context-rich error messages
- Include resource type and operation in errors
- Log important events for debugging
- Handle API rate limits gracefully
- Implement proper retry logic

**❌ Don't:**

- Expose internal implementation details in errors
- Ignore error context
- Skip logging of important operations
- Assume APIs are always available

### 4. Security

**✅ Do:**

- Mark sensitive fields as sensitive in schema
- Use secure credential storage (environment variables)
- Implement proper token refresh for OAuth2
- Validate input data to prevent injection attacks
- Log security-relevant events

**❌ Don't:**

- Log sensitive information
- Hard-code credentials in configuration
- Skip input validation
- Use deprecated authentication methods

### 5. Performance

**✅ Do:**

- Implement connection pooling for HTTP clients
- Use appropriate timeouts and retry logic
- Cache authentication tokens appropriately
- Batch API calls when possible
- Monitor resource creation/update times

**❌ Don't:**

- Make unnecessary API calls
- Skip timeout configuration
- Ignore rate limiting
- Create new connections for each request

## Troubleshooting

### Common Issues and Solutions

#### 1. Configuration Loading Errors

**Problem**: Configuration files not loading properly

**Solutions:**

```bash
# Verify file exists and has correct permissions
ls -la configs/resources/
chmod 644 configs/resources/*.yaml

# Validate YAML syntax
yamllint configs/resources/user.yaml

# Check file encoding
file configs/resources/user.yaml
```

#### 2. Authentication Failures

**Problem**: API authentication failing

**Debugging Steps:**

```go
// Enable debug logging
client := NewBackwardCompatClient(config)
client.SetDebug(true)

// Check token expiration
if token.ExpiresAt.Before(time.Now()) {
    log.Printf("Token expired at: %v", token.ExpiresAt)
}

// Verify credentials
log.Printf("Using client ID: %s", maskedClientID)
```

#### 3. Field Mapping Issues

**Problem**: Data not transforming correctly between Terraform and API

**Debugging:**

```go
func (r *GenericResource) debugFieldMapping(tfData map[string]interface{}) {
    log.Printf("TF Data: %+v", tfData)

    apiData := r.mapToAPI(tfData)
    log.Printf("API Data: %+v", apiData)

    reverseData := r.mapFromAPI(apiData)
    log.Printf("Reverse Data: %+v", reverseData)
}
```

#### 4. Schema Generation Problems

**Problem**: Terraform schema not generating correctly

**Solutions:**

```go
// Validate attribute configuration
for name, attr := range config.Schema.Attributes {
    if attr.Required && attr.Optional {
        return fmt.Errorf("attribute %s cannot be both required and optional", name)
    }
    if attr.Computed && attr.Required {
        return fmt.Errorf("attribute %s cannot be both computed and required", name)
    }
}
```

#### 5. API Endpoint Issues

**Problem**: API calls failing with wrong URLs

**Debugging:**

```go
func (r *GenericResource) debugEndpoints(params map[string]string) {
    for op, template := range map[string]string{
        "create": r.config.Endpoints.Create,
        "read":   r.config.Endpoints.Read,
        "update": r.config.Endpoints.Update,
        "delete": r.config.Endpoints.Delete,
    } {
        url := r.buildEndpointURL(template, params)
        log.Printf("%s URL: %s", op, url)
    }
}
```

### Debug Mode Configuration

Enable comprehensive debugging:

```yaml
# configs/provider.yaml
provider:
  # ... other config

  debug:
    enabled: true
    log_requests: true
    log_responses: true
    mask_sensitive: true
    log_level: "DEBUG"
```

```go
// In provider code
if config.Debug.Enabled {
    client.SetDebug(true)
    client.SetRequestLogging(config.Debug.LogRequests)
    client.SetResponseLogging(config.Debug.LogResponses)
}
```

## Performance Considerations

### HTTP Client Optimization

```go
// Optimize HTTP client for performance
func NewOptimizedClient(config *Config) *BackwardCompatClient {
    transport := &http.Transport{
        MaxIdleConns:       100,
        MaxIdleConnsPerHost: 10,
        IdleConnTimeout:    90 * time.Second,
        DisableCompression: false,
    }

    client := &http.Client{
        Transport: transport,
        Timeout:   30 * time.Second,
    }

    return &BackwardCompatClient{
        client: client,
        config: config,
    }
}
```

### Resource Registration Optimization

```go
// Lazy loading of resource configurations
type LazyResourceRegistry struct {
    factory     *ResourceFactory
    configPaths map[string]string
    resources   map[string]*ResourceConfig
    loaded      map[string]bool
}

func (r *LazyResourceRegistry) getResource(name string) (*ResourceConfig, error) {
    if !r.loaded[name] {
        config, err := LoadResourceConfigFromFile(r.configPaths[name])
        if err != nil {
            return nil, err
        }
        r.resources[name] = config
        r.loaded[name] = true
    }

    return r.resources[name], nil
}
```

### Caching Strategies

```go
// Cache API responses for read-heavy operations
type CachingClient struct {
    *BackwardCompatClient
    cache   map[string]CacheEntry
    cacheTTL time.Duration
}

func (c *CachingClient) Get(ctx context.Context, path string) (*http.Response, error) {
    // Check cache first
    if entry, exists := c.cache[path]; exists {
        if time.Now().Before(entry.ExpiresAt) {
            return entry.Response, nil
        }
    }

    // Make API call and cache response
    resp, err := c.BackwardCompatClient.Get(ctx, path)
    if err == nil {
        c.cache[path] = CacheEntry{
            Response:  resp,
            ExpiresAt: time.Now().Add(c.cacheTTL),
        }
    }

    return resp, err
}
```

---

This comprehensive guide provides everything needed to understand, implement, and maintain the generic Terraform provider scaffolding system. Use it as a reference throughout your provider development journey.
