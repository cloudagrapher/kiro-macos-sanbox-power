package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/cloudagrapher/kiro-macos-sanbox-power/agent/executor"
	"github.com/cloudagrapher/kiro-macos-sanbox-power/agent/workspace"
)

// SwiftBuildHandler handles POST /api/v1/swift-build requests.
// It executes "swift build" with optional arguments in the specified workspace.
func SwiftBuildHandler(mgr *workspace.Manager) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req BuildRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, "invalid request body: "+err.Error(), http.StatusBadRequest)
			return
		}

		wsPath, err := mgr.WorkspacePath(req.Workspace)
		if err != nil {
			writeError(w, err.Error(), http.StatusNotFound)
			return
		}

		args := append([]string{"build"}, req.Args...)
		timeout := time.Duration(req.Timeout) * time.Second

		result, err := executor.Run(context.Background(), wsPath, timeout, "swift", args...)
		if err != nil {
			writeError(w, "execution error: "+err.Error(), http.StatusInternalServerError)
			return
		}

		writeJSON(w, http.StatusOK, BuildResponse{
			Stdout:   result.Stdout,
			Stderr:   result.Stderr,
			ExitCode: result.ExitCode,
			Duration: result.Duration.String(),
		})
	}
}

// SwiftTestHandler handles POST /api/v1/swift-test requests.
// It executes "swift test" with optional arguments in the specified workspace.
func SwiftTestHandler(mgr *workspace.Manager) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req BuildRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, "invalid request body: "+err.Error(), http.StatusBadRequest)
			return
		}

		wsPath, err := mgr.WorkspacePath(req.Workspace)
		if err != nil {
			writeError(w, err.Error(), http.StatusNotFound)
			return
		}

		args := append([]string{"test"}, req.Args...)
		timeout := time.Duration(req.Timeout) * time.Second

		result, err := executor.Run(context.Background(), wsPath, timeout, "swift", args...)
		if err != nil {
			writeError(w, "execution error: "+err.Error(), http.StatusInternalServerError)
			return
		}

		writeJSON(w, http.StatusOK, BuildResponse{
			Stdout:   result.Stdout,
			Stderr:   result.Stderr,
			ExitCode: result.ExitCode,
			Duration: result.Duration.String(),
		})
	}
}

// XcodebuildHandler handles POST /api/v1/xcodebuild requests.
// It executes "xcodebuild" with optional arguments in the specified workspace.
func XcodebuildHandler(mgr *workspace.Manager) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req BuildRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, "invalid request body: "+err.Error(), http.StatusBadRequest)
			return
		}

		wsPath, err := mgr.WorkspacePath(req.Workspace)
		if err != nil {
			writeError(w, err.Error(), http.StatusNotFound)
			return
		}

		timeout := time.Duration(req.Timeout) * time.Second

		result, err := executor.Run(context.Background(), wsPath, timeout, "xcodebuild", req.Args...)
		if err != nil {
			writeError(w, "execution error: "+err.Error(), http.StatusInternalServerError)
			return
		}

		writeJSON(w, http.StatusOK, BuildResponse{
			Stdout:   result.Stdout,
			Stderr:   result.Stderr,
			ExitCode: result.ExitCode,
			Duration: result.Duration.String(),
		})
	}
}

// writeError writes a JSON error response.
func writeError(w http.ResponseWriter, message string, code int) {
	writeJSON(w, code, ErrorResponse{
		Error: message,
		Code:  code,
	})
}

// writeJSON writes a JSON response with the given status code.
func writeJSON(w http.ResponseWriter, code int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}
