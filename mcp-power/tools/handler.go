package tools

import (
	"fmt"

	"github.com/cloudagrapher/kiro-macos-sanbox-power/mcp-power/client"
)

// Handler dispatches MCP tool calls to the appropriate agent client method.
type Handler struct {
	client *client.AgentClient
}

// NewHandler creates a new Handler with the given agent client.
func NewHandler(c *client.AgentClient) *Handler {
	return &Handler{client: c}
}

// HandleToolCall dispatches a tool call to the appropriate agent method and returns
// formatted text content suitable for MCP responses.
func (h *Handler) HandleToolCall(toolName string, arguments map[string]interface{}) (string, error) {
	switch toolName {
	case "swift_build":
		return h.handleSwiftBuild(arguments)
	case "swift_test":
		return h.handleSwiftTest(arguments)
	case "xcodebuild":
		return h.handleXcodebuild(arguments)
	case "setup_workspace":
		return h.handleSetupWorkspace(arguments)
	case "sync_workspace":
		return h.handleSyncWorkspace(arguments)
	default:
		return "", fmt.Errorf("unknown tool: %s", toolName)
	}
}

func (h *Handler) handleSwiftBuild(args map[string]interface{}) (string, error) {
	workspace, err := requireString(args, "workspace")
	if err != nil {
		return "", err
	}
	buildArgs := getStringSlice(args, "args")
	timeout := getInt(args, "timeout", 600)

	resp, err := h.client.SwiftBuild(workspace, buildArgs, timeout)
	if err != nil {
		return "", fmt.Errorf("swift_build failed: %w", err)
	}
	return formatBuildResponse(resp), nil
}

func (h *Handler) handleSwiftTest(args map[string]interface{}) (string, error) {
	workspace, err := requireString(args, "workspace")
	if err != nil {
		return "", err
	}
	buildArgs := getStringSlice(args, "args")
	timeout := getInt(args, "timeout", 600)

	// If test_filter is provided, add it to args as --filter
	if filter, ok := args["test_filter"].(string); ok && filter != "" {
		buildArgs = append(buildArgs, "--filter", filter)
	}

	resp, err := h.client.SwiftTest(workspace, buildArgs, timeout)
	if err != nil {
		return "", fmt.Errorf("swift_test failed: %w", err)
	}
	return formatBuildResponse(resp), nil
}

func (h *Handler) handleXcodebuild(args map[string]interface{}) (string, error) {
	workspace, err := requireString(args, "workspace")
	if err != nil {
		return "", err
	}
	buildArgs := getStringSlice(args, "args")
	timeout := getInt(args, "timeout", 600)

	// If scheme is provided, add it to args
	if scheme, ok := args["scheme"].(string); ok && scheme != "" {
		buildArgs = append([]string{"-scheme", scheme}, buildArgs...)
	}

	resp, err := h.client.Xcodebuild(workspace, buildArgs, timeout)
	if err != nil {
		return "", fmt.Errorf("xcodebuild failed: %w", err)
	}
	return formatBuildResponse(resp), nil
}

func (h *Handler) handleSetupWorkspace(args map[string]interface{}) (string, error) {
	repoURL, err := requireString(args, "repo_url")
	if err != nil {
		return "", err
	}
	branch := getString(args, "branch", "main")

	resp, err := h.client.SetupWorkspace(repoURL, branch)
	if err != nil {
		return "", fmt.Errorf("setup_workspace failed: %w", err)
	}
	return formatBuildResponse(resp), nil
}

func (h *Handler) handleSyncWorkspace(args map[string]interface{}) (string, error) {
	workspace, err := requireString(args, "workspace")
	if err != nil {
		return "", err
	}

	resp, err := h.client.SyncWorkspace(workspace)
	if err != nil {
		return "", fmt.Errorf("sync_workspace failed: %w", err)
	}
	return formatBuildResponse(resp), nil
}

func formatBuildResponse(resp *client.BuildResponse) string {
	return fmt.Sprintf("Exit Code: %d\nDuration: %s\n\n--- STDOUT ---\n%s\n--- STDERR ---\n%s",
		resp.ExitCode, resp.Duration, resp.Stdout, resp.Stderr)
}

func requireString(args map[string]interface{}, key string) (string, error) {
	val, ok := args[key]
	if !ok {
		return "", fmt.Errorf("missing required parameter: %s", key)
	}
	s, ok := val.(string)
	if !ok {
		return "", fmt.Errorf("parameter %s must be a string", key)
	}
	return s, nil
}

func getString(args map[string]interface{}, key, defaultVal string) string {
	val, ok := args[key]
	if !ok {
		return defaultVal
	}
	s, ok := val.(string)
	if !ok {
		return defaultVal
	}
	return s
}

func getStringSlice(args map[string]interface{}, key string) []string {
	val, ok := args[key]
	if !ok {
		return nil
	}
	slice, ok := val.([]interface{})
	if !ok {
		return nil
	}
	result := make([]string, 0, len(slice))
	for _, v := range slice {
		if s, ok := v.(string); ok {
			result = append(result, s)
		}
	}
	return result
}

func getInt(args map[string]interface{}, key string, defaultVal int) int {
	val, ok := args[key]
	if !ok {
		return defaultVal
	}
	// JSON numbers are decoded as float64
	switch v := val.(type) {
	case float64:
		return int(v)
	case int:
		return v
	default:
		return defaultVal
	}
}
