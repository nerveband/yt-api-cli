package client

import (
	"context"
	"net/http"
	"testing"
)

func TestNewClient(t *testing.T) {
	// Create a mock HTTP client
	httpClient := &http.Client{}

	client, err := NewClient(context.Background(), httpClient)
	if err != nil {
		t.Fatalf("Failed to create YouTube client: %v", err)
	}

	if client == nil {
		t.Fatal("Client should not be nil")
	}

	if client.Service == nil {
		t.Error("YouTube service should not be nil")
	}
}

func TestNewClientNilHTTPClient(t *testing.T) {
	_, err := NewClient(context.Background(), nil)
	if err == nil {
		t.Error("Expected error when creating client with nil HTTP client")
	}
}

func TestClientService(t *testing.T) {
	httpClient := &http.Client{}
	client, err := NewClient(context.Background(), httpClient)
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}

	service := client.Service
	if service == nil {
		t.Error("GetService should return non-nil service")
	}
}
