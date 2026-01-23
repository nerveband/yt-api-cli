package config

import (
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// Config represents the application configuration
type Config struct {
	DefaultAuth    string               `yaml:"default_auth"`
	DefaultOutput  string               `yaml:"default_output"`
	OAuth          OAuthConfig          `yaml:"oauth"`
	ServiceAccount ServiceAccountConfig `yaml:"service_account"`
}

// OAuthConfig holds OAuth 2.0 credentials
type OAuthConfig struct {
	ClientID     string `yaml:"client_id"`
	ClientSecret string `yaml:"client_secret"`
}

// ServiceAccountConfig holds service account credentials
type ServiceAccountConfig struct {
	CredentialsFile string `yaml:"credentials_file"`
}

// DefaultConfigPath returns the default path to the config file (~/.yt-api/config.yaml)
func DefaultConfigPath() string {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(homeDir, ".yt-api", "config.yaml")
}

// GetDefaults returns a Config with default values
func GetDefaults() *Config {
	return &Config{
		DefaultAuth:   "oauth",
		DefaultOutput: "json",
	}
}

// Load reads the configuration from the specified path
// If the file doesn't exist, returns default config
func Load(path string) (*Config, error) {
	cfg := GetDefaults()

	// Read config file
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			// Config file doesn't exist, return defaults
			return cfg, nil
		}
		return nil, err
	}

	// Parse YAML
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, err
	}

	return cfg, nil
}

// ApplyEnvOverrides applies environment variable overrides to the config
func (c *Config) ApplyEnvOverrides() {
	if authType := os.Getenv("YT_API_AUTH_TYPE"); authType != "" {
		c.DefaultAuth = authType
	}

	if output := os.Getenv("YT_API_OUTPUT"); output != "" {
		c.DefaultOutput = output
	}

	if clientID := os.Getenv("YT_API_CLIENT_ID"); clientID != "" {
		c.OAuth.ClientID = clientID
	}

	if clientSecret := os.Getenv("YT_API_CLIENT_SECRET"); clientSecret != "" {
		c.OAuth.ClientSecret = clientSecret
	}

	if credentials := os.Getenv("YT_API_CREDENTIALS"); credentials != "" {
		c.ServiceAccount.CredentialsFile = credentials
	}
}
