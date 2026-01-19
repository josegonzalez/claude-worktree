package cmd

import (
	"fmt"

	"github.com/josegonzalez/claude-worktree/internal/git"
	"github.com/spf13/cobra"
)

var cdCmd = &cobra.Command{
	Use:   "cd <branch|path>",
	Short: "Change to a worktree directory",
	Long: `Change the current directory to the specified worktree.

This command requires shell integration to work properly.
Add the following to your shell configuration:
  eval "$(claude-worktree shell-init bash)"   # for bash
  eval "$(claude-worktree shell-init zsh)"    # for zsh

Examples:
  cw cd feature/auth     # Change to worktree by branch name
  cw cd ../repo-auth     # Change to worktree by path`,
	Args: cobra.ExactArgs(1),
	RunE: runCd,
}

func init() {
	rootCmd.AddCommand(cdCmd)
}

func runCd(cmd *cobra.Command, args []string) error {
	branchOrPath := args[0]

	// Find the worktree
	wt, err := git.FindWorktree(branchOrPath)
	if err != nil {
		return fmt.Errorf("worktree not found: %s", branchOrPath)
	}

	// Output the CD marker for shell integration
	fmt.Printf("__CD__:%s\n", wt.Path)
	return nil
}
