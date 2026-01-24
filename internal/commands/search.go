package commands

import (
	"context"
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
	// Search specific flags
	searchQuery          string
	searchType           string
	searchChannelID      string
	searchOrder          string
	searchDuration       string
	searchPublishedAfter string
	searchPublishedBefore string
	searchPart           string
)

// newSearchCommand creates the search command
func newSearchCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "search",
		Short: "Search for YouTube resources",
		Long: `Search for YouTube resources such as videos, channels, and playlists.

Examples:
  # Search for videos about golang
  yt-api search --query "golang tutorial" --type video

  # Search ordered by view count
  yt-api search --query "music" --order viewCount

  # Search for medium duration videos
  yt-api search --query "documentary" --type video --duration medium

  # Search within a specific channel
  yt-api search --channel-id UC_x5XG1OV2P6uZZ5FSM9Ttw --query "tutorial"

  # Search with date filters
  yt-api search --query "news" --published-after 2024-01-01T00:00:00Z

Filter options:
  --query             Search query term
  --type              Resource type: video, channel, playlist
  --channel-id        Limit search to specific channel
  --order             Sort order: date, rating, relevance, title, videoCount, viewCount
  --duration          Video duration: short, medium, long
  --published-after   RFC3339 timestamp for earliest publish date
  --published-before  RFC3339 timestamp for latest publish date
  --part              Comma-separated list of resource parts (default: snippet)`,
		RunE: runSearch,
	}

	// Search specific flags
	cmd.Flags().StringVar(&searchQuery, "query", "", "Search query term")
	cmd.Flags().StringVar(&searchType, "type", "", "Resource type: video, channel, playlist")
	cmd.Flags().StringVar(&searchChannelID, "channel-id", "", "Limit search to specific channel")
	cmd.Flags().StringVar(&searchOrder, "order", "", "Sort order: date, rating, relevance, title, videoCount, viewCount")
	cmd.Flags().StringVar(&searchDuration, "duration", "", "Video duration: short, medium, long")
	cmd.Flags().StringVar(&searchPublishedAfter, "published-after", "", "RFC3339 timestamp for earliest publish date")
	cmd.Flags().StringVar(&searchPublishedBefore, "published-before", "", "RFC3339 timestamp for latest publish date")
	cmd.Flags().StringVar(&searchPart, "part", "snippet", "Comma-separated list of resource parts")

	return cmd
}

func runSearch(cmd *cobra.Command, args []string) error {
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

	// Execute search
	result, err := performSearch(ytClient)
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

func performSearch(ytClient *client.Client) (*youtube.SearchListResponse, error) {
	// Create a fetcher function that handles pagination
	fetcher := func(token string) (*youtube.SearchListResponse, error) {
		call := ytClient.Service.Search.List(strings.Split(searchPart, ","))

		// Apply search filters
		if searchQuery != "" {
			call = call.Q(searchQuery)
		}
		if searchType != "" {
			call = call.Type(searchType)
		}
		if searchChannelID != "" {
			call = call.ChannelId(searchChannelID)
		}
		if searchOrder != "" {
			call = call.Order(searchOrder)
		}
		if searchDuration != "" {
			call = call.VideoDuration(searchDuration)
		}
		if searchPublishedAfter != "" {
			call = call.PublishedAfter(searchPublishedAfter)
		}
		if searchPublishedBefore != "" {
			call = call.PublishedBefore(searchPublishedBefore)
		}

		// Apply pagination
		if maxResults > 0 {
			call = call.MaxResults(maxResults)
		}

		// Use provided token for pagination, or pageToken flag if no token provided
		if token != "" {
			call = call.PageToken(token)
		} else if pageToken != "" {
			call = call.PageToken(pageToken)
		}

		return call.Do()
	}

	// Use pagination helper if --all-pages is set
	return paginateSearch(fetcher)
}
