# Authentication Methods Guide

This guide covers all supported authentication methods in the Generic REST API Provider Scaffolding. The scaffolding provides a flexible authentication framework that supports multiple methods through configuration, with built-in token management and refresh capabilities.

## Table of Contents

1. [Overview](#overview)
2. [OAuth2 Client Credentials](#oauth2-client-credentials)
3. [API Key Authentication](#api-key-authentication)
4. [Bearer Token Authentication](#bearer-token-authentication)
5. [Basic Authentication](#basic-authentication)
6. [Custom Authentication](#custom-authentication)
7. [Configuration Examples](#configuration-examples)
8. [Security Best Practices](#security-best-practices)
9. [Troubleshooting](#troubleshooting)

## Overview

The authentication system uses a provider-based architecture where different authentication methods are implemented as providers that conform to a common interface. This allows for easy extension and customization while providing consistent behavior across all methods.

### Authentication Flow

1. **Configuration**: Authentication method configured in provider.yaml
2. **Provider Registration**: Authentication provider registered with the system
3. **Token Acquisition**: Provider authenticates and returns token
4. **Request Injection**: Token automatically injected into API requests
5. **Token Refresh**: Automatic token refresh when expired
6. **Error Handling**: Authentication errors handled gracefully

### Supported Methods

| Method                    | Use Case                            | Token Refresh   | Security Level |
| ------------------------- | ----------------------------------- | --------------- | -------------- |
| OAuth2 Client Credentials | Service-to-service APIs             | ✅ Automatic    | High           |
| API Key                   | Simple APIs, development            | ❌ Static       | Medium         |
| Bearer Token              | APIs with external token management | ❌ Static       | Medium         |
| Basic Auth                | Legacy APIs, simple setups          | ❌ Static       | Low            |
| Custom                    | Proprietary authentication schemes  | ✅ Configurable | Variable       |

## OAuth2 Client Credentials

The most common authentication method for service-to-service API communication. Provides automatic token management with refresh capabilities.

### Provider Configuration

```yaml
# configs/provider.yaml
provider:
  name: "myapi"

  api:
    base_url: "https://api.example.com"

  authentication:
    type: "oauth2_client_credentials"
    config:
      token_url: "/oauth/token"
      scopes: ["read", "write", "admin"]
      timeout: "30s"
      retry_attempts: 3

  provider_schema:
    attributes:
      api_key:
        type: "string"
        required: true
        sensitive: true
        description: "OAuth2 Client ID"
      api_secret:
        type: "string"
        required: true
        sensitive: true
        description: "OAuth2 Client Secret"
      org_id:
        type: "string"
        required: true
        description: "Organization ID"
```

### Terraform Configuration

```hcl
provider "myapi" {
  api_key    = var.oauth2_client_id      # Client ID
  api_secret = var.oauth2_client_secret  # Client Secret
  org_id     = var.organization_id
}
```

### Environment Variables

```bash
export TF_VAR_oauth2_client_id="your-client-id"
export TF_VAR_oauth2_client_secret="your-client-secret"
export TF_VAR_organization_id="your-org-id"
```

### OAuth2 Flow Details

1. **Token Request**: POST to token_url with client credentials
2. **Response Processing**: Extract access_token and expires_in
3. **Token Storage**: Cache token with expiration time
4. **Request Authentication**: Add "Authorization: Bearer {token}" header
5. **Automatic Refresh**: Refresh token before expiration

### Advanced OAuth2 Configuration

```yaml
authentication:
  type: "oauth2_client_credentials"
  config:
    token_url: "/oauth/token"
    scopes: ["read", "write"]

    # Advanced options
    audience: "https://api.example.com" # Optional audience parameter
    grant_type: "client_credentials" # Custom grant type
    token_refresh_buffer: "300s" # Refresh 5 minutes before expiry
    max_retries: 3 # Token request retries
    backoff_strategy: "exponential" # Retry backoff strategy

    # Custom token request parameters
    additional_params:
      resource: "https://api.example.com"
      custom_field: "custom_value"

    # Custom headers for token requests
    headers:
      User-Agent: "MyApp/1.0.0"
      X-Custom-Header: "custom-value"
```

## API Key Authentication

Simple authentication using a static API key, commonly used for development and simpler APIs.

### Header-Based API Key

```yaml
# configs/provider.yaml
authentication:
  type: "api_key"
  config:
    method: "header"
    header_name: "X-API-Key"

    # Optional: Custom header format
    header_format: "Bearer {key}" # Default: "{key}"
```

### Query Parameter API Key

```yaml
authentication:
  type: "api_key"
  config:
    method: "query"
    query_param: "api_key"
```

### Terraform Configuration

```hcl
provider "myapi" {
  api_key = var.api_key  # The actual API key
  org_id  = var.org_id
}
```

### Multiple API Keys

For APIs requiring multiple keys:

```yaml
authentication:
  type: "api_key"
  config:
    method: "header"
    keys:
      primary:
        header_name: "X-API-Key"
        source: "api_key" # From provider.api_key
      secondary:
        header_name: "X-API-Secret"
        source: "api_secret" # From provider.api_secret
```

```hcl
provider "myapi" {
  api_key    = var.primary_api_key
  api_secret = var.secondary_api_key
  org_id     = var.org_id
}
```

## Bearer Token Authentication

For APIs that accept pre-existing bearer tokens (JWT, opaque tokens, etc.).

### Basic Bearer Token

```yaml
authentication:
  type: "bearer_token"
  config:
    token_source: "config" # Token comes from provider configuration
```

```hcl
provider "myapi" {
  api_key = var.bearer_token  # The actual bearer token
  org_id  = var.org_id
}
```

### Environment-Sourced Bearer Token

```yaml
authentication:
  type: "bearer_token"
  config:
    token_source: "environment"
    env_var: "API_BEARER_TOKEN"
```

```bash
export API_BEARER_TOKEN="your-bearer-token"
```

### JWT Token with Validation

```yaml
authentication:
  type: "bearer_token"
  config:
    token_source: "config"
    validation:
      enabled: true
      verify_expiry: true
      verify_signature: false # Set to true if you have the key

    # Optional: Token refresh URL
    refresh_url: "/auth/refresh"
    refresh_method: "POST"
```

## Basic Authentication

HTTP Basic Authentication using username and password.

### Configuration

```yaml
authentication:
  type: "basic_auth"
  config:
    username_field: "api_key" # Use api_key as username
    password_field: "api_secret" # Use api_secret as password

    # Optional: Custom encoding
    encoding: "base64" # Default: base64
```

### Terraform Configuration

```hcl
provider "myapi" {
  api_key    = var.username     # HTTP Basic username
  api_secret = var.password     # HTTP Basic password
  org_id     = var.org_id
}
```

### Advanced Basic Auth

```yaml
authentication:
  type: "basic_auth"
  config:
    username_field: "api_key"
    password_field: "api_secret"

    # Custom authentication header
    header_name: "Authorization" # Default
    header_prefix: "Basic " # Default

    # Credentials combination
    separator: ":" # Default
    case_sensitive: true # Default
```

## Custom Authentication

For proprietary or complex authentication schemes not covered by built-in methods.

### Custom Authentication Provider

First, implement the AuthProvider interface:

```go
// internal/auth/custom.go
type CustomAuthProvider struct {
    config AuthConfig
}

func (p *CustomAuthProvider) Authenticate(ctx context.Context, client *http.Client, config AuthConfig) (*AuthToken, error) {
    // Custom authentication logic
    req, err := http.NewRequestWithContext(ctx, "POST", config.GetString("auth_url"), nil)
    if err != nil {
        return nil, err
    }

    // Add custom headers, parameters, etc.
    req.Header.Set("X-Custom-Auth", config.GetString("custom_key"))
    req.Header.Set("X-Client-ID", config.GetString("client_id"))

    resp, err := client.Do(req)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()

    // Parse custom response format
    var authResp struct {
        Token   string `json:"access_token"`
        Expires int64  `json:"expires_in"`
    }

    if err := json.NewDecoder(resp.Body).Decode(&authResp); err != nil {
        return nil, err
    }

    return &AuthToken{
        Token:     authResp.Token,
        ExpiresAt: time.Now().Add(time.Duration(authResp.Expires) * time.Second),
    }, nil
}

func (p *CustomAuthProvider) RefreshToken(ctx context.Context, client *http.Client, token *AuthToken) (*AuthToken, error) {
    // Custom token refresh logic
    return p.Authenticate(ctx, client, p.config)
}

func (p *CustomAuthProvider) IsTokenValid(token *AuthToken) bool {
    return token != nil && time.Now().Before(token.ExpiresAt)
}

func (p *CustomAuthProvider) GetAuthHeader(token *AuthToken) (string, string) {
    return "Authorization", "Custom " + token.Token
}

func (p *CustomAuthProvider) RequiredFields() []string {
    return []string{"custom_key", "client_id", "auth_url"}
}

func (p *CustomAuthProvider) ValidateConfig(config AuthConfig) error {
    for _, field := range p.RequiredFields() {
        if config.GetString(field) == "" {
            return fmt.Errorf("required field %s is missing", field)
        }
    }
    return nil
}
```

### Register Custom Provider

```go
// internal/provider/provider.go
func init() {
    // Register custom authentication provider
    auth.DefaultRegistry.Register("custom", &CustomAuthProvider{})
}
```

### Configuration

```yaml
authentication:
  type: "custom"
  config:
    auth_url: "https://api.example.com/auth/custom"
    custom_key: "{api_key}" # Will be replaced with actual api_key
    client_id: "{api_secret}" # Will be replaced with actual api_secret

    # Custom configuration
    timeout: "30s"
    retry_attempts: 3
```

### Complex Custom Authentication

```yaml
authentication:
  type: "custom"
  config:
    # Multi-step authentication
    steps:
      - name: "get_session"
        method: "POST"
        url: "/auth/session"
        headers:
          X-API-Key: "{api_key}"
        extract:
          session_id: "$.session.id"

      - name: "authenticate"
        method: "POST"
        url: "/auth/login"
        headers:
          X-Session-ID: "{session_id}" # From previous step
        body:
          username: "{api_key}"
          password: "{api_secret}"
        extract:
          access_token: "$.auth.token"
          expires_in: "$.auth.expires"

    # Final token configuration
    token_field: "access_token"
    expiry_field: "expires_in"
    header_format: "Bearer {token}"
```

## Configuration Examples

### Development Environment

```yaml
# Quick setup for development
provider:
  name: "devapi"
  api:
    base_url: "https://dev-api.example.com"

  authentication:
    type: "api_key"
    config:
      method: "header"
      header_name: "X-API-Key"
```

### Production Environment

```yaml
# Secure setup for production
provider:
  name: "prodapi"
  api:
    base_url: "https://api.example.com"
    timeout: "60s"
    retry_attempts: 5

  authentication:
    type: "oauth2_client_credentials"
    config:
      token_url: "/oauth/v2/token"
      scopes: ["api:read", "api:write"]
      token_refresh_buffer: "600s" # 10 minutes
      max_retries: 3
```

### Multi-Environment Configuration

```yaml
# Use environment-specific settings
provider:
  name: "myapi"
  api:
    base_url: "${API_BASE_URL}" # Environment variable

  authentication:
    type: "${AUTH_METHOD}" # oauth2_client_credentials or api_key
    config:
      # OAuth2 config (used if AUTH_METHOD=oauth2_client_credentials)
      token_url: "/oauth/token"
      scopes: ["read", "write"]

      # API Key config (used if AUTH_METHOD=api_key)
      method: "header"
      header_name: "X-API-Key"
```

## Security Best Practices

### 1. Credential Management

**✅ Do:**

```bash
# Use environment variables
export TF_VAR_api_key="$(vault kv get -field=client_id secret/api/prod)"
export TF_VAR_api_secret="$(vault kv get -field=client_secret secret/api/prod)"

# Use Terraform Cloud workspace variables (sensitive)
# Or use AWS Secrets Manager, Azure Key Vault, etc.
```

**❌ Don't:**

```hcl
# Never hardcode credentials
provider "myapi" {
  api_key    = "hardcoded-key-123"  # DON'T DO THIS
  api_secret = "hardcoded-secret"   # DON'T DO THIS
}
```

### 2. Token Security

**✅ Do:**

- Use short-lived tokens with automatic refresh
- Implement proper token storage and cleanup
- Log authentication events (without sensitive data)
- Validate token expiration

**❌ Don't:**

- Log tokens or credentials
- Use overly broad scopes
- Skip token validation
- Store tokens in version control

### 3. Network Security

```yaml
# Secure authentication configuration
authentication:
  type: "oauth2_client_credentials"
  config:
    token_url: "/oauth/token"

    # Security settings
    tls_verify: true # Verify SSL certificates
    min_tls_version: "1.2" # Minimum TLS version
    timeout: "30s" # Reasonable timeout

    # Rate limiting
    rate_limit:
      requests_per_minute: 60
      burst: 10
```

### 4. Audit and Monitoring

```yaml
# Enable authentication monitoring
provider:
  authentication:
    type: "oauth2_client_credentials"
    config:
      # ... other config

      # Monitoring
      metrics:
        enabled: true
        auth_success_counter: "auth_success_total"
        auth_failure_counter: "auth_failure_total"
        token_refresh_counter: "token_refresh_total"

      # Logging
      logging:
        auth_attempts: true
        token_refresh: true
        mask_sensitive: true # Mask tokens in logs
```

## Troubleshooting

### Common Authentication Issues

#### 1. OAuth2 Token Request Failures

**Problem**: OAuth2 authentication failing

**Debug Steps:**

```bash
# Enable debug logging
export TF_LOG=DEBUG

# Check token endpoint
curl -X POST https://api.example.com/oauth/token \
  -H "Content-Type: application/x-www-form-urlencoded" \
  -d "grant_type=client_credentials&client_id=YOUR_ID&client_secret=YOUR_SECRET"
```

**Common Solutions:**

- Verify client ID and secret
- Check token URL endpoint
- Ensure proper Content-Type header
- Validate scope permissions

#### 2. API Key Authentication Issues

**Problem**: API key not working

**Debug Steps:**

```bash
# Test API key directly
curl -H "X-API-Key: YOUR_KEY" https://api.example.com/test

# Check header name and format
curl -H "Authorization: Bearer YOUR_KEY" https://api.example.com/test
```

**Common Solutions:**

- Verify API key is active
- Check correct header name
- Validate key format (Bearer prefix, etc.)

#### 3. Token Expiration Problems

**Problem**: Frequent authentication failures

**Debug Configuration:**

```yaml
authentication:
  type: "oauth2_client_credentials"
  config:
    token_url: "/oauth/token"
    token_refresh_buffer: "300s" # Increase buffer

    # Debug settings
    debug:
      log_token_refresh: true
      log_token_expiry: true
```

#### 4. Custom Authentication Issues

**Problem**: Custom authentication not working

**Debug Code:**

```go
func (p *CustomAuthProvider) Authenticate(ctx context.Context, client *http.Client, config AuthConfig) (*AuthToken, error) {
    // Add debug logging
    log.Printf("Starting custom authentication")
    log.Printf("Auth URL: %s", config.GetString("auth_url"))

    // ... authentication logic

    if token == nil {
        log.Printf("Authentication failed: no token received")
        return nil, fmt.Errorf("authentication failed")
    }

    log.Printf("Authentication successful, token expires at: %v", token.ExpiresAt)
    return token, nil
}
```

### Authentication Testing

Create test configurations to validate authentication:

```go
// Test OAuth2 authentication
func TestOAuth2Authentication(t *testing.T) {
    config := AuthConfig{
        "token_url":     "https://httpbin.org/post",
        "client_id":     "test-client",
        "client_secret": "test-secret",
    }

    provider := &OAuth2ClientCredentialsProvider{}
    client := &http.Client{Timeout: 30 * time.Second}

    token, err := provider.Authenticate(context.Background(), client, config)

    assert.NoError(t, err)
    assert.NotNil(t, token)
    assert.NotEmpty(t, token.Token)
}
```

### Performance Monitoring

Monitor authentication performance:

```go
// Add metrics to authentication providers
type MetricsAuthProvider struct {
    AuthProvider
    metrics *AuthMetrics
}

func (p *MetricsAuthProvider) Authenticate(ctx context.Context, client *http.Client, config AuthConfig) (*AuthToken, error) {
    start := time.Now()
    defer func() {
        p.metrics.AuthDuration.Observe(time.Since(start).Seconds())
    }()

    token, err := p.AuthProvider.Authenticate(ctx, client, config)
    if err != nil {
        p.metrics.AuthFailures.Inc()
        return nil, err
    }

    p.metrics.AuthSuccesses.Inc()
    return token, nil
}
```

---

This guide covers all authentication methods supported by the Generic REST API Provider Scaffolding. Use the appropriate method based on your API's authentication requirements and security needs.
