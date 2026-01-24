package auth

import (
	"context"
	"fmt"
	"net/http"
	"os"

	"github.com/nerveband/youtube-api-cli/internal/config"
)

// Manager handles authentication for the YouTube API client
type Manager struct {
	config *config.Config
}

// NewManager creates a new authentication manager
func NewManager(cfg *config.Config) *Manager {
	return &Manager{
		config: cfg,
	}
}

// GetHTTPClient returns an authenticated HTTP client based on the configured auth type
// It handles both OAuth and service account authentication
func (m *Manager) GetHTTPClient(ctx context.Context) (*http.Client, error) {
	authType := m.config.DefaultAuth
	if authType == "" {
		authType = "oauth"
	}

	switch authType {
	case "oauth":
		return m.getOAuthClient(ctx)
	case "service-account":
		return m.getServiceAccountClient(ctx)
	default:
		return nil, fmt.Errorf("invalid auth type: %s (must be 'oauth' or 'service-account')", authType)
	}
}

// getOAuthClient returns an OAuth authenticated HTTP client
func (m *Manager) getOAuthClient(ctx context.Context) (*http.Client, error) {
	// Check OAuth credentials
	clientID := m.config.OAuth.ClientID
	clientSecret := m.config.OAuth.ClientSecret

	if clientID == "" || clientSecret == "" {
		return nil, fmt.Errorf("OAuth credentials not configured. Please set oauth.client_id and oauth.client_secret in ~/.yt-api/config.yaml or use YT_API_CLIENT_ID and YT_API_CLIENT_SECRET environment variables")
	}

	// Create OAuth config
	oauthConfig := NewOAuthConfig(clientID, clientSecret)

	// Get token path
	tokenPath := OAuthTokenPath()

	// Get OAuth client (will load existing token or fail if not logged in)
	client, _, err := GetOAuthClient(ctx, oauthConfig, tokenPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("not authenticated. Run 'yt-api auth login' to authenticate")
		}
		return nil, fmt.Errorf("authentication failed: %w. Try running 'yt-api auth login' to re-authenticate", err)
	}

	return client, nil
}

// getServiceAccountClient returns a service account authenticated HTTP client
func (m *Manager) getServiceAccountClient(ctx context.Context) (*http.Client, error) {
	credPath := m.config.ServiceAccount.CredentialsFile

	if credPath == "" {
		return nil, fmt.Errorf("service account credentials not configured. Please set service_account.credentials_file in ~/.yt-api/config.yaml or use YT_API_CREDENTIALS environment variable")
	}

	// Validate credentials file
	if err := ValidateServiceAccountFile(credPath); err != nil {
		return nil, err
	}

	// Get service account client
	client, err := GetServiceAccountClient(ctx, credPath)
	if err != nil {
		return nil, fmt.Errorf("failed to authenticate with service account: %w", err)
	}

	return client, nil
}
