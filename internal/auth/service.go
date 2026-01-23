package auth

import (
	"context"
	"fmt"
	"net/http"
	"os"

	"golang.org/x/oauth2/google"
	"google.golang.org/api/youtube/v3"
)

// GetServiceAccountClient creates an HTTP client using service account credentials
// The credentialsPath should point to a JSON key file downloaded from Google Cloud Console
func GetServiceAccountClient(ctx context.Context, credentialsPath string) (*http.Client, error) {
	// Read credentials file
	credentialsJSON, err := os.ReadFile(credentialsPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("service account credentials file not found: %s", credentialsPath)
		}
		return nil, fmt.Errorf("failed to read service account credentials: %w", err)
	}

	// Parse credentials and create JWT config
	// We intentionally don't expose credential details in errors
	config, err := google.JWTConfigFromJSON(credentialsJSON, youtube.YoutubeScope)
	if err != nil {
		// Don't expose credential content in error message
		return nil, fmt.Errorf("failed to parse service account credentials from %s: invalid JSON format or missing required fields", credentialsPath)
	}

	// Create HTTP client with service account credentials
	client := config.Client(ctx)

	return client, nil
}

// ValidateServiceAccountFile checks if a service account file exists and is readable
// Returns an error with helpful message if validation fails
func ValidateServiceAccountFile(path string) error {
	if path == "" {
		return fmt.Errorf("service account credentials file path is empty")
	}

	info, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("service account credentials file not found: %s\nPlease check the path or set YT_API_CREDENTIALS environment variable", path)
		}
		return fmt.Errorf("cannot access service account credentials file: %w", err)
	}

	if info.IsDir() {
		return fmt.Errorf("service account credentials path is a directory, not a file: %s", path)
	}

	// Check if file is readable
	file, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("cannot read service account credentials file: %w", err)
	}
	file.Close()

	return nil
}
