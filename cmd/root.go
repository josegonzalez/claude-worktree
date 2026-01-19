package cmd

import (
	"fmt"
	"os"

	"github.com/fatih/color"
	"github.com/josegonzalez/claude-worktree/internal/config"
	"github.com/spf13/cobra"
)

var (
	// Version is set at build time
	Version = "dev"

	cfgFile string
	cfg     *config.Config
)

var rootCmd = &cobra.Command{
	Use:   "claude-worktree",
	Short: "Manage git worktrees for parallel Claude Code sessions",
	Long: `claude-worktree (cw) streamlines parallel Claude Code sessions by managing
git worktrees with automatic setup and session launching.

Create isolated worktrees for features, bugs, or experiments, each with its
own Claude session. Perfect for working on multiple changes simultaneously.`,
	SilenceUsage:  true,
	SilenceErrors: true,
}

// Execute runs the root command
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		color.Red("Error: %v", err)
		os.Exit(1)
	}
}

func init() {
	cobra.OnInitialize(initConfig)

	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is ~/.config/claude-worktree/config.yaml)")
}

func initConfig() {
	var err error
	cfg, err = config.Load(cfgFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Warning: could not load config: %v\n", err)
		cfg = config.Default()
	}
}

// GetConfig returns the current configuration
func GetConfig() *config.Config {
	return cfg
}
