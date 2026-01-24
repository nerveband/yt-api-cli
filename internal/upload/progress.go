package upload

import (
	"fmt"
	"io"
	"strings"
	"sync"
	"time"
)

const (
	// MinUpdateBytes is the minimum bytes change to trigger an update
	MinUpdateBytes = 100 * 1024 // 100KB

	// MinUpdatePercent is the minimum percentage change to trigger an update
	MinUpdatePercent = 1.0 // 1%

	// DefaultUpdateInterval is the minimum time between updates
	DefaultUpdateInterval = 500 * time.Millisecond
)

// ProgressReporter tracks and reports upload progress
type ProgressReporter struct {
	writer            io.Writer
	totalSize         int64
	quiet             bool
	operation         string // "Uploading" or "Downloading"
	startTime         time.Time
	lastUpdate        time.Time
	lastBytes         int64
	minUpdateInterval time.Duration
	mu                sync.Mutex
}

// NewProgressReporter creates a new progress reporter
// If totalSize is -1, percentage and ETA will not be shown
func NewProgressReporter(writer io.Writer, totalSize int64, quiet bool) *ProgressReporter {
	return NewProgressReporterWithOperation(writer, totalSize, quiet, "Uploading")
}

// NewProgressReporterWithOperation creates a new progress reporter with custom operation name
func NewProgressReporterWithOperation(writer io.Writer, totalSize int64, quiet bool, operation string) *ProgressReporter {
	return &ProgressReporter{
		writer:            writer,
		totalSize:         totalSize,
		quiet:             quiet,
		operation:         operation,
		startTime:         time.Now(),
		lastUpdate:        time.Time{},
		lastBytes:         0,
		minUpdateInterval: DefaultUpdateInterval,
	}
}

// Update reports progress for the given number of bytes transferred
func (p *ProgressReporter) Update(bytesTransferred int64) {
	if p.quiet {
		return
	}

	p.mu.Lock()
	defer p.mu.Unlock()

	now := time.Now()

	// Check if we should update
	if !p.shouldUpdate(bytesTransferred, now) {
		return
	}

	// Update last state
	p.lastUpdate = now
	p.lastBytes = bytesTransferred

	// Build progress message
	msg := p.buildMessage(bytesTransferred, now)

	// Write to stderr
	fmt.Fprintf(p.writer, "\r%s", msg)
}

// Complete writes a completion message
func (p *ProgressReporter) Complete() {
	if p.quiet {
		return
	}

	p.mu.Lock()
	defer p.mu.Unlock()

	// Convert operation to past tense
	operation := strings.TrimSuffix(p.operation, "ing")
	if operation == p.operation {
		operation = p.operation + "ed"
	} else {
		operation = operation + "ed"
	}
	fmt.Fprintf(p.writer, "\r%s complete!%s\n", operation, clearLine())
}

// Error writes an error message
func (p *ProgressReporter) Error(err error) {
	if p.quiet {
		return
	}

	p.mu.Lock()
	defer p.mu.Unlock()

	fmt.Fprintf(p.writer, "\r%s failed: %v%s\n", p.operation, err, clearLine())
}

// shouldUpdate determines if progress should be reported
func (p *ProgressReporter) shouldUpdate(bytesTransferred int64, now time.Time) bool {
	// Always update on first call
	if p.lastUpdate.IsZero() {
		return true
	}

	// Check time threshold
	if now.Sub(p.lastUpdate) < p.minUpdateInterval {
		// Still check byte threshold even if time hasn't passed
		if bytesTransferred-p.lastBytes < MinUpdateBytes {
			return false
		}
	}

	// Check byte threshold (100KB or 1% change)
	bytesDiff := bytesTransferred - p.lastBytes
	if bytesDiff < MinUpdateBytes {
		// Check percentage if we know total size
		if p.totalSize > 0 {
			percentChange := float64(bytesDiff) / float64(p.totalSize) * 100
			if percentChange < MinUpdatePercent {
				return false
			}
		}
	}

	return true
}

// buildMessage constructs the progress message
func (p *ProgressReporter) buildMessage(bytesTransferred int64, now time.Time) string {
	var msg string

	if p.totalSize > 0 {
		// Known size - show percentage
		percentage := float64(bytesTransferred) / float64(p.totalSize) * 100
		msg = fmt.Sprintf("%s... %.0f%% (%s / %s)",
			p.operation,
			percentage,
			formatBytes(bytesTransferred),
			formatBytes(p.totalSize))

		// Add ETA if we have enough data
		if bytesTransferred > 0 && percentage < 100 {
			eta := p.calculateETA(bytesTransferred, now)
			if eta > 0 {
				msg += fmt.Sprintf(" ETA: %s", formatDuration(eta))
			}
		}
	} else {
		// Unknown size - just show bytes
		msg = fmt.Sprintf("%s... %s", p.operation, formatBytes(bytesTransferred))
	}

	return msg
}

// calculateETA estimates time remaining
func (p *ProgressReporter) calculateETA(bytesTransferred int64, now time.Time) time.Duration {
	elapsed := now.Sub(p.startTime)
	if elapsed == 0 || bytesTransferred == 0 {
		return 0
	}

	bytesPerSecond := float64(bytesTransferred) / elapsed.Seconds()
	if bytesPerSecond == 0 {
		return 0
	}

	remaining := p.totalSize - bytesTransferred
	eta := time.Duration(float64(remaining)/bytesPerSecond) * time.Second

	return eta
}

// formatBytes formats bytes into human-readable format
func formatBytes(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}

	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}

	units := []string{"KB", "MB", "GB", "TB"}
	return fmt.Sprintf("%.1f %s", float64(bytes)/float64(div), units[exp])
}

// formatDuration formats a duration into human-readable format
func formatDuration(d time.Duration) string {
	d = d.Round(time.Second)
	h := d / time.Hour
	d -= h * time.Hour
	m := d / time.Minute
	d -= m * time.Minute
	s := d / time.Second

	if h > 0 {
		return fmt.Sprintf("%dh %dm %ds", h, m, s)
	}
	if m > 0 {
		return fmt.Sprintf("%dm %ds", m, s)
	}
	return fmt.Sprintf("%ds", s)
}

// clearLine returns ANSI escape code to clear to end of line
func clearLine() string {
	return "\033[K"
}
