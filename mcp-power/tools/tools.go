// Package tools defines MCP tool definitions and dispatches tool calls to the agent client.
package tools

// Tool represents an MCP tool definition.
type Tool struct {
	Name        string      `json:"name"`
	Description string      `json:"description"`
	InputSchema InputSchema `json:"inputSchema"`
}

// InputSchema defines the JSON Schema for a tool's parameters.
type InputSchema struct {
	Type       string              `json:"type"`
	Properties map[string]Property `json:"properties"`
	Required   []string            `json:"required"`
}

// Property defines a single parameter in the tool's input schema.
type Property struct {
	Type        string   `json:"type"`
	Description string   `json:"description"`
	Items       *Items   `json:"items,omitempty"`
	Default     any      `json:"default,omitempty"`
	Enum        []string `json:"enum,omitempty"`
}

// Items defines the type of elements in an array property.
type Items struct {
	Type string `json:"type"`
}

// AllTools returns the list of all registered MCP tools.
func AllTools() []Tool {
	return []Tool{
		{
			Name:        "swift_build",
			Description: "Run swift build in a workspace. Returns stdout, stderr, and exit code.",
			InputSchema: InputSchema{
				Type: "object",
				Properties: map[string]Property{
					"workspace": {
						Type:        "string",
						Description: "Name of the workspace to build in.",
					},
					"args": {
						Type:        "array",
						Description: "Additional arguments passed to swift build.",
						Items:       &Items{Type: "string"},
					},
					"timeout": {
						Type:        "integer",
						Description: "Maximum execution time in seconds. Defaults to 600.",
					},
				},
				Required: []string{"workspace"},
			},
		},
		{
			Name:        "swift_test",
			Description: "Run swift test in a workspace. Returns stdout, stderr, and exit code.",
			InputSchema: InputSchema{
				Type: "object",
				Properties: map[string]Property{
					"workspace": {
						Type:        "string",
						Description: "Name of the workspace to test in.",
					},
					"args": {
						Type:        "array",
						Description: "Additional arguments passed to swift test.",
						Items:       &Items{Type: "string"},
					},
					"test_filter": {
						Type:        "string",
						Description: "Filter expression for selecting tests to run.",
					},
					"timeout": {
						Type:        "integer",
						Description: "Maximum execution time in seconds. Defaults to 600.",
					},
				},
				Required: []string{"workspace"},
			},
		},
		{
			Name:        "xcodebuild",
			Description: "Run xcodebuild in a workspace. Returns stdout, stderr, and exit code.",
			InputSchema: InputSchema{
				Type: "object",
				Properties: map[string]Property{
					"workspace": {
						Type:        "string",
						Description: "Name of the workspace to build in.",
					},
					"scheme": {
						Type:        "string",
						Description: "Xcode scheme to build.",
					},
					"args": {
						Type:        "array",
						Description: "Additional arguments passed to xcodebuild.",
						Items:       &Items{Type: "string"},
					},
					"timeout": {
						Type:        "integer",
						Description: "Maximum execution time in seconds. Defaults to 600.",
					},
				},
				Required: []string{"workspace"},
			},
		},
		{
			Name:        "setup_workspace",
			Description: "Clone a git repository into a new workspace.",
			InputSchema: InputSchema{
				Type: "object",
				Properties: map[string]Property{
					"repo_url": {
						Type:        "string",
						Description: "Git repository URL to clone.",
					},
					"branch": {
						Type:        "string",
						Description: "Branch to check out. Defaults to main.",
						Default:     "main",
					},
				},
				Required: []string{"repo_url"},
			},
		},
		{
			Name:        "sync_workspace",
			Description: "Pull the latest changes in an existing workspace.",
			InputSchema: InputSchema{
				Type: "object",
				Properties: map[string]Property{
					"workspace": {
						Type:        "string",
						Description: "Name of the workspace to sync.",
					},
				},
				Required: []string{"workspace"},
			},
		},
	}
}
