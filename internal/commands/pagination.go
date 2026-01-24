package commands

import (
	"reflect"
	"time"

	"google.golang.org/api/youtube/v3"
)

const (
	// maxPagesLimit is a safety limit to prevent infinite loops
	maxPagesLimit = 100
	// rateLimitDelay is the delay between pagination requests
	rateLimitDelay = 100 * time.Millisecond
)

// paginateVideos fetches all pages of video results
func paginateVideos(fetcher func(string) (*youtube.VideoListResponse, error)) (*youtube.VideoListResponse, error) {
	if !allPages {
		return fetcher("")
	}

	var allItems []*youtube.Video
	var firstResponse *youtube.VideoListResponse
	pageToken := ""
	pageCount := 0

	for {
		if pageCount >= maxPagesLimit {
			break
		}

		resp, err := fetcher(pageToken)
		if err != nil {
			return nil, err
		}

		if firstResponse == nil {
			firstResponse = resp
		}

		allItems = append(allItems, resp.Items...)
		pageCount++

		if resp.NextPageToken == "" {
			break
		}

		pageToken = resp.NextPageToken
		time.Sleep(rateLimitDelay)
	}

	// Return aggregated result
	result := firstResponse
	result.Items = allItems
	result.NextPageToken = "" // Clear since we fetched all pages
	return result, nil
}

// paginateChannels fetches all pages of channel results
func paginateChannels(fetcher func(string) (*youtube.ChannelListResponse, error)) (*youtube.ChannelListResponse, error) {
	if !allPages {
		return fetcher("")
	}

	var allItems []*youtube.Channel
	var firstResponse *youtube.ChannelListResponse
	pageToken := ""
	pageCount := 0

	for {
		if pageCount >= maxPagesLimit {
			break
		}

		resp, err := fetcher(pageToken)
		if err != nil {
			return nil, err
		}

		if firstResponse == nil {
			firstResponse = resp
		}

		allItems = append(allItems, resp.Items...)
		pageCount++

		if resp.NextPageToken == "" {
			break
		}

		pageToken = resp.NextPageToken
		time.Sleep(rateLimitDelay)
	}

	result := firstResponse
	result.Items = allItems
	result.NextPageToken = ""
	return result, nil
}

// paginatePlaylists fetches all pages of playlist results
func paginatePlaylists(fetcher func(string) (*youtube.PlaylistListResponse, error)) (*youtube.PlaylistListResponse, error) {
	if !allPages {
		return fetcher("")
	}

	var allItems []*youtube.Playlist
	var firstResponse *youtube.PlaylistListResponse
	pageToken := ""
	pageCount := 0

	for {
		if pageCount >= maxPagesLimit {
			break
		}

		resp, err := fetcher(pageToken)
		if err != nil {
			return nil, err
		}

		if firstResponse == nil {
			firstResponse = resp
		}

		allItems = append(allItems, resp.Items...)
		pageCount++

		if resp.NextPageToken == "" {
			break
		}

		pageToken = resp.NextPageToken
		time.Sleep(rateLimitDelay)
	}

	result := firstResponse
	result.Items = allItems
	result.NextPageToken = ""
	return result, nil
}

// paginatePlaylistItems fetches all pages of playlist item results
func paginatePlaylistItems(fetcher func(string) (*youtube.PlaylistItemListResponse, error)) (*youtube.PlaylistItemListResponse, error) {
	if !allPages {
		return fetcher("")
	}

	var allItems []*youtube.PlaylistItem
	var firstResponse *youtube.PlaylistItemListResponse
	pageToken := ""
	pageCount := 0

	for {
		if pageCount >= maxPagesLimit {
			break
		}

		resp, err := fetcher(pageToken)
		if err != nil {
			return nil, err
		}

		if firstResponse == nil {
			firstResponse = resp
		}

		allItems = append(allItems, resp.Items...)
		pageCount++

		if resp.NextPageToken == "" {
			break
		}

		pageToken = resp.NextPageToken
		time.Sleep(rateLimitDelay)
	}

	result := firstResponse
	result.Items = allItems
	result.NextPageToken = ""
	return result, nil
}

// paginateSearch fetches all pages of search results
func paginateSearch(fetcher func(string) (*youtube.SearchListResponse, error)) (*youtube.SearchListResponse, error) {
	if !allPages {
		return fetcher("")
	}

	var allItems []*youtube.SearchResult
	var firstResponse *youtube.SearchListResponse
	pageToken := ""
	pageCount := 0

	for {
		if pageCount >= maxPagesLimit {
			break
		}

		resp, err := fetcher(pageToken)
		if err != nil {
			return nil, err
		}

		if firstResponse == nil {
			firstResponse = resp
		}

		allItems = append(allItems, resp.Items...)
		pageCount++

		if resp.NextPageToken == "" {
			break
		}

		pageToken = resp.NextPageToken
		time.Sleep(rateLimitDelay)
	}

	result := firstResponse
	result.Items = allItems
	result.NextPageToken = ""
	return result, nil
}

// paginateCommentThreads fetches all pages of comment thread results
func paginateCommentThreads(fetcher func(string) (*youtube.CommentThreadListResponse, error)) (*youtube.CommentThreadListResponse, error) {
	if !allPages {
		return fetcher("")
	}

	var allItems []*youtube.CommentThread
	var firstResponse *youtube.CommentThreadListResponse
	pageToken := ""
	pageCount := 0

	for {
		if pageCount >= maxPagesLimit {
			break
		}

		resp, err := fetcher(pageToken)
		if err != nil {
			return nil, err
		}

		if firstResponse == nil {
			firstResponse = resp
		}

		allItems = append(allItems, resp.Items...)
		pageCount++

		if resp.NextPageToken == "" {
			break
		}

		pageToken = resp.NextPageToken
		time.Sleep(rateLimitDelay)
	}

	result := firstResponse
	result.Items = allItems
	result.NextPageToken = ""
	return result, nil
}

// paginateComments fetches all pages of comment results
func paginateComments(fetcher func(string) (*youtube.CommentListResponse, error)) (*youtube.CommentListResponse, error) {
	if !allPages {
		return fetcher("")
	}

	var allItems []*youtube.Comment
	var firstResponse *youtube.CommentListResponse
	pageToken := ""
	pageCount := 0

	for {
		if pageCount >= maxPagesLimit {
			break
		}

		resp, err := fetcher(pageToken)
		if err != nil {
			return nil, err
		}

		if firstResponse == nil {
			firstResponse = resp
		}

		allItems = append(allItems, resp.Items...)
		pageCount++

		if resp.NextPageToken == "" {
			break
		}

		pageToken = resp.NextPageToken
		time.Sleep(rateLimitDelay)
	}

	result := firstResponse
	result.Items = allItems
	result.NextPageToken = ""
	return result, nil
}

// paginateSubscriptions fetches all pages of subscription results
func paginateSubscriptions(fetcher func(string) (*youtube.SubscriptionListResponse, error)) (*youtube.SubscriptionListResponse, error) {
	if !allPages {
		return fetcher("")
	}

	var allItems []*youtube.Subscription
	var firstResponse *youtube.SubscriptionListResponse
	pageToken := ""
	pageCount := 0

	for {
		if pageCount >= maxPagesLimit {
			break
		}

		resp, err := fetcher(pageToken)
		if err != nil {
			return nil, err
		}

		if firstResponse == nil {
			firstResponse = resp
		}

		allItems = append(allItems, resp.Items...)
		pageCount++

		if resp.NextPageToken == "" {
			break
		}

		pageToken = resp.NextPageToken
		time.Sleep(rateLimitDelay)
	}

	result := firstResponse
	result.Items = allItems
	result.NextPageToken = ""
	return result, nil
}

// paginateActivities fetches all pages of activity results
func paginateActivities(fetcher func(string) (*youtube.ActivityListResponse, error)) (*youtube.ActivityListResponse, error) {
	if !allPages {
		return fetcher("")
	}

	var allItems []*youtube.Activity
	var firstResponse *youtube.ActivityListResponse
	pageToken := ""
	pageCount := 0

	for {
		if pageCount >= maxPagesLimit {
			break
		}

		resp, err := fetcher(pageToken)
		if err != nil {
			return nil, err
		}

		if firstResponse == nil {
			firstResponse = resp
		}

		allItems = append(allItems, resp.Items...)
		pageCount++

		if resp.NextPageToken == "" {
			break
		}

		pageToken = resp.NextPageToken
		time.Sleep(rateLimitDelay)
	}

	result := firstResponse
	result.Items = allItems
	result.NextPageToken = ""
	return result, nil
}

// paginatePlaylistImages fetches all pages of playlist image results
func paginatePlaylistImages(fetcher func(string) (*youtube.PlaylistImageListResponse, error)) (*youtube.PlaylistImageListResponse, error) {
	if !allPages {
		return fetcher("")
	}

	var allItems []*youtube.PlaylistImage
	var firstResponse *youtube.PlaylistImageListResponse
	pageToken := ""
	pageCount := 0

	for {
		if pageCount >= maxPagesLimit {
			break
		}

		resp, err := fetcher(pageToken)
		if err != nil {
			return nil, err
		}

		if firstResponse == nil {
			firstResponse = resp
		}

		allItems = append(allItems, resp.Items...)
		pageCount++

		if resp.NextPageToken == "" {
			break
		}

		pageToken = resp.NextPageToken
		time.Sleep(rateLimitDelay)
	}

	result := firstResponse
	result.Items = allItems
	result.NextPageToken = ""
	return result, nil
}

// paginateMembers fetches all pages of member results
func paginateMembers(fetcher func(string) (*youtube.MemberListResponse, error)) (*youtube.MemberListResponse, error) {
	if !allPages {
		return fetcher("")
	}

	var allItems []*youtube.Member
	var firstResponse *youtube.MemberListResponse
	pageToken := ""
	pageCount := 0

	for {
		if pageCount >= maxPagesLimit {
			break
		}

		resp, err := fetcher(pageToken)
		if err != nil {
			return nil, err
		}

		if firstResponse == nil {
			firstResponse = resp
		}

		allItems = append(allItems, resp.Items...)
		pageCount++

		if resp.NextPageToken == "" {
			break
		}

		pageToken = resp.NextPageToken
		time.Sleep(rateLimitDelay)
	}

	result := firstResponse
	result.Items = allItems
	result.NextPageToken = ""
	return result, nil
}

// getNextPageToken extracts the next page token from a response using reflection
func getNextPageToken(response interface{}) string {
	v := reflect.ValueOf(response)
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}
	if v.Kind() != reflect.Struct {
		return ""
	}
	field := v.FieldByName("NextPageToken")
	if !field.IsValid() {
		return ""
	}
	return field.String()
}
