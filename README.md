# selfhosted-vpn

Self-hosted, open-source VPN / private networking project designed to replace paid VPN services with infrastructure you control.

## Goals
- Replace paid VPN services with a free, self-hosted alternative.
- Reuse battle-tested cryptographic protocols and data planes (e.g., WireGuard / standard TLS or QUIC transports) rather than custom crypto.
- Simple deployment (single binary / Docker) and clean client configuration management.

## Planned Architecture
See [docs/architecture.md](docs/architecture.md).

## Roadmap
- [ ] Confirm architecture: Mesh private network (Tailscale-like) vs. VPS exit-node VPN / proxy
- [ ] Decide implementation language & runtime (Go / Rust)
- [ ] Define control-plane protocol & key provisioning flow
- [ ] Build server bootstrap / config generator & Docker deployment
- [ ] Build client CLI / tunnel lifecycle manager
- [ ] Add routing rules (full tunnel vs. split tunnel) & diagnostics
- [ ] Optional Web admin dashboard

## Getting Started (Local Development)
This repository is initialized without a remote. To connect it to a Git remote later:

```bash
git remote add origin <your-repo-url>
git push -u origin main
```

## License
MIT (feel free to change before publishing).
