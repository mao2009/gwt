package cmd

import (
	"github.com/spf13/cobra"
)

var cleanupDryRun bool
var cleanupVerbose bool
var cleanupExpire string

var cleanupCmd = &cobra.Command{
	Use:   "cleanup",
	Short: "Remove stale worktree administrative data",
	Long: `Remove stale worktree administrative data from the repository.

This command runs 'git worktree prune' to clean up administrative data for
worktrees that have been deleted. It does not remove actual worktree directories.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		svc, err := getGitService("")
		if err != nil {
			return err
		}

		return svc.PruneWorktree(cleanupDryRun, cleanupExpire, cleanupVerbose)
	},
}

func init() {
	cleanupCmd.Flags().BoolVar(&cleanupDryRun, "dry-run", false, "Show what would be pruned, but do not actually prune")
	cleanupCmd.Flags().BoolVarP(&cleanupVerbose, "verbose", "v", false, "Report all removals")
	cleanupCmd.Flags().StringVar(&cleanupExpire, "expire", "", "Prune worktrees older than <time> (e.g., '1.week.ago')")
	rootCmd.AddCommand(cleanupCmd)
}
