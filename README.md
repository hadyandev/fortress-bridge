# 🎭 GEASS

> *"The power to command, the duty to execute."*

[![Go](https://img.shields.io/badge/Go-1.22+-00ADD8?logo=go)](https://golang.org)
[![Docker](https://img.shields.io/badge/Docker-Ready-2496ED?logo=docker)](https://docker.com)
[![License](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

---

## ⚡ The Absolute Command

**GEASS** is a secure HTTP API gateway that grants the power to issue commands that must be executed. Like the Geass power that compels absolute obedience, GEASS allows any HTTP client to invoke commands on remote servers via SSH — without direct SSH access.

### Core Concept

> *"Those who have the power to command, bear the duty to execute."*

```
┌─────────────────────────────────────────────────────────────────┐
│                     INVOCATION LAYER                            │
│  ┌──────────────┐     HTTPS      ┌──────────────┐            │
│  │   Client     │ ═════════════════→│   GEASS      │            │
│  │  (Any HTTP)  │   API Key + HMAC │   Gateway    │            │
│  └──────────────┘                  └──────┬───────┘            │
└───────────────────────────────────────────┼───────────────────┘
                                              │
                                              ▼ EXECUTION
┌─────────────────────────────────────────────────────────────────┐
│                    COMMAND LAYER                                  │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────────────────┐ │
│  │  Auth       │  │  Command    │  │   SSH Relay             │ │
│  │  Gate       │→ │  Filtering  │→ │   Generic SSH client    │ │
│  │  (API Key)  │  │  (Safety)   │  │   (any SSH target)      │ │
│  └─────────────┘  └─────────────┘  └─────────────────────────┘ │
└─────────────────────────────────────────────────────────────────┘
                                              │
                                              ▼ MATERIALIZATION
┌─────────────────────────────────────────────────────────────────┐
│                    TARGET MACHINES                              │
│  ┌─────────────────────────────────────────────────────────┐   │
│  │            Server (SSH Enabled)                         │   │
│  │            — Your laptop, VPS, IoT device, etc.        │   │
│  └─────────────────────────────────────────────────────────┘   │
└─────────────────────────────────────────────────────────────────┘
```

---

## 🎯 Use Cases

- **AI Agents** — Allow Zo Computer or other AI assistants to execute commands on your machines with absolute authority
- **CI/CD Pipelines** — Trigger remote deployments via HTTP webhooks
- **IoT Management** — Control edge devices through a secure gateway
- **Remote Management** — Execute commands without exposing SSH directly to the internet

---

## ✨ Features

| Feature | Description |
|---------|-------------|
| 🔐 **Multi-Layer Security** | API keys + HMAC signatures + rate limiting |
| 📝 **Command Governance** | Whitelist, sandbox, or full-trust modes |
| 🚦 **Rate Limiting** | Per-client request throttling |
| 🐳 **Docker Ready** | One-command deployment |
| 📊 **Observability** | Prometheus metrics built-in |
| 🔌 **Generic SSH** | Works with any SSH-enabled target |

---

## 🚀 Quick Start

### Prerequisites

- Linux VPS with public IP/domain
- SSH access to target machine from VPS
- Docker & Docker Compose
- Reverse proxy (Caddy/nginx) for HTTPS

### Installation

```bash
# Clone the repository
git clone https://github.com/hadyandev/geass.git
cd geass

# Configure environment
cp deploy/.env.example deploy/.env
nano deploy/.env  # Edit with your settings

# Deploy
make deploy
```

---

## 🔧 Configuration

### Environment Variables

| Variable | Required | Default | Description |
|----------|----------|---------|-------------|
| `GEASS_API_KEY` | ✅ | — | API authentication key (min 32 chars) |
| `GEASS_HMAC_SECRET` | ✅ | — | HMAC signing secret |
| `GEASS_PORT` | ❌ | 8080 | HTTP server port |
| `GEASS_SSH_HOST` | ✅ | — | SSH target hostname |
| `GEASS_SSH_USER` | ✅ | — | SSH username |
| `GEASS_SECURITY_MODE` | ❌ | whitelist | `whitelist`, `sandbox`, or `full-trust` |

### Security Modes

- **`whitelist`** — Only pre-approved commands execute (recommended)
- **`sandbox`** — Dangerous commands blocked, others allowed
- **`full-trust`** — All commands allowed (use with caution)

---

## 🔌 API Usage

### Execute Command

```bash
curl -X POST https://<your-domain>/v1/execute \
  -H "Content-Type: application/json" \
  -H "X-API-Key: your-api-key-here" \
  -d '{
    "command": "ls -la",
    "timeout": 30
  }'
```

**Response:**
```json
{
  "stdout": "total 32\ndrwxr-xr-x 5 user user 4096 ...",
  "stderr": "",
  "exit_code": 0,
  "duration_ms": 45
}
```

### Health Check

```bash
curl https://<your-domain>/health
```

---

## 📋 Available Commands

```bash
make help       # Show all available commands
make build      # Build Docker image
make start      # Start GEASS (background)
make stop       # Stop GEASS
make restart    # Restart GEASS
make deploy     # Full deployment
make logs       # View logs
make status     # Check status
make test       # Test SSH connectivity
make clean      # Remove all containers
make update     # Pull and redeploy
```

---

## 🏗️ Architecture

```
Request Flow:
┌─────────┐    HTTPS     ┌─────────┐    SSH     ┌─────────┐
│ Client  │ ═══════════════→│ GEASS   │ ═══════════→│ Target  │
└─────────┘   + API Key   └─────────┘  Command   └─────────┘
              + HMAC      (Rate Limit)  Execution
                          (Filtering)
```

---

## 🐛 Troubleshooting

### Container not starting
```bash
make logs
```

### SSH connection fails
```bash
# Test SSH manually from GEASS host
ssh <user>@<target-host>

# Check SSH key setup
ssh-add -l
```

### Permission denied
Verify SSH key is properly configured and `authorized_keys` is set up on target.

---

## 📄 License

MIT License — See [LICENSE](LICENSE)

---

## 🙏 Credits

Built with ❤️ by [hadyan](https://github.com/hadyandev)  
Inspired by Code Geass — *"The only ones who should kill are those prepared to be killed."*

---

**Q.E.D. 💠**