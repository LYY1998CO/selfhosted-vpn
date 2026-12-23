# selfhosted-vpn

Self-hosted, open-source exit-node VPN / proxy manager built in **Go**, using **`sing-box`** (`VLESS + Reality`) as the default data plane.

## Features (v0.1.0)
- **Zero paid domain/certificate required:** Generates real X25519 Reality keypairs and random short IDs via Go's `crypto/ecdh` and `crypto/rand`.
- **Single-binary CLI (`vpnctl`):** Zero external Go dependencies; cross-compiles cleanly for Linux (amd64/arm64), macOS (amd64/arm64), and Windows (amd64).
- **Multi-user management:** `user add`, `user list`, `user revoke` (refuses to delete the last user).
- **Split-tunnel routing:** Configure `default_route` (`proxy` or `direct`), `proxy_domains`, `proxy_cidrs`, and `direct_cidrs`.
- **Ready-to-use client export:**
  - `render-client` for `sing-box` JSON (local mixed SOCKS5/HTTP proxy or optional `-tun` with remote DNS)
  - `export-uri` for standard `vless://` share links (compatible with `sing-box`, `v2rayN`, `Shadowrocket`, `NekoBox`)
- **Free-tier friendly deployment:** Docker Compose template capped at `128m` memory for 1 GB RAM VPS instances (such as Oracle Cloud Always Free).

## End-to-End Quick Start

### 1. Build `vpnctl`
```bash
make build
# Binary is at ./bin/vpnctl (or download from GitHub Releases)
```

### 2. Initialize deployment config on your machine
```bash
./bin/vpnctl init -server <YOUR_VPS_PUBLIC_IP> -port 443 -sni www.cloudflare.com
./bin/vpnctl validate -config config.local.json
```

### 3. Manage users & split-tunnel rules
```bash
./bin/vpnctl user add -config config.local.json -name phone
./bin/vpnctl user list -config config.local.json
./bin/vpnctl route set -config config.local.json -default proxy -direct-cidrs 10.0.0.0/8,172.16.0.0/12,192.168.0.0/16
```

### 4. Render & deploy server config to your VPS
```bash
./bin/vpnctl render-server -config config.local.json -out deploy/sing-box-server.json
# Copy deploy/ to your VPS and start:
./deploy/install.sh deploy/sing-box-server.json
```

### 5. Connect from your device
```bash
# Option A: Import share URI into your preferred client app
./bin/vpnctl export-uri -config config.local.json -user default

# Option B: Render sing-box client JSON (add -tun for system-wide TUN routing)
./bin/vpnctl render-client -config config.local.json -user default -out client.json
```

## Development
```bash
make test     # Run unit tests
make vet      # Run go vet
make release  # Cross-compile release binaries into dist/
```

## Directory Layout
```text
cmd/vpnctl/                  CLI entrypoint
internal/config/             Declarative deployment, Reality & routing models
internal/control/            X25519 keygen, UUIDs, user CRUD & 0600 config IO
internal/dataplane/          Pluggable data plane adapter interface
internal/dataplane/singbox/  sing-box JSON renderer & vless:// URI exporter
deploy/                      Docker Compose template & install.sh
.github/workflows/ci.yml     CI & tag-based GitHub Release workflow
```

## License
MIT (feel free to change before publishing).
