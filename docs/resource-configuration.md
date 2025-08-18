# Resource Configuration Guide

This comprehensive guide explains how to configure resources using YAML configuration files in the Generic REST API Provider Scaffolding. Resources are defined declaratively through configuration rather than hardcoded Go structs, enabling rapid development and easy maintenance.

## Table of Contents

1. [Overview](#overview)
2. [Configuration Structure](#configuration-structure)
3. [Resource Definition](#resource-definition)
4. [API Endpoints Configuration](#api-endpoints-configuration)
5. [Schema Configuration](#schema-configuration)
6. [Field Mappings](#field-mappings)
7. [Default Values](#default-values)
8. [Advanced Features](#advanced-features)
9. [Validation and Constraints](#validation-and-constraints)
10. [Best Practices](#best-practices)
11. [Examples](#examples)
12. [Troubleshooting](#troubleshooting)

## Overview

Resource configuration allows you to define Terraform resources through YAML files instead of writing Go code. This approach provides several benefits:

### Benefits

- **Rapid Development**: Create new resources in minutes
- **No Code Changes**: Add resources without Go compilation
- **Consistency**: Standardized patterns across all resources
- **Maintainability**: Easy to update endpoints, fields, and behavior
- **Validation**: Built-in configuration validation
- **Documentation**: Self-documenting resource definitions

### Configuration Flow

1. **Define Resource**: Create YAML configuration file
2. **Validation**: Configuration validated during load
3. **Registration**: Resource registered with provider
4. **Schema Generation**: Terraform schema generated automatically
5. **CRUD Operations**: Generic implementation handles API calls
6. **Field Mapping**: Data transformed between Terraform and API formats

## Configuration Structure

All resource configurations follow a standardized structure:

```yaml
resource:
  # Resource Identity
  name: string # Internal resource name
  type_name: string # Terraform resource type name
  description: string # Resource description

  # API Configuration
  api:
    endpoints: {} # CRUD endpoint definitions

  # Terraform Schema
  schema:
    attributes: {} # Field definitions

  # Data Transformation
  field_mappings: {} # Terraform ↔ API field mappings
  defaults: {} # Default values

  # Optional Extensions
  custom_logic: {} # Custom behavior hooks
  validation: {} # Custom validation rules
```

## Resource Definition

The resource definition section provides basic metadata about the resource.

### Basic Resource Definition

```yaml
resource:
  name: "user"
  type_name: "myapi_user"
  description: "Manages API user accounts"
```

### Resource Name Guidelines

- **name**: Internal identifier, used for registration and references

  - Should be lowercase, alphanumeric with underscores
  - Examples: `user`, `service_account`, `api_key`

- **type_name**: Full Terraform resource type name

  - Format: `{provider}_{resource}`
  - Examples: `myapi_user`, `acme_certificate`, `github_repository`

- **description**: Human-readable description
  - Used in generated documentation
  - Should clearly explain what the resource manages

### Extended Resource Definition

```yaml
resource:
  name: "user"
  type_name: "myapi_user"
  description: "Manages API user accounts with role-based access control"

  # Optional metadata
  version: "1.0"
  category: "identity"
  tags: ["users", "authentication", "rbac"]

  # Deprecation information
  deprecation:
    message: "Use myapi_identity_user instead"
    version: "2.0"
```

## API Endpoints Configuration

Define the REST API endpoints for CRUD operations.

### Basic Endpoint Configuration

```yaml
api:
  endpoints:
    create:
      method: "POST"
      path: "/v1/users"
    read:
      method: "GET"
      path: "/v1/users/{id}"
    update:
      method: "PUT"
      path: "/v1/users/{id}"
    delete:
      method: "DELETE"
      path: "/v1/users/{id}"
```

### Path Parameters

Use curly braces for path parameters that will be substituted at runtime:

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

Available parameters:

- `{org_id}`: Provider organization ID
- `{id}`: Resource identifier
- `{parent_id}`: Parent resource ID (for nested resources)

### Optional Endpoints

Not all endpoints are required. Common patterns:

```yaml
api:
  endpoints:
    # Required endpoints
    create:
      method: "POST"
      path: "/v1/users"
    read:
      method: "GET"
      path: "/v1/users/{id}"
    delete:
      method: "DELETE"
      path: "/v1/users/{id}"

    # Optional: Update endpoint (if API supports updates)
    update:
      method: "PUT"
      path: "/v1/users/{id}"

    # Optional: List endpoint (for import support)
    list:
      method: "GET"
      path: "/v1/users"
```

### Advanced Endpoint Configuration

```yaml
api:
  endpoints:
    create:
      method: "POST"
      path: "/v1/users"

      # Optional: Custom headers for this endpoint
      headers:
        Content-Type: "application/json"
        X-API-Version: "2"

      # Optional: Query parameters
      query_params:
        notify: "true"
        source: "terraform"

      # Optional: Request body transformation
      body_template: |
        {
          "user": {
            "name": "{{.name}}",
            "email": "{{.email}}"
          }
        }

    read:
      method: "GET"
      path: "/v1/users/{id}"

      # Optional: Response processing
      response:
        data_path: "$.user" # Extract data from nested response
        id_field: "user_id" # Custom ID field name

    update:
      method: "PATCH" # Use PATCH instead of PUT
      path: "/v1/users/{id}"

      # Optional: Conditional updates
      conditions:
        - field: "status"
          operator: "eq"
          value: "active"
```

## Schema Configuration

Define the Terraform resource schema with attributes, types, and constraints.

### Attribute Types

```yaml
schema:
  attributes:
    # String attributes
    name:
      type: "string"
      required: true
      description: "User name"

    # Integer attributes
    age:
      type: "int64"
      optional: true
      description: "User age"

    # Boolean attributes
    active:
      type: "bool"
      optional: true
      default: true
      description: "Whether user is active"

    # List attributes
    roles:
      type: "list"
      element_type: "string"
      optional: true
      description: "User roles"

    # Set attributes
    permissions:
      type: "set"
      element_type: "string"
      optional: true
      description: "User permissions"

    # Map attributes
    metadata:
      type: "map"
      element_type: "string"
      optional: true
      description: "User metadata"
```

### Attribute Properties

```yaml
schema:
  attributes:
    id:
      type: "string"
      computed: true # Set by API, read-only
      description: "User ID"

    name:
      type: "string"
      required: true # Must be specified
      description: "User name"

    email:
      type: "string"
      optional: true # Can be specified
      description: "User email"

    password:
      type: "string"
      required: true
      sensitive: true # Hidden in logs/output
      description: "User password"

    status:
      type: "string"
      optional: true
      computed: true # Can be set by user or API
      description: "User status"

    created_at:
      type: "string"
      computed: true # Always set by API
      description: "Creation timestamp"
```

### Complex Attribute Types

```yaml
schema:
  attributes:
    # Nested object
    profile:
      type: "object"
      optional: true
      description: "User profile information"
      attributes:
        first_name:
          type: "string"
          required: true
        last_name:
          type: "string"
          required: true
        bio:
          type: "string"
          optional: true

    # List of objects
    addresses:
      type: "list"
      optional: true
      description: "User addresses"
      element:
        type: "object"
        attributes:
          street:
            type: "string"
            required: true
          city:
            type: "string"
            required: true
          postal_code:
            type: "string"
            required: true
```

### Attribute Validation

```yaml
schema:
  attributes:
    email:
      type: "string"
      required: true
      description: "User email address"
      validators:
        - type: "email_format"
        - type: "string_length"
          config:
            min: 5
            max: 100

    age:
      type: "int64"
      optional: true
      description: "User age"
      validators:
        - type: "int_range"
          config:
            min: 18
            max: 120

    ip_address:
      type: "string"
      optional: true
      description: "User IP address"
      validators:
        - type: "ip_address"
        - type: "not_private_ip"

    networks:
      type: "list"
      element_type: "string"
      optional: true
      description: "Network CIDR blocks"
      validators:
        - type: "cidr_blocks"
        - type: "list_size"
          config:
            min: 1
            max: 10
```

## Field Mappings

Configure how Terraform field names map to API field names.

### Basic Field Mappings

```yaml
field_mappings:
  # Terraform field -> API field
  user_name: "userName"
  email_address: "emailAddr"
  is_active: "isActive"
  created_at: "createdAt"
  updated_at: "updatedAt"
```

### Nested Field Mappings

```yaml
field_mappings:
  # Simple mappings
  name: "userName"
  active: "isActive"

  # Nested object mappings
  profile.first_name: "profile.firstName"
  profile.last_name: "profile.lastName"
  profile.display_name: "profile.displayName"

  # Array element mappings
  addresses[].street_address: "addresses[].streetAddr"
  addresses[].postal_code: "addresses[].postalCode"
```

### Advanced Field Mappings

```yaml
field_mappings:
  # Direct mappings
  name: "userName"

  # Type conversions
  created_at:
    api_field: "createdTimestamp"
    transform: "unix_to_iso8601"

  # Conditional mappings
  status:
    api_field: "userStatus"
    mapping:
      "active": "ACTIVE"
      "inactive": "INACTIVE"
      "suspended": "SUSPENDED"

  # Complex transformations
  full_address:
    api_fields: ["street", "city", "state", "zip"]
    transform: "combine_address"
    separator: ", "

  # Computed mappings
  display_name:
    computed: true
    from_api: "profile.displayName"
    to_api: null # Don't send to API
```

## Default Values

Configure default values for optional attributes.

### Simple Defaults

```yaml
defaults:
  active: true
  role: "user"
  status: "pending"
  max_sessions: 5
```

### Conditional Defaults

```yaml
defaults:
  role: "user"

  # Conditional defaults based on other fields
  permissions:
    when:
      role: "admin"
    value: ["read", "write", "admin"]

  max_sessions:
    when:
      role: "premium"
    value: 10
    default: 5
```

### Dynamic Defaults

```yaml
defaults:
  # Computed defaults
  created_by: "terraform"
  source: "provider-{{.provider_name}}"

  # Environment-based defaults
  environment:
    from_env: "ENVIRONMENT"
    default: "development"

  # Function-based defaults
  username:
    function: "generate_username"
    params:
      prefix: "user"
      length: 8
```

## Advanced Features

### Custom Logic Hooks

Add custom behavior at different lifecycle stages:

```yaml
custom_logic:
  # Pre-create validation
  pre_create: "ValidateUserData"

  # Post-create actions
  post_create: "SendWelcomeEmail"

  # Pre-update validation
  pre_update: "ValidateUpdatePermissions"

  # Post-update actions
  post_update: "AuditUserChanges"

  # Pre-delete validation
  pre_delete: "CheckUserDependencies"

  # Custom field transformers
  field_transformer: "UserFieldTransformer"

  # Custom importers
  importer: "UserResourceImporter"
```

### Conditional Resources

Create resources conditionally:

```yaml
resource:
  name: "premium_user"
  type_name: "myapi_premium_user"
  description: "Premium user account with advanced features"

  # Conditional creation
  conditions:
    - field: "subscription_type"
      operator: "eq"
      value: "premium"

  # Feature flags
  features:
    advanced_analytics: true
    priority_support: true
    custom_branding: true
```

### Resource Dependencies

Define relationships between resources:

```yaml
resource:
  name: "user_permissions"
  type_name: "myapi_user_permissions"
  description: "User-specific permissions"

  # Dependencies
  depends_on:
    - resource: "user"
      field: "id"
      relationship: "parent"

  # Cascade behaviors
  cascade:
    delete: true # Delete permissions when user is deleted
    update: false # Don't update permissions when user changes
```

## Validation and Constraints

### Built-in Validators

```yaml
schema:
  attributes:
    email:
      type: "string"
      required: true
      validators:
        - type: "email_format"
        - type: "string_length"
          config:
            min: 5
            max: 100
        - type: "regex"
          config:
            pattern: "^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\\.[a-zA-Z]{2,}$"
            message: "Invalid email format"

    age:
      type: "int64"
      optional: true
      validators:
        - type: "int_range"
          config:
            min: 0
            max: 150

    ip_address:
      type: "string"
      optional: true
      validators:
        - type: "ip_address"
        - type: "cidr_block"

    url:
      type: "string"
      optional: true
      validators:
        - type: "url_format"
          config:
            schemes: ["http", "https"]
            require_tld: true

    phone:
      type: "string"
      optional: true
      validators:
        - type: "phone_number"
          config:
            format: "international"
            country_code: "US"
```

### Custom Validators

```yaml
schema:
  attributes:
    username:
      type: "string"
      required: true
      validators:
        - type: "custom_username_validator"
          config:
            min_length: 3
            max_length: 20
            allowed_chars: "alphanumeric_underscore"
            reserved_names: ["admin", "root", "system"]

    password:
      type: "string"
      required: true
      sensitive: true
      validators:
        - type: "password_strength"
          config:
            min_length: 8
            require_uppercase: true
            require_lowercase: true
            require_digits: true
            require_symbols: true
            forbidden_patterns: ["password", "123456"]
```

### Cross-Field Validation

```yaml
validation:
  rules:
    # Conditional requirements
    - name: "email_required_for_notifications"
      condition: "notification_enabled == true"
      requirement: "email != null && email != ''"
      message: "Email is required when notifications are enabled"

    # Field relationships
    - name: "end_date_after_start_date"
      condition: "start_date != null && end_date != null"
      requirement: "end_date > start_date"
      message: "End date must be after start date"

    # Complex validation
    - name: "admin_role_restrictions"
      condition: "role == 'admin'"
      requirements:
        - "email != null"
        - "phone != null"
        - "two_factor_enabled == true"
      message: "Admin users must have email, phone, and 2FA enabled"
```

## Best Practices

### 1. Naming Conventions

**✅ Do:**

```yaml
# Consistent naming
resource:
  name: "user_account" # snake_case
  type_name: "myapi_user_account"

schema:
  attributes:
    user_name: {} # snake_case for Terraform
    email_address: {}
    is_active: {}

field_mappings:
  user_name: "userName" # camelCase for API
  email_address: "emailAddress"
  is_active: "isActive"
```

**❌ Don't:**

```yaml
# Inconsistent naming
resource:
  name: "UserAccount" # Don't use PascalCase
  type_name: "myapi-user" # Don't use kebab-case

schema:
  attributes:
    userName: {} # Don't use camelCase in Terraform
    "email-address": {} # Don't use kebab-case
```

### 2. Schema Design

**✅ Do:**

```yaml
schema:
  attributes:
    id:
      type: "string"
      computed: true # Always have computed ID
      description: "Unique identifier"

    name:
      type: "string"
      required: true
      description: "Clear, descriptive text"

    created_at:
      type: "string"
      computed: true # Timestamps are computed
      description: "Creation timestamp in ISO 8601 format"
```

**❌ Don't:**

```yaml
schema:
  attributes:
    id:
      type: "string"
      required: true # ID should be computed, not required

    name:
      type: "string"
      optional: true # Name should usually be required
      description: "Name" # Provide better descriptions
```

### 3. Error Handling

**✅ Do:**

```yaml
# Provide meaningful error messages
validation:
  rules:
    - name: "valid_email_format"
      requirement: "email matches email_pattern"
      message: "Email must be a valid email address (e.g., user@example.com)"

    - name: "password_strength"
      requirement: "password_strength >= 3"
      message: "Password must contain at least 8 characters with uppercase, lowercase, and numbers"
```

### 4. Documentation

**✅ Do:**

```yaml
resource:
  name: "user_account"
  description: "Manages user accounts with role-based access control and notification preferences"

schema:
  attributes:
    email:
      type: "string"
      required: true
      description: "User's email address, used for notifications and login"

    role:
      type: "string"
      optional: true
      default: "user"
      description: "User role: 'user', 'admin', or 'viewer'. Determines access permissions."
```

### 5. API Integration

**✅ Do:**

```yaml
api:
  endpoints:
    create:
      method: "POST"
      path: "/v1/organizations/{org_id}/users" # Include org_id for multi-tenancy
    read:
      method: "GET"
      path: "/v1/organizations/{org_id}/users/{id}"
    update:
      method: "PUT" # Use PUT for full updates
      path: "/v1/organizations/{org_id}/users/{id}"
    delete:
      method: "DELETE"
      path: "/v1/organizations/{org_id}/users/{id}"
```

## Examples

### Simple CRUD Resource

```yaml
# configs/resources/api_key.yaml
resource:
  name: "api_key"
  type_name: "myapi_api_key"
  description: "Manages API keys for service authentication"

api:
  endpoints:
    create:
      method: "POST"
      path: "/v1/organizations/{org_id}/api-keys"
    read:
      method: "GET"
      path: "/v1/organizations/{org_id}/api-keys/{id}"
    update:
      method: "PUT"
      path: "/v1/organizations/{org_id}/api-keys/{id}"
    delete:
      method: "DELETE"
      path: "/v1/organizations/{org_id}/api-keys/{id}"

schema:
  attributes:
    id:
      type: "string"
      computed: true
      description: "API key ID"
    name:
      type: "string"
      required: true
      description: "API key name"
    key:
      type: "string"
      computed: true
      sensitive: true
      description: "Generated API key value"
    permissions:
      type: "list"
      element_type: "string"
      optional: true
      description: "List of permissions"
    expires_at:
      type: "string"
      optional: true
      description: "Expiration date in ISO 8601 format"
    created_at:
      type: "string"
      computed: true
      description: "Creation timestamp"

field_mappings:
  expires_at: "expiresAt"
  created_at: "createdAt"

defaults:
  permissions: ["read"]
```

### Complex Resource with Nested Objects

```yaml
# configs/resources/service.yaml
resource:
  name: "service"
  type_name: "myapi_service"
  description: "Manages microservices with health checks and scaling configuration"

api:
  endpoints:
    create:
      method: "POST"
      path: "/v1/organizations/{org_id}/services"
    read:
      method: "GET"
      path: "/v1/organizations/{org_id}/services/{id}"
    update:
      method: "PUT"
      path: "/v1/organizations/{org_id}/services/{id}"
    delete:
      method: "DELETE"
      path: "/v1/organizations/{org_id}/services/{id}"

schema:
  attributes:
    id:
      type: "string"
      computed: true
      description: "Service ID"
    name:
      type: "string"
      required: true
      description: "Service name"
    image:
      type: "string"
      required: true
      description: "Container image"
    port:
      type: "int64"
      required: true
      description: "Service port"

    health_check:
      type: "object"
      optional: true
      description: "Health check configuration"
      attributes:
        path:
          type: "string"
          required: true
          description: "Health check endpoint path"
        interval:
          type: "string"
          optional: true
          default: "30s"
          description: "Health check interval"
        timeout:
          type: "string"
          optional: true
          default: "5s"
          description: "Health check timeout"

    scaling:
      type: "object"
      optional: true
      description: "Auto-scaling configuration"
      attributes:
        min_instances:
          type: "int64"
          optional: true
          default: 1
          description: "Minimum instances"
        max_instances:
          type: "int64"
          optional: true
          default: 10
          description: "Maximum instances"
        cpu_threshold:
          type: "int64"
          optional: true
          default: 80
          description: "CPU threshold percentage"

    environment_variables:
      type: "map"
      element_type: "string"
      optional: true
      description: "Environment variables"

    status:
      type: "string"
      computed: true
      description: "Service status"
    created_at:
      type: "string"
      computed: true
      description: "Creation timestamp"
    updated_at:
      type: "string"
      computed: true
      description: "Last update timestamp"

field_mappings:
  environment_variables: "environmentVariables"
  health_check.path: "healthCheck.path"
  health_check.interval: "healthCheck.interval"
  health_check.timeout: "healthCheck.timeout"
  scaling.min_instances: "scaling.minInstances"
  scaling.max_instances: "scaling.maxInstances"
  scaling.cpu_threshold: "scaling.cpuThreshold"
  created_at: "createdAt"
  updated_at: "updatedAt"

defaults:
  health_check:
    path: "/health"
    interval: "30s"
    timeout: "5s"
  scaling:
    min_instances: 1
    max_instances: 10
    cpu_threshold: 80

validation:
  rules:
    - name: "valid_port_range"
      requirement: "port >= 1 && port <= 65535"
      message: "Port must be between 1 and 65535"

    - name: "scaling_min_max"
      condition: "scaling != null"
      requirement: "scaling.max_instances >= scaling.min_instances"
      message: "Maximum instances must be greater than or equal to minimum instances"
```

### Resource with Custom Logic

```yaml
# configs/resources/certificate.yaml
resource:
  name: "certificate"
  type_name: "myapi_certificate"
  description: "Manages SSL/TLS certificates with automatic renewal"

api:
  endpoints:
    create:
      method: "POST"
      path: "/v1/organizations/{org_id}/certificates"
    read:
      method: "GET"
      path: "/v1/organizations/{org_id}/certificates/{id}"
    update:
      method: "PUT"
      path: "/v1/organizations/{org_id}/certificates/{id}"
    delete:
      method: "DELETE"
      path: "/v1/organizations/{org_id}/certificates/{id}"

schema:
  attributes:
    id:
      type: "string"
      computed: true
      description: "Certificate ID"
    name:
      type: "string"
      required: true
      description: "Certificate name"
    domains:
      type: "list"
      element_type: "string"
      required: true
      description: "List of domains for the certificate"
    auto_renew:
      type: "bool"
      optional: true
      default: true
      description: "Enable automatic certificate renewal"
    certificate_pem:
      type: "string"
      computed: true
      sensitive: true
      description: "PEM-encoded certificate"
    private_key_pem:
      type: "string"
      computed: true
      sensitive: true
      description: "PEM-encoded private key"
    expires_at:
      type: "string"
      computed: true
      description: "Certificate expiration date"
    status:
      type: "string"
      computed: true
      description: "Certificate status"
    created_at:
      type: "string"
      computed: true
      description: "Creation timestamp"

field_mappings:
  auto_renew: "autoRenew"
  certificate_pem: "certificatePem"
  private_key_pem: "privateKeyPem"
  expires_at: "expiresAt"
  created_at: "createdAt"

defaults:
  auto_renew: true

validation:
  rules:
    - name: "valid_domains"
      requirement: "all(domains, domain matches domain_pattern)"
      message: "All domains must be valid domain names"

    - name: "max_domains"
      requirement: "len(domains) <= 100"
      message: "Maximum 100 domains allowed per certificate"

custom_logic:
  pre_create: "ValidateDomainOwnership"
  post_create: "ScheduleCertificateRenewal"
  pre_delete: "CheckCertificateUsage"
  field_transformer: "CertificateFieldTransformer"
```

## Troubleshooting

### Common Configuration Issues

#### 1. Schema Validation Errors

**Problem**: Configuration fails to load

```bash
Error: Invalid resource configuration for user: schema must include an 'id' attribute
```

**Solution**: Ensure every resource has an ID attribute:

```yaml
schema:
  attributes:
    id:
      type: "string"
      computed: true
      description: "Resource identifier"
    # ... other attributes
```

#### 2. Field Mapping Issues

**Problem**: Data not transforming correctly

```yaml
# Wrong - field mapping doesn't match schema
field_mappings:
  user_name: "userName" # But schema uses 'name', not 'user_name'

schema:
  attributes:
    name: # Should be 'user_name' or fix mapping
      type: "string"
      required: true
```

**Solution**: Ensure mappings match schema attribute names:

```yaml
field_mappings:
  name: "userName" # Matches schema attribute 'name'

# OR rename schema attribute to match mapping
schema:
  attributes:
    user_name: # Now matches field mapping
      type: "string"
      required: true
```

#### 3. Endpoint Configuration Problems

**Problem**: API calls failing with 404 errors

```yaml
# Wrong - missing required path parameters
api:
  endpoints:
    read:
      method: "GET"
      path: "/v1/users/{id}" # Missing {org_id} parameter
```

**Solution**: Include all required path parameters:

```yaml
api:
  endpoints:
    read:
      method: "GET"
      path: "/v1/organizations/{org_id}/users/{id}"
```

#### 4. Default Value Issues

**Problem**: Defaults not being applied

```yaml
# Wrong - default for required field
schema:
  attributes:
    name:
      type: "string"
      required: true # Can't have defaults for required fields
      default: "unnamed"

defaults:
  name: "default_name" # Won't work for required fields
```

**Solution**: Only use defaults for optional fields:

```yaml
schema:
  attributes:
    name:
      type: "string"
      required: true # No default for required fields

    role:
      type: "string"
      optional: true # Default works for optional fields

defaults:
  role: "user" # This works
```

### Debug Configuration Loading

Enable debug mode to troubleshoot configuration issues:

```go
// In provider code
func LoadResourceConfigs(debug bool) {
    if debug {
        log.SetLevel(log.DebugLevel)
    }

    configs, err := LoadResourceConfigsFromDirectory("./configs/resources")
    if err != nil {
        log.WithError(err).Error("Failed to load resource configurations")
        return
    }

    for _, config := range configs {
        log.WithFields(log.Fields{
            "name":      config.Name,
            "type_name": config.TypeName,
            "endpoints": len(config.Endpoints),
            "attributes": len(config.Schema.Attributes),
        }).Debug("Loaded resource configuration")

        if err := ValidateResourceConfig(config); err != nil {
            log.WithError(err).WithField("resource", config.Name).Error("Invalid resource configuration")
        }
    }
}
```

### Validation Tools

Create configuration validation tools:

```bash
# validate-config.sh
#!/bin/bash

echo "Validating resource configurations..."

for file in configs/resources/*.yaml; do
    echo "Checking $file..."

    # Check YAML syntax
    yamllint "$file" || exit 1

    # Check configuration structure
    go run ./cmd/validate-config "$file" || exit 1
done

echo "All configurations valid!"
```

---

This guide covers everything needed to configure resources using the Generic REST API Provider Scaffolding. Use these patterns and examples to create robust, maintainable resource definitions for your API provider.
