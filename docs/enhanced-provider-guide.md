# Enhanced Terraform Provider Framework Guide

## Overview

The Enhanced Terraform Provider Framework represents a significant evolution in the Cisco Umbrella Terraform provider architecture, offering unprecedented flexibility, configurability, and maintainability. This enhanced framework transforms how you interact with APIs through Terraform by providing a declarative, YAML-based configuration system that eliminates the need for hard-coded resource definitions.

## Key Benefits and Capabilities

### 1. **Declarative Configuration**

- Define resources, schemas, and authentication entirely through YAML configuration
- No more hard-coded Terraform resources - everything is dynamically generated
- Hot-reloadable configuration without provider recompilation

### 2. **Flexible Authentication Framework**

- Pluggable authentication system supporting multiple authentication methods
- OAuth2, API Key, Bearer Token, Basic Auth, and Custom authentication
- Multi-API endpoint authentication with different methods per endpoint
- Environment variable integration with advanced interpolation

### 3. **Dynamic Schema Generation**

- Automatically generate Terraform schemas from YAML definitions
- Support for complex nested structures (objects, maps, sets)
- Custom validation rules and transformation functions
- Runtime schema adaptation based on configuration

### 4. **Multi-API Support**

- Single provider instance managing multiple API endpoints
- Different authentication methods per API
- Consolidated resource management across diverse services
- Unified configuration experience

### 5. **Advanced Resource Management**

- Generic resource factory with custom logic extension points
- Automatic CRUD operation mapping from API specifications
- Built-in error handling and retry mechanisms
- Performance optimization with caching and batching

## Architecture Comparison

### Legacy Approach

```hcl
# Hard-coded resources in Go code
resource "umbrella_tunnel" "example" {
  name         = "tunnel-1"
  remote_id    = "remote-123"
  # Limited, pre-defined schema
}
```

### Enhanced Approach

```yaml
# Flexible YAML configuration
resources:
  tunnel:
    name: "Tunnel Management"
    api_path: "/deployments/v2/tunnels"
    schema:
      name:
        type: "string"
        required: true
        validation:
          min_length: 1
          max_length: 64
      remote_id:
        type: "string"
        computed: true
    custom_logic: "tunnel_operations"
```

```hcl
# Same Terraform syntax with enhanced capabilities
resource "umbrella_tunnel" "example" {
  name      = var.tunnel_name
  endpoints = var.tunnel_endpoints
  # Full schema flexibility from YAML definition
}
```

## When to Use Enhanced vs Legacy

### Use Enhanced Framework When:

- **Flexibility Required**: You need to adapt quickly to API changes
- **Multiple APIs**: Managing resources across different service endpoints
- **Complex Authentication**: Requiring OAuth2 or custom authentication flows
- **Dynamic Environments**: Configuration varies significantly across environments
- **Rapid Development**: Need to add new resources without provider recompilation
- **Enterprise Scale**: Managing large-scale deployments with diverse requirements

### Use Legacy Framework When:

- **Simple Use Cases**: Basic API interactions with stable schemas
- **Existing Deployments**: Well-established configurations that work reliably
- **Resource Constraints**: Minimal overhead is critical
- **Compliance Requirements**: Strict change control processes that favor static code

## Getting Started with Enhanced Configurations

### Step 1: Provider Configuration

Create or update your [`provider.yaml`](provider.yaml) configuration file:

```yaml
# configs/provider.yaml
provider:
  metadata:
    name: "umbrella"
    version: "2.0.0"
    description: "Enhanced Cisco Umbrella Provider"

authentication:
  providers:
    oauth2_primary:
      type: "oauth2_client_credentials"
      api_ref: "primary"
      config:
        token_url: "/auth/v2/token"
        scopes: ["umbrella:read", "umbrella:write"]

apis:
  primary:
    base_url: "${UMBRELLA_BASE_URL:https://management.api.umbrella.com}"
    timeout: 30s
    authentication: "oauth2_primary"

resources:
  tunnel:
    name: "Umbrella Tunnel"
    api: "primary"
    api_path: "/deployments/v2/tunnels"
    id_field: "tunnelId"
    schema:
      name:
        type: "string"
        required: true
        description: "Name of the tunnel"
      remote_id:
        type: "string"
        computed: true
        description: "Remote tunnel identifier"
    operations:
      create: "POST"
      read: "GET"
      update: "PUT"
      delete: "DELETE"
```

### Step 2: Terraform Configuration

Use the enhanced provider in your Terraform configuration:

```hcl
terraform {
  required_providers {
    umbrella = {
      source = "ciscoumbrellaapi/umbrella"
      version = "~> 2.0"
    }
  }
}

provider "umbrella" {
  client_id     = var.umbrella_client_id
  client_secret = var.umbrella_client_secret
}

resource "umbrella_tunnel" "main" {
  name = "production-tunnel"
}
```

### Step 3: Environment Variables

Set up your environment variables for authentication:

```bash
export UMBRELLA_CLIENT_ID="your-client-id"
export UMBRELLA_CLIENT_SECRET="your-client-secret"
export UMBRELLA_BASE_URL="https://management.api.umbrella.com"
```

### Step 4: Initialize and Apply

```bash
terraform init
terraform plan
terraform apply
```

## Enhanced Framework Features

### 1. Environment Variable Interpolation

```yaml
authentication:
  providers:
    oauth2_primary:
      config:
        client_id: "${UMBRELLA_CLIENT_ID}"
        client_secret: "${UMBRELLA_CLIENT_SECRET}"
        # Advanced interpolation with functions
        token_url: "${env:UMBRELLA_BASE_URL:https://api.umbrella.com}/auth/token"
```

### 2. Multi-Environment Support

```yaml
apis:
  primary:
    base_url: "${UMBRELLA_BASE_URL}"
    timeout: "${UMBRELLA_TIMEOUT:30s}"
    retry_policy:
      max_attempts: "${UMBRELLA_MAX_RETRIES:3}"
      initial_delay: "1s"
      max_delay: "30s"
      backoff_multiplier: 2.0
```

### 3. Custom Validation

```yaml
schema:
  name:
    type: "string"
    validation:
      pattern: "^[a-zA-Z0-9-_]+$"
      min_length: 3
      max_length: 64
      custom_validator: "tunnel_name_validator"
```

### 4. Complex Schema Types

```yaml
schema:
  endpoints:
    type: "set"
    element_type: "object"
    element_attributes:
      host:
        type: "string"
        required: true
      port:
        type: "number"
        default: 443
        validation:
          min: 1
          max: 65535
```

### 5. Multi-API Configuration

```yaml
apis:
  management:
    base_url: "https://management.api.umbrella.com"
    authentication: "oauth2_primary"
  reporting:
    base_url: "https://reports.api.umbrella.com"
    authentication: "api_key_reporting"

authentication:
  providers:
    oauth2_primary:
      type: "oauth2_client_credentials"
      api_ref: "management"
      config:
        token_url: "/auth/v2/token"
        scopes: ["read", "write"]
    api_key_reporting:
      type: "api_key"
      api_ref: "reporting"
      config:
        method: "header"
        header_name: "X-API-Key"
        prefix: "Bearer"
```

## Migration Benefits

### Immediate Benefits

- **Zero Downtime**: Backward compatibility ensures existing configurations continue working
- **Gradual Migration**: Migrate resources incrementally at your own pace
- **Enhanced Debugging**: Better error messages and validation feedback
- **Performance Improvements**: Optimized API calls and caching

### Long-term Benefits

- **Future-Proof**: Easy adaptation to new API versions and features
- **Reduced Maintenance**: Configuration changes don't require provider updates
- **Better Testing**: Comprehensive test coverage and validation
- **Community Contribution**: Easier for community members to add new resources

## Advanced Configuration Examples

### Object-Based Resource Schema

```yaml
schema:
  connection_config:
    type: "object"
    required: true
    description: "Tunnel connection configuration"
    attributes:
      device_ip:
        type: "string"
        required: true
        validation:
          format: "ipv4"
      device_port:
        type: "int64"
        optional: true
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
          max_length: 256
```

### Map and Set Types

```yaml
schema:
  tags:
    type: "map"
    element_type: "string"
    optional: true
    description: "Resource tags"
    validation:
      max_items: 20
      key_pattern: "^[a-zA-Z0-9_-]+$"
      value_max_length: 256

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
```

### Conditional Validation

```yaml
conditionals:
  - condition: "tunnel_type == 'ipsec'"
    required_fields: ["pre_shared_key"]
  - condition: "tunnel_type == 'gre'"
    forbidden_fields: ["pre_shared_key"]
```

### Lifecycle Hooks

```yaml
lifecycle_hooks:
  pre_create:
    validators:
      - function: "ValidateNetworkOverlap"
        args:
          networks_field: "local_networks"
  post_create:
    hooks:
      - function: "LogResourceCreation"
      - function: "NotifyMonitoringSystem"
        args:
          endpoint: "${MONITORING_WEBHOOK_URL}"
```

## Next Steps

1. **Review Migration Guide**: Understand the step-by-step migration process
2. **Explore Configuration Reference**: Learn about all available configuration options
3. **Set Up Authentication**: Configure your authentication method
4. **Try Advanced Features**: Experiment with complex schemas and custom logic
5. **Performance Optimization**: Implement best practices for large-scale deployments

## Support and Resources

- **Migration Guide**: [`docs/migration-guide.md`](migration-guide.md)
- **Configuration Reference**: [`docs/enhanced-configuration-reference.md`](enhanced-configuration-reference.md)
- **Authentication Guide**: [`docs/authentication-framework.md`](authentication-framework.md)
- **Troubleshooting**: [`docs/troubleshooting-guide.md`](troubleshooting-guide.md)
- **Best Practices**: [`docs/best-practices.md`](best-practices.md)
- **Architecture Guide**: [`docs/developer-architecture.md`](developer-architecture.md)

The Enhanced Terraform Provider Framework represents the future of infrastructure as code management, providing the flexibility and power needed for modern cloud environments while maintaining the simplicity and reliability that Terraform users expect.
