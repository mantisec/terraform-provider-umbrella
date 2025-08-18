# Developer Quick Start Guide

Get up and running with the Generic REST API Provider Scaffolding in under 30 minutes. This guide walks you through creating your first configurable Terraform provider from start to finish.

## Table of Contents

1. [Prerequisites](#prerequisites)
2. [Quick Setup (5 minutes)](#quick-setup-5-minutes)
3. [Create Your First Resource (10 minutes)](#create-your-first-resource-10-minutes)
4. [Test Your Provider (5 minutes)](#test-your-provider-5-minutes)
5. [Add Authentication (5 minutes)](#add-authentication-5-minutes)
6. [Advanced Features (5+ minutes)](#advanced-features-5-minutes)
7. [Next Steps](#next-steps)

## Prerequisites

Before you start, ensure you have:

- **Go 1.21+** installed
- **Terraform 1.0+** installed
- **Git** for version control
- **Access to a REST API** you want to manage (or use a test API)

### Test API Options

If you don't have an API to work with, use one of these test APIs:

- **JSONPlaceholder**: `https://jsonplaceholder.typicode.com` (Free, no auth)
- **HTTPBin**: `https://httpbin.org` (Free, testing utilities)
- **ReqRes**: `https://reqres.in` (Free, simulated API)

## Quick Setup (5 minutes)

### 1. Clone the Scaffolding

```bash
# Clone the scaffolding template
git clone https://github.com/your-org/terraform-provider-scaffolding.git terraform-provider-myapi
cd terraform-provider-myapi

# Initialize your provider
git remote remove origin
git remote add origin https://github.com/your-org/terraform-provider-myapi.git
```

### 2. Update Module Name

```bash
# Update go.mod
sed -i 's/terraform-provider-umbrella/terraform-provider-myapi/g' go.mod

# Update imports in Go files
find . -name "*.go" -exec sed -i 's/terraform-provider-umbrella/terraform-provider-myapi/g' {} \;
```

### 3. Configure Provider

Edit [`configs/provider.yaml`](configs/provider.yaml):

```yaml
provider:
  name: "myapi"
  version: "1.0.0"
  description: "My Custom API Provider"

  api:
    base_url: "https://jsonplaceholder.typicode.com"
    timeout: "30s"
    retry_attempts: 3

  authentication:
    type: "api_key" # We'll start simple
    config:
      method: "header"
      header_name: "X-API-Key"

  provider_schema:
    attributes:
      api_key:
        type: "string"
        required: true
        sensitive: true
        description: "API key for authentication"
      base_url:
        type: "string"
        optional: true
        description: "Custom API base URL"

  default_headers:
    User-Agent: "terraform-provider-myapi/1.0.0"
    Accept: "application/json"
```

### 4. Build and Test

```bash
# Download dependencies
go mod tidy

# Build the provider
make build

# Verify it compiles
./terraform-provider-myapi --help
```

## Create Your First Resource (10 minutes)

Let's create a simple "user" resource using the JSONPlaceholder API.

### 1. Create Resource Configuration

Create [`configs/resources/user.yaml`](configs/resources/user.yaml):

```yaml
resource:
  name: "user"
  type_name: "myapi_user"
  description: "Manages users in the API"

  api:
    endpoints:
      create:
        method: "POST"
        path: "/users"
      read:
        method: "GET"
        path: "/users/{id}"
      update:
        method: "PUT"
        path: "/users/{id}"
      delete:
        method: "DELETE"
        path: "/users/{id}"

  schema:
    attributes:
      id:
        type: "string"
        computed: true
        description: "User ID"
      name:
        type: "string"
        required: true
        description: "User's full name"
      username:
        type: "string"
        required: true
        description: "User's username"
      email:
        type: "string"
        required: true
        description: "User's email address"
      phone:
        type: "string"
        optional: true
        description: "User's phone number"
      website:
        type: "string"
        optional: true
        description: "User's website URL"

  # No field mappings needed - API uses same names as Terraform
  field_mappings: {}

  defaults: {}
```

### 2. Register Resource in Provider

Update [`internal/provider/provider.go`](internal/provider/provider.go):

```go
// Add this import if not already present
import (
    "os"
    "path/filepath"
)

// Update the Resources method
func (p *MyApiProvider) Resources(_ context.Context) []func() resource.Resource {
    factory := NewResourceFactory("myapi", p.client)
    registry := NewResourceRegistry(factory)

    // Register built-in resources
    if err := registry.RegisterBuiltInResources(); err != nil {
        // In production, handle this more gracefully
        panic(fmt.Sprintf("Failed to register built-in resources: %v", err))
    }

    // Load additional resources from config directory
    configDir := filepath.Join(".", "configs", "resources")
    if configFiles, err := filepath.Glob(filepath.Join(configDir, "*.yaml")); err == nil {
        for _, configFile := range configFiles {
            if config, err := LoadResourceConfigFromFile(configFile); err == nil {
                registry.RegisterResource(config)
            }
        }
    }

    return registry.GetResourceConstructors()
}
```

### 3. Add Resource Loading Function

Create the missing function in [`internal/provider/resource_factory.go`](internal/provider/resource_factory.go):

```go
import (
    "io/ioutil"
    "gopkg.in/yaml.v2"
)

// Add this function to resource_factory.go
func LoadResourceConfigFromFile(filepath string) (*ResourceConfig, error) {
    data, err := ioutil.ReadFile(filepath)
    if err != nil {
        return nil, fmt.Errorf("failed to read config file %s: %w", filepath, err)
    }

    var wrapper struct {
        Resource *ResourceConfig `yaml:"resource"`
    }

    if err := yaml.Unmarshal(data, &wrapper); err != nil {
        return nil, fmt.Errorf("failed to parse config file %s: %w", filepath, err)
    }

    if wrapper.Resource == nil {
        return nil, fmt.Errorf("no resource configuration found in %s", filepath)
    }

    return wrapper.Resource, nil
}
```

## Test Your Provider (5 minutes)

### 1. Install Provider Locally

```bash
# Build and install
make install-local

# Verify installation
ls ~/.terraform.d/plugins/local/yourorg/myapi/1.0.0/
```

### 2. Create Test Configuration

Create [`example/main.tf`](example/main.tf):

```hcl
terraform {
  required_providers {
    myapi = {
      source  = "local/yourorg/myapi"
      version = "1.0.0"
    }
  }
}

provider "myapi" {
  api_key = "dummy-key"  # JSONPlaceholder doesn't need real auth
}

resource "myapi_user" "example" {
  name     = "John Doe"
  username = "johndoe"
  email    = "john@example.com"
  phone    = "+1-234-567-8900"
  website  = "https://johndoe.com"
}

output "user_id" {
  value = myapi_user.example.id
}
```

### 3. Run Terraform

```bash
cd example

# Initialize
terraform init

# Plan
terraform plan

# Apply
terraform apply
```

If everything works, you should see your user resource created!

## Add Authentication (5 minutes)

Let's upgrade to OAuth2 authentication for a more realistic setup.

### 1. Update Provider Configuration

Edit [`configs/provider.yaml`](configs/provider.yaml):

```yaml
provider:
  name: "myapi"

  api:
    base_url: "https://api.example.com" # Your real API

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

### 2. Update Resource Endpoints

Update [`configs/resources/user.yaml`](configs/resources/user.yaml) to include organization:

```yaml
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
```

### 3. Update Terraform Configuration

Update [`example/main.tf`](example/main.tf):

```hcl
provider "myapi" {
  api_key    = var.client_id
  api_secret = var.client_secret
  org_id     = var.org_id
}

variable "client_id" {
  description = "OAuth2 Client ID"
  type        = string
  sensitive   = true
}

variable "client_secret" {
  description = "OAuth2 Client Secret"
  type        = string
  sensitive   = true
}

variable "org_id" {
  description = "Organization ID"
  type        = string
}
```

Create [`example/terraform.tfvars`](example/terraform.tfvars):

```hcl
client_id     = "your-client-id"
client_secret = "your-client-secret"
org_id        = "your-org-id"
```

## Advanced Features (5+ minutes)

### 1. Add Field Mappings

If your API uses different field names, add mappings to [`configs/resources/user.yaml`](configs/resources/user.yaml):

```yaml
field_mappings:
  # Terraform field -> API field
  full_name: "name"
  user_name: "username"
  email_address: "email"
  phone_number: "phone"
  website_url: "website"
```

### 2. Add Validation

Add validation rules to your resource:

```yaml
schema:
  attributes:
    email:
      type: "string"
      required: true
      description: "User's email address"
      validators:
        - type: "email_format"

    phone:
      type: "string"
      optional: true
      description: "User's phone number"
      validators:
        - type: "phone_number"
          config:
            format: "international"
```

### 3. Add Default Values

Add defaults for optional fields:

```yaml
defaults:
  website: "https://example.com"
  phone: ""
```

### 4. Create Additional Resources

Create [`configs/resources/post.yaml`](configs/resources/post.yaml):

```yaml
resource:
  name: "post"
  type_name: "myapi_post"
  description: "Manages blog posts"

  api:
    endpoints:
      create:
        method: "POST"
        path: "/posts"
      read:
        method: "GET"
        path: "/posts/{id}"
      update:
        method: "PUT"
        path: "/posts/{id}"
      delete:
        method: "DELETE"
        path: "/posts/{id}"

  schema:
    attributes:
      id:
        type: "string"
        computed: true
        description: "Post ID"
      title:
        type: "string"
        required: true
        description: "Post title"
      body:
        type: "string"
        required: true
        description: "Post content"
      user_id:
        type: "string"
        required: true
        description: "ID of the user who owns this post"

  field_mappings:
    user_id: "userId"

  defaults: {}
```

### 5. Use Resources Together

Update [`example/main.tf`](example/main.tf):

```hcl
resource "myapi_user" "author" {
  name     = "Jane Smith"
  username = "janesmith"
  email    = "jane@example.com"
}

resource "myapi_post" "article" {
  title   = "Getting Started with Terraform"
  body    = "This is a comprehensive guide to using Terraform..."
  user_id = myapi_user.author.id
}

output "author_id" {
  value = myapi_user.author.id
}

output "post_id" {
  value = myapi_post.article.id
}
```

### 6. Enable Debug Mode

For troubleshooting, add debug configuration:

```yaml
# Add to configs/provider.yaml
debug:
  enabled: true
  log_requests: true
  log_responses: true
  mask_sensitive: true
```

## Next Steps

Congratulations! You now have a working Terraform provider. Here's what to do next:

### Immediate Next Steps

1. **Add More Resources**: Create additional YAML configurations for other API endpoints
2. **Improve Error Handling**: Add custom error messages and validation
3. **Add Tests**: Create unit and acceptance tests for your resources
4. **Documentation**: Generate documentation from your configurations

### Intermediate Steps

1. **Custom Authentication**: Implement custom authentication if needed
2. **Field Transformations**: Add complex field mapping logic
3. **Custom Validation**: Implement domain-specific validators
4. **Import Support**: Add import functionality for existing resources

### Advanced Steps

1. **Performance Optimization**: Implement caching and connection pooling
2. **Monitoring**: Add metrics and observability
3. **CI/CD Pipeline**: Set up automated testing and releases
4. **Publishing**: Publish to the Terraform Registry

### Useful Commands

```bash
# Development workflow
make build                    # Build the provider
make install-local           # Install locally for testing
make test                    # Run unit tests
make testacc                 # Run acceptance tests
make validate-config         # Validate configuration files

# Testing workflow
cd example
terraform init               # Initialize Terraform
terraform plan              # Plan changes
terraform apply             # Apply changes
terraform destroy           # Clean up resources

# Debugging
export TF_LOG=DEBUG         # Enable Terraform debug logging
export TF_LOG_PROVIDER=DEBUG # Enable provider debug logging
```

### Configuration Templates

Create these templates for faster resource development:

#### Basic Resource Template

```yaml
# templates/resource.yaml
resource:
  name: "RESOURCE_NAME"
  type_name: "myapi_RESOURCE_NAME"
  description: "Manages RESOURCE_NAME resources"

  api:
    endpoints:
      create:
        method: "POST"
        path: "/v1/organizations/{org_id}/RESOURCE_NAME"
      read:
        method: "GET"
        path: "/v1/organizations/{org_id}/RESOURCE_NAME/{id}"
      update:
        method: "PUT"
        path: "/v1/organizations/{org_id}/RESOURCE_NAME/{id}"
      delete:
        method: "DELETE"
        path: "/v1/organizations/{org_id}/RESOURCE_NAME/{id}"

  schema:
    attributes:
      id:
        type: "string"
        computed: true
        description: "Resource ID"
      name:
        type: "string"
        required: true
        description: "Resource name"

  field_mappings: {}
  defaults: {}
```

#### Terraform Configuration Template

```hcl
# templates/main.tf
terraform {
  required_providers {
    myapi = {
      source  = "local/yourorg/myapi"
      version = "1.0.0"
    }
  }
}

provider "myapi" {
  api_key    = var.api_key
  api_secret = var.api_secret
  org_id     = var.org_id
}

variable "api_key" {
  description = "API Key"
  type        = string
  sensitive   = true
}

variable "api_secret" {
  description = "API Secret"
  type        = string
  sensitive   = true
}

variable "org_id" {
  description = "Organization ID"
  type        = string
}

# Add your resources here
```

### Helpful Resources

- **[Generic Scaffolding Guide](generic-scaffolding-guide.md)** - Comprehensive architecture guide
- **[Authentication Methods](authentication-methods.md)** - Complete authentication reference
- **[Resource Configuration](resource-configuration.md)** - Detailed resource configuration guide
- **[API Client Configuration](api-client-configuration.md)** - HTTP client optimization guide

### Community and Support

- **GitHub Issues**: Report bugs and request features
- **Examples**: Check the `examples/` directory for more complex setups
- **Documentation**: Generate provider documentation automatically

---

**You're now ready to build powerful, configurable Terraform providers in minutes instead of hours!**
