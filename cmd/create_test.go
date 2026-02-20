package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func (m *mockGitService) AddWorktree(path string, branch string, baseBranch string) error {
	return nil
}

func TestCreateCommand(t *testing.T) {
	mock := &mockGitService{}
	SetGitService(mock)

	// Setup env for predictable path
	basePath := filepath.FromSlash("/tmp/worktrees")
	os.Setenv("GWT_WORKTREE", basePath)
	defer os.Unsetenv("GWT_WORKTREE")

	root := Execute()
	b := bytes.NewBufferString("")
	root.SetOut(b)
	root.SetArgs([]string{"create", "new-branch"})

	err := root.Execute()
	if err != nil {
		t.Fatal(err)
	}

	output := b.String()
	// Expected path should contain base + branch
	if !strings.Contains(output, basePath) || !strings.Contains(output, "new-branch") {
		t.Errorf("expected success message with path, got: %s", output)
	}
}
