package cmd

import (
	"bytes"
	"testing"
)

func TestRootCommand(t *testing.T) {
	rootCmd := Execute()

	if rootCmd.Use != "gwt" {
		t.Errorf("expected command name 'gwt', got '%s'", rootCmd.Use)
	}

	// Test if subcommands exist
	subcommands := []string{"create", "remove", "list", "cleanup"}
	for _, sub := range subcommands {
		found := false
		for _, cmd := range rootCmd.Commands() {
			if cmd.Name() == sub {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("expected subcommand %s not found", sub)
		}
	}
}

func TestRootHelp(t *testing.T) {
	rootCmd := Execute()
	b := bytes.NewBufferString("")
	rootCmd.SetOut(b)
	rootCmd.SetArgs([]string{"--help"})

	err := rootCmd.Execute()
	if err != nil {
		t.Fatal(err)
	}

	if b.String() == "" {
		t.Error("expected help output, got empty string")
	}
}
