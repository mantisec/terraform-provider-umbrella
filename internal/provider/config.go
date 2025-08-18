package provider

// ProviderConfig holds the basic configuration structure
// This will be extended in future iterations to support
// the full generic configuration system described in the architecture
type ProviderConfig struct {
	// Provider identity
	Name        string `json:"name" yaml:"name"`
	Version     string `json:"version" yaml:"version"`
	Description string `json:"description" yaml:"description"`

	// API configuration
	BaseURL string `json:"base_url" yaml:"base_url"`
	Timeout string `json:"timeout" yaml:"timeout"`

	// Authentication configuration
	AuthType string `json:"auth_type" yaml:"auth_type"`

	// Default headers
	DefaultHeaders map[string]string `json:"default_headers" yaml:"default_headers"`
}

// DefaultConfig returns a basic default configuration
// This maintains backward compatibility with the Umbrella provider
func DefaultConfig() *ProviderConfig {
	return &ProviderConfig{
		Name:        "restapi",
		Version:     "1.0.0",
		Description: "Generic REST API Provider for Terraform",
		BaseURL:     "https://api.umbrella.com", // Default for backward compatibility
		Timeout:     "30s",
		AuthType:    "oauth2_client_credentials",
		DefaultHeaders: map[string]string{
			"User-Agent": "terraform-provider-restapi/1.0.0",
			"Accept":     "application/json",
		},
	}
}
