---
page_title: "Generic REST API Provider Template"
subcategory: ""
description: |-
  The Generic REST API Provider Template is a configurable scaffolding system for creating Terraform providers that interact with any REST API through configuration-driven resources.
---

# Generic REST API Provider Template

The Generic REST API Provider Template is a flexible scaffolding system that allows you to create Terraform providers for any REST API without writing custom Go code. Instead of hardcoding resources, you define them through YAML configuration files that specify API endpoints, authentication methods, field mappings, and schema definitions.

## Key Features

- **Configuration-Driven**: Define resources through YAML configuration instead of Go code
- **Multi-Authentication Support**: OAuth2, API Key, Bearer Token, Basic Auth, and custom methods
- **Dynamic Schema Generation**: Terraform schemas generated automatically from configuration
- **Field Mapping**: Automatic conversion between Terraform and API field formats
- **Generic CRUD Operations**: Standard Create, Read, Update, Delete operations with minimal configuration
- **Extensible Framework**: Custom validation, transformation, and authentication hooks

## Example Usage

### Provider Configuration

```terraform
terraform {
  required_providers {
    myapi = {
      source = "myorg/myapi"
      version = "~> 1.0"
    }
  }
}

provider "myapi" {
  api_key    = var.api_key
  api_secret = var.api_secret
  org_id     = var.org_id
  base_url   = "https://api.example.com"  # optional override
}
```

### Basic Resource Usage

```terraform
# User management
resource "myapi_user" "admin" {
  name  = "Administrator"
  email = "admin@example.com"
  role  = "admin"
}

# Service configuration
resource "myapi_service" "web_service" {
  name        = "web-service"
  description = "Main web application service"
  port        = 8080
  endpoints   = ["api.example.com", "backup.example.com"]
}
```

## Supported Authentication Methods

The scaffolding supports multiple authentication methods through configuration:

### OAuth2 Client Credentials

```yaml
authentication:
  type: "oauth2_client_credentials"
  config:
    token_url: "/oauth/token"
    scopes: ["read", "write"]
```

Provider configuration:

```terraform
provider "myapi" {
  api_key    = var.client_id
  api_secret = var.client_secret
  org_id     = var.organization_id
}
```

### API Key Authentication

```yaml
authentication:
  type: "api_key"
  config:
    header_name: "X-API-Key"
    # Alternative: query_param: "api_key"
```

Provider configuration:

```terraform
provider "myapi" {
  api_key = var.api_key
  org_id  = var.organization_id
}
```

### Bearer Token

```yaml
authentication:
  type: "bearer_token"
  config:
    token_source: "environment"
```

Provider configuration:

```terraform
provider "myapi" {
  api_key = var.bearer_token  # Will be used as Bearer token
  org_id  = var.organization_id
}
```

### Basic Authentication

```yaml
authentication:
  type: "basic_auth"
  config:
    username_field: "api_username"
    password_field: "api_password"
```

Provider configuration:

```terraform
provider "myapi" {
  api_key    = var.username  # Basic auth username
  api_secret = var.password  # Basic auth password
  org_id     = var.organization_id
}
```

## Provider Configuration Schema

### Required Arguments

- `api_key` (String, Sensitive) - Primary authentication credential (client ID for OAuth2, API key for API key auth, username for basic auth, token for bearer auth)
- `org_id` (String) - Organization or tenant identifier used in API paths

### Optional Arguments

- `api_secret` (String, Sensitive) - Secondary authentication credential (client secret for OAuth2, password for basic auth)
- `base_url` (String) - Custom API base URL to override the default configured in provider.yaml

### Environment Variables

You can provide credentials via environment variables:

```bash
export TF_VAR_api_key="your-primary-credential"
export TF_VAR_api_secret="your-secondary-credential"  # if required
export TF_VAR_org_id="your-organization-id"
```

## Configuration Architecture

The provider uses a three-layer configuration system:

### 1. Provider Configuration (`configs/provider.yaml`)

```yaml
provider:
  name: "myapi"
  description: "My Custom API Provider"

  api:
    base_url: "https://api.example.com"
    timeout: "30s"
    retry_attempts: 3

  authentication:
    type: "oauth2_client_credentials"
    config:
      token_url: "/oauth/token"
      scopes: ["read", "write"]

  default_headers:
    User-Agent: "terraform-provider-myapi/1.0.0"
    Accept: "application/json"
```

### 2. Resource Configuration (`configs/resources/*.yaml`)

```yaml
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
      role:
        type: "string"
        optional: true
        default: "user"
        description: "User role"

  field_mappings:
    display_name: "displayName"
    is_active: "isActive"

  defaults:
    role: "user"
```

### 3. Runtime Configuration

Resources are dynamically registered based on configuration files, allowing you to add new resources without code changes.

## API Client Features

The generic API client provides:

- **Automatic Authentication**: Token management, refresh, and header injection
- **Request Middleware**: Configurable request/response processing
- **Retry Logic**: Configurable retry attempts with exponential backoff
- **Error Handling**: Consistent error processing across all resources
- **Path Templating**: Dynamic URL building with parameter substitution
- **Content Negotiation**: Automatic JSON serialization/deserialization

## Resource Features

Each configured resource automatically supports:

- **Full CRUD Operations**: Create, Read, Update, Delete with proper Terraform lifecycle
- **Import Support**: Import existing resources into Terraform state
- **Field Validation**: Built-in and custom validation rules
- **Sensitive Data Handling**: Automatic sensitive field protection in state
- **Computed Attributes**: Server-generated fields properly handled
- **Default Values**: Configurable defaults for optional fields

## Getting Started

1. **Choose Your Base**: Start with this scaffolding template
2. **Configure Provider**: Define your API connection in `configs/provider.yaml`
3. **Add Resources**: Create resource configurations in `configs/resources/`
4. **Test Configuration**: Validate your setup with built-in validation tools
5. **Build Provider**: Compile and install your custom provider
6. **Use in Terraform**: Start managing your API resources with Terraform

## Advanced Configuration

### Custom Field Transformations

```yaml
resource:
  # ... basic config
  field_mappings:
    # Simple renaming
    user_name: "userName"
    # Complex transformations handled by custom code
    timestamp: "createdAt" # ISO 8601 conversion
    ip_address: "deviceIp" # Validation + formatting
```

### Custom Validation

```yaml
schema:
  attributes:
    email:
      type: "string"
      required: true
      validators:
        - type: "email_format"
    ip_address:
      type: "string"
      required: true
      validators:
        - type: "ip_address"
    networks:
      type: "list"
      element_type: "string"
      validators:
        - type: "cidr_blocks"
```

### Default Values and Computed Fields

```yaml
schema:
  attributes:
    status:
      type: "string"
      computed: true # Set by API
    role:
      type: "string"
      optional: true
      default: "user" # Applied if not specified
    created_at:
      type: "string"
      computed: true # Read-only from API
```

## Security Best Practices

- **Credential Storage**: Use environment variables or Terraform Cloud workspace secrets
- **Sensitive Fields**: Mark sensitive attributes to exclude them from logs and plan output
- **API Security**: Support for modern authentication methods with automatic token refresh
- **Input Validation**: Multiple layers of validation prevent malformed API requests
- **Audit Trail**: Comprehensive logging of API interactions for security monitoring

## Migration from Hardcoded Providers

This scaffolding makes it easy to migrate existing hardcoded providers:

1. **Extract Configuration**: Move hardcoded values to YAML configuration files
2. **Standardize Patterns**: Replace custom CRUD logic with generic implementations
3. **Centralize Authentication**: Use the built-in authentication framework
4. **Leverage Validation**: Replace custom validation with configurable rules
5. **Maintain Compatibility**: Keep existing resource names and schemas for smooth migration

## Support and Documentation

- **[Developer Quick Start](developer-quickstart.md)** - Get up and running quickly
- **[Authentication Methods](authentication-methods.md)** - Complete authentication guide
- **[Resource Configuration](resource-configuration.md)** - Full resource configuration reference
- **[API Client Configuration](api-client-configuration.md)** - HTTP client setup and tuning
- **[Generic Scaffolding Guide](generic-scaffolding-guide.md)** - Deep dive into the framework

---

**Transform any REST API into infrastructure-as-code in minutes, not weeks.**
