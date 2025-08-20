# Migration Guide: Legacy to Enhanced Provider Framework

## Overview

This guide provides a comprehensive roadmap for migrating from the legacy Terraform provider implementation to the Enhanced Provider Framework. The migration is designed to be safe, gradual, and non-disruptive to existing deployments.

## Migration Strategy Overview

The Enhanced Provider Framework maintains **100% backward compatibility** with existing Terraform configurations while providing a clear path to leverage new capabilities. This allows you to:

1. **Continue using existing configurations** without any changes
2. **Gradually migrate resources** to enhanced configurations
3. **Leverage new features** as needed for your use cases
4. **Maintain operational continuity** throughout the migration process

## Compatibility Matrix

| Feature                            | Legacy Mode      | Enhanced Mode   | Mixed Mode                 |
| ---------------------------------- | ---------------- | --------------- | -------------------------- |
| Existing HCL Configurations        | ✅ Full Support  | ✅ Full Support | ✅ Full Support            |
| Hard-coded Resources               | ✅ Available     | ⚠️ Deprecated   | ✅ Available               |
| YAML Configuration                 | ❌ Not Available | ✅ Full Support | ✅ Partial Support         |
| Multi-API Authentication           | ❌ Limited       | ✅ Full Support | ✅ Enhanced APIs Only      |
| Dynamic Schema Generation          | ❌ Not Available | ✅ Full Support | ✅ Enhanced Resources Only |
| Custom Authentication              | ❌ Limited       | ✅ Full Support | ✅ Enhanced APIs Only      |
| Environment Variable Interpolation | ✅ Basic         | ✅ Advanced     | ✅ Enhanced Resources Only |

## Pre-Migration Assessment

### Step 1: Inventory Current Configuration

Document your current Terraform configuration:

```bash
# Create an inventory of current resources
terraform state list | grep umbrella > current_resources.txt

# Document current provider configuration
grep -A 10 'provider "umbrella"' *.tf > current_provider_config.txt
```

### Step 2: Identify Migration Candidates

Prioritize resources for migration based on:

- **High-Change Resources**: Resources that frequently need schema updates
- **Complex Authentication**: Resources requiring OAuth2 or custom authentication
- **Multi-Environment**: Resources deployed across multiple environments
- **New Development**: Resources being actively developed or modified

### Step 3: Environment Preparation

Ensure your environment is ready:

```bash
# Verify current provider version
terraform version
terraform providers

# Backup current state
terraform state pull > terraform_state_backup.json

# Test current configuration
terraform plan
```

## Migration Scenarios

### Scenario 1: Greenfield Deployment (Recommended)

For new deployments, start directly with the enhanced framework:

#### 1. Create Provider Configuration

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
        scopes: ["read", "write"]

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
    schema:
      name:
        type: "string"
        required: true
      remote_id:
        type: "string"
        computed: true
```

#### 2. Configure Terraform Provider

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
```

#### 3. Define Resources

```hcl
resource "umbrella_tunnel" "main" {
  name = "production-tunnel"
}
```

### Scenario 2: Gradual Migration (Production Safe)

For existing deployments, migrate incrementally:

#### Phase 1: Enable Enhanced Mode

```hcl
# Existing provider configuration remains unchanged
provider "umbrella" {
  # Keep existing static configuration
  api_key    = var.umbrella_api_key
  api_secret = var.umbrella_api_secret
  org_id     = var.umbrella_org_id
  base_url   = var.umbrella_base_url

  # Provider automatically detects if configs/provider.yaml exists
  # and enables enhanced features alongside legacy ones
}
```

#### Phase 2: Configure Enhanced Resources

Create [`configs/provider.yaml`](configs/provider.yaml) for new or migrating resources:

```yaml
# Only configure resources you want to migrate
provider:
  metadata:
    name: "umbrella"
    version: "2.0.0"

authentication:
  providers:
    oauth2_primary:
      type: "oauth2_client_credentials"
      api_ref: "primary"
      config:
        token_url: "/auth/v2/token"

apis:
  primary:
    base_url: "${UMBRELLA_BASE_URL:https://management.api.umbrella.com}"
    timeout: 30s
    authentication: "oauth2_primary"

resources:
  tunnel_enhanced: # New resource name to avoid conflicts
    name: "Enhanced Tunnel"
    api: "primary"
    api_path: "/deployments/v2/tunnels"
    schema:
      name:
        type: "string"
        required: true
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
```

#### Phase 3: Migrate Resources

Migrate one resource type at a time:

```hcl
# Legacy resource (keep existing)
resource "umbrella_tunnel" "legacy" {
  name      = "legacy-tunnel"
  remote_id = "12345"
}

# Enhanced resource (new capabilities)
resource "umbrella_tunnel_enhanced" "enhanced" {
  name = "enhanced-tunnel"
  endpoints = toset([
    {
      host = "endpoint1.example.com"
      port = 443
    }
  ])
}
```

### Scenario 3: Full Migration (Advanced)

For complete migration to enhanced framework:

#### 1. Create Comprehensive Configuration

```yaml
# configs/provider.yaml
provider:
  metadata:
    name: "umbrella"
    version: "2.0.0"

authentication:
  providers:
    oauth2_auth:
      type: "oauth2_client_credentials"
      api_ref: "management"
      config:
        token_url: "/auth/v2/token"
        scopes: ["read", "write"]

    api_key_auth:
      type: "api_key"
      api_ref: "reporting"
      config:
        method: "header"
        header_name: "Authorization"
        prefix: "Bearer"

apis:
  management:
    base_url: "${UMBRELLA_MANAGEMENT_URL:https://management.api.umbrella.com}"
    authentication: "oauth2_auth"

  reporting:
    base_url: "${UMBRELLA_REPORTING_URL:https://reports.api.umbrella.com}"
    authentication: "api_key_auth"

# Migrate all existing resources
resources:
  tunnel:
    api: "management"
    api_path: "/deployments/v2/tunnels"
    schema:
      name:
        type: "string"
        required: true
        validation:
          min_length: 3
          max_length: 64
      connection_config:
        type: "object"
        required: true
        attributes:
          device_ip:
            type: "string"
            required: true
            validation:
              format: "ipv4"
          pre_shared_key:
            type: "string"
            required: true
            sensitive: true

  policy:
    api: "management"
    api_path: "/policies/v1/policies"
    schema:
      name:
        type: "string"
        required: true
      rules:
        type: "list"
        element_type: "object"
        element_attributes:
          action:
            type: "string"
            required: true
            validation:
              enum: ["allow", "block"]
```

#### 2. Update Provider Configuration

```hcl
provider "umbrella" {
  client_id     = var.umbrella_client_id
  client_secret = var.umbrella_client_secret
  # Provider now uses enhanced configuration exclusively
}
```

#### 3. State Migration (if needed)

For resources with different names:

```bash
# Move state from old to new resource names if schema changed
terraform state mv umbrella_tunnel.main umbrella_tunnel_enhanced.main
```

## Step-by-Step Migration Process

### Step 1: Preparation

1. **Backup Current State**

   ```bash
   terraform state pull > backup-$(date +%Y%m%d).json
   ```

2. **Update Provider Version**

   ```hcl
   terraform {
     required_providers {
       umbrella = {
         source = "ciscoumbrellaapi/umbrella"
         version = "~> 2.0"  # Enhanced version
       }
     }
   }
   ```

3. **Initialize with New Version**
   ```bash
   terraform init -upgrade
   ```

### Step 2: Configuration Migration

1. **Create Base Configuration**

   ```yaml
   # configs/provider.yaml
   provider:
     metadata:
       name: "umbrella"
       version: "2.0.0"
   ```

2. **Add Authentication**

   ```yaml
   authentication:
     providers:
       oauth2_primary:
         type: "oauth2_client_credentials"
         api_ref: "primary"
         config:
           token_url: "/auth/v2/token"
   ```

3. **Configure APIs**
   ```yaml
   apis:
     primary:
       base_url: "${UMBRELLA_BASE_URL:https://management.api.umbrella.com}"
       authentication: "oauth2_primary"
   ```

### Step 3: Resource Migration

1. **Start with Simple Resources**

   ```yaml
   resources:
     tunnel:
       api: "primary"
       api_path: "/deployments/v2/tunnels"
       schema:
         name:
           type: "string"
           required: true
   ```

2. **Test Migration**

   ```bash
   terraform plan
   terraform apply
   ```

3. **Verify Functionality**
   ```bash
   # Test CRUD operations
   terraform plan -target=umbrella_tunnel.test
   ```

### Step 4: Advanced Features

1. **Add Complex Schemas**

   ```yaml
   schema:
     endpoints:
       type: "set"
       element_type: "object"
       element_attributes:
         host:
           type: "string"
         port:
           type: "number"
   ```

2. **Configure Multi-API**

   ```yaml
   apis:
     management:
       base_url: "https://management.api.umbrella.com"
     reporting:
       base_url: "https://reports.api.umbrella.com"
   ```

3. **Add Environment-Specific Configuration**
   ```yaml
   apis:
     primary:
       base_url: "${UMBRELLA_BASE_URL}"
       timeout: "${UMBRELLA_TIMEOUT:30s}"
   ```

## Validation Steps

### 1. Configuration Validation

```bash
# Validate provider configuration
terraform validate

# Test plan generation
terraform plan -detailed-exitcode
```

### 2. Functionality Testing

```bash
# Test create operations
terraform apply -target=umbrella_tunnel.test -auto-approve

# Test read operations
terraform refresh

# Test update operations (modify configuration and apply)
terraform apply

# Test delete operations
terraform destroy -target=umbrella_tunnel.test
```

### 3. Integration Testing

```bash
# Run integration tests
cd tests/integration
go test -v ./...

# Test specific scenarios
go test -v -run TestBackwardCompatibility
go test -v -run TestEnhancedProvider
```

## Rollback Procedures

If issues occur during migration:

### 1. Immediate Rollback

```hcl
# Revert to legacy provider configuration
provider "umbrella" {
  api_key    = var.umbrella_api_key
  api_secret = var.umbrella_api_secret
  org_id     = var.umbrella_org_id
  base_url   = var.umbrella_base_url

  # Remove or comment out enhanced configuration file reference
}
```

### 2. State Restoration

```bash
# Restore from backup
terraform state push backup-20231120.json

# Verify state
terraform plan
```

### 3. Provider Version Rollback

```hcl
terraform {
  required_providers {
    umbrella = {
      source = "ciscoumbrellaapi/umbrella"
      version = "~> 1.0"  # Previous version
    }
  }
}
```

```bash
terraform init -upgrade
```

## Common Migration Issues and Solutions

### Issue 1: Authentication Failures

**Problem**: OAuth2 authentication not working after migration

**Solution**:

```yaml
# Verify token URL and scopes
authentication:
  providers:
    oauth2_primary:
      config:
        token_url: "/auth/v2/token"
        scopes: ["read", "write"] # Add required scopes
```

### Issue 2: Schema Validation Errors

**Problem**: Resource schema doesn't match API expectations

**Solution**:

```yaml
# Add proper validation and constraints
schema:
  name:
    type: "string"
    required: true
    validation:
      min_length: 1
      max_length: 64
      pattern: "^[a-zA-Z0-9-_]+$"
```

### Issue 3: State Management Issues

**Problem**: Terraform state conflicts during migration

**Solution**:

```bash
# Import existing resources with new names
terraform import umbrella_tunnel_enhanced.main tunnel-12345

# Or move state between resource names
terraform state mv umbrella_tunnel.main umbrella_tunnel_enhanced.main
```

### Issue 4: Environment Variable Issues

**Problem**: Environment variables not being interpolated correctly

**Solution**:

```yaml
# Use proper environment variable syntax
authentication:
  providers:
    oauth2_primary:
      config:
        client_id: "${UMBRELLA_CLIENT_ID}" # Correct
        # not: "$UMBRELLA_CLIENT_ID"       # Incorrect
```

## Migration Checklist

### Pre-Migration

- [ ] Backup current Terraform state
- [ ] Document current provider configuration
- [ ] Identify resources for migration
- [ ] Set up test environment
- [ ] Verify enhanced provider installation

### During Migration

- [ ] Create base [`configs/provider.yaml`](configs/provider.yaml) configuration
- [ ] Configure authentication
- [ ] Define API endpoints
- [ ] Migrate resource schemas
- [ ] Test each migrated resource
- [ ] Validate functionality
- [ ] Update documentation

### Post-Migration

- [ ] Run full test suite
- [ ] Verify all resources work correctly
- [ ] Update team documentation
- [ ] Train team members on new features
- [ ] Monitor for issues
- [ ] Plan for future enhancements

## Migration Timeline Template

### Week 1: Planning and Preparation

- Environment setup
- Configuration analysis
- Team training

### Week 2: Development Environment Migration

- Migrate development environment
- Test basic functionality
- Resolve any issues

### Week 3: Staging Environment Migration

- Apply lessons learned from development
- Comprehensive testing
- Performance validation

### Week 4: Production Environment Migration

- Gradual rollout
- Monitoring and validation
- Documentation updates

## Support Resources

- **Enhanced User Guide**: [`docs/enhanced-provider-guide.md`](enhanced-provider-guide.md)
- **Configuration Reference**: [`docs/enhanced-configuration-reference.md`](enhanced-configuration-reference.md)
- **Authentication Guide**: [`docs/authentication-framework.md`](authentication-framework.md)
- **Troubleshooting Guide**: [`docs/troubleshooting-guide.md`](troubleshooting-guide.md)
- **Best Practices**: [`docs/best-practices.md`](best-practices.md)
- **Community Support**: GitHub Issues and Discussions

The migration to the Enhanced Provider Framework is designed to be safe, gradual, and beneficial. Take your time, test thoroughly, and leverage the backward compatibility to ensure a smooth transition.
