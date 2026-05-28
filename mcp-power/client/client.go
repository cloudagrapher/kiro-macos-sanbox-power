package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// AgentClient communicates with the macOS agent daemon over HTTP.
type AgentClient struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
}

// NewClient creates a new AgentClient with the given base URL and API key.
func NewClient(baseURL, apiKey string) *AgentClient {
	return &AgentClient{
		baseURL: baseURL,
		apiKey:  apiKey,
		httpClient: &http.Client{
			Timeout: 15 * time.Minute,
		},
	}
}

// SwiftBuild executes a swift build command in the given workspace.
func (c *AgentClient) SwiftBuild(workspace string, args []string, timeout int) (*BuildResponse, error) {
	req := BuildRequest{
		Workspace: workspace,
		Args:      args,
		Timeout:   timeout,
	}
	var resp BuildResponse
	if err := c.post("/api/v1/swift-build", req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// SwiftTest executes a swift test command in the given workspace.
func (c *AgentClient) SwiftTest(workspace string, args []string, timeout int) (*BuildResponse, error) {
	req := BuildRequest{
		Workspace: workspace,
		Args:      args,
		Timeout:   timeout,
	}
	var resp BuildResponse
	if err := c.post("/api/v1/swift-test", req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Xcodebuild executes an xcodebuild command in the given workspace.
func (c *AgentClient) Xcodebuild(workspace string, args []string, timeout int) (*BuildResponse, error) {
	req := BuildRequest{
		Workspace: workspace,
		Args:      args,
		Timeout:   timeout,
	}
	var resp BuildResponse
	if err := c.post("/api/v1/xcodebuild", req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// SetupWorkspace clones a repository into a new workspace.
func (c *AgentClient) SetupWorkspace(repoURL, branch string) (*BuildResponse, error) {
	req := WorkspaceSetupRequest{
		RepoURL: repoURL,
		Branch:  branch,
	}
	var resp BuildResponse
	if err := c.post("/api/v1/workspace/setup", req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// SyncWorkspace pulls the latest changes in the given workspace.
func (c *AgentClient) SyncWorkspace(workspace string) (*BuildResponse, error) {
	req := WorkspaceSyncRequest{
		Workspace: workspace,
	}
	var resp BuildResponse
	if err := c.post("/api/v1/workspace/sync", req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// CleanWorkspace removes the given workspace.
func (c *AgentClient) CleanWorkspace(workspace string) (*BuildResponse, error) {
	req := WorkspaceCleanRequest{
		Workspace: workspace,
	}
	var resp BuildResponse
	if err := c.post("/api/v1/workspace/clean", req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// ListWorkspaces returns the list of available workspaces.
func (c *AgentClient) ListWorkspaces() (*WorkspaceListResponse, error) {
	var resp WorkspaceListResponse
	if err := c.get("/api/v1/workspace/list", &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// Health checks the agent daemon health status.
func (c *AgentClient) Health() (*HealthResponse, error) {
	var resp HealthResponse
	if err := c.get("/api/v1/health", &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *AgentClient) post(path string, body interface{}, result interface{}) error {
	data, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("marshal request: %w", err)
	}

	req, err := http.NewRequest(http.MethodPost, c.baseURL+path, bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-API-Key", c.apiKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("send request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		var errResp ErrorResponse
		if json.Unmarshal(respBody, &errResp) == nil && errResp.Error != "" {
			return fmt.Errorf("agent error (status %d): %s", resp.StatusCode, errResp.Error)
		}
		return fmt.Errorf("agent returned status %d: %s", resp.StatusCode, string(respBody))
	}

	if err := json.Unmarshal(respBody, result); err != nil {
		return fmt.Errorf("unmarshal response: %w", err)
	}
	return nil
}

func (c *AgentClient) get(path string, result interface{}) error {
	req, err := http.NewRequest(http.MethodGet, c.baseURL+path, nil)
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("X-API-Key", c.apiKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("send request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		var errResp ErrorResponse
		if json.Unmarshal(respBody, &errResp) == nil && errResp.Error != "" {
			return fmt.Errorf("agent error (status %d): %s", resp.StatusCode, errResp.Error)
		}
		return fmt.Errorf("agent returned status %d: %s", resp.StatusCode, string(respBody))
	}

	if err := json.Unmarshal(respBody, result); err != nil {
		return fmt.Errorf("unmarshal response: %w", err)
	}
	return nil
}
