package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var removeForce bool

var removeCmd = &cobra.Command{
	Use:   "remove <path|branch>",
	Short: "Remove a worktree",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		identifier := args[0]

		svc, err := getGitService("")
		if err != nil {
			return err
		}

		err = svc.RemoveWorktree(identifier, removeForce)
		if err != nil {
			return err
		}

		fmt.Fprintf(cmd.OutOrStdout(), "Worktree %s removed successfully\n", identifier)
		return nil
	},
}

func init() {
	removeCmd.Flags().BoolVarP(&removeForce, "force", "f", false, "Force removal even if uncommitted changes exist")
	rootCmd.AddCommand(removeCmd)
}
