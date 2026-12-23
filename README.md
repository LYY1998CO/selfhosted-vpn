# selfhosted-vpn

Self-hosted, open-source exit-node VPN / proxy control plane built in **Go**, using **`sing-box`** as the default data plane.

## Goals
- Replace paid third-party VPN subscriptions with a lightweight, self-hosted alternative you control.
- Reuse battle-tested transport and routing (`sing-box`) rather than custom cryptography.
- Low memory footprint tailored for free-tier cloud VMs (e.g., 1 GB RAM instances).
- Pluggable `dataplane.Adapter` interface so additional backends (`Xray`, `WireGuard`) can be added later.

## Stack
- **Control Plane / CLI:** Go (`cmd/vpnctl`), zero external dependencies for the core skeleton.
- **Data Plane:** `sing-box` (server + client configuration rendering).
- **Deployment:** Minimal Docker Compose template (`deploy/docker-compose.yml`).

## Quick Start

```bash
# Run unit tests
go test ./...

# Initialize a starter deployment config (ignored by git via config.local.*)
go run ./cmd/vpnctl init -server your-vps.example.com

# Render sing-box server and client configs
go run ./cmd/vpnctl render-server -config config.local.json
go run ./cmd/vpnctl render-client -config config.local.json -user default
```

## Directory Layout
```text
cmd/vpnctl/                  CLI entrypoint
internal/config/             Declarative deployment & routing models
internal/control/            UUID generation & config file IO (0600)
internal/dataplane/          Pluggable data plane adapter interface
internal/dataplane/singbox/  sing-box JSON renderer & unit tests
deploy/                      Docker Compose deployment template
docs/architecture.md         Architecture notes
```

## Roadmap
- [x] Go control-plane skeleton & pluggable `dataplane.Adapter`
- [x] Initial `sing-box` server/client config renderer + unit tests
- [ ] Add TLS / Reality keypair generation and config wiring
- [ ] Add user management subcommands (`user add`, `user list`, `user revoke`)
- [ ] Add client TUN inbound & DNS split-routing options
- [ ] Add automated VPS bootstrap script & optional lightweight Web UI

## License
MIT (feel free to change before publishing).
