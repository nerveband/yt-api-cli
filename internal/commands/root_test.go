package commands

import (
	"bytes"
	"os"
	"testing"
)

func TestRootCommand(t *testing.T) {
	// Test help output
	cmd := NewRootCommand()
	cmd.SetArgs([]string{"--help"})

	buf := &bytes.Buffer{}
	cmd.SetOut(buf)

	err := cmd.Execute()
	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}

	output := buf.String()
	if len(output) == 0 {
		t.Error("expected help output, got empty string")
	}

	// Verify help contains expected strings
	expectedStrings := []string{"Usage:", "Available Commands:", "Flags:"}
	for _, s := range expectedStrings {
		if !bytes.Contains(buf.Bytes(), []byte(s)) {
			t.Errorf("expected help to contain %q", s)
		}
	}
}

func TestVersionCommand(t *testing.T) {
	tests := []struct {
		name   string
		args   []string
		envVar map[string]string
	}{
		{
			name: "json output",
			args: []string{"version", "--output", "json"},
		},
		{
			name: "yaml output",
			args: []string{"version", "-o", "yaml"},
		},
		{
			name: "table output",
			args: []string{"version", "--output", "table"},
		},
		{
			name: "csv output",
			args: []string{"version", "-o", "csv"},
		},
		{
			name:   "env var override",
			args:   []string{"version"},
			envVar: map[string]string{"YT_API_OUTPUT": "yaml"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Set environment variables
			for k, v := range tt.envVar {
				os.Setenv(k, v)
				defer os.Unsetenv(k)
			}

			cmd := NewRootCommand()
			cmd.SetArgs(tt.args)

			// Just verify it doesn't error - actual output goes to os.Stdout
			if err := cmd.Execute(); err != nil {
				t.Fatalf("Execute failed: %v", err)
			}
		})
	}
}

func TestConfigPriority(t *testing.T) {
	// CLI flag should override env var
	os.Setenv("YT_API_OUTPUT", "yaml")
	defer os.Unsetenv("YT_API_OUTPUT")

	cmd := NewRootCommand()
	cmd.SetArgs([]string{"version", "--output", "json"})

	// Verify it executes without error
	// The actual verification that JSON is used (not YAML) would require
	// capturing stdout, but for now we just ensure no errors
	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute failed: %v", err)
	}
}
