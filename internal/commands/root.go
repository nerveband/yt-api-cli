package commands

import (
	"fmt"
	"os"
	"runtime"

	"github.com/nerveband/youtube-api-cli/internal/config"
	"github.com/nerveband/youtube-api-cli/internal/output"
	"github.com/nerveband/youtube-api-cli/internal/update"
	"github.com/spf13/cobra"
)

var (
	// Global flags
	configPath     string
	outputFmt      string
	authType       string
	credentials    string
	quiet          bool
	maxResults     int64
	pageToken      string
	allPages       bool
	dryRun         bool

	// Global config
	cfg *config.Config

	// Version information
	versionInfo = map[string]string{
		"version":   "dev",
		"commit":    "none",
		"buildDate": "unknown",
	}
)

// NewRootCommand creates the root command
func NewRootCommand() *cobra.Command {
	rootCmd := &cobra.Command{
		Use:   "yt-api",
		Short: "A CLI for the YouTube Data API v3",
		Long: `yt-api is a command-line interface for the YouTube Data API v3.
It's designed for LLM integration, automation, and scripts with JSON-first output,
structured errors, and flexible authentication.`,
		Example: `  # List your videos
  yt-api list videos --mine

  # Search for videos
  yt-api search --query "golang tutorial" --type video

  # Create a playlist (with dry-run preview)
  yt-api insert playlists --title "My Playlist" --dry-run
  yt-api insert playlists --title "My Playlist" --privacy unlisted

  # Upload a video
  yt-api upload video ./video.mp4 --title "My Video" --privacy unlisted

  # Get completion scripts
  yt-api completion bash > /etc/bash_completion.d/yt-api`,
		PersistentPreRunE: initConfig,
		SilenceErrors:     true, // We handle errors ourselves
		SilenceUsage:      true, // Don't show usage on errors
	}

	// Add documentation footer to help output
	rootCmd.SetHelpTemplate(rootCmd.HelpTemplate() + `
Documentation:
  Full docs:      https://github.com/nerveband/youtube-api-cli
  Report issues:  https://github.com/nerveband/youtube-api-cli/issues
  YouTube API:    https://developers.google.com/youtube/v3/docs
`)

	// Add update notification after command execution
	rootCmd.PersistentPostRun = func(cmd *cobra.Command, args []string) {
		// Skip for commands where notification is not appropriate
		skipCommands := map[string]bool{
			"upgrade": true,
			"version": true,
			"help":    true,
			"info":    true,
		}
		if skipCommands[cmd.Name()] {
			return
		}

		// Skip if quiet mode
		if quiet {
			return
		}

		// Check for updates (uses cache, non-blocking)
		cache, err := update.CheckForUpdate(versionInfo["version"], false)
		if err != nil {
			return // Silently ignore errors
		}

		// Show notification if update available
		if msg := update.GetNotificationMessage(cache); msg != "" {
			fmt.Fprintln(os.Stderr, "")
			fmt.Fprintln(os.Stderr, msg)
		}
	}

	// Define global flags
	rootCmd.PersistentFlags().StringVarP(&outputFmt, "output", "o", "", "Output format: json, yaml, csv, table (default from config)")
	rootCmd.PersistentFlags().BoolVarP(&quiet, "quiet", "q", false, "Suppress stderr messages")
	rootCmd.PersistentFlags().StringVar(&configPath, "config", "", "Path to config file (default: ~/.yt-api/config.yaml)")
	rootCmd.PersistentFlags().StringVar(&authType, "auth-type", "", "Auth method: oauth, service-account (default from config)")
	rootCmd.PersistentFlags().StringVar(&credentials, "credentials", "", "Path to service account credentials file (default from config)")
	rootCmd.PersistentFlags().Int64Var(&maxResults, "max-results", 0, "Maximum number of results to return (0 for API default)")
	rootCmd.PersistentFlags().StringVar(&pageToken, "page-token", "", "Page token for pagination")
	rootCmd.PersistentFlags().BoolVar(&allPages, "all-pages", false, "Automatically fetch all pages by following nextPageToken")
	rootCmd.PersistentFlags().BoolVar(&dryRun, "dry-run", false, "Validate inputs but don't make API calls (for write operations)")

	// Add subcommands
	rootCmd.AddCommand(newVersionCommand())
	rootCmd.AddCommand(newAuthCommand())
	rootCmd.AddCommand(newListCommand())
	rootCmd.AddCommand(newSearchCommand())
	rootCmd.AddCommand(newInsertCommand())
	rootCmd.AddCommand(newUpdateCommand())
	rootCmd.AddCommand(newDeleteCommand())
	rootCmd.AddCommand(newUploadCommand())
	rootCmd.AddCommand(newDownloadCommand())
	rootCmd.AddCommand(newRateCommand())
	rootCmd.AddCommand(newSetCommand())
	rootCmd.AddCommand(newUnsetCommand())
	rootCmd.AddCommand(newModerateCommand())
	rootCmd.AddCommand(newReportCommand())
	rootCmd.AddCommand(newUpgradeCommand())
	rootCmd.AddCommand(newInfoCommand())

	return rootCmd
}

func newVersionCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print version information",
		Long: `Print detailed version information including version number, git commit,
build date, and Go runtime version.`,
		Run: func(cmd *cobra.Command, args []string) {
			data := map[string]interface{}{
				"version":   versionInfo["version"],
				"commit":    versionInfo["commit"],
				"buildDate": versionInfo["buildDate"],
				"goVersion": runtime.Version(),
			}
			WriteOutput(data)
		},
	}
}

// SetVersionInfo sets the version information (called from main)
func SetVersionInfo(version, commit, buildDate string) {
	versionInfo["version"] = version
	versionInfo["commit"] = commit
	versionInfo["buildDate"] = buildDate
}

// initConfig initializes the configuration
func initConfig(cmd *cobra.Command, args []string) error {
	// Determine config path
	if configPath == "" {
		configPath = config.DefaultConfigPath()
	}

	// Load config from file
	var err error
	cfg, err = config.Load(configPath)
	if err != nil {
		return err
	}

	// Apply environment variable overrides
	cfg.ApplyEnvOverrides()

	// Apply command-line flag overrides
	if outputFmt != "" {
		cfg.DefaultOutput = outputFmt
	}
	if authType != "" {
		cfg.DefaultAuth = authType
	}
	if credentials != "" {
		cfg.ServiceAccount.CredentialsFile = credentials
	}

	// Validate output format
	validFormats := map[string]bool{
		"json":  true,
		"yaml":  true,
		"csv":   true,
		"table": true,
	}
	if !validFormats[cfg.DefaultOutput] {
		stderr := os.Stderr
		if quiet {
			stderr = nil
		}
		output.HandleError(
			nil,
			"Invalid output format: "+cfg.DefaultOutput,
			output.ExitInputError,
			os.Stdout,
			stderr,
		)
		os.Exit(output.ExitInputError)
	}

	return nil
}

// GetConfig returns the global configuration
func GetConfig() *config.Config {
	return cfg
}

// GetOutputFormat returns the configured output format
func GetOutputFormat() string {
	if cfg == nil {
		return "json"
	}
	return cfg.DefaultOutput
}

// IsQuiet returns whether quiet mode is enabled
func IsQuiet() bool {
	return quiet
}

// IsDryRun returns whether dry-run mode is enabled
func IsDryRun() bool {
	return dryRun
}

// WriteOutput writes data in the configured format to stdout
func WriteOutput(data interface{}) error {
	return output.Format(data, GetOutputFormat(), os.Stdout)
}
