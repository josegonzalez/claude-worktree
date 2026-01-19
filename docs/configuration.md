# Configuration

claude-worktree uses YAML configuration files for customization.

## Configuration File Locations

1. **Global config**: `~/.config/claude-worktree/config.yaml`
2. **Project config**: `.claude-worktree.yaml` in your repository root

Project-level configuration overrides global settings.

## Configuration Options

### Worktree Settings

```yaml
worktree:
  # Where to create worktrees relative to the main repo
  # Options: "sibling" (next to repo) or "subfolder" (inside repo)
  strategy: sibling

  # Subfolder name when using subfolder strategy
  subfolder_name: .worktrees

  # Pattern for worktree directory names
  # Available placeholders: {repo}, {branch}, {branch_slug}
  naming_pattern: "{repo}-{branch_slug}"
```

### Claude Settings

```yaml
claude:
  # Default model to use when launching Claude
  default_model: ""

  # Whether to automatically launch Claude after creating a worktree
  auto_launch: true
```

### Hooks

```yaml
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

## Managing Configuration

```bash
# Show current configuration
cw config show

# Set a value
cw config set worktree.strategy subfolder
cw config set claude.auto_launch false

# Initialize default config file
cw config init

# Show config file path
cw config path
```

## Example Configurations

### Node.js Project

```yaml
worktree:
  strategy: sibling
  naming_pattern: "{repo}-{branch_slug}"

hooks:
  global:
    - name: npm
      if_exists: package.json
      run: npm install
```

### Go Project

```yaml
worktree:
  strategy: sibling
  naming_pattern: "{branch_slug}"

hooks:
  global:
    - name: go-deps
      if_exists: go.mod
      run: go mod download

    - name: go-build
      if_exists: go.mod
      run: go build ./...
      optional: true
```

### Monorepo

```yaml
worktree:
  strategy: subfolder
  subfolder_name: .worktrees
  naming_pattern: "{branch_slug}"

hooks:
  global:
    - name: npm
      if_exists: package.json
      run: npm install

    - name: submodules
      if_exists: .gitmodules
      run: git submodule update --init
```
