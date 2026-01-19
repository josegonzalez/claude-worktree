# claude-worktree

A CLI tool for managing git worktrees with Claude Code integration. Create isolated worktrees for features, bugs, or experiments, each with its own Claude session.

## Installation

```bash
go install github.com/josegonzalez/claude-worktree@latest
```

Or build from source:

```bash
git clone https://github.com/josegonzalez/claude-worktree.git
cd claude-worktree
make build
```

## Quick Start

1. Set up shell integration:

```bash
# Add to ~/.bashrc or ~/.zshrc
eval "$(claude-worktree shell-init bash)"  # or zsh
```

1. Create a new worktree and start coding:

```bash
cw new feature/auth
```

This will:

- Create a new git worktree for the `feature/auth` branch
- Run setup hooks (npm install, go mod download, etc.)
- Change to the worktree directory
- Launch Claude Code

## Commands

```text
cw new <branch>           Create worktree + run hooks + cd + launch claude
cw list                   List all worktrees
cw remove <branch|path>   Remove worktree
cw cd <branch|path>       Change to worktree directory
cw config show            Show configuration
cw config set <key> <val> Set configuration value
cw config init            Initialize config file
cw shell-init [shell]     Output shell integration script
cw version                Print version
```

### Examples

```bash
# Create a worktree for a new feature
cw new feature/user-auth

# Create with an initial prompt for Claude
cw new fix/bug-123 --prompt "Fix the login validation bug"

# Create without launching Claude
cw new experiment --no-claude

# Create without running setup hooks
cw new quick-fix --no-hooks

# Preview what would happen (dry run)
cw new feature/test --dry-run

# Create from a specific base branch
cw new feature/new --base develop

# List all worktrees
cw list

# Switch to a worktree
cw cd feature/auth

# Remove a worktree
cw remove feature/auth

# Force remove (even with uncommitted changes)
cw remove feature/old -f
```

## Configuration

Configuration is stored in `~/.config/claude-worktree/config.yaml`:

```yaml
worktree:
  strategy: sibling          # or "subfolder"
  subfolder_name: .worktrees
  naming_pattern: "{repo}-{branch_slug}"

claude:
  default_model: ""
  auto_launch: true

hooks:
  global:
    - name: npm
      if_exists: package.json
      run: npm install
      optional: true
    - name: go
      if_exists: go.mod
      run: go mod download
      optional: true
```

Project-level overrides can be placed in `.claude-worktree.yaml` in your repository root.

## Documentation

- [Configuration](docs/configuration.md) - Detailed configuration options
- [Shell Integration](docs/shell-integration.md) - Shell setup guide
- [Hooks](docs/hooks.md) - Hook system documentation

## License

MIT
