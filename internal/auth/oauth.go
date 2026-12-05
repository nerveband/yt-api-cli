package auth

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	"google.golang.org/api/youtube/v3"
)

const (
	// OAuth redirect URI for local server. Uses the loopback IP instead of "localhost",
	// so it always matches the address the callback server binds to (no IPv6 ::1 mismatch).
	redirectURL = "http://127.0.0.1:8080"
)

// OAuthTokenPath returns the default path to store OAuth tokens
func OAuthTokenPath() string {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(homeDir, ".yt-api", "tokens.json")
}

// NewOAuthConfig creates a new OAuth2 configuration for YouTube API
func NewOAuthConfig(clientID, clientSecret string) *oauth2.Config {
	return &oauth2.Config{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		RedirectURL:  redirectURL,
		Scopes: []string{
			youtube.YoutubeScope, // Full YouTube API access
		},
		Endpoint: google.Endpoint,
	}
}

// SaveToken saves an OAuth token to a file with 0600 permissions
func SaveToken(path string, token *oauth2.Token) error {
	// Ensure directory exists
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("failed to create token directory: %w", err)
	}

	// Marshal token to JSON
	data, err := json.MarshalIndent(token, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal token: %w", err)
	}

	// Write to file with restricted permissions
	if err := os.WriteFile(path, data, 0600); err != nil {
		return fmt.Errorf("failed to write token file: %w", err)
	}

	return nil
}

// loadToken loads an OAuth token from a file
func loadToken(path string) (*oauth2.Token, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var token oauth2.Token
	if err := json.Unmarshal(data, &token); err != nil {
		return nil, fmt.Errorf("failed to unmarshal token: %w", err)
	}

	return &token, nil
}

// deleteToken removes the OAuth token file
func deleteToken(path string) error {
	err := os.Remove(path)
	if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to delete token file: %w", err)
	}
	return nil
}

// generateStateToken generates a cryptographically random state token for OAuth CSRF protection
func generateStateToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("failed to generate random state: %w", err)
	}
	return base64.URLEncoding.EncodeToString(b), nil
}

// StartOAuthFlow initiates the OAuth 2.0 browser flow
// It starts a local server, opens the browser for authorization,
// exchanges the code for tokens, and saves them to disk
func StartOAuthFlow(ctx context.Context, config *oauth2.Config) (*oauth2.Token, error) {
	// Generate cryptographically random state for CSRF protection
	state, err := generateStateToken()
	if err != nil {
		return nil, fmt.Errorf("failed to generate state token: %w", err)
	}
	// PKCE (RFC 7636): an intercepted authorization code cannot be redeemed without the verifier
	verifier := oauth2.GenerateVerifier()
	authURL := config.AuthCodeURL(state, oauth2.AccessTypeOffline, oauth2.S256ChallengeOption(verifier))

	// Channel to receive authorization code
	codeCh := make(chan string, 1)
	errCh := make(chan error, 1)

	// Create a new ServeMux to avoid conflicts with global handlers
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// Check for error from OAuth provider
		if errParam := r.URL.Query().Get("error"); errParam != "" {
			errCh <- fmt.Errorf("OAuth error: %s", errParam)
			fmt.Fprintf(w, "Authorization failed: %s\n", errParam)
			return
		}

		// Verify state
		if r.URL.Query().Get("state") != state {
			errCh <- fmt.Errorf("invalid state parameter")
			fmt.Fprintf(w, "Authorization failed: invalid state\n")
			return
		}

		// Get authorization code
		code := r.URL.Query().Get("code")
		if code == "" {
			errCh <- fmt.Errorf("no authorization code received")
			fmt.Fprintf(w, "Authorization failed: no code received\n")
			return
		}

		codeCh <- code
		fmt.Fprintf(w, "Authorization successful! You can close this window and return to the terminal.\n")
	})

	// Start local HTTP server to receive callback.
	// Bind to the loopback interface only, so the callback is not reachable from the network.
	server := &http.Server{
		Addr:    "127.0.0.1:8080",
		Handler: mux,
	}

	// Start server in background
	go func() {
		if err := server.ListenAndServe(); err != http.ErrServerClosed {
			errCh <- fmt.Errorf("failed to start local server: %w", err)
		}
	}()

	// Open browser
	fmt.Printf("Opening browser for authorization...\n")
	fmt.Printf("If the browser doesn't open automatically, visit this URL:\n%s\n\n", authURL)

	// Try to open browser (best effort)
	_ = openBrowser(authURL)

	// Wait for authorization code or error
	var code string
	select {
	case code = <-codeCh:
		// Success
	case err := <-errCh:
		server.Shutdown(ctx)
		return nil, err
	case <-ctx.Done():
		server.Shutdown(ctx)
		return nil, ctx.Err()
	}

	// Shutdown server
	if err := server.Shutdown(ctx); err != nil {
		return nil, fmt.Errorf("failed to shutdown server: %w", err)
	}

	// Exchange authorization code for token
	token, err := config.Exchange(ctx, code, oauth2.VerifierOption(verifier))
	if err != nil {
		return nil, fmt.Errorf("failed to exchange authorization code: %w", err)
	}

	return token, nil
}

// GetOAuthClient returns an HTTP client with OAuth credentials
// If tokenPath is provided and token exists, it loads and uses it
// The client automatically refreshes expired tokens
func GetOAuthClient(ctx context.Context, config *oauth2.Config, tokenPath string) (*http.Client, *oauth2.Token, error) {
	// Try to load existing token
	token, err := loadToken(tokenPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil, fmt.Errorf("not logged in: no token found at %s", tokenPath)
		}
		return nil, nil, fmt.Errorf("failed to load token: %w", err)
	}

	// Create token source that auto-refreshes
	tokenSource := config.TokenSource(ctx, token)

	// Get a fresh token (will refresh if needed)
	freshToken, err := tokenSource.Token()
	if err != nil {
		return nil, nil, fmt.Errorf("failed to refresh token: %w", err)
	}

	// If token was refreshed, save it
	if freshToken.AccessToken != token.AccessToken {
		if err := SaveToken(tokenPath, freshToken); err != nil {
			// Log warning but don't fail
			fmt.Fprintf(os.Stderr, "Warning: failed to save refreshed token: %v\n", err)
		}
	}

	// Create HTTP client with token
	client := oauth2.NewClient(ctx, tokenSource)

	return client, freshToken, nil
}

// openBrowser attempts to open the default browser with the given URL
// Best effort - doesn't return error if it fails
func openBrowser(url string) error {
	// Try different commands based on OS
	var cmd string
	var args []string

	// Detect OS and use appropriate command
	switch {
	case fileExists("/usr/bin/open"): // macOS
		cmd = "open"
		args = []string{url}
	case fileExists("/usr/bin/xdg-open"): // Linux
		cmd = "xdg-open"
		args = []string{url}
	case fileExists("/mnt/c/Windows/System32/cmd.exe"): // WSL
		cmd = "/mnt/c/Windows/System32/cmd.exe"
		args = []string{"/c", "start", url}
	default:
		// Can't detect browser command
		return fmt.Errorf("could not detect how to open browser")
	}

	// Execute command
	proc, err := os.StartProcess(cmd, append([]string{cmd}, args...), &os.ProcAttr{
		Files: []*os.File{nil, nil, nil},
	})
	if err != nil {
		return err
	}

	// Release process (don't wait for it)
	proc.Release()
	return nil
}

// fileExists checks if a file exists
func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
