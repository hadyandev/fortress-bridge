# 🚀 SHAMAN Future Features Wishlist

> Enhancing the Spirit Bridge

## 🔍 Audit & History
- [ ] Command execution log with full audit trail
- [ ] Query-able history endpoint (`/v1/history?since=24h`)
- [ ] Immutable log storage (append-only for compliance)
- [ ] Export to JSON/CSV for analysis
- [ ] Integration with SIEM tools (Splunk, ELK)

## 👤 Multi-User Access
- [ ] Per-API-key permission levels
- [ ] User isolation (commands & history)
- [ ] Team-based access control
- [ ] API key rotation with graceful transition
- [ ] Role-based access (admin, operator, viewer)

## 📊 Observability
- [ ] Structured logging (JSON)
- [ ] Prometheus metrics endpoint `/metrics`
- [ ] Grafana dashboard templates
- [ ] Alerting for failed commands
- [ ] Web UI for monitoring & management

## 🏛️ Enhanced Security
- [ ] Command output encryption at rest
- [ ] Session recording (asciinema format)
- [ ] Real-time command streaming (WebSocket)
- [ ] TOTP/2FA for sensitive operations
- [ ] IP whitelist for API access
- [ ] Request signing with rotating secrets

## 🔄 Reliability
- [ ] Retry queue for failed commands
- [ ] Circuit breaker pattern for SSH connections
- [ ] Health check auto-recovery
- [ ] Multi-target load balancing
- [ ] Graceful degradation modes

## 🎯 Developer Experience
- [ ] CLI tool for bridge management (`shamanctl`)
- [ ] GitHub Actions integration
- [ ] Webhook notifications (on command complete/fail)
- [ ] Slack/Discord bot integration
- [ ] Terraform provider

## 🎌 SHAMAN-Specific Features
- [ ] Spirit Journal — Human-readable execution logs
- [ ] Oracle Mode — AI-assisted command suggestions
- [ ] Realm Sync — Multi-gateway federation
- [ ] Totem System — Custom plugin architecture
- [ ] Rune Language — Templating system for commands

## 🔮 Vision
Build the definitive HTTP-to-SSH gateway that brings the power of remote command execution to any HTTP client, with enterprise-grade security and a touch of magic. ✨
