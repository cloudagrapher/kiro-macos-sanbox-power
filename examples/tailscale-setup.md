# Tailscale Setup Guide

This guide covers setting up Tailscale on macOS to securely connect the Kiro sandbox to your local agent daemon.

## Why Tailscale?

Tailscale creates a private, encrypted network between your devices using WireGuard. This means:

- Your agent daemon is never exposed to the public internet
- All traffic is encrypted end-to-end
- No need to configure port forwarding or firewall rules
- No need for self-signed TLS certificates

## Installing Tailscale on macOS

### Option 1: Mac App Store

Download Tailscale from the [Mac App Store](https://apps.apple.com/app/tailscale/id1475387142).

### Option 2: Homebrew

```bash
brew install --cask tailscale
```

### Option 3: Direct Download

Download the installer from [tailscale.com/download/mac](https://tailscale.com/download/mac).

## Getting Started

1. **Sign in** - Open Tailscale and sign in with your identity provider (Google, GitHub, Microsoft, etc.)

2. **Enable Tailscale** - Toggle the connection on in the menu bar icon

3. **Get your Tailscale IP** - Find your Mac's Tailscale IP address:

   ```bash
   # Using the CLI
   tailscale ip -4
   ```

   Or check the Tailscale menu bar icon - your IP is shown at the top. It will look like `100.x.y.z`.

## Configuring the Agent

Once you have your Tailscale IP, configure the agent to listen on it:

```bash
# Set the API key
export AGENT_API_KEY="$(openssl rand -hex 32)"

# The agent listens on all interfaces by default (0.0.0.0:8443)
# This includes your Tailscale IP
export AGENT_PORT="8443"

# Start the agent
./agent
```

The agent listens on `0.0.0.0:8443`, which includes your Tailscale interface. Only devices on your Tailscale network can reach `100.x.y.z:8443`.

## Verifying Connectivity

From another device on your Tailscale network (or the Kiro sandbox if it has Tailscale):

```bash
# Check if the agent is reachable
curl http://100.x.y.z:8443/api/v1/health
```

Expected response:

```json
{
  "status": "ok",
  "version": "0.1.0"
}
```

## Configuring the MCP Power Server

Set the `AGENT_URL` to your Mac's Tailscale IP:

```bash
export AGENT_URL="http://100.x.y.z:8443"
export AGENT_API_KEY="your-secret-api-key"
```

Since Tailscale encrypts the connection, HTTP (not HTTPS) is sufficient.

## Tailscale ACLs (Optional)

For extra security, you can restrict which Tailscale nodes can reach the agent using [Access Control Lists](https://tailscale.com/kb/1018/acls/).

Example ACL policy that only allows your sandbox node to access the agent:

```json
{
  "acls": [
    {
      "action": "accept",
      "src": ["tag:sandbox"],
      "dst": ["tag:macos-agent:8443"]
    }
  ],
  "tagOwners": {
    "tag:sandbox": ["your-email@example.com"],
    "tag:macos-agent": ["your-email@example.com"]
  }
}
```

Then tag your devices:
- Tag your sandbox node with `tag:sandbox`
- Tag your Mac with `tag:macos-agent`

This ensures only the sandbox can connect to port 8443 on your Mac.

## Troubleshooting

### Cannot reach the agent

1. Verify Tailscale is connected on both devices:
   ```bash
   tailscale status
   ```

2. Check the agent is running:
   ```bash
   curl http://localhost:8443/api/v1/health
   ```

3. Verify the Tailscale IP is correct:
   ```bash
   tailscale ip -4
   ```

### Connection refused

- Ensure the agent is running and the port matches
- Check that macOS firewall is not blocking the connection:
  - System Settings > Network > Firewall > Allow incoming connections for the agent binary

### Slow connections

Tailscale uses direct connections when possible. If traffic is being relayed:

```bash
tailscale netcheck
```

Ensure both devices have direct connectivity (not relayed through DERP servers) for best performance during builds.
