package client

import (
	"context"
	"fmt"
	"net/http"

	"google.golang.org/api/option"
	"google.golang.org/api/youtube/v3"
)

// Client wraps the YouTube Data API v3 client
type Client struct {
	Service *youtube.Service
}

// NewClient creates a new YouTube API client with the provided HTTP client
// The HTTP client should already be configured with authentication credentials
func NewClient(ctx context.Context, httpClient *http.Client) (*Client, error) {
	if httpClient == nil {
		return nil, fmt.Errorf("HTTP client cannot be nil")
	}

	// Create YouTube service with authenticated HTTP client
	service, err := youtube.NewService(ctx, option.WithHTTPClient(httpClient))
	if err != nil {
		return nil, fmt.Errorf("failed to create YouTube service: %w", err)
	}

	return &Client{
		Service: service,
	}, nil
}
