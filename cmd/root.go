package cmd

import (
	"github.com/spf13/cobra"
	"gwt/internal/config"
	"gwt/internal/git"
)

var gitService git.GitService

func SetGitService(s git.GitService) {
	gitService = s
}

func getGitService(dir string) (git.GitService, error) {
	if gitService != nil {
		return gitService, nil
	}
	return git.NewRealGitService(dir), nil
}

func getConfigProvider(repoRoot string) config.ConfigProvider {
	return config.NewConfigProvider(repoRoot)
}

var rootCmd = &cobra.Command{
	Use:   "gwt",
	Short: "gwt is a wrapper for git worktree",
	Long: `gwt (Git Worktree wrapper) is a simple and intuitive tool to manage multiple branches efficiently 
using git worktree. It avoids naming conflicts with other 'wt' commands and provides 
a streamlined experience for developers.

Example usage:
  gwt list
  gwt create feature-branch
  gwt remove feature-branch`,
	Run: func(cmd *cobra.Command, args []string) {
		cmd.Help()
	},
}

func Execute() *cobra.Command {
	return rootCmd
}

func init() {
	// Subcommands will be added in their respective files
}
