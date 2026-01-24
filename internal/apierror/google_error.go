package apierror

import (
	"encoding/json"
	"fmt"
	"io"
	"time"

	"github.com/nerveband/youtube-api-cli/internal/output"
	"google.golang.org/api/googleapi"
)

// HandleGoogleAPIError parses Google API errors and provides helpful messages
func HandleGoogleAPIError(err error, stdout, stderr io.Writer) {
	if err == nil {
		return
	}

	// Try to parse as Google API error
	if apiErr, ok := err.(*googleapi.Error); ok {
		handleStructuredError(apiErr, stdout, stderr)
		return
	}

	// Generic error handling
	output.HandleError(err, err.Error(), output.ExitAPIError, stdout, stderr)
}

// handleStructuredError handles Google API errors with custom messages
func handleStructuredError(apiErr *googleapi.Error, stdout, stderr io.Writer) {
	code := apiErr.Code

	// Check for specific error reasons in the error details
	var reason string
	if len(apiErr.Errors) > 0 {
		reason = apiErr.Errors[0].Reason
	}

	// Handle specific error cases
	switch {
	case code == 403 && reason == "quotaExceeded":
		handleQuotaExceededError(apiErr, stdout, stderr)
	case code == 401:
		handleAuthError(apiErr, stdout, stderr)
	case code == 404:
		handleNotFoundError(apiErr, stdout, stderr)
	case code == 400:
		handleBadRequestError(apiErr, stdout, stderr)
	default:
		handleGenericAPIError(apiErr, stdout, stderr)
	}
}

// handleQuotaExceededError provides detailed quota information
func handleQuotaExceededError(apiErr *googleapi.Error, stdout, stderr io.Writer) {
	// Build error output
	errOutput := output.ErrorOutput{
		Error: output.ErrorDetails{
			Code:    "quota_exceeded",
			Message: apiErr.Message,
		},
	}

	// Write JSON to stdout
	jsonBytes, _ := json.Marshal(errOutput)
	fmt.Fprintln(stdout, string(jsonBytes))

	// Write detailed human-readable message to stderr
	if stderr != nil {
		fmt.Fprintf(stderr, "Error: YouTube API quota exceeded.\n")
		fmt.Fprintf(stderr, "  Used: Quota limit reached\n")

		// Estimate request cost based on operation
		// Note: This is a simplified version. Full implementation would track actual costs
		fmt.Fprintf(stderr, "  This request costs: API quota units\n")

		// Calculate reset time (YouTube quota resets at midnight Pacific Time)
		now := time.Now()
		// Get Pacific timezone
		loc, err := time.LoadLocation("America/Los_Angeles")
		if err != nil {
			loc = time.UTC
		}

		// Calculate next midnight Pacific
		nowPacific := now.In(loc)
		midnight := time.Date(nowPacific.Year(), nowPacific.Month(), nowPacific.Day()+1, 0, 0, 0, 0, loc)

		fmt.Fprintf(stderr, "  Resets: %s\n", midnight.Format("2006-01-02 15:04:05 MST"))
		fmt.Fprintf(stderr, "  Increase quota: https://console.cloud.google.com/apis/api/youtube.googleapis.com/quotas\n")
	}
}

// handleAuthError provides authentication guidance
func handleAuthError(apiErr *googleapi.Error, stdout, stderr io.Writer) {
	errOutput := output.ErrorOutput{
		Error: output.ErrorDetails{
			Code:    "auth_error",
			Message: apiErr.Message,
		},
	}

	jsonBytes, _ := json.Marshal(errOutput)
	fmt.Fprintln(stdout, string(jsonBytes))

	if stderr != nil {
		fmt.Fprintf(stderr, "Error: Authentication failed.\n")
		fmt.Fprintf(stderr, "  %s\n", apiErr.Message)
		fmt.Fprintf(stderr, "  Run 'yt-api auth login' to authenticate\n")
	}
}

// handleNotFoundError provides resource not found information
func handleNotFoundError(apiErr *googleapi.Error, stdout, stderr io.Writer) {
	errOutput := output.ErrorOutput{
		Error: output.ErrorDetails{
			Code:    "not_found",
			Message: apiErr.Message,
		},
	}

	jsonBytes, _ := json.Marshal(errOutput)
	fmt.Fprintln(stdout, string(jsonBytes))

	if stderr != nil {
		fmt.Fprintf(stderr, "Error: Resource not found.\n")
		fmt.Fprintf(stderr, "  %s\n", apiErr.Message)
	}
}

// handleBadRequestError provides bad request information
func handleBadRequestError(apiErr *googleapi.Error, stdout, stderr io.Writer) {
	errOutput := output.ErrorOutput{
		Error: output.ErrorDetails{
			Code:    "input_error",
			Message: apiErr.Message,
		},
	}

	jsonBytes, _ := json.Marshal(errOutput)
	fmt.Fprintln(stdout, string(jsonBytes))

	if stderr != nil {
		fmt.Fprintf(stderr, "Error: Invalid request.\n")
		fmt.Fprintf(stderr, "  %s\n", apiErr.Message)

		// Add helpful tips for common issues
		if len(apiErr.Errors) > 0 {
			for _, err := range apiErr.Errors {
				if err.Reason != "" {
					fmt.Fprintf(stderr, "  Reason: %s\n", err.Reason)
				}
				if err.Message != "" && err.Message != apiErr.Message {
					fmt.Fprintf(stderr, "  Detail: %s\n", err.Message)
				}
			}
		}
	}
}

// handleGenericAPIError handles all other API errors
func handleGenericAPIError(apiErr *googleapi.Error, stdout, stderr io.Writer) {
	errOutput := output.ErrorOutput{
		Error: output.ErrorDetails{
			Code:    "api_error",
			Message: apiErr.Message,
		},
	}

	jsonBytes, _ := json.Marshal(errOutput)
	fmt.Fprintln(stdout, string(jsonBytes))

	if stderr != nil {
		fmt.Fprintf(stderr, "Error: YouTube API error (HTTP %d).\n", apiErr.Code)
		fmt.Fprintf(stderr, "  %s\n", apiErr.Message)

		if len(apiErr.Errors) > 0 {
			for _, err := range apiErr.Errors {
				if err.Reason != "" {
					fmt.Fprintf(stderr, "  Reason: %s\n", err.Reason)
				}
			}
		}
	}
}
