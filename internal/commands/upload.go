package commands

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/nerveband/youtube-api-cli/internal/apierror"
	"github.com/nerveband/youtube-api-cli/internal/auth"
	"github.com/nerveband/youtube-api-cli/internal/client"
	"github.com/nerveband/youtube-api-cli/internal/output"
	"github.com/nerveband/youtube-api-cli/internal/upload"
	"github.com/spf13/cobra"
	"google.golang.org/api/googleapi"
	"google.golang.org/api/youtube/v3"
)

var (
	// Upload flags - Video
	uploadTitle       string
	uploadDescription string
	uploadPrivacy     string
	uploadCategoryID  string
	uploadTags        string

	// Upload flags - Thumbnail and Caption
	uploadVideoID string

	// Upload flags - Caption
	uploadLanguage string
	uploadName     string
)

// newUploadCommand creates the upload command
func newUploadCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "upload <subcommand> <file>",
		Short: "Upload files to YouTube",
		Long: `Upload files to YouTube such as videos, thumbnails, and captions.

Subcommands:
  video       Upload a video file
  thumbnail   Upload a thumbnail image
  caption     Upload a caption/subtitle file

The file parameter can be:
  - A file path (e.g., ./video.mp4)
  - "-" for stdin
  - A URL (e.g., https://example.com/video.mp4)`,
		Args: cobra.MinimumNArgs(1),
	}

	// Add subcommands
	cmd.AddCommand(newUploadVideoCommand())
	cmd.AddCommand(newUploadThumbnailCommand())
	cmd.AddCommand(newUploadCaptionCommand())

	return cmd
}

// newUploadVideoCommand creates the video upload subcommand
func newUploadVideoCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "video <file>",
		Short: "Upload a video file",
		Long: `Upload a video file to YouTube with metadata.

Examples:
  yt-api upload video ./video.mp4 --title "My Video" --privacy unlisted
  cat video.mp4 | yt-api upload video - --title "Piped Video"
  yt-api upload video https://example.com/video.mp4 --title "From URL"`,
		Args: cobra.ExactArgs(1),
		RunE: runUploadVideo,
	}

	cmd.Flags().StringVar(&uploadTitle, "title", "", "Video title (required)")
	cmd.Flags().StringVar(&uploadDescription, "description", "", "Video description")
	cmd.Flags().StringVar(&uploadPrivacy, "privacy", "private", "Privacy status (public, private, unlisted)")
	cmd.Flags().StringVar(&uploadCategoryID, "category-id", "22", "Video category ID (default: 22 = People & Blogs)")
	cmd.Flags().StringVar(&uploadTags, "tags", "", "Comma-separated list of tags")

	cmd.MarkFlagRequired("title")

	return cmd
}

// newUploadThumbnailCommand creates the thumbnail upload subcommand
func newUploadThumbnailCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "thumbnail <file>",
		Short: "Upload a thumbnail image",
		Long: `Upload a thumbnail image for a video.

Examples:
  yt-api upload thumbnail ./thumb.jpg --video-id VIDxxx`,
		Args: cobra.ExactArgs(1),
		RunE: runUploadThumbnail,
	}

	cmd.Flags().StringVar(&uploadVideoID, "video-id", "", "Video ID (required)")
	cmd.MarkFlagRequired("video-id")

	return cmd
}

// newUploadCaptionCommand creates the caption upload subcommand
func newUploadCaptionCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "caption <file>",
		Short: "Upload a caption/subtitle file",
		Long: `Upload a caption or subtitle file for a video.

Examples:
  yt-api upload caption ./en.srt --video-id VIDxxx --language en`,
		Args: cobra.ExactArgs(1),
		RunE: runUploadCaption,
	}

	cmd.Flags().StringVar(&uploadVideoID, "video-id", "", "Video ID (required)")
	cmd.Flags().StringVar(&uploadLanguage, "language", "", "Caption language (required)")
	cmd.Flags().StringVar(&uploadName, "name", "", "Caption track name")

	cmd.MarkFlagRequired("video-id")
	cmd.MarkFlagRequired("language")

	return cmd
}

// runUploadVideo handles video upload
func runUploadVideo(cmd *cobra.Command, args []string) error {
	filePath := args[0]

	// Handle dry-run mode
	if IsDryRun() {
		result := map[string]interface{}{
			"dry_run":   true,
			"message":   fmt.Sprintf("Would upload video from: %s", filePath),
			"resource":  "videos",
			"operation": "upload",
			"parameters": map[string]interface{}{
				"file":        filePath,
				"title":       uploadTitle,
				"description": uploadDescription,
				"privacy":     uploadPrivacy,
				"categoryId":  uploadCategoryID,
				"tags":        uploadTags,
			},
		}
		return WriteOutput(result)
	}

	// Create upload handler (validate file before auth)
	var stdin os.File
	if filePath == "-" {
		stdin = *os.Stdin
	}
	handler, err := upload.NewHandler(filePath, &stdin)
	if err != nil {
		stderr := os.Stderr
		if quiet {
			stderr = nil
		}
		output.HandleError(
			err,
			fmt.Sprintf("Failed to read file: %v", err),
			output.ExitInputError,
			os.Stdout,
			stderr,
		)
		exitFunc(output.ExitInputError)
	}
	defer handler.Close()

	// Get authenticated client
	ctx := context.Background()
	ytClient, err := getAuthenticatedClient(ctx)
	if err != nil {
		return err
	}

	// Create video resource
	video := &youtube.Video{
		Snippet: &youtube.VideoSnippet{
			Title:       uploadTitle,
			Description: uploadDescription,
			CategoryId:  uploadCategoryID,
		},
		Status: &youtube.VideoStatus{
			PrivacyStatus: uploadPrivacy,
		},
	}

	if uploadTags != "" {
		video.Snippet.Tags = strings.Split(uploadTags, ",")
	}

	// Create progress reporter
	stderr := os.Stderr
	if quiet {
		stderr = nil
	}
	progress := upload.NewProgressReporter(stderr, handler.Size, quiet)

	// Create upload call
	call := ytClient.Service.Videos.Insert([]string{"snippet", "status"}, video)
	call.Media(handler.Reader, googleapi.ContentType(handler.ContentType))

	// Set up progress callback
	call.ProgressUpdater(func(current, total int64) {
		progress.Update(current)
	})

	// Execute upload
	result, err := call.Do()
	if err != nil {
		progress.Error(err)
		apierror.HandleGoogleAPIError(err, os.Stdout, stderr)
		exitFunc(output.ExitAPIError)
	}

	progress.Complete()

	// Output result
	return WriteOutput(result)
}

// runUploadThumbnail handles thumbnail upload
func runUploadThumbnail(cmd *cobra.Command, args []string) error {
	filePath := args[0]

	// Handle dry-run mode
	if IsDryRun() {
		result := map[string]interface{}{
			"dry_run":   true,
			"message":   fmt.Sprintf("Would upload thumbnail from %s for video: %s", filePath, uploadVideoID),
			"resource":  "thumbnails",
			"operation": "upload",
			"parameters": map[string]interface{}{
				"file":    filePath,
				"videoId": uploadVideoID,
			},
		}
		return WriteOutput(result)
	}

	// Create upload handler (validate file before auth)
	var stdin os.File
	if filePath == "-" {
		stdin = *os.Stdin
	}
	handler, err := upload.NewHandler(filePath, &stdin)
	if err != nil {
		stderr := os.Stderr
		if quiet {
			stderr = nil
		}
		output.HandleError(
			err,
			fmt.Sprintf("Failed to read file: %v", err),
			output.ExitInputError,
			os.Stdout,
			stderr,
		)
		exitFunc(output.ExitInputError)
	}
	defer handler.Close()

	// Get authenticated client
	ctx := context.Background()
	ytClient, err := getAuthenticatedClient(ctx)
	if err != nil {
		return err
	}

	// Create progress reporter
	stderr := os.Stderr
	if quiet {
		stderr = nil
	}
	progress := upload.NewProgressReporter(stderr, handler.Size, quiet)

	// Create upload call
	call := ytClient.Service.Thumbnails.Set(uploadVideoID)
	call.Media(handler.Reader, googleapi.ContentType(handler.ContentType))

	// Set up progress callback
	call.ProgressUpdater(func(current, total int64) {
		progress.Update(current)
	})

	// Execute upload
	result, err := call.Do()
	if err != nil {
		progress.Error(err)
		apierror.HandleGoogleAPIError(err, os.Stdout, stderr)
		exitFunc(output.ExitAPIError)
	}

	progress.Complete()

	// Output result
	return WriteOutput(result)
}

// runUploadCaption handles caption upload
func runUploadCaption(cmd *cobra.Command, args []string) error {
	filePath := args[0]

	// Handle dry-run mode
	if IsDryRun() {
		result := map[string]interface{}{
			"dry_run":   true,
			"message":   fmt.Sprintf("Would upload caption from %s for video: %s", filePath, uploadVideoID),
			"resource":  "captions",
			"operation": "upload",
			"parameters": map[string]interface{}{
				"file":     filePath,
				"videoId":  uploadVideoID,
				"language": uploadLanguage,
				"name":     uploadName,
			},
		}
		return WriteOutput(result)
	}

	// Create upload handler (validate file before auth)
	var stdin os.File
	if filePath == "-" {
		stdin = *os.Stdin
	}
	handler, err := upload.NewHandler(filePath, &stdin)
	if err != nil {
		stderr := os.Stderr
		if quiet {
			stderr = nil
		}
		output.HandleError(
			err,
			fmt.Sprintf("Failed to read file: %v", err),
			output.ExitInputError,
			os.Stdout,
			stderr,
		)
		exitFunc(output.ExitInputError)
	}
	defer handler.Close()

	// Get authenticated client
	ctx := context.Background()
	ytClient, err := getAuthenticatedClient(ctx)
	if err != nil {
		return err
	}

	// Create caption resource
	caption := &youtube.Caption{
		Snippet: &youtube.CaptionSnippet{
			VideoId:  uploadVideoID,
			Language: uploadLanguage,
			Name:     uploadName,
		},
	}

	// Create progress reporter
	stderr := os.Stderr
	if quiet {
		stderr = nil
	}
	progress := upload.NewProgressReporter(stderr, handler.Size, quiet)

	// Create upload call
	call := ytClient.Service.Captions.Insert([]string{"snippet"}, caption)
	call.Media(handler.Reader, googleapi.ContentType(handler.ContentType))

	// Set up progress callback
	call.ProgressUpdater(func(current, total int64) {
		progress.Update(current)
	})

	// Execute upload
	result, err := call.Do()
	if err != nil {
		progress.Error(err)
		apierror.HandleGoogleAPIError(err, os.Stdout, stderr)
		exitFunc(output.ExitAPIError)
	}

	progress.Complete()

	// Output result
	return WriteOutput(result)
}

// getAuthenticatedClient creates an authenticated YouTube client
func getAuthenticatedClient(ctx context.Context) (*client.Client, error) {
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

	return ytClient, nil
}
