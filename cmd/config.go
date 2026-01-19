package cmd

import (
	"fmt"

	"github.com/fatih/color"
	"github.com/josegonzalez/claude-worktree/internal/config"
	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"
)

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Manage configuration",
	Long:  `View and modify claude-worktree configuration.`,
}

var configShowCmd = &cobra.Command{
	Use:   "show",
	Short: "Show current configuration",
	RunE:  runConfigShow,
}

var configSetCmd = &cobra.Command{
	Use:   "set <key> <value>",
	Short: "Set a configuration value",
	Long: `Set a configuration value.

Valid keys:
  worktree.strategy       - "sibling" or "subfolder"
  worktree.subfolder_name - subfolder name for subfolder strategy
  worktree.naming_pattern - pattern for worktree directory names
  claude.default_model    - default Claude model to use
  claude.auto_launch      - "true" or "false"

Examples:
  cw config set worktree.strategy subfolder
  cw config set claude.auto_launch false`,
	Args: cobra.ExactArgs(2),
	RunE: runConfigSet,
}

var configInitCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize configuration file",
	Long: `Create a default configuration file at ~/.config/claude-worktree/config.yaml
if one doesn't already exist.`,
	RunE: runConfigInit,
}

var configPathCmd = &cobra.Command{
	Use:   "path",
	Short: "Show configuration file path",
	RunE:  runConfigPath,
}

func init() {
	rootCmd.AddCommand(configCmd)
	configCmd.AddCommand(configShowCmd)
	configCmd.AddCommand(configSetCmd)
	configCmd.AddCommand(configInitCmd)
	configCmd.AddCommand(configPathCmd)
}

func runConfigShow(cmd *cobra.Command, args []string) error {
	cfg := GetConfig()

	data, err := yaml.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	fmt.Print(string(data))
	return nil
}

func runConfigSet(cmd *cobra.Command, args []string) error {
	key := args[0]
	value := args[1]

	cfg := GetConfig()
	if !cfg.Set(key, value) {
		return fmt.Errorf("invalid key or value: %s = %s\n\nValid keys: %v", key, value, config.ValidKeys())
	}

	cfgPath, err := config.ConfigPath()
	if err != nil {
		return fmt.Errorf("failed to get config path: %w", err)
	}

	if err := cfg.Save(cfgPath); err != nil {
		return fmt.Errorf("failed to save config: %w", err)
	}

	color.Green("✓ Set %s = %s", key, value)
	return nil
}

func runConfigInit(cmd *cobra.Command, args []string) error {
	cfgPath, err := config.ConfigPath()
	if err != nil {
		return fmt.Errorf("failed to get config path: %w", err)
	}

	// Check if config already exists
	if _, err := config.Load(cfgPath); err == nil {
		color.Yellow("Configuration file already exists at %s", cfgPath)
		return nil
	}

	// Create default config
	cfg := config.Default()
	if err := cfg.Save(cfgPath); err != nil {
		return fmt.Errorf("failed to save config: %w", err)
	}

	color.Green("✓ Created configuration file at %s", cfgPath)
	return nil
}

func runConfigPath(cmd *cobra.Command, args []string) error {
	cfgPath, err := config.ConfigPath()
	if err != nil {
		return fmt.Errorf("failed to get config path: %w", err)
	}

	fmt.Println(cfgPath)
	return nil
}
