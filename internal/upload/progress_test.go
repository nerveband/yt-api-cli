package upload

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

// TestNewProgressReporter tests creating a new progress reporter
func TestNewProgressReporter(t *testing.T) {
	var buf bytes.Buffer
	reporter := NewProgressReporter(&buf, 1000, false)

	if reporter == nil {
		t.Fatal("Expected non-nil reporter")
	}

	if reporter.totalSize != 1000 {
		t.Errorf("Expected totalSize 1000, got %d", reporter.totalSize)
	}

	if reporter.quiet != false {
		t.Error("Expected quiet to be false")
	}
}

// TestProgressReporter_QuietMode tests that quiet mode suppresses output
func TestProgressReporter_QuietMode(t *testing.T) {
	var buf bytes.Buffer
	reporter := NewProgressReporter(&buf, 1000, true)

	// Report progress
	reporter.Update(500)

	// Should have no output in quiet mode
	if buf.Len() > 0 {
		t.Errorf("Expected no output in quiet mode, got: %s", buf.String())
	}
}

// TestProgressReporter_Update tests progress updates
func TestProgressReporter_Update(t *testing.T) {
	var buf bytes.Buffer
	reporter := NewProgressReporter(&buf, 1000, false)
	reporter.minUpdateInterval = 0 // Disable time throttling for tests

	// Update to 50%
	reporter.Update(500)

	output := buf.String()
	if !strings.Contains(output, "50%") {
		t.Errorf("Expected output to contain 50%%, got: %s", output)
	}
	if !strings.Contains(output, "500 B") {
		t.Errorf("Expected output to contain 500 B, got: %s", output)
	}
	if !strings.Contains(output, "1000 B") {
		t.Errorf("Expected output to contain 1000 B, got: %s", output)
	}
}

// TestProgressReporter_Complete tests completion message
func TestProgressReporter_Complete(t *testing.T) {
	var buf bytes.Buffer
	reporter := NewProgressReporter(&buf, 1000, false)

	reporter.Complete()

	output := buf.String()
	if !strings.Contains(output, "Uploaded complete") {
		t.Errorf("Expected completion message, got: %s", output)
	}
}

// TestProgressReporter_UnknownSize tests handling unknown total size
func TestProgressReporter_UnknownSize(t *testing.T) {
	var buf bytes.Buffer
	reporter := NewProgressReporter(&buf, -1, false)
	reporter.minUpdateInterval = 0

	reporter.Update(500)

	output := buf.String()
	// Should show bytes transferred but no percentage
	if !strings.Contains(output, "500 B") {
		t.Errorf("Expected output to contain 500 B, got: %s", output)
	}
	// Should not show percentage when size is unknown
	if strings.Contains(output, "%") {
		t.Errorf("Should not show percentage for unknown size, got: %s", output)
	}
}

// TestFormatBytes tests byte formatting
func TestFormatBytes(t *testing.T) {
	tests := []struct {
		bytes    int64
		expected string
	}{
		{0, "0 B"},
		{500, "500 B"},
		{1024, "1.0 KB"},
		{1536, "1.5 KB"},
		{1048576, "1.0 MB"},
		{1572864, "1.5 MB"},
		{1073741824, "1.0 GB"},
		{1610612736, "1.5 GB"},
	}

	for _, tt := range tests {
		result := formatBytes(tt.bytes)
		if result != tt.expected {
			t.Errorf("formatBytes(%d) = %s, want %s", tt.bytes, result, tt.expected)
		}
	}
}

// TestProgressReporter_ETACalculation tests ETA calculation
func TestProgressReporter_ETACalculation(t *testing.T) {
	var buf bytes.Buffer
	reporter := NewProgressReporter(&buf, 1000, false)
	reporter.minUpdateInterval = 0
	reporter.startTime = time.Now().Add(-10 * time.Second)

	// After 10 seconds, uploaded 500 bytes (50%)
	// Should take another 10 seconds for remaining 50%
	reporter.Update(500)

	output := buf.String()
	if !strings.Contains(output, "ETA:") {
		t.Errorf("Expected ETA in output, got: %s", output)
	}
}

// TestProgressReporter_ThrottleUpdates tests that updates are throttled
func TestProgressReporter_ThrottleUpdates(t *testing.T) {
	var buf bytes.Buffer
	reporter := NewProgressReporter(&buf, 100000, false)
	reporter.minUpdateInterval = 1 * time.Hour // Set high to prevent time-based updates

	// First update should always go through
	reporter.Update(1000)
	firstOutput := buf.String()
	if firstOutput == "" {
		t.Error("First update should produce output")
	}

	buf.Reset()

	// Second update too soon and too small (< 100KB change)
	reporter.Update(1001)
	if buf.Len() > 0 {
		t.Error("Update should be throttled (< 100KB change)")
	}

	// Large enough change (> 100KB = 102400 bytes)
	reporter.Update(103401) // 1000 + 102401 bytes
	if buf.Len() == 0 {
		t.Error("Update should not be throttled (> 100KB change)")
	}
}
