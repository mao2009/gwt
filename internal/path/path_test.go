package path

import (
	"path/filepath"
	"testing"
)

func TestPathCalculator_GetTargetDir(t *testing.T) {
	baseDir := "/path/to/worktree"

	t.Run("Subdirectory naming", func(t *testing.T) {
		branch := "feature/cool-stuff"
		expected := filepath.Join(baseDir, branch)

		actual := GetTargetDir(baseDir, branch)
		if actual != expected {
			t.Errorf("expected %s, got %s", expected, actual)
		}
	})
}
