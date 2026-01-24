package upload

import (
	"fmt"
	"io"
	"mime"
	"os"
	"path/filepath"
	"strings"
)

// Handler manages file input for uploads
type Handler struct {
	Reader      io.Reader
	ContentType string
	Size        int64
	cleanup     func() error
}

// NewHandler creates a new upload handler from various input sources
// source can be:
// - A file path (e.g., "/path/to/video.mp4")
// - "-" for stdin (requires stdin parameter)
// - A URL (e.g., "https://example.com/video.mp4") - TODO: implement in future
func NewHandler(source string, stdin io.Reader) (*Handler, error) {
	// Handle stdin
	if source == "-" {
		if stdin == nil {
			return nil, fmt.Errorf("stdin is required when source is '-'")
		}
		return &Handler{
			Reader:      stdin,
			ContentType: "application/octet-stream",
			Size:        -1, // Unknown size for stdin
			cleanup:     func() error { return nil },
		}, nil
	}

	// Handle file path
	if !strings.HasPrefix(source, "http://") && !strings.HasPrefix(source, "https://") {
		return newFileHandler(source)
	}

	// Handle URL (not implemented yet)
	return nil, fmt.Errorf("URL downloads not yet implemented")
}

// newFileHandler creates a handler from a file path
func newFileHandler(path string) (*Handler, error) {
	// Get file info
	info, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("failed to access file: %w", err)
	}

	if info.IsDir() {
		return nil, fmt.Errorf("path is a directory, not a file")
	}

	// Open file
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}

	// Detect content type
	contentType := detectContentType(path)

	return &Handler{
		Reader:      file,
		ContentType: contentType,
		Size:        info.Size(),
		cleanup: func() error {
			return file.Close()
		},
	}, nil
}

// detectContentType determines the MIME type from the file path
func detectContentType(path string) string {
	ext := strings.ToLower(filepath.Ext(path))

	// Custom mappings for types not in mime package or need override
	customTypes := map[string]string{
		".mp4":  "video/mp4",
		".mov":  "video/quicktime",
		".avi":  "video/x-msvideo",
		".mkv":  "video/x-matroska",
		".webm": "video/webm",
		".flv":  "video/x-flv",
		".wmv":  "video/x-ms-wmv",
		".m4v":  "video/x-m4v",
		".srt":  "application/x-subrip",
		".vtt":  "text/vtt",
		".sbv":  "text/sbv",
		".sub":  "text/sub",
	}

	if contentType, ok := customTypes[ext]; ok {
		return contentType
	}

	// Try standard mime package
	contentType := mime.TypeByExtension(ext)
	if contentType != "" {
		// Remove charset if present
		if idx := strings.Index(contentType, ";"); idx > 0 {
			contentType = contentType[:idx]
		}
		return strings.TrimSpace(contentType)
	}

	// Default to octet-stream
	return "application/octet-stream"
}

// Close releases resources held by the handler
func (h *Handler) Close() error {
	if h.cleanup != nil {
		return h.cleanup()
	}
	return nil
}
