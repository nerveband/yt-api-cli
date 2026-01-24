package commands

import (
	"os"
	"testing"

	"github.com/nerveband/youtube-api-cli/internal/config"
)

// TestUpdatePlaylistWithFlags tests updating a playlist using flags
func TestUpdatePlaylistWithFlags(t *testing.T) {
	cfg = &config.Config{
		DefaultOutput: "json",
		DefaultAuth:   "oauth",
	}

	oldExitFunc := exitFunc
	defer func() { exitFunc = oldExitFunc }()

	exitFunc = func(code int) {
		panic("exit called")
	}

	cmd := newUpdateCommand()

	// Set flags for playlist update
	cmd.SetArgs([]string{
		"playlists",
		"--id", "PLtest123",
		"--title", "Updated Playlist Title",
	})

	// Execute should fail with auth error
	defer func() {
		if r := recover(); r == nil {
			t.Error("Expected panic from exitFunc due to auth error, but got none")
		}
	}()

	cmd.Execute()
}

// TestUpdatePlaylistWithJSON tests updating a playlist using JSON input
func TestUpdatePlaylistWithJSON(t *testing.T) {
	cfg = &config.Config{
		DefaultOutput: "json",
		DefaultAuth:   "oauth",
	}

	oldExitFunc := exitFunc
	defer func() { exitFunc = oldExitFunc }()

	exitFunc = func(code int) {
		panic("exit called")
	}

	cmd := newUpdateCommand()

	playlistJSON := `{
		"id": "PLtest123",
		"snippet": {
			"title": "Updated Title"
		}
	}`

	tmpfile, err := os.CreateTemp("", "playlist*.json")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpfile.Name())

	if _, err := tmpfile.Write([]byte(playlistJSON)); err != nil {
		t.Fatal(err)
	}
	if err := tmpfile.Close(); err != nil {
		t.Fatal(err)
	}

	cmd.SetArgs([]string{
		"playlists",
		"--input", tmpfile.Name(),
	})

	defer func() {
		if r := recover(); r == nil {
			t.Error("Expected panic from exitFunc due to auth error, but got none")
		}
	}()

	cmd.Execute()
}

// TestUpdateVideoWithFlags tests updating video metadata
func TestUpdateVideoWithFlags(t *testing.T) {
	cfg = &config.Config{
		DefaultOutput: "json",
		DefaultAuth:   "oauth",
	}

	oldExitFunc := exitFunc
	defer func() { exitFunc = oldExitFunc }()

	exitFunc = func(code int) {
		panic("exit called")
	}

	cmd := newUpdateCommand()

	cmd.SetArgs([]string{
		"videos",
		"--id", "dQw4w9WgXcQ",
		"--title", "Updated Video Title",
		"--description", "Updated description",
	})

	defer func() {
		if r := recover(); r == nil {
			t.Error("Expected panic from exitFunc due to auth error, but got none")
		}
	}()

	cmd.Execute()
}

// TestUpdatePlaylistMissingID tests that ID is required for updates
func TestUpdatePlaylistMissingID(t *testing.T) {
	cfg = &config.Config{
		DefaultOutput: "json",
		DefaultAuth:   "oauth",
	}

	oldExitFunc := exitFunc
	defer func() { exitFunc = oldExitFunc }()

	exitFunc = func(code int) {
		panic("exit called")
	}

	cmd := newUpdateCommand()

	cmd.SetArgs([]string{
		"playlists",
		"--title", "Updated Title",
	})

	defer func() {
		if r := recover(); r == nil {
			t.Error("Expected panic from exitFunc due to missing ID, but got none")
		}
	}()

	cmd.Execute()
}

// TestUpdateInvalidResource tests updating an invalid resource
func TestUpdateInvalidResource(t *testing.T) {
	cfg = &config.Config{
		DefaultOutput: "json",
		DefaultAuth:   "oauth",
	}

	oldExitFunc := exitFunc
	defer func() { exitFunc = oldExitFunc }()

	exitFunc = func(code int) {
		panic("exit called")
	}

	cmd := newUpdateCommand()
	cmd.SetArgs([]string{"invalid-resource"})

	defer func() {
		if r := recover(); r == nil {
			t.Error("Expected panic from exitFunc, but got none")
		}
	}()

	cmd.Execute()
}

// TestUpdatePartDefaults tests default part values for update operations
func TestUpdatePartDefaults(t *testing.T) {
	tests := []struct {
		resource string
	}{
		{"playlists"},
		{"videos"},
		{"playlist-items"},
	}

	for _, tt := range tests {
		t.Run(tt.resource, func(t *testing.T) {
			cfg = &config.Config{
				DefaultOutput: "json",
				DefaultAuth:   "oauth",
			}

			oldExitFunc := exitFunc
			defer func() { exitFunc = oldExitFunc }()

			exitFunc = func(code int) {
				panic("exit called")
			}

			cmd := newUpdateCommand()
			cmd.SetArgs([]string{tt.resource, "--id", "test123"})

			defer func() {
				recover() // Just consume the panic
			}()

			cmd.Execute()
		})
	}
}

// TestUpdateChannelWithFlags tests updating a channel
func TestUpdateChannelWithFlags(t *testing.T) {
	cfg = &config.Config{
		DefaultOutput: "json",
		DefaultAuth:   "oauth",
	}

	oldExitFunc := exitFunc
	defer func() { exitFunc = oldExitFunc }()

	exitFunc = func(code int) {
		panic("exit called")
	}

	cmd := newUpdateCommand()

	cmd.SetArgs([]string{
		"channels",
		"--id", "UCtest123",
	})

	defer func() {
		if r := recover(); r == nil {
			t.Error("Expected panic from exitFunc due to auth error, but got none")
		}
	}()

	cmd.Execute()
}

// TestUpdateCommentWithFlags tests updating a comment
func TestUpdateCommentWithFlags(t *testing.T) {
	cfg = &config.Config{
		DefaultOutput: "json",
		DefaultAuth:   "oauth",
	}

	oldExitFunc := exitFunc
	defer func() { exitFunc = oldExitFunc }()

	exitFunc = func(code int) {
		panic("exit called")
	}

	cmd := newUpdateCommand()

	cmd.SetArgs([]string{
		"comments",
		"--id", "testcomment123",
	})

	defer func() {
		if r := recover(); r == nil {
			t.Error("Expected panic from exitFunc due to auth error, but got none")
		}
	}()

	cmd.Execute()
}

// TestUpdateCaptionWithFlags tests updating a caption
func TestUpdateCaptionWithFlags(t *testing.T) {
	cfg = &config.Config{
		DefaultOutput: "json",
		DefaultAuth:   "oauth",
	}

	oldExitFunc := exitFunc
	defer func() { exitFunc = oldExitFunc }()

	exitFunc = func(code int) {
		panic("exit called")
	}

	cmd := newUpdateCommand()

	cmd.SetArgs([]string{
		"captions",
		"--id", "testcaption123",
	})

	defer func() {
		if r := recover(); r == nil {
			t.Error("Expected panic from exitFunc due to auth error, but got none")
		}
	}()

	cmd.Execute()
}

// TestUpdateChannelSectionWithFlags tests updating a channel section
func TestUpdateChannelSectionWithFlags(t *testing.T) {
	cfg = &config.Config{
		DefaultOutput: "json",
		DefaultAuth:   "oauth",
	}

	oldExitFunc := exitFunc
	defer func() { exitFunc = oldExitFunc }()

	exitFunc = func(code int) {
		panic("exit called")
	}

	cmd := newUpdateCommand()

	cmd.SetArgs([]string{
		"channel-sections",
		"--id", "testsection123",
	})

	defer func() {
		if r := recover(); r == nil {
			t.Error("Expected panic from exitFunc due to auth error, but got none")
		}
	}()

	cmd.Execute()
}
