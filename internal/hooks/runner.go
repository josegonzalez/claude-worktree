package hooks

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/fatih/color"
	"github.com/josegonzalez/claude-worktree/internal/config"
)

// Runner executes hooks in a worktree directory
type Runner struct {
	hooks   []config.Hook
	workdir string
	stdout  io.Writer
	stderr  io.Writer
	verbose bool
}

// NewRunner creates a new hook runner
func NewRunner(hooks []config.Hook, workdir string) *Runner {
	return &Runner{
		hooks:   hooks,
		workdir: workdir,
		stdout:  os.Stdout,
		stderr:  os.Stderr,
		verbose: true,
	}
}

// SetOutput sets the output writers for the runner
func (r *Runner) SetOutput(stdout, stderr io.Writer) {
	r.stdout = stdout
	r.stderr = stderr
}

// SetVerbose sets whether to print hook status messages
func (r *Runner) SetVerbose(verbose bool) {
	r.verbose = verbose
}

// Result represents the result of running a hook
type Result struct {
	Hook    config.Hook
	Skipped bool
	Error   error
}

// Run executes all applicable hooks
func (r *Runner) Run() []Result {
	var results []Result

	for _, hook := range r.hooks {
		result := r.runHook(hook)
		results = append(results, result)
	}

	return results
}

// runHook executes a single hook
func (r *Runner) runHook(hook config.Hook) Result {
	result := Result{Hook: hook}

	// Check if condition file exists
	if hook.IfExists != "" {
		checkPath := filepath.Join(r.workdir, hook.IfExists)
		if _, err := os.Stat(checkPath); os.IsNotExist(err) {
			result.Skipped = true
			if r.verbose {
				color.Yellow("  ⊘ Skipping %s (%s not found)", hook.Name, hook.IfExists)
			}
			return result
		}
	}

	if r.verbose {
		color.Cyan("  → Running %s: %s", hook.Name, hook.Run)
	}

	// Execute the hook
	cmd := exec.Command("sh", "-c", hook.Run)
	cmd.Dir = r.workdir
	cmd.Stdout = r.stdout
	cmd.Stderr = r.stderr

	if err := cmd.Run(); err != nil {
		result.Error = fmt.Errorf("hook %s failed: %w", hook.Name, err)
		if hook.Optional {
			if r.verbose {
				color.Yellow("  ⚠ %s failed (optional): %v", hook.Name, err)
			}
			result.Error = nil // Don't treat optional hook failure as error
		} else if r.verbose {
			color.Red("  ✗ %s failed: %v", hook.Name, err)
		}
		return result
	}

	if r.verbose {
		color.Green("  ✓ %s completed", hook.Name)
	}
	return result
}

// HasErrors returns true if any non-optional hooks failed
func HasErrors(results []Result) bool {
	for _, r := range results {
		if r.Error != nil {
			return true
		}
	}
	return false
}

// GetErrors returns all errors from hook results
func GetErrors(results []Result) []error {
	var errors []error
	for _, r := range results {
		if r.Error != nil {
			errors = append(errors, r.Error)
		}
	}
	return errors
}
