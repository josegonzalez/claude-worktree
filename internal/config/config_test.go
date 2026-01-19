package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefault(t *testing.T) {
	cfg := Default()

	if cfg.Worktree.Strategy != "sibling" {
		t.Errorf("Default strategy = %q, want %q", cfg.Worktree.Strategy, "sibling")
	}

	if cfg.Worktree.SubfolderName != ".worktrees" {
		t.Errorf("Default subfolder = %q, want %q", cfg.Worktree.SubfolderName, ".worktrees")
	}

	if cfg.Worktree.NamingPattern != "{repo}-{branch_slug}" {
		t.Errorf("Default pattern = %q, want %q", cfg.Worktree.NamingPattern, "{repo}-{branch_slug}")
	}

	if !cfg.Claude.AutoLaunch {
		t.Error("Default auto_launch = false, want true")
	}

	if len(cfg.Hooks.Global) != 2 {
		t.Errorf("Default hooks count = %d, want %d", len(cfg.Hooks.Global), 2)
	}
}

func TestConfigGetSet(t *testing.T) {
	cfg := Default()

	// Test Get
	if cfg.Get("worktree.strategy") != "sibling" {
		t.Errorf("Get(worktree.strategy) = %v, want %v", cfg.Get("worktree.strategy"), "sibling")
	}

	// Test Set
	if !cfg.Set("worktree.strategy", "subfolder") {
		t.Error("Set(worktree.strategy, subfolder) returned false")
	}

	if cfg.Get("worktree.strategy") != "subfolder" {
		t.Errorf("After Set, Get(worktree.strategy) = %v, want %v", cfg.Get("worktree.strategy"), "subfolder")
	}

	// Test invalid strategy value
	if cfg.Set("worktree.strategy", "invalid") {
		t.Error("Set(worktree.strategy, invalid) should return false")
	}

	// Test invalid key
	if cfg.Set("invalid.key", "value") {
		t.Error("Set(invalid.key) should return false")
	}

	if cfg.Get("invalid.key") != nil {
		t.Error("Get(invalid.key) should return nil")
	}
}

func TestLoadSave(t *testing.T) {
	// Create a temp directory
	tempDir, err := os.MkdirTemp("", "claude-worktree-test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	configPath := filepath.Join(tempDir, "config.yaml")

	// Create and save a config
	cfg := Default()
	cfg.Worktree.Strategy = "subfolder"
	cfg.Claude.DefaultModel = "opus"

	if err := cfg.Save(configPath); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	// Load it back
	loaded, err := Load(configPath)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if loaded.Worktree.Strategy != "subfolder" {
		t.Errorf("Loaded strategy = %q, want %q", loaded.Worktree.Strategy, "subfolder")
	}

	if loaded.Claude.DefaultModel != "opus" {
		t.Errorf("Loaded model = %q, want %q", loaded.Claude.DefaultModel, "opus")
	}
}

func TestLoadNonexistent(t *testing.T) {
	cfg, err := Load("/nonexistent/path/config.yaml")
	if err != nil {
		t.Errorf("Load() error = %v, want nil (should return default)", err)
	}

	if cfg == nil {
		t.Fatal("Load() returned nil config")
	}

	// Should return default config
	if cfg.Worktree.Strategy != "sibling" {
		t.Errorf("Load nonexistent returned strategy = %q, want default %q", cfg.Worktree.Strategy, "sibling")
	}
}

func TestMerge(t *testing.T) {
	global := Default()

	project := &Config{
		Worktree: WorktreeConfig{
			Strategy: "subfolder",
		},
		Claude: ClaudeConfig{
			DefaultModel: "sonnet",
			AutoLaunch:   false,
		},
		Hooks: HooksConfig{
			Global: []Hook{
				{Name: "custom", Run: "echo custom"},
			},
		},
	}

	merged := global.Merge(project)

	// Project strategy should override
	if merged.Worktree.Strategy != "subfolder" {
		t.Errorf("Merged strategy = %q, want %q", merged.Worktree.Strategy, "subfolder")
	}

	// Global subfolder name should be preserved
	if merged.Worktree.SubfolderName != ".worktrees" {
		t.Errorf("Merged subfolder = %q, want %q", merged.Worktree.SubfolderName, ".worktrees")
	}

	// Project model should override
	if merged.Claude.DefaultModel != "sonnet" {
		t.Errorf("Merged model = %q, want %q", merged.Claude.DefaultModel, "sonnet")
	}

	// Project hooks should be appended
	if len(merged.Hooks.Global) != 3 { // 2 default + 1 project
		t.Errorf("Merged hooks count = %d, want %d", len(merged.Hooks.Global), 3)
	}
}

func TestValidKeys(t *testing.T) {
	keys := ValidKeys()

	expectedKeys := []string{
		"worktree.strategy",
		"worktree.subfolder_name",
		"worktree.naming_pattern",
		"claude.default_model",
		"claude.auto_launch",
	}

	if len(keys) != len(expectedKeys) {
		t.Errorf("ValidKeys() count = %d, want %d", len(keys), len(expectedKeys))
	}

	for _, expected := range expectedKeys {
		found := false
		for _, key := range keys {
			if key == expected {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("ValidKeys() missing %q", expected)
		}
	}
}
