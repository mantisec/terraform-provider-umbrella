package integration

import (
	"context"
	"fmt"
	"os"
	"runtime"
	"sync"
	"testing"
	"time"

	"terraform-provider-umbrella/internal/provider"
)

// TestPerformanceAndLoad tests comprehensive performance and load scenarios
func TestPerformanceAndLoad(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping performance test in short mode")
	}

	ctx := context.Background()

	t.Run("configuration_loading_performance", func(t *testing.T) {
		testConfigurationLoadingPerformance(t, ctx)
	})

	t.Run("provider_initialization_performance", func(t *testing.T) {
		testProviderInitializationPerformance(t, ctx)
	})

	t.Run("memory_usage_analysis", func(t *testing.T) {
		testMemoryUsageAnalysis(t, ctx)
	})

	t.Run("concurrent_operations_performance", func(t *testing.T) {
		testConcurrentOperationsPerformance(t, ctx)
	})

	t.Run("enhanced_vs_legacy_performance", func(t *testing.T) {
		testEnhancedVsLegacyPerformance(t, ctx)
	})

	t.Run("authentication_manager_performance", func(t *testing.T) {
		testAuthenticationManagerPerformance(t, ctx)
	})

	t.Run("resource_discovery_performance", func(t *testing.T) {
		testResourceDiscoveryPerformance(t, ctx)
	})

	t.Run("schema_generation_performance", func(t *testing.T) {
		testSchemaGenerationPerformance(t, ctx)
	})

	t.Run("high_concurrency_load_test", func(t *testing.T) {
		testHighConcurrencyLoad(t, ctx)
	})

	t.Run("stress_test_scenarios", func(t *testing.T) {
		testStressTestScenarios(t, ctx)
	})
}

// PerformanceMetrics holds performance measurement data
type PerformanceMetrics struct {
	OperationName    string
	TotalTime        time.Duration
	AverageTime      time.Duration
	MinTime          time.Duration
	MaxTime          time.Duration
	OperationCount   int
	ErrorCount       int
	MemoryBefore     runtime.MemStats
	MemoryAfter      runtime.MemStats
	MemoryAllocated  uint64
	GoroutinesBefore int
	GoroutinesAfter  int
}

// BenchmarkRunner provides utilities for running performance benchmarks
type BenchmarkRunner struct {
	measurements []time.Duration
	errors       []error
	memBefore    runtime.MemStats
	memAfter     runtime.MemStats
	goroutines   int
}

func NewBenchmarkRunner() *BenchmarkRunner {
	runner := &BenchmarkRunner{
		measurements: make([]time.Duration, 0),
		errors:       make([]error, 0),
	}

	// Capture initial state
	runtime.ReadMemStats(&runner.memBefore)
	runner.goroutines = runtime.NumGoroutine()

	return runner
}

func (br *BenchmarkRunner) RunOperation(operation func() error) {
	start := time.Now()
	err := operation()
	duration := time.Since(start)

	br.measurements = append(br.measurements, duration)
	if err != nil {
		br.errors = append(br.errors, err)
	}
}

func (br *BenchmarkRunner) GetMetrics(operationName string) PerformanceMetrics {
	runtime.ReadMemStats(&br.memAfter)

	metrics := PerformanceMetrics{
		OperationName:    operationName,
		OperationCount:   len(br.measurements),
		ErrorCount:       len(br.errors),
		MemoryBefore:     br.memBefore,
		MemoryAfter:      br.memAfter,
		MemoryAllocated:  br.memAfter.TotalAlloc - br.memBefore.TotalAlloc,
		GoroutinesBefore: br.goroutines,
		GoroutinesAfter:  runtime.NumGoroutine(),
	}

	if len(br.measurements) > 0 {
		var total time.Duration
		metrics.MinTime = br.measurements[0]
		metrics.MaxTime = br.measurements[0]

		for _, duration := range br.measurements {
			total += duration
			if duration < metrics.MinTime {
				metrics.MinTime = duration
			}
			if duration > metrics.MaxTime {
				metrics.MaxTime = duration
			}
		}

		metrics.TotalTime = total
		metrics.AverageTime = total / time.Duration(len(br.measurements))
	}

	return metrics
}

// testConfigurationLoadingPerformance tests performance of configuration loading
func testConfigurationLoadingPerformance(t *testing.T, ctx context.Context) {
	// Test case 1: Simple configuration loading performance
	simpleConfig := `
provider:
  metadata:
    name: "performance-simple-test"
    version: "1.0.0"

  apis:
    primary:
      base_url: "https://api.test.com"
      timeout: 30s

  provider_schema:
    attributes:
      api_key:
        type: string
        required: true
        sensitive: true
      api_secret:
        type: string
        required: true
        sensitive: true
`

	simpleConfigFile := createTempConfigFromString(t, simpleConfig)
	defer os.Remove(simpleConfigFile)

	runner := NewBenchmarkRunner()
	iterations := 100

	for i := 0; i < iterations; i++ {
		runner.RunOperation(func() error {
			_, err := provider.LoadEnhancedProviderConfig(simpleConfigFile)
			return err
		})
	}

	metrics := runner.GetMetrics("Simple Configuration Loading")
	logPerformanceMetrics(t, metrics)

	// Performance assertions
	if metrics.AverageTime > 50*time.Millisecond {
		t.Errorf("Simple config loading too slow: %v (expected < 50ms)", metrics.AverageTime)
	}

	if metrics.ErrorCount > 0 {
		t.Errorf("Errors during simple config loading: %d", metrics.ErrorCount)
	}

	// Test case 2: Complex configuration loading performance
	complexConfig := `
provider:
  metadata:
    name: "performance-complex-test"
    version: "1.0.0"
    description: "Complex configuration for performance testing"

  apis:
    primary:
      base_url: "https://api1.test.com"
      timeout: 30s
      max_retries: 3
      retry_delay: 1s
    secondary:
      base_url: "https://api2.test.com"
      timeout: 45s
      max_retries: 5
      retry_delay: 2s
    tertiary:
      base_url: "https://api3.test.com"
      timeout: 60s

  authentication:
    providers:
      oauth2_primary:
        type: oauth2_client_credentials
        api_ref: primary
        config:
          token_url: "/auth/v2/token"
          scopes: ["read", "write", "admin"]
          timeout: 10s
          refresh_buffer: 300s

      oauth2_secondary:
        type: oauth2_client_credentials
        api_ref: secondary
        config:
          token_url: "/oauth/token"
          scopes: ["read", "write"]
          timeout: 15s
          refresh_buffer: 600s

      api_key_tertiary:
        type: api_key
        api_ref: tertiary
        config:
          header_name: "X-API-Key"
          value_prefix: "Bearer"

    defaults:
      primary: oauth2_primary
      secondary: oauth2_secondary
      tertiary: api_key_tertiary

  provider_schema:
    attributes:
      api_key:
        type: string
        required: true
        sensitive: true
        description: "OAuth2 Client ID for primary API"
        validation:
          min_length: 10
          max_length: 100
      api_secret:
        type: string
        required: true
        sensitive: true
        description: "OAuth2 Client Secret for primary API"
        validation:
          min_length: 20
          max_length: 200
      secondary_api_key:
        type: string
        optional: true
        sensitive: true
        description: "OAuth2 Client ID for secondary API"
        default: "${SECONDARY_API_KEY:-}"
      secondary_api_secret:
        type: string
        optional: true
        sensitive: true
        description: "OAuth2 Client Secret for secondary API"
        default: "${SECONDARY_API_SECRET:-}"
      tertiary_api_key:
        type: string
        optional: true
        sensitive: true
        description: "API Key for tertiary API"
        default: "${TERTIARY_API_KEY:-}"
      base_url_override:
        type: string
        optional: true
        description: "Override for primary API base URL"
        default: "${PRIMARY_BASE_URL:-https://api1.test.com}"
      enable_retries:
        type: bool
        optional: true
        description: "Enable automatic retries"
        default: true
      max_concurrent_requests:
        type: number
        optional: true
        description: "Maximum concurrent API requests"
        default: 10
        validation:
          min: 1
          max: 100

  resources:
    discovery:
      method: explicit
      resources:
        - name: test_resource_1
          type: umbrella_resource
        - name: test_resource_2
          type: umbrella_resource
        - name: test_resource_3
          type: umbrella_resource

  middleware:
    request:
      - type: logging
        config:
          level: info
      - type: retry
        config:
          max_attempts: 3
          backoff: exponential
    response:
      - type: logging
        config:
          level: debug
      - type: metrics
        config:
          enabled: true

  extensions:
    field_transformers:
      - name: date_transformer
        type: date_format
        config:
          input_format: "2006-01-02"
          output_format: "02/01/2006"

    validators:
      - name: url_validator
        type: url_format
        config:
          allowed_schemes: ["https", "http"]
          require_tld: true
`

	complexConfigFile := createTempConfigFromString(t, complexConfig)
	defer os.Remove(complexConfigFile)

	complexRunner := NewBenchmarkRunner()

	for i := 0; i < 50; i++ { // Fewer iterations for complex config
		complexRunner.RunOperation(func() error {
			_, err := provider.LoadEnhancedProviderConfig(complexConfigFile)
			return err
		})
	}

	complexMetrics := complexRunner.GetMetrics("Complex Configuration Loading")
	logPerformanceMetrics(t, complexMetrics)

	// Performance assertions for complex config
	if complexMetrics.AverageTime > 200*time.Millisecond {
		t.Errorf("Complex config loading too slow: %v (expected < 200ms)", complexMetrics.AverageTime)
	}

	if complexMetrics.ErrorCount > 0 {
		t.Errorf("Errors during complex config loading: %d", complexMetrics.ErrorCount)
	}

	// Test case 3: Configuration loading with environment variable resolution
	os.Setenv("PERF_TEST_URL", "https://env.test.com")
	os.Setenv("PERF_TEST_KEY", "env-test-key-123")
	defer func() {
		os.Unsetenv("PERF_TEST_URL")
		os.Unsetenv("PERF_TEST_KEY")
	}()

	envConfig := `
provider:
  metadata:
    name: "performance-env-test"
    version: "1.0.0"

  apis:
    primary:
      base_url: "${PERF_TEST_URL}"
      timeout: 30s

  provider_schema:
    attributes:
      api_key:
        type: string
        required: true
        default: "${PERF_TEST_KEY}"
      computed_field:
        type: string
        optional: true
        default: "${PERF_TEST_KEY}-computed-${PERF_TEST_URL}"
`

	envConfigFile := createTempConfigFromString(t, envConfig)
	defer os.Remove(envConfigFile)

	envRunner := NewBenchmarkRunner()

	for i := 0; i < 100; i++ {
		envRunner.RunOperation(func() error {
			_, err := provider.LoadEnhancedProviderConfig(envConfigFile)
			return err
		})
	}

	envMetrics := envRunner.GetMetrics("Environment Variable Resolution")
	logPerformanceMetrics(t, envMetrics)

	// Environment variable resolution should not significantly impact performance
	if envMetrics.AverageTime > 100*time.Millisecond {
		t.Errorf("Env var resolution too slow: %v (expected < 100ms)", envMetrics.AverageTime)
	}

	// Compare performance impact
	if envMetrics.AverageTime > metrics.AverageTime*2 {
		t.Errorf("Environment variable resolution adds too much overhead: %v vs %v",
			envMetrics.AverageTime, metrics.AverageTime)
	}
}

// testProviderInitializationPerformance tests performance of provider creation
func testProviderInitializationPerformance(t *testing.T, ctx context.Context) {
	// Test case 1: Simple provider initialization
	simpleConfig := `
provider:
  metadata:
    name: "provider-init-simple"
    version: "1.0.0"

  apis:
    primary:
      base_url: "https://api.test.com"
      timeout: 30s

  provider_schema:
    attributes:
      api_key:
        type: string
        required: true
`

	simpleConfigFile := createTempConfigFromString(t, simpleConfig)
	defer os.Remove(simpleConfigFile)

	config, err := provider.LoadEnhancedProviderConfig(simpleConfigFile)
	if err != nil {
		t.Fatalf("Failed to load config: %v", err)
	}

	runner := NewBenchmarkRunner()
	iterations := 50

	for i := 0; i < iterations; i++ {
		runner.RunOperation(func() error {
			providerData := newMockProviderData(map[string]interface{}{
				"api_key": fmt.Sprintf("test-key-%d", i),
			})

			_, err := provider.NewWithEnhancedConfig(config, providerData)
			return err
		})
	}

	metrics := runner.GetMetrics("Simple Provider Initialization")
	logPerformanceMetrics(t, metrics)

	// Performance assertions
	if metrics.AverageTime > 100*time.Millisecond {
		t.Errorf("Simple provider init too slow: %v (expected < 100ms)", metrics.AverageTime)
	}

	// Test case 2: Multi-API provider initialization
	multiAPIConfig := `
provider:
  metadata:
    name: "provider-init-multi-api"
    version: "1.0.0"

  apis:
    primary:
      base_url: "https://api1.test.com"
      timeout: 30s
    secondary:
      base_url: "https://api2.test.com"
      timeout: 30s
    tertiary:
      base_url: "https://api3.test.com"
      timeout: 30s

  authentication:
    providers:
      oauth2_primary:
        type: oauth2_client_credentials
        api_ref: primary
        config:
          token_url: "/oauth/token"
          scopes: ["read", "write"]

      oauth2_secondary:
        type: oauth2_client_credentials
        api_ref: secondary
        config:
          token_url: "/oauth/token"
          scopes: ["read", "write"]

      api_key_tertiary:
        type: api_key
        api_ref: tertiary
        config:
          header_name: "X-API-Key"
          value_prefix: "Bearer"

    defaults:
      primary: oauth2_primary
      secondary: oauth2_secondary
      tertiary: api_key_tertiary

  provider_schema:
    attributes:
      api_key:
        type: string
        required: true
      api_secret:
        type: string
        required: true
      secondary_key:
        type: string
        optional: true
      tertiary_key:
        type: string
        optional: true
`

	multiAPIConfigFile := createTempConfigFromString(t, multiAPIConfig)
	defer os.Remove(multiAPIConfigFile)

	multiConfig, err := provider.LoadEnhancedProviderConfig(multiAPIConfigFile)
	if err != nil {
		t.Fatalf("Failed to load multi-API config: %v", err)
	}

	multiRunner := NewBenchmarkRunner()

	for i := 0; i < 30; i++ {
		multiRunner.RunOperation(func() error {
			providerData := newMockProviderData(map[string]interface{}{
				"api_key":       fmt.Sprintf("primary-key-%d", i),
				"api_secret":    fmt.Sprintf("primary-secret-%d", i),
				"secondary_key": fmt.Sprintf("secondary-key-%d", i),
				"tertiary_key":  fmt.Sprintf("tertiary-key-%d", i),
			})

			_, err := provider.NewWithEnhancedConfig(multiConfig, providerData)
			return err
		})
	}

	multiMetrics := multiRunner.GetMetrics("Multi-API Provider Initialization")
	logPerformanceMetrics(t, multiMetrics)

	// Multi-API initialization should scale reasonably
	if multiMetrics.AverageTime > 300*time.Millisecond {
		t.Errorf("Multi-API provider init too slow: %v (expected < 300ms)", multiMetrics.AverageTime)
	}

	// Test case 3: Provider initialization with resource discovery
	resourceDiscoveryConfig := `
provider:
  metadata:
    name: "provider-init-resources"
    version: "1.0.0"

  apis:
    primary:
      base_url: "https://api.test.com"
      timeout: 30s

  resources:
    discovery:
      method: explicit
      resources:
        - name: resource_1
          type: umbrella_resource
        - name: resource_2
          type: umbrella_resource
        - name: resource_3
          type: umbrella_resource
        - name: resource_4
          type: umbrella_resource
        - name: resource_5
          type: umbrella_resource

  provider_schema:
    attributes:
      api_key:
        type: string
        required: true
`

	resourceConfigFile := createTempConfigFromString(t, resourceDiscoveryConfig)
	defer os.Remove(resourceConfigFile)

	resourceConfig, err := provider.LoadEnhancedProviderConfig(resourceConfigFile)
	if err != nil {
		t.Fatalf("Failed to load resource config: %v", err)
	}

	resourceRunner := NewBenchmarkRunner()

	for i := 0; i < 20; i++ {
		resourceRunner.RunOperation(func() error {
			providerData := newMockProviderData(map[string]interface{}{
				"api_key": fmt.Sprintf("resource-key-%d", i),
			})

			_, err := provider.NewWithEnhancedConfig(resourceConfig, providerData)
			return err
		})
	}

	resourceMetrics := resourceRunner.GetMetrics("Provider with Resource Discovery")
	logPerformanceMetrics(t, resourceMetrics)

	// Resource discovery should not add significant overhead
	if resourceMetrics.AverageTime > 200*time.Millisecond {
		t.Errorf("Provider init with resources too slow: %v (expected < 200ms)", resourceMetrics.AverageTime)
	}
}

// testMemoryUsageAnalysis analyzes memory usage patterns
func testMemoryUsageAnalysis(t *testing.T, ctx context.Context) {
	// Force garbage collection before testing
	runtime.GC()
	runtime.GC() // Call twice to ensure clean state

	var memBefore, memAfter runtime.MemStats
	runtime.ReadMemStats(&memBefore)

	// Test case 1: Memory usage of multiple provider instances
	config := `
provider:
  metadata:
    name: "memory-test"
    version: "1.0.0"

  apis:
    primary:
      base_url: "https://api.test.com"
      timeout: 30s

  provider_schema:
    attributes:
      api_key:
        type: string
        required: true
      api_secret:
        type: string
        required: true
`

	configFile := createTempConfigFromString(t, config)
	defer os.Remove(configFile)

	loadedConfig, err := provider.LoadEnhancedProviderConfig(configFile)
	if err != nil {
		t.Fatalf("Failed to load config: %v", err)
	}

	// Create multiple provider instances
	numProviders := 10
	providers := make([]interface{}, numProviders)

	for i := 0; i < numProviders; i++ {
		providerData := newMockProviderData(map[string]interface{}{
			"api_key":    fmt.Sprintf("key-%d", i),
			"api_secret": fmt.Sprintf("secret-%d", i),
		})

		provider_, err := provider.NewWithEnhancedConfig(loadedConfig, providerData)
		if err != nil {
			t.Fatalf("Failed to create provider %d: %v", i, err)
		}
		providers[i] = provider_
	}

	runtime.ReadMemStats(&memAfter)

	memoryUsed := memAfter.Alloc - memBefore.Alloc
	memoryPerProvider := memoryUsed / uint64(numProviders)

	t.Logf("Memory usage analysis:")
	t.Logf("  Total memory used: %d bytes (%.2f MB)", memoryUsed, float64(memoryUsed)/(1024*1024))
	t.Logf("  Memory per provider: %d bytes (%.2f KB)", memoryPerProvider, float64(memoryPerProvider)/1024)
	t.Logf("  Heap objects before: %d", memBefore.HeapObjects)
	t.Logf("  Heap objects after: %d", memAfter.HeapObjects)
	t.Logf("  GC cycles: %d", memAfter.NumGC-memBefore.NumGC)

	// Memory usage should be reasonable
	maxMemoryPerProvider := uint64(1024 * 1024) // 1MB per provider
	if memoryPerProvider > maxMemoryPerProvider {
		t.Errorf("Memory usage per provider too high: %d bytes (expected < %d bytes)",
			memoryPerProvider, maxMemoryPerProvider)
	}

	// Test case 2: Memory usage of authentication managers
	runtime.ReadMemStats(&memBefore)

	authConfig := `
provider:
  metadata:
    name: "auth-memory-test"
    version: "1.0.0"

  apis:
    primary:
      base_url: "https://api.test.com"
      timeout: 30s

  authentication:
    providers:
      oauth2_test:
        type: oauth2_client_credentials
        api_ref: primary
        config:
          token_url: "/oauth/token"
          scopes: ["read", "write"]

    defaults:
      primary: oauth2_test

  provider_schema:
    attributes:
      api_key:
        type: string
        required: true
      api_secret:
        type: string
        required: true
`

	authConfigFile := createTempConfigFromString(t, authConfig)
	defer os.Remove(authConfigFile)

	authLoadedConfig, err := provider.LoadEnhancedProviderConfig(authConfigFile)
	if err != nil {
		t.Fatalf("Failed to load auth config: %v", err)
	}

	// Create multiple authentication managers
	numAuthManagers := 5
	authManagers := make([]*provider.AuthenticationManager, numAuthManagers)

	for i := 0; i < numAuthManagers; i++ {
		providerData := newMockProviderData(map[string]interface{}{
			"api_key":    fmt.Sprintf("auth-key-%d", i),
			"api_secret": fmt.Sprintf("auth-secret-%d", i),
		})

		authMgr := provider.NewAuthenticationManager(&authLoadedConfig.Authentication, providerData)
		authManagers[i] = authMgr
	}

	runtime.ReadMemStats(&memAfter)

	authMemoryUsed := memAfter.Alloc - memBefore.Alloc
	authMemoryPerManager := authMemoryUsed / uint64(numAuthManagers)

	t.Logf("Authentication manager memory usage:")
	t.Logf("  Total memory used: %d bytes (%.2f KB)", authMemoryUsed, float64(authMemoryUsed)/1024)
	t.Logf("  Memory per auth manager: %d bytes", authMemoryPerManager)

	// Clean up auth managers
	for _, mgr := range authManagers {
		mgr.Close()
	}

	// Memory usage should be reasonable for auth managers
	maxAuthMemoryPerManager := uint64(512 * 1024) // 512KB per auth manager
	if authMemoryPerManager > maxAuthMemoryPerManager {
		t.Errorf("Auth manager memory usage too high: %d bytes (expected < %d bytes)",
			authMemoryPerManager, maxAuthMemoryPerManager)
	}

	// Test case 3: Memory leak detection
	runtime.GC()
	runtime.GC()

	var memBeforeLeak, memAfterLeak runtime.MemStats
	runtime.ReadMemStats(&memBeforeLeak)

	// Create and destroy providers in a loop to check for leaks
	for i := 0; i < 50; i++ {
		providerData := newMockProviderData(map[string]interface{}{
			"api_key":    fmt.Sprintf("leak-test-key-%d", i),
			"api_secret": fmt.Sprintf("leak-test-secret-%d", i),
		})

		provider_, err := provider.NewWithEnhancedConfig(loadedConfig, providerData)
		if err != nil {
			t.Fatalf("Failed to create provider for leak test %d: %v", i, err)
		}

		// Use the provider briefly
		_ = provider_.Resources(ctx)

		// Provider should be garbage collected when it goes out of scope
		provider_ = nil

		if i%10 == 0 {
			runtime.GC()
		}
	}

	runtime.GC()
	runtime.GC()
	runtime.ReadMemStats(&memAfterLeak)

	memoryLeaked := int64(memAfterLeak.Alloc) - int64(memBeforeLeak.Alloc)

	t.Logf("Memory leak detection:")
	t.Logf("  Memory before: %d bytes", memBeforeLeak.Alloc)
	t.Logf("  Memory after: %d bytes", memAfterLeak.Alloc)
	t.Logf("  Memory difference: %d bytes", memoryLeaked)

	// Allow some memory growth, but significant leaks should be detected
	maxAllowedLeak := int64(1024 * 1024) // 1MB
	if memoryLeaked > maxAllowedLeak {
		t.Errorf("Potential memory leak detected: %d bytes retained", memoryLeaked)
	}
}

// testConcurrentOperationsPerformance tests performance under concurrent load
func testConcurrentOperationsPerformance(t *testing.T, ctx context.Context) {
	config := `
provider:
  metadata:
    name: "concurrent-test"
    version: "1.0.0"

  apis:
    primary:
      base_url: "https://api.test.com"
      timeout: 30s

  provider_schema:
    attributes:
      api_key:
        type: string
        required: true
`

	configFile := createTempConfigFromString(t, config)
	defer os.Remove(configFile)

	loadedConfig, err := provider.LoadEnhancedProviderConfig(configFile)
	if err != nil {
		t.Fatalf("Failed to load config: %v", err)
	}

	// Test case 1: Concurrent provider creation
	concurrencyLevels := []int{1, 5, 10, 20}

	for _, concurrency := range concurrencyLevels {
		t.Run(fmt.Sprintf("concurrent_provider_creation_%d", concurrency), func(t *testing.T) {
			var wg sync.WaitGroup
			start := time.Now()
			results := make(chan error, concurrency)

			for i := 0; i < concurrency; i++ {
				wg.Add(1)
				go func(id int) {
					defer wg.Done()

					providerData := newMockProviderData(map[string]interface{}{
						"api_key": fmt.Sprintf("concurrent-key-%d", id),
					})

					_, err := provider.NewWithEnhancedConfig(loadedConfig, providerData)
					results <- err
				}(i)
			}

			wg.Wait()
			close(results)

			duration := time.Since(start)

			errorCount := 0
			for err := range results {
				if err != nil {
					errorCount++
				}
			}

			avgTimePerProvider := duration / time.Duration(concurrency)

			t.Logf("Concurrent provider creation (concurrency=%d):", concurrency)
			t.Logf("  Total time: %v", duration)
			t.Logf("  Average time per provider: %v", avgTimePerProvider)
			t.Logf("  Errors: %d/%d", errorCount, concurrency)
			t.Logf("  Providers per second: %.2f", float64(concurrency)/duration.Seconds())

			if errorCount > concurrency/10 { // Allow up to 10% errors
				t.Errorf("Too many errors in concurrent provider creation: %d/%d", errorCount, concurrency)
			}

			// Performance should not degrade significantly with concurrency
			maxTimePerProvider := 500 * time.Millisecond
			if avgTimePerProvider > maxTimePerProvider {
				t.Errorf("Concurrent provider creation too slow: %v (expected < %v)", avgTimePerProvider, maxTimePerProvider)
			}
		})
	}

	// Test case 2: Concurrent configuration loading
	t.Run("concurrent_config_loading", func(t *testing.T) {
		concurrency := 20
		iterations := 5

		var wg sync.WaitGroup
		start := time.Now()
		results := make(chan error, concurrency*iterations)

		for i := 0; i < concurrency; i++ {
			wg.Add(1)
			go func(id int) {
				defer wg.Done()

				for j := 0; j < iterations; j++ {
					_, err := provider.LoadEnhancedProviderConfig(configFile)
					results <- err
				}
			}(i)
		}

		wg.Wait()
		close(results)

		duration := time.Since(start)
		totalOperations := concurrency * iterations

		errorCount := 0
		for err := range results {
			if err != nil {
				errorCount++
			}
		}

		avgTimePerLoad := duration / time.Duration(totalOperations)

		t.Logf("Concurrent config loading:")
		t.Logf("  Total operations: %d", totalOperations)
		t.Logf("  Total time: %v", duration)
		t.Logf("  Average time per load: %v", avgTimePerLoad)
		t.Logf("  Errors: %d/%d", errorCount, totalOperations)
		t.Logf("  Loads per second: %.2f", float64(totalOperations)/duration.Seconds())

		if errorCount > 0 {
			t.Errorf("Errors in concurrent config loading: %d/%d", errorCount, totalOperations)
		}

		if avgTimePerLoad > 100*time.Millisecond {
			t.Errorf("Concurrent config loading too slow: %v", avgTimePerLoad)
		}
	})
}

// testEnhancedVsLegacyPerformance compares enhanced vs legacy performance
func testEnhancedVsLegacyPerformance(t *testing.T, ctx context.Context) {
	// Create comparable legacy and enhanced configurations
	legacyConfig := &provider.ProviderConfig{
		Name:        "legacy-perf-test",
		Version:     "1.0.0",
		BaseURL:     "https://api.test.com",
		Timeout:     "30s",
		AuthType:    "oauth2_client_credentials",
	}

	enhancedConfigYAML := `
provider:
  metadata:
    name: "enhanced-perf-test"
    version: "1.0.0"

  apis:
    primary:
      base_url: "https://api.test.com"
      timeout: 30s

  authentication:
    providers:
      oauth2_primary:
        type: oauth2_client_credentials
        api_ref: primary
        config:
          token_url: "/oauth/token"
          scopes: ["read", "write"]

    defaults:
      primary: oauth2_primary

  provider_schema:
    attributes:
      api_key:
        type: string
        required: true
      api_secret:
        type: string
        required: true
`

	enhancedConfigFile := createTempConfigFromString(t, enhancedConfigYAML)
	defer os.Remove(enhancedConfigFile)

	enhancedConfig, err := provider.LoadEnhancedProviderConfig(enhancedConfigFile)
	if err != nil {
		t.Fatalf("Failed to load enhanced config: %v", err)
	}

	iterations := 50

	// Test legacy provider creation performance
	legacyRunner := NewBenchmarkRunner()
	for i := 0; i < iterations; i++ {
		legacyRunner.RunOperation(func() error {
			_, err := provider.NewWithConfig(legacyConfig)
			return err
		})
	}
	legacyMetrics := legacyRunner.GetMetrics("Legacy Provider Creation")

	// Test enhanced provider creation performance
	enhancedRunner := NewBenchmarkRunner()
	for i := 0; i < iterations; i++ {
		enhancedRunner.RunOperation(func() error {
			providerData := newMockProviderData(map[string]interface{}{
				"api_key":    fmt.Sprintf("enhanced-key-%d", i),
				"api_secret": fmt.Sprintf("enhanced-secret-%d", i),
			})

			_, err := provider.NewWithEnhancedConfig(enhancedConfig, providerData)
			return err
		})
	}
	enhancedMetrics := enhancedRunner.GetMetrics("Enhanced Provider Creation")

	// Log comparison
	t.Logf("Performance Comparison:")
	t.Logf("  Legacy average time: %v", legacyMetrics.AverageTime)
	t.Logf("  Enhanced average time: %v", enhancedMetrics.AverageTime)
	t.Logf("  Performance ratio: %.2fx", float64(enhancedMetrics.AverageTime)/float64(legacyMetrics.AverageTime))
	t.Logf("  Legacy memory allocated: %d bytes", legacyMetrics.MemoryAllocated)
	t.Logf("  Enhanced memory allocated: %d bytes", enhancedMetrics.MemoryAllocated)

	// Enhanced framework should not be significantly slower than legacy
	maxSlowdownRatio := 3.0 // Allow up to 3x slower
	actualRatio := float64(enhancedMetrics.AverageTime) / float64(legacyMetrics.AverageTime)

	if actualRatio > maxSlowdownRatio {
		t.Errorf("Enhanced framework too slow compared to legacy: %.2fx (expected < %.2fx)", actualRatio, maxSlowdownRatio)
	}

	// Memory usage should be reasonable
	maxMemoryRatio := 5.0 // Allow up to 5x more memory
	memoryRatio := float64(enhancedMetrics.MemoryAllocated) / float64(legacyMetrics.MemoryAllocated)

	if memoryRatio > maxMemoryRatio {
		t.Errorf("Enhanced framework uses too much memory: %.2fx (expected < %.2fx)", memoryRatio, maxMemoryRatio)
	}

	t.Logf("Enhanced vs Legacy performance validation passed")
}

// Helper functions

func createTempConfigFromString(t *testing.T, configContent string) string {
	tempFile, err := os.CreateTemp("", "perf-test-config-*.yaml")
	if err != nil {
		t.Fatalf("Failed to create temp config file: %v", err)
	}

	_, err = tempFile.WriteString(configContent)
	if err != nil {
		t.Fatalf("Failed to write temp config: %v", err)
	}

	tempFile.Close()
	return tempFile.Name()
}

func newMockProviderData(data map[string]interface{}) provider.ProviderData {
	return &mockProviderData{data: data}
}

type mockProviderData struct {
	data map[string]interface{}
}

func (m *mockProviderData) Get(key string) interface{} {
	return m.data[key]
}

func (m *mockProviderData) GetString(key string) string {
	if val, ok := m.data[key].(string); ok {
		return val
	}
	return ""
}

func (m *mockProviderData) GetBool(key string) bool {
	if val, ok := m.data[key].(bool); ok {
		return val
	}
	return false
}

func (m *mockProviderData) GetInt(key string) int {
	if val, ok := m.data[key].(int); ok {
		return val
	}
	return 0
}

func (m *mockProviderData) Has(key string) bool {
	_, exists := m.data[key]
	return exists
}

func (m *mockProviderData) Set(key string, value interface{}) {
	if m.data == nil {

		m.data = make(map[string]interface{})
	}
	m.data[key] = value
}

func (m *mockProviderData) Keys() []string {
	keys := make([]string, 0, len(m.data))
	for key := range m.data {
		keys = append(keys, key)
	}
	return keys
}

func logPerformanceMetrics(t *testing.T, metrics PerformanceMetrics) {
	t.Logf("Performance metrics for %s:", metrics.OperationName)
	t.Logf("  Operations: %d (errors: %d)", metrics.OperationCount, metrics.ErrorCount)
	t.Logf("  Total time: %v", metrics.TotalTime)
	t.Logf("  Average time: %v", metrics.AverageTime)
	t.Logf("  Min time: %v", metrics.MinTime)
	t.Logf("  Max time: %v", metrics.MaxTime)
	t.Logf("  Memory allocated: %d bytes (%.2f KB)", metrics.MemoryAllocated, float64(metrics.MemoryAllocated)/1024)
	t.Logf("  Goroutines: %d -> %d (diff: %d)", metrics.GoroutinesBefore, metrics.GoroutinesAfter, metrics.GoroutinesAfter-metrics.GoroutinesBefore)
}

// testAuthenticationManagerPerformance tests authentication manager performance
func testAuthenticationManagerPerformance(t *testing.T, ctx context.Context) {
	// Test case 1: OAuth2 authentication manager performance
	oauth2Config := `
provider:
  metadata:
    name: "auth-mgr-oauth2-test"
    version: "1.0.0"

  apis:
    primary:
      base_url: "https://httpbin.org"
      timeout: 30s

  authentication:
    providers:
      oauth2_perf:
        type: oauth2_client_credentials
        api_ref: primary
        config:
          token_url: "/anything"  # httpbin.org accepts any request
          scopes: ["read", "write"]
          timeout: 5s

    defaults:
      primary: oauth2_perf

  provider_schema:
    attributes:
      api_key:
        type: string
        required: true
      api_secret:
        type: string
        required: true
`

	oauth2ConfigFile := createTempConfigFromString(t, oauth2Config)
	defer os.Remove(oauth2ConfigFile)

	config, err := provider.LoadEnhancedProviderConfig(oauth2ConfigFile)
	if err != nil {
		t.Fatalf("Failed to load OAuth2 config: %v", err)
	}

	runner := NewBenchmarkRunner()
	iterations := 20

	for i := 0; i < iterations; i++ {
		runner.RunOperation(func() error {
			providerData := newMockProviderData(map[string]interface{}{
				"api_key":    fmt.Sprintf("oauth2-key-%d", i),
				"api_secret": fmt.Sprintf("oauth2-secret-%d", i),
			})

			authMgr := provider.NewAuthenticationManager(&config.Authentication, providerData)
			defer authMgr.Close()

			// Initialize with short timeout to avoid long waits
			initCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
			defer cancel()

			err := authMgr.Initialize(initCtx)
			// We expect some failures due to test environment
			return nil // Don't fail on auth errors for performance testing
		})
	}

	metrics := runner.GetMetrics("OAuth2 Authentication Manager")
	logPerformanceMetrics(t, metrics)

	if metrics.AverageTime > 2500*time.Millisecond {
		t.Errorf("OAuth2 auth manager too slow: %v (expected < 2500ms)", metrics.AverageTime)
	}

	// Test case 2: API Key authentication manager performance
	apiKeyConfig := `
provider:
  metadata:
    name: "auth-mgr-apikey-test"
    version: "1.0.0"

  apis:
    primary:
      base_url: "https://api.test.com"
      timeout: 30s

  authentication:
    providers:
      apikey_perf:
        type: api_key
        api_ref: primary
        config:
          header_name: "X-API-Key"
          value_prefix: "Bearer"

    defaults:
      primary: apikey_perf

  provider_schema:
    attributes:
      api_key:
        type: string
        required: true
`

	apiKeyConfigFile := createTempConfigFromString(t, apiKeyConfig)
	defer os.Remove(apiKeyConfigFile)

	apiKeyLoadedConfig, err := provider.LoadEnhancedProviderConfig(apiKeyConfigFile)
	if err != nil {
		t.Fatalf("Failed to load API key config: %v", err)
	}

	apiKeyRunner := NewBenchmarkRunner()

	for i := 0; i < 50; i++ {
		apiKeyRunner.RunOperation(func() error {
			providerData := newMockProviderData(map[string]interface{}{
				"api_key": fmt.Sprintf("apikey-%d", i),
			})

			authMgr := provider.NewAuthenticationManager(&apiKeyLoadedConfig.Authentication, providerData)
			defer authMgr.Close()

			err := authMgr.Initialize(ctx)
			return err
		})
	}

	apiKeyMetrics := apiKeyRunner.GetMetrics("API Key Authentication Manager")
	logPerformanceMetrics(t, apiKeyMetrics)

	// API Key auth should be very fast (no network calls)
	if apiKeyMetrics.AverageTime > 10*time.Millisecond {
		t.Errorf("API Key auth manager too slow: %v (expected < 10ms)", apiKeyMetrics.AverageTime)
	}

	// Test case 3: Multiple authentication providers performance
	multiAuthConfig := `
provider:
  metadata:
    name: "auth-mgr-multi-test"
    version: "1.0.0"

  apis:
    primary:
      base_url: "https://api1.test.com"
      timeout: 30s
    secondary:
      base_url: "https://api2.test.com"
      timeout: 30s

  authentication:
    providers:
      oauth2_primary:
        type: oauth2_client_credentials
        api_ref: primary
        config:
          token_url: "/oauth/token"
          scopes: ["read", "write"]

      apikey_secondary:
        type: api_key
        api_ref: secondary
        config:
          header_name: "X-API-Key"
          value_prefix: "Bearer"

    defaults:
      primary: oauth2_primary
      secondary: apikey_secondary

  provider_schema:
    attributes:
      primary_key:
        type: string
        required: true
      primary_secret:
        type: string
        required: true
      secondary_key:
        type: string
        required: true
`

	multiAuthConfigFile := createTempConfigFromString(t, multiAuthConfig)
	defer os.Remove(multiAuthConfigFile)

	multiAuthLoadedConfig, err := provider.LoadEnhancedProviderConfig(multiAuthConfigFile)
	if err != nil {
		t.Fatalf("Failed to load multi-auth config: %v", err)
	}

	multiAuthRunner := NewBenchmarkRunner()

	for i := 0; i < 30; i++ {
		multiAuthRunner.RunOperation(func() error {
			providerData := newMockProviderData(map[string]interface{}{
				"primary_key":     fmt.Sprintf("primary-key-%d", i),
				"primary_secret":  fmt.Sprintf("primary-secret-%d", i),
				"secondary_key":   fmt.Sprintf("secondary-key-%d", i),
			})

			authMgr := provider.NewAuthenticationManager(&multiAuthLoadedConfig.Authentication, providerData)
			defer authMgr.Close()

			// Initialize with timeout
			initCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
			defer cancel()

			err := authMgr.Initialize(initCtx)
			// Don't fail on auth errors for performance testing
			return nil
		})
	}

	multiAuthMetrics := multiAuthRunner.GetMetrics("Multi-Provider Authentication Manager")
	logPerformanceMetrics(t, multiAuthMetrics)

	if multiAuthMetrics.AverageTime > 3500*time.Millisecond {
		t.Errorf("Multi-auth manager too slow: %v (expected < 3500ms)", multiAuthMetrics.AverageTime)
	}
}

// testResourceDiscoveryPerformance tests resource discovery performance
func testResourceDiscoveryPerformance(t *testing.T, ctx context.Context) {
	// Test case 1: Explicit resource discovery performance
	explicitConfig := `
provider:
  metadata:
    name: "resource-discovery-explicit-test"
    version: "1.0.0"

  apis:
    primary:
      base_url: "https://api.test.com"
      timeout: 30s

  resources:
    discovery:
      method: explicit
      resources:
        - name: resource_1
          type: umbrella_resource
        - name: resource_2
          type: umbrella_resource
        - name: resource_3
          type: umbrella_resource
        - name: resource_4
          type: umbrella_resource
        - name: resource_5
          type: umbrella_resource
        - name: resource_6
          type: umbrella_resource
        - name: resource_7
          type: umbrella_resource
        - name: resource_8
          type: umbrella_resource
        - name: resource_9
          type: umbrella_resource
        - name: resource_10
          type: umbrella_resource

  provider_schema:
    attributes:
      api_key:
        type: string
        required: true
`

	explicitConfigFile := createTempConfigFromString(t, explicitConfig)
	defer os.Remove(explicitConfigFile)

	explicitLoadedConfig, err := provider.LoadEnhancedProviderConfig(explicitConfigFile)
	if err != nil {
		t.Fatalf("Failed to load explicit config: %v", err)
	}

	explicitRunner := NewBenchmarkRunner()
	iterations := 30

	for i := 0; i < iterations; i++ {
		explicitRunner.RunOperation(func() error {
			providerData := newMockProviderData(map[string]interface{}{
				"api_key": fmt.Sprintf("explicit-key-%d", i),
			})

			provider_, err := provider.NewWithEnhancedConfig(explicitLoadedConfig, providerData)
			if err != nil {
				return err
			}

			// Trigger resource discovery by accessing resources
			resources := provider_.Resources(ctx)
			_ = resources // Use the resources

			return nil
		})
	}

	explicitMetrics := explicitRunner.GetMetrics("Explicit Resource Discovery")
	logPerformanceMetrics(t, explicitMetrics)

	// Explicit discovery should be fast
	if explicitMetrics.AverageTime > 100*time.Millisecond {
		t.Errorf("Explicit resource discovery too slow: %v (expected < 100ms)", explicitMetrics.AverageTime)
	}

	// Test case 2: Directory-based resource discovery performance
	// Create a temporary directory with some files
	tempDir := t.TempDir()

	// Create some test resource files
	for i := 1; i <= 5; i++ {
		resourceContent := fmt.Sprintf(`
resource:
  name: "temp_resource_%d"
  type: "umbrella_resource"
  endpoint: "/temp/resource/%d"
`, i, i)

		resourceFile := fmt.Sprintf("%s/resource_%d.yaml", tempDir, i)
		err := os.WriteFile(resourceFile, []byte(resourceContent), 0644)
		if err != nil {
			t.Fatalf("Failed to create test resource file: %v", err)
		}
	}

	directoryConfig := fmt.Sprintf(`
provider:
  metadata:
    name: "resource-discovery-directory-test"
    version: "1.0.0"

  apis:
    primary:
      base_url: "https://api.test.com"
      timeout: 30s

  resources:
    discovery:
      method: directory
      path: "%s"

  provider_schema:
    attributes:
      api_key:
        type: string
        required: true
`, tempDir)

	directoryConfigFile := createTempConfigFromString(t, directoryConfig)
	defer os.Remove(directoryConfigFile)

	directoryLoadedConfig, err := provider.LoadEnhancedProviderConfig(directoryConfigFile)
	if err != nil {
		t.Fatalf("Failed to load directory config: %v", err)
	}

	directoryRunner := NewBenchmarkRunner()

	for i := 0; i < 20; i++ {
		directoryRunner.RunOperation(func() error {
			providerData := newMockProviderData(map[string]interface{}{
				"api_key": fmt.Sprintf("directory-key-%d", i),
			})

			provider_, err := provider.NewWithEnhancedConfig(directoryLoadedConfig, providerData)
			if err != nil {
				return err
			}

			// Trigger resource discovery
			resources := provider_.Resources(ctx)
			_ = resources

			return nil
		})
	}

	directoryMetrics := directoryRunner.GetMetrics("Directory Resource Discovery")
	logPerformanceMetrics(t, directoryMetrics)

	// Directory discovery should be reasonably fast
	if directoryMetrics.AverageTime > 200*time.Millisecond {
		t.Errorf("Directory resource discovery too slow: %v (expected < 200ms)", directoryMetrics.AverageTime)
	}

	// Compare performance
	t.Logf("Resource discovery performance comparison:")
	t.Logf("  Explicit: %v", explicitMetrics.AverageTime)
	t.Logf("  Directory: %v", directoryMetrics.AverageTime)

	ratio := float64(directoryMetrics.AverageTime) / float64(explicitMetrics.AverageTime)
	t.Logf("  Directory/Explicit ratio: %.2fx", ratio)

	// Directory discovery shouldn't be more than 10x slower than explicit
	if ratio > 10.0 {
		t.Errorf("Directory discovery too much slower than explicit: %.2fx", ratio)
	}
}

// testSchemaGenerationPerformance tests provider schema generation performance
func testSchemaGenerationPerformance(t *testing.T, ctx context.Context) {
	// Test case 1: Simple schema generation performance
	simpleSchemaConfig := `
provider:
  metadata:
    name: "schema-gen-simple-test"
    version: "1.0.0"

  apis:
    primary:
      base_url: "https://api.test.com"
      timeout: 30s

  provider_schema:
    attributes:
      api_key:
        type: string
        required: true
        sensitive: true
      api_secret:
        type: string
        required: true
        sensitive: true
      org_id:
        type: string
        required: true
      base_url:
        type: string
        optional: true
        default: "https://api.test.com"
      enable_debug:
        type: bool
        optional: true
        default: false
`

	simpleSchemaConfigFile := createTempConfigFromString(t, simpleSchemaConfig)
	defer os.Remove(simpleSchemaConfigFile)

	simpleLoadedConfig, err := provider.LoadEnhancedProviderConfig(simpleSchemaConfigFile)
	if err != nil {
		t.Fatalf("Failed to load simple schema config: %v", err)
	}

	simpleRunner := NewBenchmarkRunner()
	iterations := 100

	for i := 0; i < iterations; i++ {
		simpleRunner.RunOperation(func() error {
			providerData := newMockProviderData(map[string]interface{}{
				"api_key":    fmt.Sprintf("simple-key-%d", i),
				"api_secret": fmt.Sprintf("simple-secret-%d", i),
				"org_id":     fmt.Sprintf("simple-org-%d", i),
			})

			provider_, err := provider.NewWithEnhancedConfig(simpleLoadedConfig, providerData)
			if err != nil {
				return err
			}

			// Generate schema
			_, err = provider_.GetProviderSchema()
			return err
		})
	}

	simpleMetrics := simpleRunner.GetMetrics("Simple Schema Generation")
	logPerformanceMetrics(t, simpleMetrics)

	// Schema generation should be fast
	if simpleMetrics.AverageTime > 50*time.Millisecond {
		t.Errorf("Simple schema generation too slow: %v (expected < 50ms)", simpleMetrics.AverageTime)
	}

	// Test case 2: Complex schema generation performance
	complexSchemaConfig := `
provider:
  metadata:
    name: "schema-gen-complex-test"
    version: "1.0.0"

  apis:
    primary:
      base_url: "https://api.test.com"
      timeout: 30s

  provider_schema:
    attributes:
      api_key:
        type: string
        required: true
        sensitive: true
        description: "Primary API authentication key"
        validation:
          min_length: 10
          max_length: 100
          pattern: "^[a-zA-Z0-9_-]+$"

      api_secret:
        type: string
        required: true
        sensitive: true
        description: "Primary API authentication secret"
        validation:
          min_length: 20
          max_length: 200

      org_id:
        type: string
        required: true
        description: "Organization identifier"
        validation:
          pattern: "^org-[0-9]+$"

      base_url:
        type: string
        optional: true
        description: "Override for API base URL"
        default: "${PRIMARY_BASE_URL:-https://api.test.com}"
        validation:
          pattern: "^https?://.*$"

      timeout:
        type: number
        optional: true
        description: "Request timeout in seconds"
        default: 30
        validation:
          min: 1
          max: 300

      max_retries:
        type: number
        optional: true
        description: "Maximum retry attempts"
        default: 3
        validation:
          min: 0
          max: 10

      retry_delay:
        type: number
        optional: true
        description: "Delay between retries in seconds"
        default: 1
        validation:
          min: 0.1
          max: 60

      enable_debug:
        type: bool
        optional: true
        description: "Enable debug logging"
        default: false

      enable_retries:
        type: bool
        optional: true
        description: "Enable automatic retries"
        default: true

      custom_headers:
        type: map
        element_type: string
        optional: true
        description: "Custom headers to include in requests"
        default: {}

      allowed_methods:
        type: list
        element_type: string
        optional: true
        description: "Allowed HTTP methods"
        default: ["GET", "POST", "PUT", "DELETE"]
        validation:
          min_items: 1
          max_items: 10

      rate_limit:
        type: object
        optional: true
        description: "Rate limiting configuration"
        attributes:
          requests_per_second:
            type: number
            required: true
            validation:
              min: 1
              max: 1000
          burst_size:
            type: number
            optional: true
            default: 10
            validation:
              min: 1
              max: 100

      connection_pool:
        type: object
        optional: true
        description: "Connection pool configuration"
        attributes:
          max_idle_conns:
            type: number
            optional: true
            default: 10
            validation:
              min: 1
              max: 100
          max_conns_per_host:
            type: number
            optional: true
            default: 20
            validation:
              min: 1
              max: 1000
          idle_conn_timeout:
            type: number
            optional: true
            default: 90
            validation:
              min: 1
              max: 3600
`

	complexSchemaConfigFile := createTempConfigFromString(t, complexSchemaConfig)
	defer os.Remove(complexSchemaConfigFile)

	complexLoadedConfig, err := provider.LoadEnhancedProviderConfig(complexSchemaConfigFile)
	if err != nil {
		t.Fatalf("Failed to load complex schema config: %v", err)
	}

	complexRunner := NewBenchmarkRunner()

	for i := 0; i < 50; i++ {
		complexRunner.RunOperation(func() error {
			providerData := newMockProviderData(map[string]interface{}{
				"api_key":    fmt.Sprintf("complex-key-%d", i),
				"api_secret": fmt.Sprintf("complex-secret-%d", i),
				"org_id":     fmt.Sprintf("org-%d", i),
			})

			provider_, err := provider.NewWithEnhancedConfig(complexLoadedConfig, providerData)
			if err != nil {
				return err
			}

			// Generate complex schema
			_, err = provider_.GetProviderSchema()
			return err
		})
	}

	complexMetrics := complexRunner.GetMetrics("Complex Schema Generation")
	logPerformanceMetrics(t, complexMetrics)

	// Complex schema should still be reasonably fast
	if complexMetrics.AverageTime > 200*time.Millisecond {
		t.Errorf("Complex schema generation too slow: %v (expected < 200ms)", complexMetrics.AverageTime)
	}

	// Compare performance
	t.Logf("Schema generation performance comparison:")
	t.Logf("  Simple: %v", simpleMetrics.AverageTime)
	t.Logf("  Complex: %v", complexMetrics.AverageTime)

	ratio := float64(complexMetrics.AverageTime) / float64(simpleMetrics.AverageTime)
	t.Logf("  Complex/Simple ratio: %.2fx", ratio)

	// Complex schema shouldn't be more than 10x slower than simple
	if ratio > 10.0 {
		t.Errorf("Complex schema generation too much slower than simple: %.2fx", ratio)
	}
}

// testHighConcurrencyLoad tests high concurrency load scenarios
func testHighConcurrencyLoad(t *testing.T, ctx context.Context) {
	config := `
provider:
  metadata:
    name: "high-concurrency-test"
    version: "1.0.0"

  apis:
    primary:
      base_url: "https://api.test.com"
      timeout: 30s

  provider_schema:
    attributes:
      api_key:
        type: string
        required: true
`

	configFile := createTempConfigFromString(t, config)
	defer os.Remove(configFile)

	loadedConfig, err := provider.LoadEnhancedProviderConfig(configFile)
	if err != nil {
		t.Fatalf("Failed to load config: %v", err)
	}

	// Test different concurrency levels
	concurrencyLevels := []int{10, 50, 100}
	operationsPerGoroutine := 10

	for _, concurrency := range concurrencyLevels {
		t.Run(fmt.Sprintf("concurrency_%d", concurrency), func(t *testing.T) {
			var wg sync.WaitGroup
			start := time.Now()
			results := make(chan error, concurrency*operationsPerGoroutine)

			for i := 0; i < concurrency; i++ {
				wg.Add(1)
				go func(goroutineID int) {
					defer wg.Done()

					for j := 0; j < operationsPerGoroutine; j++ {
						providerData := newMockProviderData(map[string]interface{}{
							"api_key": fmt.Sprintf("concurrent-key-%d-%d", goroutineID, j),
						})

						provider_, err := provider.NewWithEnhancedConfig(loadedConfig, providerData)
						if err != nil {
							results <- err
							continue
						}

						// Perform some operations
						schema, err := provider_.GetProviderSchema()
						if err != nil {
							results <- err
							continue
						}

						resources := provider_.Resources(ctx)
						_ = schema
						_ = resources

						results <- nil
					}
				}(i)
			}

			wg.Wait()
			close(results)

			duration := time.Since(start)
			totalOperations := concurrency * operationsPerGoroutine

			successCount := 0
			errorCount := 0
			for err := range results {
				if err == nil {
					successCount++
				} else {
					errorCount++
				}
			}

			avgTimePerOperation := duration / time.Duration(totalOperations)
			opsPerSecond := float64(totalOperations) / duration.Seconds()

			t.Logf("High concurrency test (concurrency=%d):", concurrency)
			t.Logf("  Total operations: %d", totalOperations)
			t.Logf("  Success: %d, Errors: %d", successCount, errorCount)
			t.Logf("  Total time: %v", duration)
			t.Logf("  Average time per operation: %v", avgTimePerOperation)
			t.Logf("  Operations per second: %.2f", opsPerSecond)
			t.Logf("  Error rate: %.2f%%", float64(errorCount)/float64(totalOperations)*100)

			// Performance requirements
			maxAvgTime := 1000 * time.Millisecond
			if avgTimePerOperation > maxAvgTime {
				t.Errorf("High concurrency performance too slow: %v (expected < %v)", avgTimePerOperation, maxAvgTime)
			}

			maxErrorRate := 0.05 // 5% error rate
			actualErrorRate := float64(errorCount) / float64(totalOperations)
			if actualErrorRate > maxErrorRate {
				t.Errorf("High concurrency error rate too high: %.2f%% (expected < %.2f%%)", actualErrorRate*100, maxErrorRate*100)
			}

			minOpsPerSecond := 10.0 // At least 10 operations per second
			if opsPerSecond < minOpsPerSecond {
				t.Errorf("High concurrency throughput too low: %.2f ops/sec (expected > %.2f ops/sec)", opsPerSecond, minOpsPerSecond)
			}
		})
	}
}

// testStressTestScenarios tests various stress scenarios
func testStressTestScenarios(t *testing.T, ctx context.Context) {
	// Test case 1: Memory pressure test
	t.Run("memory_pressure", func(t *testing.T) {
		config := `
provider:
  metadata:
    name: "memory-pressure-test"
    version: "1.0.0"

  apis:
    primary:
      base_url: "https://api.test.com"
      timeout: 30s

  provider_schema:
    attributes:
      api_key:
        type: string
        required: true
`

		configFile := createTempConfigFromString(t, config)
		defer os.Remove(configFile)

		loadedConfig, err := provider.LoadEnhancedProviderConfig(configFile)
		if err != nil {
			t.Fatalf("Failed to load config: %v", err)
		}

		var memBefore, memAfter runtime.MemStats
		runtime.ReadMemStats(&memBefore)

		// Create many provider instances to create memory pressure
		numProviders := 100
		providers := make([]interface{}, numProviders)

		start := time.Now()

		for i := 0; i < numProviders; i++ {
			providerData := newMockProviderData(map[string]interface{}{
				"api_key": fmt.Sprintf("memory-pressure-key-%d", i),
			})

			provider_, err := provider.NewWithEnhancedConfig(loadedConfig, providerData)
			if err != nil {
				t.Fatalf("Failed to create provider %d: %v", i, err)
			}

			// Trigger schema generation to ensure full initialization
			_, err = provider_.GetProviderSchema()
			if err != nil {
				t.Fatalf("Failed to get schema for provider %d: %v", i, err)
			}

			providers[i] = provider_
		}

		creationDuration := time.Since(start)
		runtime.ReadMemStats(&memAfter)

		memoryUsed := memAfter.Alloc - memBefore.Alloc
		memoryPerProvider := memoryUsed / uint64(numProviders)

		t.Logf("Memory pressure test results:")
		t.Logf("  Providers created: %d", numProviders)
		t.Logf("  Creation time: %v", creationDuration)
		t.Logf("  Average creation time: %v", creationDuration/time.Duration(numProviders))
		t.Logf("  Memory used: %d bytes (%.2f MB)", memoryUsed, float64(memoryUsed)/(1024*1024))
		t.Logf("  Memory per provider: %d bytes (%.2f KB)", memoryPerProvider, float64(memoryPerProvider)/1024)
		t.Logf("  GC cycles: %d", memAfter.NumGC-memBefore.NumGC)

		// Memory usage should be reasonable even under pressure
		maxMemoryPerProvider := uint64(2 * 1024 * 1024) // 2MB per provider max
		if memoryPerProvider > maxMemoryPerProvider {
			t.Errorf("Memory usage per provider too high under pressure: %d bytes (expected < %d bytes)",
				memoryPerProvider, maxMemoryPerProvider)
		}

		// Creation time should scale linearly, not exponentially
		maxAvgCreationTime := 500 * time.Millisecond
		avgCreationTime := creationDuration / time.Duration(numProviders)
		if avgCreationTime > maxAvgCreationTime {
			t.Errorf("Provider creation too slow under memory pressure: %v (expected < %v)", avgCreationTime, maxAvgCreationTime)
		}

		// Cleanup to prevent memory issues in other tests
		for i := range providers {
			providers[i] = nil
		}
		providers = nil
		runtime.GC()
		runtime.GC()
	})

	// Test case 2: Rapid creation and destruction
	t.Run("rapid_lifecycle", func(t *testing.T) {
		config := `
provider:
  metadata:
    name: "rapid-lifecycle-test"
    version: "1.0.0"

  apis:
    primary:
      base_url: "https://api.test.com"
      timeout: 30s

  provider_schema:
    attributes:
      api_key:
        type: string
        required: true
`

		configFile := createTempConfigFromString(t, config)
		defer os.Remove(configFile)

		loadedConfig, err := provider.LoadEnhancedProviderConfig(configFile)
		if err != nil {
			t.Fatalf("Failed to load config: %v", err)
		}

		var memBefore, memAfter runtime.MemStats
		runtime.ReadMemStats(&memBefore)

		cycles := 1000
		start := time.Now()

		for i := 0; i < cycles; i++ {
			providerData := newMockProviderData(map[string]interface{}{
				"api_key": fmt.Sprintf("rapid-key-%d", i),
			})

			provider_, err := provider.NewWithEnhancedConfig(loadedConfig, providerData)
			if err != nil {
				t.Fatalf("Failed to create provider %d: %v", i, err)
			}

			// Use the provider briefly
			_, err = provider_.GetProviderSchema()
			if err != nil {
				t.Fatalf("Failed to get schema for provider %d: %v", i, err)
			}

			// Provider goes out of scope and should be GC'd
			provider_ = nil

			if i%100 == 0 {
				runtime.GC() // Force periodic GC
			}
		}

		duration := time.Since(start)
		runtime.GC()
		runtime.GC()
		runtime.ReadMemStats(&memAfter)

		avgTimePerCycle := duration / time.Duration(cycles)
		cyclesPerSecond := float64(cycles) / duration.Seconds()
		memoryRetained := int64(memAfter.Alloc) - int64(memBefore.Alloc)

		t.Logf("Rapid lifecycle test results:")
		t.Logf("  Cycles completed: %d", cycles)
		t.Logf("  Total time: %v", duration)
		t.Logf("  Average time per cycle: %v", avgTimePerCycle)
		t.Logf("  Cycles per second: %.2f", cyclesPerSecond)
		t.Logf("  Memory retained: %d bytes", memoryRetained)
		t.Logf("  GC cycles: %d", memAfter.NumGC-memBefore.NumGC)

		// Performance requirements
		maxTimePerCycle := 10 * time.Millisecond
		if avgTimePerCycle > maxTimePerCycle {
			t.Errorf("Rapid lifecycle too slow: %v (expected < %v)", avgTimePerCycle, maxTimePerCycle)
		}

		minCyclesPerSecond := 50.0
		if cyclesPerSecond < minCyclesPerSecond {
			t.Errorf("Rapid lifecycle throughput too low: %.2f cycles/sec (expected > %.2f cycles/sec)", cyclesPerSecond, minCyclesPerSecond)
		}

		// Memory leak detection
		maxMemoryRetained := int64(10 * 1024 * 1024) // 10MB
		if memoryRetained > maxMemoryRetained {
			t.Errorf("Potential memory leak in rapid lifecycle: %d bytes retained (expected < %d bytes)", memoryRetained, maxMemoryRetained)
		}
	})

	// Test case 3: Configuration parsing stress
	t.Run("config_parsing_stress", func(t *testing.T) {
		// Create a large, complex configuration
		largeConfig := `
provider:
  metadata:
    name: "config-parsing-stress-test"
    version: "1.0.0"
    description: "Large configuration for stress testing"

  apis:`

		// Add many API endpoints
		for i := 1; i <= 20; i++ {
			largeConfig += fmt.Sprintf(`
    api_%d:
      base_url: "https://api%d.test.com"
      timeout: %ds
      max_retries: %d`, i, i, 30+i, i%5+1)
		}

		largeConfig += `

  authentication:
    providers:`

		// Add many authentication providers
		for i := 1; i <= 20; i++ {
			largeConfig += fmt.Sprintf(`
      oauth2_%d:
        type: oauth2_client_credentials
        api_ref: api_%d
        config:
          token_url: "/oauth/token"
          scopes: ["read", "write"]
          timeout: %ds`, i, i, 5+i)
		}

		largeConfig += `

    defaults:`

		for i := 1; i <= 20; i++ {
			largeConfig += fmt.Sprintf(`
      api_%d: oauth2_%d`, i, i)
		}

		largeConfig += `

  provider_schema:
    attributes:`

		// Add many schema attributes
		for i := 1; i <= 50; i++ {
			largeConfig += fmt.Sprintf(`
      attr_%d:
        type: string
        optional: true
        description: "Test attribute %d"
        default: "default_value_%d"`, i, i, i)
		}

		configFile := createTempConfigFromString(t, largeConfig)
		defer os.Remove(configFile)

		iterations := 20
		start := time.Now()

		for i := 0; i < iterations; i++ {
			_, err := provider.LoadEnhancedProviderConfig(configFile)
			if err != nil {
				t.Fatalf("Failed to load large config on iteration %d: %v", i, err)
			}
		}

		duration := time.Since(start)
		avgTimePerLoad := duration / time.Duration(iterations)

		t.Logf("Configuration parsing stress test results:")
		t.Logf("  Iterations: %d", iterations)
		t.Logf("  Total time: %v", duration)
		t.Logf("  Average time per load: %v", avgTimePerLoad)
		t.Logf("  Loads per second: %.2f", float64(iterations)/duration.Seconds())

		// Large config parsing should still be reasonable
		maxTimePerLoad := 1000 * time.Millisecond // 1 second max for large config
		if avgTimePerLoad > maxTimePerLoad {
			t.Errorf("Large config parsing too slow: %v (expected < %v)", avgTimePerLoad, maxTimePerLoad)
		}
	})

	t.Log("Stress test scenarios completed")
}
