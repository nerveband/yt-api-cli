package auth

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestLoadServiceAccountCredentials(t *testing.T) {
	// Create a temporary service account JSON file
	tmpDir := t.TempDir()
	credPath := filepath.Join(tmpDir, "service-account.json")

	// Write a valid service account JSON (minimal structure)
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

	// Test loading credentials
	client, err := GetServiceAccountClient(context.Background(), credPath)
	if err != nil {
		t.Fatalf("Failed to load service account credentials: %v", err)
	}

	if client == nil {
		t.Error("Service account client should not be nil")
	}
}

func TestLoadServiceAccountCredentialsNotFound(t *testing.T) {
	tmpDir := t.TempDir()
	credPath := filepath.Join(tmpDir, "nonexistent.json")

	_, err := GetServiceAccountClient(context.Background(), credPath)
	if err == nil {
		t.Error("Expected error when loading non-existent credentials file")
	}
}

func TestLoadServiceAccountCredentialsInvalidJSON(t *testing.T) {
	tmpDir := t.TempDir()
	credPath := filepath.Join(tmpDir, "invalid.json")

	// Write invalid JSON
	err := os.WriteFile(credPath, []byte("not valid json"), 0600)
	if err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	_, err = GetServiceAccountClient(context.Background(), credPath)
	if err == nil {
		t.Error("Expected error when loading invalid JSON credentials file")
	}
}

func TestServiceAccountErrorsDoNotExposeKeys(t *testing.T) {
	tmpDir := t.TempDir()
	credPath := filepath.Join(tmpDir, "test.json")

	// Write a file with sensitive data
	sensitiveKey := "super-secret-private-key-12345"
	jsonContent := `{
  "type": "service_account",
  "private_key": "` + sensitiveKey + `",
  "client_email": "test@example.com"
}`

	err := os.WriteFile(credPath, []byte(jsonContent), 0600)
	if err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	// Try to load invalid credentials
	_, err = GetServiceAccountClient(context.Background(), credPath)

	// Check that error message doesn't contain sensitive data
	if err != nil {
		errMsg := err.Error()
		if len(errMsg) > 0 && contains(errMsg, sensitiveKey) {
			t.Error("Error message should not contain private key data")
		}
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > len(substr) && findSubstring(s, substr))
}

func findSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
