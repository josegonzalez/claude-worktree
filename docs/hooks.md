# Hooks

Hooks are commands that run automatically after creating a new worktree. They're useful for setting up the development environment.

## How Hooks Work

When you run `cw new <branch>`, after the worktree is created:

1. Each hook is evaluated in order
2. If `if_exists` is specified, the hook only runs if that file exists
3. The hook's `run` command is executed in the worktree directory
4. If `optional: true`, hook failures are logged but don't stop execution

## Configuration

Hooks are defined in your config file:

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

## Hook Properties

| Property    | Required   | Description                                             |
|------------ | ---------- | ------------------------------------------------------- |
| `name`      |  Yes       | A friendly name for the hook (displayed in output)      |
| `run`       |  Yes       | The command to execute                                  |
| `if_exists` |  No        | File that must exist for the hook to run                |
| `optional`  |  No        | If true, failures don't stop execution (default: false) |

## Examples

### Node.js Setup

```yaml
hooks:
  global:
    - name: npm-install
      if_exists: package.json
      run: npm install

    - name: npm-build
      if_exists: package.json
      run: npm run build
      optional: true
```

### Python Setup

```yaml
hooks:
  global:
    - name: virtualenv
      if_exists: requirements.txt
      run: python -m venv .venv && .venv/bin/pip install -r requirements.txt

    - name: poetry
      if_exists: pyproject.toml
      run: poetry install
```

### Go Setup

```yaml
hooks:
  global:
    - name: go-deps
      if_exists: go.mod
      run: go mod download

    - name: go-generate
      if_exists: go.mod
      run: go generate ./...
      optional: true
```

### Git Submodules

```yaml
hooks:
  global:
    - name: submodules
      if_exists: .gitmodules
      run: git submodule update --init --recursive
```

### Docker

```yaml
hooks:
  global:
    - name: docker-build
      if_exists: Dockerfile
      run: docker-compose build
      optional: true
```

## Skipping Hooks

To skip hooks when creating a worktree:

```bash
cw new feature/quick-fix --no-hooks
```

## Project-Level Hooks

You can define project-specific hooks in `.claude-worktree.yaml`:

```yaml
# .claude-worktree.yaml
hooks:
  global:
    - name: project-setup
      run: ./scripts/setup.sh
```

Project hooks are appended to global hooks and run after them.

## Troubleshooting

### Hook failed

If a hook fails:

- Check the error message in the output
- If the hook is optional, execution continues
- If not optional, worktree creation stops

### Hook not running

Check if:

- The `if_exists` file actually exists in your repository
- The hook is properly defined in your config
- You haven't used `--no-hooks`

### Debugging hooks

Run with verbose output to see hook execution:

```bash
cw new feature/test
```

Output shows:

- `→ Running hook: command` - Hook is executing
- `✓ hook completed` - Hook succeeded
- `⊘ Skipping hook (file not found)` - Hook skipped due to if_exists
- `⚠ hook failed (optional)` - Optional hook failed
- `✗ hook failed` - Required hook failed
