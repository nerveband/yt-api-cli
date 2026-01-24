package commands

import (
	"context"
	"fmt"
	"os"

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
	// Watermark flags
	watermarkTimingType string
	watermarkOffsetMs   uint64
	watermarkDurationMs uint64

	// Moderate comment flags
	moderateBanAuthor bool

	// Report abuse flags
	reportSecondaryReasonID string
	reportComments          string
)

// newRateCommand creates the rate command
func newRateCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "rate <video-id> <rating>",
		Short: "Rate a video",
		Long: `Rate a video (like, dislike, none).

Rating values:
  like      Like the video
  dislike   Dislike the video
  none      Remove your rating

Examples:
  yt-api rate dQw4w9WgXcQ like
  yt-api rate dQw4w9WgXcQ none`,
		Args: cobra.ExactArgs(2),
		RunE: runRate,
	}

	return cmd
}

// newSetCommand creates the set command
func newSetCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "set <subcommand>",
		Short: "Set YouTube resources",
		Long: `Set YouTube resources such as channel watermarks.

Subcommands:
  watermark    Set channel watermark`,
		Args: cobra.MinimumNArgs(1),
	}

	cmd.AddCommand(newSetWatermarkCommand())

	return cmd
}

// newSetWatermarkCommand creates the set watermark subcommand
func newSetWatermarkCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "watermark <image-file>",
		Short: "Set channel watermark",
		Long: `Set a watermark image for the channel.

Examples:
  yt-api set watermark logo.png
  yt-api set watermark logo.png --timing-type offsetFromStart --offset-ms 15000`,
		Args: cobra.ExactArgs(1),
		RunE: runSetWatermark,
	}

	cmd.Flags().StringVar(&watermarkTimingType, "timing-type", "", "Timing type: offsetFromStart, offsetFromEnd")
	cmd.Flags().Uint64Var(&watermarkOffsetMs, "offset-ms", 0, "Offset in milliseconds")
	cmd.Flags().Uint64Var(&watermarkDurationMs, "duration-ms", 0, "Duration in milliseconds")

	return cmd
}

// newUnsetCommand creates the unset command
func newUnsetCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "unset <subcommand>",
		Short: "Unset YouTube resources",
		Long: `Unset YouTube resources such as channel watermarks.

Subcommands:
  watermark    Remove channel watermark`,
		Args: cobra.MinimumNArgs(1),
	}

	cmd.AddCommand(newUnsetWatermarkCommand())

	return cmd
}

// newUnsetWatermarkCommand creates the unset watermark subcommand
func newUnsetWatermarkCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "watermark",
		Short: "Remove channel watermark",
		Long: `Remove the watermark image from the channel.

Examples:
  yt-api unset watermark`,
		Args: cobra.NoArgs,
		RunE: runUnsetWatermark,
	}

	return cmd
}

// newModerateCommand creates the moderate command
func newModerateCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "moderate <subcommand>",
		Short: "Moderate YouTube resources",
		Long: `Moderate YouTube resources such as comments.

Subcommands:
  comment    Set comment moderation status`,
		Args: cobra.MinimumNArgs(1),
	}

	cmd.AddCommand(newModerateCommentCommand())

	return cmd
}

// newModerateCommentCommand creates the moderate comment subcommand
func newModerateCommentCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "comment <comment-id> [status]",
		Short: "Set comment moderation status",
		Long: `Set the moderation status of a comment.

Status values:
  heldForReview    Hold for review
  published        Publish the comment
  rejected         Reject the comment

Flags:
  --ban-author     Ban the comment author (can be used alone or with status)

Examples:
  yt-api moderate comment UgxKREWcD published
  yt-api moderate comment UgxKREWcD --ban-author
  yt-api moderate comment UgxKREWcD rejected --ban-author`,
		Args: cobra.RangeArgs(1, 2),
		RunE: runModerateComment,
	}

	cmd.Flags().BoolVar(&moderateBanAuthor, "ban-author", false, "Ban the comment author")

	return cmd
}

// newReportCommand creates the report command
func newReportCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "report <subcommand>",
		Short: "Report abuse on YouTube",
		Long: `Report abuse on YouTube resources.

Subcommands:
  video    Report a video for abuse`,
		Args: cobra.MinimumNArgs(1),
	}

	cmd.AddCommand(newReportVideoCommand())

	return cmd
}

// newReportVideoCommand creates the report video subcommand
func newReportVideoCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "video <video-id> <reason-id>",
		Short: "Report a video for abuse",
		Long: `Report a video for abuse.

Reason IDs include (but not limited to):
  spam             Spam or misleading
  violence         Violent or repulsive content
  hateful          Hateful or abusive content
  harmful          Harmful dangerous acts
  childAbuse       Child abuse
  infringesRights  Infringes my rights

Examples:
  yt-api report video dQw4w9WgXcQ spam
  yt-api report video dQw4w9WgXcQ violence --comments "Description here"`,
		Args: cobra.ExactArgs(2),
		RunE: runReportVideo,
	}

	cmd.Flags().StringVar(&reportSecondaryReasonID, "secondary-reason-id", "", "Secondary reason ID")
	cmd.Flags().StringVar(&reportComments, "comments", "", "Additional comments")

	return cmd
}

// runRate handles the rate command
func runRate(cmd *cobra.Command, args []string) error {
	videoID := args[0]
	rating := args[1]

	// Validate rating
	validRatings := map[string]bool{
		"like":    true,
		"dislike": true,
		"none":    true,
	}
	if !validRatings[rating] {
		stderr := os.Stderr
		if quiet {
			stderr = nil
		}
		output.HandleError(
			nil,
			fmt.Sprintf("Invalid rating: %s (must be like, dislike, or none)", rating),
			output.ExitInputError,
			os.Stdout,
			stderr,
		)
		exitFunc(output.ExitInputError)
	}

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

	// Create YouTube client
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

	// Execute rate API call
	call := ytClient.Service.Videos.Rate(videoID, rating)
	err = call.Do()
	if err != nil {
		stderr := os.Stderr
		if quiet {
			stderr = nil
		}
		apierror.HandleGoogleAPIError(err, os.Stdout, stderr)
		exitFunc(output.ExitAPIError)
	}

	// Output success message
	result := map[string]interface{}{
		"status":   "rated",
		"video_id": videoID,
		"rating":   rating,
	}
	return WriteOutput(result)
}

// runSetWatermark handles the set watermark command
func runSetWatermark(cmd *cobra.Command, args []string) error {
	imageFile := args[0]

	// Create upload handler (validate file before auth)
	var stdin os.File
	if imageFile == "-" {
		stdin = *os.Stdin
	}
	handler, err := upload.NewHandler(imageFile, &stdin)
	if err != nil {
		stderr := os.Stderr
		if quiet {
			stderr = nil
		}
		output.HandleError(
			err,
			fmt.Sprintf("Failed to read image file: %v", err),
			output.ExitInputError,
			os.Stdout,
			stderr,
		)
		exitFunc(output.ExitInputError)
	}
	defer handler.Close()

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

	// Create YouTube client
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

	// Build watermark settings
	watermarkSettings := &youtube.InvideoBranding{}

	// Set timing if provided
	if watermarkTimingType != "" {
		watermarkSettings.Timing = &youtube.InvideoTiming{
			Type: watermarkTimingType,
		}
		if watermarkOffsetMs > 0 {
			watermarkSettings.Timing.OffsetMs = watermarkOffsetMs
		}
		if watermarkDurationMs > 0 {
			watermarkSettings.Timing.DurationMs = watermarkDurationMs
		}
	}

	// Execute set watermark API call with media upload
	call := ytClient.Service.Watermarks.Set("", watermarkSettings)
	call.Media(handler.Reader, googleapi.ContentType(handler.ContentType))
	err = call.Do()
	if err != nil {
		stderr := os.Stderr
		if quiet {
			stderr = nil
		}
		apierror.HandleGoogleAPIError(err, os.Stdout, stderr)
		exitFunc(output.ExitAPIError)
	}

	// Output success message
	result := map[string]interface{}{
		"status":     "watermark_set",
		"image_file": imageFile,
	}
	if watermarkTimingType != "" {
		result["timing_type"] = watermarkTimingType
	}
	if watermarkOffsetMs > 0 {
		result["offset_ms"] = watermarkOffsetMs
	}
	if watermarkDurationMs > 0 {
		result["duration_ms"] = watermarkDurationMs
	}
	return WriteOutput(result)
}

// runUnsetWatermark handles the unset watermark command
func runUnsetWatermark(cmd *cobra.Command, args []string) error {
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

	// Create YouTube client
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

	// Execute unset watermark API call
	call := ytClient.Service.Watermarks.Unset("")
	err = call.Do()
	if err != nil {
		stderr := os.Stderr
		if quiet {
			stderr = nil
		}
		apierror.HandleGoogleAPIError(err, os.Stdout, stderr)
		exitFunc(output.ExitAPIError)
	}

	// Output success message
	result := map[string]interface{}{
		"status": "watermark_unset",
	}
	return WriteOutput(result)
}

// runModerateComment handles the moderate comment command
func runModerateComment(cmd *cobra.Command, args []string) error {
	commentID := args[0]
	var status string

	// If status is provided, use it; otherwise it must be ban-author only
	if len(args) > 1 {
		status = args[1]
		// Validate status
		validStatuses := map[string]bool{
			"heldForReview": true,
			"published":     true,
			"rejected":      true,
		}
		if !validStatuses[status] {
			stderr := os.Stderr
			if quiet {
				stderr = nil
			}
			output.HandleError(
				nil,
				fmt.Sprintf("Invalid status: %s (must be heldForReview, published, or rejected)", status),
				output.ExitInputError,
				os.Stdout,
				stderr,
			)
			exitFunc(output.ExitInputError)
		}
	} else if !moderateBanAuthor {
		stderr := os.Stderr
		if quiet {
			stderr = nil
		}
		output.HandleError(
			nil,
			"Either status or --ban-author flag is required",
			output.ExitInputError,
			os.Stdout,
			stderr,
		)
		exitFunc(output.ExitInputError)
	}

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

	// Create YouTube client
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

	// Execute moderate comment API call
	call := ytClient.Service.Comments.SetModerationStatus([]string{commentID}, status)
	if moderateBanAuthor {
		call = call.BanAuthor(true)
	}
	err = call.Do()
	if err != nil {
		stderr := os.Stderr
		if quiet {
			stderr = nil
		}
		apierror.HandleGoogleAPIError(err, os.Stdout, stderr)
		exitFunc(output.ExitAPIError)
	}

	// Output success message
	result := map[string]interface{}{
		"status":     "moderated",
		"comment_id": commentID,
	}
	if status != "" {
		result["moderation_status"] = status
	}
	if moderateBanAuthor {
		result["ban_author"] = true
	}
	return WriteOutput(result)
}

// runReportVideo handles the report video command
func runReportVideo(cmd *cobra.Command, args []string) error {
	videoID := args[0]
	reasonID := args[1]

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

	// Create YouTube client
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

	// Build video abuse report
	report := &youtube.VideoAbuseReport{
		VideoId:  videoID,
		ReasonId: reasonID,
	}
	if reportSecondaryReasonID != "" {
		report.SecondaryReasonId = reportSecondaryReasonID
	}
	if reportComments != "" {
		report.Comments = reportComments
	}

	// Execute report abuse API call
	call := ytClient.Service.Videos.ReportAbuse(report)
	err = call.Do()
	if err != nil {
		stderr := os.Stderr
		if quiet {
			stderr = nil
		}
		apierror.HandleGoogleAPIError(err, os.Stdout, stderr)
		exitFunc(output.ExitAPIError)
	}

	// Output success message
	result := map[string]interface{}{
		"status":    "reported",
		"video_id":  videoID,
		"reason_id": reasonID,
	}
	if reportSecondaryReasonID != "" {
		result["secondary_reason_id"] = reportSecondaryReasonID
	}
	if reportComments != "" {
		result["comments"] = reportComments
	}
	return WriteOutput(result)
}
