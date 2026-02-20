package cmd

import (
	"fmt"
	"text/tabwriter"

	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List active worktrees",
	RunE: func(cmd *cobra.Command, args []string) error {
		svc, err := getGitService("")
		if err != nil {
			return err
		}

		wts, err := svc.ListWorktrees()
		if err != nil {
			return err
		}

		w := tabwriter.NewWriter(cmd.OutOrStdout(), 0, 0, 2, ' ', 0)
		for _, wt := range wts {
			mainIndicator := ""
			if wt.IsMain {
				mainIndicator = " (main)"
			}
			fmt.Fprintf(w, "%s\t%s\t%s\n", wt.Path, wt.Branch, mainIndicator)
		}
		return w.Flush()
	},
}

func init() {
	rootCmd.AddCommand(listCmd)
}
