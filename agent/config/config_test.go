package config

import (
	"os"
	"testing"
)

func TestLoadFromEnvVars(t *testing.T) {
	// Set required env vars
	os.Setenv("AGENT_API_KEY", "test-key-123")
	os.Setenv("AGENT_PORT", "9090")
	os.Setenv("AGENT_WORKSPACE_DIR", "/tmp/test-workspaces")
	defer func() {
		os.Unsetenv("AGENT_API_KEY")
		os.Unsetenv("AGENT_PORT")
		os.Unsetenv("AGENT_WORKSPACE_DIR")
	}()

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() failed: %v", err)
	}

	if cfg.APIKey != "test-key-123" {
		t.Errorf("expected APIKey 'test-key-123', got %q", cfg.APIKey)
	}

	if cfg.Port != "9090" {
		t.Errorf("expected Port '9090', got %q", cfg.Port)
	}

	if cfg.WorkspaceDir != "/tmp/test-workspaces" {
		t.Errorf("expected WorkspaceDir '/tmp/test-workspaces', got %q", cfg.WorkspaceDir)
	}
}

func TestLoadMissingAPIKey(t *testing.T) {
	os.Unsetenv("AGENT_API_KEY")

	_, err := Load()
	if err == nil {
		t.Fatal("expected error when AGENT_API_KEY is missing")
	}
}

func TestLoadDefaultValues(t *testing.T) {
	os.Setenv("AGENT_API_KEY", "test-key")
	os.Unsetenv("AGENT_PORT")
	os.Unsetenv("AGENT_WORKSPACE_DIR")
	defer os.Unsetenv("AGENT_API_KEY")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() failed: %v", err)
	}

	if cfg.Port != "8443" {
		t.Errorf("expected default Port '8443', got %q", cfg.Port)
	}

	if cfg.WorkspaceDir == "" {
		t.Error("expected non-empty default WorkspaceDir")
	}
}

func TestTLSConfigured(t *testing.T) {
	cfg := &Config{
		TLSCert: "/path/to/cert.pem",
		TLSKey:  "/path/to/key.pem",
	}

	if !cfg.TLSConfigured() {
		t.Error("expected TLSConfigured() to return true")
	}

	cfg.TLSCert = ""
	if cfg.TLSConfigured() {
		t.Error("expected TLSConfigured() to return false when cert is empty")
	}
}
