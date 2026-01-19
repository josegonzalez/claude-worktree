package cmd

import (
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/fatih/color"
	"github.com/josegonzalez/claude-worktree/internal/git"
	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:     "list",
	Aliases: []string{"ls"},
	Short:   "List all worktrees",
	Long:    `List all git worktrees for the current repository.`,
	RunE:    runList,
}

func init() {
	rootCmd.AddCommand(listCmd)
}

func runList(cmd *cobra.Command, args []string) error {
	worktrees, err := git.ListWorktrees()
	if err != nil {
		return fmt.Errorf("failed to list worktrees: %w", err)
	}

	if len(worktrees) == 0 {
		fmt.Println("No worktrees found")
		return nil
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "BRANCH\tPATH\tCOMMIT\tSTATUS")

	for _, wt := range worktrees {
		branch := wt.Branch
		if branch == "" {
			branch = "(detached)"
		}

		status := ""
		if wt.IsMain {
			status = color.CyanString("main")
		} else if wt.IsPrunable {
			status = color.YellowString("prunable")
		} else if wt.IsBare {
			status = color.MagentaString("bare")
		}

		commit := wt.Commit
		if len(commit) > 7 {
			commit = commit[:7]
		}

		fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", branch, wt.Path, commit, status)
	}

	w.Flush()
	return nil
}
