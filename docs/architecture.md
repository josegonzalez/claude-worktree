# Architecture

This document describes the architecture of claude-worktree, a CLI tool for managing git worktrees with Claude Code integration.

## Overview

claude-worktree (`cw`) streamlines parallel Claude Code sessions by automating git worktree management. It creates isolated worktrees for features, bugs, or experiments, each with its own Claude session.

## Project Structure

```
claude-worktree/
├── main.go                  # Entry point
├── cmd/                     # CLI commands (Cobra)
│   ├── root.go              # Root command and config initialization
│   ├── new.go               # Create new worktree
│   ├── list.go              # List worktrees
│   ├── remove.go            # Remove worktree
│   ├── cd.go                # Change to worktree directory
│   ├── config.go            # Configuration management
│   ├── shell_init.go        # Shell integration script
│   └── version.go           # Version command
├── internal/
│   ├── config/              # Configuration management
│   │   ├── config.go        # Config types and loading
│   │   └── config_test.go   # Config tests
│   ├── git/                 # Git operations
│   │   └── worktree.go      # Worktree operations
│   ├── hooks/               # Post-creation hooks
│   │   └── runner.go        # Hook execution
│   └── naming/              # Path and name utilities
│       ├── naming.go        # Branch slug, path generation
│       └── naming_test.go   # Naming tests
└── docs/                    # Documentation
```

## Key Components

### Command Layer (`cmd/`)

The CLI is built with [Cobra](https://github.com/spf13/cobra). Each command is in its own file:

- **root.go**: Initializes configuration via `cobra.OnInitialize`, defines persistent flags
- **new.go**: Main workflow command - creates worktree, runs hooks, launches Claude
- **list.go**: Displays all worktrees in a table format
- **remove.go**: Removes worktrees with optional force and branch deletion
- **cd.go**: Outputs `__CD__` marker for shell integration
- **config.go**: Get/set configuration values
- **shell_init.go**: Outputs shell wrapper script for bash/zsh

### Config Package (`internal/config/`)

Manages hierarchical YAML configuration:

```go
type Config struct {
    Worktree WorktreeConfig  // Strategy, naming pattern, subfolder
    Claude   ClaudeConfig    // Default model, auto-launch
    Hooks    HooksConfig     // Global hooks array
}
```

**Configuration Hierarchy:**
1. Default values (hardcoded in `Default()`)
2. Global config (`~/.config/claude-worktree/config.yaml`)
3. Project config (`.claude-worktree.yaml` in repo root)

Project config merges with global config, with project values taking precedence.

### Git Package (`internal/git/`)

Wraps git commands for worktree operations:

- `GetRepoInfo()` - Gets repository root, git dir, current branch
- `ListWorktrees()` - Parses `git worktree list --porcelain`
- `FindWorktree()` - Finds worktree by branch name or path
- `CreateWorktree()` - Creates new worktree with optional new branch
- `RemoveWorktree()` - Removes worktree with optional force

Key structs:
```go
type Worktree struct {
    Path       string
    Branch     string
    Commit     string
    IsBare     bool
    IsMain     bool
    IsPrunable bool
}

type RepoInfo struct {
    RootPath      string
    GitDir        string
    RepoName      string
    CurrentBranch string
    IsBare        bool
}
```

### Hooks Package (`internal/hooks/`)

Executes post-creation hooks for worktree setup:

```go
type Runner struct {
    hooks   []config.Hook  // Hooks to run
    workdir string         // Directory to run in
}

type Result struct {
    Hook    config.Hook
    Skipped bool           // If condition file not found
    Error   error          // Non-nil if hook failed
}
```

Hooks support:
- **Conditional execution**: `if_exists` field checks for a file before running
- **Optional hooks**: `optional: true` allows failure without stopping
- **Command execution**: Runs via `sh -c` in the worktree directory

### Naming Package (`internal/naming/`)

Utilities for branch names and paths:

- `BranchToSlug()` - Converts `feature/auth` to `feature-auth`
- `GeneratePath()` - Applies naming pattern with `{repo}`, `{branch_slug}` placeholders
- `SanitizeBranchName()` - Cleans user input
- `IsValidBranchName()` - Validates git branch name rules

## Command Flow

Here's how `cw new feature/auth` flows through the system:

```
User runs: cw new feature/auth
                │
                ▼
┌─────────────────────────────────┐
│  1. Cobra parses command        │
│     (cmd/new.go - newCmd)       │
└─────────────────────────────────┘
                │
                ▼
┌─────────────────────────────────┐
│  2. Sanitize & validate branch  │
│     (naming.SanitizeBranchName) │
│     (naming.IsValidBranchName)  │
└─────────────────────────────────┘
                │
                ▼
┌─────────────────────────────────┐
│  3. Get repo info               │
│     (git.GetRepoInfo)           │
└─────────────────────────────────┘
                │
                ▼
┌─────────────────────────────────┐
│  4. Load & merge config         │
│     (config.Load + LoadProject) │
│     (config.Merge)              │
└─────────────────────────────────┘
                │
                ▼
┌─────────────────────────────────┐
│  5. Generate worktree path      │
│     (naming.GeneratePath)       │
└─────────────────────────────────┘
                │
                ▼
┌─────────────────────────────────┐
│  6. Create worktree             │
│     (git.CreateWorktree)        │
└─────────────────────────────────┘
                │
                ▼
┌─────────────────────────────────┐
│  7. Run hooks                   │
│     (hooks.NewRunner + Run)     │
└─────────────────────────────────┘
                │
                ▼
┌─────────────────────────────────┐
│  8. Output shell markers        │
│     __CD__:/path/to/worktree    │
│     __EXEC__:claude --model ... │
└─────────────────────────────────┘
                │
                ▼
┌─────────────────────────────────┐
│  9. Shell wrapper executes      │
│     cd /path/to/worktree        │
│     claude --model ...          │
└─────────────────────────────────┘
```

## Shell Integration

Because a subprocess cannot change the parent shell's directory, claude-worktree uses a marker-based system:

### The Problem
When you run a binary, it runs in a subprocess. That process can't modify the parent shell's state (like current directory).

### The Solution
1. User adds shell integration: `eval "$(claude-worktree shell-init zsh)"`
2. This creates a `cw` shell function that wraps the binary
3. The binary outputs special markers to stdout:
   - `__CD__:/path/to/dir` - Request directory change
   - `__EXEC__:command` - Request command execution
4. The shell function parses output, strips markers, and executes actions

### Shell Wrapper Flow
```
cw new feature/auth
        │
        ▼
┌─────────────────────────────────┐
│  cw() shell function            │
│  - Runs: claude-worktree new... │
│  - Captures all output          │
└─────────────────────────────────┘
        │
        ▼
┌─────────────────────────────────┐
│  Parse output line by line:     │
│  - __CD__:path → cd path        │
│  - __EXEC__:cmd → eval cmd      │
│  - other → echo to terminal     │
└─────────────────────────────────┘
```

## Data Structures

### Configuration (`config.Config`)
```yaml
worktree:
  strategy: sibling          # or "subfolder"
  subfolder_name: .worktrees # for subfolder strategy
  naming_pattern: "{repo}-{branch_slug}"

claude:
  default_model: ""          # e.g., "opus"
  auto_launch: true

hooks:
  global:
    - name: npm
      if_exists: package.json
      run: npm install
      optional: true
```

### Worktree (`git.Worktree`)
Represents a single git worktree with:
- Path on filesystem
- Associated branch
- Current commit SHA
- Flags for bare/main/prunable status

## Design Patterns

### Configuration Layering
Global config provides defaults, project config overrides specific values. This allows team-wide settings in `.claude-worktree.yaml` committed to repos.

### Command Pattern
Each Cobra command encapsulates its own logic. The `RunE` function returns errors that propagate to the root command for consistent error handling.

### Marker-Based IPC
Shell markers (`__CD__`, `__EXEC__`) provide a simple protocol between the Go binary and shell wrapper, avoiding complex IPC mechanisms.

### Conditional Hooks
Hooks with `if_exists` check for files before running, allowing generic hook configurations that adapt to project type (npm for JS, go mod for Go, etc.).
