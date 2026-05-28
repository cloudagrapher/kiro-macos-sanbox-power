package handlers

import (
	"net/http"
)

// Version is the current server version, set at build time or defaulting to dev.
var Version = "0.1.0"

// HealthHandler handles GET /api/v1/health requests.
// It returns the server status and version.
func HealthHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, HealthResponse{
			Status:  "ok",
			Version: Version,
		})
	}
}
