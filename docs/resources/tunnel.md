---
page_title: "tunnel Resource - Generic REST API Provider Template"
subcategory: "Example Resources"
description: |-
  Example resource demonstrating the Generic REST API Provider Scaffolding capabilities for managing secure tunnels.
---

# tunnel (Resource)

> **Example Resource**: This documentation demonstrates how resources are defined and documented using the Generic REST API Provider Scaffolding. The tunnel resource serves as a reference implementation showing configuration-driven resource creation.

The tunnel resource manages secure network tunnels through a REST API. This resource is defined entirely through configuration in [`configs/resources/tunnel.yaml`](../../configs/resources/tunnel.yaml) without requiring custom Go code, demonstrating the power of the generic scaffolding system.

## Configuration-Driven Features

This resource showcases several key features of the scaffolding system:

- **Dynamic Schema Generation**: Schema automatically generated from YAML configuration
- **Field Mapping**: Automatic conversion between Terraform and API field formats
- **Default Values**: Configurable defaults applied during resource creation
- **Parameter Substitution**: Dynamic URL building with `{org_id}` and `{id}` parameters
- **CRUD Operations**: Complete Create, Read, Update, Delete lifecycle management

## Example Usage

### Basic Tunnel Configuration

```terraform
resource "restapi_tunnel" "primary_tunnel" {
  name            = "Primary-Tunnel"
  site_origin_id  = 12345
  device_ip       = "203.0.113.10"
  pre_shared_key  = var.tunnel_psk
  local_networks  = ["10.0.0.0/8", "192.168.1.0/24"]
}
```

### Multiple Tunnels for Redundancy

```terraform
resource "restapi_tunnel" "primary_tunnel" {
  name            = "Primary-Tunnel"
  site_origin_id  = 12345
  device_ip       = "203.0.113.10"
  pre_shared_key  = var.primary_tunnel_psk
  local_networks  = ["10.0.0.0/8", "192.168.1.0/24"]
}

resource "restapi_tunnel" "secondary_tunnel" {
  name            = "Secondary-Tunnel"
  site_origin_id  = 12345
  device_ip       = "203.0.113.11"
  pre_shared_key  = var.secondary_tunnel_psk
  local_networks  = ["10.0.0.0/8", "192.168.1.0/24"]
}
```

### With Generated Pre-Shared Key

```terraform
resource "random_password" "tunnel_psk" {
  length  = 32
  special = true
}

resource "restapi_tunnel" "example" {
  name            = "Example-Tunnel"
  site_origin_id  = 12345
  device_ip       = "203.0.113.10"
  pre_shared_key  = random_password.tunnel_psk.result
  local_networks  = ["10.0.0.0/8", "192.168.1.0/24"]
  tunnel_type     = "IPSEC"
}
```

## Configuration Definition

The tunnel resource is defined in [`configs/resources/tunnel.yaml`](../../configs/resources/tunnel.yaml):

```yaml
resource:
  name: "tunnel"
  type_name: "restapi_tunnel"
  description: "Manages API tunnels for secure connectivity"

  api:
    endpoints:
      create:
        method: "POST"
        path: "/v2/organizations/{org_id}/secureinternetgateway/ipsec/sites"
      read:
        method: "GET"
        path: "/v2/organizations/{org_id}/secureinternetgateway/ipsec/sites/{id}"
      update:
        method: "PUT"
        path: "/v2/organizations/{org_id}/secureinternetgateway/ipsec/sites/{id}"
      delete:
        method: "DELETE"
        path: "/v2/organizations/{org_id}/secureinternetgateway/ipsec/sites/{id}"

  field_mappings:
    site_origin_id: "siteOriginId"
    device_ip: "deviceIp"
    pre_shared_key: "preSharedKey"
    local_networks: "localNetworks"
    tunnel_type: "tunnelType"
    tunnel_endpoint: "tunnelEndpoint"
    created_at: "createdAt"
    updated_at: "updatedAt"

  defaults:
    tunnel_type: "IPSEC"
```

## Schema

The schema is automatically generated from the configuration. Here's what each attribute represents:

### Required Arguments

- `name` (String) - Name of the tunnel. Must be unique within your organization
- `site_origin_id` (Number) - Site origin ID to associate with the tunnel. This identifies the location for the tunnel
- `device_ip` (String) - Public IP address of your network device that will establish the tunnel
  - **Validation**: Must be a valid IPv4 address
  - **Field Mapping**: Maps to API field `deviceIp`
- `pre_shared_key` (String, Sensitive) - Pre-shared key for tunnel authentication
  - **Sensitivity**: Automatically marked as sensitive in Terraform state
  - **Field Mapping**: Maps to API field `preSharedKey`
- `local_networks` (List of String) - List of local network CIDR blocks that will use this tunnel
  - **Validation**: Each entry must be a valid CIDR block
  - **Field Mapping**: Maps to API field `localNetworks`
  - **Example**: `["10.0.0.0/8", "192.168.1.0/24", "172.16.0.0/12"]`

### Optional Arguments

- `tunnel_type` (String) - Type of tunnel
  - **Default**: `"IPSEC"` (applied automatically)
  - **Field Mapping**: Maps to API field `tunnelType`

### Read-Only Attributes

These attributes are computed by the API and cannot be set by users:

- `id` (String) - Unique identifier of the tunnel
- `status` (String) - Current status of the tunnel
  - **Possible Values**: `"ACTIVE"`, `"INACTIVE"`, `"PENDING"`, `"ERROR"`
- `tunnel_endpoint` (String) - API-provided tunnel endpoint IP address for configuring your network device
  - **Field Mapping**: Maps from API field `tunnelEndpoint`
- `created_at` (String) - Creation timestamp in ISO 8601 format
  - **Field Mapping**: Maps from API field `createdAt`
- `updated_at` (String) - Last update timestamp in ISO 8601 format
  - **Field Mapping**: Maps from API field `updatedAt`

## API Integration

### Endpoint Configuration

The resource uses these API endpoints (configured in YAML):

| Operation | Method | Endpoint                                                            |
| --------- | ------ | ------------------------------------------------------------------- |
| Create    | POST   | `/v2/organizations/{org_id}/secureinternetgateway/ipsec/sites`      |
| Read      | GET    | `/v2/organizations/{org_id}/secureinternetgateway/ipsec/sites/{id}` |
| Update    | PUT    | `/v2/organizations/{org_id}/secureinternetgateway/ipsec/sites/{id}` |
| Delete    | DELETE | `/v2/organizations/{org_id}/secureinternetgateway/ipsec/sites/{id}` |

### Field Transformations

The scaffolding automatically handles field name conversions:

| Terraform Field   | API Field        | Transformation         |
| ----------------- | ---------------- | ---------------------- |
| `site_origin_id`  | `siteOriginId`   | snake_case → camelCase |
| `device_ip`       | `deviceIp`       | snake_case → camelCase |
| `pre_shared_key`  | `preSharedKey`   | snake_case → camelCase |
| `local_networks`  | `localNetworks`  | snake_case → camelCase |
| `tunnel_type`     | `tunnelType`     | snake_case → camelCase |
| `tunnel_endpoint` | `tunnelEndpoint` | snake_case → camelCase |
| `created_at`      | `createdAt`      | snake_case → camelCase |
| `updated_at`      | `updatedAt`      | snake_case → camelCase |

### Request/Response Example

**Create Request** (Terraform → API):

```json
{
  "name": "Primary-Tunnel",
  "siteOriginId": 12345,
  "deviceIp": "203.0.113.10",
  "preSharedKey": "secure-key-here",
  "localNetworks": ["10.0.0.0/8", "192.168.1.0/24"],
  "tunnelType": "IPSEC"
}
```

**API Response** (API → Terraform):

```json
{
  "id": "tunnel-123e4567-e89b-12d3-a456-426614174000",
  "name": "Primary-Tunnel",
  "siteOriginId": 12345,
  "deviceIp": "203.0.113.10",
  "localNetworks": ["10.0.0.0/8", "192.168.1.0/24"],
  "tunnelType": "IPSEC",
  "status": "ACTIVE",
  "tunnelEndpoint": "198.51.100.10",
  "createdAt": "2023-10-15T10:30:00Z",
  "updatedAt": "2023-10-15T10:30:00Z"
}
```

## Import

Tunnels can be imported using their ID:

```bash
terraform import restapi_tunnel.example tunnel-123e4567-e89b-12d3-a456-426614174000
```

The import functionality is automatically provided by the generic resource implementation.

## Lifecycle Behavior

### Create

- Validates required fields and field formats
- Applies default values (e.g., `tunnel_type = "IPSEC"`)
- Transforms field names from Terraform to API format
- Makes POST request to create endpoint
- Stores response data in Terraform state

### Read

- Makes GET request using resource ID
- Transforms response from API to Terraform format
- Updates computed fields in state
- Handles resource not found (removes from state)

### Update

- Compares current state with planned changes
- Only sends changed fields to API
- Makes PUT request to update endpoint
- Updates state with response data

### Delete

- Makes DELETE request using resource ID
- Handles idempotency (succeeds if already deleted)
- Removes resource from Terraform state

## Validation and Constraints

### Built-in Validation

The scaffolding provides automatic validation for:

- **IP Addresses**: `device_ip` validated as IPv4 address
- **CIDR Blocks**: `local_networks` entries validated as CIDR notation
- **Required Fields**: All required fields checked before API calls
- **Field Types**: Type checking for strings, numbers, lists

### Custom Validation

Additional validation can be added to the configuration:

```yaml
schema:
  attributes:
    device_ip:
      type: "string"
      required: true
      validators:
        - type: "ip_address"
        - type: "not_private_ip" # Ensure public IP
```

## Security Considerations

### Sensitive Data Handling

- **Pre-shared Key**: Automatically marked as sensitive
  - Not shown in plan output
  - Not logged in debug output
  - Stored securely in Terraform state

### Best Practices

- **Strong Pre-shared Keys**: Use generated passwords or strong random keys:

  ```terraform
  resource "random_password" "tunnel_psk" {
    length  = 32
    special = true
  }
  ```

- **IP Address Security**: Ensure device IP is a public address that the API can reach
- **Network Segmentation**: Use appropriate CIDR blocks for `local_networks`
- **Firewall Rules**: Configure firewall to allow tunnel traffic (UDP 500, 4500, ESP)

## Troubleshooting

### Common Issues

#### 1. Invalid IP Address

```
Error: Invalid IP address format
```

**Solution**: Ensure `device_ip` is a valid IPv4 address format.

#### 2. CIDR Validation Errors

```
Error: Invalid CIDR block in local_networks
```

**Solution**: Verify all entries in `local_networks` are valid CIDR notation (e.g., `10.0.0.0/8`).

#### 3. Authentication Issues

```
Error: API error 401: Unauthorized
```

**Solution**: Check provider authentication configuration and credentials.

#### 4. Resource Not Found on Read

```
Error: Resource not found
```

This may occur if:

- Resource was deleted outside Terraform
- Incorrect resource ID
- API endpoint changed

**Solution**: Re-import or recreate the resource.

### Debug Mode

Enable debug logging to troubleshoot issues:

```bash
export TF_LOG=DEBUG
export TF_LOG_PROVIDER=DEBUG
terraform plan
```

This will show:

- API requests and responses
- Field transformations
- Authentication details (masked)
- Error details

## Extending This Resource

This resource demonstrates how the scaffolding system works. To create similar resources:

### 1. Copy Configuration Template

```yaml
# configs/resources/new_resource.yaml
resource:
  name: "new_resource"
  type_name: "restapi_new_resource"
  description: "Manages new resource type"

  api:
    endpoints:
      create:
        method: "POST"
        path: "/v1/organizations/{org_id}/new-resources"
      # ... other endpoints

  schema:
    attributes:
      id:
        type: "string"
        computed: true
        description: "Resource ID"
      # ... other attributes

  field_mappings: {}
  defaults: {}
```

### 2. Customize for Your API

- Update endpoint paths to match your API
- Define appropriate schema attributes
- Add field mappings for naming conventions
- Set default values as needed

### 3. No Code Changes Required

The generic resource implementation automatically handles:

- CRUD operations
- Field transformations
- Validation
- Error handling
- Import support

## Related Resources

When building a provider with the scaffolding system, consider creating these related resources:

- **Authentication**: API keys, tokens, certificates
- **Access Control**: Users, groups, permissions
- **Configuration**: Settings, policies, rules
- **Monitoring**: Alerts, dashboards, metrics

Each resource follows the same configuration-driven pattern demonstrated by this tunnel resource.

---

This tunnel resource serves as a comprehensive example of what's possible with the Generic REST API Provider Scaffolding. Use it as a template for creating your own configuration-driven Terraform resources.
