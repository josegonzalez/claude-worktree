package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var shellInitCmd = &cobra.Command{
	Use:   "shell-init [shell]",
	Short: "Output shell integration script",
	Long: `Output a shell integration script that enables directory changing
and command execution from claude-worktree.

Add this to your shell configuration:
  eval "$(claude-worktree shell-init bash)"   # for bash
  eval "$(claude-worktree shell-init zsh)"    # for zsh

The shell wrapper intercepts 'cw' commands and handles special output markers
like __CD__ for directory changes and __EXEC__ for command execution.`,
	Args:      cobra.MaximumNArgs(1),
	ValidArgs: []string{"bash", "zsh"},
	RunE:      runShellInit,
}

func init() {
	rootCmd.AddCommand(shellInitCmd)
}

func runShellInit(cmd *cobra.Command, args []string) error {
	shell := "bash"
	if len(args) > 0 {
		shell = args[0]
	}

	var script string
	switch shell {
	case "bash", "zsh":
		script = bashZshScript
	default:
		return fmt.Errorf("unsupported shell: %s (supported: bash, zsh)", shell)
	}

	fmt.Print(script)
	return nil
}

const bashZshScript = `# claude-worktree shell integration
# Add to your ~/.bashrc or ~/.zshrc:
#   eval "$(claude-worktree shell-init bash)"  # or zsh

cw() {
    # Run the actual command and capture output
    local output
    output=$(CLAUDE_WORKTREE_SHELL=1 command claude-worktree "$@")
    local exit_code=$?

    # Process output line by line
    local line
    while IFS= read -r line; do
        case "$line" in
            __CD__:*)
                # Change directory
                local target="${line#__CD__:}"
                if [ -d "$target" ]; then
                    cd "$target"
                    echo "Changed to: $target"
                else
                    echo "Directory not found: $target" >&2
                fi
                ;;
            __EXEC__:*)
                # Execute command
                local cmd="${line#__EXEC__:}"
                echo "Launching: $cmd"
                eval "$cmd"
                ;;
            *)
                # Regular output
                echo "$line"
                ;;
        esac
    done <<< "$output"

    return $exit_code
}

# Alias for convenience
alias claude-worktree='cw'
`
