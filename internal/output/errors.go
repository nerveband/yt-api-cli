package output

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
)

// ErrorOutput represents the JSON error structure written to stdout
type ErrorOutput struct {
	Error ErrorDetails `json:"error"`
}

// ErrorDetails contains error information
type ErrorDetails struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// HandleError writes structured error to stdout (JSON) and human-readable message to stderr
func HandleError(err error, humanMsg string, exitCode int, stdout, stderr io.Writer) {
	// Determine error message
	errMsg := humanMsg
	if err != nil {
		errMsg = err.Error()
	}

	// Write JSON error to stdout
	errOutput := ErrorOutput{
		Error: ErrorDetails{
			Code:    getErrorCode(exitCode),
			Message: errMsg,
		},
	}

	jsonBytes, _ := json.Marshal(errOutput)
	fmt.Fprintln(stdout, string(jsonBytes))

	// Write human-readable message to stderr (if stderr is not nil/discarded)
	if stderr != nil {
		fmt.Fprintf(stderr, "Error: %s\n", humanMsg)
	}
}

// HandleErrorAndExit is a convenience function that calls HandleError and exits with the given code
func HandleErrorAndExit(err error, humanMsg string, exitCode int) {
	HandleError(err, humanMsg, exitCode, os.Stdout, os.Stderr)
	os.Exit(exitCode)
}

// getErrorCode maps exit codes to error code strings
func getErrorCode(exitCode int) string {
	switch exitCode {
	case ExitGeneralError:
		return "general_error"
	case ExitAuthError:
		return "auth_error"
	case ExitAPIError:
		return "api_error"
	case ExitInputError:
		return "input_error"
	default:
		return "unknown_error"
	}
}
