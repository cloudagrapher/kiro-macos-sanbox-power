package tools

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/cloudagrapher/kiro-macos-sanbox-power/mcp-power/client"
)

func TestHandleSwiftBuild(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resp := client.BuildResponse{
			Stdout:   "Build succeeded",
			Stderr:   "warning: deprecated API",
			ExitCode: 0,
			Duration: "3s",
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	c := client.NewClient(server.URL, "key")
	h := NewHandler(c)

	result, err := h.HandleToolCall("swift_build", map[string]interface{}{
		"workspace": "my-app",
		"args":      []interface{}{"-c", "release"},
		"timeout":   float64(300),
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(result, "Exit Code: 0") {
		t.Errorf("expected result to contain 'Exit Code: 0', got: %s", result)
	}
	if !strings.Contains(result, "Build succeeded") {
		t.Errorf("expected result to contain 'Build succeeded', got: %s", result)
	}
	if !strings.Contains(result, "warning: deprecated API") {
		t.Errorf("expected result to contain stderr, got: %s", result)
	}
}

func TestHandleSetupWorkspace(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resp := client.BuildResponse{
			Stdout:   "Cloned repo",
			Stderr:   "",
			ExitCode: 0,
			Duration: "5s",
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	c := client.NewClient(server.URL, "key")
	h := NewHandler(c)

	result, err := h.HandleToolCall("setup_workspace", map[string]interface{}{
		"repo_url": "https://github.com/user/repo.git",
		"branch":   "main",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(result, "Exit Code: 0") {
		t.Errorf("expected result to contain 'Exit Code: 0', got: %s", result)
	}
	if !strings.Contains(result, "Cloned repo") {
		t.Errorf("expected result to contain 'Cloned repo', got: %s", result)
	}
}

func TestUnknownToolReturnsError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("should not have made a request for unknown tool")
	}))
	defer server.Close()

	c := client.NewClient(server.URL, "key")
	h := NewHandler(c)

	_, err := h.HandleToolCall("unknown_tool", map[string]interface{}{})
	if err == nil {
		t.Fatal("expected error for unknown tool, got nil")
	}

	if !strings.Contains(err.Error(), "unknown tool") {
		t.Errorf("expected error to mention 'unknown tool', got: %s", err.Error())
	}
}
