# Kiro macOS Sandbox Power

Remote Swift and Xcode build execution for Kiro's cloud sandbox, powered by a secure macOS agent daemon and MCP server.

## Overview

This project enables Kiro's cloud-based development sandbox to run Swift builds, Swift tests, and Xcode builds on a user's local Mac. It consists of two components that communicate over a private Tailscale network:

```
+-------------------+         +------------------+         +-------------------+
|                   |  stdio  |                  |  HTTPS  |                   |
|  Kiro Sandbox     |-------->|  MCP Power       |-------->|  macOS Agent      |
|  (Cloud)          |  JSON-  |  Server          | Tailscale  Daemon           |
|                   |  RPC    |                  |         |                   |
+-------------------+         +------------------+         +-------------------+
                                                                    |
                                                           +--------+--------+
                                                           |        |        |
                                                         swift   swift   xcodebuild
                                                         build   test
```

1. **macOS Agent Daemon** (`agent/`) - An HTTP server running on your Mac that executes build commands in managed git workspaces.
2. **Kiro MCP Power** (`mcp-power/`) - An MCP server running in Kiro's sandbox that translates MCP tool calls into HTTP requests to the agent.

## Prerequisites

- **Go 1.25+** - for building both components
- **macOS** - required for the agent daemon (Swift/Xcode toolchain)
- **Tailscale** - for secure private networking between sandbox and Mac
- **Git** - for workspace management

## Quick Start: Agent Daemon

The agent runs on your macOS machine and accepts authenticated build commands.

### Build

```bash
cd agent
go build -o agent .
```

Or using the Makefile:

```bash
make agent-build
```

### Configure

Set the required environment variables:

```bash
export AGENT_API_KEY="your-secret-api-key"
export AGENT_PORT="8443"                        # optional, default: 8443
export AGENT_WORKSPACE_DIR="$HOME/kiro-workspaces"  # optional
```

For TLS (optional when using Tailscale):

```bash
export AGENT_TLS_CERT="/path/to/cert.pem"
export AGENT_TLS_KEY="/path/to/key.pem"
```

### Run

```bash
./agent
```

The server starts on the configured port (default 8443). Without TLS certificates configured, it runs in HTTP mode (suitable when Tailscale provides the encryption layer).

## Quick Start: MCP Power Server

The MCP Power server runs inside Kiro's sandbox environment and exposes macOS build tools via the Model Context Protocol.

### Build

```bash
cd mcp-power
go build -o mcp-power .
```

Or using the Makefile:

```bash
make mcp-build
```

### Configure in Kiro

Add the MCP server to your Kiro configuration:

```json
{
  "mcpServers": {
    "macos-power": {
      "command": "/path/to/mcp-power",
      "env": {
        "AGENT_URL": "http://100.x.y.z:8443",
        "AGENT_API_KEY": "your-secret-api-key"
      }
    }
  }
}
```

Replace `100.x.y.z` with your Mac's Tailscale IP address.

See [examples/kiro-power-config.md](examples/kiro-power-config.md) for detailed configuration instructions.

## Agent API Reference

All endpoints (except health) require the `X-API-Key` header for authentication.

### Health Check

```
GET /api/v1/health
```

**Response:**
```json
{
  "status": "ok",
  "version": "0.1.0"
}
```

### Swift Build

```
POST /api/v1/swift-build
```

**Request:**
```json
{
  "workspace": "my-project",
  "args": ["--configuration", "release"],
  "timeout": 300
}
```

**Response:**
```json
{
  "stdout": "Build complete! (1.23s)\n",
  "stderr": "",
  "exit_code": 0,
  "duration": "1.234s"
}
```

### Swift Test

```
POST /api/v1/swift-test
```

**Request:**
```json
{
  "workspace": "my-project",
  "args": ["--filter", "MyTests"],
  "timeout": 600
}
```

**Response:**
```json
{
  "stdout": "Test Suite 'All tests' passed.\n",
  "stderr": "",
  "exit_code": 0,
  "duration": "5.678s"
}
```

### Xcodebuild

```
POST /api/v1/xcodebuild
```

**Request:**
```json
{
  "workspace": "my-project",
  "args": ["-scheme", "MyApp", "-destination", "platform=iOS Simulator,name=iPhone 15"],
  "timeout": 600
}
```

**Response:**
```json
{
  "stdout": "** BUILD SUCCEEDED **\n",
  "stderr": "",
  "exit_code": 0,
  "duration": "45.123s"
}
```

### Setup Workspace

```
POST /api/v1/workspace/setup
```

**Request:**
```json
{
  "repo_url": "https://github.com/user/my-swift-project.git",
  "branch": "main"
}
```

**Response:**
```json
{
  "workspace": "my-swift-project",
  "status": "created"
}
```

### Sync Workspace

```
POST /api/v1/workspace/sync
```

**Request:**
```json
{
  "workspace": "my-swift-project"
}
```

**Response:**
```json
{
  "workspace": "my-swift-project",
  "status": "synced"
}
```

### Clean Workspace

```
POST /api/v1/workspace/clean
```

**Request:**
```json
{
  "workspace": "my-swift-project"
}
```

**Response:**
```json
{
  "workspace": "my-swift-project",
  "status": "cleaned"
}
```

### List Workspaces

```
GET /api/v1/workspace/list
```

**Response:**
```json
{
  "workspaces": ["my-swift-project", "another-project"]
}
```

### Error Responses

All endpoints return errors in a consistent format:

```json
{
  "error": "description of the error",
  "code": 400
}
```

Common status codes:
- `400` - Bad request (missing or invalid parameters)
- `401` - Unauthorized (missing or invalid API key)
- `404` - Workspace not found
- `500` - Internal server error

## MCP Tools Reference

The MCP Power server exposes these tools to Kiro:

| Tool | Description | Required Params | Optional Params |
|------|-------------|-----------------|-----------------|
| `swift_build` | Run swift build in a workspace | `workspace` | `args`, `timeout` |
| `swift_test` | Run swift test in a workspace | `workspace` | `args`, `test_filter`, `timeout` |
| `xcodebuild` | Run xcodebuild in a workspace | `workspace` | `scheme`, `args`, `timeout` |
| `setup_workspace` | Clone a git repository | `repo_url` | `branch` |
| `sync_workspace` | Pull latest changes | `workspace` | |

### Tool Parameters

**swift_build:**
- `workspace` (string, required) - Name of the workspace to build in
- `args` (array of strings) - Additional arguments passed to `swift build`
- `timeout` (integer) - Maximum execution time in seconds (default: 600)

**swift_test:**
- `workspace` (string, required) - Name of the workspace to test in
- `args` (array of strings) - Additional arguments passed to `swift test`
- `test_filter` (string) - Filter expression for selecting tests to run
- `timeout` (integer) - Maximum execution time in seconds (default: 600)

**xcodebuild:**
- `workspace` (string, required) - Name of the workspace to build in
- `scheme` (string) - Xcode scheme to build
- `args` (array of strings) - Additional arguments passed to `xcodebuild`
- `timeout` (integer) - Maximum execution time in seconds (default: 600)

**setup_workspace:**
- `repo_url` (string, required) - Git repository URL to clone
- `branch` (string) - Branch to check out (default: "main")

**sync_workspace:**
- `workspace` (string, required) - Name of the workspace to sync

## Environment Variables

### Agent Daemon

| Variable | Required | Default | Description |
|----------|----------|---------|-------------|
| `AGENT_API_KEY` | Yes | - | Shared secret for authenticating requests |
| `AGENT_PORT` | No | `8443` | TCP port to listen on |
| `AGENT_WORKSPACE_DIR` | No | `~/kiro-workspaces` | Base directory for git workspaces |
| `AGENT_TLS_CERT` | No | - | Path to TLS certificate file |
| `AGENT_TLS_KEY` | No | - | Path to TLS private key file |

### MCP Power Server

| Variable | Required | Default | Description |
|----------|----------|---------|-------------|
| `AGENT_URL` | Yes | - | Base URL of the agent daemon (e.g., `http://100.x.y.z:8443`) |
| `AGENT_API_KEY` | Yes | - | API key matching the agent's configured key |

## Security

### Network Security with Tailscale

The agent daemon is designed to sit behind [Tailscale](https://tailscale.com/), a WireGuard-based mesh VPN:

- **No public exposure** - The agent only listens on your Tailscale IP, not the public internet
- **Encrypted transport** - Tailscale encrypts all traffic with WireGuard, making TLS optional
- **Identity-based access** - Tailscale ACLs can restrict which nodes can reach the agent

### API Key Authentication

Every request (except `/api/v1/health`) must include a valid `X-API-Key` header. The key is configured via the `AGENT_API_KEY` environment variable on both the agent and the MCP Power server.

Generate a strong API key:

```bash
openssl rand -hex 32
```

### TLS (Optional)

When not using Tailscale (or for defense in depth), configure TLS:

```bash
export AGENT_TLS_CERT="/path/to/cert.pem"
export AGENT_TLS_KEY="/path/to/key.pem"
```

The agent automatically enables HTTPS when both variables are set.

See [examples/tailscale-setup.md](examples/tailscale-setup.md) for a complete Tailscale setup guide.

## Development

### Project Structure

```
.
├── agent/                  # macOS agent daemon
│   ├── config/            # Environment-based configuration
│   ├── executor/          # Command execution with timeout
│   ├── handlers/          # HTTP request handlers
│   ├── workspace/         # Git workspace management
│   ├── main.go            # Entry point
│   └── go.mod
├── mcp-power/             # Kiro MCP Power server
│   ├── client/            # HTTP client for the agent
│   ├── tools/             # MCP tool definitions and handler
│   ├── main.go            # Entry point (stdio JSON-RPC)
│   └── go.mod
├── examples/              # Setup guides
├── Makefile               # Build targets
└── README.md
```

### Building

```bash
# Build both components
make build

# Build individually
make agent-build
make mcp-build
```

### Testing

```bash
# Test both components
make test

# Test individually
make agent-test
make mcp-test
```

### Linting

```bash
# Run go vet on both components
make vet

# Full lint (vet + build)
make lint
```

### All Checks

```bash
make all    # build + test + vet
```

## License

This project is licensed under the MIT License. See [LICENSE](LICENSE) for details.
