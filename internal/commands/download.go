package commands

import (
	"context"
	"fmt"
	"io"
	"os"

	"github.com/nerveband/youtube-api-cli/internal/apierror"
	"github.com/nerveband/youtube-api-cli/internal/auth"
	"github.com/nerveband/youtube-api-cli/internal/client"
	"github.com/nerveband/youtube-api-cli/internal/output"
	"github.com/spf13/cobra"
)

var (
	// Download flags
	downloadCaptionID string
	downloadOutput    string
	downloadFormat    string
)

// newDownloadCommand creates the download command
func newDownloadCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "download <subcommand>",
		Short: "Download files from YouTube",
		Long: `Download files from YouTube such as captions.

Subcommands:
  caption     Download a caption/subtitle file`,
		Args: cobra.MinimumNArgs(1),
	}

	// Add subcommands
	cmd.AddCommand(newDownloadCaptionCommand())

	return cmd
}

// newDownloadCaptionCommand creates the caption download subcommand
func newDownloadCaptionCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "caption",
		Short: "Download a caption/subtitle file",
		Long: `Download a caption or subtitle file from YouTube.

Examples:
  yt-api download caption --caption-id CAPxxx --output captions.srt
  yt-api download caption --caption-id CAPxxx --output -  # stdout`,
		RunE: runDownloadCaption,
	}

	cmd.Flags().StringVar(&downloadCaptionID, "caption-id", "", "Caption ID (required)")
	cmd.Flags().StringVar(&downloadOutput, "output", "-", "Output file path (or - for stdout)")
	cmd.Flags().StringVar(&downloadFormat, "format", "srt", "Caption format (srt, sbv, vtt)")

	cmd.MarkFlagRequired("caption-id")

	return cmd
}

// runDownloadCaption handles caption download
func runDownloadCaption(cmd *cobra.Command, args []string) error {
	// Get authenticated client
	ctx := context.Background()
	authManager := auth.NewManager(cfg)
	httpClient, err := authManager.GetHTTPClient(ctx)
	if err != nil {
		stderr := os.Stderr
		if quiet {
			stderr = nil
		}
		output.HandleError(
			err,
			"Authentication failed",
			output.ExitAuthError,
			os.Stdout,
			stderr,
		)
		exitFunc(output.ExitAuthError)
	}

	ytClient, err := client.NewClient(ctx, httpClient)
	if err != nil {
		stderr := os.Stderr
		if quiet {
			stderr = nil
		}
		output.HandleError(
			err,
			"Failed to create YouTube client",
			output.ExitAPIError,
			os.Stdout,
			stderr,
		)
		exitFunc(output.ExitAPIError)
	}

	// Create download call
	call := ytClient.Service.Captions.Download(downloadCaptionID)

	// Set format if specified
	if downloadFormat != "" {
		call.Tfmt(downloadFormat)
	}

	// Execute download
	stderr := os.Stderr
	if quiet {
		stderr = nil
	}

	resp, err := call.Download()
	if err != nil {
		apierror.HandleGoogleAPIError(err, os.Stdout, stderr)
		exitFunc(output.ExitAPIError)
	}
	defer resp.Body.Close()

	// Write to output
	var writer io.Writer
	var file *os.File

	if downloadOutput == "-" {
		// Write to stdout
		writer = os.Stdout
	} else {
		// Write to file
		file, err = os.Create(downloadOutput)
		if err != nil {
			output.HandleError(
				err,
				fmt.Sprintf("Failed to create output file: %v", err),
				output.ExitInputError,
				os.Stdout,
				stderr,
			)
			exitFunc(output.ExitInputError)
		}
		defer file.Close()
		writer = file
	}

	// Copy content
	_, err = io.Copy(writer, resp.Body)
	if err != nil {
		output.HandleError(
			err,
			fmt.Sprintf("Failed to write caption data: %v", err),
			output.ExitAPIError,
			os.Stdout,
			stderr,
		)
		exitFunc(output.ExitAPIError)
	}

	// If writing to a file, output success message as JSON
	if downloadOutput != "-" {
		result := map[string]interface{}{
			"success": true,
			"message": fmt.Sprintf("Caption downloaded to %s", downloadOutput),
			"captionId": downloadCaptionID,
			"format": downloadFormat,
		}
		return WriteOutput(result)
	}

	return nil
}
