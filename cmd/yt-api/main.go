package main

import (
	"github.com/nerveband/youtube-api-cli/internal/commands"
	"github.com/nerveband/youtube-api-cli/internal/output"
)

// Version information - set via ldflags at build time
var (
	version   = "dev"
	commit    = "none"
	buildDate = "unknown"
)

func main() {
	// Set version info for commands package
	commands.SetVersionInfo(version, commit, buildDate)

	rootCmd := commands.NewRootCommand()

	if err := rootCmd.Execute(); err != nil {
		output.HandleErrorAndExit(err, err.Error(), output.ExitGeneralError)
	}
}
