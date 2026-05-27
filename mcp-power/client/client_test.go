package client

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSwiftBuild(t *testing.T) {
	var receivedReq BuildRequest
	var receivedPath string
	var receivedAPIKey string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		receivedPath = r.URL.Path
		receivedAPIKey = r.Header.Get("X-API-Key")
		if err := json.NewDecoder(r.Body).Decode(&receivedReq); err != nil {
			t.Fatalf("failed to decode request body: %v", err)
		}
		resp := BuildResponse{
			Stdout:   "Build complete!",
			Stderr:   "",
			ExitCode: 0,
			Duration: "2s",
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	c := NewClient(server.URL, "test-key-123")
	resp, err := c.SwiftBuild("my-app", []string{"-c", "release"}, 300)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if receivedPath != "/api/v1/swift-build" {
		t.Errorf("expected path /api/v1/swift-build, got %s", receivedPath)
	}
	if receivedAPIKey != "test-key-123" {
		t.Errorf("expected API key test-key-123, got %s", receivedAPIKey)
	}
	if receivedReq.Workspace != "my-app" {
		t.Errorf("expected workspace my-app, got %s", receivedReq.Workspace)
	}
	if len(receivedReq.Args) != 2 || receivedReq.Args[0] != "-c" || receivedReq.Args[1] != "release" {
		t.Errorf("expected args [-c release], got %v", receivedReq.Args)
	}
	if receivedReq.Timeout != 300 {
		t.Errorf("expected timeout 300, got %d", receivedReq.Timeout)
	}
	if resp.Stdout != "Build complete!" {
		t.Errorf("expected stdout 'Build complete!', got %s", resp.Stdout)
	}
	if resp.ExitCode != 0 {
		t.Errorf("expected exit code 0, got %d", resp.ExitCode)
	}
}

func TestAPIKeyHeader(t *testing.T) {
	var receivedAPIKey string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		receivedAPIKey = r.Header.Get("X-API-Key")
		resp := HealthResponse{Status: "ok", Version: "1.0.0"}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	c := NewClient(server.URL, "secret-api-key")
	_, err := c.Health()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if receivedAPIKey != "secret-api-key" {
		t.Errorf("expected API key 'secret-api-key', got %s", receivedAPIKey)
	}
}

func TestErrorHandling(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		resp := ErrorResponse{Error: "invalid API key", Code: 401}
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	c := NewClient(server.URL, "bad-key")
	_, err := c.SwiftBuild("my-app", nil, 600)
	if err == nil {
		t.Fatal("expected error for 401 response, got nil")
	}

	expected := "agent error (status 401): invalid API key"
	if err.Error() != expected {
		t.Errorf("expected error %q, got %q", expected, err.Error())
	}
}

func TestSetupWorkspace(t *testing.T) {
	var receivedReq WorkspaceSetupRequest
	var receivedPath string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		receivedPath = r.URL.Path
		if err := json.NewDecoder(r.Body).Decode(&receivedReq); err != nil {
			t.Fatalf("failed to decode request body: %v", err)
		}
		resp := BuildResponse{
			Stdout:   "Cloned successfully",
			Stderr:   "",
			ExitCode: 0,
			Duration: "10s",
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	c := NewClient(server.URL, "test-key")
	resp, err := c.SetupWorkspace("https://github.com/user/repo.git", "develop")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if receivedPath != "/api/v1/workspace/setup" {
		t.Errorf("expected path /api/v1/workspace/setup, got %s", receivedPath)
	}
	if receivedReq.RepoURL != "https://github.com/user/repo.git" {
		t.Errorf("expected repo_url 'https://github.com/user/repo.git', got %s", receivedReq.RepoURL)
	}
	if receivedReq.Branch != "develop" {
		t.Errorf("expected branch 'develop', got %s", receivedReq.Branch)
	}
	if resp.Stdout != "Cloned successfully" {
		t.Errorf("expected stdout 'Cloned successfully', got %s", resp.Stdout)
	}
}
