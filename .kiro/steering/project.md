# Project Conventions

## Go Coding Standards

- **Standard library preferred** - Avoid external dependencies unless they provide significant value. Both components currently use only the standard library.
- **Error wrapping** - Use `fmt.Errorf("context: %w", err)` to wrap errors with context. Never discard errors silently.
- **Package naming** - Short, lowercase, single-word package names. No underscores or mixedCaps.
- **Exported symbols** - All exported types, functions, and methods must have doc comments starting with the symbol name.
- **Struct tags** - Use `json:"snake_case"` for JSON serialization.

## Testing Requirements

- All packages must have test files (`_test.go`).
- Use table-driven tests for multiple cases.
- Use `testing.T.Helper()` in test helper functions.
- Tests must not depend on external services or network access.
- Use `net/http/httptest` for HTTP handler tests.
- Use `t.TempDir()` for tests that need filesystem access.

## API Design Guidelines

- **JSON API** - All request and response bodies use JSON with `Content-Type: application/json`.
- **HTTP methods** - POST for actions that change state, GET for read-only queries.
- **URL structure** - `/api/v1/<resource>` pattern with versioned prefix.
- **Error responses** - Return `{"error": "message", "code": <http_status>}` for all errors.
- **Status codes** - Use appropriate HTTP status codes: 200 (success), 400 (bad request), 401 (unauthorized), 404 (not found), 500 (internal error).
- **Timeouts** - All command execution must have configurable timeouts. Default to 10 minutes.

## Security Requirements

- **No hardcoded secrets** - API keys, credentials, and tokens must come from environment variables.
- **Authentication on all endpoints** - Every endpoint except health checks must require API key authentication.
- **Input validation** - Validate all request parameters before processing. Reject invalid requests with 400.
- **Path traversal prevention** - Workspace names must be sanitized. Never allow `..` or absolute paths in user-provided workspace names.
- **Timeout enforcement** - All subprocess execution must enforce timeouts to prevent resource exhaustion.

## Project Structure

- `agent/` - macOS daemon. HTTP server, workspace management, command execution.
- `mcp-power/` - MCP server. JSON-RPC 2.0 over stdio, tool definitions, agent client.
- Each component has its own `go.mod` (separate module, no workspace file).
- Configuration via environment variables with sensible defaults.
- Graceful shutdown handling for the agent daemon.
