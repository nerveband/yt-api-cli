package update

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/creativeprojects/go-selfupdate"
)

const (
	// GitHub repository information
	repoOwner = "nerveband"
	repoName  = "yt-api-cli"

	// Cache duration (24 hours)
	cacheDuration = 24 * time.Hour
)

// UpdateCache stores the cached update check result
type UpdateCache struct {
	LastCheck      time.Time `json:"last_check"`
	LatestVersion  string    `json:"latest_version"`
	CurrentVersion string    `json:"current_version"`
}

// getCachePath returns the path to the update cache file
func getCachePath() string {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(homeDir, ".yt-api", "cache", "update_check.json")
}

// LoadCache loads the update cache from disk
func LoadCache() (*UpdateCache, error) {
	cachePath := getCachePath()
	if cachePath == "" {
		return nil, fmt.Errorf("could not determine cache path")
	}

	data, err := os.ReadFile(cachePath)
	if err != nil {
		return nil, err
	}

	var cache UpdateCache
	if err := json.Unmarshal(data, &cache); err != nil {
		return nil, err
	}

	return &cache, nil
}

// saveCache saves the update cache to disk
func saveCache(cache *UpdateCache) error {
	cachePath := getCachePath()
	if cachePath == "" {
		return fmt.Errorf("could not determine cache path")
	}

	// Ensure cache directory exists
	cacheDir := filepath.Dir(cachePath)
	if err := os.MkdirAll(cacheDir, 0700); err != nil {
		return fmt.Errorf("failed to create cache directory: %w", err)
	}

	data, err := json.MarshalIndent(cache, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal cache: %w", err)
	}

	if err := os.WriteFile(cachePath, data, 0600); err != nil {
		return fmt.Errorf("failed to write cache: %w", err)
	}

	return nil
}

// CheckForUpdate checks for updates, using cache unless forceCheck is true
// Returns the cache (with update info) and any error
func CheckForUpdate(currentVersion string, forceCheck bool) (*UpdateCache, error) {
	// Try to load existing cache
	cache, err := LoadCache()
	if err == nil && cache != nil && !forceCheck {
		// Check if cache is still valid (less than 24 hours old)
		if time.Since(cache.LastCheck) < cacheDuration {
			// Update current version in case it changed
			cache.CurrentVersion = currentVersion
			return cache, nil
		}
	}

	// Cache is stale or doesn't exist, check for updates
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	source, err := selfupdate.NewGitHubSource(selfupdate.GitHubConfig{})
	if err != nil {
		return nil, fmt.Errorf("failed to create update source: %w", err)
	}

	// Same validator as "yt-api upgrade", so only installable releases are announced
	updater, err := selfupdate.NewUpdater(selfupdate.Config{
		Source:    source,
		Validator: &selfupdate.ChecksumValidator{UniqueFilename: "checksums.txt"},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create updater: %w", err)
	}

	latest, found, err := updater.DetectLatest(
		ctx,
		selfupdate.NewRepositorySlug(repoOwner, repoName),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to check for updates: %w", err)
	}

	latestVersion := ""
	if found {
		latestVersion = latest.Version()
	}

	// Create and save new cache
	newCache := &UpdateCache{
		LastCheck:      time.Now(),
		LatestVersion:  latestVersion,
		CurrentVersion: currentVersion,
	}

	// Save cache (ignore errors, caching is best-effort)
	_ = saveCache(newCache)

	return newCache, nil
}

// IsUpdateAvailable checks if an update is available based on cached data
func IsUpdateAvailable(cache *UpdateCache) bool {
	if cache == nil || cache.LatestVersion == "" {
		return false
	}
	return IsNewerVersion(cache.LatestVersion, cache.CurrentVersion)
}

// IsNewerVersion compares two version strings and returns true if latest > current
func IsNewerVersion(latest, current string) bool {
	if current == "dev" || current == "" {
		return false // Can't compare dev versions
	}
	if latest == "" {
		return false
	}

	// Strip 'v' prefix if present
	latest = strings.TrimPrefix(latest, "v")
	current = strings.TrimPrefix(current, "v")

	// Simple string comparison for semantic versions
	// For more robust comparison, you could use a semver library
	return latest > current
}

// GetNotificationMessage returns a message to display if an update is available
func GetNotificationMessage(cache *UpdateCache) string {
	if cache == nil || !IsUpdateAvailable(cache) {
		return ""
	}

	return fmt.Sprintf(
		"Update available: %s -> %s (run 'yt-api upgrade' to update)",
		cache.CurrentVersion,
		cache.LatestVersion,
	)
}

// CheckForUpdateAsync performs update check in background and returns immediately
// The result is stored in cache for later retrieval
func CheckForUpdateAsync(currentVersion string) {
	go func() {
		_, _ = CheckForUpdate(currentVersion, false)
	}()
}
