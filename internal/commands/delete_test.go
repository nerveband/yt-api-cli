package commands

import (
	"testing"

	"github.com/nerveband/youtube-api-cli/internal/config"
)

// TestDeletePlaylistWithID tests deleting a playlist by ID
func TestDeletePlaylistWithID(t *testing.T) {
	cfg = &config.Config{
		DefaultOutput: "json",
		DefaultAuth:   "oauth",
	}

	oldExitFunc := exitFunc
	defer func() { exitFunc = oldExitFunc }()

	exitFunc = func(code int) {
		panic("exit called")
	}

	cmd := newDeleteCommand()

	cmd.SetArgs([]string{
		"playlists",
		"--id", "PLtest123",
	})

	// Execute should fail with auth error (no confirmation prompt in automation mode)
	defer func() {
		if r := recover(); r == nil {
			t.Error("Expected panic from exitFunc due to auth error, but got none")
		}
	}()

	cmd.Execute()
}

// TestDeleteVideoWithID tests deleting a video by ID
func TestDeleteVideoWithID(t *testing.T) {
	cfg = &config.Config{
		DefaultOutput: "json",
		DefaultAuth:   "oauth",
	}

	oldExitFunc := exitFunc
	defer func() { exitFunc = oldExitFunc }()

	exitFunc = func(code int) {
		panic("exit called")
	}

	cmd := newDeleteCommand()

	cmd.SetArgs([]string{
		"videos",
		"--id", "dQw4w9WgXcQ",
	})

	defer func() {
		if r := recover(); r == nil {
			t.Error("Expected panic from exitFunc due to auth error, but got none")
		}
	}()

	cmd.Execute()
}

// TestDeletePlaylistItemWithID tests deleting a playlist item by ID
func TestDeletePlaylistItemWithID(t *testing.T) {
	cfg = &config.Config{
		DefaultOutput: "json",
		DefaultAuth:   "oauth",
	}

	oldExitFunc := exitFunc
	defer func() { exitFunc = oldExitFunc }()

	exitFunc = func(code int) {
		panic("exit called")
	}

	cmd := newDeleteCommand()

	cmd.SetArgs([]string{
		"playlist-items",
		"--id", "PLItest123",
	})

	defer func() {
		if r := recover(); r == nil {
			t.Error("Expected panic from exitFunc due to auth error, but got none")
		}
	}()

	cmd.Execute()
}

// TestDeleteMissingID tests that ID is required for delete operations
func TestDeleteMissingID(t *testing.T) {
	cfg = &config.Config{
		DefaultOutput: "json",
		DefaultAuth:   "oauth",
	}

	oldExitFunc := exitFunc
	defer func() { exitFunc = oldExitFunc }()

	exitFunc = func(code int) {
		panic("exit called")
	}

	cmd := newDeleteCommand()

	cmd.SetArgs([]string{
		"playlists",
	})

	defer func() {
		if r := recover(); r == nil {
			t.Error("Expected panic from exitFunc due to missing ID, but got none")
		}
	}()

	cmd.Execute()
}

// TestDeleteInvalidResource tests deleting an invalid resource
func TestDeleteInvalidResource(t *testing.T) {
	cfg = &config.Config{
		DefaultOutput: "json",
		DefaultAuth:   "oauth",
	}

	oldExitFunc := exitFunc
	defer func() { exitFunc = oldExitFunc }()

	exitFunc = func(code int) {
		panic("exit called")
	}

	cmd := newDeleteCommand()
	cmd.SetArgs([]string{"invalid-resource", "--id", "test123"})

	defer func() {
		if r := recover(); r == nil {
			t.Error("Expected panic from exitFunc, but got none")
		}
	}()

	cmd.Execute()
}

// TestDeleteCommentWithID tests deleting a comment
func TestDeleteCommentWithID(t *testing.T) {
	cfg = &config.Config{
		DefaultOutput: "json",
		DefaultAuth:   "oauth",
	}

	oldExitFunc := exitFunc
	defer func() { exitFunc = oldExitFunc }()

	exitFunc = func(code int) {
		panic("exit called")
	}

	cmd := newDeleteCommand()

	cmd.SetArgs([]string{
		"comments",
		"--id", "Ugxtest123",
	})

	defer func() {
		if r := recover(); r == nil {
			t.Error("Expected panic from exitFunc due to auth error, but got none")
		}
	}()

	cmd.Execute()
}

// TestDeleteSubscriptionWithID tests deleting a subscription
func TestDeleteSubscriptionWithID(t *testing.T) {
	cfg = &config.Config{
		DefaultOutput: "json",
		DefaultAuth:   "oauth",
	}

	oldExitFunc := exitFunc
	defer func() { exitFunc = oldExitFunc }()

	exitFunc = func(code int) {
		panic("exit called")
	}

	cmd := newDeleteCommand()

	cmd.SetArgs([]string{
		"subscriptions",
		"--id", "SUBtest123",
	})

	defer func() {
		if r := recover(); r == nil {
			t.Error("Expected panic from exitFunc due to auth error, but got none")
		}
	}()

	cmd.Execute()
}
