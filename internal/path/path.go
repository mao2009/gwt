package path

import (
	"path/filepath"
)

func GetTargetDir(baseDir string, branch string) string {
	return filepath.Join(baseDir, branch)
}
