package git

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func setupTestRepo(t *testing.T) string {
	tempDir, err := os.MkdirTemp("", "gwt-test-*")
	if err != nil {
		t.Fatal(err)
	}

	runCmd := func(args ...string) {
		cmd := exec.Command("git", args...)
		cmd.Dir = tempDir
		if err := cmd.Run(); err != nil {
			t.Fatalf("failed to run git %v: %v", args, err)
		}
	}

	runCmd("init")
	runCmd("config", "user.email", "test@example.com")
	runCmd("config", "user.name", "Test User")
	runCmd("commit", "--allow-empty", "-m", "Initial commit")

	return tempDir
}

func TestGitService_GetRepoRoot(t *testing.T) {
	repoPath := setupTestRepo(t)
	defer os.RemoveAll(repoPath)

	service := NewRealGitService(repoPath)

	// Test inside the repo
	root, err := service.GetRepoRoot()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	absRepoPath, _ := filepath.Abs(repoPath)
	if filepath.Clean(root) != filepath.Clean(absRepoPath) {
		t.Errorf("expected root %s, got %s", absRepoPath, root)
	}
}

func TestGitService_ListWorktrees(t *testing.T) {
	repoPath := setupTestRepo(t)
	defer os.RemoveAll(repoPath)

	service := NewRealGitService(repoPath)

	gwtList, err := service.ListWorktrees()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(gwtList) != 1 {
		t.Errorf("expected 1 worktree (main), got %d", len(gwtList))
	}

	if !gwtList[0].IsMain {
		t.Error("expected first worktree to be main")
	}
}

func TestGitService_PruneWorktree(t *testing.T) {
	repoPath := setupTestRepo(t)
	defer os.RemoveAll(repoPath)

	service := NewRealGitService(repoPath)

	err := service.PruneWorktree(true, "", false)
	if err != nil {
		t.Fatalf("expected no error with dry-run, got %v", err)
	}
}

func TestGitService_PruneWorktreeVerbose(t *testing.T) {
	repoPath := setupTestRepo(t)
	defer os.RemoveAll(repoPath)

	service := NewRealGitService(repoPath)

	err := service.PruneWorktree(true, "", true)
	if err != nil {
		t.Fatalf("expected no error with verbose, got %v", err)
	}
}

func TestGitService_PruneWorktreeExpire(t *testing.T) {
	repoPath := setupTestRepo(t)
	defer os.RemoveAll(repoPath)

	service := NewRealGitService(repoPath)

	err := service.PruneWorktree(true, "1.week.ago", false)
	if err != nil {
		t.Fatalf("expected no error with expire, got %v", err)
	}
}

func TestGitService_PruneWorktreeAllFlags(t *testing.T) {
	repoPath := setupTestRepo(t)
	defer os.RemoveAll(repoPath)

	service := NewRealGitService(repoPath)

	err := service.PruneWorktree(true, "1.week.ago", true)
	if err != nil {
		t.Fatalf("expected no error with all flags, got %v", err)
	}
}

func TestGitService_PruneWorktreeNoFlags(t *testing.T) {
	repoPath := setupTestRepo(t)
	defer os.RemoveAll(repoPath)

	service := NewRealGitService(repoPath)

	err := service.PruneWorktree(false, "", false)
	if err != nil {
		t.Fatalf("expected no error with no flags, got %v", err)
	}
}

func TestGitService_AddAndRemoveWorktree(t *testing.T) {
	repoPath := setupTestRepo(t)
	defer os.RemoveAll(repoPath)

	service := NewRealGitService(repoPath)

	gwtPath := filepath.Join(repoPath, "..", "gwt-test-create")
	defer os.RemoveAll(gwtPath)

	err := service.AddWorktree(gwtPath, "test-branch", "")
	if err != nil {
		t.Fatalf("failed to add worktree: %v", err)
	}

	// Verify it exists
	gwtList, err := service.ListWorktrees()
	if err != nil {
		t.Fatal(err)
	}

	absWtPath, _ := filepath.Abs(gwtPath)
	found := false
	for _, gwt := range gwtList {
		t.Logf("Found worktree: %s", gwt.Path)
		if filepath.Clean(gwt.Path) == filepath.Clean(absWtPath) {
			found = true
			break
		}
	}
	if !found {
		t.Error("worktree not found in list after adding")
	}

	// Remove it
	err = service.RemoveWorktree(gwtPath, false)
	if err != nil {
		t.Fatalf("failed to remove worktree: %v", err)
	}

	// Verify it's gone
	gwtList, err = service.ListWorktrees()
	if err != nil {
		t.Fatal(err)
	}
	for _, gwt := range gwtList {
		if strings.Contains(gwt.Path, "gwt-test-create") {
			t.Error("worktree still found in list after removal")
		}
	}
}
