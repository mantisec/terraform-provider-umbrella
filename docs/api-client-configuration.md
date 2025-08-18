# API Client Configuration Guide

This guide covers how to configure the generic HTTP API client used by the Generic REST API Provider Scaffolding. The client provides a unified interface for making HTTP requests with built-in authentication, retry logic, error handling, and middleware support.

## Table of Contents

1. [Overview](#overview)
2. [Basic Configuration](#basic-configuration)
3. [HTTP Client Settings](#http-client-settings)
4. [Authentication Integration](#authentication-integration)
5. [Retry and Timeout Configuration](#retry-and-timeout-configuration)
6. [Request/Response Middleware](#requestresponse-middleware)
7. [Error Handling](#error-handling)
8. [Debugging and Logging](#debugging-and-logging)
9. [Performance Tuning](#performance-tuning)
10. [Advanced Configuration](#advanced-configuration)
11. [Troubleshooting](#troubleshooting)

## Overview

The API client provides a abstracted HTTP client interface that handles:

- **Authentication**: Automatic token management and injection
- **Request Building**: URL construction with parameter substitution
- **Retry Logic**: Configurable retry with exponential backoff
- **Error Handling**: Consistent error processing and wrapping
- **Middleware**: Request/response processing pipeline
- **Connection Management**: Connection pooling and keep-alive
- **Content Negotiation**: JSON serialization/deserialization

### Client Architecture

```
┌─────────────────────────────────────────┐
│           Provider Configuration        │
└─────────────┬───────────────────────────┘
              │
┌─────────────▼───────────────────────────┐
│          API Client Factory             │
│  ┌─────────────┐  ┌─────────────────────┐│
│  │   Config    │  │   Auth Provider     ││
│  │  Loader     │  │    Manager          ││
│  └─────────────┘  └─────────────────────┘│
└─────────────┬───────────────────────────┘
              │
┌─────────────▼───────────────────────────┐
│        BackwardCompatClient             │
│  ┌─────────────┐  ┌─────────────────────┐│
│  │ HTTP Client │  │   Request/Response  ││
│  │  (Go std)   │  │    Middleware       ││
│  └─────────────┘  └─────────────────────┘│
└─────────────┬───────────────────────────┘
              │
┌─────────────▼───────────────────────────┐
│             REST API                    │
└─────────────────────────────────────────┘
```

## Basic Configuration

### Provider-Level Client Configuration

Configure the HTTP client through the provider configuration:

```yaml
# configs/provider.yaml
provider:
  name: "myapi"
  description: "My Custom API Provider"

  api:
    base_url: "https://api.example.com"
    timeout: "30s"
    retry_attempts: 3
    retry_delay: "1s"

  # HTTP client specific settings
  client:
    user_agent: "terraform-provider-myapi/1.0.0"
    max_idle_conns: 100
    max_idle_conns_per_host: 10
    idle_conn_timeout: "90s"
    tls_handshake_timeout: "10s"
    expect_continue_timeout: "1s"

  default_headers:
    Accept: "application/json"
    Content-Type: "application/json"
```

### Go Client Initialization

```go
// internal/provider/client.go
func NewAPIClient(config *Config) (*BackwardCompatClient, error) {
    // Create HTTP transport with optimized settings
    transport := &http.Transport{
        MaxIdleConns:        config.Client.MaxIdleConns,
        MaxIdleConnsPerHost: config.Client.MaxIdleConnsPerHost,
        IdleConnTimeout:     config.Client.IdleConnTimeout,
        TLSHandshakeTimeout: config.Client.TLSHandshakeTimeout,
        ExpectContinueTimeout: config.Client.ExpectContinueTimeout,
    }

    // Create HTTP client
    httpClient := &http.Client{
        Transport: transport,
        Timeout:   config.API.Timeout,
    }

    // Create wrapper client with middleware
    client := &BackwardCompatClient{
        client:     httpClient,
        config:     config,
        baseURL:    config.API.BaseURL,
        orgID:      config.OrgID,
        middleware: []Middleware{},
    }

    // Add authentication middleware
    authMiddleware, err := NewAuthMiddleware(config.Authentication)
    if err != nil {
        return nil, err
    }
    client.AddMiddleware(authMiddleware)

    // Add retry middleware
    retryMiddleware := NewRetryMiddleware(config.API.RetryAttempts, config.API.RetryDelay)
    client.AddMiddleware(retryMiddleware)

    return client, nil
}
```

## HTTP Client Settings

### Connection Management

```yaml
client:
  # Connection pooling
  max_idle_conns: 100 # Max idle connections across all hosts
  max_idle_conns_per_host: 10 # Max idle connections per host
  max_conns_per_host: 0 # Max connections per host (0 = unlimited)
  idle_conn_timeout: "90s" # How long idle connections are kept

  # Connection timeouts
  dial_timeout: "30s" # TCP connection timeout
  tls_handshake_timeout: "10s" # TLS handshake timeout
  expect_continue_timeout: "1s" # Time to wait for 100-continue response

  # Keep-alive settings
  keep_alive: "30s" # TCP keep-alive interval
  disable_keep_alives: false # Whether to disable keep-alives
  disable_compression: false # Whether to disable compression
```

### TLS Configuration

```yaml
client:
  tls:
    insecure_skip_verify: false # Skip TLS certificate verification (dangerous!)
    min_version: "1.2" # Minimum TLS version ("1.0", "1.1", "1.2", "1.3")
    max_version: "1.3" # Maximum TLS version

    # Client certificate authentication
    cert_file: "/path/to/cert.pem"
    key_file: "/path/to/key.pem"
    ca_file: "/path/to/ca.pem"

    # Server name for SNI
    server_name: "api.example.com"

    # Cipher suites (optional)
    cipher_suites:
      - "TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384"
      - "TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256"
```

### Proxy Configuration

```yaml
client:
  proxy:
    # HTTP proxy
    http_proxy: "http://proxy.example.com:8080"
    https_proxy: "http://proxy.example.com:8080"

    # No proxy for these hosts
    no_proxy: ["localhost", "127.0.0.1", "*.local"]

    # Proxy authentication
    proxy_auth:
      username: "proxy_user"
      password: "proxy_pass"
```

## Authentication Integration

The client automatically integrates with the configured authentication provider:

### OAuth2 Integration

```go
// Automatic OAuth2 token management
type OAuth2Middleware struct {
    provider AuthProvider
    token    *AuthToken
    mutex    sync.RWMutex
}

func (m *OAuth2Middleware) ProcessRequest(ctx context.Context, req *http.Request) error {
    m.mutex.Lock()
    defer m.mutex.Unlock()

    // Check if token needs refresh
    if m.token == nil || !m.provider.IsTokenValid(m.token) {
        newToken, err := m.provider.RefreshToken(ctx, req.Client, m.token)
        if err != nil {
            return fmt.Errorf("failed to refresh token: %w", err)
        }
        m.token = newToken
    }

    // Add authorization header
    header, value := m.provider.GetAuthHeader(m.token)
    req.Header.Set(header, value)

    return nil
}
```

### API Key Integration

```yaml
# Simple API key configuration
authentication:
  type: "api_key"
  config:
    method: "header"
    header_name: "X-API-Key"
```

```go
// API key middleware implementation
type APIKeyMiddleware struct {
    headerName string
    apiKey     string
}

func (m *APIKeyMiddleware) ProcessRequest(ctx context.Context, req *http.Request) error {
    req.Header.Set(m.headerName, m.apiKey)
    return nil
}
```

## Retry and Timeout Configuration

### Basic Retry Configuration

```yaml
api:
  timeout: "30s" # Overall request timeout
  retry_attempts: 3 # Number of retry attempts
  retry_delay: "1s" # Base delay between retries
  retry_max_delay: "30s" # Maximum delay between retries
  retry_backoff: "exponential" # Backoff strategy: "fixed", "linear", "exponential"
```

### Advanced Retry Configuration

```yaml
api:
  retry:
    attempts: 5
    initial_delay: "500ms"
    max_delay: "30s"
    backoff_multiplier: 2.0
    jitter: true # Add random jitter to delays

    # Conditions for retry
    retry_on:
      status_codes: [429, 500, 502, 503, 504]
      errors: ["connection_timeout", "connection_refused"]

    # Conditions to never retry
    never_retry_on:
      status_codes: [400, 401, 403, 404]
      errors: ["authentication_failed"]
```

### Retry Implementation

```go
type RetryConfig struct {
    Attempts        int           `yaml:"attempts"`
    InitialDelay    time.Duration `yaml:"initial_delay"`
    MaxDelay        time.Duration `yaml:"max_delay"`
    BackoffMultiplier float64     `yaml:"backoff_multiplier"`
    Jitter          bool          `yaml:"jitter"`
    RetryOn         RetryConditions `yaml:"retry_on"`
    NeverRetryOn    RetryConditions `yaml:"never_retry_on"`
}

func (c *BackwardCompatClient) executeWithRetry(ctx context.Context, req *http.Request) (*http.Response, error) {
    var lastErr error

    for attempt := 0; attempt <= c.config.Retry.Attempts; attempt++ {
        if attempt > 0 {
            delay := c.calculateBackoffDelay(attempt)
            select {
            case <-time.After(delay):
            case <-ctx.Done():
                return nil, ctx.Err()
            }
        }

        resp, err := c.client.Do(req)
        if err == nil && !c.shouldRetry(resp, err) {
            return resp, nil
        }

        lastErr = err

        // Don't retry on certain conditions
        if c.shouldNeverRetry(resp, err) {
            break
        }
    }

    return nil, fmt.Errorf("request failed after %d attempts: %w",
        c.config.Retry.Attempts, lastErr)
}
```

## Request/Response Middleware

### Middleware Interface

```go
type Middleware interface {
    ProcessRequest(ctx context.Context, req *http.Request) error
    ProcessResponse(ctx context.Context, resp *http.Response) error
}
```

### Built-in Middleware

#### Logging Middleware

```go
type LoggingMiddleware struct {
    logger Logger
}

func (m *LoggingMiddleware) ProcessRequest(ctx context.Context, req *http.Request) error {
    m.logger.Debug("HTTP Request",
        "method", req.Method,
        "url", req.URL.String(),
        "headers", maskSensitiveHeaders(req.Header),
    )
    return nil
}

func (m *LoggingMiddleware) ProcessResponse(ctx context.Context, resp *http.Response) error {
    m.logger.Debug("HTTP Response",
        "status", resp.Status,
        "headers", resp.Header,
        "content_length", resp.ContentLength,
    )
    return nil
}
```

#### Rate Limiting Middleware

```go
type RateLimitMiddleware struct {
    limiter *rate.Limiter
}

func (m *RateLimitMiddleware) ProcessRequest(ctx context.Context, req *http.Request) error {
    if err := m.limiter.Wait(ctx); err != nil {
        return fmt.Errorf("rate limit exceeded: %w", err)
    }
    return nil
}
```

#### Content Type Middleware

```go
type ContentTypeMiddleware struct {
    defaultContentType string
    acceptHeader       string
}

func (m *ContentTypeMiddleware) ProcessRequest(ctx context.Context, req *http.Request) error {
    if req.Header.Get("Content-Type") == "" && req.Body != nil {
        req.Header.Set("Content-Type", m.defaultContentType)
    }

    if req.Header.Get("Accept") == "" {
        req.Header.Set("Accept", m.acceptHeader)
    }

    return nil
}
```

### Custom Middleware

```go
// Custom middleware for request correlation
type CorrelationMiddleware struct{}

func (m *CorrelationMiddleware) ProcessRequest(ctx context.Context, req *http.Request) error {
    correlationID := uuid.New().String()
    req.Header.Set("X-Correlation-ID", correlationID)

    // Store in context for logging
    ctx = context.WithValue(ctx, "correlation_id", correlationID)

    return nil
}

func (m *CorrelationMiddleware) ProcessResponse(ctx context.Context, resp *http.Response) error {
    // Log response with correlation ID
    if correlationID := ctx.Value("correlation_id"); correlationID != nil {
        log.WithField("correlation_id", correlationID).
            WithField("status", resp.StatusCode).
            Debug("API response received")
    }

    return nil
}
```

## Error Handling

### Error Types and Handling

```go
// Standard error types
type APIError struct {
    StatusCode int    `json:"status_code"`
    Message    string `json:"message"`
    Code       string `json:"code"`
    Details    interface{} `json:"details,omitempty"`
}

func (e *APIError) Error() string {
    return fmt.Sprintf("API error %d: %s", e.StatusCode, e.Message)
}

// Error handling in client
func (c *BackwardCompatClient) handleError(resp *http.Response) error {
    if resp.StatusCode >= 200 && resp.StatusCode < 300 {
        return nil
    }

    body, err := io.ReadAll(resp.Body)
    if err != nil {
        return fmt.Errorf("failed to read error response: %w", err)
    }

    // Try to parse structured error
    var apiError APIError
    if err := json.Unmarshal(body, &apiError); err == nil {
        apiError.StatusCode = resp.StatusCode
        return &apiError
    }

    // Fallback to generic error
    return &APIError{
        StatusCode: resp.StatusCode,
        Message:    string(body),
        Code:       resp.Status,
    }
}
```

### Error Configuration

```yaml
client:
  error_handling:
    # Retry on these status codes
    retry_status_codes: [429, 500, 502, 503, 504]

    # Custom error messages
    error_messages:
      400: "Bad request - check your input parameters"
      401: "Authentication failed - check your credentials"
      403: "Access denied - insufficient permissions"
      404: "Resource not found"
      429: "Rate limit exceeded - please slow down"
      500: "Internal server error - try again later"

    # Parse error details from response
    parse_error_details: true
    error_detail_paths:
      - "$.error.message"
      - "$.message"
      - "$.detail"
```

## Debugging and Logging

### Debug Configuration

```yaml
debug:
  enabled: false
  log_requests: true
  log_responses: true
  log_request_body: false # Can be large and contain sensitive data
  log_response_body: false # Can be large
  mask_sensitive_headers: true # Mask Authorization, API keys, etc.
  max_body_log_size: 1024 # Maximum bytes to log from body
```

### Debug Implementation

```go
type DebugMiddleware struct {
    config DebugConfig
    logger Logger
}

func (m *DebugMiddleware) ProcessRequest(ctx context.Context, req *http.Request) error {
    if !m.config.Enabled {
        return nil
    }

    fields := logrus.Fields{
        "method":  req.Method,
        "url":     req.URL.String(),
        "headers": m.maskHeaders(req.Header),
    }

    if m.config.LogRequestBody && req.Body != nil {
        body, err := m.readAndRestoreBody(req)
        if err == nil {
            fields["body"] = m.truncateBody(body)
        }
    }

    m.logger.WithFields(fields).Debug("HTTP Request")
    return nil
}

func (m *DebugMiddleware) maskHeaders(headers http.Header) http.Header {
    if !m.config.MaskSensitiveHeaders {
        return headers
    }

    masked := make(http.Header)
    sensitiveHeaders := map[string]bool{
        "authorization": true,
        "x-api-key":     true,
        "cookie":        true,
    }

    for key, values := range headers {
        if sensitiveHeaders[strings.ToLower(key)] {
            masked[key] = []string{"[MASKED]"}
        } else {
            masked[key] = values
        }
    }

    return masked
}
```

### Performance Logging

```go
type PerformanceMiddleware struct {
    logger Logger
}

func (m *PerformanceMiddleware) ProcessRequest(ctx context.Context, req *http.Request) error {
    start := time.Now()
    ctx = context.WithValue(ctx, "start_time", start)
    return nil
}

func (m *PerformanceMiddleware) ProcessResponse(ctx context.Context, resp *http.Response) error {
    if startTime := ctx.Value("start_time"); startTime != nil {
        duration := time.Since(startTime.(time.Time))

        m.logger.WithFields(logrus.Fields{
            "method":          resp.Request.Method,
            "url":             resp.Request.URL.String(),
            "status":          resp.StatusCode,
            "duration_ms":     duration.Milliseconds(),
            "content_length":  resp.ContentLength,
        }).Info("API request completed")

        // Log slow requests
        if duration > 5*time.Second {
            m.logger.WithField("duration", duration).Warn("Slow API request detected")
        }
    }

    return nil
}
```

## Performance Tuning

### Connection Pool Optimization

```yaml
client:
  # Optimize for high-throughput APIs
  max_idle_conns: 100
  max_idle_conns_per_host: 20
  max_conns_per_host: 50
  idle_conn_timeout: "60s"

  # Keep connections alive longer
  keep_alive: "30s"
  disable_keep_alives: false

  # Reduce handshake overhead
  tls_handshake_timeout: "5s"
  disable_compression: false # Enable compression to reduce bandwidth
```

### Memory Optimization

```go
// Pool for reusing HTTP requests
var requestPool = sync.Pool{
    New: func() interface{} {
        return &http.Request{}
    },
}

// Pool for reusing buffers
var bufferPool = sync.Pool{
    New: func() interface{} {
        return make([]byte, 4096)
    },
}

func (c *BackwardCompatClient) optimizedRequest(ctx context.Context, method, path string, body []byte) (*http.Response, error) {
    // Reuse request object
    req := requestPool.Get().(*http.Request)
    defer requestPool.Put(req)

    // Reset request
    *req = http.Request{
        Method: method,
        URL:    c.buildURL(path),
        Header: make(http.Header),
        Body:   io.NopCloser(bytes.NewReader(body)),
    }

    req = req.WithContext(ctx)

    return c.client.Do(req)
}
```

### Caching Configuration

```yaml
client:
  cache:
    enabled: true
    ttl: "5m" # Cache TTL for GET requests
    max_size: 100 # Maximum cached responses
    cache_strategies:
      GET: "cache" # Cache GET requests
      POST: "never" # Never cache POST requests
      PUT: "never"
      DELETE: "never"
```

### Rate Limiting

```yaml
client:
  rate_limit:
    requests_per_second: 10 # Overall rate limit
    burst: 20 # Burst capacity

    # Per-endpoint rate limits
    endpoints:
      "GET /users":
        requests_per_second: 50
        burst: 100
      "POST /users":
        requests_per_second: 5
        burst: 10
```

## Advanced Configuration

### Circuit Breaker

```yaml
client:
  circuit_breaker:
    enabled: true
    failure_threshold: 5 # Open circuit after 5 failures
    success_threshold: 3 # Close circuit after 3 successes
    timeout: "60s" # Time circuit stays open

    # What constitutes a failure
    failure_conditions:
      status_codes: [500, 502, 503, 504]
      timeouts: true
      connection_errors: true
```

### Health Checks

```yaml
client:
  health_check:
    enabled: true
    endpoint: "/health"
    interval: "30s"
    timeout: "5s"
    failure_threshold: 3

    # Actions on health check failure
    on_failure:
      - "log_warning"
      - "open_circuit_breaker"
      - "send_alert"
```

### Request/Response Transformation

```yaml
client:
  transformations:
    request:
      # Add common fields to all requests
      add_fields:
        client_version: "terraform-provider-myapi/1.0.0"
        timestamp: "{{now}}"

      # Remove fields from requests
      remove_fields: ["internal_id", "debug_info"]

    response:
      # Extract nested data
      data_path: "$.data"

      # Rename fields
      field_mappings:
        "id": "resource_id"
        "created_at": "creation_time"
```

## Troubleshooting

### Common Client Issues

#### 1. Connection Pool Exhaustion

**Symptoms:**

- "cannot assign requested address" errors
- High number of TIME_WAIT connections
- Slow response times

**Solutions:**

```yaml
client:
  max_idle_conns: 200 # Increase pool size
  max_idle_conns_per_host: 50
  idle_conn_timeout: "30s" # Shorter timeout to release connections faster
  disable_keep_alives: false # Keep connections alive
```

#### 2. TLS Handshake Timeouts

**Symptoms:**

- "TLS handshake timeout" errors
- Intermittent connection failures

**Solutions:**

```yaml
client:
  tls_handshake_timeout: "30s" # Increase timeout

  tls:
    min_version: "1.2" # Use modern TLS
    max_version: "1.3"
```

#### 3. Memory Leaks

**Symptoms:**

- Increasing memory usage over time
- Response body not being closed

**Solutions:**

```go
// Always close response bodies
resp, err := client.Get(ctx, "/users")
if err != nil {
    return err
}
defer resp.Body.Close()  // Important!

// Limit response body size
resp.Body = http.MaxBytesReader(nil, resp.Body, 10*1024*1024) // 10MB limit
```

#### 4. Authentication Issues

**Symptoms:**

- 401 Unauthorized errors
- Token refresh failures

**Debug Steps:**

```yaml
debug:
  enabled: true
  log_requests: true
  log_responses: true
  mask_sensitive_headers: false # Temporarily disable for debugging
```

#### 5. Rate Limiting

**Symptoms:**

- 429 Too Many Requests errors
- Intermittent failures during high load

**Solutions:**

```yaml
client:
  rate_limit:
    requests_per_second: 5 # Reduce rate
    burst: 10 # Allow small bursts

  retry:
    attempts: 5 # Increase retries
    backoff_multiplier: 3.0 # Longer backoff
    jitter: true # Add randomness
```

### Debugging Tools

#### Network Inspection

```bash
# Monitor HTTP traffic
export GODEBUG=http2debug=1

# Use netstat to check connections
netstat -an | grep :443 | grep ESTABLISHED | wc -l

# Monitor with tcpdump
tcpdump -i any -s 0 -w api-traffic.pcap host api.example.com
```

#### Client Metrics

```go
// Add metrics to client
type MetricsMiddleware struct {
    requestCount   metrics.Counter
    requestLatency metrics.Histogram
    errorCount     metrics.Counter
}

func (m *MetricsMiddleware) ProcessRequest(ctx context.Context, req *http.Request) error {
    m.requestCount.With("method", req.Method, "endpoint", req.URL.Path).Inc()
    ctx = context.WithValue(ctx, "start_time", time.Now())
    return nil
}

func (m *MetricsMiddleware) ProcessResponse(ctx context.Context, resp *http.Response) error {
    if startTime := ctx.Value("start_time"); startTime != nil {
        duration := time.Since(startTime.(time.Time))
        m.requestLatency.With("method", resp.Request.Method).Observe(duration.Seconds())
    }

    if resp.StatusCode >= 400 {
        m.errorCount.With("status", strconv.Itoa(resp.StatusCode)).Inc()
    }

    return nil
}
```

### Configuration Validation

```go
func ValidateClientConfig(config *ClientConfig) error {
    if config.MaxIdleConns <= 0 {
        return fmt.Errorf("max_idle_conns must be positive")
    }

    if config.MaxIdleConnsPerHost > config.MaxIdleConns {
        return fmt.Errorf("max_idle_conns_per_host cannot exceed max_idle_conns")
    }

    if config.Timeout <= 0 {
        return fmt.Errorf("timeout must be positive")
    }

    if config.Retry.Attempts < 0 {
        return fmt.Errorf("retry attempts cannot be negative")
    }

    return nil
}
```

---

This guide covers all aspects of configuring the API client in the Generic REST API Provider Scaffolding. Use these configurations to optimize the client for your specific API requirements and performance needs.
