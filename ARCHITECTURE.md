# 🏗️ SHAMAN Architecture

> *"Bridge the realms. Command the spirits."*

## Concept

**SHAMAN** is a secure HTTP-to-SSH gateway that allows any HTTP client to execute commands on remote machines. Like a shaman who communes with spirits, SHAMAN bridges the gap between cloud consciousness and physical machines.

```
┌─────────────────────────────────────────────────────────────────┐
│                     INVOCATION LAYER                            │
│  ┌──────────────┐     HTTPS      ┌──────────────┐               │
│  │   Client     │ ═════════════════→│   SHAMAN     │               │
│  │  (Any HTTP)  │   API Key + HMAC │   Gateway    │               │
│  └──────────────┘                  └──────┬───────┘               │
└───────────────────────────────────────────┼──────────────────────┘
                                              │
                                              ▼ SPIRIT BINDING
┌─────────────────────────────────────────────────────────────────┐
│                    GATEWAY CORE                                 │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────────────────┐ │
│  │  Oracle     │  │  Command    │  │   Spirit Relay (SSH)    │ │
│  │  Gate       │  │  Filtering  │  │   Generic SSH client  │ │
│  │  (Auth/Rate │  │  (Safety)   │  │   (any SSH target)    │ │
│  └─────────────┘  └─────────────┘  └─────────────────────────┘ │
└─────────────────────────────────────────────────────────────────┘
                                              │
                                              ▼ MANIFESTATION
┌─────────────────────────────────────────────────────────────────┐
│                    PHYSICAL REALM                               │
│  ┌─────────────────────────────────────────────────────────┐    │
│  │            Target Server (SSH Enabled)                 │    │
│  │         — VPS, Laptop, IoT, Edge Device, etc.        │    │
│  └─────────────────────────────────────────────────────────┘    │
└─────────────────────────────────────────────────────────────────┘
```

## Core Components

### 1. HTTP API Layer
- RESTful API for command invocation
- API Key + HMAC authentication
- Rate limiting per client
- Request validation

### 2. Security & Governance
- **Mode: whitelist** — Only approved commands execute
- **Mode: sandbox** — Dangerous commands blocked
- **Mode: full-trust** — Maximum flexibility (use caution)
- Command timeout enforcement
- Audit trail (future)

### 3. SSH Engine
- Generic SSH client connection
- Support for key-based auth
- Connection pooling
- Session management

## Use Cases

| Use Case | Description |
|----------|-------------|
| 🤖 AI Agents | Allow AI assistants to execute commands safely |
| 🔄 CI/CD | Webhook-triggered deployments |
| 🏠 Home IoT | Control home devices via HTTP |
| 💻 Remote Dev | Manage development machines remotely |
| 📊 Edge Computing | Control edge servers from central hub |

## Security Flow

```
HTTP Request → [Auth Check] → [Rate Limit] → [Command Filter] → [SSH Execute] → Response
                │                │               │                │
                ▼                ▼               ▼                ▼
           API Key +         Request         Whitelist/      Run on target
           HMAC Sign         Throttling       Sandbox        Return output
```

## Philosophy

> *"A shaman acts as a medium between the physical and spiritual realms."
> — SHAMAN King influence

The gateway sits between:
- **Spirit World** (Cloud, HTTP, ephemeral)
- **Physical Realm** (Machines, SSH, tangible)

Acting as a trusted mediator with proper rituals (authentication) and protections (safety filters).
