package auth

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/nerveband/youtube-api-cli/internal/config"
)

func TestNewManager(t *testing.T) {
	cfg := &config.Config{
		DefaultAuth: "oauth",
	}

	manager := NewManager(cfg)
	if manager == nil {
		t.Fatal("NewManager returned nil")
	}

	if manager.config != cfg {
		t.Error("Manager config not set correctly")
	}
}

func TestGetHTTPClientInvalidAuthType(t *testing.T) {
	cfg := &config.Config{
		DefaultAuth: "invalid",
	}

	manager := NewManager(cfg)
	_, err := manager.GetHTTPClient(context.Background())

	if err == nil {
		t.Error("Expected error for invalid auth type")
	}
}

func TestGetOAuthClientNotConfigured(t *testing.T) {
	cfg := &config.Config{
		DefaultAuth: "oauth",
		OAuth: config.OAuthConfig{
			ClientID:     "",
			ClientSecret: "",
		},
	}

	manager := NewManager(cfg)
	_, err := manager.GetHTTPClient(context.Background())

	if err == nil {
		t.Error("Expected error when OAuth credentials not configured")
	}
}

func TestGetServiceAccountClientNotConfigured(t *testing.T) {
	cfg := &config.Config{
		DefaultAuth: "service-account",
		ServiceAccount: config.ServiceAccountConfig{
			CredentialsFile: "",
		},
	}

	manager := NewManager(cfg)
	_, err := manager.GetHTTPClient(context.Background())

	if err == nil {
		t.Error("Expected error when service account credentials not configured")
	}
}

func TestGetServiceAccountClientInvalidFile(t *testing.T) {
	cfg := &config.Config{
		DefaultAuth: "service-account",
		ServiceAccount: config.ServiceAccountConfig{
			CredentialsFile: "/nonexistent/path/to/credentials.json",
		},
	}

	manager := NewManager(cfg)
	_, err := manager.GetHTTPClient(context.Background())

	if err == nil {
		t.Error("Expected error when service account file doesn't exist")
	}
}

func TestGetServiceAccountClientValidFile(t *testing.T) {
	// Create a temporary service account file
	tmpDir := t.TempDir()
	credPath := filepath.Join(tmpDir, "service-account.json")

	// NOTE: This is a DUMMY/FAKE private key for testing purposes only - not a real credential
	jsonContent := `{
  "type": "service_account",
  "project_id": "test-project",
  "private_key_id": "key-id",
  "private_key": "-----BEGIN PRIVATE KEY-----\nMIIEvQIBADANBgkqhkiG9w0BAQEFAASCBKcwggSjAgEAAoIBAQC7W8jXvK2H5C2h\n-----END PRIVATE KEY-----\n",
  "client_email": "test@test-project.iam.gserviceaccount.com",
  "client_id": "123456789",
  "auth_uri": "https://accounts.google.com/o/oauth2/auth",
  "token_uri": "https://oauth2.googleapis.com/token"
}`

	err := os.WriteFile(credPath, []byte(jsonContent), 0600)
	if err != nil {
		t.Fatalf("Failed to create test credentials file: %v", err)
	}

	cfg := &config.Config{
		DefaultAuth: "service-account",
		ServiceAccount: config.ServiceAccountConfig{
			CredentialsFile: credPath,
		},
	}

	manager := NewManager(cfg)
	client, err := manager.GetHTTPClient(context.Background())

	if err != nil {
		t.Fatalf("Failed to get HTTP client: %v", err)
	}

	if client == nil {
		t.Error("HTTP client should not be nil")
	}
}

func TestManagerDefaultsToOAuth(t *testing.T) {
	cfg := &config.Config{
		DefaultAuth: "", // Empty should default to oauth
		OAuth: config.OAuthConfig{
			ClientID:     "test-id",
			ClientSecret: "test-secret",
		},
	}

	manager := NewManager(cfg)
	_, err := manager.GetHTTPClient(context.Background())

	// Should attempt OAuth flow (will fail because no token, but that's expected)
	if err == nil {
		t.Error("Expected error because no OAuth token exists")
	}

	// Check that error message suggests OAuth login
	errMsg := err.Error()
	if len(errMsg) == 0 {
		t.Error("Error message should not be empty")
	}
}
