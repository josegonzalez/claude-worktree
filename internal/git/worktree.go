package git

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Worktree represents a git worktree
type Worktree struct {
	Path       string
	Branch     string
	Commit     string
	IsBare     bool
	IsMain     bool
	IsPrunable bool
}

// RepoInfo contains information about the git repository
type RepoInfo struct {
	// RootPath is the root of the main worktree (or the git dir for bare repos)
	RootPath string
	// GitDir is the .git directory
	GitDir string
	// RepoName is the name of the repository
	RepoName string
	// CurrentBranch is the current branch name
	CurrentBranch string
	// IsBare indicates if this is a bare repository
	IsBare bool
}

// GetRepoInfo returns information about the current git repository
func GetRepoInfo() (*RepoInfo, error) {
	// Get the root of the worktree or repository
	rootPath, err := runGit("rev-parse", "--show-toplevel")
	if err != nil {
		// Might be a bare repo
		gitDir, err := runGit("rev-parse", "--git-dir")
		if err != nil {
			return nil, fmt.Errorf("not a git repository")
		}

		absGitDir, err := filepath.Abs(gitDir)
		if err != nil {
			return nil, err
		}

		return &RepoInfo{
			RootPath: filepath.Dir(absGitDir),
			GitDir:   absGitDir,
			RepoName: filepath.Base(filepath.Dir(absGitDir)),
			IsBare:   true,
		}, nil
	}

	rootPath = strings.TrimSpace(rootPath)

	// Get the git directory
	gitDir, err := runGit("rev-parse", "--git-dir")
	if err != nil {
		return nil, err
	}
	gitDir = strings.TrimSpace(gitDir)

	// Make gitDir absolute
	if !filepath.IsAbs(gitDir) {
		gitDir = filepath.Join(rootPath, gitDir)
	}

	// Get current branch
	branch, _ := runGit("rev-parse", "--abbrev-ref", "HEAD")
	branch = strings.TrimSpace(branch)

	return &RepoInfo{
		RootPath:      rootPath,
		GitDir:        gitDir,
		RepoName:      filepath.Base(rootPath),
		CurrentBranch: branch,
		IsBare:        false,
	}, nil
}

// ListWorktrees returns all worktrees for the current repository
func ListWorktrees() ([]Worktree, error) {
	output, err := runGit("worktree", "list", "--porcelain")
	if err != nil {
		return nil, err
	}

	var worktrees []Worktree
	var current *Worktree

	scanner := bufio.NewScanner(strings.NewReader(output))
	for scanner.Scan() {
		line := scanner.Text()

		if strings.HasPrefix(line, "worktree ") {
			if current != nil {
				worktrees = append(worktrees, *current)
			}
			current = &Worktree{
				Path: strings.TrimPrefix(line, "worktree "),
			}
		} else if line == "bare" && current != nil {
			current.IsBare = true
		} else if strings.HasPrefix(line, "HEAD ") && current != nil {
			current.Commit = strings.TrimPrefix(line, "HEAD ")
		} else if strings.HasPrefix(line, "branch ") && current != nil {
			branch := strings.TrimPrefix(line, "branch ")
			// Remove refs/heads/ prefix
			current.Branch = strings.TrimPrefix(branch, "refs/heads/")
		} else if line == "prunable" && current != nil {
			current.IsPrunable = true
		}
	}

	if current != nil {
		worktrees = append(worktrees, *current)
	}

	// Mark the first worktree as main (the original checkout)
	if len(worktrees) > 0 {
		worktrees[0].IsMain = true
	}

	return worktrees, nil
}

// FindWorktree finds a worktree by branch name or path
func FindWorktree(branchOrPath string) (*Worktree, error) {
	worktrees, err := ListWorktrees()
	if err != nil {
		return nil, err
	}

	// Normalize path for comparison
	absPath, _ := filepath.Abs(branchOrPath)

	for _, wt := range worktrees {
		// Check by branch name
		if wt.Branch == branchOrPath {
			return &wt, nil
		}
		// Check by branch name with refs/heads prefix
		if wt.Branch == strings.TrimPrefix(branchOrPath, "refs/heads/") {
			return &wt, nil
		}
		// Check by path
		if wt.Path == branchOrPath || wt.Path == absPath {
			return &wt, nil
		}
		// Check by directory name
		if filepath.Base(wt.Path) == branchOrPath {
			return &wt, nil
		}
	}

	return nil, fmt.Errorf("worktree not found: %s", branchOrPath)
}

// CreateWorktree creates a new git worktree
func CreateWorktree(path, branch, base string) error {
	// Check if worktree already exists
	if _, err := os.Stat(path); err == nil {
		return fmt.Errorf("path already exists: %s", path)
	}

	// Check if branch exists
	branchExists := false
	if _, err := runGit("rev-parse", "--verify", branch); err == nil {
		branchExists = true
	}
	if _, err := runGit("rev-parse", "--verify", "refs/heads/"+branch); err == nil {
		branchExists = true
	}

	var args []string
	if branchExists {
		// Branch exists, just checkout
		args = []string{"worktree", "add", path, branch}
	} else {
		// Create new branch
		if base == "" {
			base = "HEAD"
		}
		args = []string{"worktree", "add", "-b", branch, path, base}
	}

	_, err := runGit(args...)
	return err
}

// RemoveWorktree removes a git worktree
func RemoveWorktree(path string, force bool) error {
	args := []string{"worktree", "remove", path}
	if force {
		args = append(args, "--force")
	}

	_, err := runGit(args...)
	return err
}

// PruneWorktrees removes stale worktree information
func PruneWorktrees() error {
	_, err := runGit("worktree", "prune")
	return err
}

// BranchExists checks if a branch exists
func BranchExists(branch string) bool {
	_, err := runGit("rev-parse", "--verify", "refs/heads/"+branch)
	return err == nil
}

// GetDefaultBranch returns the default branch name (main or master)
func GetDefaultBranch() string {
	// Try to get the remote HEAD
	output, err := runGit("symbolic-ref", "refs/remotes/origin/HEAD")
	if err == nil {
		branch := strings.TrimSpace(output)
		return strings.TrimPrefix(branch, "refs/remotes/origin/")
	}

	// Fall back to checking for main or master
	if BranchExists("main") {
		return "main"
	}
	if BranchExists("master") {
		return "master"
	}

	return "main"
}

// IsInsideWorktree returns true if we're inside a git worktree
func IsInsideWorktree() bool {
	output, err := runGit("rev-parse", "--is-inside-work-tree")
	return err == nil && strings.TrimSpace(output) == "true"
}

// runGit executes a git command and returns the output
func runGit(args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		errMsg := strings.TrimSpace(stderr.String())
		if errMsg == "" {
			errMsg = err.Error()
		}
		return "", fmt.Errorf("git %s: %s", strings.Join(args, " "), errMsg)
	}

	return stdout.String(), nil
}

// RunGitInDir executes a git command in a specific directory
func RunGitInDir(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		errMsg := strings.TrimSpace(stderr.String())
		if errMsg == "" {
			errMsg = err.Error()
		}
		return "", fmt.Errorf("git %s: %s", strings.Join(args, " "), errMsg)
	}

	return stdout.String(), nil
}
