package commands

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"

	"github.com/spf13/cobra"
)

func TestListCommand(t *testing.T) {
	tests := []struct {
		name        string
		args        []string
		wantErr     bool
		wantErrCode string
		checkExit   bool // whether to check exit code
	}{
		{
			name:      "no resource specified",
			args:      []string{"list"},
			wantErr:   true,
			checkExit: false, // Cobra handles this, not our code
		},
		{
			name:    "valid resource - videos",
			args:    []string{"list", "videos"},
			wantErr: false,
		},
		{
			name:    "valid resource - channels",
			args:    []string{"list", "channels"},
			wantErr: false,
		},
		{
			name:    "valid resource - playlists",
			args:    []string{"list", "playlists"},
			wantErr: false,
		},
		{
			name:    "valid resource - playlist-items",
			args:    []string{"list", "playlist-items"},
			wantErr: false,
		},
		{
			name:    "valid resource - comment-threads",
			args:    []string{"list", "comment-threads"},
			wantErr: false,
		},
		{
			name:    "valid resource - comments",
			args:    []string{"list", "comments"},
			wantErr: false,
		},
		{
			name:    "valid resource - subscriptions",
			args:    []string{"list", "subscriptions"},
			wantErr: false,
		},
		{
			name:    "valid resource - channel-sections",
			args:    []string{"list", "channel-sections"},
			wantErr: false,
		},
		{
			name:    "valid resource - activities",
			args:    []string{"list", "activities"},
			wantErr: false,
		},
		{
			name:    "valid resource - captions",
			args:    []string{"list", "captions"},
			wantErr: false,
		},
		{
			name:    "valid resource - memberships-levels",
			args:    []string{"list", "memberships-levels"},
			wantErr: false,
		},
		{
			name:    "valid resource - i18n-languages",
			args:    []string{"list", "i18n-languages"},
			wantErr: false,
		},
		{
			name:    "valid resource - i18n-regions",
			args:    []string{"list", "i18n-regions"},
			wantErr: false,
		},
		{
			name:    "valid resource - video-categories",
			args:    []string{"list", "video-categories"},
			wantErr: false,
		},
		{
			name:    "valid resource - abuse-reasons",
			args:    []string{"list", "abuse-reasons"},
			wantErr: false,
		},
		{
			name:    "valid resource - playlist-images",
			args:    []string{"list", "playlist-images"},
			wantErr: false,
		},
		{
			name:    "valid resource - members",
			args:    []string{"list", "members"},
			wantErr: false,
		},
		{
			name:        "invalid resource",
			args:        []string{"list", "invalid-resource"},
			wantErr:     true,
			wantErrCode: "input_error",
			checkExit:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Skip tests that require actual API calls
			if !tt.wantErr {
				t.Skip("Skipping test that requires API authentication")
			}

			// Mock exitFunc to prevent actual exit during tests
			var exitCode int
			var exitCalled bool
			exitFunc = func(code int) {
				exitCode = code
				exitCalled = true
				panic("exit") // Simulate exit by panicking
			}
			defer func() {
				// Restore exit func and catch panic
				recover()
				exitFunc = os.Exit
			}()

			// Create root command
			rootCmd := &cobra.Command{Use: "yt-api"}

			// Create list command
			listCmd := newListCommand()
			rootCmd.AddCommand(listCmd)

			// Set args
			rootCmd.SetArgs(tt.args)

			// Capture output
			stdout := &bytes.Buffer{}
			stderr := &bytes.Buffer{}
			rootCmd.SetOut(stdout)
			rootCmd.SetErr(stderr)

			// Execute
			rootCmd.Execute()

			if tt.wantErr {
				// For tests that check exit, verify it was called
				if tt.checkExit && !exitCalled {
					t.Error("expected exit to be called but it wasn't")
				}

				// Check error code in stdout JSON
				if tt.wantErrCode != "" {
					var errOutput struct {
						Error struct {
							Code string `json:"code"`
						} `json:"error"`
					}
					if jsonErr := json.Unmarshal(stdout.Bytes(), &errOutput); jsonErr == nil {
						if errOutput.Error.Code != tt.wantErrCode {
							t.Errorf("expected error code %s, got %s", tt.wantErrCode, errOutput.Error.Code)
						}
					}
				}

				// Verify exit code matches expected error type
				if tt.checkExit && tt.wantErrCode == "input_error" && exitCode != 4 {
					t.Errorf("expected exit code 4 for input_error, got %d", exitCode)
				}
			}
		})
	}
}

func TestListCommandFlags(t *testing.T) {
	tests := []struct {
		name     string
		args     []string
		flagName string
		wantVal  interface{}
	}{
		{
			name:     "part flag",
			args:     []string{"--part", "snippet,statistics"},
			flagName: "part",
			wantVal:  "snippet,statistics",
		},
		{
			name:     "id flag",
			args:     []string{"--id", "abc123,def456"},
			flagName: "id",
			wantVal:  "abc123,def456",
		},
		{
			name:     "mine flag",
			args:     []string{"--mine"},
			flagName: "mine",
			wantVal:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := newListCommand()
			cmd.SetArgs(tt.args)

			// Parse flags
			err := cmd.ParseFlags(tt.args)
			if err != nil {
				t.Fatalf("Failed to parse flags: %v", err)
			}

			// Check flag value
			switch v := tt.wantVal.(type) {
			case string:
				got, _ := cmd.Flags().GetString(tt.flagName)
				if got != v {
					t.Errorf("expected %s=%s, got %s", tt.flagName, v, got)
				}
			case bool:
				got, _ := cmd.Flags().GetBool(tt.flagName)
				if got != v {
					t.Errorf("expected %s=%v, got %v", tt.flagName, v, got)
				}
			case int64:
				got, _ := cmd.Flags().GetInt64(tt.flagName)
				if got != v {
					t.Errorf("expected %s=%d, got %d", tt.flagName, v, got)
				}
			}
		})
	}
}

func TestListCommandGlobalPaginationFlags(t *testing.T) {
	tests := []struct {
		name     string
		args     []string
		checkFn  func(*testing.T, *cobra.Command)
	}{
		{
			name: "max-results flag",
			args: []string{"list", "videos", "--max-results", "25"},
			checkFn: func(t *testing.T, cmd *cobra.Command) {
				// max-results is a global flag defined on root
				val, _ := cmd.Flags().GetInt64("max-results")
				if val != 25 {
					t.Errorf("expected max-results=25, got %d", val)
				}
			},
		},
		{
			name: "page-token flag",
			args: []string{"list", "videos", "--page-token", "CDIQAA"},
			checkFn: func(t *testing.T, cmd *cobra.Command) {
				// page-token is a global flag defined on root
				val, _ := cmd.Flags().GetString("page-token")
				if val != "CDIQAA" {
					t.Errorf("expected page-token=CDIQAA, got %s", val)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create full command tree
			rootCmd := NewRootCommand()
			rootCmd.SetArgs(tt.args)

			// Parse flags
			err := rootCmd.ParseFlags(tt.args)
			if err != nil {
				t.Fatalf("Failed to parse flags: %v", err)
			}

			if tt.checkFn != nil {
				tt.checkFn(t, rootCmd)
			}
		})
	}
}

func TestListCommandResourceSpecificFlags(t *testing.T) {
	tests := []struct {
		name     string
		flag     string
		value    string
	}{
		{
			name:  "videos - chart flag",
			flag:  "chart",
			value: "mostPopular",
		},
		{
			name:  "videos - myRating flag",
			flag:  "my-rating",
			value: "like",
		},
		{
			name:  "playlists - channel-id flag",
			flag:  "channel-id",
			value: "UCxxxxxx",
		},
		{
			name:  "playlist-items - playlist-id flag",
			flag:  "playlist-id",
			value: "PLxxxxxx",
		},
		{
			name:  "comment-threads - video-id flag",
			flag:  "video-id",
			value: "abc123",
		},
		{
			name:  "subscriptions - for-channel-id flag",
			flag:  "for-channel-id",
			value: "UCyyyyyy",
		},
		{
			name:  "playlist-images - playlist-image-id flag",
			flag:  "playlist-image-id",
			value: "PLxxxxxx",
		},
		{
			name:  "members - mode flag",
			flag:  "mode",
			value: "all_current",
		},
		{
			name:  "members - filter-by-member-channel-id flag",
			flag:  "filter-by-member-channel-id",
			value: "UCxxxxxx",
		},
		{
			name:  "members - has-access-to-level flag",
			flag:  "has-access-to-level",
			value: "level123",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			listCmd := newListCommand()
			args := []string{"--" + tt.flag, tt.value}

			// Parse flags - should not return error for valid flags
			err := listCmd.ParseFlags(args)
			if err != nil {
				t.Errorf("flag --%s not recognized: %v", tt.flag, err)
			}

			// Verify flag value
			val, _ := listCmd.Flags().GetString(tt.flag)
			if val != tt.value {
				t.Errorf("expected %s=%s, got %s", tt.flag, tt.value, val)
			}
		})
	}
}
