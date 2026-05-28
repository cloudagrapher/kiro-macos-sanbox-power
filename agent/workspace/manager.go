// Package workspace provides git workspace management for the agent daemon.
// It handles cloning repositories, pulling updates, cleaning workspaces,
// and listing available workspace directories.
package workspace

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Manager handles workspace lifecycle operations.
type Manager struct {
	// BaseDir is the root directory where all workspaces are stored.
	BaseDir string
}

// NewManager creates a new workspace manager and ensures the base directory exists.
func NewManager(baseDir string) (*Manager, error) {
	if err := os.MkdirAll(baseDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create workspace base directory: %w", err)
	}
	return &Manager{BaseDir: baseDir}, nil
}

// Setup clones a repository into the workspace directory.
// The workspace name is derived from the sanitized repo URL.
func (m *Manager) Setup(repoURL, branch string) (string, error) {
	name := SanitizeName(repoURL)
	wsPath := filepath.Join(m.BaseDir, name)

	if _, err := os.Stat(wsPath); err == nil {
		return name, fmt.Errorf("workspace %q already exists", name)
	}

	args := []string{"clone"}
	if branch != "" {
		args = append(args, "-b", branch)
	}
	args = append(args, repoURL, wsPath)

	cmd := exec.Command("git", args...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("git clone failed: %s: %w", string(output), err)
	}

	return name, nil
}

// Sync performs a git pull in the specified workspace.
func (m *Manager) Sync(workspace string) error {
	wsPath := filepath.Join(m.BaseDir, workspace)
	if _, err := os.Stat(wsPath); os.IsNotExist(err) {
		return fmt.Errorf("workspace %q does not exist", workspace)
	}

	cmd := exec.Command("git", "pull")
	cmd.Dir = wsPath
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("git pull failed: %s: %w", string(output), err)
	}

	return nil
}

// Clean removes a workspace directory entirely.
func (m *Manager) Clean(workspace string) error {
	wsPath := filepath.Join(m.BaseDir, workspace)
	if _, err := os.Stat(wsPath); os.IsNotExist(err) {
		return fmt.Errorf("workspace %q does not exist", workspace)
	}

	if err := os.RemoveAll(wsPath); err != nil {
		return fmt.Errorf("failed to remove workspace: %w", err)
	}

	return nil
}

// List returns the names of all workspace directories.
func (m *Manager) List() ([]string, error) {
	entries, err := os.ReadDir(m.BaseDir)
	if err != nil {
		return nil, fmt.Errorf("failed to list workspaces: %w", err)
	}

	var workspaces []string
	for _, entry := range entries {
		if entry.IsDir() {
			workspaces = append(workspaces, entry.Name())
		}
	}

	return workspaces, nil
}

// WorkspacePath resolves the full filesystem path for a workspace.
func (m *Manager) WorkspacePath(workspace string) (string, error) {
	wsPath := filepath.Join(m.BaseDir, workspace)
	if _, err := os.Stat(wsPath); os.IsNotExist(err) {
		return "", fmt.Errorf("workspace %q does not exist", workspace)
	}
	return wsPath, nil
}

// SanitizeName converts a repository URL to a safe directory name.
// For example, "https://github.com/user/repo.git" becomes "user-repo".
func SanitizeName(repoURL string) string {
	name := repoURL

	// Remove scheme (https://, http://, etc.)
	if idx := strings.Index(name, "://"); idx != -1 {
		name = name[idx+3:]
	}

	// Handle SSH-style URLs (git@github.com:user/repo.git)
	if atIdx := strings.Index(name, "@"); atIdx != -1 {
		name = name[atIdx+1:]
		// Replace colon separator with slash
		name = strings.Replace(name, ":", "/", 1)
	}

	// Remove .git suffix
	name = strings.TrimSuffix(name, ".git")

	// Split into path components
	parts := strings.Split(name, "/")

	// Take the last two parts (owner/repo), skipping the host
	if len(parts) > 2 {
		parts = parts[len(parts)-2:]
	} else if len(parts) == 2 {
		// Already owner/repo
	} else if len(parts) == 1 {
		return parts[0]
	}

	// Join with dash and clean up
	name = strings.Join(parts, "-")

	// Replace any remaining unsafe characters
	name = strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			return r
		}
		return '-'
	}, name)

	// Remove leading/trailing dashes
	name = strings.Trim(name, "-")

	return name
}
