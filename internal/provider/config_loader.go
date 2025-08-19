package provider

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// -----------------------------------------------------------------------------
// YAML Configuration Loading
// -----------------------------------------------------------------------------

// ProviderYAMLConfig represents the structure of provider.yaml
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

// LoadProviderConfig loads provider configuration from YAML file
func LoadProviderConfig(filepath string) (*ProviderConfig, error) {
	data, err := os.ReadFile(filepath)
	if err != nil {
		return nil, fmt.Errorf("failed to read provider config file: %w", err)
	}

	var yamlConfig ProviderYAMLConfig
	if err := yaml.Unmarshal(data, &yamlConfig); err != nil {
		return nil, fmt.Errorf("failed to parse provider config YAML: %w", err)
	}

	// Convert YAML structure to internal config structure
	config := &ProviderConfig{
		Name:           yamlConfig.Provider.Name,
		Version:        yamlConfig.Provider.Version,
		Description:    yamlConfig.Provider.Description,
		BaseURL:        yamlConfig.Provider.API.BaseURL,
		Timeout:        yamlConfig.Provider.API.Timeout,
		AuthType:       yamlConfig.Provider.Authentication.Type,
		DefaultHeaders: yamlConfig.Provider.DefaultHeaders,
	}

	if config.DefaultHeaders == nil {
		config.DefaultHeaders = make(map[string]string)
	}

	return config, nil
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
