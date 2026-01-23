package auth

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/oauth2"
)

func TestOAuthTokenPath(t *testing.T) {
	path := OAuthTokenPath()
	if path == "" {
		t.Error("OAuthTokenPath returned empty string")
	}

	// Should end with .yt-api/tokens.json
	if !filepath.IsAbs(path) {
		t.Errorf("OAuthTokenPath should return absolute path, got: %s", path)
	}
	if filepath.Base(filepath.Dir(path)) != ".yt-api" {
		t.Errorf("OAuthTokenPath should be in .yt-api directory, got: %s", path)
	}
	if filepath.Base(path) != "tokens.json" {
		t.Errorf("OAuthTokenPath should be tokens.json, got: %s", path)
	}
}

func TestSaveAndLoadToken(t *testing.T) {
	// Create a temporary directory for testing
	tmpDir := t.TempDir()
	tokenPath := filepath.Join(tmpDir, "tokens.json")

	// Create a test token
	token := &oauth2.Token{
		AccessToken:  "test-access-token",
		RefreshToken: "test-refresh-token",
		TokenType:    "Bearer",
	}

	// Save token
	err := SaveToken(tokenPath, token)
	if err != nil {
		t.Fatalf("Failed to save token: %v", err)
	}

	// Check file permissions (should be 0600)
	info, err := os.Stat(tokenPath)
	if err != nil {
		t.Fatalf("Failed to stat token file: %v", err)
	}
	mode := info.Mode().Perm()
	if mode != 0600 {
		t.Errorf("Token file permissions should be 0600, got: %o", mode)
	}

	// Load token
	loaded, err := loadToken(tokenPath)
	if err != nil {
		t.Fatalf("Failed to load token: %v", err)
	}

	// Verify token contents
	if loaded.AccessToken != token.AccessToken {
		t.Errorf("AccessToken mismatch: got %s, want %s", loaded.AccessToken, token.AccessToken)
	}
	if loaded.RefreshToken != token.RefreshToken {
		t.Errorf("RefreshToken mismatch: got %s, want %s", loaded.RefreshToken, token.RefreshToken)
	}
	if loaded.TokenType != token.TokenType {
		t.Errorf("TokenType mismatch: got %s, want %s", loaded.TokenType, token.TokenType)
	}
}

func TestLoadTokenNotFound(t *testing.T) {
	tmpDir := t.TempDir()
	tokenPath := filepath.Join(tmpDir, "nonexistent.json")

	_, err := loadToken(tokenPath)
	if err == nil {
		t.Error("Expected error when loading non-existent token file")
	}
	if !os.IsNotExist(err) {
		t.Errorf("Expected os.IsNotExist error, got: %v", err)
	}
}

func TestNewOAuthConfig(t *testing.T) {
	clientID := "test-client-id"
	clientSecret := "test-client-secret"

	config := NewOAuthConfig(clientID, clientSecret)

	if config == nil {
		t.Fatal("NewOAuthConfig returned nil")
	}

	if config.ClientID != clientID {
		t.Errorf("ClientID mismatch: got %s, want %s", config.ClientID, clientID)
	}

	if config.ClientSecret != clientSecret {
		t.Errorf("ClientSecret mismatch: got %s, want %s", config.ClientSecret, clientSecret)
	}

	// Check redirect URL
	expectedRedirectURL := "http://localhost:8080"
	if len(config.RedirectURL) == 0 || config.RedirectURL != expectedRedirectURL {
		t.Errorf("RedirectURL should be %s, got %s", expectedRedirectURL, config.RedirectURL)
	}

	// Check scopes - should include YouTube scope
	if len(config.Scopes) == 0 {
		t.Error("Scopes should not be empty")
	}

	// Check endpoint
	if config.Endpoint.AuthURL == "" || config.Endpoint.TokenURL == "" {
		t.Error("OAuth endpoint URLs should not be empty")
	}
}

func TestGetOAuthClient(t *testing.T) {
	// This is a basic test - we can't fully test OAuth flow without a real server
	clientID := "test-client-id"
	clientSecret := "test-client-secret"

	config := NewOAuthConfig(clientID, clientSecret)

	// Create a test token
	tmpDir := t.TempDir()
	tokenPath := filepath.Join(tmpDir, "tokens.json")
	token := &oauth2.Token{
		AccessToken:  "test-access-token",
		RefreshToken: "test-refresh-token",
		TokenType:    "Bearer",
	}
	err := SaveToken(tokenPath, token)
	if err != nil {
		t.Fatalf("Failed to save test token: %v", err)
	}

	// Load token and create client
	loaded, err := loadToken(tokenPath)
	if err != nil {
		t.Fatalf("Failed to load token: %v", err)
	}

	client := config.Client(context.Background(), loaded)
	if client == nil {
		t.Error("OAuth client should not be nil")
	}
}

func TestDeleteToken(t *testing.T) {
	// Create a temporary token file
	tmpDir := t.TempDir()
	tokenPath := filepath.Join(tmpDir, "tokens.json")
	token := &oauth2.Token{
		AccessToken: "test-token",
	}
	err := SaveToken(tokenPath, token)
	if err != nil {
		t.Fatalf("Failed to create test token: %v", err)
	}

	// Verify file exists
	if _, err := os.Stat(tokenPath); os.IsNotExist(err) {
		t.Fatal("Token file should exist")
	}

	// Delete token
	err = deleteToken(tokenPath)
	if err != nil {
		t.Fatalf("Failed to delete token: %v", err)
	}

	// Verify file is deleted
	if _, err := os.Stat(tokenPath); !os.IsNotExist(err) {
		t.Error("Token file should be deleted")
	}
}

func TestDeleteTokenNotFound(t *testing.T) {
	tmpDir := t.TempDir()
	tokenPath := filepath.Join(tmpDir, "nonexistent.json")

	// Should not error when deleting non-existent file
	err := deleteToken(tokenPath)
	if err != nil {
		t.Errorf("Deleting non-existent token should not error, got: %v", err)
	}
}
