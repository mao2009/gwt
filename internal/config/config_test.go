package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestConfigProvider_GetWorktreeBase(t *testing.T) {
	// Mock repo root
	repoRoot := "/path/to/repo"

	t.Run("Default without env", func(t *testing.T) {
		os.Unsetenv("WT_WORKTREE")
		provider := NewConfigProvider(repoRoot)
		expected := filepath.Join(repoRoot, "..", "worktree")
		actual := provider.GetWorktreeBase()
		if actual != expected {
			t.Errorf("expected %s, got %s", expected, actual)
		}
	})

	t.Run("With WT_WORKTREE env", func(t *testing.T) {
		expected := "/custom/path"
		os.Setenv("WT_WORKTREE", expected)
		defer os.Unsetenv("WT_WORKTREE")
		os.Unsetenv("GWT_WORKTREE")

		provider := NewConfigProvider(repoRoot)
		actual := provider.GetWorktreeBase()
		if actual != expected {
			t.Errorf("expected %s, got %s", expected, actual)
		}
	})

	t.Run("With GWT_WORKTREE env", func(t *testing.T) {
		expected := "/new/custom/path"
		os.Setenv("GWT_WORKTREE", expected)
		defer os.Unsetenv("GWT_WORKTREE")
		os.Unsetenv("WT_WORKTREE")

		provider := NewConfigProvider(repoRoot)
		actual := provider.GetWorktreeBase()
		if actual != expected {
			t.Errorf("expected %s, got %s", expected, actual)
		}
	})

	t.Run("GWT_WORKTREE takes precedence over WT_WORKTREE", func(t *testing.T) {
		gwtExpected := "/gwt/path"
		wtUnexpected := "/wt/path"
		os.Setenv("GWT_WORKTREE", gwtExpected)
		os.Setenv("WT_WORKTREE", wtUnexpected)
		defer os.Unsetenv("GWT_WORKTREE")
		defer os.Unsetenv("WT_WORKTREE")

		provider := NewConfigProvider(repoRoot)
		actual := provider.GetWorktreeBase()
		if actual != gwtExpected {
			t.Errorf("expected %s, got %s", gwtExpected, actual)
		}
	})
}
