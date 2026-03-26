# 🏰 Fortress Bridge

> HTTP API Gateway to Tailscale SSH — Connect Zo Computer to your laptop via Fortress VPS

[![Go](https://img.shields.io/badge/Go-1.22+-00ADD8?logo=go)](https://golang.org)
[![Docker](https://img.shields.io/badge/Docker-Ready-2496ED?logo=docker)](https://docker.com)
[![License](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

## 📖 Overview

Fortress Bridge creates a secure HTTP API gateway that allows [Zo Computer](https://zo.computer) to execute commands on your laptop (Resembool) through a Fortress VPS. The bridge uses Tailscale SSH internally, exposing a safe, authenticated HTTP API externally.

```
┌─────────────────┐      HTTPS       ┌──────────────┐     Tailscale SSH    ┌──────────────┐
│  Zo Computer    │ ─────────────────→│   Fortress   │ ────────────────────→│  Resembool   │
│  (Your AI)      │    API Key +     │   (VPS)      │   (Your Laptop)      │  (Laptop)    │
│                 │    HMAC Sign     │  Bridge API  │                      │  Commands    │
└─────────────────┘                  └──────────────┘                      └──────────────┘
```

## ✨ Features

- 🔐 **Multiple Security Modes**: full-trust, whitelist, sandbox
- 📝 **HMAC Request Signing**: API keys with timestamp validation
- 🚦 **Rate Limiting**: Configurable per-client limits
- 🐳 **Docker Deployment**: One-command setup
- 📊 **Prometheus Metrics**: Built-in observability
- 🔒 **Command Filtering**: Whitelist/blocklist for command execution

## 🚀 Quick Start

### Prerequisites

- Linux VPS (Fortress) with public IP/domain
- Tailscale installed on both Fortress and laptop
- Docker & Docker Compose on Fortress
- Caddy (or nginx) for HTTPS reverse proxy

### One-Line Deploy

```bash
# SSH to your Fortress VPS
ssh root@<your-fortress-domain>

# Clone and setup
git clone https://github.com/hadyandev/fortress-bridge.git
cd fortress-bridge

# Configure environment
cp .env.example deploy/.env
nano deploy/.env  # Edit with your settings

# Deploy with make
make deploy
```

## 🔧 Manual Setup

### Step 1: Configure Environment

```bash
cp deploy/.env.example deploy/.env
```

Edit `deploy/.env`:

```bash
# Required - Generate strong random values
BRIDGE_API_KEY=$(openssl rand -hex 32)
BRIDGE_HMAC_SECRET=$(openssl rand -hex 32)

# SSH Configuration (Tailscale)
BRIDGE_SSH_HOST=resembl  # Your laptop's Tailscale name
BRIDGE_SSH_USER=hadyan

# Security Mode: full-trust | whitelist | sandbox
BRIDGE_SECURITY_MODE=whitelist
```

### Step 2: SSH Key Setup

From Fortress, generate SSH key for Resembool:

```bash
ssh-keygen -t ed25519 -f ~/.ssh/fortress_resembool -N ""
tailscale ssh-copy-id hadyan@resembool
```

### Step 3: Deploy

```bash
# Build and start
make deploy

# Or manually:
cd deploy && docker-compose up --build -d
```

### Step 4: Configure Caddy

Add to your `/etc/caddy/Caddyfile`:

```caddy
<your-fortress-domain> {
    reverse_proxy localhost:8080
    header {
        -Server
    }
}
```

Reload Caddy:
```bash
sudo systemctl reload caddy
```

## 📋 Available Make Commands

```bash
make help       # Show all available commands
make build      # Build Docker image
make start      # Start bridge (background)
make stop       # Stop bridge
make restart    # Restart bridge
make deploy     # Full deploy: build + start
make logs       # View container logs
make status     # Check container status
make test       # Test SSH connection
make clean      # Remove all containers
make update     # Pull latest and redeploy
```

## 🔌 API Usage

### Execute Command

```bash
curl -X POST https://<your-fortress-domain>/v1/execute \
  -H "Content-Type: application/json" \
  -H "X-API-Key: your-api-key-here" \
  -d '{
    "command": "ls -la",
    "timeout": 30
  }'
```

Response:
```json
{
  "stdout": "drwxr-xr-x  5 user user 4096 ...",
  "stderr": "",
  "exit_code": 0,
  "duration_ms": 45
}
```

### Health Check

```bash
curl https://<your-fortress-domain>/health
```

## 🔐 Security Modes

| Mode | Description | Use Case |
|------|-------------|----------|
| `whitelist` | Only allowed commands | **Recommended** - Safe production |
| `sandbox` | Block dangerous commands | Testing with some freedom |
| `full-trust` | All commands allowed | **Not recommended** - Use with caution |

## 🛠️ Configuration Reference

| Variable | Default | Description |
|----------|---------|-------------|
| `BRIDGE_PORT` | 8080 | HTTP server port |
| `BRIDGE_API_KEY` | (required) | API authentication key |
| `BRIDGE_HMAC_SECRET` | (required) | Request signing secret |
| `BRIDGE_SECURITY_MODE` | whitelist | Security mode |
| `BRIDGE_ALLOWED_COMMANDS` | ls,cat,git,... | Whitelist (comma-separated) |
| `BRIDGE_SSH_HOST` | resembool | Tailscale hostname |
| `BRIDGE_SSH_USER` | hadyan | SSH username |
| `BRIDGE_RATE_LIMIT_RPM` | 100 | Requests per minute |

## 🐛 Troubleshooting

### Connection Refused

```bash
# Check if container is running
make status

# View logs
make logs
```

### SSH Authentication Failed

```bash
# Test SSH manually from Fortress
ssh hadyan@resembool

# If fails, check Tailscale
sudo tailscale status
```

### Permission Denied

Ensure SSH key is added:
```bash
ssh-add ~/.ssh/fortress_resembool
```

## 📝 Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                    Fortress Bridge                           │
├─────────────────────────────────────────────────────────────┤
│  HTTP API Layer                                              │
│  ├── Authentication (API Key + HMAC)                         │
│  ├── Rate Limiting                                           │
│  └── Request Validation                                      │
├─────────────────────────────────────────────────────────────┤
│  Command Security                                            │
│  ├── Mode: whitelist/sandbox/full-trust                      │
│  ├── Command validation                                      │
│  └── Blocklist filtering                                     │
├─────────────────────────────────────────────────────────────┤
│  SSH Client                                                  │
│  └── tailscale ssh user@host <command>                       │
└─────────────────────────────────────────────────────────────┘
```

## 🤝 Contributing

1. Fork the repository
2. Create feature branch: `git checkout -b feature/amazing-feature`
3. Commit changes: `git commit -m 'Add amazing feature'`
4. Push: `git push origin feature/amazing-feature`
5. Open Pull Request

## 📄 License

MIT License - see [LICENSE](LICENSE) file

## 🙏 Credits

Built for [Zo Computer](https://zo.computer) ecosystem by [hadyan](https://github.com/hadyandev)

---

**Q.E.D. 💠**