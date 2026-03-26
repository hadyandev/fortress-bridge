# 🧙‍♂️ SHAMAN

> *"Bridge the realms. Command the spirits."*

[![Go](https://img.shields.io/badge/Go-1.22+-00ADD8?logo=go)](https://golang.org)
[![Docker](https://img.shields.io/badge/Docker-Ready-2496ED?logo=docker)](https://docker.com)
[![License](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

---

## ⚡ The Spirit Bridge

**SHAMAN** is a secure HTTP API gateway that bridges the gap between cloud intelligence and physical machines. Like a medium who communes with spirits, SHAMAN allows any HTTP client to invoke commands on remote servers via SSH — without direct SSH access.

### Core Concept

> *"Shamans possess the innate ability to commune with spirits, effectively bridging the gap between the physical realm and the spirit world."*
> — Shaman King

```
┌─────────────────────────────────────────────────────────────────┐
│                     INVOCATION LAYER                            │
│  ┌──────────────┐     HTTPS      ┌──────────────┐            │
│  │   Client     │ ═════════════════→│   SHAMAN     │            │
│  │  (Any HTTP)  │   API Key + HMAC │   Gateway    │            │
│  └──────────────┘                  └──────┬───────┘            │
└───────────────────────────────────────────┼───────────────────┘
                                              │
                                              ▼ MANIFESTATION
┌─────────────────────────────────────────────────────────────────┐
│                    SPIRIT BINDING                               │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────────────────┐ │
│  │  Oracle     │  │  Command    │  │   Spirit Relay (SSH)    │ │
│  │  Gate       │→ │  Filtering  │→ │   Generic SSH client    │ │
│  │  (Auth)     │  │  (Safety)   │  │   (any SSH target)      │ │
│  └─────────────┘  └─────────────┘  └─────────────────────────┘ │
└─────────────────────────────────────────────────────────────────┘
                                              │
                                              ▼ MATERIALIZATION
┌─────────────────────────────────────────────────────────────────┐
│                    PHYSICAL REALM                                 │
│  ┌─────────────────────────────────────────────────────────┐   │
│  │            Target Server (SSH Enabled)                  │   │
│  │            — Your laptop, VPS, IoT device, etc.        │   │
│  └─────────────────────────────────────────────────────────┘   │
└─────────────────────────────────────────────────────────────────┘
```

---

## 🎯 Use Cases

- **AI Agents** — Allow Zo Computer or other AI assistants to execute commands on your machines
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
git clone https://github.com/hadyandev/shaman.git
cd shaman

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
| `SHAMAN_API_KEY` | ✅ | — | API authentication key (min 32 chars) |
| `SHAMAN_HMAC_SECRET` | ✅ | — | HMAC signing secret |
| `SHAMAN_PORT` | ❌ | 8080 | HTTP server port |
| `SHAMAN_SSH_HOST` | ✅ | — | SSH target hostname |
| `SHAMAN_SSH_USER` | ✅ | — | SSH username |
| `SHAMAN_SECURITY_MODE` | ❌ | whitelist | `whitelist`, `sandbox`, or `full-trust` |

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
make start      # Start SHAMAN (background)
make stop       # Stop SHAMAN
make restart    # Restart SHAMAN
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
│ Client  │ ═══════════════→│ SHAMAN  │ ═══════════→│ Target  │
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
# Test SSH manually from SHAMAN host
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
Inspired by Shaman King — *"The ability to bridge worlds lies within us all."*

---

**Q.E.D. 💠**