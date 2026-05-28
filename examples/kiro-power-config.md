# Kiro MCP Power Configuration Guide

This guide explains how to configure the MCP Power server in Kiro to enable remote Swift and Xcode builds on your Mac.

## What the MCP Power Server Does

The MCP Power server acts as a bridge between Kiro's cloud sandbox and your local macOS machine. It:

- Runs inside Kiro's sandbox as an MCP server (JSON-RPC 2.0 over stdio)
- Exposes 5 tools: `swift_build`, `swift_test`, `xcodebuild`, `setup_workspace`, `sync_workspace`
- Translates tool calls into HTTP requests to the agent daemon on your Mac
- Returns build output (stdout, stderr, exit code) back to Kiro

## MCP Configuration

Add the following to your Kiro MCP configuration:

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

### Configuration Fields

- `command` - Path to the compiled `mcp-power` binary
- `env.AGENT_URL` - Full URL of your macOS agent daemon (use your Tailscale IP)
- `env.AGENT_API_KEY` - The same API key configured on the agent daemon

## Environment Variables

| Variable | Required | Description |
|----------|----------|-------------|
| `AGENT_URL` | Yes | Base URL of the agent (e.g., `http://100.64.0.1:8443`) |
| `AGENT_API_KEY` | Yes | Shared secret matching the agent's `AGENT_API_KEY` |

## Setup Steps

1. **Build the MCP Power binary:**

   ```bash
   cd mcp-power
   go build -o mcp-power .
   ```

2. **Note the binary path** for the MCP configuration

3. **Get your agent's Tailscale IP** (see [tailscale-setup.md](tailscale-setup.md))

4. **Generate a shared API key** (if you haven't already):

   ```bash
   openssl rand -hex 32
   ```

5. **Configure the agent** on your Mac with the same API key:

   ```bash
   export AGENT_API_KEY="your-generated-key"
   ./agent
   ```

6. **Add the MCP configuration** to Kiro (see JSON above)

## Testing the Connection

You can verify the MCP server works by sending a JSON-RPC request over stdin:

```bash
echo '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}' | \
  AGENT_URL="http://100.x.y.z:8443" \
  AGENT_API_KEY="your-key" \
  ./mcp-power
```

Expected response:

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "result": {
    "protocolVersion": "2024-11-05",
    "capabilities": {
      "tools": {}
    },
    "serverInfo": {
      "name": "kiro-macos-sandbox",
      "version": "0.1.0"
    }
  }
}
```

### Listing Available Tools

```bash
echo '{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}' | \
  AGENT_URL="http://100.x.y.z:8443" \
  AGENT_API_KEY="your-key" \
  ./mcp-power
```

## Troubleshooting

### "AGENT_URL environment variable is required"

The MCP server requires `AGENT_URL` to be set. Ensure it is configured in the `env` section of your MCP configuration.

### "AGENT_API_KEY environment variable is required"

Same as above - ensure `AGENT_API_KEY` is set in the MCP configuration's `env` section.

### Connection refused / timeout

- Verify the agent is running on your Mac
- Check your Tailscale IP is correct (`tailscale ip -4`)
- Ensure both devices are on the same Tailscale network
- Verify the port matches (default: 8443)

### "unauthorized: invalid or missing API key"

The `AGENT_API_KEY` values must match exactly on both the agent and MCP Power server. Regenerate the key and update both configurations.

### Tool calls return errors

- Check that the workspace exists (use `setup_workspace` first)
- Verify Swift/Xcode is installed on the Mac
- Check the agent logs for detailed error messages

## Typical Workflow

Once configured, a typical development session looks like:

1. **Setup** - Clone your project to the agent:
   ```
   tool: setup_workspace
   params: { "repo_url": "https://github.com/you/your-project.git", "branch": "main" }
   ```

2. **Build** - Compile the project:
   ```
   tool: swift_build
   params: { "workspace": "your-project" }
   ```

3. **Test** - Run tests:
   ```
   tool: swift_test
   params: { "workspace": "your-project" }
   ```

4. **Sync** - Pull latest changes after pushing commits:
   ```
   tool: sync_workspace
   params: { "workspace": "your-project" }
   ```
