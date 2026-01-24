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
	"github.com/spf13/cobra"
	"google.golang.org/api/youtube/v3"
)

var (
	// exitFunc allows mocking os.Exit for tests
	exitFunc = os.Exit

	// Common list flags
	listPart      string
	listID        string
	listMine      bool

	// Videos specific flags
	listChart    string
	listMyRating string

	// Playlists specific flags
	listChannelID string

	// PlaylistItems specific flags
	listPlaylistID string

	// CommentThreads specific flags
	listVideoID       string
	listAllThreads    bool
	listSearchTerms   string

	// Comments specific flags
	listParentID string

	// Subscriptions specific flags
	listForChannelID string
	listOrder        string

	// ChannelSections specific flags
	listOnBehalfOf string

	// Activities specific flags
	listPublishedAfter  string
	listPublishedBefore string
	listRegionCode      string

	// Captions specific flags
	listCaptionVideoID string

	// VideoCategories specific flags
	listVideoCatRegion string

	// I18nLanguages/Regions specific flags
	listHL string

	// PlaylistImages specific flags
	listPlaylistImageID string

	// Members specific flags
	listMode                      string
	listFilterByMemberChannelID   string
	listHasAccessToLevel          string
)

// validResources lists all valid resources for the list command
var validResources = map[string]bool{
	"videos":             true,
	"channels":           true,
	"playlists":          true,
	"playlist-items":     true,
	"comment-threads":    true,
	"comments":           true,
	"subscriptions":      true,
	"channel-sections":   true,
	"activities":         true,
	"captions":           true,
	"memberships-levels": true,
	"i18n-languages":     true,
	"i18n-regions":       true,
	"video-categories":   true,
	"abuse-reasons":      true,
	"playlist-images":    true,
	"members":            true,
}

// newListCommand creates the list command
func newListCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list <resource>",
		Short: "List YouTube resources",
		Long: `List YouTube resources such as videos, channels, playlists, etc.

Resources:
  videos              List videos
  channels            List channels
  playlists           List playlists
  playlist-items      List playlist items
  comment-threads     List comment threads
  comments            List comments
  subscriptions       List subscriptions
  channel-sections    List channel sections
  activities          List activities
  captions            List captions
  memberships-levels  List membership levels
  i18n-languages      List supported languages
  i18n-regions        List supported regions
  video-categories    List video categories
  abuse-reasons       List abuse report reasons
  playlist-images     List playlist images
  members             List channel members`,
		Example: `  # List your videos
  yt-api list videos --mine

  # List items in a playlist
  yt-api list playlist-items --playlist-id PLxxx

  # List all videos (with pagination)
  yt-api list videos --mine --all-pages

  # List video categories for a region
  yt-api list video-categories --region-code US`,
		Args: cobra.ExactArgs(1),
		RunE: runList,
	}

	// Common flags
	cmd.Flags().StringVar(&listPart, "part", "snippet", "Comma-separated list of resource parts")
	cmd.Flags().StringVar(&listID, "id", "", "Comma-separated list of resource IDs")
	cmd.Flags().BoolVar(&listMine, "mine", false, "Return resources owned by authenticated user")

	// Videos specific flags
	cmd.Flags().StringVar(&listChart, "chart", "", "Chart to retrieve (mostPopular)")
	cmd.Flags().StringVar(&listMyRating, "my-rating", "", "Filter by rating (like, dislike)")

	// Playlists specific flags
	cmd.Flags().StringVar(&listChannelID, "channel-id", "", "Channel ID to filter by")

	// PlaylistItems specific flags
	cmd.Flags().StringVar(&listPlaylistID, "playlist-id", "", "Playlist ID to retrieve items from")

	// CommentThreads specific flags
	cmd.Flags().StringVar(&listVideoID, "video-id", "", "Video ID to retrieve comments from")
	cmd.Flags().BoolVar(&listAllThreads, "all-threads", false, "Return all threads related to channel")
	cmd.Flags().StringVar(&listSearchTerms, "search-terms", "", "Search for comment threads")

	// Comments specific flags
	cmd.Flags().StringVar(&listParentID, "parent-id", "", "Parent comment ID")

	// Subscriptions specific flags
	cmd.Flags().StringVar(&listForChannelID, "for-channel-id", "", "Channel ID to check subscriptions for")
	cmd.Flags().StringVar(&listOrder, "order", "", "Sort order (alphabetical, relevance, unread)")

	// ChannelSections specific flags
	cmd.Flags().StringVar(&listOnBehalfOf, "on-behalf-of", "", "Channel ID for content owner")

	// Activities specific flags
	cmd.Flags().StringVar(&listPublishedAfter, "published-after", "", "RFC3339 timestamp")
	cmd.Flags().StringVar(&listPublishedBefore, "published-before", "", "RFC3339 timestamp")
	cmd.Flags().StringVar(&listRegionCode, "region-code", "", "ISO 3166-1 alpha-2 country code")

	// Captions specific flags
	cmd.Flags().StringVar(&listCaptionVideoID, "caption-video-id", "", "Video ID for captions")

	// VideoCategories specific flags
	cmd.Flags().StringVar(&listVideoCatRegion, "video-cat-region", "", "Region for video categories")

	// I18nLanguages/Regions specific flags
	cmd.Flags().StringVar(&listHL, "hl", "", "Language code for localized labels")

	// PlaylistImages specific flags
	cmd.Flags().StringVar(&listPlaylistImageID, "playlist-image-id", "", "Playlist ID for playlist images")

	// Members specific flags
	cmd.Flags().StringVar(&listMode, "mode", "", "Which channel members to return (all_current, updates)")
	cmd.Flags().StringVar(&listFilterByMemberChannelID, "filter-by-member-channel-id", "", "Comma-separated list of channel IDs to filter members")
	cmd.Flags().StringVar(&listHasAccessToLevel, "has-access-to-level", "", "Filter members that have access to a level")

	return cmd
}

func runList(cmd *cobra.Command, args []string) error {
	resource := args[0]

	// Validate resource
	if !validResources[resource] {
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

	// Execute list operation based on resource
	var result interface{}
	switch resource {
	case "videos":
		result, err = listVideos(ytClient)
	case "channels":
		result, err = listChannels(ytClient)
	case "playlists":
		result, err = listPlaylists(ytClient)
	case "playlist-items":
		result, err = listPlaylistItems(ytClient)
	case "comment-threads":
		result, err = listCommentThreads(ytClient)
	case "comments":
		result, err = listComments(ytClient)
	case "subscriptions":
		result, err = listSubscriptions(ytClient)
	case "channel-sections":
		result, err = listChannelSections(ytClient)
	case "activities":
		result, err = listActivities(ytClient)
	case "captions":
		result, err = listCaptions(ytClient)
	case "memberships-levels":
		result, err = listMembershipsLevels(ytClient)
	case "i18n-languages":
		result, err = listI18nLanguages(ytClient)
	case "i18n-regions":
		result, err = listI18nRegions(ytClient)
	case "video-categories":
		result, err = listVideoCategories(ytClient)
	case "abuse-reasons":
		result, err = listVideoAbuseReportReasons(ytClient)
	case "playlist-images":
		result, err = listPlaylistImages(ytClient)
	case "members":
		result, err = listMembers(ytClient)
	default:
		return fmt.Errorf("resource not implemented: %s", resource)
	}

	if err != nil {
		stderr := os.Stderr
		if quiet {
			stderr = nil
		}

		// Parse Google API errors for better messages
		apierror.HandleGoogleAPIError(err, os.Stdout, stderr)
		exitFunc(output.ExitAPIError)
	}

	// Output result
	return WriteOutput(result)
}

func listVideos(ytClient *client.Client) (*youtube.VideoListResponse, error) {
	fetcher := func(token string) (*youtube.VideoListResponse, error) {
		call := ytClient.Service.Videos.List(strings.Split(listPart, ","))

		if listID != "" {
			call = call.Id(listID)
		}
		if listChart != "" {
			call = call.Chart(listChart)
		}
		if listMyRating != "" {
			call = call.MyRating(listMyRating)
		}
		// Note: Videos.List doesn't have a 'mine' parameter
		// Users should use channels.list with mine=true to get their channel,
		// then use search or other endpoints to get their videos
		if maxResults > 0 {
			call = call.MaxResults(maxResults)
		}
		if token != "" {
			call = call.PageToken(token)
		} else if pageToken != "" {
			call = call.PageToken(pageToken)
		}
		if listRegionCode != "" {
			call = call.RegionCode(listRegionCode)
		}

		return call.Do()
	}

	return paginateVideos(fetcher)
}

func listChannels(ytClient *client.Client) (*youtube.ChannelListResponse, error) {
	fetcher := func(token string) (*youtube.ChannelListResponse, error) {
		call := ytClient.Service.Channels.List(strings.Split(listPart, ","))

		if listID != "" {
			call = call.Id(listID)
		}
		if listMine {
			call = call.Mine(true)
		}
		if listForChannelID != "" {
			call = call.ForUsername(listForChannelID)
		}
		if maxResults > 0 {
			call = call.MaxResults(maxResults)
		}
		if token != "" {
			call = call.PageToken(token)
		} else if pageToken != "" {
			call = call.PageToken(pageToken)
		}

		return call.Do()
	}

	return paginateChannels(fetcher)
}

func listPlaylists(ytClient *client.Client) (*youtube.PlaylistListResponse, error) {
	fetcher := func(token string) (*youtube.PlaylistListResponse, error) {
		call := ytClient.Service.Playlists.List(strings.Split(listPart, ","))

		if listID != "" {
			call = call.Id(listID)
		}
		if listMine {
			call = call.Mine(true)
		}
		if listChannelID != "" {
			call = call.ChannelId(listChannelID)
		}
		if maxResults > 0 {
			call = call.MaxResults(maxResults)
		}
		if token != "" {
			call = call.PageToken(token)
		} else if pageToken != "" {
			call = call.PageToken(pageToken)
		}

		return call.Do()
	}

	return paginatePlaylists(fetcher)
}

func listPlaylistItems(ytClient *client.Client) (*youtube.PlaylistItemListResponse, error) {
	fetcher := func(token string) (*youtube.PlaylistItemListResponse, error) {
		call := ytClient.Service.PlaylistItems.List(strings.Split(listPart, ","))

		if listPlaylistID != "" {
			call = call.PlaylistId(listPlaylistID)
		}
		if listID != "" {
			call = call.Id(listID)
		}
		if maxResults > 0 {
			call = call.MaxResults(maxResults)
		}
		if token != "" {
			call = call.PageToken(token)
		} else if pageToken != "" {
			call = call.PageToken(pageToken)
		}

		return call.Do()
	}

	return paginatePlaylistItems(fetcher)
}

func listCommentThreads(ytClient *client.Client) (*youtube.CommentThreadListResponse, error) {
	fetcher := func(token string) (*youtube.CommentThreadListResponse, error) {
		call := ytClient.Service.CommentThreads.List(strings.Split(listPart, ","))

		if listID != "" {
			call = call.Id(listID)
		}
		if listVideoID != "" {
			call = call.VideoId(listVideoID)
		}
		if listChannelID != "" {
			call = call.ChannelId(listChannelID)
		}
		if listAllThreads {
			call = call.AllThreadsRelatedToChannelId(listChannelID)
		}
		if listSearchTerms != "" {
			call = call.SearchTerms(listSearchTerms)
		}
		if maxResults > 0 {
			call = call.MaxResults(maxResults)
		}
		if token != "" {
			call = call.PageToken(token)
		} else if pageToken != "" {
			call = call.PageToken(pageToken)
		}
		if listOrder != "" {
			call = call.Order(listOrder)
		}

		return call.Do()
	}

	return paginateCommentThreads(fetcher)
}

func listComments(ytClient *client.Client) (*youtube.CommentListResponse, error) {
	fetcher := func(token string) (*youtube.CommentListResponse, error) {
		call := ytClient.Service.Comments.List(strings.Split(listPart, ","))

		if listID != "" {
			call = call.Id(listID)
		}
		if listParentID != "" {
			call = call.ParentId(listParentID)
		}
		if maxResults > 0 {
			call = call.MaxResults(maxResults)
		}
		if token != "" {
			call = call.PageToken(token)
		} else if pageToken != "" {
			call = call.PageToken(pageToken)
		}

		return call.Do()
	}

	return paginateComments(fetcher)
}

func listSubscriptions(ytClient *client.Client) (*youtube.SubscriptionListResponse, error) {
	fetcher := func(token string) (*youtube.SubscriptionListResponse, error) {
		call := ytClient.Service.Subscriptions.List(strings.Split(listPart, ","))

		if listID != "" {
			call = call.Id(listID)
		}
		if listMine {
			call = call.Mine(true)
		}
		if listChannelID != "" {
			call = call.ChannelId(listChannelID)
		}
		if listForChannelID != "" {
			call = call.ForChannelId(listForChannelID)
		}
		if maxResults > 0 {
			call = call.MaxResults(maxResults)
		}
		if token != "" {
			call = call.PageToken(token)
		} else if pageToken != "" {
			call = call.PageToken(pageToken)
		}
		if listOrder != "" {
			call = call.Order(listOrder)
		}

		return call.Do()
	}

	return paginateSubscriptions(fetcher)
}

func listChannelSections(ytClient *client.Client) (*youtube.ChannelSectionListResponse, error) {
	call := ytClient.Service.ChannelSections.List(strings.Split(listPart, ","))

	if listID != "" {
		call = call.Id(listID)
	}
	if listMine {
		call = call.Mine(true)
	}
	if listChannelID != "" {
		call = call.ChannelId(listChannelID)
	}

	return call.Do()
}

func listActivities(ytClient *client.Client) (*youtube.ActivityListResponse, error) {
	fetcher := func(token string) (*youtube.ActivityListResponse, error) {
		call := ytClient.Service.Activities.List(strings.Split(listPart, ","))

		if listMine {
			call = call.Mine(true)
		}
		if listChannelID != "" {
			call = call.ChannelId(listChannelID)
		}
		if listPublishedAfter != "" {
			call = call.PublishedAfter(listPublishedAfter)
		}
		if listPublishedBefore != "" {
			call = call.PublishedBefore(listPublishedBefore)
		}
		if listRegionCode != "" {
			call = call.RegionCode(listRegionCode)
		}
		if maxResults > 0 {
			call = call.MaxResults(maxResults)
		}
		if token != "" {
			call = call.PageToken(token)
		} else if pageToken != "" {
			call = call.PageToken(pageToken)
		}

		return call.Do()
	}

	return paginateActivities(fetcher)
}

func listCaptions(ytClient *client.Client) (*youtube.CaptionListResponse, error) {
	videoID := listCaptionVideoID
	if videoID == "" && listVideoID != "" {
		videoID = listVideoID
	}

	call := ytClient.Service.Captions.List(strings.Split(listPart, ","), videoID)

	if listID != "" {
		call = call.Id(listID)
	}

	return call.Do()
}

func listMembershipsLevels(ytClient *client.Client) (*youtube.MembershipsLevelListResponse, error) {
	call := ytClient.Service.MembershipsLevels.List(strings.Split(listPart, ","))
	return call.Do()
}

func listI18nLanguages(ytClient *client.Client) (*youtube.I18nLanguageListResponse, error) {
	call := ytClient.Service.I18nLanguages.List(strings.Split(listPart, ","))

	if listHL != "" {
		call = call.Hl(listHL)
	}

	return call.Do()
}

func listI18nRegions(ytClient *client.Client) (*youtube.I18nRegionListResponse, error) {
	call := ytClient.Service.I18nRegions.List(strings.Split(listPart, ","))

	if listHL != "" {
		call = call.Hl(listHL)
	}

	return call.Do()
}

func listVideoCategories(ytClient *client.Client) (*youtube.VideoCategoryListResponse, error) {
	call := ytClient.Service.VideoCategories.List(strings.Split(listPart, ","))

	if listID != "" {
		call = call.Id(listID)
	}
	if listRegionCode != "" {
		call = call.RegionCode(listRegionCode)
	}
	if listVideoCatRegion != "" {
		call = call.RegionCode(listVideoCatRegion)
	}
	if listHL != "" {
		call = call.Hl(listHL)
	}

	return call.Do()
}

func listVideoAbuseReportReasons(ytClient *client.Client) (*youtube.VideoAbuseReportReasonListResponse, error) {
	call := ytClient.Service.VideoAbuseReportReasons.List(strings.Split(listPart, ","))

	if listHL != "" {
		call = call.Hl(listHL)
	}

	return call.Do()
}

func listPlaylistImages(ytClient *client.Client) (*youtube.PlaylistImageListResponse, error) {
	fetcher := func(token string) (*youtube.PlaylistImageListResponse, error) {
		call := ytClient.Service.PlaylistImages.List()

		if listPart != "" {
			call = call.Part(strings.Split(listPart, ",")...)
		}
		if listPlaylistImageID != "" {
			call = call.Parent(listPlaylistImageID)
		}
		if listOnBehalfOf != "" {
			call = call.OnBehalfOfContentOwner(listOnBehalfOf)
		}
		if maxResults > 0 {
			call = call.MaxResults(maxResults)
		}
		if token != "" {
			call = call.PageToken(token)
		} else if pageToken != "" {
			call = call.PageToken(pageToken)
		}

		return call.Do()
	}

	return paginatePlaylistImages(fetcher)
}

func listMembers(ytClient *client.Client) (*youtube.MemberListResponse, error) {
	fetcher := func(token string) (*youtube.MemberListResponse, error) {
		call := ytClient.Service.Members.List(strings.Split(listPart, ","))

		if listMode != "" {
			call = call.Mode(listMode)
		}
		if listFilterByMemberChannelID != "" {
			call = call.FilterByMemberChannelId(listFilterByMemberChannelID)
		}
		if listHasAccessToLevel != "" {
			call = call.HasAccessToLevel(listHasAccessToLevel)
		}
		if maxResults > 0 {
			call = call.MaxResults(maxResults)
		}
		if token != "" {
			call = call.PageToken(token)
		} else if pageToken != "" {
			call = call.PageToken(pageToken)
		}

		return call.Do()
	}

	return paginateMembers(fetcher)
}
