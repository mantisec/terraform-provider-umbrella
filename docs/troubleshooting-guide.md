# Troubleshooting and FAQ Guide

## Overview

This guide provides solutions to common issues encountered when using the Enhanced Terraform Provider Framework. It covers configuration problems, authentication issues, network connectivity, performance concerns, and frequently asked questions.

## Quick Diagnostics

### Enable Debug Logging

First, enable debug logging to get detailed information about what's happening:

```bash
# Enable Terraform debug logging
export TF_LOG=DEBUG
export TF_LOG_PROVIDER=DEBUG

# Enable provider-specific debug logging
export UMBRELLA_DEBUG=true
export UMBRELLA_LOG_LEVEL=debug

# Run Terraform with verbose output
terraform plan -detailed-exitcode
terraform apply
```

### Basic Health Checks

Run these commands to verify basic functionality:

```bash
# Verify Terraform configuration
terraform validate

# Check provider installation
terraform version
terraform providers

# Test configuration loading
terraform plan -refresh=false

# Verify environment variables
env | grep UMBRELLA
```

## Configuration Issues

### Problem: Configuration File Not Found

**Error Message:**

```
Error: Failed to load provider configuration: open configs/provider.yaml: no such file or directory
```

**Solution:**

1. Verify the configuration file exists:

   ```bash
   ls -la configs/provider.yaml
   ```

2. Check the file path in your provider configuration:

   ```hcl
   provider "umbrella" {
     config_file = "configs/provider.yaml"  # Verify this path
   }
   ```

3. Use absolute path if relative path fails:
   ```hcl
   provider "umbrella" {
     config_file = "/full/path/to/configs/provider.yaml"
   }
   ```

### Problem: YAML Syntax Errors

**Error Message:**

```
Error: Failed to parse configuration: yaml: line 15: mapping values are not allowed in this context
```

**Solution:**

1. Validate YAML syntax:

   ```bash
   # Using yq (if installed)
   yq eval configs/provider.yaml

   # Using Python
   python -c "import yaml; yaml.safe_load(open('configs/provider.yaml'))"
   ```

2. Common YAML issues:

   ```yaml
   # ❌ Incorrect indentation
   provider:
   name: "umbrella"

   # ✅ Correct indentation
   provider:
     name: "umbrella"

   # ❌ Missing quotes for special characters
   password: my-password@123

   # ✅ Proper quoting
   password: "my-password@123"
   ```

### Problem: Environment Variable Interpolation Failures

**Error Message:**

```
Error: Environment variable UMBRELLA_CLIENT_ID is required but not set
```

**Solution:**

1. Verify environment variables are set:

   ```bash
   echo $UMBRELLA_CLIENT_ID
   echo $UMBRELLA_CLIENT_SECRET
   ```

2. Check interpolation syntax:

   ```yaml
   # ✅ Correct syntax
   client_id: "${UMBRELLA_CLIENT_ID}"

   # ❌ Incorrect syntax
   client_id: "$UMBRELLA_CLIENT_ID"
   client_id: "$(UMBRELLA_CLIENT_ID)"
   ```

3. Use default values for optional variables:

   ```yaml
   base_url: "${UMBRELLA_BASE_URL:https://api.umbrella.com}"
   timeout: "${UMBRELLA_TIMEOUT:30s}"
   ```

4. Export variables in your shell:

   ```bash
   export UMBRELLA_CLIENT_ID="your-client-id"
   export UMBRELLA_CLIENT_SECRET="your-client-secret"

   # Verify export worked
   env | grep UMBRELLA
   ```

### Problem: Schema Validation Errors

**Error Message:**

```
Error: Invalid resource schema: field 'name' type 'string' validation failed: min_length constraint violated
```

**Solution:**

1. Review schema constraints in [`provider.yaml`](provider.yaml):

   ```yaml
   schema:
     attributes:
       name:
         type: "string"
         required: true
         validation:
           min_length: 3 # Ensure values meet this requirement
           max_length: 64
           pattern: "^[a-zA-Z0-9-_]+$"
   ```

2. Validate Terraform configuration values:
   ```hcl
   resource "umbrella_tunnel" "example" {
     name = "my-tunnel-name"  # Must be 3+ characters, alphanumeric + hyphens/underscores
   }
   ```

## Authentication Issues

### Problem: OAuth2 Token Acquisition Failures

**Error Message:**

```
Error: OAuth2 authentication failed: invalid_client
```

**Solution:**

1. Verify OAuth2 credentials:

   ```bash
   # Test token acquisition manually
   curl -X POST "https://management.api.umbrella.com/auth/v2/token" \
     -H "Content-Type: application/x-www-form-urlencoded" \
     -d "grant_type=client_credentials&client_id=${UMBRELLA_CLIENT_ID}&client_secret=${UMBRELLA_CLIENT_SECRET}"
   ```

2. Check OAuth2 configuration:

   ```yaml
   authentication:
     providers:
       oauth2_primary:
         type: "oauth2_client_credentials"
         config:
           token_url: "/auth/v2/token" # Verify correct endpoint
           scopes: ["read", "write"] # Ensure proper scopes
           client_id: "${UMBRELLA_CLIENT_ID}" # From environment
           client_secret: "${UMBRELLA_CLIENT_SECRET}"
   ```

3. Common OAuth2 issues:
   - **Invalid credentials**: Double-check client ID and secret
   - **Wrong token URL**: Verify the endpoint path and base URL
   - **Insufficient scopes**: Add required scopes for your operations
   - **Token endpoint changes**: Check API documentation for updates

### Problem: API Key Authentication Failures

**Error Message:**

```
Error: API request failed with status 401: Unauthorized
```

**Solution:**

1. Test API key manually:

   ```bash
   curl -X GET "https://api.umbrella.com/v2/test" \
     -H "Authorization: Bearer ${UMBRELLA_API_KEY}"
   ```

2. Verify API key configuration:

   ```yaml
   authentication:
     providers:
       api_key_auth:
         type: "api_key"
         config:
           method: "header" # or "query", "body"
           header_name: "Authorization" # Verify header name
           prefix: "Bearer " # Include trailing space
           key_field_name: "api_key"
   ```

3. Common API key issues:
   - **Wrong header name**: Check API documentation for correct header
   - **Missing prefix**: Some APIs require "Bearer " or "Token " prefix
   - **Key location**: Verify if key goes in header, query param, or body
   - **Key format**: Some APIs require base64 encoding or other formatting

### Problem: Token Caching Issues

**Error Message:**

```
Error: Token refresh failed: cached token expired
```

**Solution:**

1. Adjust token cache settings:

   ```yaml
   authentication:
     providers:
       oauth2_primary:
         config:
           token_cache_duration: "3300s" # Cache for 55 minutes
           token_refresh_threshold: "300s" # Refresh 5 minutes before expiry
   ```

2. Clear token cache:

   ```bash
   # Remove cache files if they exist
   rm -rf ~/.terraform.d/plugin-cache/
   rm -rf /tmp/terraform-provider-cache/
   ```

3. Force token refresh by restarting Terraform:
   ```bash
   terraform init -reconfigure
   terraform plan
   ```

## Network and Connectivity Issues

### Problem: Connection Timeouts

**Error Message:**

```
Error: API request failed: context deadline exceeded
```

**Solution:**

1. Increase timeout values:

   ```yaml
   apis:
     primary:
       base_url: "https://api.umbrella.com"
       timeout: "60s" # Increase from default 30s

   # Or globally
   provider:
     global:
       request_middleware:
         - type: "timeout"
           config:
             timeout: "90s"
   ```

2. Check network connectivity:

   ```bash
   # Test basic connectivity
   ping api.umbrella.com

   # Test HTTPS connectivity
   curl -I https://api.umbrella.com

   # Test with timeout
   curl --max-time 30 https://api.umbrella.com/health
   ```

3. Configure retry policy:
   ```yaml
   apis:
     primary:
       retry_policy:
         max_attempts: 5
         initial_delay: "2s"
         max_delay: "60s"
         backoff_multiplier: 2.0
   ```

### Problem: TLS/SSL Certificate Issues

**Error Message:**

```
Error: x509: certificate signed by unknown authority
```

**Solution:**

1. For development/testing (not recommended for production):

   ```yaml
   apis:
     primary:
       tls:
         insecure_skip_verify: true # ⚠️ Development only
   ```

2. For production, configure proper certificates:

   ```yaml
   apis:
     primary:
       tls:
         ca_file: "/path/to/ca-cert.pem" # Custom CA certificate
         cert_file: "/path/to/client.pem" # Client certificate
         key_file: "/path/to/client-key.pem" # Client private key
         min_version: "1.2" # Minimum TLS version
   ```

3. Update system certificates:

   ```bash
   # On Ubuntu/Debian
   sudo apt-get update && sudo apt-get install ca-certificates
   sudo update-ca-certificates

   # On RHEL/CentOS
   sudo yum update ca-certificates
   ```

### Problem: Proxy Configuration

**Error Message:**

```
Error: proxyconnect tcp: dial tcp: lookup proxy.company.com: no such host
```

**Solution:**

1. Configure HTTP proxy environment variables:

   ```bash
   export HTTP_PROXY=http://proxy.company.com:8080
   export HTTPS_PROXY=http://proxy.company.com:8080
   export NO_PROXY=localhost,127.0.0.1,.company.com
   ```

2. Configure proxy in provider:
   ```yaml
   apis:
     primary:
       proxy:
         url: "http://proxy.company.com:8080"
         username: "${PROXY_USERNAME}" # If authentication required
         password: "${PROXY_PASSWORD}"
   ```

## Performance Issues

### Problem: Slow Configuration Loading

**Error Message:**

```
Warning: Configuration loading took 45 seconds
```

**Solution:**

1. Enable configuration caching:

   ```yaml
   provider:
     global:
       caching:
         enabled: true
         config_cache_ttl: "300s" # Cache config for 5 minutes
         max_cache_size: "50MB"
   ```

2. Optimize resource discovery:

   ```yaml
   resources:
     discovery:
       methods:
         - type: "explicit" # Use explicit file list instead of directory scan
           files:
             - "configs/resources/tunnel.yaml"
             - "configs/resources/policy.yaml"
   ```

3. Reduce configuration complexity:
   ```yaml
   # Split large configurations into multiple files
   # Use environment-specific overrides instead of complex conditionals
   ```

### Problem: High Memory Usage

**Error Message:**

```
Warning: Provider memory usage: 2.5GB
```

**Solution:**

1. Configure connection pooling:

   ```yaml
   apis:
     primary:
       connection_pool:
         max_idle_conns: 10 # Reduce from default
         max_conns_per_host: 20
         idle_conn_timeout: "30s" # Shorter timeout
   ```

2. Enable request caching with limits:

   ```yaml
   apis:
     primary:
       caching:
         enabled: true
         max_cache_size: "100MB" # Limit cache size
         default_ttl: "300s"
   ```

3. Optimize resource pool:

   ```bash
   # Set Go memory limit
   export GOMEMLIMIT=1GiB

   # Force garbage collection more frequently
   export GOGC=50
   ```

### Problem: Rate Limiting

**Error Message:**

```
Error: API request failed with status 429: Too Many Requests
```

**Solution:**

1. Configure rate limiting:

   ```yaml
   apis:
     primary:
       rate_limit:
         requests_per_second: 10 # Reduce request rate
         burst_limit: 20
   ```

2. Add retry policy for rate limits:

   ```yaml
   apis:
     primary:
       retry_policy:
         max_attempts: 10
         retryable_status_codes: [429, 500, 502, 503, 504]
         initial_delay: "5s" # Longer delay for rate limits
   ```

3. Use request batching where possible:
   ```yaml
   apis:
     primary:
       batching:
         enabled: true
         max_batch_size: 50
         batch_timeout: "10s"
   ```

## Resource Management Issues

### Problem: Resource Import Failures

**Error Message:**

```
Error: Cannot import resource: resource not found
```

**Solution:**

1. Verify resource exists in API:

   ```bash
   # Test resource existence
   curl -X GET "https://api.umbrella.com/v2/orgs/${ORG_ID}/tunnels/${TUNNEL_ID}" \
     -H "Authorization: Bearer ${ACCESS_TOKEN}"
   ```

2. Check import ID format:

   ```bash
   # Different import formats
   terraform import umbrella_tunnel.example tunnel-12345
   terraform import umbrella_tunnel.example org-123/tunnel-12345
   terraform import umbrella_tunnel.example tunnel-12345:org-123
   ```

3. Verify resource configuration matches API response:
   ```yaml
   resources:
     tunnel:
       api_path: "/v2/orgs/{org_id}/tunnels"
       id_field: "tunnelId" # Must match API response field
   ```

### Problem: State Drift Detection

**Error Message:**

```
Error: Resource has been modified outside Terraform
```

**Solution:**

1. Enable state refresh:

   ```bash
   terraform refresh
   terraform plan
   ```

2. Configure drift detection:

   ```yaml
   resources:
     tunnel:
       settings:
         drift_detection: true
         refresh_interval: "300s"
   ```

3. Handle expected drift:

   ```hcl
   resource "umbrella_tunnel" "example" {
     name = "tunnel-1"

     # Ignore changes to computed fields
     lifecycle {
       ignore_changes = [
         last_modified,
         status
       ]
     }
   }
   ```

## Environment-Specific Issues

### Problem: Multi-Environment Configuration Conflicts

**Error Message:**

```
Error: Configuration conflict: development and production configs both specify base_url
```

**Solution:**

1. Use proper environment selection:

   ```bash
   export TERRAFORM_ENVIRONMENT=production
   terraform plan
   ```

2. Structure environment configs properly:

   ```yaml
   # Base config (configs/provider.yaml)
   provider:
     metadata:
       name: "umbrella"

   # Environment override (configs/environments/production.yaml)
   provider:
     apis:
       primary:
         base_url: "https://api.umbrella.com"  # Override only what's needed
   ```

### Problem: Environment Variable Precedence

**Error Message:**

```
Error: Environment variable UMBRELLA_BASE_URL conflicts with configuration
```

**Solution:**

1. Understand precedence order:

   - Command line arguments (highest)
   - Environment variables
   - Configuration files
   - Default values (lowest)

2. Use environment variable naming consistently:

   ```bash
   # Consistent naming pattern
   export UMBRELLA_CLIENT_ID="prod-client"
   export UMBRELLA_CLIENT_SECRET="prod-secret"
   export UMBRELLA_BASE_URL="https://api.umbrella.com"
   ```

3. Configure precedence rules:
   ```yaml
   provider:
     environment:
       allow_override: true # Allow env vars to override config
       variable_prefix: "UMBRELLA_" # Consistent prefix
   ```

## Frequently Asked Questions

### Q: Can I use both legacy and enhanced configurations simultaneously?

**A:** Yes, the framework provides full backward compatibility. You can:

```hcl
provider "umbrella" {
  # Legacy configuration still works
  api_key    = var.api_key
  api_secret = var.api_secret
  org_id     = var.org_id

  # Enhanced configuration can be added
  config_file = "configs/provider.yaml"  # Optional
}
```

The provider will use enhanced features where configured and fall back to legacy behavior otherwise.

### Q: How do I migrate from hardcoded resources to YAML configuration?

**A:** Follow these steps:

1. **Start with simple resources**: Begin with resources that have stable schemas
2. **Use mixed mode**: Keep existing resources while adding new ones with YAML config
3. **Gradual migration**: Migrate resource by resource over time
4. **Test thoroughly**: Validate each migration step

See the [Migration Guide](migration-guide.md) for detailed steps.

### Q: What happens if my API changes?

**A:** The enhanced framework handles API changes gracefully:

```yaml
# Update only the configuration, no code changes needed
resources:
  tunnel:
    api_path: "/v3/tunnels" # Changed from v2 to v3
    schema:
      new_field: # Add new fields
        type: "string"
        optional: true
```

### Q: Can I use different authentication methods for different environments?

**A:** Yes, use environment-specific configuration:

```yaml
# configs/environments/development.yaml
authentication:
  providers:
    dev_auth:
      type: "api_key"
      config:
        key: "${DEV_API_KEY}"

# configs/environments/production.yaml
authentication:
  providers:
    prod_auth:
      type: "oauth2_client_credentials"
      config:
        client_id: "${PROD_CLIENT_ID}"
        client_secret: "${PROD_CLIENT_SECRET}"
```

### Q: How do I debug authentication issues?

**A:** Enable detailed authentication logging:

```bash
export UMBRELLA_DEBUG=true
export UMBRELLA_AUTH_DEBUG=true
export TF_LOG_PROVIDER=DEBUG

terraform plan
```

This will show:

- Token acquisition attempts
- Authentication header values (masked for security)
- API response details
- Retry attempts and backoff timing

### Q: Can I extend the provider with custom logic?

**A:** Yes, the framework provides multiple extension points:

```yaml
resources:
  tunnel:
    lifecycle_hooks:
      pre_create:
        validators:
          - function: "ValidateCustomBusinessRules"
      post_create:
        hooks:
          - function: "NotifyMonitoringSystem"

    custom_logic: "tunnel_custom_operations"
```

### Q: How do I handle large-scale deployments?

**A:** Use these optimization strategies:

1. **Connection pooling**:

   ```yaml
   apis:
     primary:
       connection_pool:
         max_idle_conns: 50
         max_conns_per_host: 100
   ```

2. **Request batching**:

   ```yaml
   apis:
     primary:
       batching:
         enabled: true
         max_batch_size: 100
   ```

3. **Caching**:
   ```yaml
   apis:
     primary:
       caching:
         enabled: true
         default_ttl: "300s"
   ```

### Q: What's the difference between required, optional, and computed fields?

**A:**

- **Required**: Must be specified in Terraform configuration
- **Optional**: Can be specified, has a default if not provided
- **Computed**: Set by the provider/API, cannot be specified by user

```yaml
schema:
  attributes:
    name:
      type: "string"
      required: true # Must specify

    description:
      type: "string"
      optional: true # Can specify
      default: "Default description"

    id:
      type: "string"
      computed: true # Provider sets this
```

### Q: How do I test my configuration changes?

**A:** Use this testing approach:

```bash
# 1. Validate configuration syntax
terraform validate

# 2. Test with plan (no changes made)
terraform plan

# 3. Test with a single resource
terraform apply -target=umbrella_tunnel.test

# 4. Run integration tests
go test ./tests/integration -v

# 5. Test in non-production environment first
TERRAFORM_ENVIRONMENT=staging terraform apply
```

## Getting Help

### Debug Information Collection

When reporting issues, collect this information:

```bash
# Provider and Terraform versions
terraform version

# Configuration validation
terraform validate

# Detailed plan output
TF_LOG=DEBUG terraform plan 2>&1 | tee debug.log

# Environment variables (mask sensitive values)
env | grep UMBRELLA | sed 's/=.*/=***/'

# Configuration structure (without sensitive data)
yq eval '. | del(.authentication.providers[].config)' configs/provider.yaml
```

### Support Channels

- **GitHub Issues**: [Report bugs and feature requests](https://github.com/ciscoumbrellaapi/terraform-provider-umbrella/issues)
- **Documentation**: [Enhanced Provider Documentation](enhanced-provider-guide.md)
- **Community**: [Terraform Provider Development Community](https://discuss.hashicorp.com/c/terraform-providers/)

### Useful Resources

- **Configuration Reference**: [`docs/enhanced-configuration-reference.md`](enhanced-configuration-reference.md)
- **Authentication Guide**: [`docs/authentication-framework.md`](authentication-framework.md)
- **Migration Guide**: [`docs/migration-guide.md`](migration-guide.md)
- **Best Practices**: [`docs/best-practices.md`](best-practices.md)
- **Developer Guide**: [`docs/developer-architecture.md`](developer-architecture.md)

Remember: Most issues can be resolved by carefully reviewing error messages, checking configuration syntax, and verifying environment variables. The enhanced framework provides detailed error messages to help identify and fix problems quickly.
