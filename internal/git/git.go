package git

import (
	"fmt"
	"os/exec"
	"strings"
)

type WorktreeInfo struct {
	Path   string
	Branch string
	IsMain bool
	Commit string
}

type GitService interface {
	AddWorktree(path string, branch string, baseBranch string) error
	RemoveWorktree(identifier string, force bool) error
	ListWorktrees() ([]WorktreeInfo, error)
	GetRepoRoot() (string, error)
	PruneWorktree(dryRun bool, expire string, verbose bool) error
}

type realGitService struct {
	dir string
}

func NewRealGitService(dir string) GitService {
	return &realGitService{dir: dir}
}

func (s *realGitService) gitCmd(args ...string) *exec.Cmd {
	cmd := exec.Command("git", args...)
	if s.dir != "" {
		cmd.Dir = s.dir
	}
	return cmd
}

func (s *realGitService) GetRepoRoot() (string, error) {
	cmd := s.gitCmd("rev-parse", "--show-toplevel")
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

func (s *realGitService) ListWorktrees() ([]WorktreeInfo, error) {
	cmd := s.gitCmd("worktree", "list", "--porcelain")
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}

	var worktrees []WorktreeInfo
	lines := strings.Split(string(out), "\n")
	var current WorktreeInfo

	first := true
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			if current.Path != "" {
				if first {
					current.IsMain = true
					first = false
				}
				worktrees = append(worktrees, current)
				current = WorktreeInfo{}
			}
			continue
		}

		parts := strings.SplitN(line, " ", 2)
		if len(parts) < 2 {
			continue
		}

		key := parts[0]
		value := parts[1]

		switch key {
		case "worktree":
			current.Path = value
		case "branch":
			current.Branch = strings.TrimPrefix(value, "refs/heads/")
		case "HEAD":
			current.Commit = value
		}
	}

	if current.Path != "" {
		if first {
			current.IsMain = true
		}
		worktrees = append(worktrees, current)
	}

	return worktrees, nil
}

func (s *realGitService) AddWorktree(path string, branch string, baseBranch string) error {
	args := []string{"worktree", "add", "-b", branch, path}
	if baseBranch != "" {
		args = append(args, baseBranch)
	}
	cmd := s.gitCmd(args...)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("git worktree add failed: %s: %v", string(out), err)
	}
	return nil
}

func (s *realGitService) RemoveWorktree(identifier string, force bool) error {
	args := []string{"worktree", "remove", identifier}
	if force {
		args = append(args, "--force")
	}
	cmd := s.gitCmd(args...)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("git worktree remove failed: %s: %v", string(out), err)
	}
	return nil
}

func (s *realGitService) PruneWorktree(dryRun bool, expire string, verbose bool) error {
	args := []string{"worktree", "prune"}
	if dryRun {
		args = append(args, "--dry-run")
	}
	if expire != "" {
		args = append(args, "--expire", expire)
	}
	if verbose {
		args = append(args, "--verbose")
	}
	cmd := s.gitCmd(args...)
	cmd.Stdout = nil
	cmd.Stderr = nil
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("git worktree prune failed: %v", err)
	}
	return nil
}
