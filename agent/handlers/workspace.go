package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/cloudagrapher/kiro-macos-sanbox-power/agent/workspace"
)

// SetupHandler handles POST /api/v1/workspace/setup requests.
// It clones a repository into a new workspace directory.
func SetupHandler(mgr *workspace.Manager) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req WorkspaceSetupRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, "invalid request body: "+err.Error(), http.StatusBadRequest)
			return
		}

		if req.RepoURL == "" {
			writeError(w, "repo_url is required", http.StatusBadRequest)
			return
		}

		name, err := mgr.Setup(req.RepoURL, req.Branch)
		if err != nil {
			writeError(w, err.Error(), http.StatusInternalServerError)
			return
		}

		writeJSON(w, http.StatusOK, map[string]string{
			"workspace": name,
			"status":    "created",
		})
	}
}

// SyncHandler handles POST /api/v1/workspace/sync requests.
// It performs a git pull in the specified workspace.
func SyncHandler(mgr *workspace.Manager) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req WorkspaceSyncRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, "invalid request body: "+err.Error(), http.StatusBadRequest)
			return
		}

		if req.Workspace == "" {
			writeError(w, "workspace is required", http.StatusBadRequest)
			return
		}

		if err := mgr.Sync(req.Workspace); err != nil {
			writeError(w, err.Error(), http.StatusInternalServerError)
			return
		}

		writeJSON(w, http.StatusOK, map[string]string{
			"workspace": req.Workspace,
			"status":    "synced",
		})
	}
}

// CleanHandler handles POST /api/v1/workspace/clean requests.
// It removes a workspace directory.
func CleanHandler(mgr *workspace.Manager) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req WorkspaceCleanRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, "invalid request body: "+err.Error(), http.StatusBadRequest)
			return
		}

		if req.Workspace == "" {
			writeError(w, "workspace is required", http.StatusBadRequest)
			return
		}

		if err := mgr.Clean(req.Workspace); err != nil {
			writeError(w, err.Error(), http.StatusInternalServerError)
			return
		}

		writeJSON(w, http.StatusOK, map[string]string{
			"workspace": req.Workspace,
			"status":    "cleaned",
		})
	}
}

// ListHandler handles GET /api/v1/workspace/list requests.
// It returns a list of all workspace directories.
func ListHandler(mgr *workspace.Manager) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		workspaces, err := mgr.List()
		if err != nil {
			writeError(w, err.Error(), http.StatusInternalServerError)
			return
		}

		if workspaces == nil {
			workspaces = []string{}
		}

		writeJSON(w, http.StatusOK, WorkspaceListResponse{
			Workspaces: workspaces,
		})
	}
}
