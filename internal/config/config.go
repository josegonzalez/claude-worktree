package config

import (
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// Config represents the application configuration
type Config struct {
	Worktree WorktreeConfig `yaml:"worktree"`
	Claude   ClaudeConfig   `yaml:"claude"`
	Hooks    HooksConfig    `yaml:"hooks"`
}

// WorktreeConfig contains worktree-related settings
type WorktreeConfig struct {
	// Strategy is either "sibling" or "subfolder"
	Strategy string `yaml:"strategy"`
	// SubfolderName is the name of the subfolder when using subfolder strategy
	SubfolderName string `yaml:"subfolder_name"`
	// NamingPattern is the pattern used for worktree directory names
	// Supports: {repo}, {branch}, {branch_slug}
	NamingPattern string `yaml:"naming_pattern"`
}

// ClaudeConfig contains Claude-related settings
type ClaudeConfig struct {
	// DefaultModel is the default model to use when launching Claude
	DefaultModel string `yaml:"default_model"`
	// AutoLaunch determines whether to automatically launch Claude after creating a worktree
	AutoLaunch bool `yaml:"auto_launch"`
}

// HooksConfig contains hook-related settings
type HooksConfig struct {
	// Global hooks that apply to all worktrees
	Global []Hook `yaml:"global"`
}

// Hook represents a single hook configuration
type Hook struct {
	// Name is a friendly name for the hook
	Name string `yaml:"name"`
	// IfExists specifies a file that must exist for the hook to run
	IfExists string `yaml:"if_exists"`
	// Run is the command to execute
	Run string `yaml:"run"`
	// Optional indicates whether hook failure should be ignored
	Optional bool `yaml:"optional"`
}

// Default returns a default configuration
func Default() *Config {
	return &Config{
		Worktree: WorktreeConfig{
			Strategy:      "sibling",
			SubfolderName: ".worktrees",
			NamingPattern: "{repo}-{branch_slug}",
		},
		Claude: ClaudeConfig{
			DefaultModel: "",
			AutoLaunch:   true,
		},
		Hooks: HooksConfig{
			Global: []Hook{
				{
					Name:     "npm",
					IfExists: "package.json",
					Run:      "npm install",
					Optional: true,
				},
				{
					Name:     "go",
					IfExists: "go.mod",
					Run:      "go mod download",
					Optional: true,
				},
			},
		},
	}
}

// ConfigDir returns the default configuration directory
func ConfigDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "claude-worktree"), nil
}

// ConfigPath returns the default configuration file path
func ConfigPath() (string, error) {
	dir, err := ConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "config.yaml"), nil
}

// Load loads configuration from the specified file, or the default location if empty
func Load(cfgFile string) (*Config, error) {
	if cfgFile == "" {
		var err error
		cfgFile, err = ConfigPath()
		if err != nil {
			return Default(), nil
		}
	}

	// Check if file exists
	if _, err := os.Stat(cfgFile); os.IsNotExist(err) {
		return Default(), nil
	}

	data, err := os.ReadFile(cfgFile)
	if err != nil {
		return nil, err
	}

	cfg := Default()
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, err
	}

	return cfg, nil
}

// LoadProject attempts to load project-level configuration (.claude-worktree.yaml)
func LoadProject(dir string) (*Config, error) {
	projectConfig := filepath.Join(dir, ".claude-worktree.yaml")
	if _, err := os.Stat(projectConfig); os.IsNotExist(err) {
		return nil, nil
	}

	data, err := os.ReadFile(projectConfig)
	if err != nil {
		return nil, err
	}

	cfg := &Config{}
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, err
	}

	return cfg, nil
}

// Merge merges a project config into the global config
// Project config values take precedence where specified
func (c *Config) Merge(project *Config) *Config {
	if project == nil {
		return c
	}

	merged := *c

	// Merge worktree settings
	if project.Worktree.Strategy != "" {
		merged.Worktree.Strategy = project.Worktree.Strategy
	}
	if project.Worktree.SubfolderName != "" {
		merged.Worktree.SubfolderName = project.Worktree.SubfolderName
	}
	if project.Worktree.NamingPattern != "" {
		merged.Worktree.NamingPattern = project.Worktree.NamingPattern
	}

	// Merge Claude settings
	if project.Claude.DefaultModel != "" {
		merged.Claude.DefaultModel = project.Claude.DefaultModel
	}
	// Note: AutoLaunch is a bool, so we always take the project value if project config exists
	merged.Claude.AutoLaunch = project.Claude.AutoLaunch

	// Append project hooks to global hooks
	merged.Hooks.Global = append(merged.Hooks.Global, project.Hooks.Global...)

	return &merged
}

// Save writes the configuration to the specified file
func (c *Config) Save(cfgFile string) error {
	if cfgFile == "" {
		var err error
		cfgFile, err = ConfigPath()
		if err != nil {
			return err
		}
	}

	// Ensure directory exists
	dir := filepath.Dir(cfgFile)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	data, err := yaml.Marshal(c)
	if err != nil {
		return err
	}

	return os.WriteFile(cfgFile, data, 0644)
}

// Get retrieves a configuration value by key path (e.g., "worktree.strategy")
func (c *Config) Get(key string) interface{} {
	switch key {
	case "worktree.strategy":
		return c.Worktree.Strategy
	case "worktree.subfolder_name":
		return c.Worktree.SubfolderName
	case "worktree.naming_pattern":
		return c.Worktree.NamingPattern
	case "claude.default_model":
		return c.Claude.DefaultModel
	case "claude.auto_launch":
		return c.Claude.AutoLaunch
	default:
		return nil
	}
}

// Set sets a configuration value by key path
func (c *Config) Set(key, value string) bool {
	switch key {
	case "worktree.strategy":
		if value == "sibling" || value == "subfolder" {
			c.Worktree.Strategy = value
			return true
		}
		return false
	case "worktree.subfolder_name":
		c.Worktree.SubfolderName = value
		return true
	case "worktree.naming_pattern":
		c.Worktree.NamingPattern = value
		return true
	case "claude.default_model":
		c.Claude.DefaultModel = value
		return true
	case "claude.auto_launch":
		c.Claude.AutoLaunch = value == "true"
		return true
	default:
		return false
	}
}

// ValidKeys returns a list of valid configuration keys
func ValidKeys() []string {
	return []string{
		"worktree.strategy",
		"worktree.subfolder_name",
		"worktree.naming_pattern",
		"claude.default_model",
		"claude.auto_launch",
	}
}
