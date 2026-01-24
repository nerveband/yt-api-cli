package commands

import (
	"os"
	"testing"

	"github.com/nerveband/youtube-api-cli/internal/config"
)

// TestUploadVideoWithFlags tests uploading a video using command-line flags
func TestUploadVideoWithFlags(t *testing.T) {
	// Setup test environment
	cfg = &config.Config{
		DefaultOutput: "json",
		DefaultAuth:   "oauth",
	}

	oldExitFunc := exitFunc
	defer func() { exitFunc = oldExitFunc }()

	exitFunc = func(code int) {
		panic("exit called")
	}

	// Create temp video file
	tmpfile, err := os.CreateTemp("", "test*.mp4")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpfile.Name())

	tmpfile.Write([]byte("test video content"))
	tmpfile.Close()

	// Create upload command
	cmd := newUploadCommand()

	// Set flags for video upload
	cmd.SetArgs([]string{
		"video",
		tmpfile.Name(),
		"--title", "Test Video",
		"--privacy", "private",
	})

	// Execute should fail with auth error (no credentials configured)
	defer func() {
		if r := recover(); r == nil {
			t.Error("Expected panic from exitFunc due to auth error, but got none")
		}
	}()

	cmd.Execute()
}

// TestUploadThumbnailWithFlags tests uploading a thumbnail
func TestUploadThumbnailWithFlags(t *testing.T) {
	cfg = &config.Config{
		DefaultOutput: "json",
		DefaultAuth:   "oauth",
	}

	oldExitFunc := exitFunc
	defer func() { exitFunc = oldExitFunc }()

	exitFunc = func(code int) {
		panic("exit called")
	}

	// Create temp image file
	tmpfile, err := os.CreateTemp("", "test*.jpg")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpfile.Name())

	tmpfile.Write([]byte("test image content"))
	tmpfile.Close()

	cmd := newUploadCommand()

	// Set args for thumbnail upload
	cmd.SetArgs([]string{
		"thumbnail",
		tmpfile.Name(),
		"--video-id", "VIDxxx",
	})

	// Execute should fail with auth error
	defer func() {
		if r := recover(); r == nil {
			t.Error("Expected panic from exitFunc due to auth error, but got none")
		}
	}()

	cmd.Execute()
}

// TestUploadCaptionWithFlags tests uploading a caption file
func TestUploadCaptionWithFlags(t *testing.T) {
	cfg = &config.Config{
		DefaultOutput: "json",
		DefaultAuth:   "oauth",
	}

	oldExitFunc := exitFunc
	defer func() { exitFunc = oldExitFunc }()

	exitFunc = func(code int) {
		panic("exit called")
	}

	// Create temp caption file
	tmpfile, err := os.CreateTemp("", "test*.srt")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpfile.Name())

	tmpfile.Write([]byte("1\n00:00:00,000 --> 00:00:01,000\nTest caption"))
	tmpfile.Close()

	cmd := newUploadCommand()

	// Set args for caption upload
	cmd.SetArgs([]string{
		"caption",
		tmpfile.Name(),
		"--video-id", "VIDxxx",
		"--language", "en",
	})

	// Execute should fail with auth error
	defer func() {
		if r := recover(); r == nil {
			t.Error("Expected panic from exitFunc due to auth error, but got none")
		}
	}()

	cmd.Execute()
}

// TestUploadVideoMissingFile tests error handling for missing file
func TestUploadVideoMissingFile(t *testing.T) {
	cfg = &config.Config{
		DefaultOutput: "json",
		DefaultAuth:   "oauth",
	}

	oldExitFunc := exitFunc
	defer func() { exitFunc = oldExitFunc }()

	var exitCode int
	exitFunc = func(code int) {
		exitCode = code
		panic("exit called")
	}

	cmd := newUploadCommand()

	// Set args with non-existent file
	cmd.SetArgs([]string{
		"video",
		"/nonexistent/file.mp4",
		"--title", "Test",
	})

	defer func() {
		if r := recover(); r != nil {
			// Should exit with input error code
			if exitCode != 4 {
				t.Errorf("Expected exit code 4 (input error), got %d", exitCode)
			}
		}
	}()

	cmd.Execute()
}
