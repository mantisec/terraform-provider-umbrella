# Enhanced Configuration Reference

## Overview

This document provides a comprehensive reference for the Enhanced Terraform Provider Framework configuration format. The configuration is defined in YAML and supports a wide range of features including dynamic schema generation, multi-API management, pluggable authentication, and environment variable interpolation.

## Configuration File Structure

The provider configuration follows a hierarchical structure:

```yaml
# Top-level provider information
provider:
  metadata: {} # Provider identity and metadata
  apis: {} # API endpoint definitions
  authentication: {} # Authentication configurations
  provider_schema: {} # Dynamic provider schema
  resources: {} # Resource configurations
  global: {} # Global settings
  environment: {} # Environment variable handling
  extensions: {} # Extension points
```

## Provider Configuration

### Provider Metadata Block

Defines basic provider metadata and behavior:

```yaml
provider:
  metadata:
    name: "umbrella" # Provider name (required)
    version: "2.0.0" # Provider version (required)
    description: "Cisco Umbrella Terraform Provider" # Provider description
    namespace: "terraform-providers" # Optional namespace
```

#### Metadata Fields Reference

| Field         | Type   | Required | Description                                   |
| ------------- | ------ | -------- | --------------------------------------------- |
| `name`        | string | Yes      | Provider name used for registration           |
| `version`     | string | Yes      | Provider version for tracking                 |
| `description` | string | No       | Human-readable provider description           |
| `namespace`   | string | No       | Provider namespace for multi-provider support |

## Authentication Configuration

### Authentication Framework Structure

```yaml
authentication:
  providers: # Named authentication configurations
    auth_name:
      type: string # Authentication type
      api_ref: string # Reference to API configuration
      config: {} # Type-specific configuration
      timeout: duration # Optional timeout override
  defaults: # Default auth provider per API
    api_name: auth_name
```

### OAuth2 Client Credentials

Complete OAuth2 authentication configuration:

```yaml
authentication:
  providers:
    oauth2_primary:
      type: "oauth2_client_credentials"
      api_ref: "primary"
      config:
        token_url: "/auth/v2/token" # Token endpoint path
        scopes: ["read", "write"] # OAuth2 scopes
        audience: "https://api.example.com" # Optional audience
        grant_type: "client_credentials" # Grant type (default)

        # Token management
        token_cache_duration: "3300s" # Cache duration
        token_refresh_threshold: "300s" # Refresh before expiry

        # Additional parameters
        extra_params:
          resource: "api://umbrella"
        custom_headers:
          User-Agent: "terraform-provider/2.0.0"

        # Network settings
        timeout: "30s" # Request timeout
        retry_attempts: 3 # Retry count
```

#### OAuth2 Configuration Reference

| Field                     | Type              | Default                | Description                                |
| ------------------------- | ----------------- | ---------------------- | ------------------------------------------ |
| `token_url`               | string            | Required               | Token endpoint path (relative to base_url) |
| `scopes`                  | []string          | `[]`                   | OAuth2 scopes to request                   |
| `audience`                | string            | `""`                   | OAuth2 audience parameter                  |
| `grant_type`              | string            | `"client_credentials"` | OAuth2 grant type                          |
| `token_cache_duration`    | duration          | `"3300s"`              | Token cache duration                       |
| `token_refresh_threshold` | duration          | `"300s"`               | Refresh threshold                          |
| `extra_params`            | map[string]string | `{}`                   | Additional token parameters                |
| `custom_headers`          | map[string]string | `{}`                   | Custom headers for token requests          |

### API Key Authentication

```yaml
authentication:
  providers:
    api_key_auth:
      type: "api_key"
      api_ref: "primary"
      config:
        method: "header" # "header" | "query" | "body"
        header_name: "Authorization" # Header name (if method=header)
        query_param_name: "api_key" # Query param (if method=query)
        body_field_name: "apiKey" # Body field (if method=body)
        prefix: "Bearer " # Optional prefix
        suffix: "" # Optional suffix
        format: "plain" # "plain" | "base64" | "hex"
        key_field_name: "api_key" # Provider field name
```

#### API Key Configuration Reference

| Field              | Type   | Default           | Description                    |
| ------------------ | ------ | ----------------- | ------------------------------ |
| `method`           | string | `"header"`        | Where to place the API key     |
| `header_name`      | string | `"Authorization"` | Header name (header method)    |
| `query_param_name` | string | `"api_key"`       | Query parameter (query method) |
| `body_field_name`  | string | `"apiKey"`        | Body field (body method)       |
| `prefix`           | string | `""`              | Prefix for the key value       |
| `suffix`           | string | `""`              | Suffix for the key value       |
| `format`           | string | `"plain"`         | Key encoding format            |
| `key_field_name`   | string | `"api_key"`       | Provider schema field name     |

### Bearer Token Authentication

```yaml
authentication:
  providers:
    bearer_auth:
      type: "bearer_token"
      api_ref: "primary"
      config:
        token_field_name: "bearer_token" # Provider field name
        header_name: "Authorization" # Header name
        prefix: "Bearer " # Token prefix
```

### Basic Authentication

```yaml
authentication:
  providers:
    basic_auth:
      type: "basic_auth"
      api_ref: "primary"
      config:
        username_field: "username" # Provider field for username
        password_field: "password" # Provider field for password
        header_name: "Authorization" # Header name
        encoding: "base64" # Encoding method
```

### Custom Authentication

```yaml
authentication:
  providers:
    custom_auth:
      type: "custom"
      api_ref: "primary"
      config:
        auth_function: "custom_oauth_flow" # Custom function name
        parameters: # Function parameters
          client_id_field: "client_id"
          tenant_id_field: "tenant_id"
          custom_endpoint: "https://auth.example.com"
```

## API Configuration

### API Endpoint Structure

```yaml
apis:
  api_name:
    base_url: string # Base URL (supports env vars)
    timeout: duration # Request timeout
    retry_policy: {} # Retry configuration
    default_headers: {} # Default headers
    tls: {} # TLS configuration
    connection_pool: {} # Connection pooling
```

### Complete API Configuration

```yaml
apis:
  primary:
    base_url: "${API_BASE_URL:https://api.example.com}"
    timeout: "30s"

    # Retry policy configuration
    retry_policy:
      max_attempts: 3
      initial_delay: "1s"
      max_delay: "30s"
      backoff_multiplier: 2.0
      retryable_status_codes: [429, 500, 502, 503, 504]

    # Default headers for all requests
    default_headers:
      User-Agent: "terraform-provider-umbrella/2.0.0"
      Accept: "application/json"
      Content-Type: "application/json"
      X-Provider-Version: "2.0.0"

    # TLS configuration
    tls:
      insecure_skip_verify: false
      min_version: "1.2"
      cert_file: "/path/to/cert.pem"
      key_file: "/path/to/key.pem"
      ca_file: "/path/to/ca.pem"

    # Connection pooling
    connection_pool:
      max_idle_conns: 10
      max_conns_per_host: 20
      idle_conn_timeout: "90s"
```

#### API Configuration Reference

| Field                             | Type              | Default  | Description                       |
| --------------------------------- | ----------------- | -------- | --------------------------------- |
| `base_url`                        | string            | Required | API base URL with env var support |
| `timeout`                         | duration          | `"30s"`  | Request timeout                   |
| `retry_policy.max_attempts`       | int               | `3`      | Maximum retry attempts            |
| `retry_policy.initial_delay`      | duration          | `"1s"`   | Initial delay between retries     |
| `retry_policy.max_delay`          | duration          | `"30s"`  | Maximum delay between retries     |
| `retry_policy.backoff_multiplier` | float             | `2.0`    | Backoff multiplier                |
| `default_headers`                 | map[string]string | `{}`     | Headers added to all requests     |

## Resource Configuration

### Resource Structure

```yaml
resources:
  resource_name:
    metadata: {} # Resource metadata
    api_bindings: {} # API binding configuration
    schema: {} # Terraform schema definition
    field_mappings: {} # Field transformation rules
    conditionals: [] # Conditional logic
    lifecycle_hooks: {} # Lifecycle event hooks
    settings: {} # Resource-specific settings
```

### Resource Metadata

```yaml
resources:
  tunnel:
    metadata:
      name: "tunnel" # Resource name
      type_name: "umbrella_tunnel" # Terraform resource type
      description: "Manages tunnel connections"
      version: "2.0.0" # Resource schema version
      deprecation_warning: "" # Optional deprecation notice
```

### API Bindings

```yaml
resources:
  tunnel:
    api_bindings:
      primary_crud: # Binding name
        api_ref: "primary" # API reference
        auth_override: "oauth2_primary" # Override default auth
        endpoints:
          create:
            method: "POST"
            path: "/v2/orgs/{org_id}/tunnels"
            timeout_override: "60s"
            expected_status: [201]
          read:
            method: "GET"
            path: "/v2/orgs/{org_id}/tunnels/{id}"
            expected_status: [200]
            cache_ttl: "300s"
          update:
            method: "PUT"
            path: "/v2/orgs/{org_id}/tunnels/{id}"
            expected_status: [200, 204]
          delete:
            method: "DELETE"
            path: "/v2/orgs/{org_id}/tunnels/{id}"
            expected_status: [200, 204, 404]
          list: # Optional list endpoint
            method: "GET"
            path: "/v2/orgs/{org_id}/tunnels"
            expected_status: [200]
```

#### Operation Configuration Reference

| Field              | Type     | Default     | Description                          |
| ------------------ | -------- | ----------- | ------------------------------------ |
| `method`           | string   | Required    | HTTP method                          |
| `path`             | string   | Required    | URL path with parameter substitution |
| `timeout_override` | duration | API default | Override API timeout                 |
| `expected_status`  | []int    | `[200]`     | Expected success status codes        |
| `cache_ttl`        | duration | `"0s"`      | Cache TTL for GET operations         |

## Schema Field Types

### String Fields

```yaml
schema:
  attributes:
    name:
      type: "string"
      required: true # Field is required
      optional: false # Field is optional (default)
      computed: false # Field is computed by provider
      sensitive: false # Mark as sensitive in state
      description: "Resource name"
      default: "default-value" # Default value

      # String validation
      validation:
        min_length: 1
        max_length: 64
        pattern: "^[a-zA-Z0-9-_]+$" # Regex pattern
        format: "hostname" # Format validation
        enum: ["option1", "option2"] # Allowed values
        custom_validator: "validate_name" # Custom function

      # Terraform-specific attributes
      force_new: false # Force resource replacement
      plan_time_unknown: false # Value unknown at plan time
```

#### String Validation Reference

| Field              | Type     | Description                                                |
| ------------------ | -------- | ---------------------------------------------------------- |
| `min_length`       | int      | Minimum string length                                      |
| `max_length`       | int      | Maximum string length                                      |
| `pattern`          | string   | Regular expression pattern                                 |
| `format`           | string   | Format validation (hostname, email, url, ipv4, ipv6, cidr) |
| `enum`             | []string | List of allowed values                                     |
| `custom_validator` | string   | Custom validation function name                            |

### Number Fields

```yaml
schema:
  attributes:
    port:
      type: "number" # or "int64", "int32", "float64"
      description: "Port number"
      default: 443

      # Number validation
      validation:
        min: 1
        max: 65535
        multiple_of: 1 # Must be multiple of this value
        exclusive_min: false # Exclusive minimum
        exclusive_max: false # Exclusive maximum
```

### Boolean Fields

```yaml
schema:
  attributes:
    enabled:
      type: "boolean"
      description: "Enable the feature"
      default: true
```

### List Fields

```yaml
schema:
  attributes:
    tags:
      type: "list"
      element_type: "string" # Type of list elements
      description: "List of tags"

      # List validation
      validation:
        min_items: 1
        max_items: 10
        unique: true # All items must be unique

      # Element validation (applies to each item)
      element_validation:
        pattern: "^[a-z]+$"
        max_length: 50
```

### Set Fields

```yaml
schema:
  attributes:
    ip_addresses:
      type: "set"
      element_type: "string"
      description: "Set of IP addresses"

      validation:
        min_items: 1
        max_items: 100

      element_validation:
        format: "ipv4"
```

### Map Fields

```yaml
schema:
  attributes:
    metadata:
      type: "map"
      element_type: "string" # Type of map values
      description: "Key-value metadata"

      # Key validation
      key_validation:
        pattern: "^[a-zA-Z][a-zA-Z0-9_]*$"
        max_length: 64

      # Value validation (applies to each value)
      element_validation:
        max_length: 256
        format: "printable"
```

### Object Fields

```yaml
schema:
  attributes:
    connection_config:
      type: "object"
      description: "Connection configuration"
      required: true

      # Object attributes definition
      attributes:
        host:
          type: "string"
          required: true
          validation:
            format: "hostname"
        port:
          type: "number"
          default: 443
          validation:
            min: 1
            max: 65535
        protocol:
          type: "string"
          default: "https"
          validation:
            enum: ["http", "https"]
        options:
          type: "map"
          element_type: "string"
          optional: true
```

### Complex Nested Structures

```yaml
schema:
  attributes:
    endpoints:
      type: "set"
      element_type: "object"
      description: "Set of endpoint configurations"

      # Validation for the set itself
      validation:
        min_items: 1
        max_items: 10

      # Schema for each object in the set
      element_attributes:
        host:
          type: "string"
          required: true
          validation:
            format: "hostname"
        port:
          type: "number"
          default: 443
          validation:
            min: 1
            max: 65535
        tags:
          type: "list"
          element_type: "string"
          optional: true
          validation:
            max_items: 5
          element_validation:
            pattern: "^[a-z-]+$"
        metadata:
          type: "map"
          element_type: "string"
          optional: true
```

## Field Mappings

### Transformation Rules

```yaml
resources:
  tunnel:
    field_mappings:
      # Terraform to API transformations
      terraform_to_api:
        "connection_config.host": "deviceConfiguration.ipAddress"
        "connection_config.port": "deviceConfiguration.port"
        "tags": "resourceTags"
        "enabled": "status"

      # API to Terraform transformations
      api_to_terraform:
        "deviceConfiguration.ipAddress": "connection_config.host"
        "deviceConfiguration.port": "connection_config.port"
        "resourceTags": "tags"
        "status": "enabled"

      # Value transformations
      value_transforms:
        enabled:
          terraform_to_api: "bool_to_status" # Custom transform function
          api_to_terraform: "status_to_bool"
```

## Environment Variable Integration

### Interpolation Syntax

The provider supports advanced environment variable interpolation:

```yaml
# Basic interpolation
base_url: "${API_BASE_URL}"

# With default values
base_url: "${API_BASE_URL:https://api.default.com}"

# Required variables (will error if not set)
client_id: "${CLIENT_ID!}"

# Function transformations
client_secret: "${base64_decode(CLIENT_SECRET_ENCODED)}"
token_url: "${upper(TOKEN_URL_PATH)}"
timeout: "${default(API_TIMEOUT, '30s')}"
```

### Built-in Functions

| Function        | Description             | Example                       |
| --------------- | ----------------------- | ----------------------------- |
| `base64_encode` | Base64 encode the value | `${base64_encode(VALUE)}`     |
| `base64_decode` | Base64 decode the value | `${base64_decode(ENCODED)}`   |
| `upper`         | Convert to uppercase    | `${upper(TEXT)}`              |
| `lower`         | Convert to lowercase    | `${lower(TEXT)}`              |
| `trim`          | Trim whitespace         | `${trim(SPACED_TEXT)}`        |
| `default`       | Use default if empty    | `${default(VAR, 'fallback')}` |

### Environment Configuration

```yaml
provider:
  environment:
    variable_prefix: "UMBRELLA_" # Prefix for env vars
    allow_override: true # Allow env vars to override config
    required_vars: # Vars that must be set
      - "UMBRELLA_CLIENT_ID"
      - "UMBRELLA_CLIENT_SECRET"
    interpolation:
      enabled: true
      syntax: "${VAR_NAME}" # Variable syntax
      default_syntax: "${VAR_NAME:default}" # Default value syntax
      required_syntax: "${VAR_NAME!}" # Required variable syntax
```

## Provider Schema Definition

### Dynamic Provider Schema

```yaml
provider:
  provider_schema:
    attributes:
      client_id:
        type: "string"
        required: true
        sensitive: true
        description: "OAuth2 Client ID"
        env_var: "UMBRELLA_CLIENT_ID" # Environment variable binding
        validation:
          min_length: 10
          max_length: 100
          pattern: "^[a-zA-Z0-9-_]+$"

      client_secret:
        type: "string"
        required: true
        sensitive: true
        description: "OAuth2 Client Secret"
        env_var: "UMBRELLA_CLIENT_SECRET"
        validation:
          min_length: 20

      org_id:
        type: "string"
        required: true
        description: "Organization ID"
        env_var: "UMBRELLA_ORG_ID"
        validation:
          pattern: "^org-[a-zA-Z0-9]+$"

      base_url_override:
        type: "string"
        optional: true
        description: "Override default base URL"
        env_var: "UMBRELLA_BASE_URL"
        validation:
          format: "url"

      timeout:
        type: "string"
        optional: true
        default: "30s"
        description: "Global request timeout"
        env_var: "UMBRELLA_TIMEOUT"
        validation:
          format: "duration"

      retry_attempts:
        type: "int64"
        optional: true
        default: 3
        description: "Number of retry attempts"
        env_var: "UMBRELLA_RETRY_ATTEMPTS"
        validation:
          min: 0
          max: 10

      debug_mode:
        type: "boolean"
        optional: true
        default: false
        description: "Enable debug logging"
        env_var: "UMBRELLA_DEBUG"
```

## Conditional Logic

### Conditional Validation

```yaml
resources:
  tunnel:
    conditionals:
      # Require field based on condition
      - condition: "tunnel_type == 'ipsec'"
        required_fields: ["pre_shared_key", "encryption_method"]

      # Forbid field based on condition
      - condition: "tunnel_type == 'gre'"
        forbidden_fields: ["pre_shared_key"]

      # Validation warnings
      - condition: "connection_config.encryption_method == '3DES'"
        validation_warnings:
          - "3DES encryption is deprecated"

      # Complex conditions
      - condition: "length(local_networks) > 20 && tunnel_type == 'vpn'"
        validation_warnings:
          - "Large number of networks may impact VPN performance"

      # Field value constraints
      - condition: "enabled == true"
        field_constraints:
          status:
            enum: ["active", "provisioning"]
```

## Lifecycle Hooks

### Hook Configuration

```yaml
resources:
  tunnel:
    lifecycle_hooks:
      pre_create:
        validators:
          - function: "ValidateNetworkOverlap"
            args:
              networks_field: "local_networks"
              org_id_field: "org_id"
          - function: "ValidateDeviceReachability"
            args:
              device_ip_field: "connection_config.device_ip"
              timeout: "30s"

      post_create:
        hooks:
          - function: "LogResourceCreation"
            args:
              log_level: "info"
              include_sensitive: false
          - function: "NotifyMonitoring"
            args:
              webhook_url: "${MONITORING_WEBHOOK_URL}"
              event_type: "tunnel_created"

      pre_update:
        validators:
          - function: "ValidateUpdatePermissions"
            args:
              user_context: true

      post_update:
        hooks:
          - function: "InvalidateCache"
            args:
              cache_keys: ["tunnel_{id}", "org_{org_id}_tunnels"]

      pre_delete:
        validators:
          - function: "CheckActiveSessions"
            args:
              api_ref: "monitoring"
              endpoint: "/tunnels/{id}/sessions"
          - function: "ConfirmDeletion"
            args:
              require_confirmation: true

      post_delete:
        hooks:
          - function: "CleanupRelatedResources"
            args:
              cleanup_policies: true
              cleanup_certificates: true
```

## Extensions and Middleware

### Extension Points

```yaml
provider:
  extensions:
    auth_providers:
      - name: "saml_sso"
        module: "github.com/example/auth-saml"
        version: "v1.2.0"
        config:
          saml_endpoint: "https://sso.example.com/saml"

    field_transformers:
      - name: "custom_date_format"
        function: "FormatCustomDate"
        config:
          input_format: "2006-01-02T15:04:05Z"
          output_format: "2006-01-02 15:04:05"

    validators:
      - name: "business_rule_validator"
        function: "ValidateBusinessRules"
        config:
          rules_file: "/etc/validation-rules.yaml"
```

### Global Middleware

```yaml
provider:
  global:
    request_middleware:
      - type: "logging"
        config:
          log_requests: true
          log_responses: true
          mask_sensitive: true
          log_level: "info"

      - type: "retry"
        config:
          max_attempts: 3
          backoff_strategy: "exponential"
          retryable_errors: ["timeout", "connection_error"]

      - type: "rate_limit"
        config:
          requests_per_second: 100
          burst_limit: 200

    response_middleware:
      - type: "error_handler"
        config:
          map_status_codes:
            404: "resource_not_found"
            409: "resource_conflict"
            429: "rate_limited"

      - type: "metrics"
        config:
          collect_timing: true
          collect_status_codes: true
          metric_prefix: "terraform_provider_umbrella"
```

## Complete Configuration Example

```yaml
# Complete enhanced provider configuration example
provider:
  metadata:
    name: "umbrella"
    version: "2.0.0"
    description: "Enhanced Cisco Umbrella Terraform Provider"

  environment:
    variable_prefix: "UMBRELLA_"
    allow_override: true
    required_vars:
      - "UMBRELLA_CLIENT_ID"
      - "UMBRELLA_CLIENT_SECRET"
      - "UMBRELLA_ORG_ID"
    interpolation:
      enabled: true
      syntax: "${VAR_NAME}"
      default_syntax: "${VAR_NAME:default}"

  authentication:
    providers:
      oauth2_primary:
        type: "oauth2_client_credentials"
        api_ref: "management"
        config:
          token_url: "/auth/v2/token"
          scopes: ["read", "write"]
          token_cache_duration: "3300s"

      api_key_reporting:
        type: "api_key"
        api_ref: "reporting"
        config:
          method: "header"
          header_name: "X-API-Key"
          prefix: "Bearer "

    defaults:
      management: "oauth2_primary"
      reporting: "api_key_reporting"

  apis:
    management:
      base_url: "${UMBRELLA_MANAGEMENT_URL:https://management.api.umbrella.com}"
      timeout: "30s"
      retry_policy:
        max_attempts: 3
        initial_delay: "1s"
        max_delay: "30s"
        backoff_multiplier: 2.0

    reporting:
      base_url: "${UMBRELLA_REPORTING_URL:https://reports.api.umbrella.com}"
      timeout: "60s"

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
      org_id:
        type: "string"
        required: true
        description: "Organization ID"
        env_var: "UMBRELLA_ORG_ID"

resources:
  tunnel:
    metadata:
      name: "tunnel"
      type_name: "umbrella_tunnel"
      description: "Manages secure tunnel connections"

    api_bindings:
      primary_crud:
        api_ref: "management"
        endpoints:
          create:
            method: "POST"
            path: "/v2/orgs/{org_id}/tunnels"
          read:
            method: "GET"
            path: "/v2/orgs/{org_id}/tunnels/{id}"
          update:
            method: "PUT"
            path: "/v2/orgs/{org_id}/tunnels/{id}"
          delete:
            method: "DELETE"
            path: "/v2/orgs/{org_id}/tunnels/{id}"

    schema:
      attributes:
        id:
          type: "string"
          computed: true
          description: "Tunnel identifier"

        name:
          type: "string"
          required: true
          description: "Tunnel name"
          validation:
            min_length: 3
            max_length: 64
            pattern: "^[a-zA-Z0-9-_]+$"

        connection_config:
          type: "object"
          required: true
          description: "Connection configuration"
          attributes:
            device_ip:
              type: "string"
              required: true
              validation:
                format: "ipv4"
            device_port:
              type: "number"
              default: 500
              validation:
                min: 1
                max: 65535
            pre_shared_key:
              type: "string"
              required: true
              sensitive: true
              validation:
                min_length: 16

        local_networks:
          type: "set"
          element_type: "string"
          required: true
          description: "Local network CIDR blocks"
          validation:
            min_items: 1
            max_items: 50
          element_validation:
            format: "cidr"

        tags:
          type: "map"
          element_type: "string"
          optional: true
          description: "Resource tags"
          validation:
            max_items: 20
```

## Validation and Testing

### Configuration Validation

The provider validates configurations at multiple levels:

1. **Syntax Validation**: YAML syntax and structure
2. **Schema Validation**: Field types and constraints
3. **Reference Validation**: API refs, auth provider refs
4. **Business Logic Validation**: Custom validation rules
5. **Environment Validation**: Required environment variables

### Testing Configuration

```bash
# Validate configuration syntax
terraform validate

# Test configuration loading
terraform plan -detailed-exitcode

# Run provider tests
go test ./internal/provider -v

# Integration tests
go test ./tests/integration -v -run TestConfigurationFlexibility
```

## Migration from Legacy Configuration

For migrating from legacy configurations, see the [`Migration Guide`](migration-guide.md) which provides step-by-step instructions and compatibility information.

## Support Resources

- **Enhanced User Guide**: [`docs/enhanced-provider-guide.md`](enhanced-provider-guide.md)
- **Migration Guide**: [`docs/migration-guide.md`](migration-guide.md)
- **Authentication Guide**: [`docs/authentication-framework.md`](authentication-framework.md)
- **Best Practices**: [`docs/best-practices.md`](best-practices.md)
- **Troubleshooting**: [`docs/troubleshooting-guide.md`](troubleshooting-guide.md)

This configuration reference provides the foundation for building powerful, flexible Terraform providers that can adapt to any API while maintaining type safety and comprehensive validation.
