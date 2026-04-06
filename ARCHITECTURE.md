# 🏗️ GEASS Architecture

> *"The power to command, the duty to execute."*

**GEASS** is a secure HTTP-to-SSH gateway that allows any HTTP client to execute commands on remote machines. Like the Geass power that compels obedience, GEASS bridges the gap between cloud intelligence and physical machines.

```
┌─────────────────────────────────────────────────────────────────┐
│                     INVOCATION LAYER                            │
│  ┌──────────────┐     HTTPS      ┌──────────────┐            │
│  │   Client     │ ═════════════════→│   GEASS      │            │
│  │  (Any HTTP)  │   API Key + HMAC │   Gateway    │            │
│  └──────────────┘                  └──────┬───────┘            │
└───────────────────────────────────────────┼───────────────────┘
                                              │
                                              ▼ MANIFESTATION
┌─────────────────────────────────────────────────────────────────┐
│                    COMMAND BINDING                                │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────────────────┐ │
│  │  Auth       │  │  Command    │  │   SSH Relay             │ │
│  │  Gate       │→ │  Filtering  │→ │   Generic SSH client    │ │
│  │  (API Key)  │  │  (Safety)   │  │   (any SSH target)      │ │
│  └─────────────┘  └─────────────┘  └─────────────────────────┘ │
└─────────────────────────────────────────────────────────────────┘
                                              │
                                              ▼ EXECUTION
┌─────────────────────────────────────────────────────────────────┐
│                    TARGET MACHINES                              │
│  ┌─────────────────────────────────────────────────────────┐   │
│  │            Server (SSH Enabled)                         │   │
│  │            — Your laptop, VPS, IoT device, etc.        │   │
│  └─────────────────────────────────────────────────────────┘   │
└─────────────────────────────────────────────────────────────────┘
```

---

## Flow

```
Request Flow:
┌─────────┐    HTTPS     ┌─────────┐    SSH     ┌─────────┐
│ Client  │ ═══════════════→│ GEASS   │ ═══════════→│ Target  │
└─────────┘   + API Key   └─────────┘  Command   └─────────┘
              + HMAC      (Rate Limit)  Execution
                          (Filtering)
```

## Use Cases

1. Remote command execution from serverless functions
2. CI/CD deployment hooks without exposing SSH keys
3. Home automation trigger (HTTP request → server command)
4. Remote development environment control
5. Secure bridge for AI agents to execute system commands

## Security Layers

- API Key authentication
- HMAC request signing
- Rate limiting per client
- Command whitelist/blacklist
- Execution timeout control
- Audit logging (future)

---

> — Code Geass influence: *"Those with power, fear not. Those without, obey."*