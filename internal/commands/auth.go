package commands

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/nerveband/youtube-api-cli/internal/auth"
	"github.com/nerveband/youtube-api-cli/internal/config"
	"github.com/nerveband/youtube-api-cli/internal/output"
	"github.com/spf13/cobra"
)

// newAuthCommand creates the auth command with subcommands
func newAuthCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "auth",
		Short: "Manage authentication",
		Long:  `Authenticate with YouTube API using OAuth 2.0 or service account credentials.`,
	}

	cmd.AddCommand(newAuthLoginCommand())
	cmd.AddCommand(newAuthLogoutCommand())
	cmd.AddCommand(newAuthStatusCommand())

	return cmd
}

// newAuthLoginCommand creates the 'auth login' subcommand
func newAuthLoginCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "login",
		Short: "Authenticate with YouTube API",
		Long: `Start OAuth 2.0 flow (opens browser) or load service account credentials.

For OAuth (default):
  Opens a browser window for Google account authorization.
  Tokens are stored in ~/.yt-api/tokens.json with secure permissions.

For service account:
  Loads credentials from the configured JSON file.
  Use --auth-type service-account or set YT_API_AUTH_TYPE=service-account.`,
		RunE: runAuthLogin,
	}
}

// newAuthLogoutCommand creates the 'auth logout' subcommand
func newAuthLogoutCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "logout",
		Short: "Clear stored authentication tokens",
		Long:  `Remove OAuth tokens from ~/.yt-api/tokens.json. Does not affect service account authentication.`,
		RunE:  runAuthLogout,
	}
}

// newAuthStatusCommand creates the 'auth status' subcommand
func newAuthStatusCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "Show current authentication status",
		Long:  `Display whether you're logged in, the authentication type, and available scopes.`,
		RunE:  runAuthStatus,
	}
}

func runAuthLogin(cmd *cobra.Command, args []string) error {
	ctx := context.Background()
	cfg := GetConfig()

	authType := cfg.DefaultAuth
	if authType == "" {
		authType = "oauth"
	}

	switch authType {
	case "oauth":
		return runOAuthLogin(ctx, cfg)
	case "service-account":
		return runServiceAccountLogin(ctx, cfg)
	default:
		stderr := os.Stderr
		if IsQuiet() {
			stderr = nil
		}
		output.HandleError(
			nil,
			fmt.Sprintf("Invalid auth type: %s (must be 'oauth' or 'service-account')", authType),
			output.ExitInputError,
			os.Stdout,
			stderr,
		)
		return fmt.Errorf("invalid auth type")
	}
}

func runOAuthLogin(ctx context.Context, cfg *config.Config) error {
	// Check for OAuth credentials
	clientID := cfg.OAuth.ClientID
	clientSecret := cfg.OAuth.ClientSecret

	if clientID == "" || clientSecret == "" {
		stderr := os.Stderr
		if IsQuiet() {
			stderr = nil
		}
		output.HandleError(
			nil,
			"OAuth credentials not configured. Please set oauth.client_id and oauth.client_secret in ~/.yt-api/config.yaml or use YT_API_CLIENT_ID and YT_API_CLIENT_SECRET environment variables.",
			output.ExitAuthError,
			os.Stdout,
			stderr,
		)
		return fmt.Errorf("missing OAuth credentials")
	}

	// Create OAuth config
	oauthConfig := auth.NewOAuthConfig(clientID, clientSecret)

	// Start OAuth flow
	if !IsQuiet() {
		fmt.Fprintf(os.Stderr, "Starting OAuth 2.0 authentication flow...\n")
	}

	token, err := auth.StartOAuthFlow(ctx, oauthConfig)
	if err != nil {
		stderr := os.Stderr
		if IsQuiet() {
			stderr = nil
		}
		output.HandleError(
			err,
			fmt.Sprintf("OAuth authentication failed: %v", err),
			output.ExitAuthError,
			os.Stdout,
			stderr,
		)
		return err
	}

	// Save token
	tokenPath := auth.OAuthTokenPath()
	if err := auth.SaveToken(tokenPath, token); err != nil {
		stderr := os.Stderr
		if IsQuiet() {
			stderr = nil
		}
		output.HandleError(
			err,
			fmt.Sprintf("Failed to save authentication token: %v", err),
			output.ExitAuthError,
			os.Stdout,
			stderr,
		)
		return err
	}

	// Output success
	result := map[string]interface{}{
		"status":     "authenticated",
		"auth_type":  "oauth",
		"token_path": tokenPath,
		"expires_at": token.Expiry.Format(time.RFC3339),
	}

	if !IsQuiet() {
		fmt.Fprintf(os.Stderr, "\nAuthentication successful!\n")
		fmt.Fprintf(os.Stderr, "Tokens saved to: %s\n", tokenPath)
	}

	return WriteOutput(result)
}

func runServiceAccountLogin(ctx context.Context, cfg *config.Config) error {
	credPath := cfg.ServiceAccount.CredentialsFile

	if credPath == "" {
		stderr := os.Stderr
		if IsQuiet() {
			stderr = nil
		}
		output.HandleError(
			nil,
			"Service account credentials file not configured. Please set service_account.credentials_file in ~/.yt-api/config.yaml, use YT_API_CREDENTIALS environment variable, or use --credentials flag.",
			output.ExitAuthError,
			os.Stdout,
			stderr,
		)
		return fmt.Errorf("missing service account credentials")
	}

	// Validate credentials file
	if err := auth.ValidateServiceAccountFile(credPath); err != nil {
		stderr := os.Stderr
		if IsQuiet() {
			stderr = nil
		}
		output.HandleError(
			err,
			fmt.Sprintf("Invalid service account credentials: %v", err),
			output.ExitAuthError,
			os.Stdout,
			stderr,
		)
		return err
	}

	// Try to create client to verify credentials work
	_, err := auth.GetServiceAccountClient(ctx, credPath)
	if err != nil {
		stderr := os.Stderr
		if IsQuiet() {
			stderr = nil
		}
		output.HandleError(
			err,
			fmt.Sprintf("Failed to authenticate with service account: %v", err),
			output.ExitAuthError,
			os.Stdout,
			stderr,
		)
		return err
	}

	// Output success
	result := map[string]interface{}{
		"status":           "authenticated",
		"auth_type":        "service-account",
		"credentials_file": credPath,
	}

	if !IsQuiet() {
		fmt.Fprintf(os.Stderr, "Service account authentication successful!\n")
		fmt.Fprintf(os.Stderr, "Using credentials from: %s\n", credPath)
	}

	return WriteOutput(result)
}

func runAuthLogout(cmd *cobra.Command, args []string) error {
	tokenPath := auth.OAuthTokenPath()

	// Check if token exists
	if _, err := os.Stat(tokenPath); os.IsNotExist(err) {
		if !IsQuiet() {
			fmt.Fprintf(os.Stderr, "Not logged in (no token file found)\n")
		}

		result := map[string]interface{}{
			"status":  "not_authenticated",
			"message": "No OAuth tokens to remove",
		}
		return WriteOutput(result)
	}

	// Delete token file
	if err := os.Remove(tokenPath); err != nil {
		stderr := os.Stderr
		if IsQuiet() {
			stderr = nil
		}
		output.HandleError(
			err,
			fmt.Sprintf("Failed to remove token file: %v", err),
			output.ExitGeneralError,
			os.Stdout,
			stderr,
		)
		return err
	}

	result := map[string]interface{}{
		"status":  "logged_out",
		"message": "OAuth tokens removed",
	}

	if !IsQuiet() {
		fmt.Fprintf(os.Stderr, "Logged out successfully\n")
		fmt.Fprintf(os.Stderr, "Removed token file: %s\n", tokenPath)
	}

	return WriteOutput(result)
}

func runAuthStatus(cmd *cobra.Command, args []string) error {
	ctx := context.Background()
	cfg := GetConfig()

	authType := cfg.DefaultAuth
	if authType == "" {
		authType = "oauth"
	}

	switch authType {
	case "oauth":
		return showOAuthStatus(ctx, cfg)
	case "service-account":
		return showServiceAccountStatus(ctx, cfg)
	default:
		result := map[string]interface{}{
			"status":    "error",
			"auth_type": authType,
			"message":   fmt.Sprintf("Invalid auth type: %s", authType),
		}
		return WriteOutput(result)
	}
}

func showOAuthStatus(ctx context.Context, cfg *config.Config) error {
	tokenPath := auth.OAuthTokenPath()

	// Check if token exists
	if _, err := os.Stat(tokenPath); os.IsNotExist(err) {
		result := map[string]interface{}{
			"status":     "not_authenticated",
			"auth_type":  "oauth",
			"token_path": tokenPath,
			"message":    "Not logged in. Run 'yt-api auth login' to authenticate.",
		}

		if !IsQuiet() {
			fmt.Fprintf(os.Stderr, "Not authenticated\n")
			fmt.Fprintf(os.Stderr, "Run 'yt-api auth login' to authenticate\n")
		}

		return WriteOutput(result)
	}

	// Try to load and validate token
	clientID := cfg.OAuth.ClientID
	clientSecret := cfg.OAuth.ClientSecret

	if clientID == "" || clientSecret == "" {
		result := map[string]interface{}{
			"status":    "error",
			"auth_type": "oauth",
			"message":   "OAuth credentials not configured",
		}
		return WriteOutput(result)
	}

	oauthConfig := auth.NewOAuthConfig(clientID, clientSecret)
	_, token, err := auth.GetOAuthClient(ctx, oauthConfig, tokenPath)

	if err != nil {
		result := map[string]interface{}{
			"status":     "error",
			"auth_type":  "oauth",
			"token_path": tokenPath,
			"message":    fmt.Sprintf("Token validation failed: %v", err),
		}

		if !IsQuiet() {
			fmt.Fprintf(os.Stderr, "Authentication error: %v\n", err)
			fmt.Fprintf(os.Stderr, "Run 'yt-api auth login' to re-authenticate\n")
		}

		return WriteOutput(result)
	}

	// Token is valid
	result := map[string]interface{}{
		"status":     "authenticated",
		"auth_type":  "oauth",
		"token_path": tokenPath,
		"expires_at": token.Expiry.Format(time.RFC3339),
		"scopes":     []string{"https://www.googleapis.com/auth/youtube"},
	}

	if !IsQuiet() {
		fmt.Fprintf(os.Stderr, "Authenticated with OAuth 2.0\n")
		fmt.Fprintf(os.Stderr, "Token expires: %s\n", token.Expiry.Format(time.RFC3339))
	}

	return WriteOutput(result)
}

func showServiceAccountStatus(ctx context.Context, cfg *config.Config) error {
	credPath := cfg.ServiceAccount.CredentialsFile

	if credPath == "" {
		result := map[string]interface{}{
			"status":    "not_configured",
			"auth_type": "service-account",
			"message":   "Service account credentials file not configured",
		}

		if !IsQuiet() {
			fmt.Fprintf(os.Stderr, "Service account not configured\n")
			fmt.Fprintf(os.Stderr, "Set service_account.credentials_file in config, use YT_API_CREDENTIALS env var, or use --credentials flag\n")
		}

		return WriteOutput(result)
	}

	// Validate credentials file
	if err := auth.ValidateServiceAccountFile(credPath); err != nil {
		result := map[string]interface{}{
			"status":           "error",
			"auth_type":        "service-account",
			"credentials_file": credPath,
			"message":          fmt.Sprintf("Credentials validation failed: %v", err),
		}

		if !IsQuiet() {
			fmt.Fprintf(os.Stderr, "Service account error: %v\n", err)
		}

		return WriteOutput(result)
	}

	// Try to create client
	_, err := auth.GetServiceAccountClient(ctx, credPath)
	if err != nil {
		result := map[string]interface{}{
			"status":           "error",
			"auth_type":        "service-account",
			"credentials_file": credPath,
			"message":          fmt.Sprintf("Failed to create client: %v", err),
		}

		if !IsQuiet() {
			fmt.Fprintf(os.Stderr, "Service account error: %v\n", err)
		}

		return WriteOutput(result)
	}

	result := map[string]interface{}{
		"status":           "authenticated",
		"auth_type":        "service-account",
		"credentials_file": credPath,
		"scopes":           []string{"https://www.googleapis.com/auth/youtube"},
	}

	if !IsQuiet() {
		fmt.Fprintf(os.Stderr, "Authenticated with service account\n")
		fmt.Fprintf(os.Stderr, "Credentials: %s\n", credPath)
	}

	return WriteOutput(result)
}
