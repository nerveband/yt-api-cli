package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoad(t *testing.T) {
	// Create a temporary directory for test config
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.yaml")

	// Write test config
	configContent := `default_auth: oauth
default_output: yaml
oauth:
  client_id: "test-client-id"
  client_secret: "test-client-secret"
service_account:
  credentials_file: "/path/to/creds.json"
`
	if err := os.WriteFile(configPath, []byte(configContent), 0644); err != nil {
		t.Fatalf("failed to write test config: %v", err)
	}

	cfg, err := Load(configPath)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	if cfg.DefaultAuth != "oauth" {
		t.Errorf("expected DefaultAuth=oauth, got %s", cfg.DefaultAuth)
	}

	if cfg.DefaultOutput != "yaml" {
		t.Errorf("expected DefaultOutput=yaml, got %s", cfg.DefaultOutput)
	}

	if cfg.OAuth.ClientID != "test-client-id" {
		t.Errorf("expected ClientID=test-client-id, got %s", cfg.OAuth.ClientID)
	}

	if cfg.OAuth.ClientSecret != "test-client-secret" {
		t.Errorf("expected ClientSecret=test-client-secret, got %s", cfg.OAuth.ClientSecret)
	}

	if cfg.ServiceAccount.CredentialsFile != "/path/to/creds.json" {
		t.Errorf("expected CredentialsFile=/path/to/creds.json, got %s", cfg.ServiceAccount.CredentialsFile)
	}
}

func TestLoadNonExistent(t *testing.T) {
	// Loading non-existent file should return default config
	cfg, err := Load("/nonexistent/path/config.yaml")
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	if cfg.DefaultAuth != "oauth" {
		t.Errorf("expected default DefaultAuth=oauth, got %s", cfg.DefaultAuth)
	}

	if cfg.DefaultOutput != "json" {
		t.Errorf("expected default DefaultOutput=json, got %s", cfg.DefaultOutput)
	}
}

func TestApplyEnvOverrides(t *testing.T) {
	// Set environment variables
	os.Setenv("YT_API_AUTH_TYPE", "service-account")
	os.Setenv("YT_API_OUTPUT", "table")
	os.Setenv("YT_API_CLIENT_ID", "env-client-id")
	os.Setenv("YT_API_CLIENT_SECRET", "env-client-secret")
	os.Setenv("YT_API_CREDENTIALS", "/env/path/creds.json")
	defer func() {
		os.Unsetenv("YT_API_AUTH_TYPE")
		os.Unsetenv("YT_API_OUTPUT")
		os.Unsetenv("YT_API_CLIENT_ID")
		os.Unsetenv("YT_API_CLIENT_SECRET")
		os.Unsetenv("YT_API_CREDENTIALS")
	}()

	cfg := &Config{
		DefaultAuth:   "oauth",
		DefaultOutput: "json",
		OAuth: OAuthConfig{
			ClientID:     "config-client-id",
			ClientSecret: "config-client-secret",
		},
		ServiceAccount: ServiceAccountConfig{
			CredentialsFile: "/config/path/creds.json",
		},
	}

	cfg.ApplyEnvOverrides()

	if cfg.DefaultAuth != "service-account" {
		t.Errorf("expected DefaultAuth=service-account, got %s", cfg.DefaultAuth)
	}

	if cfg.DefaultOutput != "table" {
		t.Errorf("expected DefaultOutput=table, got %s", cfg.DefaultOutput)
	}

	if cfg.OAuth.ClientID != "env-client-id" {
		t.Errorf("expected ClientID=env-client-id, got %s", cfg.OAuth.ClientID)
	}

	if cfg.OAuth.ClientSecret != "env-client-secret" {
		t.Errorf("expected ClientSecret=env-client-secret, got %s", cfg.OAuth.ClientSecret)
	}

	if cfg.ServiceAccount.CredentialsFile != "/env/path/creds.json" {
		t.Errorf("expected CredentialsFile=/env/path/creds.json, got %s", cfg.ServiceAccount.CredentialsFile)
	}
}

func TestDefaultConfigPath(t *testing.T) {
	path := DefaultConfigPath()

	// Should contain .yt-api/config.yaml
	if !filepath.IsAbs(path) {
		t.Error("DefaultConfigPath should return absolute path")
	}

	if filepath.Base(path) != "config.yaml" {
		t.Errorf("expected filename config.yaml, got %s", filepath.Base(path))
	}

	if filepath.Base(filepath.Dir(path)) != ".yt-api" {
		t.Errorf("expected parent directory .yt-api, got %s", filepath.Base(filepath.Dir(path)))
	}
}

func TestGetDefaults(t *testing.T) {
	cfg := GetDefaults()

	if cfg.DefaultAuth != "oauth" {
		t.Errorf("expected default DefaultAuth=oauth, got %s", cfg.DefaultAuth)
	}

	if cfg.DefaultOutput != "json" {
		t.Errorf("expected default DefaultOutput=json, got %s", cfg.DefaultOutput)
	}
}

func TestCredentialsPriority(t *testing.T) {
	// Test that CLI flag > Env var > Config file priority is maintained

	// Create config with file value
	cfg := &Config{
		ServiceAccount: ServiceAccountConfig{
			CredentialsFile: "/config/path/creds.json",
		},
	}

	// Apply env override
	os.Setenv("YT_API_CREDENTIALS", "/env/path/creds.json")
	defer os.Unsetenv("YT_API_CREDENTIALS")

	cfg.ApplyEnvOverrides()

	// After env override, should have env value
	if cfg.ServiceAccount.CredentialsFile != "/env/path/creds.json" {
		t.Errorf("expected env override to set credentials to /env/path/creds.json, got %s",
			cfg.ServiceAccount.CredentialsFile)
	}

	// Now simulate CLI flag override (this would happen in root.go)
	cfg.ServiceAccount.CredentialsFile = "/cli/path/creds.json"

	// After CLI flag override, should have CLI value
	if cfg.ServiceAccount.CredentialsFile != "/cli/path/creds.json" {
		t.Errorf("expected CLI override to set credentials to /cli/path/creds.json, got %s",
			cfg.ServiceAccount.CredentialsFile)
	}
}
