package cmd

import (
	"fmt"
	"os"

	"github.com/fatih/color"
	"github.com/josegonzalez/claude-worktree/internal/config"
	"github.com/josegonzalez/claude-worktree/internal/git"
	"github.com/josegonzalez/claude-worktree/internal/hooks"
	"github.com/josegonzalez/claude-worktree/internal/naming"
	"github.com/spf13/cobra"
)

var (
	newBase     string
	newPrompt   string
	newModel    string
	newNoClaude bool
	newNoHooks  bool
	newDryRun   bool
)

var newCmd = &cobra.Command{
	Use:   "new <branch>",
	Short: "Create a new worktree and launch Claude",
	Long: `Create a new git worktree for the specified branch, run setup hooks,
and optionally launch a Claude Code session.

The worktree path is determined by your configuration:
  - sibling strategy: creates worktree next to main repo
  - subfolder strategy: creates worktree in a subfolder

Examples:
  cw new feature/auth                    # Create worktree and launch claude
  cw new fix/bug-123 --prompt "Fix bug"  # With initial prompt
  cw new experiment --no-claude          # Just create worktree`,
	Args: cobra.ExactArgs(1),
	RunE: runNew,
}

func init() {
	rootCmd.AddCommand(newCmd)

	newCmd.Flags().StringVar(&newBase, "base", "", "base branch or commit for new branch (default: current HEAD)")
	newCmd.Flags().StringVar(&newPrompt, "prompt", "", "initial prompt to send to Claude")
	newCmd.Flags().StringVar(&newModel, "model", "", "Claude model to use")
	newCmd.Flags().BoolVar(&newNoClaude, "no-claude", false, "don't launch Claude after creating worktree")
	newCmd.Flags().BoolVar(&newNoHooks, "no-hooks", false, "don't run setup hooks")
	newCmd.Flags().BoolVar(&newDryRun, "dry-run", false, "show what would be done without doing it")
}

func runNew(cmd *cobra.Command, args []string) error {
	branch := naming.SanitizeBranchName(args[0])

	// Validate branch name
	if !naming.IsValidBranchName(branch) {
		return fmt.Errorf("invalid branch name: %s", branch)
	}

	// Get repository info
	repoInfo, err := git.GetRepoInfo()
	if err != nil {
		return fmt.Errorf("not in a git repository: %w", err)
	}

	// Load configuration (with project-level override)
	cfg := GetConfig()
	projectCfg, _ := config.LoadProject(repoInfo.RootPath)
	cfg = cfg.Merge(projectCfg)

	// Generate worktree path
	worktreePath := naming.GeneratePath(
		cfg.Worktree.NamingPattern,
		repoInfo.RootPath,
		branch,
		cfg.Worktree.Strategy,
		cfg.Worktree.SubfolderName,
	)

	// Check if worktree already exists for this branch
	if existing, _ := git.FindWorktree(branch); existing != nil {
		return fmt.Errorf("worktree already exists for branch %s at %s", branch, existing.Path)
	}

	// Dry run mode
	if newDryRun {
		color.Cyan("Dry run - would perform the following actions:")
		fmt.Printf("  Create worktree at: %s\n", worktreePath)
		fmt.Printf("  Branch: %s\n", branch)
		if newBase != "" {
			fmt.Printf("  Base: %s\n", newBase)
		}
		if !newNoHooks {
			fmt.Println("  Run hooks:")
			for _, h := range cfg.Hooks.Global {
				fmt.Printf("    - %s: %s\n", h.Name, h.Run)
			}
		}
		if !newNoClaude && cfg.Claude.AutoLaunch {
			fmt.Println("  Launch Claude Code")
			if newPrompt != "" {
				fmt.Printf("    Prompt: %s\n", newPrompt)
			}
		}
		return nil
	}

	// Create the worktree
	color.Cyan("Creating worktree...")
	if err := git.CreateWorktree(worktreePath, branch, newBase); err != nil {
		return fmt.Errorf("failed to create worktree: %w", err)
	}
	color.Green("✓ Created worktree at %s", worktreePath)

	// Run hooks
	if !newNoHooks && len(cfg.Hooks.Global) > 0 {
		color.Cyan("\nRunning setup hooks...")
		runner := hooks.NewRunner(cfg.Hooks.Global, worktreePath)
		results := runner.Run()
		if hooks.HasErrors(results) {
			for _, err := range hooks.GetErrors(results) {
				color.Red("  %v", err)
			}
			return fmt.Errorf("some hooks failed")
		}
	}

	// Determine model to use
	model := newModel
	if model == "" {
		model = cfg.Claude.DefaultModel
	}

	// Output special markers for shell integration
	// The shell wrapper will parse these to perform actions
	fmt.Printf("\n__CD__:%s\n", worktreePath)

	// Launch Claude if enabled
	if !newNoClaude && cfg.Claude.AutoLaunch {
		claudeCmd := "claude"
		if model != "" {
			claudeCmd = fmt.Sprintf("claude --model %s", model)
		}
		if newPrompt != "" {
			claudeCmd = fmt.Sprintf("%s --prompt %q", claudeCmd, newPrompt)
		}
		fmt.Printf("__EXEC__:%s\n", claudeCmd)
	}

	return nil
}

// OutputShellAction outputs a shell action marker for the shell wrapper
func OutputShellAction(action, value string) {
	fmt.Printf("__%s__:%s\n", action, value)
}

// IsShellIntegrationEnabled checks if stdout appears to be consumed by the shell wrapper
func IsShellIntegrationEnabled() bool {
	// If CLAUDE_WORKTREE_SHELL is set, we're running through the wrapper
	return os.Getenv("CLAUDE_WORKTREE_SHELL") != ""
}
