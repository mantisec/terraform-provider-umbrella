# Authentication Framework Guide

## Overview

The Enhanced Terraform Provider Framework includes a powerful, pluggable authentication system that supports multiple authentication methods across different API endpoints. This framework enables you to:

- Use different authentication methods for different APIs
- Seamlessly integrate with various authentication systems
- Securely manage credentials through environment variables
- Implement custom authentication flows
- Handle token refresh and caching automatically

## Authentication Architecture

### Framework Components

```mermaid
graph TD
    A[Provider Configuration] --> B[Authentication Manager]
    B --> C[Auth Provider Factory]
    C --> D[Auth Provider Registry]

    D --> E[Built-in Providers]
    E --> F[OAuth2 Provider]
    E --> G[API Key Provider]
    E --> H[Bearer Token Provider]
    E --> I[Basic Auth Provider]
    E --> J[Custom Provider]

    B --> K[Auth Context Manager]
    K --> L[Token Cache]
    K --> M[Refresh Scheduler]
    K --> N[Multi-API Context]
```

### Core Concepts

- **Authentication Providers**: Pluggable modules that implement specific authentication methods
- **API References**: Link authentication providers to specific API endpoints
- **Auth Context**: Runtime context containing provider data and environment variables
- **Token Management**: Automatic token caching, refresh, and expiration handling
- **Multi-API Support**: Different authentication methods per API endpoint

## Supported Authentication Methods

### 1. OAuth2 Client Credentials

The most comprehensive authentication method supporting full OAuth2 client credentials flow.

#### Basic Configuration

```yaml
authentication:
  providers:
    oauth2_primary:
      type: "oauth2_client_credentials"
      api_ref: "primary"
      config:
        token_url: "/auth/v2/token"
        scopes: ["read", "write"]
```

#### Complete Configuration

```yaml
authentication:
  providers:
    oauth2_primary:
      type: "oauth2_client_credentials"
      api_ref: "primary"
      timeout: "30s"
      config:
        # OAuth2 Parameters
        token_url: "/auth/v2/token" # Token endpoint (relative to base_url)
        scopes: ["read", "write", "admin"] # OAuth2 scopes
        audience: "https://api.umbrella.com" # Token audience
        grant_type: "client_credentials" # Grant type (default)

        # Token Management
        token_cache_duration: "3300s" # Cache tokens for 55 minutes
        token_refresh_threshold: "300s" # Refresh 5 minutes before expiry

        # Additional Parameters
        extra_params:
          resource: "api://umbrella" # Additional token parameters
          tenant: "production"

        # Custom Headers
        custom_headers:
          User-Agent: "terraform-provider/2.0.0"
          X-Client-Version: "2.0.0"

        # Network Settings
        max_retries: 3
        backoff_strategy: "exponential"
```

#### Environment Variables

```bash
# Required OAuth2 credentials
export UMBRELLA_CLIENT_ID="your-oauth2-client-id"
export UMBRELLA_CLIENT_SECRET="your-oauth2-client-secret"

# Optional OAuth2 configuration
export UMBRELLA_TOKEN_URL="/auth/v2/token"
export UMBRELLA_OAUTH_SCOPES="read,write,admin"
export UMBRELLA_OAUTH_AUDIENCE="https://api.umbrella.com"
```

#### Terraform Provider Schema

```yaml
provider_schema:
  attributes:
    client_id:
      type: "string"
      required: true
      sensitive: true
      description: "OAuth2 Client ID"
      env_var: "UMBRELLA_CLIENT_ID"
    client_secret:
      type: "string"
      required: true
      sensitive: true
      description: "OAuth2 Client Secret"
      env_var: "UMBRELLA_CLIENT_SECRET"
```

### 2. API Key Authentication

Simple and flexible API key authentication supporting multiple delivery methods.

#### Header-Based API Key

```yaml
authentication:
  providers:
    api_key_header:
      type: "api_key"
      api_ref: "primary"
      config:
        method: "header" # Place key in header
        header_name: "Authorization" # Header name
        prefix: "Bearer " # Optional prefix
        key_field_name: "api_key" # Provider field name
```

#### Query Parameter API Key

```yaml
authentication:
  providers:
    api_key_query:
      type: "api_key"
      api_ref: "reporting"
      config:
        method: "query" # Place key in query string
        query_param_name: "apikey" # Query parameter name
        key_field_name: "reporting_api_key" # Provider field name
```

#### Body-Based API Key

```yaml
authentication:
  providers:
    api_key_body:
      type: "api_key"
      api_ref: "webhooks"
      config:
        method: "body" # Place key in request body
        body_field_name: "api_key" # Body field name
        key_field_name: "webhook_key" # Provider field name
```

#### Advanced API Key Configuration

```yaml
authentication:
  providers:
    api_key_advanced:
      type: "api_key"
      api_ref: "primary"
      config:
        method: "header"
        header_name: "X-API-Key"
        prefix: "Key "
        suffix: ":v1" # Optional suffix
        format: "base64" # Encode key as base64
        key_field_name: "encoded_api_key"
```

#### Environment Variables

```bash
# API Key credentials
export UMBRELLA_API_KEY="your-api-key-here"
export UMBRELLA_REPORTING_API_KEY="reporting-key-123"
export UMBRELLA_WEBHOOK_KEY="webhook-secret-456"
```

### 3. Bearer Token Authentication

Simple bearer token authentication for APIs that use static tokens.

#### Configuration

```yaml
authentication:
  providers:
    bearer_token:
      type: "bearer_token"
      api_ref: "monitoring"
      config:
        token_field_name: "bearer_token" # Provider field name
        header_name: "Authorization" # Header name (default)
        prefix: "Bearer " # Token prefix (default)
```

#### Custom Bearer Token

```yaml
authentication:
  providers:
    custom_bearer:
      type: "bearer_token"
      api_ref: "metrics"
      config:
        token_field_name: "metrics_token"
        header_name: "X-Auth-Token" # Custom header
        prefix: "Token " # Custom prefix
```

#### Environment Variables

```bash
export UMBRELLA_BEARER_TOKEN="your-bearer-token-here"
export UMBRELLA_METRICS_TOKEN="metrics-token-123"
```

### 4. Basic Authentication

HTTP Basic Authentication with username and password.

#### Configuration

```yaml
authentication:
  providers:
    basic_auth:
      type: "basic_auth"
      api_ref: "legacy"
      config:
        username_field: "username" # Provider field for username
        password_field: "password" # Provider field for password
        header_name: "Authorization" # Header name (default)
        encoding: "base64" # Encoding method (default)
```

#### Environment Variables

```bash
export UMBRELLA_USERNAME="your-username"
export UMBRELLA_PASSWORD="your-password"
```

### 5. Custom Authentication

Extensible custom authentication for complex authentication flows.

#### Configuration

```yaml
authentication:
  providers:
    custom_saml:
      type: "custom"
      api_ref: "enterprise"
      config:
        auth_function: "saml_sso_flow" # Custom function name
        parameters:
          saml_endpoint: "https://sso.company.com/saml"
          entity_id: "terraform-provider"
          certificate_path: "/etc/ssl/saml.crt"
          private_key_path: "/etc/ssl/saml.key"
```

#### Custom JWT Authentication

```yaml
authentication:
  providers:
    custom_jwt:
      type: "custom"
      api_ref: "microservices"
      config:
        auth_function: "jwt_token_flow"
        parameters:
          jwt_secret_field: "jwt_secret"
          issuer: "terraform-provider"
          audience: "microservices-api"
          expiration_minutes: 60
```

## Multi-API Authentication

### Different Auth Methods per API

```yaml
apis:
  management:
    base_url: "https://management.api.umbrella.com"
    timeout: "30s"

  reporting:
    base_url: "https://reports.api.umbrella.com"
    timeout: "60s"

  webhooks:
    base_url: "https://webhooks.api.umbrella.com"
    timeout: "15s"

authentication:
  providers:
    # OAuth2 for management API
    oauth2_mgmt:
      type: "oauth2_client_credentials"
      api_ref: "management"
      config:
        token_url: "/auth/v2/token"
        scopes: ["read", "write", "admin"]

    # API Key for reporting API
    api_key_reports:
      type: "api_key"
      api_ref: "reporting"
      config:
        method: "header"
        header_name: "X-API-Key"
        prefix: "Bearer "

    # Basic Auth for webhooks API
    basic_webhooks:
      type: "basic_auth"
      api_ref: "webhooks"
      config:
        username_field: "webhook_username"
        password_field: "webhook_password"

  # Default authentication per API
  defaults:
    management: "oauth2_mgmt"
    reporting: "api_key_reports"
    webhooks: "basic_webhooks"
```

### Resource-Level Auth Override

```yaml
resources:
  tunnel:
    api_bindings:
      primary_crud:
        api_ref: "management"
        auth_override: "oauth2_mgmt" # Override default auth

      monitoring:
        api_ref: "reporting"
        auth_override: "api_key_reports" # Different auth for monitoring
```

## Security Best Practices

### Credential Management

#### Environment Variables (Recommended)

```bash
# Production credentials
export UMBRELLA_CLIENT_ID="$(vault kv get -field=client_id secret/umbrella)"
export UMBRELLA_CLIENT_SECRET="$(vault kv get -field=client_secret secret/umbrella)"

# Development credentials
export UMBRELLA_CLIENT_ID="dev-client-id"
export UMBRELLA_CLIENT_SECRET="dev-client-secret"
```

#### Secure Configuration

```yaml
authentication:
  providers:
    oauth2_primary:
      config:
        # Never hardcode secrets in configuration
        token_url: "/auth/v2/token"
        scopes: ["read", "write"]
        # Credentials come from provider schema + env vars

provider_schema:
  attributes:
    client_id:
      type: "string"
      required: true
      sensitive: true # Mark as sensitive
      env_var: "UMBRELLA_CLIENT_ID" # Environment variable binding
    client_secret:
      type: "string"
      required: true
      sensitive: true # Mark as sensitive
      env_var: "UMBRELLA_CLIENT_SECRET" # Environment variable binding
```

### Token Security

#### OAuth2 Token Management

```yaml
authentication:
  providers:
    oauth2_secure:
      config:
        token_cache_duration: "3300s" # Cache for 55 minutes (5min buffer)
        token_refresh_threshold: "300s" # Refresh 5 minutes before expiry
        max_retries: 3 # Retry failed token requests
        backoff_strategy: "exponential" # Exponential backoff
```

#### API Key Rotation

```yaml
authentication:
  providers:
    api_key_rotated:
      type: "api_key"
      config:
        key_field_name: "current_api_key"
        # Implement key rotation through environment variables
        # Use external rotation system to update UMBRELLA_CURRENT_API_KEY
```

### Network Security

#### TLS Configuration

```yaml
apis:
  secure_primary:
    base_url: "https://api.umbrella.com"
    tls:
      min_version: "1.2" # Minimum TLS version
      cert_file: "/etc/ssl/client.crt" # Client certificate
      key_file: "/etc/ssl/client.key" # Client private key
      ca_file: "/etc/ssl/ca.crt" # Custom CA certificate
      insecure_skip_verify: false # Never skip verification in prod
```

## Authentication Troubleshooting

### Common Issues and Solutions

#### OAuth2 Token Issues

**Problem**: `invalid_client` error

```yaml
# Solution: Verify client credentials and token URL
authentication:
  providers:
    oauth2_debug:
      config:
        token_url: "/auth/v2/token" # Verify correct endpoint
        # Check client_id and client_secret environment variables
```

**Problem**: `insufficient_scope` error

```yaml
# Solution: Add required scopes
authentication:
  providers:
    oauth2_scoped:
      config:
        scopes: ["read", "write", "admin"] # Add all required scopes
```

#### API Key Issues

**Problem**: `401 Unauthorized` with API key

```yaml
# Solution: Verify API key format and location
authentication:
  providers:
    api_key_debug:
      type: "api_key"
      config:
        method: "header" # Try different methods
        header_name: "Authorization" # Verify header name
        prefix: "Bearer " # Check prefix requirement
```

#### Environment Variable Issues

**Problem**: Environment variables not being read

```bash
# Solution: Verify environment variables are set
echo $UMBRELLA_CLIENT_ID
echo $UMBRELLA_CLIENT_SECRET

# Check for typos in variable names
env | grep UMBRELLA
```

### Debug Configuration

#### Enable Authentication Logging

```yaml
provider:
  global:
    request_middleware:
      - type: "logging"
        config:
          log_requests: true
          log_responses: false # Don't log responses (may contain tokens)
          mask_sensitive: true # Mask sensitive data
          log_level: "debug"
```

#### Test Authentication

```bash
# Test OAuth2 token acquisition
curl -X POST "https://api.umbrella.com/auth/v2/token" \
  -H "Content-Type: application/x-www-form-urlencoded" \
  -d "grant_type=client_credentials&client_id=${UMBRELLA_CLIENT_ID}&client_secret=${UMBRELLA_CLIENT_SECRET}&scope=read write"

# Test API key authentication
curl -X GET "https://api.umbrella.com/v2/test" \
  -H "Authorization: Bearer ${UMBRELLA_API_KEY}"
```

## Advanced Authentication Scenarios

### Multi-Tenant Authentication

```yaml
authentication:
  providers:
    # Primary tenant OAuth2
    oauth2_tenant_a:
      type: "oauth2_client_credentials"
      api_ref: "primary"
      config:
        token_url: "/auth/v2/token"
        extra_params:
          tenant: "tenant-a"

    # Secondary tenant OAuth2
    oauth2_tenant_b:
      type: "oauth2_client_credentials"
      api_ref: "primary"
      config:
        token_url: "/auth/v2/token"
        extra_params:
          tenant: "tenant-b"

provider_schema:
  attributes:
    tenant_id:
      type: "string"
      required: true
      description: "Tenant identifier"
      env_var: "UMBRELLA_TENANT_ID"
```

### Environment-Based Authentication

```yaml
# configs/environments/development.yaml
authentication:
  providers:
    oauth2_dev:
      config:
        token_url: "/auth/dev/token"
        audience: "https://dev-api.umbrella.com"

# configs/environments/production.yaml
authentication:
  providers:
    oauth2_prod:
      config:
        token_url: "/auth/v2/token"
        audience: "https://api.umbrella.com"
        extra_params:
          environment: "production"
```

### Failover Authentication

```yaml
authentication:
  providers:
    # Primary authentication
    oauth2_primary:
      type: "oauth2_client_credentials"
      api_ref: "primary"
      config:
        token_url: "/auth/v2/token"
        max_retries: 3

    # Fallback authentication
    api_key_fallback:
      type: "api_key"
      api_ref: "primary"
      config:
        method: "header"
        header_name: "X-API-Key"

  # Fallback configuration
  fallback:
    primary: ["oauth2_primary", "api_key_fallback"]
```

## Performance Considerations

### Token Caching

```yaml
authentication:
  providers:
    oauth2_cached:
      config:
        token_cache_duration: "3300s" # Cache for 55 minutes
        token_refresh_threshold: "300s" # Refresh with 5-minute buffer
        # Reduces token requests by ~95%
```

### Connection Pooling

```yaml
apis:
  primary:
    connection_pool:
      max_idle_conns: 10 # Reuse connections
      max_conns_per_host: 20 # Connection limit
      idle_conn_timeout: "90s" # Keep connections alive
```

### Concurrent Authentication

```yaml
authentication:
  providers:
    oauth2_concurrent:
      config:
        max_concurrent_token_requests: 1 # Prevent token request races
        token_request_timeout: "30s" # Timeout for token requests
```

## Migration from Legacy Authentication

### Before (Legacy)

```go
// Hard-coded OAuth2 implementation
client, err := NewAPIClient(ctx, apiKey, apiSecret, orgID, baseURL)
```

### After (Enhanced)

```yaml
# Flexible, configuration-driven
authentication:
  providers:
    oauth2_primary:
      type: "oauth2_client_credentials"
      api_ref: "primary"
      config:
        token_url: "/auth/v2/token"
        scopes: ["read", "write"]

provider_schema:
  attributes:
    client_id:
      env_var: "UMBRELLA_CLIENT_ID"
    client_secret:
      env_var: "UMBRELLA_CLIENT_SECRET"
```

## Testing Authentication

### Unit Testing

```bash
# Test OAuth2 provider
go test ./internal/provider -run TestOAuth2Provider

# Test API Key provider
go test ./internal/provider -run TestAPIKeyProvider

# Test authentication manager
go test ./internal/provider -run TestAuthenticationManager
```

### Integration Testing

```bash
# Test multi-API authentication
go test ./tests/integration -run TestMultiAPIAuthentication

# Test environment variable integration
go test ./tests/integration -run TestAuthenticationEnvironment
```

## Support Resources

- **Enhanced User Guide**: [`docs/enhanced-provider-guide.md`](enhanced-provider-guide.md)
- **Configuration Reference**: [`docs/enhanced-configuration-reference.md`](enhanced-configuration-reference.md)
- **Migration Guide**: [`docs/migration-guide.md`](migration-guide.md)
- **Best Practices**: [`docs/best-practices.md`](best-practices.md)
- **Troubleshooting Guide**: [`docs/troubleshooting-guide.md`](troubleshooting-guide.md)

The authentication framework provides enterprise-grade security with the flexibility to adapt to any authentication requirement while maintaining ease of use and operational simplicity.
