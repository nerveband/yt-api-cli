package apierror

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/nerveband/youtube-api-cli/internal/output"
	"google.golang.org/api/googleapi"
)

func TestHandleGoogleAPIError_QuotaExceeded(t *testing.T) {
	apiErr := &googleapi.Error{
		Code:    403,
		Message: "The request cannot be completed because you have exceeded your quota.",
		Errors: []googleapi.ErrorItem{
			{
				Reason:  "quotaExceeded",
				Message: "The request cannot be completed because you have exceeded your quota.",
			},
		},
	}

	stdout := &bytes.Buffer{}
	stderr := &bytes.Buffer{}

	HandleGoogleAPIError(apiErr, stdout, stderr)

	// Check JSON output
	var errOutput output.ErrorOutput
	if err := json.Unmarshal(stdout.Bytes(), &errOutput); err != nil {
		t.Fatalf("Failed to parse JSON output: %v", err)
	}

	if errOutput.Error.Code != "quota_exceeded" {
		t.Errorf("Expected error code 'quota_exceeded', got '%s'", errOutput.Error.Code)
	}

	// Check stderr output
	stderrStr := stderr.String()
	if !strings.Contains(stderrStr, "YouTube API quota exceeded") {
		t.Error("stderr should contain quota exceeded message")
	}
	if !strings.Contains(stderrStr, "Resets:") {
		t.Error("stderr should contain reset time")
	}
	if !strings.Contains(stderrStr, "console.cloud.google.com") {
		t.Error("stderr should contain link to increase quota")
	}
}

func TestHandleGoogleAPIError_AuthError(t *testing.T) {
	apiErr := &googleapi.Error{
		Code:    401,
		Message: "Invalid Credentials",
		Errors: []googleapi.ErrorItem{
			{
				Reason:  "authError",
				Message: "Invalid Credentials",
			},
		},
	}

	stdout := &bytes.Buffer{}
	stderr := &bytes.Buffer{}

	HandleGoogleAPIError(apiErr, stdout, stderr)

	// Check JSON output
	var errOutput output.ErrorOutput
	if err := json.Unmarshal(stdout.Bytes(), &errOutput); err != nil {
		t.Fatalf("Failed to parse JSON output: %v", err)
	}

	if errOutput.Error.Code != "auth_error" {
		t.Errorf("Expected error code 'auth_error', got '%s'", errOutput.Error.Code)
	}

	// Check stderr output
	stderrStr := stderr.String()
	if !strings.Contains(stderrStr, "Authentication failed") {
		t.Error("stderr should contain authentication failed message")
	}
	if !strings.Contains(stderrStr, "yt-api auth login") {
		t.Error("stderr should suggest running auth login")
	}
}

func TestHandleGoogleAPIError_NotFound(t *testing.T) {
	apiErr := &googleapi.Error{
		Code:    404,
		Message: "Video not found",
		Errors: []googleapi.ErrorItem{
			{
				Reason:  "videoNotFound",
				Message: "Video not found",
			},
		},
	}

	stdout := &bytes.Buffer{}
	stderr := &bytes.Buffer{}

	HandleGoogleAPIError(apiErr, stdout, stderr)

	// Check JSON output
	var errOutput output.ErrorOutput
	if err := json.Unmarshal(stdout.Bytes(), &errOutput); err != nil {
		t.Fatalf("Failed to parse JSON output: %v", err)
	}

	if errOutput.Error.Code != "not_found" {
		t.Errorf("Expected error code 'not_found', got '%s'", errOutput.Error.Code)
	}

	// Check stderr output
	stderrStr := stderr.String()
	if !strings.Contains(stderrStr, "Resource not found") {
		t.Error("stderr should contain not found message")
	}
}

func TestHandleGoogleAPIError_BadRequest(t *testing.T) {
	apiErr := &googleapi.Error{
		Code:    400,
		Message: "Invalid value",
		Errors: []googleapi.ErrorItem{
			{
				Reason:  "invalidParameter",
				Message: "Invalid parameter value",
			},
		},
	}

	stdout := &bytes.Buffer{}
	stderr := &bytes.Buffer{}

	HandleGoogleAPIError(apiErr, stdout, stderr)

	// Check JSON output
	var errOutput output.ErrorOutput
	if err := json.Unmarshal(stdout.Bytes(), &errOutput); err != nil {
		t.Fatalf("Failed to parse JSON output: %v", err)
	}

	if errOutput.Error.Code != "input_error" {
		t.Errorf("Expected error code 'input_error', got '%s'", errOutput.Error.Code)
	}

	// Check stderr output
	stderrStr := stderr.String()
	if !strings.Contains(stderrStr, "Invalid request") {
		t.Error("stderr should contain invalid request message")
	}
	if !strings.Contains(stderrStr, "invalidParameter") {
		t.Error("stderr should contain error reason")
	}
}

func TestHandleGoogleAPIError_GenericError(t *testing.T) {
	apiErr := &googleapi.Error{
		Code:    500,
		Message: "Internal Server Error",
		Errors: []googleapi.ErrorItem{
			{
				Reason:  "backendError",
				Message: "Internal Server Error",
			},
		},
	}

	stdout := &bytes.Buffer{}
	stderr := &bytes.Buffer{}

	HandleGoogleAPIError(apiErr, stdout, stderr)

	// Check JSON output
	var errOutput output.ErrorOutput
	if err := json.Unmarshal(stdout.Bytes(), &errOutput); err != nil {
		t.Fatalf("Failed to parse JSON output: %v", err)
	}

	if errOutput.Error.Code != "api_error" {
		t.Errorf("Expected error code 'api_error', got '%s'", errOutput.Error.Code)
	}

	// Check stderr output
	stderrStr := stderr.String()
	if !strings.Contains(stderrStr, "YouTube API error") {
		t.Error("stderr should contain API error message")
	}
	if !strings.Contains(stderrStr, "HTTP 500") {
		t.Error("stderr should contain HTTP status code")
	}
}

func TestHandleGoogleAPIError_QuietMode(t *testing.T) {
	apiErr := &googleapi.Error{
		Code:    403,
		Message: "Quota exceeded",
		Errors: []googleapi.ErrorItem{
			{
				Reason: "quotaExceeded",
			},
		},
	}

	stdout := &bytes.Buffer{}

	// Pass nil for stderr (quiet mode)
	HandleGoogleAPIError(apiErr, stdout, nil)

	// Check JSON output still works
	var errOutput output.ErrorOutput
	if err := json.Unmarshal(stdout.Bytes(), &errOutput); err != nil {
		t.Fatalf("Failed to parse JSON output: %v", err)
	}

	if errOutput.Error.Code != "quota_exceeded" {
		t.Errorf("Expected error code 'quota_exceeded', got '%s'", errOutput.Error.Code)
	}
}
