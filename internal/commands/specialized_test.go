package commands

import (
	"testing"

	"github.com/nerveband/youtube-api-cli/internal/config"
)

// TestRateVideoLike tests rating a video as like
func TestRateVideoLike(t *testing.T) {
	cfg = &config.Config{
		DefaultOutput: "json",
		DefaultAuth:   "oauth",
	}

	oldExitFunc := exitFunc
	defer func() { exitFunc = oldExitFunc }()

	exitFunc = func(code int) {
		panic("exit called")
	}

	cmd := newRateCommand()

	cmd.SetArgs([]string{
		"dQw4w9WgXcQ",
		"like",
	})

	// Execute should fail with auth error
	defer func() {
		if r := recover(); r == nil {
			t.Error("Expected panic from exitFunc due to auth error, but got none")
		}
	}()

	cmd.Execute()
}

// TestRateVideoDislike tests rating a video as dislike
func TestRateVideoDislike(t *testing.T) {
	cfg = &config.Config{
		DefaultOutput: "json",
		DefaultAuth:   "oauth",
	}

	oldExitFunc := exitFunc
	defer func() { exitFunc = oldExitFunc }()

	exitFunc = func(code int) {
		panic("exit called")
	}

	cmd := newRateCommand()

	cmd.SetArgs([]string{
		"dQw4w9WgXcQ",
		"dislike",
	})

	defer func() {
		if r := recover(); r == nil {
			t.Error("Expected panic from exitFunc due to auth error, but got none")
		}
	}()

	cmd.Execute()
}

// TestRateVideoNone tests removing rating from a video
func TestRateVideoNone(t *testing.T) {
	cfg = &config.Config{
		DefaultOutput: "json",
		DefaultAuth:   "oauth",
	}

	oldExitFunc := exitFunc
	defer func() { exitFunc = oldExitFunc }()

	exitFunc = func(code int) {
		panic("exit called")
	}

	cmd := newRateCommand()

	cmd.SetArgs([]string{
		"dQw4w9WgXcQ",
		"none",
	})

	defer func() {
		if r := recover(); r == nil {
			t.Error("Expected panic from exitFunc due to auth error, but got none")
		}
	}()

	cmd.Execute()
}

// TestRateVideoInvalidRating tests invalid rating value
func TestRateVideoInvalidRating(t *testing.T) {
	cfg = &config.Config{
		DefaultOutput: "json",
		DefaultAuth:   "oauth",
	}

	oldExitFunc := exitFunc
	defer func() { exitFunc = oldExitFunc }()

	exitFunc = func(code int) {
		panic("exit called")
	}

	cmd := newRateCommand()

	cmd.SetArgs([]string{
		"dQw4w9WgXcQ",
		"invalid",
	})

	defer func() {
		if r := recover(); r == nil {
			t.Error("Expected panic from exitFunc due to invalid rating, but got none")
		}
	}()

	cmd.Execute()
}

// TestRateMissingArgs tests missing arguments
func TestRateMissingArgs(t *testing.T) {
	cfg = &config.Config{
		DefaultOutput: "json",
		DefaultAuth:   "oauth",
	}

	cmd := newRateCommand()

	cmd.SetArgs([]string{
		"dQw4w9WgXcQ",
	})

	err := cmd.Execute()
	if err == nil {
		t.Error("Expected error for missing rating argument")
	}
}

// TestSetWatermark tests setting a channel watermark
func TestSetWatermark(t *testing.T) {
	cfg = &config.Config{
		DefaultOutput: "json",
		DefaultAuth:   "oauth",
	}

	oldExitFunc := exitFunc
	defer func() { exitFunc = oldExitFunc }()

	exitFunc = func(code int) {
		panic("exit called")
	}

	cmd := newSetCommand()

	cmd.SetArgs([]string{
		"watermark",
		"logo.png",
	})

	defer func() {
		if r := recover(); r == nil {
			t.Error("Expected panic from exitFunc due to file read error or auth error, but got none")
		}
	}()

	cmd.Execute()
}

// TestSetWatermarkWithTiming tests setting a watermark with timing
func TestSetWatermarkWithTiming(t *testing.T) {
	cfg = &config.Config{
		DefaultOutput: "json",
		DefaultAuth:   "oauth",
	}

	oldExitFunc := exitFunc
	defer func() { exitFunc = oldExitFunc }()

	exitFunc = func(code int) {
		panic("exit called")
	}

	cmd := newSetCommand()

	cmd.SetArgs([]string{
		"watermark",
		"logo.png",
		"--timing-type", "offsetFromStart",
		"--offset-ms", "15000",
		"--duration-ms", "5000",
	})

	defer func() {
		if r := recover(); r == nil {
			t.Error("Expected panic from exitFunc due to file read error or auth error, but got none")
		}
	}()

	cmd.Execute()
}

// TestUnsetWatermark tests unsetting a channel watermark
func TestUnsetWatermark(t *testing.T) {
	cfg = &config.Config{
		DefaultOutput: "json",
		DefaultAuth:   "oauth",
	}

	oldExitFunc := exitFunc
	defer func() { exitFunc = oldExitFunc }()

	exitFunc = func(code int) {
		panic("exit called")
	}

	cmd := newUnsetCommand()

	cmd.SetArgs([]string{
		"watermark",
	})

	defer func() {
		if r := recover(); r == nil {
			t.Error("Expected panic from exitFunc due to auth error, but got none")
		}
	}()

	cmd.Execute()
}

// TestModerateCommentPublished tests setting comment to published
func TestModerateCommentPublished(t *testing.T) {
	cfg = &config.Config{
		DefaultOutput: "json",
		DefaultAuth:   "oauth",
	}

	oldExitFunc := exitFunc
	defer func() { exitFunc = oldExitFunc }()

	exitFunc = func(code int) {
		panic("exit called")
	}

	cmd := newModerateCommand()

	cmd.SetArgs([]string{
		"comment",
		"UgxKREWcD",
		"published",
	})

	defer func() {
		if r := recover(); r == nil {
			t.Error("Expected panic from exitFunc due to auth error, but got none")
		}
	}()

	cmd.Execute()
}

// TestModerateCommentRejected tests setting comment to rejected
func TestModerateCommentRejected(t *testing.T) {
	cfg = &config.Config{
		DefaultOutput: "json",
		DefaultAuth:   "oauth",
	}

	oldExitFunc := exitFunc
	defer func() { exitFunc = oldExitFunc }()

	exitFunc = func(code int) {
		panic("exit called")
	}

	cmd := newModerateCommand()

	cmd.SetArgs([]string{
		"comment",
		"UgxKREWcD",
		"rejected",
	})

	defer func() {
		if r := recover(); r == nil {
			t.Error("Expected panic from exitFunc due to auth error, but got none")
		}
	}()

	cmd.Execute()
}

// TestModerateCommentBanAuthor tests banning comment author
func TestModerateCommentBanAuthor(t *testing.T) {
	cfg = &config.Config{
		DefaultOutput: "json",
		DefaultAuth:   "oauth",
	}

	oldExitFunc := exitFunc
	defer func() { exitFunc = oldExitFunc }()

	exitFunc = func(code int) {
		panic("exit called")
	}

	cmd := newModerateCommand()

	cmd.SetArgs([]string{
		"comment",
		"UgxKREWcD",
		"--ban-author",
	})

	defer func() {
		if r := recover(); r == nil {
			t.Error("Expected panic from exitFunc due to auth error, but got none")
		}
	}()

	cmd.Execute()
}

// TestModerateCommentInvalidStatus tests invalid moderation status
func TestModerateCommentInvalidStatus(t *testing.T) {
	cfg = &config.Config{
		DefaultOutput: "json",
		DefaultAuth:   "oauth",
	}

	oldExitFunc := exitFunc
	defer func() { exitFunc = oldExitFunc }()

	exitFunc = func(code int) {
		panic("exit called")
	}

	cmd := newModerateCommand()

	cmd.SetArgs([]string{
		"comment",
		"UgxKREWcD",
		"invalid",
	})

	defer func() {
		if r := recover(); r == nil {
			t.Error("Expected panic from exitFunc due to invalid status, but got none")
		}
	}()

	cmd.Execute()
}

// TestReportVideoSpam tests reporting a video as spam
func TestReportVideoSpam(t *testing.T) {
	cfg = &config.Config{
		DefaultOutput: "json",
		DefaultAuth:   "oauth",
	}

	oldExitFunc := exitFunc
	defer func() { exitFunc = oldExitFunc }()

	exitFunc = func(code int) {
		panic("exit called")
	}

	cmd := newReportCommand()

	cmd.SetArgs([]string{
		"video",
		"dQw4w9WgXcQ",
		"spam",
	})

	defer func() {
		if r := recover(); r == nil {
			t.Error("Expected panic from exitFunc due to auth error, but got none")
		}
	}()

	cmd.Execute()
}

// TestReportVideoViolence tests reporting a video with secondary reason
func TestReportVideoViolence(t *testing.T) {
	cfg = &config.Config{
		DefaultOutput: "json",
		DefaultAuth:   "oauth",
	}

	oldExitFunc := exitFunc
	defer func() { exitFunc = oldExitFunc }()

	exitFunc = func(code int) {
		panic("exit called")
	}

	cmd := newReportCommand()

	cmd.SetArgs([]string{
		"video",
		"dQw4w9WgXcQ",
		"violence",
		"--secondary-reason-id", "graphic",
		"--comments", "This is inappropriate",
	})

	defer func() {
		if r := recover(); r == nil {
			t.Error("Expected panic from exitFunc due to auth error, but got none")
		}
	}()

	cmd.Execute()
}

// TestReportMissingArgs tests missing arguments
func TestReportMissingArgs(t *testing.T) {
	cfg = &config.Config{
		DefaultOutput: "json",
		DefaultAuth:   "oauth",
	}

	cmd := newReportCommand()

	cmd.SetArgs([]string{
		"video",
		"dQw4w9WgXcQ",
	})

	err := cmd.Execute()
	if err == nil {
		t.Error("Expected error for missing reason argument")
	}
}
