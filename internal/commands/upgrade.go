package commands

import (
	"context"
	"fmt"
	"runtime"

	"github.com/creativeprojects/go-selfupdate"
	"github.com/nerveband/youtube-api-cli/internal/update"
	"github.com/spf13/cobra"
)

// GitHub repository information
const (
	repoOwner = "nerveband"
	repoName  = "yt-api-cli"
)

func newUpgradeCommand() *cobra.Command {
	var checkOnly bool

	cmd := &cobra.Command{
		Use:   "upgrade",
		Short: "Upgrade to the latest version",
		Long: `Check for and install the latest version from GitHub releases.

This command connects to GitHub to check for newer releases of yt-api.
If a newer version is available, it downloads the appropriate binary
for your operating system and architecture, validates the checksum,
and replaces the current binary.`,
		Example: `  # Check for updates and install if available
  yt-api upgrade

  # Only check for updates without installing
  yt-api upgrade --check`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runUpgrade(checkOnly)
		},
	}

	cmd.Flags().BoolVar(&checkOnly, "check", false, "Only check for updates, don't install")

	return cmd
}

func runUpgrade(checkOnly bool) error {
	currentVersion := versionInfo["version"]
	fmt.Printf("Current version: %s\n", currentVersion)

	// First, try to show cached info if available
	if cache, err := update.LoadCache(); err == nil && cache != nil {
		if cache.LatestVersion != "" && cache.LatestVersion != currentVersion {
			fmt.Printf("Cached latest version: %s (checking for newer...)\n", cache.LatestVersion)
		}
	}

	fmt.Printf("Checking for updates...\n")

	// Force a fresh check and update the cache
	_, _ = update.CheckForUpdate(currentVersion, true)

	// Create GitHub source (no auth needed for public repos)
	source, err := selfupdate.NewGitHubSource(selfupdate.GitHubConfig{})
	if err != nil {
		return fmt.Errorf("failed to create update source: %w", err)
	}

	// Create updater with checksum validation: the downloaded binary must match
	// its SHA256 entry in the release's checksums.txt, otherwise the update is aborted.
	// A release without checksums.txt is rejected.
	updater, err := selfupdate.NewUpdater(selfupdate.Config{
		Source:    source,
		Validator: &selfupdate.ChecksumValidator{UniqueFilename: "checksums.txt"},
	})
	if err != nil {
		return fmt.Errorf("failed to create updater: %w", err)
	}

	// Check for latest release
	latest, found, err := updater.DetectLatest(
		context.Background(),
		selfupdate.NewRepositorySlug(repoOwner, repoName),
	)
	if err != nil {
		return fmt.Errorf("failed to check for updates: %w", err)
	}

	if !found {
		fmt.Println("No releases found on GitHub")
		return nil
	}

	// Compare versions
	// Handle "dev" version - always consider it upgradeable
	if currentVersion != "dev" && latest.LessOrEqual(currentVersion) {
		fmt.Printf("Already up to date (latest: %s)\n", latest.Version())
		return nil
	}

	fmt.Printf("New version available: %s\n", latest.Version())

	// If check-only mode, stop here
	if checkOnly {
		fmt.Println("\nRun 'yt-api upgrade' without --check to install the update")
		return nil
	}

	// Download and install
	fmt.Printf("Downloading for %s/%s...\n", runtime.GOOS, runtime.GOARCH)

	exe, err := selfupdate.ExecutablePath()
	if err != nil {
		return fmt.Errorf("failed to get executable path: %w", err)
	}

	if err := updater.UpdateTo(context.Background(), latest, exe); err != nil {
		return fmt.Errorf("failed to update: %w", err)
	}

	fmt.Printf("Successfully upgraded to %s\n", latest.Version())
	return nil
}
