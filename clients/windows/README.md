# Windows Desktop Guide (`vpn-desktop`)

## Quick Start (Windows 10 / 11)
1. Download `vpn-desktop-0.2.0-windows-amd64.exe` from GitHub Releases (or build with `make release`).
2. *(Optional, for one-click live tunneling inside the app)* Download `sing-box.exe` from the official `SagerNet/sing-box` releases and place it in the **same folder** as `vpn-desktop-0.2.0-windows-amd64.exe`.
3. Double-click `vpn-desktop-0.2.0-windows-amd64.exe`.
   - It initializes `config.local.json` with a fresh `VLESS + Reality` X25519 keypair.
   - It automatically opens the desktop dashboard at `http://127.0.0.1:17890`.
4. Fill in your free VPS IP in **服务端配置**, download `sing-box-server.json`, deploy it to your VPS with `./deploy/install.sh`.
5. Click **连接** on the dashboard (choose **本地混合代理** for port `10808`, or **系统级 TUN** when running as Administrator).

## Expanding to Other Platforms Later
All business logic lives in `internal/app` and `internal/server`, completely decoupled from the UI:
- **macOS / Linux:** Already cross-compiled by `make release`.
- **Native Desktop Window / System Tray:** Can be wrapped directly with **Wails** reusing `internal/app` + `internal/server/web`.
- **Android:** Reuse the same Go core / `sing-box` (`libbox` via `gomobile`) inside a thin Kotlin `VpnService` wrapper.
