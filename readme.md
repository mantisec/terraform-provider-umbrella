# Generic REST API Client-Based Terraform Provider Scaffolding

A flexible, configuration-driven Terraform provider scaffolding that can work with any REST API. Instead of writing custom code for each resource, define resources through YAML configuration files and leverage the generic client framework.

> **Purpose**: Transform REST API interactions into Terraform-managed infrastructure in minutes, not hours.
>
> **Author**: Grant Lawton | Mantisec | [grant.lawton@mantisec.com.au](mailto:grant.lawton@mantisec.com.au)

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

## 🌟 Features

### ✅ Configuration-Driven Resources

- **YAML Configuration**: Define resources without writing Go code
- **Dynamic Schema Generation**: Terraform schemas generated from configuration
- **Field Mapping**: Automatic conversion between Terraform and API field formats
- **Default Values**: Configurable defaults for optional fields

### 🔐 Multi-Method Authentication

- **OAuth2 Client Credentials**: Built-in token management and refresh
- **API Key**: Header-based and query parameter authentication
- **Bearer Token**: Simple token-based authentication
- **Basic Auth**: Username/password authentication
- **Custom Auth**: Extensible interface for custom authentication methods

### ⚡ Generic CRUD Operations

- **Automatic CRUD**: Create, Read, Update, Delete operations from configuration
- **Path Parameters**: Dynamic URL building with parameter substitution
- **Error Handling**: Consistent error handling across all resources
- **Validation**: Built-in and custom validation support

### 🛠️ Developer Experience

- **Type Safety**: Strong typing throughout the framework
- **Hot Reload**: Configuration changes without code recompilation
- **Testing Support**: Built-in test utilities and patterns
- **Documentation Generation**: Auto-generated documentation from configuration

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

## 📚 Documentation

- **[Developer Quick Start](docs/developer-quickstart.md)** - Get up and running in minutes
- **[Authentication Methods](docs/authentication-methods.md)** - Comprehensive auth configuration guide
- **[Resource Configuration](docs/resource-configuration.md)** - Complete resource configuration reference
- **[API Client Configuration](docs/api-client-configuration.md)** - HTTP client configuration options
- **[Generic Scaffolding Guide](docs/generic-scaffolding-guide.md)** - Deep dive into the scaffolding system

## 🏗️ Usage Patterns

### Creating a New Provider

1. **Copy the scaffolding**:

   ```bash
   git clone https://github.com/your-org/terraform-provider-scaffolding.git terraform-provider-myapi
   cd terraform-provider-myapi
   ```

2. **Configure your provider**:

   ```yaml
   # configs/provider.yaml
   provider:
     name: "myapi"
     base_url: "https://api.example.com"
   ```

3. **Add resources**:

   ```yaml
   # configs/resources/widget.yaml
   resource:
     name: "widget"
     type_name: "myapi_widget"
     # ... configuration
   ```

4. **Build and test**:
   ```bash
   make build
   make install-local
   terraform init && terraform plan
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

## 🔄 Migration from Hardcoded Providers

Transform existing hardcoded providers into configurable ones:

**Before (hardcoded)**:

```go
resp.TypeName = "umbrella_tunnel"
path := "/v2/organizations/123/tunnels"
```

**After (configurable)**:

```go
resp.TypeName = r.config.TypeName
path := r.buildEndpointURL(r.config.Endpoints.Create, params)
```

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
