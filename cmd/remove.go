package cmd

import (
	"fmt"

	"github.com/fatih/color"
	"github.com/josegonzalez/claude-worktree/internal/git"
	"github.com/spf13/cobra"
)

var (
	removeForce bool
)

var removeCmd = &cobra.Command{
	Use:     "remove <branch|path>",
	Aliases: []string{"rm"},
	Short:   "Remove a worktree",
	Long: `Remove a git worktree by branch name or path.

Examples:
  cw remove feature/auth     # Remove by branch name
  cw remove ../repo-auth     # Remove by path
  cw remove feature/auth -f  # Force remove (even with changes)`,
	Args: cobra.ExactArgs(1),
	RunE: runRemove,
}

func init() {
	rootCmd.AddCommand(removeCmd)

	removeCmd.Flags().BoolVarP(&removeForce, "force", "f", false, "force removal even if worktree has changes")
}

func runRemove(cmd *cobra.Command, args []string) error {
	branchOrPath := args[0]

	// Find the worktree
	wt, err := git.FindWorktree(branchOrPath)
	if err != nil {
		return fmt.Errorf("worktree not found: %s", branchOrPath)
	}

	// Don't allow removing the main worktree
	if wt.IsMain {
		return fmt.Errorf("cannot remove the main worktree")
	}

	// Remove the worktree
	color.Cyan("Removing worktree %s (%s)...", wt.Branch, wt.Path)
	if err := git.RemoveWorktree(wt.Path, removeForce); err != nil {
		return fmt.Errorf("failed to remove worktree: %w", err)
	}

	color.Green("✓ Removed worktree %s", wt.Branch)
	return nil
}
