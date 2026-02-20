package cmd

import (
	"bytes"
	"strings"
	"testing"
)

func (m *mockGitService) PruneWorktree(dryRun bool, expire string, verbose bool) error {
	return nil
}

func TestCleanupCommand(t *testing.T) {
	mock := &mockGitService{}
	SetGitService(mock)

	root := Execute()
	b := bytes.NewBufferString("")
	root.SetOut(b)
	root.SetArgs([]string{"cleanup"})

	err := root.Execute()
	if err != nil {
		t.Fatal(err)
	}
}

func TestCleanupCommandDryRun(t *testing.T) {
	mock := &mockGitService{}
	SetGitService(mock)

	root := Execute()
	b := bytes.NewBufferString("")
	root.SetOut(b)
	root.SetArgs([]string{"cleanup", "--dry-run"})

	err := root.Execute()
	if err != nil {
		t.Fatal(err)
	}
}

func TestCleanupCommandVerbose(t *testing.T) {
	mock := &mockGitService{}
	SetGitService(mock)

	root := Execute()
	b := bytes.NewBufferString("")
	root.SetOut(b)
	root.SetArgs([]string{"cleanup", "--verbose"})

	err := root.Execute()
	if err != nil {
		t.Fatal(err)
	}
}

func TestCleanupCommandExpire(t *testing.T) {
	mock := &mockGitService{}
	SetGitService(mock)

	root := Execute()
	b := bytes.NewBufferString("")
	root.SetOut(b)
	root.SetArgs([]string{"cleanup", "--expire", "1.week.ago"})

	err := root.Execute()
	if err != nil {
		t.Fatal(err)
	}
}

func TestCleanupCommandHelp(t *testing.T) {
	root := Execute()
	b := bytes.NewBufferString("")
	root.SetOut(b)
	root.SetArgs([]string{"cleanup", "--help"})

	err := root.Execute()
	if err != nil {
		t.Fatal(err)
	}

	output := b.String()
	if !strings.Contains(output, "cleanup") {
		t.Errorf("expected cleanup in help output, got: %s", output)
	}
	if !strings.Contains(output, "dry-run") {
		t.Errorf("expected dry-run flag in help output, got: %s", output)
	}
	if !strings.Contains(output, "verbose") {
		t.Errorf("expected verbose flag in help output, got: %s", output)
	}
	if !strings.Contains(output, "expire") {
		t.Errorf("expected expire flag in help output, got: %s", output)
	}
}
