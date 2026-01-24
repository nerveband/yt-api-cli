package upload

import (
	"context"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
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

	// Handle URL
	if strings.HasPrefix(source, "http://") || strings.HasPrefix(source, "https://") {
		return newURLHandler(source)
	}

	// Handle file path
	return newFileHandler(source)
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

// newURLHandler creates a handler from a URL by downloading the file
func newURLHandler(urlStr string) (*Handler, error) {
	// Parse URL
	parsedURL, err := url.Parse(urlStr)
	if err != nil {
		return nil, fmt.Errorf("invalid URL: %w", err)
	}

	// Create HTTP client with timeout
	client := &http.Client{}
	ctx := context.Background()

	// Create request
	req, err := http.NewRequestWithContext(ctx, "GET", urlStr, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Download file
	fmt.Fprintf(os.Stderr, "Downloading from %s...\n", urlStr)
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to download: %w", err)
	}
	defer resp.Body.Close()

	// Check status code
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("download failed with status: %s", resp.Status)
	}

	// Get content type from headers or URL
	contentType := resp.Header.Get("Content-Type")
	if contentType == "" {
		contentType = detectContentType(parsedURL.Path)
	} else {
		// Remove charset if present
		if idx := strings.Index(contentType, ";"); idx > 0 {
			contentType = contentType[:idx]
		}
		contentType = strings.TrimSpace(contentType)
	}

	// Get file size from Content-Length header
	size := resp.ContentLength

	// Create temp file
	tmpfile, err := os.CreateTemp("", "yt-api-download-*"+filepath.Ext(parsedURL.Path))
	if err != nil {
		return nil, fmt.Errorf("failed to create temp file: %w", err)
	}

	// Create progress reporter for download
	progress := NewProgressReporterWithOperation(os.Stderr, size, false, "Downloading")

	// Copy with progress
	buf := make([]byte, 32*1024) // 32KB buffer
	var written int64
	for {
		nr, er := resp.Body.Read(buf)
		if nr > 0 {
			nw, ew := tmpfile.Write(buf[0:nr])
			if nw > 0 {
				written += int64(nw)
				progress.Update(written)
			}
			if ew != nil {
				tmpfile.Close()
				os.Remove(tmpfile.Name())
				return nil, fmt.Errorf("write error: %w", ew)
			}
			if nr != nw {
				tmpfile.Close()
				os.Remove(tmpfile.Name())
				return nil, fmt.Errorf("short write")
			}
		}
		if er != nil {
			if er != io.EOF {
				tmpfile.Close()
				os.Remove(tmpfile.Name())
				return nil, fmt.Errorf("read error: %w", er)
			}
			break
		}
	}

	progress.Complete()

	// Seek back to beginning
	if _, err := tmpfile.Seek(0, 0); err != nil {
		tmpfile.Close()
		os.Remove(tmpfile.Name())
		return nil, fmt.Errorf("failed to seek temp file: %w", err)
	}

	tmpPath := tmpfile.Name()

	return &Handler{
		Reader:      tmpfile,
		ContentType: contentType,
		Size:        written,
		cleanup: func() error {
			tmpfile.Close()
			return os.Remove(tmpPath)
		},
	}, nil
}

// Close releases resources held by the handler
func (h *Handler) Close() error {
	if h.cleanup != nil {
		return h.cleanup()
	}
	return nil
}
