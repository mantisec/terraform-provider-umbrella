package provider

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// -----------------------------------------------------------------------------
// Environment Variable Interpolation
// -----------------------------------------------------------------------------

// EnvInterpolator handles environment variable interpolation in configuration
type EnvInterpolator struct {
	variablePattern  *regexp.Regexp // ${VAR_NAME}
	defaultPattern   *regexp.Regexp // ${VAR_NAME:default}
	requiredPattern  *regexp.Regexp // ${VAR_NAME!}
	functionPattern  *regexp.Regexp // ${func(VAR_NAME)}
}

// NewEnvInterpolator creates a new environment variable interpolator
func NewEnvInterpolator() *EnvInterpolator {
	return &EnvInterpolator{
		variablePattern:  regexp.MustCompile(`\$\{([^}:!]+)\}`),
		defaultPattern:   regexp.MustCompile(`\$\{([^}:!]+):([^}]*)\}`),
		requiredPattern:  regexp.MustCompile(`\$\{([^}:!]+)!\}`),
		functionPattern:  regexp.MustCompile(`\$\{([^(]+)\(([^)]*)\)\}`),
	}
}

// InterpolateString performs environment variable interpolation on a string
func (ei *EnvInterpolator) InterpolateString(input string) (string, error) {
	result := input

	// Handle function calls first (e.g., ${upper(VAR_NAME)})
	result = ei.functionPattern.ReplaceAllStringFunc(result, func(match string) string {
		matches := ei.functionPattern.FindStringSubmatch(match)
		if len(matches) != 3 {
			return match
		}

		funcName := strings.TrimSpace(matches[1])
		argName := strings.TrimSpace(matches[2])

		// Get environment variable value
		envValue := os.Getenv(argName)

		// Apply built-in functions
		switch funcName {
		case "upper":
			return strings.ToUpper(envValue)
		case "lower":
			return strings.ToLower(envValue)
		case "trim":
			return strings.TrimSpace(envValue)
		default:
			// Unknown function, return original
			return match
		}
	})

	// Handle required variables (e.g., ${VAR_NAME!})
	matches := ei.requiredPattern.FindAllStringSubmatch(result, -1)
	for _, match := range matches {
		if len(match) == 2 {
			varName := match[1]
			envValue := os.Getenv(varName)
			if envValue == "" {
				return "", fmt.Errorf("required environment variable %s is not set", varName)
			}
			result = strings.ReplaceAll(result, match[0], envValue)
		}
	}

	// Handle variables with defaults (e.g., ${VAR_NAME:default})
	result = ei.defaultPattern.ReplaceAllStringFunc(result, func(match string) string {
		matches := ei.defaultPattern.FindStringSubmatch(match)
		if len(matches) != 3 {
			return match
		}

		varName := matches[1]
		defaultValue := matches[2]

		if envValue := os.Getenv(varName); envValue != "" {
			return envValue
		}
		return defaultValue
	})

	// Handle simple variables (e.g., ${VAR_NAME})
	result = ei.variablePattern.ReplaceAllStringFunc(result, func(match string) string {
		matches := ei.variablePattern.FindStringSubmatch(match)
		if len(matches) != 2 {
			return match
		}

		varName := matches[1]
		return os.Getenv(varName)
	})

	return result, nil
}

// InterpolateInterface performs interpolation on any interface{} value
func (ei *EnvInterpolator) InterpolateInterface(value interface{}) (interface{}, error) {
	switch v := value.(type) {
	case string:
		return ei.InterpolateString(v)
	case map[string]interface{}:
		result := make(map[string]interface{})
		for key, val := range v {
			interpolatedKey, err := ei.InterpolateString(key)
			if err != nil {
				return nil, fmt.Errorf("error interpolating key %s: %w", key, err)
			}
			interpolatedVal, err := ei.InterpolateInterface(val)
			if err != nil {
				return nil, fmt.Errorf("error interpolating value for key %s: %w", key, err)
			}
			result[interpolatedKey] = interpolatedVal
		}
		return result, nil
	case []interface{}:
		result := make([]interface{}, len(v))
		for i, val := range v {
			interpolatedVal, err := ei.InterpolateInterface(val)
			if err != nil {
				return nil, fmt.Errorf("error interpolating array element %d: %w", i, err)
			}
			result[i] = interpolatedVal
		}
		return result, nil
	default:
		return value, nil
	}
}

// -----------------------------------------------------------------------------
// YAML Configuration Loading
// -----------------------------------------------------------------------------

// ProviderYAMLConfig represents the structure of provider.yaml (legacy format)
type ProviderYAMLConfig struct {
	Provider struct {
		Name        string `yaml:"name"`
		Version     string `yaml:"version"`
		Description string `yaml:"description"`
		API         struct {
			BaseURL       string `yaml:"base_url"`
			Timeout       string `yaml:"timeout"`
			RetryAttempts int    `yaml:"retry_attempts"`
			RetryDelay    string `yaml:"retry_delay"`
		} `yaml:"api"`
		Authentication struct {
			Type   string `yaml:"type"`
			Config struct {
				TokenURL string   `yaml:"token_url"`
				Scopes   []string `yaml:"scopes"`
			} `yaml:"config"`
		} `yaml:"authentication"`
		DefaultHeaders map[string]string `yaml:"default_headers"`
		Resources      struct {
			ConfigDirectory string   `yaml:"config_directory"`
			Builtin         []string `yaml:"builtin"`
		} `yaml:"resources"`
	} `yaml:"provider"`
}

// EnhancedProviderYAMLConfig represents the enhanced provider.yaml structure
type EnhancedProviderYAMLConfig struct {
	Provider *ProviderConfig `yaml:"provider"`
}

// ResourceYAMLConfig represents the structure of resource YAML files
type ResourceYAMLConfig struct {
	Resource struct {
		Name        string `yaml:"name"`
		TypeName    string `yaml:"type_name"`
		Description string `yaml:"description"`
		API         struct {
			Endpoints map[string]struct {
				Method string `yaml:"method"`
				Path   string `yaml:"path"`
			} `yaml:"endpoints"`
		} `yaml:"api"`
		Schema struct {
			Attributes map[string]struct {
				Type        string      `yaml:"type"`
				ElementType string      `yaml:"element_type,omitempty"`
				Required    bool        `yaml:"required,omitempty"`
				Optional    bool        `yaml:"optional,omitempty"`
				Computed    bool        `yaml:"computed,omitempty"`
				Sensitive   bool        `yaml:"sensitive,omitempty"`
				Description string      `yaml:"description"`
				Default     interface{} `yaml:"default,omitempty"`
				Validators  []struct {
					Type string `yaml:"type"`
				} `yaml:"validators,omitempty"`
			} `yaml:"attributes"`
		} `yaml:"schema"`
		FieldMappings map[string]string      `yaml:"field_mappings"`
		Defaults      map[string]interface{} `yaml:"defaults"`
		CustomLogic   struct {
			PreCreateValidator string `yaml:"pre_create_validator,omitempty"`
			PostCreateHook     string `yaml:"post_create_hook,omitempty"`
		} `yaml:"custom_logic,omitempty"`
	} `yaml:"resource"`
}

// LoadProviderConfig loads provider configuration from YAML file with enhanced support
func LoadProviderConfig(filepath string) (*ProviderConfig, error) {
	data, err := os.ReadFile(filepath)
	if err != nil {
		return nil, fmt.Errorf("failed to read provider config file: %w", err)
	}

	// Create environment interpolator
	interpolator := NewEnvInterpolator()

	// Try to parse as enhanced configuration first
	var enhancedConfig EnhancedProviderYAMLConfig
	if err := yaml.Unmarshal(data, &enhancedConfig); err == nil && enhancedConfig.Provider != nil {
		// This is an enhanced configuration
		config := enhancedConfig.Provider

		// Apply environment variable interpolation
		if err := interpolateProviderConfig(config, interpolator); err != nil {
			return nil, fmt.Errorf("failed to interpolate environment variables: %w", err)
		}

		// Ensure backward compatibility fields are set if metadata is present
		if config.Metadata.Name != "" && config.Name == "" {
			config.Name = config.Metadata.Name
		}
		if config.Metadata.Version != "" && config.Version == "" {
			config.Version = config.Metadata.Version
		}
		if config.Metadata.Description != "" && config.Description == "" {
			config.Description = config.Metadata.Description
		}

		// Set default headers if Global configuration exists
		if config.Global != nil && config.Global.DefaultHeaders != nil && config.DefaultHeaders == nil {
			config.DefaultHeaders = config.Global.DefaultHeaders
		}

		return config, nil
	}

	// Fallback to legacy format
	var yamlConfig ProviderYAMLConfig
	if err := yaml.Unmarshal(data, &yamlConfig); err != nil {
		return nil, fmt.Errorf("failed to parse provider config YAML: %w", err)
	}

	// Convert legacy YAML structure to internal config structure
	config := &ProviderConfig{
		Name:           yamlConfig.Provider.Name,
		Version:        yamlConfig.Provider.Version,
		Description:    yamlConfig.Provider.Description,
		BaseURL:        yamlConfig.Provider.API.BaseURL,
		Timeout:        yamlConfig.Provider.API.Timeout,
		AuthType:       yamlConfig.Provider.Authentication.Type,
		DefaultHeaders: yamlConfig.Provider.DefaultHeaders,
	}

	// Apply environment variable interpolation to legacy config
	if interpolatedName, err := interpolator.InterpolateString(config.Name); err == nil {
		config.Name = interpolatedName
	}
	if interpolatedURL, err := interpolator.InterpolateString(config.BaseURL); err == nil {
		config.BaseURL = interpolatedURL
	}
	if interpolatedTimeout, err := interpolator.InterpolateString(config.Timeout); err == nil {
		config.Timeout = interpolatedTimeout
	}

	// Interpolate headers
	if config.DefaultHeaders != nil {
		interpolatedHeaders := make(map[string]string)
		for key, value := range config.DefaultHeaders {
			interpolatedKey, _ := interpolator.InterpolateString(key)
			interpolatedValue, _ := interpolator.InterpolateString(value)
			interpolatedHeaders[interpolatedKey] = interpolatedValue
		}
		config.DefaultHeaders = interpolatedHeaders
	} else {
		config.DefaultHeaders = make(map[string]string)
	}

	return config, nil
}

// interpolateProviderConfig applies environment variable interpolation to enhanced provider config
func interpolateProviderConfig(config *ProviderConfig, interpolator *EnvInterpolator) error {
	// Interpolate metadata
	if name, err := interpolator.InterpolateString(config.Metadata.Name); err != nil {
		return err
	} else {
		config.Metadata.Name = name
	}

	// Interpolate APIs
	for apiName, apiConfig := range config.APIs {
		if baseURL, err := interpolator.InterpolateString(apiConfig.BaseURL); err != nil {
			return fmt.Errorf("error interpolating base_url for API %s: %w", apiName, err)
		} else {
			apiConfig.BaseURL = baseURL
		}

		// Interpolate headers
		if apiConfig.DefaultHeaders != nil {
			interpolatedHeaders := make(map[string]string)
			for key, value := range apiConfig.DefaultHeaders {
				interpolatedKey, _ := interpolator.InterpolateString(key)
				interpolatedValue, _ := interpolator.InterpolateString(value)
				interpolatedHeaders[interpolatedKey] = interpolatedValue
			}
			apiConfig.DefaultHeaders = interpolatedHeaders
		}
	}

	// Interpolate authentication configuration
	for authName, authConfig := range config.Authentication.Providers {
		// Interpolate configuration map
		if authConfig.Config != nil {
			interpolatedConfig, err := interpolator.InterpolateInterface(authConfig.Config)
			if err != nil {
				return fmt.Errorf("error interpolating auth config for %s: %w", authName, err)
			}
			if configMap, ok := interpolatedConfig.(map[string]interface{}); ok {
				authConfig.Config = configMap
			}
		}
	}

	// Interpolate provider schema env_var values
	if config.ProviderSchema != nil {
		for attrName, attr := range config.ProviderSchema.Attributes {
			if envVar, err := interpolator.InterpolateString(attr.EnvVar); err != nil {
				return fmt.Errorf("error interpolating env_var for attribute %s: %w", attrName, err)
			} else {
				attr.EnvVar = envVar
			}

			// Interpolate default value if it's a string
			if defaultStr, ok := attr.Default.(string); ok {
				if interpolatedDefault, err := interpolator.InterpolateString(defaultStr); err == nil {
					attr.Default = interpolatedDefault
				}
			}
		}
	}

	// Interpolate global headers
	if config.Global != nil && config.Global.DefaultHeaders != nil {
		interpolatedHeaders := make(map[string]string)
		for key, value := range config.Global.DefaultHeaders {
			interpolatedKey, _ := interpolator.InterpolateString(key)
			interpolatedValue, _ := interpolator.InterpolateString(value)
			interpolatedHeaders[interpolatedKey] = interpolatedValue
		}
		config.Global.DefaultHeaders = interpolatedHeaders
	}

	// Interpolate resource discovery paths
	if config.Resources != nil && config.Resources.Discovery != nil {
		for _, method := range config.Resources.Discovery.Methods {
			if path, err := interpolator.InterpolateString(method.Path); err != nil {
				return fmt.Errorf("error interpolating discovery path: %w", err)
			} else {
				method.Path = path
			}

			if pattern, err := interpolator.InterpolateString(method.Pattern); err != nil {
				return fmt.Errorf("error interpolating discovery pattern: %w", err)
			} else {
				method.Pattern = pattern
			}
		}
	}

	return nil
}

// LoadEnhancedProviderConfig loads and validates an enhanced provider configuration
func LoadEnhancedProviderConfig(filepath string) (*ProviderConfig, error) {
	config, err := LoadProviderConfig(filepath)
	if err != nil {
		return nil, err
	}

	// Validate enhanced configuration
	if config.IsEnhanced() {
		if err := ValidateEnhancedProviderConfig(config); err != nil {
			return nil, fmt.Errorf("enhanced provider config validation failed: %w", err)
		}
	}

	return config, nil
}

// ValidateEnhancedProviderConfig validates an enhanced provider configuration
func ValidateEnhancedProviderConfig(config *ProviderConfig) error {
	// Validate metadata
	if config.Metadata.Name == "" && config.Name == "" {
		return fmt.Errorf("provider name is required (metadata.name or name)")
	}

	// Validate APIs
	if len(config.APIs) == 0 && config.BaseURL == "" {
		return fmt.Errorf("at least one API configuration or base_url is required")
	}

	for apiName, apiConfig := range config.APIs {
		if apiConfig.BaseURL == "" {
			return fmt.Errorf("API %s: base_url is required", apiName)
		}

		// Validate timeout
		if apiConfig.Timeout == 0 {
			apiConfig.Timeout = 30 * time.Second // Set default
		}
	}

	// Validate authentication providers
	if len(config.Authentication.Providers) == 0 && config.AuthType == "" {
		return fmt.Errorf("at least one authentication provider or auth_type is required")
	}

	for authName, authConfig := range config.Authentication.Providers {
		if authConfig.Type == "" {
			return fmt.Errorf("authentication provider %s: type is required", authName)
		}

		if authConfig.APIRef == "" && len(config.APIs) > 1 {
			return fmt.Errorf("authentication provider %s: api_ref is required when multiple APIs are configured", authName)
		}
	}

	// Validate provider schema if present
	if config.ProviderSchema != nil {
		for attrName, attr := range config.ProviderSchema.Attributes {
			if attr.Type == "" {
				return fmt.Errorf("provider schema attribute %s: type is required", attrName)
			}

			// Ensure required/optional is set
			if !attr.Required && !attr.Optional {
				return fmt.Errorf("provider schema attribute %s: must be either required or optional", attrName)
			}
		}
	}

	// Validate environment configuration
	if config.Environment != nil {
		for _, requiredVar := range config.Environment.RequiredVars {
			if os.Getenv(requiredVar) == "" {
				return fmt.Errorf("required environment variable %s is not set", requiredVar)
			}
		}
	}

	return nil
}

// ParseDurationString safely parses duration strings with interpolation
func ParseDurationString(durationStr string, interpolator *EnvInterpolator) (time.Duration, error) {
	if interpolator != nil {
		if interpolatedStr, err := interpolator.InterpolateString(durationStr); err == nil {
			durationStr = interpolatedStr
		}
	}

	if durationStr == "" {
		return 0, nil
	}

	return time.ParseDuration(durationStr)
}

// LoadResourceConfigFromFile loads a resource configuration from a YAML file
func LoadResourceConfigFromFile(filepath string) (*ResourceConfig, error) {
	data, err := os.ReadFile(filepath)
	if err != nil {
		return nil, fmt.Errorf("failed to read resource config file: %w", err)
	}

	var yamlConfig ResourceYAMLConfig
	if err := yaml.Unmarshal(data, &yamlConfig); err != nil {
		return nil, fmt.Errorf("failed to parse resource config YAML: %w", err)
	}

	// Convert YAML structure to internal ResourceConfig structure
	config := &ResourceConfig{
		Name:        yamlConfig.Resource.Name,
		TypeName:    yamlConfig.Resource.TypeName,
		Description: yamlConfig.Resource.Description,
		Endpoints: EndpointConfig{
			Create: yamlConfig.Resource.API.Endpoints["create"].Path,
			Read:   yamlConfig.Resource.API.Endpoints["read"].Path,
			Update: yamlConfig.Resource.API.Endpoints["update"].Path,
			Delete: yamlConfig.Resource.API.Endpoints["delete"].Path,
		},
		Schema: SchemaConfig{
			Attributes: make(map[string]AttributeConfig),
		},
		FieldMappings: yamlConfig.Resource.FieldMappings,
		Defaults:      yamlConfig.Resource.Defaults,
		CustomLogic: CustomLogicConfig{
			PreCreateValidator: yamlConfig.Resource.CustomLogic.PreCreateValidator,
			PostCreateHook:     yamlConfig.Resource.CustomLogic.PostCreateHook,
		},
	}

	// Convert schema attributes
	for name, attr := range yamlConfig.Resource.Schema.Attributes {
		config.Schema.Attributes[name] = AttributeConfig{
			Type:        attr.Type,
			ElementType: attr.ElementType,
			Required:    attr.Required,
			Optional:    attr.Optional,
			Computed:    attr.Computed,
			Sensitive:   attr.Sensitive,
			Description: attr.Description,
			Default:     attr.Default,
		}
	}

	return config, nil
}

// LoadResourceConfigsFromDirectory loads all resource configurations from a directory
func LoadResourceConfigsFromDirectory(dirpath string) ([]*ResourceConfig, error) {
	var configs []*ResourceConfig

	entries, err := os.ReadDir(dirpath)
	if err != nil {
		return nil, fmt.Errorf("failed to read directory %s: %w", dirpath, err)
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		// Only process YAML files
		if filepath.Ext(entry.Name()) != ".yaml" && filepath.Ext(entry.Name()) != ".yml" {
			continue
		}

		fullPath := filepath.Join(dirpath, entry.Name())
		config, err := LoadResourceConfigFromFile(fullPath)
		if err != nil {
			return nil, fmt.Errorf("failed to load config from %s: %w", fullPath, err)
		}

		configs = append(configs, config)
	}

	return configs, nil
}

// ValidateProviderConfig validates a provider configuration
func ValidateProviderConfig(config *ProviderConfig) error {
	if config.Name == "" {
		return fmt.Errorf("provider name is required")
	}

	if config.BaseURL == "" {
		return fmt.Errorf("provider base_url is required")
	}

	if config.AuthType == "" {
		return fmt.Errorf("provider auth_type is required")
	}

	return nil
}

// ValidateResourceConfig validates a resource configuration loaded from YAML
func ValidateResourceConfig(config *ResourceConfig) error {
	if config.Name == "" {
		return fmt.Errorf("resource name is required")
	}

	if config.TypeName == "" {
		return fmt.Errorf("resource type_name is required")
	}

	if config.Endpoints.Create == "" {
		return fmt.Errorf("resource create endpoint is required")
	}

	if config.Endpoints.Read == "" {
		return fmt.Errorf("resource read endpoint is required")
	}

	if config.Endpoints.Update == "" {
		return fmt.Errorf("resource update endpoint is required")
	}

	if config.Endpoints.Delete == "" {
		return fmt.Errorf("resource delete endpoint is required")
	}

	// Ensure ID attribute exists and is computed
	idAttr, exists := config.Schema.Attributes["id"]
	if !exists {
		return fmt.Errorf("resource schema must include an 'id' attribute")
	}

	if !idAttr.Computed {
		return fmt.Errorf("'id' attribute must be computed")
	}

	return nil
}
