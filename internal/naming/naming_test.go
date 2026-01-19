package naming

import (
	"testing"
)

func TestBranchToSlug(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"feature/auth", "feature-auth"},
		{"fix/bug-123", "fix-bug-123"},
		{"refs/heads/main", "main"},
		{"feature/user/profile", "feature-user-profile"},
		{"Feature/Auth", "feature-auth"},
		{"my-branch", "my-branch"},
		{"my_branch", "my_branch"},
		{"branch//double", "branch-double"},
		{"/leading/slash", "leading-slash"},
		{"trailing/slash/", "trailing-slash"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := BranchToSlug(tt.input)
			if result != tt.expected {
				t.Errorf("BranchToSlug(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestGeneratePath(t *testing.T) {
	tests := []struct {
		name      string
		pattern   string
		repoPath  string
		branch    string
		strategy  string
		subfolder string
		expected  string
	}{
		{
			name:      "sibling with default pattern",
			pattern:   "{repo}-{branch_slug}",
			repoPath:  "/home/user/myrepo",
			branch:    "feature/auth",
			strategy:  "sibling",
			subfolder: ".worktrees",
			expected:  "/home/user/myrepo-feature-auth",
		},
		{
			name:      "subfolder strategy",
			pattern:   "{repo}-{branch_slug}",
			repoPath:  "/home/user/myrepo",
			branch:    "feature/auth",
			strategy:  "subfolder",
			subfolder: ".worktrees",
			expected:  "/home/user/myrepo/.worktrees/myrepo-feature-auth",
		},
		{
			name:      "branch only pattern",
			pattern:   "{branch_slug}",
			repoPath:  "/home/user/myrepo",
			branch:    "fix/bug-123",
			strategy:  "sibling",
			subfolder: "",
			expected:  "/home/user/fix-bug-123",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := GeneratePath(tt.pattern, tt.repoPath, tt.branch, tt.strategy, tt.subfolder)
			if result != tt.expected {
				t.Errorf("GeneratePath() = %q, want %q", result, tt.expected)
			}
		})
	}
}

func TestSanitizeBranchName(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"  feature/auth  ", "feature/auth"},
		{"refs/heads/main", "main"},
		{"my-branch", "my-branch"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := SanitizeBranchName(tt.input)
			if result != tt.expected {
				t.Errorf("SanitizeBranchName(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestIsValidBranchName(t *testing.T) {
	tests := []struct {
		input    string
		expected bool
	}{
		{"feature/auth", true},
		{"my-branch", true},
		{"feature_branch", true},
		{"v1.0.0", true},
		{"", false},
		{".hidden", false},
		{"-leading-hyphen", false},
		{"double..dots", false},
		{"has space", false},
		{"has~tilde", false},
		{"has^caret", false},
		{"has:colon", false},
		{"branch.lock", false},
		{"@", false},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := IsValidBranchName(tt.input)
			if result != tt.expected {
				t.Errorf("IsValidBranchName(%q) = %v, want %v", tt.input, result, tt.expected)
			}
		})
	}
}
