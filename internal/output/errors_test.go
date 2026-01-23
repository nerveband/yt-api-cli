package output

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestHandleError(t *testing.T) {
	tests := []struct {
		name           string
		err            error
		humanMsg       string
		exitCode       int
		wantJSONCode   string
		wantStderrMsg  string
	}{
		{
			name:          "general error",
			err:           errors.New("something went wrong"),
			humanMsg:      "Something went wrong",
			exitCode:      ExitGeneralError,
			wantJSONCode:  "general_error",
			wantStderrMsg: "Something went wrong",
		},
		{
			name:          "auth error",
			err:           errors.New("not authenticated"),
			humanMsg:      "Authentication failed",
			exitCode:      ExitAuthError,
			wantJSONCode:  "auth_error",
			wantStderrMsg: "Authentication failed",
		},
		{
			name:          "api error",
			err:           errors.New("quota exceeded"),
			humanMsg:      "API quota exceeded",
			exitCode:      ExitAPIError,
			wantJSONCode:  "api_error",
			wantStderrMsg: "API quota exceeded",
		},
		{
			name:          "input error",
			err:           errors.New("missing flag"),
			humanMsg:      "Invalid input: missing required flag",
			exitCode:      ExitInputError,
			wantJSONCode:  "input_error",
			wantStderrMsg: "Invalid input: missing required flag",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stdout := &bytes.Buffer{}
			stderr := &bytes.Buffer{}

			HandleError(tt.err, tt.humanMsg, tt.exitCode, stdout, stderr)

			// Check JSON output to stdout
			var jsonOutput map[string]interface{}
			if err := json.Unmarshal(stdout.Bytes(), &jsonOutput); err != nil {
				t.Fatalf("stdout is not valid JSON: %v", err)
			}

			errorObj, ok := jsonOutput["error"].(map[string]interface{})
			if !ok {
				t.Fatal("expected 'error' key in JSON output")
			}

			if code, ok := errorObj["code"].(string); !ok || code != tt.wantJSONCode {
				t.Errorf("expected error code %q, got %q", tt.wantJSONCode, code)
			}

			if msg, ok := errorObj["message"].(string); !ok || msg != tt.err.Error() {
				t.Errorf("expected error message %q, got %q", tt.err.Error(), msg)
			}

			// Check human-readable message to stderr
			stderrStr := stderr.String()
			if !strings.Contains(stderrStr, tt.wantStderrMsg) {
				t.Errorf("expected stderr to contain %q, got %q", tt.wantStderrMsg, stderrStr)
			}
		})
	}
}

func TestGetErrorCode(t *testing.T) {
	tests := []struct {
		exitCode int
		want     string
	}{
		{ExitGeneralError, "general_error"},
		{ExitAuthError, "auth_error"},
		{ExitAPIError, "api_error"},
		{ExitInputError, "input_error"},
		{999, "unknown_error"},
	}

	for _, tt := range tests {
		got := getErrorCode(tt.exitCode)
		if got != tt.want {
			t.Errorf("getErrorCode(%d) = %q, want %q", tt.exitCode, got, tt.want)
		}
	}
}
