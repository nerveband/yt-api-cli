package commands

import (
	"bytes"
	"testing"

	"github.com/spf13/cobra"
)

func TestNewAuthCommand(t *testing.T) {
	cmd := newAuthCommand()

	if cmd == nil {
		t.Fatal("newAuthCommand returned nil")
	}

	if cmd.Use != "auth" {
		t.Errorf("Expected Use to be 'auth', got '%s'", cmd.Use)
	}

	// Check subcommands exist
	subcommands := cmd.Commands()
	expectedSubs := map[string]bool{
		"login":  false,
		"logout": false,
		"status": false,
	}

	for _, sub := range subcommands {
		if _, ok := expectedSubs[sub.Use]; ok {
			expectedSubs[sub.Use] = true
		}
	}

	for name, found := range expectedSubs {
		if !found {
			t.Errorf("Expected subcommand '%s' not found", name)
		}
	}
}

func TestAuthStatusCommand(t *testing.T) {
	cmd := newAuthCommand()
	statusCmd := findSubcommand(cmd, "status")

	if statusCmd == nil {
		t.Fatal("status subcommand not found")
	}

	if statusCmd.Use != "status" {
		t.Errorf("Expected Use to be 'status', got '%s'", statusCmd.Use)
	}
}

func TestAuthLogoutCommand(t *testing.T) {
	cmd := newAuthCommand()
	logoutCmd := findSubcommand(cmd, "logout")

	if logoutCmd == nil {
		t.Fatal("logout subcommand not found")
	}

	if logoutCmd.Use != "logout" {
		t.Errorf("Expected Use to be 'logout', got '%s'", logoutCmd.Use)
	}
}

func TestAuthLoginCommand(t *testing.T) {
	cmd := newAuthCommand()
	loginCmd := findSubcommand(cmd, "login")

	if loginCmd == nil {
		t.Fatal("login subcommand not found")
	}

	if loginCmd.Use != "login" {
		t.Errorf("Expected Use to be 'login', got '%s'", loginCmd.Use)
	}
}

func TestAuthCommandOutput(t *testing.T) {
	// This test just verifies the command structure, not execution
	// Actual OAuth flow can't be tested without real credentials
	cmd := newAuthCommand()

	var buf bytes.Buffer
	cmd.SetOut(&buf)
	cmd.SetErr(&buf)

	// Just verify command is properly structured
	if cmd.Run == nil && len(cmd.Commands()) == 0 {
		t.Error("Auth command should either have Run function or subcommands")
	}
}

// Helper function to find a subcommand by name
func findSubcommand(parent *cobra.Command, name string) *cobra.Command {
	for _, cmd := range parent.Commands() {
		if cmd.Use == name {
			return cmd
		}
	}
	return nil
}
