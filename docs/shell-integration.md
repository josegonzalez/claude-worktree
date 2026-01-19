# Shell Integration

claude-worktree requires shell integration for commands that need to change the current directory or execute commands in your shell session.

## Setup

Add the following to your shell configuration file:

### Bash (`~/.bashrc`)

```bash
eval "$(claude-worktree shell-init bash)"
```

### Zsh (`~/.zshrc`)

```bash
eval "$(claude-worktree shell-init zsh)"
```

After adding this line, restart your shell or run `source ~/.bashrc` (or `~/.zshrc`).

## How It Works

The shell integration creates a wrapper function called `cw` that:

1. Runs the `claude-worktree` binary
2. Parses special output markers from the tool
3. Executes shell-specific actions (like `cd` or launching programs)

### Output Markers

The tool uses special markers to communicate actions:

- `__CD__:/path/to/dir` - Change to the specified directory
- `__EXEC__:command` - Execute a command in the shell

These markers are stripped from the output and converted to actual shell commands.

## Commands Using Shell Integration

- `cw new <branch>` - Changes to the new worktree directory and launches Claude
- `cw cd <branch>` - Changes to an existing worktree directory

## Without Shell Integration

If you don't set up shell integration:

- `cw new` will create worktrees but won't change directories
- `cw cd` won't work (it can only output the path)
- Claude won't auto-launch (you'll need to manually run it)

You can still use the tool by running it directly:

```bash
# Create a worktree (won't cd into it)
claude-worktree new feature/auth --no-claude

# Get the path and cd manually
cd $(claude-worktree new feature/test --no-claude --no-hooks 2>/dev/null | grep __CD__ | cut -d: -f2)
```

## Troubleshooting

### Shell integration not working

1. Make sure you've sourced your shell config: `source ~/.bashrc`
2. Verify the wrapper exists: `type cw`
3. Check if `claude-worktree` is in your PATH: `which claude-worktree`

### Commands not found

Make sure the binary is installed in a directory in your PATH:

```bash
# Install to GOPATH/bin
go install github.com/josegonzalez/claude-worktree@latest

# Or build and move manually
go build -o /usr/local/bin/claude-worktree .
```
