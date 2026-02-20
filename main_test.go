package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func setupRepo(t *testing.T) string {
	tempDir, err := os.MkdirTemp("", "gwt-integration-*")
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

func TestIntegration(t *testing.T) {
	repoPath := setupRepo(t)
	defer os.RemoveAll(repoPath)

	// Build the binary
	binaryPath := filepath.Join(repoPath, "gwt.exe")
	if os.PathSeparator == '/' {
		binaryPath = filepath.Join(repoPath, "gwt")
	}

	buildCmd := exec.Command("go", "build", "-o", binaryPath, "main.go")
	// Need to run from project root where main.go is
	if out, err := buildCmd.CombinedOutput(); err != nil {
		t.Fatalf("failed to build binary: %s: %v", string(out), err)
	}

	gwtCmd := func(args ...string) (string, error) {
		cmd := exec.Command(binaryPath, args...)
		cmd.Dir = repoPath
		out, err := cmd.CombinedOutput()
		return string(out), err
	}

	// 1. List
	out, err := gwtCmd("list")
	if err != nil {
		t.Fatalf("list failed: %v", err)
	}
	if !strings.Contains(out, "(main)") {
		t.Errorf("list output missing main: %s", out)
	}

	// 2. Create
	createPath := filepath.Join(repoPath, "..", "gwt-integrated")
	defer os.RemoveAll(createPath)

	// We use an environment variable to set the base path in the real tool
	// But gwt create uses GWT_WORKTREE or WT_WORKTREE or ../worktree
	// Let's set GWT_WORKTREE
	basePath := filepath.Join(repoPath, "..", "worktrees-int")
	defer os.RemoveAll(basePath)

	os.Setenv("GWT_WORKTREE", basePath)
	defer os.Unsetenv("GWT_WORKTREE")

	out, err = gwtCmd("create", "feat-int")
	if err != nil {
		t.Fatalf("create failed: %s: %v", out, err)
	}
	if !strings.Contains(out, "Worktree created at") {
		t.Errorf("unexpected create output: %s", out)
	}

	// 3. List again
	out, err = gwtCmd("list")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "feat-int") {
		t.Errorf("list output missing feat-int: %s", out)
	}

	// 4. Remove
	out, err = gwtCmd("remove", "feat-int")
	if err != nil {
		t.Fatalf("remove failed: %s: %v", out, err)
	}
	if !strings.Contains(out, "removed successfully") {
		t.Errorf("unexpected remove output: %s", out)
	}

	// 5. Final list
	out, err = gwtCmd("list")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, "feat-int") {
		t.Errorf("list output still contains feat-int: %s", out)
	}
}
