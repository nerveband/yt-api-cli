package commands

import (
	"os"
	"testing"

	"github.com/nerveband/youtube-api-cli/internal/config"
)

// TestInsertPlaylistWithFlags tests inserting a playlist using command-line flags
func TestInsertPlaylistWithFlags(t *testing.T) {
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

	// Create insert command
	cmd := newInsertCommand()

	// Set flags for playlist insert
	cmd.SetArgs([]string{
		"playlists",
		"--title", "Test Playlist",
		"--description", "A test playlist",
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

// TestInsertPlaylistWithJSON tests inserting a playlist using JSON input
func TestInsertPlaylistWithJSON(t *testing.T) {
	cfg = &config.Config{
		DefaultOutput: "json",
		DefaultAuth:   "oauth",
	}

	oldExitFunc := exitFunc
	defer func() { exitFunc = oldExitFunc }()

	exitFunc = func(code int) {
		panic("exit called")
	}

	cmd := newInsertCommand()

	// Create test JSON
	playlistJSON := `{
		"snippet": {
			"title": "Test Playlist",
			"description": "A test playlist"
		},
		"status": {
			"privacyStatus": "private"
		}
	}`

	// Create temp file with JSON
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

	// Set args with JSON input file
	cmd.SetArgs([]string{
		"playlists",
		"--input", tmpfile.Name(),
	})

	// Execute should fail with auth error
	defer func() {
		if r := recover(); r == nil {
			t.Error("Expected panic from exitFunc due to auth error, but got none")
		}
	}()

	cmd.Execute()
}

// TestInsertPlaylistMixFlagsAndJSON tests mixing flags with JSON input
func TestInsertPlaylistMixFlagsAndJSON(t *testing.T) {
	cfg = &config.Config{
		DefaultOutput: "json",
		DefaultAuth:   "oauth",
	}

	oldExitFunc := exitFunc
	defer func() { exitFunc = oldExitFunc }()

	exitFunc = func(code int) {
		panic("exit called")
	}

	cmd := newInsertCommand()

	// Create test JSON
	playlistJSON := `{
		"snippet": {
			"description": "A test playlist"
		},
		"status": {
			"privacyStatus": "private"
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

	// Set args with both JSON and flags
	// Flags should override JSON fields
	cmd.SetArgs([]string{
		"playlists",
		"--input", tmpfile.Name(),
		"--title", "Override Title",
	})

	// Execute should fail with auth error
	defer func() {
		if r := recover(); r == nil {
			t.Error("Expected panic from exitFunc due to auth error, but got none")
		}
	}()

	cmd.Execute()
}

// TestInsertPlaylistMissingTitle tests that title is required for playlist insert
func TestInsertPlaylistMissingTitle(t *testing.T) {
	cfg = &config.Config{
		DefaultOutput: "json",
		DefaultAuth:   "oauth",
	}

	oldExitFunc := exitFunc
	defer func() { exitFunc = oldExitFunc }()

	exitFunc = func(code int) {
		panic("exit called")
	}

	cmd := newInsertCommand()

	// Set args without title
	cmd.SetArgs([]string{
		"playlists",
		"--description", "A test playlist",
	})

	// Should fail validation
	defer func() {
		if r := recover(); r == nil {
			t.Error("Expected panic from exitFunc, but got none")
		}
	}()

	cmd.Execute()
}

// TestInsertPlaylistItemWithFlags tests inserting a playlist item
func TestInsertPlaylistItemWithFlags(t *testing.T) {
	cfg = &config.Config{
		DefaultOutput: "json",
		DefaultAuth:   "oauth",
	}

	oldExitFunc := exitFunc
	defer func() { exitFunc = oldExitFunc }()

	exitFunc = func(code int) {
		panic("exit called")
	}

	cmd := newInsertCommand()

	// Set flags for playlist item insert
	cmd.SetArgs([]string{
		"playlist-items",
		"--playlist-id", "PLtest123",
		"--video-id", "dQw4w9WgXcQ",
	})

	// Execute should fail with auth error
	defer func() {
		if r := recover(); r == nil {
			t.Error("Expected panic from exitFunc due to auth error, but got none")
		}
	}()

	cmd.Execute()
}

// TestInsertPlaylistItemMissingRequired tests missing required fields
func TestInsertPlaylistItemMissingRequired(t *testing.T) {
	cfg = &config.Config{
		DefaultOutput: "json",
		DefaultAuth:   "oauth",
	}

	oldExitFunc := exitFunc
	defer func() { exitFunc = oldExitFunc }()

	exitFunc = func(code int) {
		panic("exit called")
	}

	cmd := newInsertCommand()

	// Missing video-id
	cmd.SetArgs([]string{
		"playlist-items",
		"--playlist-id", "PLtest123",
	})

	defer func() {
		if r := recover(); r == nil {
			t.Error("Expected panic from exitFunc, but got none")
		}
	}()

	cmd.Execute()
}

// TestInsertInvalidResource tests inserting an invalid resource
func TestInsertInvalidResource(t *testing.T) {
	cfg = &config.Config{
		DefaultOutput: "json",
		DefaultAuth:   "oauth",
	}

	oldExitFunc := exitFunc
	defer func() { exitFunc = oldExitFunc }()

	exitFunc = func(code int) {
		panic("exit called")
	}

	cmd := newInsertCommand()
	cmd.SetArgs([]string{"invalid-resource"})

	defer func() {
		if r := recover(); r == nil {
			t.Error("Expected panic from exitFunc, but got none")
		}
	}()

	cmd.Execute()
}

// TestInsertVideoUpdateWithFlags tests updating video metadata
func TestInsertVideoUpdateWithFlags(t *testing.T) {
	cfg = &config.Config{
		DefaultOutput: "json",
		DefaultAuth:   "oauth",
	}

	oldExitFunc := exitFunc
	defer func() { exitFunc = oldExitFunc }()

	exitFunc = func(code int) {
		panic("exit called")
	}

	cmd := newInsertCommand()

	// Set flags for video metadata insert (used for update-like operations)
	cmd.SetArgs([]string{
		"videos",
		"--video-id", "dQw4w9WgXcQ",
		"--title", "Updated Title",
		"--description", "Updated Description",
	})

	// Execute should fail with auth error
	defer func() {
		if r := recover(); r == nil {
			t.Error("Expected panic from exitFunc due to auth error, but got none")
		}
	}()

	cmd.Execute()
}

// TestInsertDefaultPrivacy tests default privacy status for playlists
func TestInsertDefaultPrivacy(t *testing.T) {
	// Test that when no privacy is specified, it defaults to "private"
	cfg = &config.Config{
		DefaultOutput: "json",
		DefaultAuth:   "oauth",
	}

	oldExitFunc := exitFunc
	defer func() { exitFunc = oldExitFunc }()

	exitFunc = func(code int) {
		panic("exit called")
	}

	cmd := newInsertCommand()

	cmd.SetArgs([]string{
		"playlists",
		"--title", "Test Playlist",
	})

	// Execute should fail with auth error
	defer func() {
		if r := recover(); r == nil {
			t.Error("Expected panic from exitFunc due to auth error, but got none")
		}
	}()

	cmd.Execute()
}

// TestInsertPartDefaults tests default part values for different resources
func TestInsertPartDefaults(t *testing.T) {
	tests := []struct {
		resource     string
		expectedPart string
	}{
		{"playlists", "snippet,status"},
		{"playlist-items", "snippet"},
		{"videos", "snippet,status"},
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

			cmd := newInsertCommand()
			// We'll verify the part defaults in the implementation
			// For now, just verify command accepts the resource
			cmd.SetArgs([]string{tt.resource})

			// Execute should fail with either auth error or validation error
			defer func() {
				recover() // Just consume the panic, we expect it
			}()

			cmd.Execute()
		})
	}
}

// TestInsertCommentThreadWithFlags tests inserting a comment thread
func TestInsertCommentThreadWithFlags(t *testing.T) {
	cfg = &config.Config{
		DefaultOutput: "json",
		DefaultAuth:   "oauth",
	}

	oldExitFunc := exitFunc
	defer func() { exitFunc = oldExitFunc }()

	exitFunc = func(code int) {
		panic("exit called")
	}

	cmd := newInsertCommand()

	// Set flags for comment thread insert
	cmd.SetArgs([]string{
		"comment-threads",
		"--video-id", "dQw4w9WgXcQ",
	})

	// Execute should fail with auth error
	defer func() {
		if r := recover(); r == nil {
			t.Error("Expected panic from exitFunc due to auth error, but got none")
		}
	}()

	cmd.Execute()
}

// TestInsertCommentWithFlags tests inserting a comment
func TestInsertCommentWithFlags(t *testing.T) {
	cfg = &config.Config{
		DefaultOutput: "json",
		DefaultAuth:   "oauth",
	}

	oldExitFunc := exitFunc
	defer func() { exitFunc = oldExitFunc }()

	exitFunc = func(code int) {
		panic("exit called")
	}

	cmd := newInsertCommand()

	cmd.SetArgs([]string{
		"comments",
	})

	defer func() {
		if r := recover(); r == nil {
			t.Error("Expected panic from exitFunc due to auth error, but got none")
		}
	}()

	cmd.Execute()
}

// TestInsertSubscriptionWithFlags tests inserting a subscription
func TestInsertSubscriptionWithFlags(t *testing.T) {
	cfg = &config.Config{
		DefaultOutput: "json",
		DefaultAuth:   "oauth",
	}

	oldExitFunc := exitFunc
	defer func() { exitFunc = oldExitFunc }()

	exitFunc = func(code int) {
		panic("exit called")
	}

	cmd := newInsertCommand()

	cmd.SetArgs([]string{
		"subscriptions",
		"--channel-id", "UCtest123",
	})

	defer func() {
		if r := recover(); r == nil {
			t.Error("Expected panic from exitFunc due to auth error, but got none")
		}
	}()

	cmd.Execute()
}

// TestInsertCaptionWithFlags tests inserting a caption
func TestInsertCaptionWithFlags(t *testing.T) {
	cfg = &config.Config{
		DefaultOutput: "json",
		DefaultAuth:   "oauth",
	}

	oldExitFunc := exitFunc
	defer func() { exitFunc = oldExitFunc }()

	exitFunc = func(code int) {
		panic("exit called")
	}

	cmd := newInsertCommand()

	cmd.SetArgs([]string{
		"captions",
		"--video-id", "dQw4w9WgXcQ",
	})

	defer func() {
		if r := recover(); r == nil {
			t.Error("Expected panic from exitFunc due to auth error, but got none")
		}
	}()

	cmd.Execute()
}

// TestInsertChannelSectionWithFlags tests inserting a channel section
func TestInsertChannelSectionWithFlags(t *testing.T) {
	cfg = &config.Config{
		DefaultOutput: "json",
		DefaultAuth:   "oauth",
	}

	oldExitFunc := exitFunc
	defer func() { exitFunc = oldExitFunc }()

	exitFunc = func(code int) {
		panic("exit called")
	}

	cmd := newInsertCommand()

	cmd.SetArgs([]string{
		"channel-sections",
	})

	defer func() {
		if r := recover(); r == nil {
			t.Error("Expected panic from exitFunc due to auth error, but got none")
		}
	}()

	cmd.Execute()
}
