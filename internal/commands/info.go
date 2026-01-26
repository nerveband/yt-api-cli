package commands

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/nerveband/youtube-api-cli/internal/auth"
	"github.com/nerveband/youtube-api-cli/internal/config"
	"github.com/nerveband/youtube-api-cli/internal/update"
	"github.com/spf13/cobra"
	"golang.org/x/oauth2"
	"google.golang.org/api/option"
	"google.golang.org/api/youtube/v3"
)

func newInfoCommand() *cobra.Command {
	var testConnectivity bool
	var testPermissions bool

	cmd := &cobra.Command{
		Use:   "info",
		Short: "Show diagnostic information about yt-api",
		Long: `Display comprehensive diagnostic information about yt-api including
version, configuration, authentication status, file paths, and optionally
test API connectivity and permissions.

This command is useful for troubleshooting and for LLM agents to understand
the current state of the CLI.`,
		Example: `  # Show basic diagnostic info
  yt-api info

  # Test API connectivity
  yt-api info --test-connectivity

  # Test credential permissions
  yt-api info --test-permissions

  # Full diagnostic with all tests
  yt-api info --test-connectivity --test-permissions`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runInfo(testConnectivity, testPermissions)
		},
	}

	cmd.Flags().BoolVar(&testConnectivity, "test-connectivity", false, "Test YouTube API connectivity")
	cmd.Flags().BoolVar(&testPermissions, "test-permissions", false, "Test what operations credentials can perform")

	return cmd
}

func runInfo(testConnectivity, testPermissions bool) error {
	info := buildInfoOutput(testConnectivity, testPermissions)
	return WriteOutput(info)
}

func buildInfoOutput(testConnectivity, testPermissions bool) map[string]interface{} {
	info := make(map[string]interface{})

	// Version information
	info["version"] = map[string]interface{}{
		"version":    versionInfo["version"],
		"commit":     versionInfo["commit"],
		"build_date": versionInfo["buildDate"],
		"go_version": runtime.Version(),
		"os":         runtime.GOOS,
		"arch":       runtime.GOARCH,
	}

	// Configuration information
	info["config"] = buildConfigInfo()

	// Authentication information
	info["auth"] = buildAuthInfo()

	// File paths
	info["paths"] = buildPathsInfo()

	// Connectivity test (if requested)
	if testConnectivity {
		info["connectivity"] = buildConnectivityInfo()
	} else {
		info["connectivity"] = map[string]interface{}{
			"tested": false,
		}
	}

	// Permissions test (if requested)
	if testPermissions {
		info["permissions"] = buildPermissionsInfo()
	} else {
		info["permissions"] = map[string]interface{}{
			"tested": false,
		}
	}

	// Update information
	info["update"] = buildUpdateInfo()

	return info
}

func buildConfigInfo() map[string]interface{} {
	configPath := config.DefaultConfigPath()
	configExists := fileExistsCheck(configPath)

	result := map[string]interface{}{
		"path":   configPath,
		"exists": configExists,
	}

	if cfg != nil {
		result["auth_type"] = cfg.DefaultAuth
		result["output_format"] = cfg.DefaultOutput
	}

	return result
}

func buildAuthInfo() map[string]interface{} {
	result := map[string]interface{}{}

	if cfg == nil {
		result["status"] = "not_configured"
		return result
	}

	authType := cfg.DefaultAuth
	if authType == "" {
		authType = "oauth"
	}
	result["type"] = authType

	switch authType {
	case "oauth":
		tokenPath := auth.OAuthTokenPath()
		result["token_path"] = tokenPath

		if fileExistsCheck(tokenPath) {
			// Try to read token to get expiry
			token, err := loadOAuthToken(tokenPath)
			if err != nil {
				result["status"] = "error"
				result["error"] = err.Error()
			} else {
				if token.Expiry.IsZero() {
					result["status"] = "authenticated"
				} else if token.Expiry.Before(time.Now()) {
					result["status"] = "expired"
					result["expires_at"] = token.Expiry.Format(time.RFC3339)
				} else {
					result["status"] = "authenticated"
					result["expires_at"] = token.Expiry.Format(time.RFC3339)
				}
			}
		} else {
			result["status"] = "not_authenticated"
		}

	case "service-account":
		credPath := cfg.ServiceAccount.CredentialsFile
		result["credentials_path"] = credPath

		if credPath == "" {
			result["status"] = "not_configured"
		} else if fileExistsCheck(credPath) {
			result["status"] = "configured"
		} else {
			result["status"] = "file_not_found"
		}
	}

	return result
}

func buildPathsInfo() map[string]interface{} {
	homeDir, _ := os.UserHomeDir()
	baseDir := filepath.Join(homeDir, ".yt-api")

	return map[string]interface{}{
		"config_file":      config.DefaultConfigPath(),
		"token_file":       auth.OAuthTokenPath(),
		"cache_dir":        filepath.Join(baseDir, "cache"),
		"update_cache":     filepath.Join(baseDir, "cache", "update_check.json"),
	}
}

func buildConnectivityInfo() map[string]interface{} {
	result := map[string]interface{}{
		"tested": true,
	}

	// Try to make a simple API call (list video categories - doesn't require auth)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	start := time.Now()

	// Create YouTube service without auth for public endpoint test
	service, err := youtube.NewService(ctx, option.WithAPIKey(""))
	if err != nil {
		// Try with HTTP client
		client := &http.Client{Timeout: 10 * time.Second}
		resp, err := client.Get("https://www.googleapis.com/youtube/v3/videoCategories?part=snippet&regionCode=US&key=")
		if err != nil {
			result["reachable"] = false
			result["error"] = fmt.Sprintf("Failed to reach YouTube API: %v", err)
			return result
		}
		defer resp.Body.Close()

		latency := time.Since(start)

		// Even without a valid API key, we should get a response (error 400/403)
		if resp.StatusCode == 400 || resp.StatusCode == 403 || resp.StatusCode == 200 {
			result["reachable"] = true
			result["latency_ms"] = latency.Milliseconds()
		} else {
			result["reachable"] = false
			result["error"] = fmt.Sprintf("Unexpected status code: %d", resp.StatusCode)
		}
		return result
	}

	// If we have credentials, try authenticated request
	if cfg != nil && cfg.OAuth.ClientID != "" {
		authMgr := auth.NewManager(cfg)
		httpClient, err := authMgr.GetHTTPClient(ctx)
		if err == nil {
			service, err = youtube.NewService(ctx, option.WithHTTPClient(httpClient))
			if err == nil {
				// Try to list video categories (low quota cost)
				call := service.VideoCategories.List([]string{"snippet"}).RegionCode("US")
				_, err = call.Do()
				latency := time.Since(start)

				if err != nil {
					result["reachable"] = true
					result["authenticated"] = false
					result["latency_ms"] = latency.Milliseconds()
					result["error"] = err.Error()
				} else {
					result["reachable"] = true
					result["authenticated"] = true
					result["latency_ms"] = latency.Milliseconds()
				}
				return result
			}
		}
	}

	// Fallback: just check network reachability
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Head("https://www.googleapis.com")
	latency := time.Since(start)

	if err != nil {
		result["reachable"] = false
		result["error"] = err.Error()
	} else {
		defer resp.Body.Close()
		result["reachable"] = true
		result["latency_ms"] = latency.Milliseconds()
	}

	return result
}

func buildPermissionsInfo() map[string]interface{} {
	result := map[string]interface{}{
		"tested": true,
	}

	if cfg == nil {
		result["error"] = "Configuration not loaded"
		return result
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	authMgr := auth.NewManager(cfg)
	httpClient, err := authMgr.GetHTTPClient(ctx)
	if err != nil {
		result["authenticated"] = false
		result["error"] = err.Error()
		return result
	}

	service, err := youtube.NewService(ctx, option.WithHTTPClient(httpClient))
	if err != nil {
		result["error"] = fmt.Sprintf("Failed to create YouTube service: %v", err)
		return result
	}

	result["authenticated"] = true
	results := make(map[string]interface{})

	// Test: Read public videos (list video categories)
	_, err = service.VideoCategories.List([]string{"snippet"}).RegionCode("US").Do()
	if err != nil {
		results["read_public"] = map[string]interface{}{
			"allowed": false,
			"error":   err.Error(),
		}
	} else {
		results["read_public"] = map[string]interface{}{
			"allowed": true,
		}
	}

	// Test: Read own channel (requires authentication)
	channelResp, err := service.Channels.List([]string{"snippet"}).Mine(true).Do()
	if err != nil {
		results["read_own_channel"] = map[string]interface{}{
			"allowed": false,
			"error":   err.Error(),
		}
	} else {
		results["read_own_channel"] = map[string]interface{}{
			"allowed": true,
		}
		if len(channelResp.Items) > 0 {
			results["read_own_channel"].(map[string]interface{})["channel_title"] = channelResp.Items[0].Snippet.Title
		}
	}

	// Test: Read own videos
	_, err = service.Channels.List([]string{"contentDetails"}).Mine(true).Do()
	if err != nil {
		results["read_own_videos"] = map[string]interface{}{
			"allowed": false,
			"error":   err.Error(),
		}
	} else {
		results["read_own_videos"] = map[string]interface{}{
			"allowed": true,
		}
	}

	result["results"] = results
	return result
}

func buildUpdateInfo() map[string]interface{} {
	currentVersion := versionInfo["version"]
	result := map[string]interface{}{
		"current_version": currentVersion,
	}

	// Try to get cached update info
	cache, err := update.LoadCache()
	if err == nil && cache != nil {
		result["latest_version"] = cache.LatestVersion
		result["update_available"] = update.IsNewerVersion(cache.LatestVersion, currentVersion)
		result["last_check"] = cache.LastCheck.Format(time.RFC3339)
	} else {
		result["latest_version"] = "unknown"
		result["update_available"] = false
		result["cache_error"] = "No cached update information available"
	}

	return result
}

// loadOAuthToken loads and parses the OAuth token file
func loadOAuthToken(path string) (*oauth2.Token, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var token oauth2.Token
	if err := json.Unmarshal(data, &token); err != nil {
		return nil, err
	}

	return &token, nil
}

// fileExistsCheck checks if a file exists
func fileExistsCheck(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
