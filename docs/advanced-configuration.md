# Advanced Configuration Guide

## Overview

This guide covers advanced configuration patterns and features of the Enhanced Terraform Provider Framework. These patterns enable sophisticated use cases including complex schema definitions, custom business logic, advanced field transformations, and enterprise-grade operational features.

## Complex Schema Definitions

### Nested Object Hierarchies

Define deeply nested object structures with validation at each level:

```yaml
resources:
  network_policy:
    schema:
      attributes:
        policy_config:
          type: "object"
          required: true
          description: "Network policy configuration"
          attributes:
            # Nested security configuration
            security:
              type: "object"
              required: true
              attributes:
                firewall_rules:
                  type: "list"
                  element_type: "object"
                  element_attributes:
                    rule_name:
                      type: "string"
                      required: true
                      validation:
                        pattern: "^[a-zA-Z0-9-_]+$"
                    action:
                      type: "string"
                      required: true
                      validation:
                        enum: ["allow", "deny", "log"]
                    conditions:
                      type: "object"
                      required: true
                      attributes:
                        source_ips:
                          type: "set"
                          element_type: "string"
                          validation:
                            min_items: 1
                          element_validation:
                            format: "cidr"
                        destination_ports:
                          type: "list"
                          element_type: "number"
                          element_validation:
                            min: 1
                            max: 65535
                        protocols:
                          type: "set"
                          element_type: "string"
                          validation:
                            max_items: 10
                          element_validation:
                            enum: ["tcp", "udp", "icmp", "any"]

            # Nested performance configuration
            performance:
              type: "object"
              optional: true
              attributes:
                bandwidth_limits:
                  type: "map"
                  element_type: "string"
                  description: "Bandwidth limits per interface"
                  key_validation:
                    pattern: "^(eth|wlan)[0-9]+$"
                  element_validation:
                    pattern: "^[0-9]+[KMGT]bps$"
                qos_policies:
                  type: "list"
                  element_type: "object"
                  element_attributes:
                    priority:
                      type: "number"
                      required: true
                      validation:
                        min: 0
                        max: 7
                    traffic_class:
                      type: "string"
                      required: true
                      validation:
                        enum: ["voice", "video", "data", "background"]
                    bandwidth_guarantee:
                      type: "string"
                      optional: true
                      validation:
                        pattern: "^[0-9]+%$"
```

### Dynamic Map Structures

Handle dynamic key-value structures with validation:

```yaml
resources:
  service_configuration:
    schema:
      attributes:
        service_endpoints:
          type: "map"
          element_type: "object"
          description: "Service endpoint configurations by region"
          key_validation:
            pattern: "^[a-z]{2}-[a-z]+-[0-9]+$" # AWS region format
            custom_validator: "validate_aws_region"
          element_attributes:
            primary_endpoint:
              type: "string"
              required: true
              validation:
                format: "url"
                custom_validator: "validate_endpoint_reachability"
            backup_endpoints:
              type: "list"
              element_type: "string"
              validation:
                max_items: 3
              element_validation:
                format: "url"
            health_check:
              type: "object"
              required: true
              attributes:
                path:
                  type: "string"
                  default: "/health"
                  validation:
                    pattern: "^/.*"
                interval:
                  type: "string"
                  default: "30s"
                  validation:
                    format: "duration"
                timeout:
                  type: "string"
                  default: "5s"
                  validation:
                    format: "duration"
                healthy_threshold:
                  type: "number"
                  default: 2
                  validation:
                    min: 1
                    max: 10
```

### Set Operations with Complex Elements

Define sets containing complex objects:

```yaml
resources:
  load_balancer:
    schema:
      attributes:
        backend_pools:
          type: "set"
          element_type: "object"
          description: "Backend server pools"
          validation:
            min_items: 1
            max_items: 10
          element_attributes:
            pool_name:
              type: "string"
              required: true
              validation:
                pattern: "^[a-zA-Z0-9-_]+$"
                min_length: 3
                max_length: 32
            servers:
              type: "set"
              element_type: "object"
              validation:
                min_items: 1
                max_items: 50
              element_attributes:
                address:
                  type: "string"
                  required: true
                  validation:
                    format: "ipv4"
                port:
                  type: "number"
                  required: true
                  validation:
                    min: 1
                    max: 65535
                weight:
                  type: "number"
                  default: 100
                  validation:
                    min: 0
                    max: 1000
                health_check_enabled:
                  type: "boolean"
                  default: true
                metadata:
                  type: "map"
                  element_type: "string"
                  optional: true
                  validation:
                    max_items: 10
                  key_validation:
                    pattern: "^[a-zA-Z][a-zA-Z0-9_]*$"
                  element_validation:
                    max_length: 256
            load_balancing_method:
              type: "string"
              default: "round_robin"
              validation:
                enum:
                  ["round_robin", "least_connections", "weighted", "ip_hash"]
            session_affinity:
              type: "object"
              optional: true
              attributes:
                enabled:
                  type: "boolean"
                  default: false
                cookie_name:
                  type: "string"
                  optional: true
                  validation:
                    pattern: "^[a-zA-Z0-9_-]+$"
                timeout:
                  type: "string"
                  default: "3600s"
                  validation:
                    format: "duration"
```

## Advanced Field Transformations

### Bidirectional Field Mappings

Configure complex field transformations between Terraform and API formats:

```yaml
resources:
  tunnel:
    field_mappings:
      # Terraform to API transformations
      terraform_to_api:
        # Simple field renaming
        "name": "tunnelName"
        "enabled": "status"

        # Nested object flattening
        "connection_config.device_ip": "deviceConfiguration.ipAddress"
        "connection_config.device_port": "deviceConfiguration.port"
        "connection_config.pre_shared_key": "security.preSharedKey"

        # Complex object restructuring
        "endpoints": "endpointConfiguration.endpoints"
        "endpoints.*.host": "endpointConfiguration.endpoints.*.hostname"
        "endpoints.*.port": "endpointConfiguration.endpoints.*.portNumber"

        # Array to object conversion
        "local_networks": "networkConfiguration.localNetworks"
        "tags": "resourceMetadata.tags"

      # API to Terraform transformations
      api_to_terraform:
        "tunnelName": "name"
        "status": "enabled"
        "deviceConfiguration.ipAddress": "connection_config.device_ip"
        "deviceConfiguration.port": "connection_config.device_port"
        "security.preSharedKey": "connection_config.pre_shared_key"
        "endpointConfiguration.endpoints": "endpoints"
        "endpointConfiguration.endpoints.*.hostname": "endpoints.*.host"
        "endpointConfiguration.endpoints.*.portNumber": "endpoints.*.port"
        "networkConfiguration.localNetworks": "local_networks"
        "resourceMetadata.tags": "tags"

      # Value transformations
      value_transforms:
        enabled:
          terraform_to_api: "bool_to_status" # Convert boolean to "active"/"inactive"
          api_to_terraform: "status_to_bool" # Convert status to boolean
        connection_config.device_port:
          terraform_to_api: "int_to_string" # Convert number to string
          api_to_terraform: "string_to_int" # Convert string to number
        local_networks:
          terraform_to_api: "set_to_array" # Convert set to array
          api_to_terraform: "array_to_set" # Convert array to set
        tags:
          terraform_to_api: "map_to_tag_array" # Convert map to tag array format
          api_to_terraform: "tag_array_to_map" # Convert tag array to map
```

### Custom Transformation Functions

Define custom transformation functions for complex data manipulation:

```yaml
resources:
  certificate:
    field_mappings:
      value_transforms:
        certificate_chain:
          terraform_to_api: "format_certificate_chain"
          api_to_terraform: "parse_certificate_chain"
        expiration_date:
          terraform_to_api: "rfc3339_to_epoch"
          api_to_terraform: "epoch_to_rfc3339"
        key_usage:
          terraform_to_api: "key_usage_to_flags"
          api_to_terraform: "flags_to_key_usage"

    # Custom transformation function definitions
    custom_transforms:
      format_certificate_chain:
        description: "Format certificate chain for API submission"
        input_type: "list[string]"
        output_type: "string"
        function: "FormatCertificateChain"
        parameters:
          delimiter: "\n"
          include_headers: true

      parse_certificate_chain:
        description: "Parse API certificate chain response"
        input_type: "string"
        output_type: "list[string]"
        function: "ParseCertificateChain"
        parameters:
          strip_headers: false
          validate_format: true
```

## Advanced Validation Rules

### Custom Validation Functions

Implement complex business logic validation:

```yaml
resources:
  network_configuration:
    schema:
      attributes:
        network_segments:
          type: "list"
          element_type: "object"
          validation:
            custom_validator: "validate_network_segments"
            custom_validator_params:
              check_overlaps: true
              require_gateway: true
              max_subnet_size: "/16"
          element_attributes:
            cidr:
              type: "string"
              required: true
              validation:
                format: "cidr"
                custom_validator: "validate_cidr_requirements"
                custom_validator_params:
                  min_prefix: 8
                  max_prefix: 30
                  prohibited_ranges:
                    - "169.254.0.0/16" # Link-local
                    - "224.0.0.0/4" # Multicast
            gateway:
              type: "string"
              required: true
              validation:
                format: "ipv4"
                custom_validator: "validate_gateway_in_subnet"
            vlan_id:
              type: "number"
              optional: true
              validation:
                min: 1
                max: 4094
                custom_validator: "validate_vlan_availability"
```

### Cross-Field Validation

Validate relationships between fields:

```yaml
resources:
  vpn_connection:
    schema:
      attributes:
        connection_type:
          type: "string"
          required: true
          validation:
            enum: ["ipsec", "ssl", "wireguard"]

        ipsec_config:
          type: "object"
          optional: true
          attributes:
            pre_shared_key:
              type: "string"
              required: true
              sensitive: true
            encryption_algorithm:
              type: "string"
              default: "aes256"
              validation:
                enum: ["aes128", "aes256", "3des"]

        ssl_config:
          type: "object"
          optional: true
          attributes:
            certificate_arn:
              type: "string"
              required: true
              validation:
                pattern: "^arn:aws:acm:"

        wireguard_config:
          type: "object"
          optional: true
          attributes:
            private_key:
              type: "string"
              required: true
              sensitive: true

    # Cross-field validation rules
    conditionals:
      - condition: "connection_type == 'ipsec'"
        required_fields: ["ipsec_config"]
        forbidden_fields: ["ssl_config", "wireguard_config"]
        field_constraints:
          ipsec_config.encryption_algorithm:
            validation_warnings:
              - condition: "value == '3des'"
                message: "3DES encryption is deprecated and should be avoided"

      - condition: "connection_type == 'ssl'"
        required_fields: ["ssl_config"]
        forbidden_fields: ["ipsec_config", "wireguard_config"]

      - condition: "connection_type == 'wireguard'"
        required_fields: ["wireguard_config"]
        forbidden_fields: ["ipsec_config", "ssl_config"]
```

## Environment Variable Interpolation with Functions

### Advanced Interpolation Patterns

Use functions and complex expressions in environment variable interpolation:

```yaml
provider:
  environment:
    interpolation:
      enabled: true
      functions:
        # Built-in functions
        base64_encode: true
        base64_decode: true
        json_encode: true
        json_decode: true
        url_encode: true
        url_decode: true

        # Custom functions
        aws_ssm_parameter: true
        vault_secret: true
        kubernetes_secret: true

authentication:
  providers:
    oauth2_advanced:
      config:
        # Simple interpolation
        client_id: "${OAUTH_CLIENT_ID}"

        # With default values
        token_url: "${OAUTH_TOKEN_URL:/auth/v2/token}"

        # Function transformations
        client_secret: "${base64_decode(OAUTH_CLIENT_SECRET_B64)}"

        # Complex expressions
        scopes: "${split(',', OAUTH_SCOPES)}"

        # External secret management
        audience: "${vault_secret('secret/oauth', 'audience')}"

        # Conditional values
        token_cache_duration: "${env:NODE_ENV == 'production' ? '3300s' : '300s'}"

        # JSON parsing
        extra_params: "${json_decode(OAUTH_EXTRA_PARAMS_JSON)}"

apis:
  primary:
    # URL construction
    base_url: "${join('/', 'https:/', DOMAIN_NAME, API_VERSION)}"

    # Environment-specific timeouts
    timeout: "${switch(ENVIRONMENT, 'prod': '30s', 'staging': '45s', 'dev': '60s')}"

    # Dynamic headers
    default_headers:
      User-Agent: "${format('terraform-%s/%s', PROVIDER_NAME, PROVIDER_VERSION)}"
      X-Environment: "${upper(ENVIRONMENT)}"
      X-Request-ID: "${uuid()}"
```

### Secret Management Integration

Integrate with external secret management systems:

```yaml
# AWS Systems Manager Parameter Store
authentication:
  providers:
    oauth2_ssm:
      config:
        client_id: "${aws_ssm_parameter('/terraform/oauth/client_id')}"
        client_secret: "${aws_ssm_parameter('/terraform/oauth/client_secret', 'SecureString')}"

# HashiCorp Vault
authentication:
  providers:
    oauth2_vault:
      config:
        client_id: "${vault_secret('secret/data/oauth', 'client_id')}"
        client_secret: "${vault_secret('secret/data/oauth', 'client_secret')}"

# Kubernetes Secrets
authentication:
  providers:
    oauth2_k8s:
      config:
        client_id: "${kubernetes_secret('oauth-credentials', 'client-id')}"
        client_secret: "${kubernetes_secret('oauth-credentials', 'client-secret')}"
```

## Lifecycle Hooks and Custom Logic

### Comprehensive Lifecycle Management

Define hooks for every stage of the resource lifecycle:

```yaml
resources:
  database_cluster:
    lifecycle_hooks:
      # Pre-creation validation
      pre_create:
        validators:
          - function: "ValidateClusterCapacity"
            args:
              region_field: "region"
              instance_type_field: "instance_type"
              replica_count_field: "replica_count"
              timeout: "60s"

          - function: "ValidateNetworkRequirements"
            args:
              vpc_id_field: "vpc_id"
              subnet_ids_field: "subnet_ids"
              security_group_ids_field: "security_group_ids"

          - function: "ValidateBackupConfiguration"
            args:
              backup_retention_field: "backup_retention_period"
              backup_window_field: "backup_window"
              maintenance_window_field: "maintenance_window"

        transformers:
          - function: "GenerateClusterIdentifier"
            args:
              name_field: "cluster_name"
              environment_field: "environment"
              output_field: "cluster_identifier"

          - function: "GeneratePasswordIfEmpty"
            args:
              password_field: "master_password"
              length: 32
              include_special: true

      # Post-creation setup
      post_create:
        hooks:
          - function: "WaitForClusterAvailable"
            args:
              cluster_id_field: "cluster_identifier"
              timeout: "1800s" # 30 minutes
              poll_interval: "30s"

          - function: "CreateInitialDatabase"
            args:
              cluster_endpoint_field: "endpoint"
              database_name_field: "initial_database_name"
              master_username_field: "master_username"
              master_password_field: "master_password"

          - function: "ConfigureMonitoring"
            args:
              cluster_id_field: "cluster_identifier"
              monitoring_role_arn_field: "monitoring_role_arn"
              enable_performance_insights: true

          - function: "NotifyDeploymentSystem"
            args:
              webhook_url: "${DEPLOYMENT_WEBHOOK_URL}"
              cluster_info:
                id: "{cluster_identifier}"
                endpoint: "{endpoint}"
                status: "{status}"

        cleanup_on_failure:
          - function: "DeletePartialCluster"
            args:
              cluster_id_field: "cluster_identifier"
              force_delete: true

      # Pre-update validation
      pre_update:
        validators:
          - function: "ValidateUpdateCompatibility"
            args:
              current_version_field: "engine_version"
              target_version_field: "new_engine_version"
              cluster_id_field: "cluster_identifier"

          - function: "CheckMaintenanceWindow"
            args:
              maintenance_window_field: "maintenance_window"
              preferred_window: "sun:03:00-sun:04:00"

        transformers:
          - function: "ScheduleMaintenanceUpdate"
            args:
              cluster_id_field: "cluster_identifier"
              maintenance_window_field: "maintenance_window"
              update_type: "engine_version"

      # Post-update verification
      post_update:
        hooks:
          - function: "WaitForUpdateComplete"
            args:
              cluster_id_field: "cluster_identifier"
              timeout: "3600s" # 1 hour
              poll_interval: "60s"

          - function: "ValidateClusterHealth"
            args:
              cluster_endpoint_field: "endpoint"
              health_check_timeout: "300s"

          - function: "UpdateLoadBalancerTargets"
            args:
              cluster_endpoint_field: "endpoint"
              load_balancer_arn_field: "load_balancer_arn"

      # Pre-deletion safety checks
      pre_delete:
        validators:
          - function: "CheckClusterDependencies"
            args:
              cluster_id_field: "cluster_identifier"
              api_ref: "management"
              dependency_endpoint: "/clusters/{cluster_id}/dependencies"

          - function: "ConfirmDataBackup"
            args:
              cluster_id_field: "cluster_identifier"
              require_final_snapshot: true
              final_snapshot_identifier_field: "final_snapshot_identifier"

          - function: "RequireExplicitConfirmation"
            args:
              confirmation_field: "deletion_confirmed"
              required_value: true

        transformers:
          - function: "CreateFinalSnapshot"
            args:
              cluster_id_field: "cluster_identifier"
              snapshot_identifier_field: "final_snapshot_identifier"
              timeout: "1800s"

      # Post-deletion cleanup
      post_delete:
        hooks:
          - function: "CleanupSecurityGroups"
            args:
              security_group_ids_field: "security_group_ids"
              vpc_id_field: "vpc_id"

          - function: "RemoveMonitoringConfiguration"
            args:
              cluster_id_field: "cluster_identifier"
              monitoring_role_arn_field: "monitoring_role_arn"

          - function: "NotifyDeploymentSystem"
            args:
              webhook_url: "${DEPLOYMENT_WEBHOOK_URL}"
              event_type: "cluster_deleted"
              cluster_id: "{cluster_identifier}"
```

### Custom Business Logic Integration

Integrate custom business logic and external systems:

```yaml
resources:
  application_deployment:
    custom_logic:
      # Custom logic module
      module: "internal/custom_logic/application_logic"

      # Business rule validation
      business_rules:
        - name: "ValidateDeploymentWindow"
          type: "validator"
          function: "ValidateDeploymentWindow"
          config:
            allowed_days: ["monday", "tuesday", "wednesday", "thursday"]
            allowed_hours: ["09:00-17:00"]
            timezone: "UTC"
            exceptions:
              - date: "2024-12-25" # Christmas
                allowed: false
              - date: "2024-01-01" # New Year
                allowed: false

        - name: "CheckResourceQuotas"
          type: "validator"
          function: "CheckResourceQuotas"
          config:
            quota_api_endpoint: "https://quota-service.internal/api/v1/check"
            required_resources:
              - name: "cpu_cores"
                field_mapping: "resources.cpu"
              - name: "memory_gb"
                field_mapping: "resources.memory"
              - name: "disk_gb"
                field_mapping: "resources.disk"

        - name: "ValidateComplianceRequirements"
          type: "validator"
          function: "ValidateComplianceRequirements"
          config:
            compliance_standards: ["SOX", "GDPR", "HIPAA"]
            data_classification_field: "data_classification"
            encryption_required_for: ["sensitive", "confidential"]

      # Custom transformations
      transformers:
        - name: "GenerateDeploymentManifest"
          type: "transformer"
          function: "GenerateDeploymentManifest"
          config:
            template_path: "/etc/templates/deployment.yaml"
            output_field: "deployment_manifest"
            include_monitoring: true
            include_logging: true

        - name: "CalculateResourceRequirements"
          type: "transformer"
          function: "CalculateResourceRequirements"
          config:
            base_resources:
              cpu: "100m"
              memory: "128Mi"
            scaling_factors:
              cpu_per_replica: "50m"
              memory_per_replica: "64Mi"
```

## Multi-Environment Configuration

### Environment-Specific Overrides

Manage different configurations across environments:

```yaml
# Base configuration (configs/provider.yaml)
provider:
  metadata:
    name: "umbrella"
    version: "2.0.0"

  # Default configuration
  apis:
    primary:
      base_url: "${UMBRELLA_BASE_URL}"
      timeout: "${UMBRELLA_TIMEOUT:30s}"
      retry_policy:
        max_attempts: "${UMBRELLA_MAX_RETRIES:3}"

# Development overrides (configs/environments/development.yaml)
provider:
  apis:
    primary:
      base_url: "https://dev-api.umbrella.com"
      timeout: "60s"                          # Longer timeout for dev
      retry_policy:
        max_attempts: 1                       # No retries in dev
      default_headers:
        X-Debug: "true"
        X-Environment: "development"

  authentication:
    providers:
      oauth2_primary:
        config:
          token_url: "/auth/dev/token"        # Dev token endpoint
          scopes: ["read", "write", "debug"]  # Additional debug scope

# Staging overrides (configs/environments/staging.yaml)
provider:
  apis:
    primary:
      base_url: "https://staging-api.umbrella.com"
      timeout: "45s"
      retry_policy:
        max_attempts: 2
        initial_delay: "2s"
      default_headers:
        X-Environment: "staging"
        X-Load-Test: "enabled"

# Production configuration (configs/environments/production.yaml)
provider:
  apis:
    primary:
      base_url: "https://api.umbrella.com"
      timeout: "30s"
      retry_policy:
        max_attempts: 5
        initial_delay: "1s"
        max_delay: "60s"
        backoff_multiplier: 2.0
      default_headers:
        X-Environment: "production"

      # Production-specific settings
      connection_pool:
        max_idle_conns: 20
        max_conns_per_host: 50
        idle_conn_timeout: "90s"

  # Enhanced monitoring in production
  global:
    request_middleware:
      - type: "metrics"
        config:
          collect_timing: true
          collect_status_codes: true
          metric_prefix: "terraform_provider_umbrella"

      - type: "logging"
        config:
          log_requests: false               # Disable request logging in prod
          log_responses: false              # Disable response logging in prod
          log_errors: true                  # Only log errors
          mask_sensitive: true
```

### Dynamic Environment Selection

Select configuration based on environment variables:

```yaml
provider:
  environment:
    selection:
      method: "environment_variable"
      variable: "TERRAFORM_ENVIRONMENT"
      default: "development"

      # Environment-specific configurations
      configurations:
        development:
          config_files:
            - "configs/environments/development.yaml"
          required_vars: [] # Minimal requirements for dev
          validation_level: "basic" # Basic validation only

        staging:
          config_files:
            - "configs/environments/staging.yaml"
          required_vars:
            - "UMBRELLA_CLIENT_ID"
            - "UMBRELLA_CLIENT_SECRET"
          validation_level: "standard"

        production:
          config_files:
            - "configs/environments/production.yaml"
            - "configs/environments/production-secrets.yaml"
          required_vars:
            - "UMBRELLA_CLIENT_ID"
            - "UMBRELLA_CLIENT_SECRET"
            - "UMBRELLA_ORG_ID"
            - "MONITORING_WEBHOOK_URL"
          validation_level: "strict"
          additional_validators:
            - "validate_production_readiness"
            - "validate_security_requirements"
```

## Performance Optimization

### Connection Pooling and Caching

Optimize API performance with advanced connection management:

```yaml
apis:
  primary:
    # Connection pooling configuration
    connection_pool:
      max_idle_conns: 50 # Maximum idle connections
      max_conns_per_host: 100 # Maximum connections per host
      max_idle_conns_per_host: 20 # Maximum idle connections per host
      idle_conn_timeout: "90s" # Idle connection timeout
      response_header_timeout: "30s" # Response header timeout
      expect_continue_timeout: "1s" # Expect: 100-continue timeout
      dial_timeout: "30s" # Connection dial timeout
      keep_alive_timeout: "30s" # Keep-alive timeout
      tls_handshake_timeout: "10s" # TLS handshake timeout

    # Request caching configuration
    caching:
      enabled: true
      default_ttl: "300s" # Default cache TTL
      max_cache_size: "100MB" # Maximum cache size
      cache_key_prefix: "umbrella_api_" # Cache key prefix

      # Per-operation cache settings
      operation_overrides:
        "GET /v2/orgs/{org_id}/policies":
          ttl: "600s" # Cache policies for 10 minutes
          cache_key_template: "policies_{org_id}"

        "GET /v2/orgs/{org_id}/tunnels":
          ttl: "180s" # Cache tunnels for 3 minutes
          cache_key_template: "tunnels_{org_id}"

        "GET /v2/orgs/{org_id}/users":
          ttl: "900s" # Cache users for 15 minutes
          cache_key_template: "users_{org_id}"

      # Cache invalidation rules
      invalidation_rules:
        - operation_pattern: "POST /v2/orgs/{org_id}/policies"
          invalidate_patterns:
            - "policies_{org_id}"

        - operation_pattern: "PUT /v2/orgs/{org_id}/policies/{id}"
          invalidate_patterns:
            - "policies_{org_id}"

        - operation_pattern: "DELETE /v2/orgs/{org_id}/policies/{id}"
          invalidate_patterns:
            - "policies_{org_id}"

    # Request batching for bulk operations
    batching:
      enabled: true
      max_batch_size: 100 # Maximum requests per batch
      batch_timeout: "5s" # Maximum time to wait for batch
      batch_key_function: "extract_org_id" # Function to group requests
```

### Async Operations and Polling

Handle long-running operations efficiently:

```yaml
resources:
  large_deployment:
    operations:
      create:
        method: "POST"
        path: "/v2/deployments"
        async: true # Enable async operation handling
        async_config:
          # Initial response handling
          initial_response:
            status_codes: [202] # Accepted status code
            location_header: "Location" # Header containing status URL
            id_field: "deployment_id" # Field containing operation ID

          # Polling configuration
          polling:
            method: "GET"
            path_template: "/v2/deployments/{id}/status"
            interval: "30s" # Poll every 30 seconds
            timeout: "1800s" # Total timeout (30 minutes)
            backoff:
              multiplier: 1.5 # Exponential backoff
              max_interval: "300s" # Maximum interval (5 minutes)

            # Success conditions
            success_conditions:
              - field: "status"
                values: ["completed", "active"]

            # Failure conditions
            failure_conditions:
              - field: "status"
                values: ["failed", "error", "cancelled"]

            # In-progress conditions
            pending_conditions:
              - field: "status"
                values: ["pending", "running", "provisioning"]

          # Result extraction
          result_extraction:
            # Extract final resource data
            id_field: "deployment_id"
            status_field: "status"
            metadata_field: "metadata"

            # Additional fields to extract
            extract_fields:
              endpoint_url: "result.endpoint_url"
              public_ip: "result.network.public_ip"
              private_ip: "result.network.private_ip"
```

## Error Handling and Resilience

### Advanced Error Handling

Configure sophisticated error handling and recovery:

```yaml
provider:
  global:
    error_handling:
      # Retry configuration
      retry_policy:
        max_attempts: 5
        initial_delay: "1s"
        max_delay: "300s"
        backoff_multiplier: 2.0
        jitter: true # Add random jitter to backoff

        # Retryable conditions
        retryable_status_codes: [429, 500, 502, 503, 504]
        retryable_errors:
          - "connection_timeout"
          - "connection_refused"
          - "dns_resolution_failed"
          - "tls_handshake_failed"

        # Non-retryable conditions
        non_retryable_status_codes: [400, 401, 403, 404, 409, 422]
        non_retryable_errors:
          - "authentication_failed"
          - "authorization_denied"
          - "invalid_request_format"

      # Circuit breaker configuration
      circuit_breaker:
        enabled: true
        failure_threshold: 10 # Open circuit after 10 failures
        success_threshold: 3 # Close circuit after 3 successes
        timeout: "60s" # Circuit open timeout
        half_open_max_requests: 5 # Max requests in half-open state

      # Error transformation and mapping
      error_mapping:
        # Map HTTP status codes to Terraform diagnostics
        status_code_mapping:
          400:
            severity: "error"
            summary: "Bad Request"
            detail_template: "The request was invalid: {error_message}"
          401:
            severity: "error"
            summary: "Authentication Failed"
            detail_template: "Authentication failed. Please check your credentials."
          403:
            severity: "error"
            summary: "Authorization Denied"
            detail_template: "Access denied. You don't have permission to perform this operation."
          404:
            severity: "error"
            summary: "Resource Not Found"
            detail_template: "The requested resource was not found."
          409:
            severity: "error"
            summary: "Resource Conflict"
            detail_template: "The resource already exists or conflicts with existing resources."
          429:
            severity: "warning"
            summary: "Rate Limited"
            detail_template: "Request rate limit exceeded. The provider will retry automatically."
          500:
            severity: "error"
            summary: "Internal Server Error"
            detail_template: "An internal server error occurred. This may be temporary."

        # Map API error codes to Terraform diagnostics
        api_error_mapping:
          "INVALID_PARAMETER":
            severity: "error"
            summary: "Invalid Parameter"
            detail_template: "Parameter '{parameter_name}' is invalid: {error_description}"

          "RESOURCE_LIMIT_EXCEEDED":
            severity: "error"
            summary: "Resource Limit Exceeded"
            detail_template: "Resource limit exceeded for {resource_type}. Current limit: {limit}"

          "DEPENDENCY_VIOLATION":
            severity: "error"
            summary: "Dependency Violation"
            detail_template: "Cannot perform operation due to dependencies: {dependencies}"
```

### Graceful Degradation

Configure fallback behaviors for service degradation:

```yaml
resources:
  tunnel:
    resilience:
      # Fallback strategies
      fallback_strategies:
        # If primary API fails, try alternate endpoint
        api_fallback:
          enabled: true
          primary_api: "primary"
          fallback_apis: ["secondary", "backup"]
          fallback_threshold: 3 # Switch after 3 failures
          recovery_threshold: 5 # Switch back after 5 successes

        # If real-time validation fails, use cached data
        validation_fallback:
          enabled: true
          cache_duration: "3600s" # Use cached validation for 1 hour
          fallback_on_errors:
            - "validation_service_unavailable"
            - "validation_timeout"

        # If monitoring integration fails, continue without monitoring
        monitoring_fallback:
          enabled: true
          continue_on_failure: true
          log_failures: true
          retry_interval: "300s" # Retry monitoring every 5 minutes

      # Health check configuration
      health_checks:
        enabled: true
        endpoint: "/health"
        interval: "60s" # Check every minute
        timeout: "10s"
        healthy_threshold: 3 # Consider healthy after 3 successes
        unhealthy_threshold: 3 # Consider unhealthy after 3 failures

        # Actions based on health status
        on_unhealthy:
          - action: "log_warning"
            message: "API endpoint {api_name} is unhealthy"
          - action: "enable_fallback"
            fallback_strategy: "api_fallback"
          - action: "increase_retry_delay"
            multiplier: 2.0

        on_recovered:
          - action: "log_info"
            message: "API endpoint {api_name} has recovered"
          - action: "disable_fallback"
            fallback_strategy: "api_fallback"
          - action: "reset_retry_delay"
```

## Testing Advanced Configurations

### Configuration Validation Testing

Test complex configurations with comprehensive validation:

```bash
# Test configuration syntax and structure
terraform validate

# Test environment variable interpolation
UMBRELLA_CLIENT_ID="test-id" \
UMBRELLA_CLIENT_SECRET="test-secret" \
terraform plan -var-file="test.tfvars"

# Test configuration loading across environments
TERRAFORM_ENVIRONMENT="development" terraform plan
TERRAFORM_ENVIRONMENT="staging" terraform plan
TERRAFORM_ENVIRONMENT="production" terraform plan

# Integration tests for advanced features
go test ./tests/integration -run TestAdvancedConfiguration
go test ./tests/integration -run TestComplexSchemas
go test ./tests/integration -run TestCustomValidation
go test ./tests/integration -run TestLifecycleHooks
```

### Performance Testing

Test advanced performance configurations:

```bash
# Benchmark configuration loading performance
go test ./internal/provider -bench=BenchmarkConfigLoading

# Test connection pooling performance
go test ./tests/integration -run TestConnectionPooling -parallel 20

# Test caching effectiveness
go test ./tests/integration -run TestCachingPerformance

# Load testing with concurrent operations
go test ./tests/integration -run TestHighConcurrency -timeout 30m
```

## Support Resources

- **Enhanced User Guide**: [`docs/enhanced-provider-guide.md`](enhanced-provider-guide.md)
- \*\*Configuration
