package commands

import (
	"testing"
)

func TestSearchCommand(t *testing.T) {
	tests := []struct {
		name string
		skip bool // Skip tests that require API authentication
	}{
		{
			name: "search command exists",
			skip: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.skip {
				t.Skip("Skipping test that requires API authentication")
			}

			// Just verify the command exists and can be created
			cmd := newSearchCommand()
			if cmd == nil {
				t.Fatal("newSearchCommand() returned nil")
			}

			if cmd.Use != "search" {
				t.Errorf("Expected command Use to be 'search', got '%s'", cmd.Use)
			}
		})
	}
}

func TestSearchFlags(t *testing.T) {
	cmd := newSearchCommand()

	// Test that all expected flags exist
	expectedFlags := []string{
		"query",
		"type",
		"channel-id",
		"order",
		"duration",
		"published-after",
		"published-before",
		"part",
	}

	for _, flagName := range expectedFlags {
		flag := cmd.Flags().Lookup(flagName)
		if flag == nil {
			t.Errorf("Expected flag --%s to exist", flagName)
		}
	}

	// Test that pagination flags from root are inherited
	rootCmd := NewRootCommand()
	rootCmd.AddCommand(cmd)

	paginationFlags := []string{
		"max-results",
		"page-token",
	}

	for _, flagName := range paginationFlags {
		flag := rootCmd.PersistentFlags().Lookup(flagName)
		if flag == nil {
			t.Errorf("Expected pagination flag --%s to exist in root", flagName)
		}
	}
}

func TestSearchFlagDefaults(t *testing.T) {
	cmd := newSearchCommand()

	tests := []struct {
		flagName     string
		expectedType string
		defaultValue string
	}{
		{"query", "string", ""},
		{"type", "string", ""},
		{"channel-id", "string", ""},
		{"order", "string", ""},
		{"duration", "string", ""},
		{"published-after", "string", ""},
		{"published-before", "string", ""},
		{"part", "string", "snippet"},
	}

	for _, tt := range tests {
		t.Run(tt.flagName, func(t *testing.T) {
			flag := cmd.Flags().Lookup(tt.flagName)
			if flag == nil {
				t.Fatalf("Flag --%s not found", tt.flagName)
			}

			if flag.Value.Type() != tt.expectedType {
				t.Errorf("Expected flag type %s, got %s", tt.expectedType, flag.Value.Type())
			}

			if flag.DefValue != tt.defaultValue {
				t.Errorf("Expected default value '%s', got '%s'", tt.defaultValue, flag.DefValue)
			}
		})
	}
}

func TestSearchCommandHelp(t *testing.T) {
	cmd := newSearchCommand()

	if cmd.Short == "" {
		t.Error("Search command should have a short description")
	}

	if cmd.Long == "" {
		t.Error("Search command should have a long description")
	}

	// Verify that the help text mentions key features
	requiredInHelp := []string{
		"query",
		"type",
		"order",
		"duration",
	}

	for _, keyword := range requiredInHelp {
		if !contains(cmd.Long, keyword) {
			t.Errorf("Help text should mention '%s'", keyword)
		}
	}
}

// Helper function to check if a string contains a substring
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(substr) == 0 ||
		(len(s) > 0 && (s[0:len(substr)] == substr || contains(s[1:], substr))))
}
