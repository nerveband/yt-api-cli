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
	// Insert flags - Common
	insertPart  string
	insertInput string

	// Insert flags - Playlists
	insertTitle       string
	insertDescription string
	insertPrivacy     string

	// Insert flags - Playlist Items
	insertPlaylistID string
	insertVideoID    string

	// Insert flags - Videos (for metadata updates)
	insertCategoryID string
	insertTags       string

	// Insert flags - Comments and Comment Threads
	insertChannelID  string
	insertCommentText string
	insertParentID   string

	// Insert flags - Captions
	insertCaptionLanguage string
	insertCaptionName     string
)

// validInsertResources lists all valid resources for the insert command
var validInsertResources = map[string]bool{
	"playlists":        true,
	"playlist-items":   true,
	"videos":           true,
	"captions":         true,
	"channel-sections": true,
	"comment-threads":  true,
	"comments":         true,
	"subscriptions":    true,
}

// newInsertCommand creates the insert command
func newInsertCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "insert <resource>",
		Short: "Insert YouTube resources",
		Long: `Insert YouTube resources such as playlists, playlist items, etc.

Resources:
  playlists         Create a new playlist
  playlist-items    Add a video to a playlist
  videos            Update video metadata
  captions          Upload captions
  channel-sections  Create channel sections
  comment-threads   Create a comment thread
  comments          Create a comment
  subscriptions     Subscribe to a channel`,
		Example: `  # Create a new playlist
  yt-api insert playlists --title "My Playlist" --privacy unlisted

  # Add a video to a playlist
  yt-api insert playlist-items --playlist-id PLxxx --video-id VIDxxx

  # Subscribe to a channel
  yt-api insert subscriptions --channel-id UCxxx

  # Use --dry-run to preview the operation
  yt-api insert playlists --title "Test" --dry-run`,
		Args: cobra.ExactArgs(1),
		RunE: runInsert,
	}

	// Common flags
	cmd.Flags().StringVar(&insertPart, "part", "", "Comma-separated list of resource parts (auto-detected if not specified)")
	cmd.Flags().StringVar(&insertInput, "input", "", "Path to JSON file with request body (or - for stdin)")

	// Playlist flags
	cmd.Flags().StringVar(&insertTitle, "title", "", "Title of the resource")
	cmd.Flags().StringVar(&insertDescription, "description", "", "Description of the resource")
	cmd.Flags().StringVar(&insertPrivacy, "privacy", "", "Privacy status (public, private, unlisted)")

	// Playlist item flags
	cmd.Flags().StringVar(&insertPlaylistID, "playlist-id", "", "Playlist ID to add item to")
	cmd.Flags().StringVar(&insertVideoID, "video-id", "", "Video ID")

	// Video flags
	cmd.Flags().StringVar(&insertCategoryID, "category-id", "", "Video category ID")
	cmd.Flags().StringVar(&insertTags, "tags", "", "Comma-separated list of tags")

	// Comment and subscription flags
	cmd.Flags().StringVar(&insertChannelID, "channel-id", "", "Channel ID")
	cmd.Flags().StringVar(&insertCommentText, "text", "", "Comment text")
	cmd.Flags().StringVar(&insertParentID, "parent-id", "", "Parent comment ID (for replies)")

	// Caption flags
	cmd.Flags().StringVar(&insertCaptionLanguage, "language", "", "Caption language")
	cmd.Flags().StringVar(&insertCaptionName, "name", "", "Caption track name")

	return cmd
}

func runInsert(cmd *cobra.Command, args []string) error {
	resource := args[0]

	// Validate resource
	if !validInsertResources[resource] {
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
		return handleInsertDryRun(resource)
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

	// Execute insert operation based on resource
	var result interface{}
	switch resource {
	case "playlists":
		result, err = insertPlaylist(ytClient)
	case "playlist-items":
		result, err = insertPlaylistItem(ytClient)
	case "videos":
		result, err = insertVideo(ytClient)
	case "comment-threads":
		result, err = insertCommentThread(ytClient)
	case "comments":
		result, err = insertComment(ytClient)
	case "subscriptions":
		result, err = insertSubscription(ytClient)
	case "captions":
		result, err = insertCaption(ytClient)
	case "channel-sections":
		result, err = insertChannelSection(ytClient)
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

// readInputData reads JSON data from either a file or stdin
func readInputData(input string) ([]byte, error) {
	if input == "-" {
		return io.ReadAll(os.Stdin)
	}
	return os.ReadFile(input)
}

// insertPlaylist creates a new playlist
func insertPlaylist(ytClient *client.Client) (*youtube.Playlist, error) {
	// Load from JSON if provided
	var playlist *youtube.Playlist
	if insertInput != "" {
		data, err := readInputData(insertInput)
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
	if insertTitle != "" {
		if playlist.Snippet == nil {
			playlist.Snippet = &youtube.PlaylistSnippet{}
		}
		playlist.Snippet.Title = insertTitle
	}

	if insertDescription != "" {
		if playlist.Snippet == nil {
			playlist.Snippet = &youtube.PlaylistSnippet{}
		}
		playlist.Snippet.Description = insertDescription
	}

	// Set privacy status (default to private)
	privacy := insertPrivacy
	if privacy == "" && (playlist.Status == nil || playlist.Status.PrivacyStatus == "") {
		privacy = "private"
	}
	if privacy != "" {
		if playlist.Status == nil {
			playlist.Status = &youtube.PlaylistStatus{}
		}
		playlist.Status.PrivacyStatus = privacy
	}

	// Validate required fields
	if playlist.Snippet == nil || playlist.Snippet.Title == "" {
		stderr := os.Stderr
		if quiet {
			stderr = nil
		}
		output.HandleError(
			nil,
			"Title is required for playlist insert",
			output.ExitInputError,
			os.Stdout,
			stderr,
		)
		exitFunc(output.ExitInputError)
	}

	// Determine part parameter
	part := insertPart
	if part == "" {
		part = "snippet,status"
	}

	// Execute API call
	call := ytClient.Service.Playlists.Insert(strings.Split(part, ","), playlist)
	return call.Do()
}

// insertPlaylistItem adds a video to a playlist
func insertPlaylistItem(ytClient *client.Client) (*youtube.PlaylistItem, error) {
	// Load from JSON if provided
	var playlistItem *youtube.PlaylistItem
	if insertInput != "" {
		data, err := readInputData(insertInput)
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
	if insertPlaylistID != "" {
		if playlistItem.Snippet == nil {
			playlistItem.Snippet = &youtube.PlaylistItemSnippet{}
		}
		playlistItem.Snippet.PlaylistId = insertPlaylistID
	}

	if insertVideoID != "" {
		if playlistItem.Snippet == nil {
			playlistItem.Snippet = &youtube.PlaylistItemSnippet{}
		}
		if playlistItem.Snippet.ResourceId == nil {
			playlistItem.Snippet.ResourceId = &youtube.ResourceId{}
		}
		playlistItem.Snippet.ResourceId.Kind = "youtube#video"
		playlistItem.Snippet.ResourceId.VideoId = insertVideoID
	}

	// Validate required fields
	if playlistItem.Snippet == nil || playlistItem.Snippet.PlaylistId == "" {
		stderr := os.Stderr
		if quiet {
			stderr = nil
		}
		output.HandleError(
			nil,
			"Playlist ID is required for playlist item insert",
			output.ExitInputError,
			os.Stdout,
			stderr,
		)
		exitFunc(output.ExitInputError)
	}

	if playlistItem.Snippet.ResourceId == nil || playlistItem.Snippet.ResourceId.VideoId == "" {
		stderr := os.Stderr
		if quiet {
			stderr = nil
		}
		output.HandleError(
			nil,
			"Video ID is required for playlist item insert",
			output.ExitInputError,
			os.Stdout,
			stderr,
		)
		exitFunc(output.ExitInputError)
	}

	// Determine part parameter
	part := insertPart
	if part == "" {
		part = "snippet"
	}

	// Execute API call
	call := ytClient.Service.PlaylistItems.Insert(strings.Split(part, ","), playlistItem)
	return call.Do()
}

// insertVideo updates video metadata (using insert API)
func insertVideo(ytClient *client.Client) (*youtube.Video, error) {
	// Load from JSON if provided
	var video *youtube.Video
	if insertInput != "" {
		data, err := readInputData(insertInput)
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
	if insertVideoID != "" {
		video.Id = insertVideoID
	}

	if insertTitle != "" {
		if video.Snippet == nil {
			video.Snippet = &youtube.VideoSnippet{}
		}
		video.Snippet.Title = insertTitle
	}

	if insertDescription != "" {
		if video.Snippet == nil {
			video.Snippet = &youtube.VideoSnippet{}
		}
		video.Snippet.Description = insertDescription
	}

	if insertCategoryID != "" {
		if video.Snippet == nil {
			video.Snippet = &youtube.VideoSnippet{}
		}
		video.Snippet.CategoryId = insertCategoryID
	}

	if insertTags != "" {
		if video.Snippet == nil {
			video.Snippet = &youtube.VideoSnippet{}
		}
		video.Snippet.Tags = strings.Split(insertTags, ",")
	}

	if insertPrivacy != "" {
		if video.Status == nil {
			video.Status = &youtube.VideoStatus{}
		}
		video.Status.PrivacyStatus = insertPrivacy
	}

	// Determine part parameter
	part := insertPart
	if part == "" {
		part = "snippet,status"
	}

	// Execute API call
	call := ytClient.Service.Videos.Insert(strings.Split(part, ","), video)
	return call.Do()
}

// insertCommentThread creates a new comment thread
func insertCommentThread(ytClient *client.Client) (*youtube.CommentThread, error) {
	// Load from JSON if provided
	var commentThread *youtube.CommentThread
	if insertInput != "" {
		data, err := readInputData(insertInput)
		if err != nil {
			return nil, fmt.Errorf("failed to read input: %w", err)
		}

		commentThread = &youtube.CommentThread{}
		if err := json.Unmarshal(data, commentThread); err != nil {
			return nil, fmt.Errorf("failed to parse JSON: %w", err)
		}
	} else {
		commentThread = &youtube.CommentThread{
			Snippet: &youtube.CommentThreadSnippet{
				TopLevelComment: &youtube.Comment{
					Snippet: &youtube.CommentSnippet{},
				},
			},
		}
	}

	// Override with flags
	if insertVideoID != "" {
		if commentThread.Snippet == nil {
			commentThread.Snippet = &youtube.CommentThreadSnippet{}
		}
		if commentThread.Snippet.TopLevelComment == nil {
			commentThread.Snippet.TopLevelComment = &youtube.Comment{
				Snippet: &youtube.CommentSnippet{},
			}
		}
		if commentThread.Snippet.TopLevelComment.Snippet == nil {
			commentThread.Snippet.TopLevelComment.Snippet = &youtube.CommentSnippet{}
		}
		commentThread.Snippet.TopLevelComment.Snippet.VideoId = insertVideoID
	}

	if insertChannelID != "" {
		if commentThread.Snippet == nil {
			commentThread.Snippet = &youtube.CommentThreadSnippet{}
		}
		commentThread.Snippet.ChannelId = insertChannelID
	}

	if insertCommentText != "" {
		if commentThread.Snippet == nil {
			commentThread.Snippet = &youtube.CommentThreadSnippet{}
		}
		if commentThread.Snippet.TopLevelComment == nil {
			commentThread.Snippet.TopLevelComment = &youtube.Comment{
				Snippet: &youtube.CommentSnippet{},
			}
		}
		if commentThread.Snippet.TopLevelComment.Snippet == nil {
			commentThread.Snippet.TopLevelComment.Snippet = &youtube.CommentSnippet{}
		}
		commentThread.Snippet.TopLevelComment.Snippet.TextOriginal = insertCommentText
	}

	// Determine part parameter
	part := insertPart
	if part == "" {
		part = "snippet"
	}

	// Execute API call
	call := ytClient.Service.CommentThreads.Insert(strings.Split(part, ","), commentThread)
	return call.Do()
}

// insertComment creates a new comment (reply to a comment)
func insertComment(ytClient *client.Client) (*youtube.Comment, error) {
	// Load from JSON if provided
	var comment *youtube.Comment
	if insertInput != "" {
		data, err := readInputData(insertInput)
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
	if insertParentID != "" {
		if comment.Snippet == nil {
			comment.Snippet = &youtube.CommentSnippet{}
		}
		comment.Snippet.ParentId = insertParentID
	}

	if insertCommentText != "" {
		if comment.Snippet == nil {
			comment.Snippet = &youtube.CommentSnippet{}
		}
		comment.Snippet.TextOriginal = insertCommentText
	}

	// Determine part parameter
	part := insertPart
	if part == "" {
		part = "snippet"
	}

	// Execute API call
	call := ytClient.Service.Comments.Insert(strings.Split(part, ","), comment)
	return call.Do()
}

// insertSubscription creates a new subscription
func insertSubscription(ytClient *client.Client) (*youtube.Subscription, error) {
	// Load from JSON if provided
	var subscription *youtube.Subscription
	if insertInput != "" {
		data, err := readInputData(insertInput)
		if err != nil {
			return nil, fmt.Errorf("failed to read input: %w", err)
		}

		subscription = &youtube.Subscription{}
		if err := json.Unmarshal(data, subscription); err != nil {
			return nil, fmt.Errorf("failed to parse JSON: %w", err)
		}
	} else {
		subscription = &youtube.Subscription{
			Snippet: &youtube.SubscriptionSnippet{
				ResourceId: &youtube.ResourceId{},
			},
		}
	}

	// Override with flags
	if insertChannelID != "" {
		if subscription.Snippet == nil {
			subscription.Snippet = &youtube.SubscriptionSnippet{}
		}
		if subscription.Snippet.ResourceId == nil {
			subscription.Snippet.ResourceId = &youtube.ResourceId{}
		}
		subscription.Snippet.ResourceId.Kind = "youtube#channel"
		subscription.Snippet.ResourceId.ChannelId = insertChannelID
	}

	// Validate required fields
	if subscription.Snippet == nil || subscription.Snippet.ResourceId == nil || subscription.Snippet.ResourceId.ChannelId == "" {
		stderr := os.Stderr
		if quiet {
			stderr = nil
		}
		output.HandleError(
			nil,
			"Channel ID is required for subscription insert",
			output.ExitInputError,
			os.Stdout,
			stderr,
		)
		exitFunc(output.ExitInputError)
	}

	// Determine part parameter
	part := insertPart
	if part == "" {
		part = "snippet"
	}

	// Execute API call
	call := ytClient.Service.Subscriptions.Insert(strings.Split(part, ","), subscription)
	return call.Do()
}

// insertCaption creates a new caption
func insertCaption(ytClient *client.Client) (*youtube.Caption, error) {
	// Load from JSON if provided
	var caption *youtube.Caption
	if insertInput != "" {
		data, err := readInputData(insertInput)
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
	if insertVideoID != "" {
		if caption.Snippet == nil {
			caption.Snippet = &youtube.CaptionSnippet{}
		}
		caption.Snippet.VideoId = insertVideoID
	}

	if insertCaptionLanguage != "" {
		if caption.Snippet == nil {
			caption.Snippet = &youtube.CaptionSnippet{}
		}
		caption.Snippet.Language = insertCaptionLanguage
	}

	if insertCaptionName != "" {
		if caption.Snippet == nil {
			caption.Snippet = &youtube.CaptionSnippet{}
		}
		caption.Snippet.Name = insertCaptionName
	}

	// Validate required fields
	if caption.Snippet == nil || caption.Snippet.VideoId == "" {
		stderr := os.Stderr
		if quiet {
			stderr = nil
		}
		output.HandleError(
			nil,
			"Video ID is required for caption insert",
			output.ExitInputError,
			os.Stdout,
			stderr,
		)
		exitFunc(output.ExitInputError)
	}

	// Determine part parameter
	part := insertPart
	if part == "" {
		part = "snippet"
	}

	// Execute API call
	call := ytClient.Service.Captions.Insert(strings.Split(part, ","), caption)
	return call.Do()
}

// insertChannelSection creates a new channel section
func insertChannelSection(ytClient *client.Client) (*youtube.ChannelSection, error) {
	// Load from JSON if provided
	var channelSection *youtube.ChannelSection
	if insertInput != "" {
		data, err := readInputData(insertInput)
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
	if insertTitle != "" {
		if channelSection.Snippet == nil {
			channelSection.Snippet = &youtube.ChannelSectionSnippet{}
		}
		channelSection.Snippet.Title = insertTitle
	}

	// Determine part parameter
	part := insertPart
	if part == "" {
		part = "snippet"
	}

	// Execute API call
	call := ytClient.Service.ChannelSections.Insert(strings.Split(part, ","), channelSection)
	return call.Do()
}

// handleInsertDryRun handles dry-run mode for insert operations
func handleInsertDryRun(resource string) error {
	// Build a description of what would be created
	var description string
	var details map[string]interface{}

	switch resource {
	case "playlists":
		description = fmt.Sprintf("Would create playlist with title: %s", insertTitle)
		details = map[string]interface{}{
			"title":       insertTitle,
			"description": insertDescription,
			"privacy":     insertPrivacy,
		}
	case "playlist-items":
		description = fmt.Sprintf("Would add video %s to playlist %s", insertVideoID, insertPlaylistID)
		details = map[string]interface{}{
			"playlistId": insertPlaylistID,
			"videoId":    insertVideoID,
		}
	case "videos":
		description = fmt.Sprintf("Would update video metadata for: %s", insertVideoID)
		details = map[string]interface{}{
			"videoId":     insertVideoID,
			"title":       insertTitle,
			"description": insertDescription,
			"privacy":     insertPrivacy,
			"categoryId":  insertCategoryID,
			"tags":        insertTags,
		}
	case "comment-threads":
		description = "Would create comment thread"
		details = map[string]interface{}{
			"videoId":   insertVideoID,
			"channelId": insertChannelID,
			"text":      insertCommentText,
		}
	case "comments":
		description = "Would create comment reply"
		details = map[string]interface{}{
			"parentId": insertParentID,
			"text":     insertCommentText,
		}
	case "subscriptions":
		description = fmt.Sprintf("Would subscribe to channel: %s", insertChannelID)
		details = map[string]interface{}{
			"channelId": insertChannelID,
		}
	case "captions":
		description = fmt.Sprintf("Would upload caption for video %s in language %s", insertVideoID, insertCaptionLanguage)
		details = map[string]interface{}{
			"videoId":  insertVideoID,
			"language": insertCaptionLanguage,
			"name":     insertCaptionName,
		}
	case "channel-sections":
		description = fmt.Sprintf("Would create channel section: %s", insertTitle)
		details = map[string]interface{}{
			"title": insertTitle,
		}
	default:
		description = fmt.Sprintf("Would create %s", resource)
		details = map[string]interface{}{}
	}

	result := map[string]interface{}{
		"dry_run":     true,
		"message":     description,
		"resource":    resource,
		"operation":   "insert",
		"parameters":  details,
	}

	return WriteOutput(result)
}
