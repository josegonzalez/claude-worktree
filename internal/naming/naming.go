package naming

import (
	"path/filepath"
	"regexp"
	"strings"
)

// BranchToSlug converts a branch name to a filesystem-safe slug
// Examples:
//   - "feature/auth" -> "feature-auth"
//   - "fix/bug-123" -> "fix-bug-123"
//   - "refs/heads/main" -> "main"
func BranchToSlug(branch string) string {
	// Remove refs/heads/ prefix
	branch = strings.TrimPrefix(branch, "refs/heads/")

	// Replace slashes and other unsafe characters with hyphens
	slug := regexp.MustCompile(`[/\\:*?"<>|]+`).ReplaceAllString(branch, "-")

	// Replace multiple hyphens with single hyphen
	slug = regexp.MustCompile(`-+`).ReplaceAllString(slug, "-")

	// Remove leading/trailing hyphens
	slug = strings.Trim(slug, "-")

	// Convert to lowercase for consistency
	slug = strings.ToLower(slug)

	return slug
}

// GeneratePath generates a worktree path based on the naming pattern
// Pattern placeholders:
//   - {repo} - repository name
//   - {branch} - full branch name (with slashes replaced)
//   - {branch_slug} - branch name converted to slug
func GeneratePath(pattern, repoPath, branch, strategy, subfolder string) string {
	repoName := filepath.Base(repoPath)
	branchSlug := BranchToSlug(branch)

	// Build the name from pattern
	name := pattern
	name = strings.ReplaceAll(name, "{repo}", repoName)
	name = strings.ReplaceAll(name, "{branch}", branchSlug) // Use slug for {branch} too for safety
	name = strings.ReplaceAll(name, "{branch_slug}", branchSlug)

	// Determine base directory based on strategy
	var basePath string
	switch strategy {
	case "subfolder":
		basePath = filepath.Join(repoPath, subfolder)
	case "sibling":
		fallthrough
	default:
		basePath = filepath.Dir(repoPath)
	}

	return filepath.Join(basePath, name)
}

// SanitizeBranchName cleans up a branch name input
func SanitizeBranchName(input string) string {
	// Trim whitespace
	input = strings.TrimSpace(input)

	// Remove refs/heads/ prefix if present
	input = strings.TrimPrefix(input, "refs/heads/")

	return input
}

// IsValidBranchName checks if a string is a valid git branch name
func IsValidBranchName(name string) bool {
	if name == "" {
		return false
	}

	// Check for invalid patterns
	invalidPatterns := []string{
		"..",      // Double dots
		"~",       // Tilde
		"^",       // Caret
		":",       // Colon
		"\\",      // Backslash
		"@{",      // At-brace
		" ",       // Space
		"?",       // Question mark
		"*",       // Asterisk
		"[",       // Opening bracket
		".lock",   // .lock suffix
	}

	for _, pattern := range invalidPatterns {
		if strings.Contains(name, pattern) {
			return false
		}
	}

	// Can't start with a dot or hyphen
	if strings.HasPrefix(name, ".") || strings.HasPrefix(name, "-") {
		return false
	}

	// Can't end with a dot
	if strings.HasSuffix(name, ".") {
		return false
	}

	// Can't be just @ (but @something is ok)
	if name == "@" {
		return false
	}

	return true
}

// ExtractBranchFromPath attempts to extract the branch name from a worktree path
func ExtractBranchFromPath(path, repoName, pattern string) string {
	dirName := filepath.Base(path)

	// Try to reverse the pattern
	// For "{repo}-{branch_slug}", we'd expect "repo-branch-name"
	prefix := strings.ReplaceAll(pattern, "{branch_slug}", "")
	prefix = strings.ReplaceAll(prefix, "{branch}", "")
	prefix = strings.ReplaceAll(prefix, "{repo}", repoName)

	// Remove the prefix to get the branch slug
	if strings.HasPrefix(dirName, prefix) {
		return strings.TrimPrefix(dirName, prefix)
	}

	return dirName
}
