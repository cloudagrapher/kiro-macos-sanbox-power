// Package handlers provides HTTP request handlers for the agent daemon API.
package handlers

// BuildRequest is the JSON body for build command endpoints.
type BuildRequest struct {
	// Workspace is the name of the workspace to build in.
	Workspace string `json:"workspace"`

	// Args are additional arguments passed to the build command.
	Args []string `json:"args"`

	// Timeout is the maximum execution time in seconds. Zero uses the default.
	Timeout int `json:"timeout"`
}

// BuildResponse is the JSON response from build command endpoints.
type BuildResponse struct {
	// Stdout is the captured standard output from the command.
	Stdout string `json:"stdout"`

	// Stderr is the captured standard error from the command.
	Stderr string `json:"stderr"`

	// ExitCode is the process exit code (0 indicates success).
	ExitCode int `json:"exit_code"`

	// Duration is the human-readable execution time.
	Duration string `json:"duration"`
}

// WorkspaceSetupRequest is the JSON body for workspace setup.
type WorkspaceSetupRequest struct {
	// RepoURL is the git repository URL to clone.
	RepoURL string `json:"repo_url"`

	// Branch is the branch to check out (optional).
	Branch string `json:"branch"`
}

// WorkspaceSyncRequest is the JSON body for workspace sync.
type WorkspaceSyncRequest struct {
	// Workspace is the name of the workspace to sync.
	Workspace string `json:"workspace"`
}

// WorkspaceCleanRequest is the JSON body for workspace clean.
type WorkspaceCleanRequest struct {
	// Workspace is the name of the workspace to remove.
	Workspace string `json:"workspace"`
}

// WorkspaceListResponse is the JSON response for listing workspaces.
type WorkspaceListResponse struct {
	// Workspaces is the list of workspace directory names.
	Workspaces []string `json:"workspaces"`
}

// ErrorResponse is the standard JSON error response.
type ErrorResponse struct {
	// Error is the human-readable error message.
	Error string `json:"error"`

	// Code is the HTTP status code.
	Code int `json:"code"`
}

// HealthResponse is the JSON response from the health endpoint.
type HealthResponse struct {
	// Status indicates the server health (e.g., "ok").
	Status string `json:"status"`

	// Version is the server version string.
	Version string `json:"version"`
}
