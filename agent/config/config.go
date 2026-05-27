// Package config provides configuration loading for the macOS agent daemon.
// All configuration values are sourced from environment variables with sensible defaults.
package config

import (
	"fmt"
	"os"
	"path/filepath"
)

// Config holds all configuration for the agent daemon.
type Config struct {
	// APIKey is the shared secret used to authenticate incoming requests.
	APIKey string

	// Port is the TCP port the server listens on.
	Port string

	// WorkspaceDir is the base directory where git workspaces are stored.
	WorkspaceDir string

	// TLSCert is the path to the TLS certificate file for HTTPS.
	TLSCert string

	// TLSKey is the path to the TLS private key file for HTTPS.
	TLSKey string
}

// Load reads configuration from environment variables.
// It returns an error if required values are missing.
func Load() (*Config, error) {
	apiKey := os.Getenv("AGENT_API_KEY")
	if apiKey == "" {
		return nil, fmt.Errorf("AGENT_API_KEY environment variable is required")
	}

	port := os.Getenv("AGENT_PORT")
	if port == "" {
		port = "8443"
	}

	workspaceDir := os.Getenv("AGENT_WORKSPACE_DIR")
	if workspaceDir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, fmt.Errorf("unable to determine home directory: %w", err)
		}
		workspaceDir = filepath.Join(home, "kiro-workspaces")
	}

	tlsCert := os.Getenv("AGENT_TLS_CERT")
	tlsKey := os.Getenv("AGENT_TLS_KEY")

	return &Config{
		APIKey:       apiKey,
		Port:         port,
		WorkspaceDir: workspaceDir,
		TLSCert:      tlsCert,
		TLSKey:       tlsKey,
	}, nil
}

// TLSConfigured returns true if both TLS cert and key paths are set.
func (c *Config) TLSConfigured() bool {
	return c.TLSCert != "" && c.TLSKey != ""
}
