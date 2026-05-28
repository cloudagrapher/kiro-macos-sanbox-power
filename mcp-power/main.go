// Package main implements the Kiro MCP Power server that exposes macOS build
// tools over the Model Context Protocol (JSON-RPC 2.0 over stdio).
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"log"
	"os"

	"github.com/cloudagrapher/kiro-macos-sanbox-power/mcp-power/client"
	"github.com/cloudagrapher/kiro-macos-sanbox-power/mcp-power/tools"
)

const (
	serverName     = "kiro-macos-sandbox"
	serverVersion  = "0.1.0"
	protocolVersion = "2024-11-05"
)

// jsonRPCRequest represents an incoming JSON-RPC 2.0 request.
type jsonRPCRequest struct {
	JSONRPC string           `json:"jsonrpc"`
	ID      *json.RawMessage `json:"id,omitempty"`
	Method  string           `json:"method"`
	Params  json.RawMessage  `json:"params,omitempty"`
}

// jsonRPCResponse represents an outgoing JSON-RPC 2.0 response.
type jsonRPCResponse struct {
	JSONRPC string      `json:"jsonrpc"`
	ID      *json.RawMessage `json:"id"`
	Result  interface{} `json:"result,omitempty"`
	Error   *rpcError   `json:"error,omitempty"`
}

// rpcError represents a JSON-RPC 2.0 error object.
type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// initializeResult is the response to the initialize method.
type initializeResult struct {
	ProtocolVersion string       `json:"protocolVersion"`
	Capabilities    capabilities `json:"capabilities"`
	ServerInfo      serverInfo   `json:"serverInfo"`
}

type capabilities struct {
	Tools *toolsCapability `json:"tools,omitempty"`
}

type toolsCapability struct{}

type serverInfo struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

// toolsListResult is the response to the tools/list method.
type toolsListResult struct {
	Tools []tools.Tool `json:"tools"`
}

// toolsCallParams are the parameters for the tools/call method.
type toolsCallParams struct {
	Name      string                 `json:"name"`
	Arguments map[string]interface{} `json:"arguments"`
}

// toolsCallResult is the response to the tools/call method.
type toolsCallResult struct {
	Content []contentBlock `json:"content"`
	IsError bool           `json:"isError,omitempty"`
}

// contentBlock is an MCP content block.
type contentBlock struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

func main() {
	agentURL := os.Getenv("AGENT_URL")
	if agentURL == "" {
		log.Fatal("AGENT_URL environment variable is required")
	}
	apiKey := os.Getenv("AGENT_API_KEY")
	if apiKey == "" {
		log.Fatal("AGENT_API_KEY environment variable is required")
	}

	agentClient := client.NewClient(agentURL, apiKey)
	handler := tools.NewHandler(agentClient)

	scanner := bufio.NewScanner(os.Stdin)
	// Increase scanner buffer for large messages
	scanner.Buffer(make([]byte, 0, 1024*1024), 1024*1024)

	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}

		var req jsonRPCRequest
		if err := json.Unmarshal(line, &req); err != nil {
			// Skip malformed messages
			continue
		}

		// Notifications have no ID - do not send a response
		if req.ID == nil {
			continue
		}

		resp := handleRequest(req, handler)
		respBytes, err := json.Marshal(resp)
		if err != nil {
			continue
		}
		fmt.Fprintf(os.Stdout, "%s\n", respBytes)
	}
}

func handleRequest(req jsonRPCRequest, handler *tools.Handler) jsonRPCResponse {
	switch req.Method {
	case "initialize":
		return jsonRPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: initializeResult{
				ProtocolVersion: protocolVersion,
				Capabilities:    capabilities{Tools: &toolsCapability{}},
				ServerInfo: serverInfo{
					Name:    serverName,
					Version: serverVersion,
				},
			},
		}

	case "tools/list":
		return jsonRPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: toolsListResult{
				Tools: tools.AllTools(),
			},
		}

	case "tools/call":
		var params toolsCallParams
		if err := json.Unmarshal(req.Params, &params); err != nil {
			return jsonRPCResponse{
				JSONRPC: "2.0",
				ID:      req.ID,
				Error: &rpcError{
					Code:    -32602,
					Message: "invalid params: " + err.Error(),
				},
			}
		}

		text, err := handler.HandleToolCall(params.Name, params.Arguments)
		if err != nil {
			return jsonRPCResponse{
				JSONRPC: "2.0",
				ID:      req.ID,
				Result: toolsCallResult{
					Content: []contentBlock{{Type: "text", Text: err.Error()}},
					IsError: true,
				},
			}
		}

		return jsonRPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: toolsCallResult{
				Content: []contentBlock{{Type: "text", Text: text}},
			},
		}

	default:
		return jsonRPCResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error: &rpcError{
				Code:    -32601,
				Message: "method not found: " + req.Method,
			},
		}
	}
}
