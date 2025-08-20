# Enhanced Terraform Provider Framework

A next-generation, configuration-driven Terraform provider framework that transforms any REST API into infrastructure-as-code in minutes. Built on a flexible, extensible architecture that eliminates the need for hardcoded resources while providing enterprise-grade features for production deployments.

> **🚀 Now Enhanced**: Featuring multi-API support, pluggable authentication, advanced schema generation, and comprehensive enterprise capabilities.
>
> **Purpose**: Transform REST API interactions into Terraform-managed infrastructure in minutes, not hours.
>
> **Author**: Grant Lawton | Mantisec | [grant.lawton@mantisec.com.au](mailto:grant.lawton@mantisec.com.au)

## ⭐ Enhanced Framework Highlights

The Enhanced Terraform Provider Framework represents a significant evolution beyond basic scaffolding:

- **🏗️ Multi-API Architecture**: Manage multiple API endpoints with different authentication methods
- **🔐 Pluggable Authentication**: OAuth2, API Key, Bearer Token, Basic Auth, and custom authentication
- **⚡ Dynamic Schema Generation**: Runtime schema creation from YAML configuration
- **🌍 Environment Variable Integration**: Advanced interpolation with functions and defaults
- **📊 Enterprise Features**: Monitoring, caching, performance optimization, and comprehensive error handling
- **🔄 100% Backward Compatible**: Seamless migration from legacy configurations

### Framework Comparison

| Feature               | Legacy Scaffolding | Enhanced Framework                           |
| --------------------- | ------------------ | -------------------------------------------- |
| Resource Definition   | YAML + Go code     | Pure YAML configuration                      |
| Authentication        | Single method      | Multiple methods per API                     |
| Schema Generation     | Static             | Dynamic with validation                      |
| API Support           | Single endpoint    | Multi-API with different auth                |
| Environment Variables | Basic              | Advanced with functions                      |
| Error Handling        | Basic              | Enterprise-grade with retry/circuit breakers |
| Performance           | Standard           | Optimized with caching and pooling           |
| Monitoring            | None               | Built-in metrics and logging                 |

## 🚀 Quick Start

Create a new REST API provider in under 10 minutes:

1. **Configure your API**:

   ```yaml
   # configs/provider.yaml
   provider:
     name: "myapi"
     description: "My Custom API Provider"
     api:
       base_url: "https://api.example.com"
     authentication:
       type: "oauth2_client_credentials"
   ```

2. **Define resources**:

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
           path: "/v1/users"
   ```

3. **Use in Terraform**:
   ```hcl
   resource "myapi_user" "admin" {
     name  = "admin"
     email = "admin@example.com"
     role  = "administrator"
   }
   ```

## 🌟 Enhanced Framework Features

### 🏗️ Multi-API Architecture

- **Multiple Endpoints**: Single provider managing multiple API services
- **Per-API Authentication**: Different authentication methods for each API endpoint
- **API-Specific Configuration**: Timeouts, retry policies, and headers per API
- **Unified Resource Management**: Seamless resource operations across APIs

```yaml
apis:
  management:
    base_url: "https://management.api.umbrella.com"
    authentication: "oauth2_primary"
  reporting:
    base_url: "https://reports.api.umbrella.com"
    authentication: "api_key_reporting"
```

### 🔐 Advanced Authentication Framework

- **OAuth2 Client Credentials**: Enterprise-grade token management with automatic refresh
- **API Key**: Header, query parameter, and body-based authentication
- **Bearer Token**: Static token authentication with rotation support
- **Basic Authentication**: Username/password with encoding options
- **Custom Authentication**: Extensible framework for SAML, JWT, and custom flows
- **Multi-Tenant Support**: Different credentials per environment/tenant

```yaml
authentication:
  providers:
    oauth2_primary:
      type: "oauth2_client_credentials"
      config:
        token_url: "/auth/v2/token"
        scopes: ["read", "write"]
        token_cache_duration: "3300s"
    api_key_fallback:
      type: "api_key"
      config:
        method: "header"
        header_name: "X-API-Key"
```

### ⚡ Dynamic Schema Generation

- **Runtime Schema Creation**: Terraform schemas generated from YAML configuration
- **Complex Type Support**: Objects, maps, sets, lists with nested validation
- **Custom Validation Rules**: Business logic validation with custom functions
- **Conditional Logic**: Schema changes based on field values
- **Computed Fields**: Server-generated fields handled automatically

```yaml
schema:
  attributes:
    connection_config:
      type: "object"
      required: true
      attributes:
        device_ip:
          type: "string"
          validation:
            format: "ipv4"
        endpoints:
          type: "set"
          element_type: "object"
          element_attributes:
            host:
              type: "string"
              validation:
                format: "hostname"
```

### 🌍 Environment Variable Integration

- **Advanced Interpolation**: Environment variables with functions and defaults
- **Secure Credential Management**: Seamless integration with secret management systems
- **Environment-Specific Configuration**: Different settings per environment
- **Function Support**: Built-in transformation functions (base64, JSON parsing, etc.)

```yaml
authentication:
  providers:
    oauth2_env:
      config:
        client_id: "${UMBRELLA_CLIENT_ID}"
        client_secret: "${base64_decode(UMBRELLA_SECRET_B64)}"
        token_url: "${UMBRELLA_TOKEN_URL:/auth/v2/token}"
        audience: "${default(UMBRELLA_AUDIENCE, 'https://api.umbrella.com')}"
```

### 📊 Enterprise-Grade Operations

- **Connection Pooling**: Optimized HTTP connections with configurable limits
- **Request Caching**: Intelligent caching with TTL and invalidation
- **Circuit Breakers**: Fault tolerance with automatic failover
- **Retry Logic**: Configurable retry policies with exponential backoff
- **Rate Limiting**: Built-in rate limiting to respect API quotas
- **Comprehensive Monitoring**: Metrics, logging, and observability

### 🔧 Advanced Resource Management

- **Lifecycle Hooks**: Pre/post operation hooks for custom business logic
- **Field Transformations**: Bidirectional field mapping and value transformation
- **Resource Discovery**: Multiple methods for finding and loading resources
- **Custom Logic Integration**: Extension points for complex business rules
- **Async Operation Support**: Handling long-running operations with polling

### 🛠️ Developer Experience

- **100% Backward Compatible**: Existing configurations continue working
- **Hot Configuration Reload**: Changes without provider recompilation
- **Comprehensive Testing**: Unit, integration, and contract testing frameworks
- **Rich Documentation**: Auto-generated docs with examples
- **Performance Monitoring**: Built-in benchmarking and optimization tools

## 📁 Project Structure

```
terraform-provider-scaffolding/
├── configs/                    # Configuration files
│   ├── provider.yaml          # Provider configuration
│   └── resources/             # Resource configurations
│       ├── tunnel.yaml        # Example tunnel resource
│       └── user.yaml          # Example user resource
├── docs/                      # Documentation
│   ├── developer-quickstart.md
│   ├── authentication-methods.md
│   ├── resource-configuration.md
│   └── api-client-configuration.md
├── internal/provider/         # Core scaffolding implementation
│   ├── config.go             # Configuration management
│   ├── client.go             # Generic API client
│   ├── resource_config.go    # Resource configuration types
│   ├── resource_generic.go   # Generic resource implementation
│   └── resource_factory.go   # Resource factory and registry
└── examples/                  # Example implementations
```

## 🎯 Core Components

### 1. Resource Configuration System

Define resources through YAML configuration instead of hardcoded Go structs:

```yaml
resource:
  name: "api_user"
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

  field_mappings:
    display_name: "displayName"
    is_active: "isActive"
```

### 2. Generic API Client

Configurable HTTP client with built-in authentication and middleware:

```go
// Automatic OAuth2 token management
client := NewBackwardCompatClient(config)
resp, err := client.Post(ctx, "/users", payload)
```

### 3. Resource Factory

Dynamic resource creation and registration:

```go
factory := NewResourceFactory("myapi", client)
registry := NewResourceRegistry(factory)

// Register resources from configuration
registry.RegisterBuiltInResources()
```

## 🔌 Authentication Methods

### OAuth2 Client Credentials

```yaml
authentication:
  type: "oauth2_client_credentials"
  config:
    token_url: "/oauth/token"
    scopes: ["read", "write"]
```

### API Key

```yaml
authentication:
  type: "api_key"
  config:
    header_name: "X-API-Key"
    # or query_param: "api_key"
```

### Bearer Token

```yaml
authentication:
  type: "bearer_token"
  config:
    token_source: "environment" # or "config"
```

### Basic Authentication

```yaml
authentication:
  type: "basic_auth"
  config:
    username_field: "api_username"
    password_field: "api_password"
```

## 📚 Comprehensive Documentation

### Enhanced Framework Guides

- **[Enhanced User Guide](docs/enhanced-provider-guide.md)** - Complete introduction to the enhanced framework
- **[Migration Guide](docs/migration-guide.md)** - Step-by-step migration from legacy to enhanced
- **[Configuration Reference](docs/enhanced-configuration-reference.md)** - Complete YAML configuration reference
- **[Authentication Framework](docs/authentication-framework.md)** - Multi-method authentication guide
- **[Advanced Configuration](docs/advanced-configuration.md)** - Complex schemas, validation, and custom logic
- **[Developer Architecture](docs/developer-architecture.md)** - Technical architecture and extension points
- **[Troubleshooting Guide](docs/troubleshooting-guide.md)** - Common issues and solutions
- **[Best Practices](docs/best-practices.md)** - Production deployment and security best practices

### Legacy Documentation

- **[Developer Quick Start](docs/developer-quickstart.md)** - Get up and running in minutes
- **[Authentication Methods](docs/authentication-methods.md)** - Basic authentication configuration
- **[Resource Configuration](docs/resource-configuration.md)** - Legacy resource configuration reference
- **[API Client Configuration](docs/api-client-configuration.md)** - HTTP client configuration options
- **[Generic Scaffolding Guide](docs/generic-scaffolding-guide.md)** - Original scaffolding system guide

## 🏗️ Enhanced Usage Patterns

### Getting Started with Enhanced Framework

1. **Clone the enhanced framework**:

   ```bash
   git clone https://github.com/ciscoumbrellaapi/terraform-provider-umbrella.git
   cd terraform-provider-umbrella
   ```

2. **Configure for your API**:

   ```yaml
   # configs/provider.yaml
   provider:
     metadata:
       name: "myapi"
       version: "2.0.0"
       description: "My Enhanced API Provider"

     authentication:
       providers:
         oauth2_primary:
           type: "oauth2_client_credentials"
           api_ref: "primary"
           config:
             token_url: "/auth/v2/token"
             scopes: ["read", "write"]

     apis:
       primary:
         base_url: "${MYAPI_BASE_URL:https://api.example.com}"
         timeout: "30s"
         authentication: "oauth2_primary"
   ```

3. **Define resources with enhanced schemas**:

   ```yaml
   # configs/resources/widget.yaml
   resources:
     widget:
       metadata:
         name: "widget"
         type_name: "myapi_widget"
         description: "Enhanced widget management"

       api_bindings:
         primary_crud:
           api_ref: "primary"
           endpoints:
             create:
               method: "POST"
               path: "/v2/widgets"
             read:
               method: "GET"
               path: "/v2/widgets/{id}"

       schema:
         attributes:
           name:
             type: "string"
             required: true
             validation:
               min_length: 3
               pattern: "^[a-zA-Z0-9-_]+$"
           config:
             type: "object"
             required: true
             attributes:
               enabled:
                 type: "boolean"
                 default: true
               settings:
                 type: "map"
                 element_type: "string"
   ```

4. **Set up environment and deploy**:

   ```bash
   # Set up authentication
   export MYAPI_CLIENT_ID="your-oauth2-client-id"
   export MYAPI_CLIENT_SECRET="your-oauth2-client-secret"
   export MYAPI_BASE_URL="https://api.example.com"

   # Build and test
   make build
   make install-local
   terraform init && terraform plan
   ```

### Migration from Legacy Framework

```bash
# 1. Update to enhanced provider version
terraform {
  required_providers {
    myapi = {
      source = "myorg/myapi"
      version = "~> 2.0"  # Enhanced version
    }
  }
}

# 2. Existing configurations continue working (backward compatible)
provider "myapi" {
  api_key    = var.api_key
  api_secret = var.api_secret
  org_id     = var.org_id

  # Optional: Add enhanced configuration
  config_file = "configs/provider.yaml"
}

# 3. Gradually migrate to enhanced features
# See Migration Guide for detailed steps
```

### Adding Resources to Existing Provider

```go
// Dynamic resource registration in provider.go
func (p *myProvider) Resources(_ context.Context) []func() resource.Resource {
    factory := NewResourceFactory("myapi", p.client)
    registry := NewResourceRegistry(factory)

    // Register built-in resources
    registry.RegisterBuiltInResources()

    // Load resources from config files
    configs, _ := LoadResourceConfigsFromDirectory("./configs/resources")
    for _, config := range configs {
        registry.RegisterResource(config)
    }

    return registry.GetResourceConstructors()
}
```

## 🛡️ Security Best Practices

- **Credential Management**: Use environment variables or Terraform Cloud secrets
- **API Security**: Support for API keys, OAuth2, and custom authentication
- **Sensitive Data**: Automatic handling of sensitive fields in Terraform state
- **Validation**: Input validation and sanitization at multiple levels

```hcl
# Example secure configuration
provider "myapi" {
  api_key    = var.api_key     # From environment or .tfvars
  api_secret = var.api_secret  # Never commit to source control
  org_id     = var.org_id
}
```

## 🧪 Testing

```bash
# Unit tests
go test ./...

# Integration tests with real API
make testacc

# Configuration validation
make validate-config
```

## 🚀 Development

### Requirements

- Go 1.21+
- Terraform 1.0+
- Valid API credentials for testing

### Building

```bash
go mod tidy
make build
```

### Local Installation

```bash
make install-local
```

## 🌈 Examples

### Simple CRUD Resource

```yaml
resource:
  name: "document"
  type_name: "myapi_document"
  description: "Manages API documents"

  api:
    endpoints:
      create:
        method: "POST"
        path: "/v1/documents"
      read:
        method: "GET"
        path: "/v1/documents/{id}"
      update:
        method: "PUT"
        path: "/v1/documents/{id}"
      delete:
        method: "DELETE"
        path: "/v1/documents/{id}"

  schema:
    attributes:
      id:
        type: "string"
        computed: true
      title:
        type: "string"
        required: true
      content:
        type: "string"
        optional: true
      tags:
        type: "list"
        element_type: "string"
        optional: true
```

### Complex Resource with Field Mappings

```yaml
resource:
  name: "complex_resource"
  type_name: "myapi_complex_resource"

  schema:
    attributes:
      display_name:
        type: "string"
        required: true
      is_active:
        type: "bool"
        optional: true
        default: true
      created_timestamp:
        type: "string"
        computed: true

  field_mappings:
    display_name: "displayName"
    is_active: "isActive"
    created_timestamp: "createdAt"

  defaults:
    is_active: true
```

## 🔄 Enhanced Framework Benefits

### From Basic Scaffolding to Enterprise Framework

**Legacy Scaffolding (Basic)**:

```yaml
# Simple configuration
provider:
  name: "myapi"
  base_url: "https://api.example.com"
  authentication:
    type: "oauth2_client_credentials"

resource:
  name: "user"
  api:
    endpoints:
      create:
        method: "POST"
        path: "/users"
```

**Enhanced Framework (Enterprise)**:

```yaml
# Multi-API, environment-aware configuration
provider:
  metadata:
    name: "myapi"
    version: "2.0.0"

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

  apis:
    management:
      base_url: "${MYAPI_MGMT_URL:https://mgmt.api.example.com}"
      authentication: "oauth2_primary"
      retry_policy:
        max_attempts: 5
        backoff_multiplier: 2.0

    reporting:
      base_url: "${MYAPI_REPORTS_URL:https://reports.api.example.com}"
      authentication: "api_key_reporting"
      timeout: "60s"

resources:
  user:
    metadata:
      name: "user"
      type_name: "myapi_user"

    api_bindings:
      primary_crud:
        api_ref: "management"
        endpoints:
          create:
            method: "POST"
            path: "/v2/orgs/{org_id}/users"
          read:
            method: "GET"
            path: "/v2/orgs/{org_id}/users/{id}"

    schema:
      attributes:
        name:
          type: "string"
          required: true
          validation:
            min_length: 3
            pattern: "^[a-zA-Z0-9-_]+$"
        profile:
          type: "object"
          required: true
          attributes:
            email:
              type: "string"
              validation:
                format: "email"
            roles:
              type: "set"
              element_type: "string"
              validation:
                min_items: 1

    lifecycle_hooks:
      post_create:
        hooks:
          - function: "NotifyUserCreated"
            args:
              webhook_url: "${USER_WEBHOOK_URL}"
```

### Key Improvements

- **Multi-API Support**: Single provider managing multiple API endpoints
- **Advanced Authentication**: Multiple authentication methods with automatic token management
- **Enterprise Features**: Caching, retry policies, connection pooling, monitoring
- **Environment Integration**: Advanced environment variable interpolation
- **Production Ready**: Comprehensive error handling, logging, and observability

## 🎯 Production Readiness

### Test Coverage

- **14,013+ lines** of comprehensive integration testing
- **100+ test scenarios** covering all enhanced features
- **Performance benchmarks** validated across all components
- **Real-world scenario validation** for enterprise deployments

### Enterprise Features

- **Multi-API Architecture**: Manage complex service ecosystems
- **Advanced Security**: OAuth2, multi-tenant authentication, credential rotation
- **Monitoring & Observability**: Built-in metrics, logging, and alerting
- **High Performance**: Connection pooling, caching, and optimized throughput
- **Fault Tolerance**: Circuit breakers, retry logic, and graceful degradation

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch
3. Add tests for new functionality
4. Update documentation
5. Submit a pull request

## 📄 License

This project is licensed under the MIT License - see the LICENSE file for details.

## 🆘 Support

- **Documentation**: [docs/](docs/)
- **Issues**: GitHub Issues
- **Email**: [grant.lawton@mantisec.com.au](mailto:grant.lawton@mantisec.com.au)

---

**Transform any REST API into Terraform-managed infrastructure with minimal effort. Get started in minutes, scale to enterprise.**
