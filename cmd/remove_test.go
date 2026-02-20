package cmd

import (
	"bytes"
	"strings"
	"testing"
)

func (m *mockGitService) RemoveWorktree(identifier string, force bool) error {
	return nil
}

func TestRemoveCommand(t *testing.T) {
	mock := &mockGitService{}
	SetGitService(mock)

	root := Execute()
	b := bytes.NewBufferString("")
	root.SetOut(b)
	root.SetArgs([]string{"remove", "test-branch"})

	err := root.Execute()
	if err != nil {
		t.Fatal(err)
	}

	output := b.String()
	if !strings.Contains(output, "removed successfully") {
		t.Errorf("expected success message, got: %s", output)
	}
}
