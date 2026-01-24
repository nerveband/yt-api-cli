package commands

import (
	"os"
	"testing"

	"github.com/nerveband/youtube-api-cli/internal/config"
)

// TestDownloadCaptionToFile tests downloading a caption to a file
func TestDownloadCaptionToFile(t *testing.T) {
	cfg = &config.Config{
		DefaultOutput: "json",
		DefaultAuth:   "oauth",
	}

	oldExitFunc := exitFunc
	defer func() { exitFunc = oldExitFunc }()

	exitFunc = func(code int) {
		panic("exit called")
	}

	// Create temp output file
	tmpfile, err := os.CreateTemp("", "caption*.srt")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpfile.Name())
	tmpfile.Close()

	cmd := newDownloadCommand()

	// Set args for caption download
	cmd.SetArgs([]string{
		"caption",
		"--caption-id", "CAPxxx",
		"--output", tmpfile.Name(),
	})

	// Execute should fail with auth error
	defer func() {
		if r := recover(); r == nil {
			t.Error("Expected panic from exitFunc due to auth error, but got none")
		}
	}()

	cmd.Execute()
}

// TestDownloadCaptionToStdout tests downloading a caption to stdout
func TestDownloadCaptionToStdout(t *testing.T) {
	cfg = &config.Config{
		DefaultOutput: "json",
		DefaultAuth:   "oauth",
	}

	oldExitFunc := exitFunc
	defer func() { exitFunc = oldExitFunc }()

	exitFunc = func(code int) {
		panic("exit called")
	}

	cmd := newDownloadCommand()

	// Set args for caption download to stdout
	cmd.SetArgs([]string{
		"caption",
		"--caption-id", "CAPxxx",
		"--output", "-",
	})

	// Execute should fail with auth error
	defer func() {
		if r := recover(); r == nil {
			t.Error("Expected panic from exitFunc due to auth error, but got none")
		}
	}()

	cmd.Execute()
}

// TestDownloadCaptionMissingID tests error handling for missing caption ID
func TestDownloadCaptionMissingID(t *testing.T) {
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

	cmd := newDownloadCommand()

	// Set args without caption ID (required flag)
	cmd.SetArgs([]string{
		"caption",
		"--output", "test.srt",
	})

	defer func() {
		if r := recover(); r != nil {
			// Cobra will handle missing required flags
			// which typically results in a general error
			if exitCode != 1 && exitCode != 4 {
				t.Errorf("Expected exit code 1 or 4, got %d", exitCode)
			}
		}
	}()

	cmd.Execute()
}
