# selfhosted-vpn

Self-hosted, open-source desktop VPN client & control plane built in **Go** with **`sing-box`** (`VLESS + Reality`) as the default data plane.

## Documentation
- **用户入门指南（User Guide）：** [docs/USER_GUIDE.md](docs/USER_GUIDE.md) — 免费 VPS 准备、Windows 桌面端安装、部署服务端、一键连接、分流与 FAQ
- **开发者指南（Developer Guide）：** [docs/DEVELOPER_GUIDE.md](docs/DEVELOPER_GUIDE.md) — 架构设计、本地构建、REST API 参考、扩展数据面与多平台封装、CI 发版流程

## v0.2.0 — Desktop App First (Windows / macOS / Linux)
- **Single-binary desktop app (`vpn-desktop`):** Embedded modern UI (`go:embed`) + local REST API (`127.0.0.1:17890`). Zero external frontend dependencies.
- **Product dashboard:** One-click **Connect / Disconnect**, Mixed Proxy vs. System TUN mode switcher, uptime & runtime kernel detection.
- **User & subscription management:** Add / revoke users, copy standard `vless://` share URIs, download client JSON configs.
- **Split-tunnel routing editor:** Configure `default_route` (`proxy` / `direct`), domain suffixes, proxy CIDRs, and direct bypass CIDRs directly in the UI.
- **Server setup & Reality keys:** Configure VPS IP/port/SNI, regenerate X25519 Reality keypairs, download `sing-box-server.json`.
- **Live log viewer:** Inspect control-plane and `sing-box` output in real time.
- **CLI included (`vpnctl`):** Full headless automation for servers & CI.

## Quick Start

### Desktop App (Recommended — Windows First)
See [clients/windows/README.md](clients/windows/README.md).
```bash
# Build locally
make build

# Run desktop app (auto-opens browser UI at http://127.0.0.1:17890)
./bin/vpn-desktop
```

### Deploy Exit Node to Your Free VPS
```bash
# Export sing-box-server.json from the Desktop UI (服务端配置) or CLI:
./bin/vpnctl render-server -config config.local.json -out deploy/sing-box-server.json
./deploy/install.sh deploy/sing-box-server.json
```

### Cross-Platform Release Build
```bash
make test     # Run all unit tests
make vet      # Run go vet
make release  # Build vpn-desktop & vpnctl for Windows/Linux/macOS into dist/
```

## Directory Layout
```text
cmd/vpn-desktop/             Single-binary desktop app entrypoint
cmd/vpnctl/                  Headless CLI entrypoint
internal/app/                Shared service layer & sing-box process manager
internal/server/             Local REST API & embedded SPA UI (web/index.html)
internal/config/             Declarative deployment, Reality & routing models
internal/control/            X25519 keygen, UUIDs, user CRUD & 0600 config IO
internal/dataplane/          Pluggable data plane adapter interface
internal/dataplane/singbox/  sing-box JSON renderer & vless:// URI exporter
clients/windows/             Windows desktop usage & multi-platform roadmap
deploy/                      Docker Compose template & install.sh
.github/workflows/ci.yml     Automated CI & tag-based GitHub Releases
```

## Roadmap
- [x] `v0.1.0` — Go CLI + `sing-box` (`VLESS + Reality`) + user CRUD + CI release
- [x] `v0.2.0` — Single-binary Desktop App (`vpn-desktop`) with embedded UI & REST API (Windows-first release)
- [ ] Wrap Desktop App in **Wails** for native OS window + system tray icon
- [ ] Android client shell reusing the Go core + `VpnService`

## License
MIT
