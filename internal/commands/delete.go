package commands

import (
	"context"
	"fmt"
	"os"

	"github.com/nerveband/youtube-api-cli/internal/apierror"
	"github.com/nerveband/youtube-api-cli/internal/auth"
	"github.com/nerveband/youtube-api-cli/internal/client"
	"github.com/nerveband/youtube-api-cli/internal/output"
	"github.com/spf13/cobra"
)

var (
	// Delete flags
	deleteID string
)

// validDeleteResources lists all valid resources for the delete command
var validDeleteResources = map[string]bool{
	"playlists":        true,
	"playlist-items":   true,
	"videos":           true,
	"captions":         true,
	"channel-sections": true,
	"comments":         true,
	"subscriptions":    true,
}

// newDeleteCommand creates the delete command
func newDeleteCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "delete <resource>",
		Short: "Delete YouTube resources",
		Long: `Delete YouTube resources such as playlists, videos, comments, etc.

Resources:
  playlists         Delete a playlist
  playlist-items    Delete a playlist item
  videos            Delete a video
  captions          Delete captions
  channel-sections  Delete a channel section
  comments          Delete a comment
  subscriptions     Delete a subscription

WARNING: Delete operations are permanent and cannot be undone.
This command is designed for automation and does not prompt for confirmation.`,
		Example: `  # Delete a playlist
  yt-api delete playlists --id PLxxx

  # Delete a video
  yt-api delete videos --id VIDxxx

  # Use --dry-run to preview before deleting
  yt-api delete videos --id VIDxxx --dry-run`,
		Args: cobra.ExactArgs(1),
		RunE: runDelete,
	}

	// Flags
	cmd.Flags().StringVar(&deleteID, "id", "", "ID of the resource to delete (required)")

	return cmd
}

func runDelete(cmd *cobra.Command, args []string) error {
	resource := args[0]

	// Validate resource
	if !validDeleteResources[resource] {
		stderr := os.Stderr
		if quiet {
			stderr = nil
		}
		output.HandleError(
			nil,
			fmt.Sprintf("Invalid resource: %s", resource),
			output.ExitInputError,
			os.Stdout,
			stderr,
		)
		exitFunc(output.ExitInputError)
	}

	// Validate ID is provided
	if deleteID == "" {
		stderr := os.Stderr
		if quiet {
			stderr = nil
		}
		output.HandleError(
			nil,
			"ID is required for delete operation",
			output.ExitInputError,
			os.Stdout,
			stderr,
		)
		exitFunc(output.ExitInputError)
	}

	// Handle dry-run mode
	if IsDryRun() {
		result := map[string]interface{}{
			"dry_run":   true,
			"message":   fmt.Sprintf("Would delete %s: %s", resource, deleteID),
			"resource":  resource,
			"operation": "delete",
			"parameters": map[string]interface{}{
				"id": deleteID,
			},
		}
		return WriteOutput(result)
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

	// Execute delete operation based on resource
	switch resource {
	case "playlists":
		err = deletePlaylist(ytClient)
	case "playlist-items":
		err = deletePlaylistItem(ytClient)
	case "videos":
		err = deleteVideo(ytClient)
	case "captions":
		err = deleteCaption(ytClient)
	case "channel-sections":
		err = deleteChannelSection(ytClient)
	case "comments":
		err = deleteComment(ytClient)
	case "subscriptions":
		err = deleteSubscription(ytClient)
	default:
		return fmt.Errorf("resource not implemented: %s", resource)
	}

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
		"status":  "deleted",
		"id":      deleteID,
		"resource": resource,
	}
	return WriteOutput(result)
}

// deletePlaylist deletes a playlist
func deletePlaylist(ytClient *client.Client) error {
	return ytClient.Service.Playlists.Delete(deleteID).Do()
}

// deletePlaylistItem deletes a playlist item
func deletePlaylistItem(ytClient *client.Client) error {
	return ytClient.Service.PlaylistItems.Delete(deleteID).Do()
}

// deleteVideo deletes a video
func deleteVideo(ytClient *client.Client) error {
	return ytClient.Service.Videos.Delete(deleteID).Do()
}

// deleteCaption deletes a caption track
func deleteCaption(ytClient *client.Client) error {
	return ytClient.Service.Captions.Delete(deleteID).Do()
}

// deleteChannelSection deletes a channel section
func deleteChannelSection(ytClient *client.Client) error {
	return ytClient.Service.ChannelSections.Delete(deleteID).Do()
}

// deleteComment deletes a comment
func deleteComment(ytClient *client.Client) error {
	return ytClient.Service.Comments.Delete(deleteID).Do()
}

// deleteSubscription deletes a subscription
func deleteSubscription(ytClient *client.Client) error {
	return ytClient.Service.Subscriptions.Delete(deleteID).Do()
}
