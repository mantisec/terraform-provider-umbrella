# Best Practices Guide

## Overview

This guide provides comprehensive best practices for implementing the Enhanced Terraform Provider Framework in production environments. Following these practices will help ensure security, performance, maintainability, and operational excellence.

## Security Best Practices

### Credential Management

#### Environment Variable Security

```bash
# ✅ Good: Use secure credential management
export UMBRELLA_CLIENT_ID="$(vault kv get -field=client_id secret/umbrella/prod)"
export UMBRELLA_CLIENT_SECRET="$(vault kv get -field=client_secret secret/umbrella/prod)"

# ✅ Good: Use service account credentials
export GOOGLE_APPLICATION_CREDENTIALS="/path/to/service-account.json"

# ❌ Bad: Hardcoded credentials
export UMBRELLA_CLIENT_SECRET="hardcoded-secret-123"
```

#### Configuration File Security

```yaml
# ✅ Good: Use environment variable interpolation
authentication:
  providers:
    oauth2_primary:
      config:
        client_id: "${UMBRELLA_CLIENT_ID}"
        client_secret: "${UMBRELLA_CLIENT_SECRET}"

# ❌ Bad: Hardcoded secrets in configuration
authentication:
  providers:
    oauth2_primary:
      config:
        client_id: "hardcoded-id"
        client_secret: "hardcoded-secret"
```

#### Terraform State Security

```hcl
# ✅ Good: Remote state with encryption
terraform {
  backend "s3" {
    bucket         = "terraform-state-prod"
    key            = "umbrella-provider/terraform.tfstate"
    region         = "us-west-2"
    encrypt        = true
    kms_key_id     = "arn:aws:kms:us-west-2:account:key/key-id"
    dynamodb_table = "terraform-locks"
  }
}

# ✅ Good: Mark sensitive variables
variable "umbrella_client_secret" {
  description = "Umbrella OAuth2 Client Secret"
  type        = string
  sensitive   = true
}
```

### Access Control

#### Role-Based Authentication

```yaml
# ✅ Good: Role-specific authentication
authentication:
  providers:
    # Read-only access for monitoring
    monitoring_auth:
      type: "oauth2_client_credentials"
      config:
        client_id: "${MONITORING_CLIENT_ID}"
        client_secret: "${MONITORING_CLIENT_SECRET}"
        scopes: ["read"]

    # Full access for administration
    admin_auth:
      type: "oauth2_client_credentials"
      config:
        client_id: "${ADMIN_CLIENT_ID}"
        client_secret: "${ADMIN_CLIENT_SECRET}"
        scopes: ["read", "write", "admin"]
```

#### Network Security

```yaml
# ✅ Good: TLS configuration
apis:
  primary:
    base_url: "https://api.umbrella.com"
    tls:
      min_version: "1.2"
      insecure_skip_verify: false
      ca_file: "/etc/ssl/certs/umbrella-ca.pem"
      cert_file: "/etc/ssl/certs/client.pem"
      key_file: "/etc/ssl/private/client-key.pem"

# ✅ Good: Proxy configuration for corporate networks
apis:
  primary:
    proxy:
      url: "https://proxy.company.com:8080"
      username: "${PROXY_USERNAME}"
      password: "${PROXY_PASSWORD}"
```

### Audit and Compliance

#### Logging Configuration

```yaml
# ✅ Good: Comprehensive but secure logging
provider:
  global:
    request_middleware:
      - type: "logging"
        config:
          log_requests: true
          log_responses: false # Don't log potentially sensitive responses
          mask_sensitive: true # Mask sensitive headers/data
          log_level: "info"
          audit_fields: # Log specific fields for audit
            - "user_id"
            - "operation"
            - "resource_type"
            - "timestamp"
```

#### Compliance Controls

```yaml
# ✅ Good: Compliance-aware configuration
resources:
  user_data:
    schema:
      attributes:
        personal_info:
          type: "object"
          sensitive: true # Mark PII as sensitive
          description: "Personal information (GDPR/PII)"
          validation:
            custom_validator: "gdpr_compliance_check"

        data_classification:
          type: "string"
          required: true
          validation:
            enum: ["public", "internal", "confidential", "restricted"]
```

## Performance Optimization

### Connection Management

#### Optimal Connection Pooling

```yaml
# ✅ Good: Tuned connection pool settings
apis:
  primary:
    connection_pool:
      max_idle_conns: 100 # Increase for high throughput
      max_conns_per_host: 200 # Allow more concurrent connections
      max_idle_conns_per_host: 50 # Balance memory vs connection reuse
      idle_conn_timeout: "90s" # Keep connections alive longer
      response_header_timeout: "30s" # Reasonable timeout
      expect_continue_timeout: "1s" # Quick 100-continue handling
```

#### Request Optimization

```yaml
# ✅ Good: Efficient request patterns
apis:
  primary:
    # Enable HTTP/2 for multiplexing
    http_version: "2.0"

    # Request batching for bulk operations
    batching:
      enabled: true
      max_batch_size: 100
      batch_timeout: "5s"
      batch_key_function: "extract_org_id"

    # Intelligent caching
    caching:
      enabled: true
      default_ttl: "300s"
      max_cache_size: "500MB"
      compression: true

      # Cache read operations more aggressively
      operation_overrides:
        "GET /v2/orgs/{org_id}/policies":
          ttl: "900s"
        "GET /v2/orgs/{org_id}/users":
          ttl: "1800s"
```

### Memory Management

#### Efficient Resource Handling

```yaml
# ✅ Good: Memory-conscious configuration
provider:
  global:
    memory_management:
      resource_pool_size: 1000 # Pre-allocate resource instances
      max_concurrent_operations: 50 # Limit concurrent operations
      garbage_collection_interval: "300s" # Regular cleanup

    caching:
      memory_limit: "1GB" # Limit cache memory usage
      eviction_policy: "lru" # Least recently used eviction
```

### Monitoring and Metrics

#### Performance Monitoring

```yaml
# ✅ Good: Comprehensive performance monitoring
provider:
  global:
    request_middleware:
      - type: "metrics"
        config:
          collect_timing: true
          collect_status_codes: true
          collect_payload_sizes: true
          histogram_buckets: [0.1, 0.5, 1.0, 2.5, 5.0, 10.0]
          metric_prefix: "terraform_provider_umbrella"
          labels:
            environment: "${ENVIRONMENT}"
            version: "${PROVIDER_VERSION}"
```

## Configuration Management

### Modular Configuration

#### Environment Separation

```
configs/
├── provider.yaml                    # Base configuration
├── environments/
│   ├── development.yaml            # Development overrides
│   ├── staging.yaml                # Staging overrides
│   └── production.yaml             # Production overrides
├── resources/
│   ├── networking/
│   │   ├── tunnels.yaml
│   │   └── policies.yaml
│   ├── security/
│   │   ├── certificates.yaml
│   │   └── access_controls.yaml
│   └── monitoring/
│       └── dashboards.yaml
```

#### Base Configuration Pattern

```yaml
# configs/provider.yaml - Base configuration
provider:
  metadata:
    name: "umbrella"
    version: "2.0.0"
    description: "Cisco Umbrella Terraform Provider"

  # Common settings across all environments
  global:
    default_headers:
      User-Agent: "terraform-provider-umbrella/${PROVIDER_VERSION}"
      Accept: "application/json"

    request_middleware:
      - type: "logging"
        config:
          mask_sensitive: true
      - type: "retry"
        config:
          max_attempts: 3

  # Environment-specific settings will override these
  apis:
    primary:
      timeout: "30s"
      retry_policy:
        max_attempts: 3
        initial_delay: "1s"
```

#### Environment-Specific Overrides

```yaml
# configs/environments/production.yaml
provider:
  apis:
    primary:
      base_url: "https://api.umbrella.com"
      timeout: "45s"                        # Longer timeout for production
      retry_policy:
        max_attempts: 5                     # More retries in production
        initial_delay: "2s"
        max_delay: "60s"

      connection_pool:
        max_idle_conns: 100                 # Higher limits for production
        max_conns_per_host: 200

  authentication:
    providers:
      oauth2_primary:
        config:
          token_url: "/auth/v2/token"
          scopes: ["read", "write"]         # Limited scopes

# configs/environments/development.yaml
provider:
  apis:
    primary:
      base_url: "https://dev-api.umbrella.com"
      timeout: "60s"                        # Longer timeout for debugging

  authentication:
    providers:
      oauth2_primary:
        config:
          token_url: "/auth/dev/token"      # Development endpoint
          scopes: ["read", "write", "debug"] # Additional debug scope

  global:
    request_middleware:
      - type: "logging"
        config:
          log_requests: true                # Verbose logging in dev
          log_responses: true
          log_level: "debug"
```

### Version Control Best Practices

#### GitOps Workflow

```bash
# ✅ Good: Structured Git workflow
# 1. Feature branches for changes
git checkout -b feature/add-new-resource

# 2. Configuration changes with tests
# Edit configs/resources/new-resource.yaml
# Add tests in tests/integration/

# 3. Validate changes
terraform validate
terraform plan -detailed-exitcode

# 4. Pull request with peer review
git push origin feature/add-new-resource
# Create PR with:
# - Clear description
# - Configuration diff
# - Test results
# - Migration notes if needed
```

#### Configuration Validation

```bash
# ✅ Good: Pre-commit validation pipeline
#!/bin/bash
# .git/hooks/pre-commit

# Validate YAML syntax
find configs/ -name "*.yaml" -exec yamllint {} \;

# Validate Terraform configuration
terraform validate

# Run configuration tests
go test ./internal/provider/config_test.go

# Check for sensitive data
git diff --cached | grep -E "(password|secret|key)" && echo "Warning: Potential sensitive data"
```

## Environment Management

### Multi-Environment Strategy

#### Environment Parity

```yaml
# ✅ Good: Consistent environment structure
# All environments should have the same resource types with different configurations

# Base resource definition (configs/resources/tunnel.yaml)
resource:
  metadata:
    name: "tunnel"
    type_name: "umbrella_tunnel"

  schema:
    attributes:
      name:
        type: "string"
        required: true
      # ... common schema

# Environment-specific values through variables
# terraform.tfvars.development
tunnel_count = 1
tunnel_size = "small"

# terraform.tfvars.production
tunnel_count = 5
tunnel_size = "large"
```

#### Progressive Deployment

```bash
# ✅ Good: Progressive deployment pipeline

# 1. Development validation
TERRAFORM_ENVIRONMENT=development terraform plan
TERRAFORM_ENVIRONMENT=development terraform apply

# 2. Integration testing
./scripts/integration-tests.sh development

# 3. Staging deployment
TERRAFORM_ENVIRONMENT=staging terraform plan
TERRAFORM_ENVIRONMENT=staging terraform apply

# 4. Staging validation
./scripts/smoke-tests.sh staging

# 5. Production deployment with approval
TERRAFORM_ENVIRONMENT=production terraform plan
# Manual approval step
TERRAFORM_ENVIRONMENT=production terraform apply

# 6. Production monitoring
./scripts/post-deployment-checks.sh production
```

### Environment Variable Management

#### Hierarchical Variable Management

```bash
# ✅ Good: Environment-specific variable files

# .env.base - Common variables
UMBRELLA_PROVIDER_VERSION=2.0.0
UMBRELLA_TIMEOUT=30s
UMBRELLA_MAX_RETRIES=3

# .env.development - Development overrides
UMBRELLA_BASE_URL=https://dev-api.umbrella.com
UMBRELLA_LOG_LEVEL=debug
UMBRELLA_TIMEOUT=60s

# .env.production - Production overrides
UMBRELLA_BASE_URL=https://api.umbrella.com
UMBRELLA_LOG_LEVEL=info
UMBRELLA_MAX_RETRIES=5

# Load variables in order
set -a
source .env.base
source .env.${TERRAFORM_ENVIRONMENT:-development}
set +a
```

## Testing Strategies

### Test Pyramid Approach

#### Unit Tests

```go
// ✅ Good: Comprehensive unit tests
func TestConfigurationLoading(t *testing.T) {
    tests := []struct {
        name        string
        configPath  string
        envVars     map[string]string
        expectError bool
        expected    *ProviderConfig
    }{
        {
            name:       "valid_basic_config",
            configPath: "testdata/valid-basic.yaml",
            envVars: map[string]string{
                "CLIENT_ID": "test-id",
                "CLIENT_SECRET": "test-secret",
            },
            expectError: false,
            expected: &ProviderConfig{
                Metadata: ProviderMetadata{
                    Name: "umbrella",
                    Version: "2.0.0",
                },
            },
        },
        // ... more test cases
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            // Set environment variables
            for k, v := range tt.envVars {
                os.Setenv(k, v)
                defer os.Unsetenv(k)
            }

            loader := NewConfigLoader()
            config, err := loader.LoadProviderConfig(tt.configPath)

            if tt.expectError {
                assert.Error(t, err)
            } else {
                assert.NoError(t, err)
                assert.Equal(t, tt.expected.Metadata.Name, config.Metadata.Name)
            }
        })
    }
}
```

#### Integration Tests

```go
// ✅ Good: End-to-end integration tests
func TestResourceCRUDOperations(t *testing.T) {
    if testing.Short() {
        t.Skip("Skipping integration test in short mode")
    }

    // Set up test environment
    testEnv := setupTestEnvironment(t)
    defer testEnv.Cleanup()

    provider := testEnv.NewProvider()
    resource := provider.GetResource("tunnel")

    // Test full CRUD lifecycle
    t.Run("Create", func(t *testing.T) {
        req := resource.CreateRequest{
            Plan: testEnv.GeneratePlan(map[string]interface{}{
                "name": "test-tunnel-" + randomString(8),
                "connection_config": map[string]interface{}{
                    "device_ip": "192.168.1.100",
                    "device_port": 500,
                },
            }),
        }

        var resp resource.CreateResponse
        resource.Create(context.Background(), req, &resp)

        require.False(t, resp.Diagnostics.HasError())
        assert.NotEmpty(t, resp.State.ID)
    })

    // ... Read, Update, Delete tests
}
```

#### Contract Tests

```yaml
# ✅ Good: API contract tests
# tests/contracts/umbrella-api.yaml
contract_tests:
  tunnel_api:
    base_url: "${TEST_API_BASE_URL}"
    authentication:
      type: "oauth2"
      client_id: "${TEST_CLIENT_ID}"
      client_secret: "${TEST_CLIENT_SECRET}"

    tests:
      - name: "create_tunnel"
        request:
          method: "POST"
          path: "/v2/orgs/{org_id}/tunnels"
          body:
            name: "contract-test-tunnel"
            device_ip: "192.168.1.100"

        response:
          status: 201
          schema:
            type: "object"
            properties:
              id:
                type: "string"
                pattern: "^tunnel-[a-f0-9]+$"
              name:
                type: "string"
              status:
                type: "string"
                enum: ["pending", "active"]
```

### Test Environment Management

#### Isolated Test Environments

```bash
# ✅ Good: Isolated test environment setup
#!/bin/bash
# scripts/setup-test-environment.sh

TEST_ENV_PREFIX="terraform-test-$(date +%s)"

# Create isolated test resources
export TEST_ORG_ID="test-org-${TEST_ENV_PREFIX}"
export TEST_BASE_URL="https://test-api.umbrella.com"

# Set up test credentials
export UMBRELLA_CLIENT_ID="${TEST_CLIENT_ID}"
export UMBRELLA_CLIENT_SECRET="${TEST_CLIENT_SECRET}"

# Create test configuration
envsubst < configs/templates/test-provider.yaml.tpl > /tmp/test-provider.yaml

# Run tests
export TERRAFORM_PROVIDER_CONFIG="/tmp/test-provider.yaml"
go test ./tests/integration -v -timeout 30m

# Cleanup
cleanup_test_resources "${TEST_ENV_PREFIX}"
```

## Deployment Patterns

### Blue-Green Deployment

#### Configuration Strategy

```yaml
# ✅ Good: Blue-green configuration management
# configs/environments/production-blue.yaml
provider:
  metadata:
    name: "umbrella"
    version: "2.0.0"

  apis:
    primary:
      base_url: "https://api-blue.umbrella.com"

  resources:
    tunnel:
      settings:
        deployment_slot: "blue"

# configs/environments/production-green.yaml
provider:
  apis:
    primary:
      base_url: "https://api-green.umbrella.com"

  resources:
    tunnel:
      settings:
        deployment_slot: "green"
```

#### Deployment Script

```bash
#!/bin/bash
# scripts/blue-green-deploy.sh

CURRENT_SLOT=$(terraform output current_deployment_slot)
NEW_SLOT=$([ "$CURRENT_SLOT" = "blue" ] && echo "green" || echo "blue")

echo "Deploying to $NEW_SLOT slot (current: $CURRENT_SLOT)"

# Deploy to inactive slot
TERRAFORM_ENVIRONMENT="production-$NEW_SLOT" terraform apply

# Run health checks
./scripts/health-check.sh "production-$NEW_SLOT"

# Switch traffic
terraform apply -var="active_slot=$NEW_SLOT"

# Verify switch
./scripts/verify-deployment.sh "production-$NEW_SLOT"

echo "Deployment complete. Active slot: $NEW_SLOT"
```

### Canary Deployment

#### Gradual Rollout Configuration

```yaml
# ✅ Good: Canary deployment configuration
resources:
  tunnel:
    settings:
      canary:
        enabled: true
        traffic_percentage: 10 # Start with 10% traffic
        success_criteria:
          error_rate_threshold: 0.01 # < 1% error rate
          latency_p95_threshold: "500ms" # < 500ms P95 latency
          duration: "30m" # Monitor for 30 minutes

        rollout_stages:
          - percentage: 10
            duration: "30m"
          - percentage: 25
            duration: "1h"
          - percentage: 50
            duration: "2h"
          - percentage: 100
            duration: "24h" # Full rollout monitoring
```

## Monitoring and Observability

### Comprehensive Monitoring

#### Metrics Collection

```yaml
# ✅ Good: Comprehensive metrics configuration
provider:
  global:
    request_middleware:
      - type: "metrics"
        config:
          enabled: true
          metric_prefix: "terraform_provider_umbrella"
          collect_request_duration: true
          collect_request_size: true
          collect_response_size: true
          collect_error_rates: true

          custom_labels:
            environment: "${ENVIRONMENT}"
            provider_version: "${PROVIDER_VERSION}"
            region: "${AWS_REGION}"

          histogram_buckets:
            request_duration: [0.1, 0.25, 0.5, 1.0, 2.5, 5.0, 10.0]
            request_size: [1024, 4096, 16384, 65536, 262144]
```

#### Health Monitoring

```yaml
# ✅ Good: Health check configuration
apis:
  primary:
    health_check:
      enabled: true
      endpoint: "/health"
      interval: "30s"
      timeout: "5s"
      healthy_threshold: 2
      unhealthy_threshold: 3

      alerts:
        - condition: "unhealthy"
          channels: ["slack", "pagerduty"]
          message: "Umbrella API endpoint is unhealthy"

        - condition: "high_latency"
          threshold: "2s"
          channels: ["slack"]
          message: "High API response times detected"
```

#### Alerting Strategy

```yaml
# ✅ Good: Tiered alerting configuration
monitoring:
  alerts:
    critical:
      - name: "api_down"
        condition: "api_health == 'unhealthy'"
        duration: "5m"
        channels: ["pagerduty", "slack-critical"]

      - name: "authentication_failures"
        condition: "auth_failure_rate > 0.1"
        duration: "2m"
        channels: ["pagerduty", "slack-critical"]

    warning:
      - name: "high_error_rate"
        condition: "error_rate > 0.05"
        duration: "10m"
        channels: ["slack-alerts"]

      - name: "high_latency"
        condition: "p95_latency > 2s"
        duration: "15m"
        channels: ["slack-alerts"]

    info:
      - name: "deployment_started"
        condition: "deployment_event == 'started'"
        channels: ["slack-deployments"]
```

### Logging Best Practices

#### Structured Logging

```yaml
# ✅ Good: Structured logging configuration
provider:
  global:
    request_middleware:
      - type: "logging"
        config:
          format: "json"
          level: "${LOG_LEVEL:info}"
          mask_sensitive: true

          include_fields:
            - "timestamp"
            - "level"
            - "message"
            - "request_id"
            - "user_id"
            - "organization_id"
            - "resource_type"
            - "operation"
            - "duration_ms"
            - "status_code"

          exclude_fields:
            - "authorization"
            - "x-api-key"
            - "client_secret"

          sampling:
            enabled: true
            rate: 0.1 # Sample 10% of successful requests
            always_log_errors: true # Always log errors
```

## Team Collaboration

### Documentation Standards

#### Configuration Documentation

```yaml
# ✅ Good: Well-documented configuration
provider:
  metadata:
    name: "umbrella"
    version: "2.0.0"
    description: |
      Cisco Umbrella Terraform Provider v2.0.0

      This configuration manages Umbrella resources including:
      - Network tunnels and policies
      - User and group management
      - Security configurations

      Last updated: 2024-01-15
      Owner: Platform Team (platform-team@company.com)
      Documentation: https://docs.company.com/terraform/umbrella

  # API Configuration
  # The primary API is used for all resource management operations
  # Base URL is environment-specific and set via UMBRELLA_BASE_URL
  apis:
    primary:
      base_url: "${UMBRELLA_BASE_URL}" # Required: Set via environment variable
      timeout: "45s" # Increased for large operations

      retry_policy:
        max_attempts: 5 # Retry failed requests up to 5 times
        initial_delay: "2s" # Start with 2 second delay
        max_delay: "60s" # Cap retry delay at 60 seconds
        backoff_multiplier: 2.0 # Exponential backoff
```

#### Change Management

```bash
# ✅ Good: Change management process
# .github/pull_request_template.md

## Configuration Changes

### Summary
Brief description of the changes and why they're needed.

### Configuration Files Modified
- [ ] `configs/provider.yaml`
- [ ] `configs/resources/*.yaml`
- [ ] `configs/environments/*.yaml`

### Impact Assessment
- [ ] Breaking changes: Yes/No
- [ ] Requires migration: Yes/No
- [ ] Affects production: Yes/No

### Testing Completed
- [ ] Configuration validation: `terraform validate`
- [ ] Plan generation: `terraform plan`
- [ ] Unit tests: `go test ./...`
- [ ] Integration tests: `go test ./tests/integration`

### Deployment Plan
1. Deploy to development: YYYY-MM-DD
2. Deploy to staging: YYYY-MM-DD
3. Deploy to production: YYYY-MM-DD

### Rollback Plan
Describe how to rollback if issues occur:
1. Revert configuration files
2. Run `terraform apply` with previous configuration
3. Verify rollback success

### Reviewer Checklist
- [ ] Configuration follows security best practices
- [ ] Environment variables properly used
- [ ] Documentation updated
- [ ] Tests pass
- [ ] Breaking changes documented
```

### Knowledge Sharing

#### Runbooks and Playbooks

```markdown
# ✅ Good: Operational runbook

# runbooks/umbrella-provider-operations.md

## Umbrella Provider Operations Runbook

### Common Operations

#### Adding a New Resource Type

1. Create resource configuration: `configs/resources/new-resource.yaml`
2. Add validation rules and schema
3. Write unit tests: `internal/provider/new_resource_test.go`
4. Add integration tests: `tests/integration/new_resource_test.go`
5. Update documentation: `docs/resources/new-resource.md`

#### Updating API Endpoints

1. Update base URL in environment configuration
2. Test connectivity: `curl -I $NEW_BASE_URL/health`
3. Update authentication if needed
4. Run integration tests
5. Deploy with canary strategy

#### Troubleshooting Authentication

1. Verify environment variables: `env | grep UMBRELLA`
2. Test token acquisition: See [Authentication Guide](docs/authentication-framework.md#troubleshooting)
3. Check token cache: Clear if stale
4. Verify API permissions and scopes

#### Performance Issues

1. Check connection pool settings
2. Review caching configuration
3. Monitor request rates and latency
4. Check for network issues: `ping api.umbrella.com`
5. Scale connection limits if needed

### Emergency Procedures

#### Provider Outage Response

1. **Assess Impact**: Check monitoring dashboards
2. **Isolate Issue**: Provider vs API vs network
3. **Mitigate**: Switch to backup configuration if available
4. **Communicate**: Update status page and stakeholders
5. **Resolve**: Apply fixes and verify
6. **Post-Incident**: Document and improve

#### Security Incident Response

1. **Secure**: Rotate credentials immediately
2. **Assess**: Review access logs and affected resources
3. **Contain**: Disable compromised access
4. **Investigate**: Root cause analysis
5. **Recover**: Restore secure configuration
6. **Learn**: Update security practices
```

## Common Anti-Patterns to Avoid

### Configuration Anti-Patterns

```yaml
# ❌ Bad: Hardcoded secrets
authentication:
  providers:
    oauth2_primary:
      config:
        client_id: "hardcoded-client-id"
        client_secret: "hardcoded-secret"

# ❌ Bad: Overly complex single configuration file
# (1000+ lines in single file)

# ❌ Bad: No environment separation
# (using same config for dev and prod)

# ❌ Bad: No validation or constraints
schema:
  attributes:
    name:
      type: "string" # No validation rules
```

### Operational Anti-Patterns

```bash
# ❌ Bad: Manual credential management
export UMBRELLA_CLIENT_SECRET="manual-secret-123"

# ❌ Bad: No testing before production
terraform apply -auto-approve  # Directly to production

# ❌ Bad: No monitoring or alerting
# (Deploy and forget approach)

# ❌ Bad: No backup or recovery plan
# (No state backup, no rollback procedure)
```

### Security Anti-Patterns

```hcl
# ❌ Bad: Sensitive data in version control
variable "database_password" {
  default = "hardcoded-password"  # Never do this
}

# ❌ Bad: Overly permissive access
# (Using admin credentials for read-only operations)

# ❌ Bad: No credential rotation
# (Using same credentials for years)

# ❌ Bad: Logging sensitive data
# (Including secrets in log messages)
```

## Migration to Best Practices

### Assessment Checklist

- [ ] **Security**: Credentials externalized, TLS enabled, access controlled
- [ ] **Configuration**: Modular, environment-separated, version controlled
- [ ] **Testing**: Unit, integration, and contract tests implemented
- [ ] **Monitoring**: Metrics, logging, and alerting configured
- [ ] **Documentation**: Configuration documented, runbooks created
- [ ] **Operations**: Deployment pipeline, rollback procedures defined
- [ ] **Team Process**: Code review, change management established

### Improvement Roadmap

#### Phase 1: Security and Foundation (Week 1-2)

- [ ] Move secrets to environment variables or secret management
- [ ] Enable TLS and proper certificate validation
- [ ] Implement basic monitoring and alerting
- [ ] Set up proper logging with sensitive data masking

#### Phase 2: Configuration Management (Week 3-4)

- [ ] Modularize configuration files
- [ ] Implement environment separation
- [ ] Add comprehensive validation rules
- [ ] Set up configuration testing pipeline

#### Phase 3: Testing and Quality (Week 5-6)

- [ ] Implement comprehensive unit test suite
- [ ] Add integration tests for critical paths
- [ ] Set up contract testing with API
- [ ] Establish performance benchmarking

#### Phase 4: Operations and Collaboration (Week 7-8)

- [ ] Implement blue-green or canary deployment
- [ ] Create operational runbooks and documentation
- [ ] Establish team review processes
- [ ] Set up comprehensive monitoring and dashboards

## Support Resources

- **Enhanced User Guide**: [`docs/enhanced-provider-guide.md`](enhanced-provider-guide.md)
- **Configuration Reference**: [`docs/enhanced-configuration-reference.md`](enhanced-configuration-reference.md)
- **Authentication Guide**: [`docs/authentication-framework.md`](authentication-framework.md)
- **Advanced Configuration**: [`docs/advanced-configuration.md`](advanced-configuration.md)
- **Troubleshooting Guide**: [`docs/troubleshooting-guide.md`](troubleshooting-guide.md)
- **Developer Architecture**: [`docs/developer-architecture.md`](developer-architecture.md)

Following these best practices will ensure your Enhanced Terraform Provider Framework implementation is secure, performant, maintainable, and ready for production use at scale.
