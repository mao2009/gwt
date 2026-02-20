package cmd

import (
	"bytes"
	"gwt/internal/git"
	"strings"
	"testing"
)

type mockGitService struct {
	git.GitService
	worktrees []git.WorktreeInfo
}

func (m *mockGitService) ListWorktrees() ([]git.WorktreeInfo, error) {
	return m.worktrees, nil
}

func (m *mockGitService) GetRepoRoot() (string, error) {
	return "/repo", nil
}

func TestListCommand(t *testing.T) {
	mock := &mockGitService{
		worktrees: []git.WorktreeInfo{
			{Path: "/repo", Branch: "main", IsMain: true},
			{Path: "/repo/gwt1", Branch: "feat1", IsMain: false},
		},
	}

	SetGitService(mock)

	root := Execute()
	b := bytes.NewBufferString("")
	root.SetOut(b)
	root.SetArgs([]string{"list"})

	err := root.Execute()
	if err != nil {
		t.Fatal(err)
	}

	output := b.String()
	if !strings.Contains(output, "/repo") || !strings.Contains(output, "main") {
		t.Errorf("missing main repo in output: %s", output)
	}
	if !strings.Contains(output, "(main)") {
		t.Errorf("missing main indicator in output: %s", output)
	}
	if !strings.Contains(output, "feat1") {
		t.Errorf("missing worktree branch in output: %s", output)
	}
}
