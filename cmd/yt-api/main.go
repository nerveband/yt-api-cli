package main

import (
	"github.com/nerveband/yt-api/internal/commands"
	"github.com/nerveband/yt-api/internal/output"
)

func main() {
	rootCmd := commands.NewRootCommand()

	if err := rootCmd.Execute(); err != nil {
		output.HandleErrorAndExit(err, err.Error(), output.ExitGeneralError)
	}
}
