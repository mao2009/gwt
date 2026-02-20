package config

import (
	"os"
	"path/filepath"
)

type ConfigProvider interface {
	GetWorktreeBase() string
}

type configProvider struct {
	repoRoot string
}

func NewConfigProvider(repoRoot string) ConfigProvider {
	return &configProvider{repoRoot: repoRoot}
}

func (c *configProvider) GetWorktreeBase() string {
	if val := os.Getenv("GWT_WORKTREE"); val != "" {
		return val
	}
	if val := os.Getenv("WT_WORKTREE"); val != "" {
		return val
	}
	return filepath.Join(c.repoRoot, "..", "worktree")
}
