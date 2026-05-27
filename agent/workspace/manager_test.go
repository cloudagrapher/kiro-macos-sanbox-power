package workspace

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSanitizeName(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"https://github.com/user/repo.git", "user-repo"},
		{"https://github.com/user/repo", "user-repo"},
		{"github.com/user/repo", "user-repo"},
		{"https://github.com/org/my-project.git", "org-my-project"},
		{"git@github.com:user/repo.git", "user-repo"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := SanitizeName(tt.input)
			if got != tt.expected {
				t.Errorf("SanitizeName(%q) = %q, want %q", tt.input, got, tt.expected)
			}
		})
	}
}

func TestNewManagerCreatesDirectory(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "test-workspaces")

	mgr, err := NewManager(dir)
	if err != nil {
		t.Fatalf("NewManager failed: %v", err)
	}

	if mgr.BaseDir != dir {
		t.Errorf("expected BaseDir %q, got %q", dir, mgr.BaseDir)
	}

	info, err := os.Stat(dir)
	if err != nil {
		t.Fatalf("directory was not created: %v", err)
	}

	if !info.IsDir() {
		t.Error("expected a directory")
	}
}

func TestListEmptyWorkspaces(t *testing.T) {
	dir := t.TempDir()

	mgr, err := NewManager(dir)
	if err != nil {
		t.Fatalf("NewManager failed: %v", err)
	}

	workspaces, err := mgr.List()
	if err != nil {
		t.Fatalf("List failed: %v", err)
	}

	if len(workspaces) != 0 {
		t.Errorf("expected empty list, got %v", workspaces)
	}
}

func TestWorkspacePathNotExist(t *testing.T) {
	dir := t.TempDir()

	mgr, err := NewManager(dir)
	if err != nil {
		t.Fatalf("NewManager failed: %v", err)
	}

	_, err = mgr.WorkspacePath("nonexistent")
	if err == nil {
		t.Error("expected error for nonexistent workspace")
	}
}
