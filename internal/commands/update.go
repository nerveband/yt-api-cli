package commands

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/nerveband/youtube-api-cli/internal/apierror"
	"github.com/nerveband/youtube-api-cli/internal/auth"
	"github.com/nerveband/youtube-api-cli/internal/client"
	"github.com/nerveband/youtube-api-cli/internal/output"
	"github.com/spf13/cobra"
	"google.golang.org/api/youtube/v3"
)

var (
	// Update flags
	updatePart        string
	updateInput       string
	updateID          string
	updateTitle       string
	updateDescription string
	updatePrivacy     string
	updateCategoryID  string
	updateTags        string
	updateCommentText string
)

// validUpdateResources lists all valid resources for the update command
var validUpdateResources = map[string]bool{
	"playlists":        true,
	"playlist-items":   true,
	"videos":           true,
	"captions":         true,
	"channel-sections": true,
	"channels":         true,
	"comments":         true,
}

// newUpdateCommand creates the update command
func newUpdateCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "update <resource>",
		Short: "Update YouTube resources",
		Long: `Update YouTube resources such as playlists, videos, etc.

Resources:
  playlists         Update a playlist
  playlist-items    Update a playlist item
  videos            Update video metadata
  captions          Update captions
  channel-sections  Update channel sections
  channels          Update channel metadata
  comments          Update a comment`,
		Example: `  # Update a playlist title
  yt-api update playlists --id PLxxx --title "New Title"

  # Update video metadata
  yt-api update videos --id VIDxxx --title "Updated" --privacy public

  # Use --dry-run to preview the operation
  yt-api update videos --id VIDxxx --title "Test" --dry-run`,
		Args: cobra.ExactArgs(1),
		RunE: runUpdate,
	}

	// Common flags
	cmd.Flags().StringVar(&updatePart, "part", "", "Comma-separated list of resource parts (auto-detected if not specified)")
	cmd.Flags().StringVar(&updateInput, "input", "", "Path to JSON file with request body (or - for stdin)")
	cmd.Flags().StringVar(&updateID, "id", "", "ID of the resource to update")

	// Resource flags
	cmd.Flags().StringVar(&updateTitle, "title", "", "Title of the resource")
	cmd.Flags().StringVar(&updateDescription, "description", "", "Description of the resource")
	cmd.Flags().StringVar(&updatePrivacy, "privacy", "", "Privacy status (public, private, unlisted)")
	cmd.Flags().StringVar(&updateCategoryID, "category-id", "", "Video category ID")
	cmd.Flags().StringVar(&updateTags, "tags", "", "Comma-separated list of tags")
	cmd.Flags().StringVar(&updateCommentText, "text", "", "Comment text")

	return cmd
}

func runUpdate(cmd *cobra.Command, args []string) error {
	resource := args[0]

	// Validate resource
	if !validUpdateResources[resource] {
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

	// Handle dry-run mode
	if IsDryRun() {
		return handleUpdateDryRun(resource)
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

	// Execute update operation based on resource
	var result interface{}
	switch resource {
	case "playlists":
		result, err = updatePlaylist(ytClient)
	case "playlist-items":
		result, err = updatePlaylistItem(ytClient)
	case "videos":
		result, err = updateVideo(ytClient)
	case "channels":
		result, err = updateChannel(ytClient)
	case "comments":
		result, err = updateComment(ytClient)
	case "captions":
		result, err = updateCaption(ytClient)
	case "channel-sections":
		result, err = updateChannelSection(ytClient)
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

	// Output result
	return WriteOutput(result)
}

// readUpdateInputData reads JSON data from either a file or stdin
func readUpdateInputData(input string) ([]byte, error) {
	if input == "-" {
		return io.ReadAll(os.Stdin)
	}
	return os.ReadFile(input)
}

// updatePlaylist updates a playlist
func updatePlaylist(ytClient *client.Client) (*youtube.Playlist, error) {
	// Load from JSON if provided
	var playlist *youtube.Playlist
	if updateInput != "" {
		data, err := readUpdateInputData(updateInput)
		if err != nil {
			return nil, fmt.Errorf("failed to read input: %w", err)
		}

		playlist = &youtube.Playlist{}
		if err := json.Unmarshal(data, playlist); err != nil {
			return nil, fmt.Errorf("failed to parse JSON: %w", err)
		}
	} else {
		playlist = &youtube.Playlist{
			Snippet: &youtube.PlaylistSnippet{},
			Status:  &youtube.PlaylistStatus{},
		}
	}

	// Override with flags
	if updateID != "" {
		playlist.Id = updateID
	}

	if updateTitle != "" {
		if playlist.Snippet == nil {
			playlist.Snippet = &youtube.PlaylistSnippet{}
		}
		playlist.Snippet.Title = updateTitle
	}

	if updateDescription != "" {
		if playlist.Snippet == nil {
			playlist.Snippet = &youtube.PlaylistSnippet{}
		}
		playlist.Snippet.Description = updateDescription
	}

	if updatePrivacy != "" {
		if playlist.Status == nil {
			playlist.Status = &youtube.PlaylistStatus{}
		}
		playlist.Status.PrivacyStatus = updatePrivacy
	}

	// Validate required fields
	if playlist.Id == "" {
		stderr := os.Stderr
		if quiet {
			stderr = nil
		}
		output.HandleError(
			nil,
			"ID is required for playlist update",
			output.ExitInputError,
			os.Stdout,
			stderr,
		)
		exitFunc(output.ExitInputError)
	}

	// Determine part parameter
	part := updatePart
	if part == "" {
		part = "snippet,status"
	}

	// Execute API call
	call := ytClient.Service.Playlists.Update(strings.Split(part, ","), playlist)
	return call.Do()
}

// updatePlaylistItem updates a playlist item
func updatePlaylistItem(ytClient *client.Client) (*youtube.PlaylistItem, error) {
	// Load from JSON if provided
	var playlistItem *youtube.PlaylistItem
	if updateInput != "" {
		data, err := readUpdateInputData(updateInput)
		if err != nil {
			return nil, fmt.Errorf("failed to read input: %w", err)
		}

		playlistItem = &youtube.PlaylistItem{}
		if err := json.Unmarshal(data, playlistItem); err != nil {
			return nil, fmt.Errorf("failed to parse JSON: %w", err)
		}
	} else {
		playlistItem = &youtube.PlaylistItem{
			Snippet: &youtube.PlaylistItemSnippet{},
		}
	}

	// Override with flags
	if updateID != "" {
		playlistItem.Id = updateID
	}

	if updateTitle != "" {
		if playlistItem.Snippet == nil {
			playlistItem.Snippet = &youtube.PlaylistItemSnippet{}
		}
		playlistItem.Snippet.Title = updateTitle
	}

	if updateDescription != "" {
		if playlistItem.Snippet == nil {
			playlistItem.Snippet = &youtube.PlaylistItemSnippet{}
		}
		playlistItem.Snippet.Description = updateDescription
	}

	// Validate required fields
	if playlistItem.Id == "" {
		stderr := os.Stderr
		if quiet {
			stderr = nil
		}
		output.HandleError(
			nil,
			"ID is required for playlist item update",
			output.ExitInputError,
			os.Stdout,
			stderr,
		)
		exitFunc(output.ExitInputError)
	}

	// Determine part parameter
	part := updatePart
	if part == "" {
		part = "snippet"
	}

	// Execute API call
	call := ytClient.Service.PlaylistItems.Update(strings.Split(part, ","), playlistItem)
	return call.Do()
}

// updateVideo updates video metadata
func updateVideo(ytClient *client.Client) (*youtube.Video, error) {
	// Load from JSON if provided
	var video *youtube.Video
	if updateInput != "" {
		data, err := readUpdateInputData(updateInput)
		if err != nil {
			return nil, fmt.Errorf("failed to read input: %w", err)
		}

		video = &youtube.Video{}
		if err := json.Unmarshal(data, video); err != nil {
			return nil, fmt.Errorf("failed to parse JSON: %w", err)
		}
	} else {
		video = &youtube.Video{
			Snippet: &youtube.VideoSnippet{},
			Status:  &youtube.VideoStatus{},
		}
	}

	// Override with flags
	if updateID != "" {
		video.Id = updateID
	}

	if updateTitle != "" {
		if video.Snippet == nil {
			video.Snippet = &youtube.VideoSnippet{}
		}
		video.Snippet.Title = updateTitle
	}

	if updateDescription != "" {
		if video.Snippet == nil {
			video.Snippet = &youtube.VideoSnippet{}
		}
		video.Snippet.Description = updateDescription
	}

	if updateCategoryID != "" {
		if video.Snippet == nil {
			video.Snippet = &youtube.VideoSnippet{}
		}
		video.Snippet.CategoryId = updateCategoryID
	}

	if updateTags != "" {
		if video.Snippet == nil {
			video.Snippet = &youtube.VideoSnippet{}
		}
		video.Snippet.Tags = strings.Split(updateTags, ",")
	}

	if updatePrivacy != "" {
		if video.Status == nil {
			video.Status = &youtube.VideoStatus{}
		}
		video.Status.PrivacyStatus = updatePrivacy
	}

	// Validate required fields
	if video.Id == "" {
		stderr := os.Stderr
		if quiet {
			stderr = nil
		}
		output.HandleError(
			nil,
			"ID is required for video update",
			output.ExitInputError,
			os.Stdout,
			stderr,
		)
		exitFunc(output.ExitInputError)
	}

	// Determine part parameter
	part := updatePart
	if part == "" {
		part = "snippet,status"
	}

	// Execute API call
	call := ytClient.Service.Videos.Update(strings.Split(part, ","), video)
	return call.Do()
}

// updateChannel updates channel metadata
func updateChannel(ytClient *client.Client) (*youtube.Channel, error) {
	// Load from JSON if provided
	var channel *youtube.Channel
	if updateInput != "" {
		data, err := readUpdateInputData(updateInput)
		if err != nil {
			return nil, fmt.Errorf("failed to read input: %w", err)
		}

		channel = &youtube.Channel{}
		if err := json.Unmarshal(data, channel); err != nil {
			return nil, fmt.Errorf("failed to parse JSON: %w", err)
		}
	} else {
		channel = &youtube.Channel{
			BrandingSettings: &youtube.ChannelBrandingSettings{
				Channel: &youtube.ChannelSettings{},
			},
		}
	}

	// Override with flags
	if updateID != "" {
		channel.Id = updateID
	}

	if updateTitle != "" {
		if channel.BrandingSettings == nil {
			channel.BrandingSettings = &youtube.ChannelBrandingSettings{}
		}
		if channel.BrandingSettings.Channel == nil {
			channel.BrandingSettings.Channel = &youtube.ChannelSettings{}
		}
		channel.BrandingSettings.Channel.Title = updateTitle
	}

	if updateDescription != "" {
		if channel.BrandingSettings == nil {
			channel.BrandingSettings = &youtube.ChannelBrandingSettings{}
		}
		if channel.BrandingSettings.Channel == nil {
			channel.BrandingSettings.Channel = &youtube.ChannelSettings{}
		}
		channel.BrandingSettings.Channel.Description = updateDescription
	}

	// Validate required fields
	if channel.Id == "" {
		stderr := os.Stderr
		if quiet {
			stderr = nil
		}
		output.HandleError(
			nil,
			"ID is required for channel update",
			output.ExitInputError,
			os.Stdout,
			stderr,
		)
		exitFunc(output.ExitInputError)
	}

	// Determine part parameter
	part := updatePart
	if part == "" {
		part = "brandingSettings"
	}

	// Execute API call
	call := ytClient.Service.Channels.Update(strings.Split(part, ","), channel)
	return call.Do()
}

// updateComment updates a comment
func updateComment(ytClient *client.Client) (*youtube.Comment, error) {
	// Load from JSON if provided
	var comment *youtube.Comment
	if updateInput != "" {
		data, err := readUpdateInputData(updateInput)
		if err != nil {
			return nil, fmt.Errorf("failed to read input: %w", err)
		}

		comment = &youtube.Comment{}
		if err := json.Unmarshal(data, comment); err != nil {
			return nil, fmt.Errorf("failed to parse JSON: %w", err)
		}
	} else {
		comment = &youtube.Comment{
			Snippet: &youtube.CommentSnippet{},
		}
	}

	// Override with flags
	if updateID != "" {
		comment.Id = updateID
	}

	if updateCommentText != "" {
		if comment.Snippet == nil {
			comment.Snippet = &youtube.CommentSnippet{}
		}
		comment.Snippet.TextOriginal = updateCommentText
	}

	// Validate required fields
	if comment.Id == "" {
		stderr := os.Stderr
		if quiet {
			stderr = nil
		}
		output.HandleError(
			nil,
			"ID is required for comment update",
			output.ExitInputError,
			os.Stdout,
			stderr,
		)
		exitFunc(output.ExitInputError)
	}

	// Determine part parameter
	part := updatePart
	if part == "" {
		part = "snippet"
	}

	// Execute API call
	call := ytClient.Service.Comments.Update(strings.Split(part, ","), comment)
	return call.Do()
}

// updateCaption updates a caption
func updateCaption(ytClient *client.Client) (*youtube.Caption, error) {
	// Load from JSON if provided
	var caption *youtube.Caption
	if updateInput != "" {
		data, err := readUpdateInputData(updateInput)
		if err != nil {
			return nil, fmt.Errorf("failed to read input: %w", err)
		}

		caption = &youtube.Caption{}
		if err := json.Unmarshal(data, caption); err != nil {
			return nil, fmt.Errorf("failed to parse JSON: %w", err)
		}
	} else {
		caption = &youtube.Caption{
			Snippet: &youtube.CaptionSnippet{},
		}
	}

	// Override with flags
	if updateID != "" {
		caption.Id = updateID
	}

	// Validate required fields
	if caption.Id == "" {
		stderr := os.Stderr
		if quiet {
			stderr = nil
		}
		output.HandleError(
			nil,
			"ID is required for caption update",
			output.ExitInputError,
			os.Stdout,
			stderr,
		)
		exitFunc(output.ExitInputError)
	}

	// Determine part parameter
	part := updatePart
	if part == "" {
		part = "snippet"
	}

	// Execute API call
	call := ytClient.Service.Captions.Update(strings.Split(part, ","), caption)
	return call.Do()
}

// updateChannelSection updates a channel section
func updateChannelSection(ytClient *client.Client) (*youtube.ChannelSection, error) {
	// Load from JSON if provided
	var channelSection *youtube.ChannelSection
	if updateInput != "" {
		data, err := readUpdateInputData(updateInput)
		if err != nil {
			return nil, fmt.Errorf("failed to read input: %w", err)
		}

		channelSection = &youtube.ChannelSection{}
		if err := json.Unmarshal(data, channelSection); err != nil {
			return nil, fmt.Errorf("failed to parse JSON: %w", err)
		}
	} else {
		channelSection = &youtube.ChannelSection{
			Snippet: &youtube.ChannelSectionSnippet{},
		}
	}

	// Override with flags
	if updateID != "" {
		channelSection.Id = updateID
	}

	if updateTitle != "" {
		if channelSection.Snippet == nil {
			channelSection.Snippet = &youtube.ChannelSectionSnippet{}
		}
		channelSection.Snippet.Title = updateTitle
	}

	// Validate required fields
	if channelSection.Id == "" {
		stderr := os.Stderr
		if quiet {
			stderr = nil
		}
		output.HandleError(
			nil,
			"ID is required for channel section update",
			output.ExitInputError,
			os.Stdout,
			stderr,
		)
		exitFunc(output.ExitInputError)
	}

	// Determine part parameter
	part := updatePart
	if part == "" {
		part = "snippet"
	}

	// Execute API call
	call := ytClient.Service.ChannelSections.Update(strings.Split(part, ","), channelSection)
	return call.Do()
}

// handleUpdateDryRun handles dry-run mode for update operations
func handleUpdateDryRun(resource string) error {
	// Build a description of what would be updated
	var description string
	var details map[string]interface{}

	switch resource {
	case "playlists":
		description = fmt.Sprintf("Would update playlist: %s", updateID)
		details = map[string]interface{}{
			"id":          updateID,
			"title":       updateTitle,
			"description": updateDescription,
			"privacy":     updatePrivacy,
		}
	case "playlist-items":
		description = fmt.Sprintf("Would update playlist item: %s", updateID)
		details = map[string]interface{}{
			"id":          updateID,
			"title":       updateTitle,
			"description": updateDescription,
		}
	case "videos":
		description = fmt.Sprintf("Would update video: %s", updateID)
		details = map[string]interface{}{
			"id":          updateID,
			"title":       updateTitle,
			"description": updateDescription,
			"privacy":     updatePrivacy,
			"categoryId":  updateCategoryID,
			"tags":        updateTags,
		}
	case "channels":
		description = fmt.Sprintf("Would update channel: %s", updateID)
		details = map[string]interface{}{
			"id":          updateID,
			"title":       updateTitle,
			"description": updateDescription,
		}
	case "comments":
		description = fmt.Sprintf("Would update comment: %s", updateID)
		details = map[string]interface{}{
			"id":   updateID,
			"text": updateCommentText,
		}
	case "captions":
		description = fmt.Sprintf("Would update caption: %s", updateID)
		details = map[string]interface{}{
			"id": updateID,
		}
	case "channel-sections":
		description = fmt.Sprintf("Would update channel section: %s", updateID)
		details = map[string]interface{}{
			"id":    updateID,
			"title": updateTitle,
		}
	default:
		description = fmt.Sprintf("Would update %s: %s", resource, updateID)
		details = map[string]interface{}{
			"id": updateID,
		}
	}

	result := map[string]interface{}{
		"dry_run":     true,
		"message":     description,
		"resource":    resource,
		"operation":   "update",
		"parameters":  details,
	}

	return WriteOutput(result)
}
