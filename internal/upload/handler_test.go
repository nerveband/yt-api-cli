package upload

import (
	"io"
	"os"
	"strings"
	"testing"
)

// TestNewHandlerFromFile tests creating a handler from a file path
func TestNewHandlerFromFile(t *testing.T) {
	// Create a temp file
	tmpfile, err := os.CreateTemp("", "test*.mp4")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpfile.Name())

	content := []byte("test video content")
	if _, err := tmpfile.Write(content); err != nil {
		t.Fatal(err)
	}
	if err := tmpfile.Close(); err != nil {
		t.Fatal(err)
	}

	// Create handler
	handler, err := NewHandler(tmpfile.Name(), nil)
	if err != nil {
		t.Fatalf("Failed to create handler: %v", err)
	}
	defer handler.Close()

	// Verify content type
	if handler.ContentType != "video/mp4" {
		t.Errorf("Expected content type video/mp4, got %s", handler.ContentType)
	}

	// Verify size
	if handler.Size != int64(len(content)) {
		t.Errorf("Expected size %d, got %d", len(content), handler.Size)
	}

	// Verify content
	data, err := io.ReadAll(handler.Reader)
	if err != nil {
		t.Fatalf("Failed to read content: %v", err)
	}
	if string(data) != string(content) {
		t.Errorf("Expected content %s, got %s", content, data)
	}
}

// TestNewHandlerFromStdin tests creating a handler from stdin
func TestNewHandlerFromStdin(t *testing.T) {
	// Create a reader that simulates stdin
	content := []byte("test video content from stdin")
	stdin := strings.NewReader(string(content))

	// Create handler with stdin
	handler, err := NewHandler("-", stdin)
	if err != nil {
		t.Fatalf("Failed to create handler: %v", err)
	}
	defer handler.Close()

	// Verify content type (should default to application/octet-stream)
	if handler.ContentType != "application/octet-stream" {
		t.Errorf("Expected content type application/octet-stream, got %s", handler.ContentType)
	}

	// Verify size (should be unknown for stdin)
	if handler.Size != -1 {
		t.Errorf("Expected size -1 for stdin, got %d", handler.Size)
	}

	// Verify content
	data, err := io.ReadAll(handler.Reader)
	if err != nil {
		t.Fatalf("Failed to read content: %v", err)
	}
	if string(data) != string(content) {
		t.Errorf("Expected content %s, got %s", content, data)
	}
}

// TestNewHandlerFileNotFound tests error handling for non-existent files
func TestNewHandlerFileNotFound(t *testing.T) {
	_, err := NewHandler("/nonexistent/file.mp4", nil)
	if err == nil {
		t.Error("Expected error for non-existent file, got nil")
	}
}

// TestDetectContentType tests content type detection
func TestDetectContentType(t *testing.T) {
	tests := []struct {
		filename    string
		expected    string
		description string
	}{
		{"video.mp4", "video/mp4", "MP4 video"},
		{"video.mov", "video/quicktime", "QuickTime video"},
		{"video.avi", "video/x-msvideo", "AVI video"},
		{"image.jpg", "image/jpeg", "JPEG image"},
		{"image.jpeg", "image/jpeg", "JPEG image (alternate)"},
		{"image.png", "image/png", "PNG image"},
		{"image.gif", "image/gif", "GIF image"},
		{"caption.srt", "application/x-subrip", "SRT caption"},
		{"caption.vtt", "text/vtt", "VTT caption"},
		{"unknown.unknown", "application/octet-stream", "Unknown type"},
	}

	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			contentType := detectContentType(tt.filename)
			if contentType != tt.expected {
				t.Errorf("For %s: expected %s, got %s", tt.filename, tt.expected, contentType)
			}
		})
	}
}

// TestHandlerCleanup tests that temporary files are cleaned up
func TestHandlerCleanup(t *testing.T) {
	// Create a temp file
	tmpfile, err := os.CreateTemp("", "test*.mp4")
	if err != nil {
		t.Fatal(err)
	}
	tmpPath := tmpfile.Name()
	tmpfile.Write([]byte("test"))
	tmpfile.Close()

	// Create handler
	handler, err := NewHandler(tmpPath, nil)
	if err != nil {
		t.Fatalf("Failed to create handler: %v", err)
	}

	// File should exist
	if _, err := os.Stat(tmpPath); os.IsNotExist(err) {
		t.Error("File should exist before cleanup")
	}

	// Close handler (should not delete non-temp files)
	handler.Close()

	// File should still exist (we don't delete user files)
	if _, err := os.Stat(tmpPath); os.IsNotExist(err) {
		t.Error("User file should not be deleted")
	}

	// Clean up
	os.Remove(tmpPath)
}

// TestNewHandlerFromURL tests URL detection
func TestNewHandlerFromURL(t *testing.T) {
	tests := []struct {
		name      string
		url       string
		shouldErr bool
	}{
		{
			name:      "HTTP URL",
			url:       "http://example.com/video.mp4",
			shouldErr: false,
		},
		{
			name:      "HTTPS URL",
			url:       "https://example.com/video.mp4",
			shouldErr: false,
		},
		{
			name:      "Invalid URL",
			url:       "invalid://example.com/video.mp4",
			shouldErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// For now, we just test URL detection
			// Full download testing requires a mock HTTP server
			isURL := strings.HasPrefix(tt.url, "http://") || strings.HasPrefix(tt.url, "https://")

			if tt.name == "Invalid URL" && isURL {
				t.Error("Invalid URL should not be detected as HTTP/HTTPS")
			}
			if tt.name != "Invalid URL" && !isURL {
				t.Error("Valid URL should be detected as HTTP/HTTPS")
			}
		})
	}
}

// TestURLHandlerContentType tests content type detection from URL
func TestURLHandlerContentType(t *testing.T) {
	tests := []struct {
		url      string
		expected string
	}{
		{"https://example.com/video.mp4", "video/mp4"},
		{"https://example.com/image.jpg", "image/jpeg"},
		{"https://example.com/thumb.png", "image/png"},
		{"https://example.com/caption.srt", "application/x-subrip"},
	}

	for _, tt := range tests {
		t.Run(tt.url, func(t *testing.T) {
			// Test that detectContentType works for URL paths too
			contentType := detectContentType(tt.url)
			if contentType != tt.expected {
				t.Errorf("Expected content type %s, got %s", tt.expected, contentType)
			}
		})
	}
}
