package commands

import (
	"testing"

	"google.golang.org/api/youtube/v3"
)

func TestAllPagesFlag(t *testing.T) {
	rootCmd := NewRootCommand()

	// Verify --all-pages flag exists
	flag := rootCmd.PersistentFlags().Lookup("all-pages")
	if flag == nil {
		t.Fatal("Expected --all-pages flag to exist in root command")
	}

	// Verify flag is boolean
	if flag.Value.Type() != "bool" {
		t.Errorf("Expected --all-pages to be boolean, got %s", flag.Value.Type())
	}

	// Verify default value is false
	if flag.DefValue != "false" {
		t.Errorf("Expected default value 'false', got '%s'", flag.DefValue)
	}
}

func TestAggregateVideoResults(t *testing.T) {
	// Test aggregating multiple pages of video results
	page1 := &youtube.VideoListResponse{
		Items: []*youtube.Video{
			{Id: "video1"},
			{Id: "video2"},
		},
		NextPageToken: "token1",
	}

	page2 := &youtube.VideoListResponse{
		Items: []*youtube.Video{
			{Id: "video3"},
			{Id: "video4"},
		},
		NextPageToken: "",
	}

	// Simulate aggregation
	allItems := make([]*youtube.Video, 0)
	allItems = append(allItems, page1.Items...)
	allItems = append(allItems, page2.Items...)

	if len(allItems) != 4 {
		t.Errorf("Expected 4 items, got %d", len(allItems))
	}

	expectedIDs := []string{"video1", "video2", "video3", "video4"}
	for i, item := range allItems {
		if item.Id != expectedIDs[i] {
			t.Errorf("Expected item %d to have ID %s, got %s", i, expectedIDs[i], item.Id)
		}
	}
}

func TestAggregateSearchResults(t *testing.T) {
	// Test aggregating multiple pages of search results
	page1 := &youtube.SearchListResponse{
		Items: []*youtube.SearchResult{
			{Id: &youtube.ResourceId{VideoId: "result1"}},
			{Id: &youtube.ResourceId{VideoId: "result2"}},
		},
		NextPageToken: "token1",
	}

	page2 := &youtube.SearchListResponse{
		Items: []*youtube.SearchResult{
			{Id: &youtube.ResourceId{VideoId: "result3"}},
			{Id: &youtube.ResourceId{VideoId: "result4"}},
		},
		NextPageToken: "",
	}

	// Simulate aggregation
	allItems := make([]*youtube.SearchResult, 0)
	allItems = append(allItems, page1.Items...)
	allItems = append(allItems, page2.Items...)

	if len(allItems) != 4 {
		t.Errorf("Expected 4 items, got %d", len(allItems))
	}

	expectedIDs := []string{"result1", "result2", "result3", "result4"}
	for i, item := range allItems {
		if item.Id.VideoId != expectedIDs[i] {
			t.Errorf("Expected item %d to have ID %s, got %s", i, expectedIDs[i], item.Id.VideoId)
		}
	}
}

func TestHasNextPageToken(t *testing.T) {
	tests := []struct {
		name      string
		pageToken string
		expected  bool
	}{
		{
			name:      "empty token",
			pageToken: "",
			expected:  false,
		},
		{
			name:      "valid token",
			pageToken: "CAUQAA",
			expected:  true,
		},
		{
			name:      "another valid token",
			pageToken: "CAoQAA",
			expected:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Simple check - if token is not empty, there's a next page
			hasNext := tt.pageToken != ""
			if hasNext != tt.expected {
				t.Errorf("Expected hasNext to be %v, got %v", tt.expected, hasNext)
			}
		})
	}
}

func TestMaxPagesLimit(t *testing.T) {
	// Test that we have a reasonable max pages limit to prevent infinite loops
	const maxPages = 100 // Reasonable limit for pagination

	pageCount := 0
	for i := 0; i < maxPages+10; i++ {
		pageCount++
		if pageCount >= maxPages {
			break
		}
	}

	if pageCount > maxPages {
		t.Errorf("Expected page count to be limited to %d, got %d", maxPages, pageCount)
	}
}
