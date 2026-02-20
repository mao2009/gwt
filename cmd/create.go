package cmd

import (
	"fmt"
	"gwt/internal/path"

	"github.com/spf13/cobra"
)

var createCmd = &cobra.Command{
	Use:   "create <branch> [base-branch]",
	Short: "Create a new worktree",
	Args:  cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		branch := args[0]
		baseBranch := ""
		if len(args) > 1 {
			baseBranch = args[1]
		}

		svc, err := getGitService("")
		if err != nil {
			return err
		}

		repoRoot, err := svc.GetRepoRoot()
		if err != nil {
			return err
		}

		cfg := getConfigProvider(repoRoot)
		baseDir := cfg.GetWorktreeBase()
		targetDir := path.GetTargetDir(baseDir, branch)

		err = svc.AddWorktree(targetDir, branch, baseBranch)
		if err != nil {
			return err
		}

		fmt.Fprintf(cmd.OutOrStdout(), "Worktree created at: %s\n", targetDir)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(createCmd)
}
