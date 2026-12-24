#!/usr/bin/env bash
set -euo pipefail

# Native (no-Docker) systemd installer for selfhosted-vpn exit node on Linux VPS.
# Designed for low-RAM free-tier instances (e.g. Oracle Cloud Always Free Ubuntu amd64/arm64).
#
# Usage (run as root or with sudo on your VPS):
#   sudo bash deploy/bootstrap-vps.sh
#
# Optional env overrides:
#   PORT=443 SNI=www.cloudflare.com SINGBOX_VERSION=1.14.11 PUBLIC_IP=1.2.3.4 sudo -E bash deploy/bootstrap-vps.sh

SINGBOX_VERSION="${SINGBOX_VERSION:-1.14.11}"
PORT="${PORT:-443}"
SNI="${SNI:-www.cloudflare.com}"
USER_NAME="${USER_NAME:-default}"
CONFIG_DIR="/etc/sing-box"
CONFIG_PATH="${CONFIG_DIR}/config.json"
BIN_PATH="/usr/local/bin/sing-box"
SERVICE_PATH="/etc/systemd/system/sing-box.service"

if [[ "$(id -u)" -ne 0 ]]; then
  echo "error: please run as root (e.g. sudo bash $0)" >&2
  exit 1
fi

ARCH_RAW="$(uname -m)"
case "${ARCH_RAW}" in
  x86_64|amd64) ARCH="amd64" ;;
  aarch64|arm64) ARCH="arm64" ;;
  *)
    echo "error: unsupported CPU architecture: ${ARCH_RAW}" >&2
    exit 1
    ;;
esac

if ! command -v curl >/dev/null 2>&1 || ! command -v tar >/dev/null 2>&1; then
  echo "error: curl and tar are required" >&2
  exit 1
fi

echo "[1/5] Installing sing-box v${SINGBOX_VERSION} (linux-${ARCH})..."
TMP_DIR="$(mktemp -d)"
trap 'rm -rf "${TMP_DIR}"' EXIT
TAR_NAME="sing-box-${SINGBOX_VERSION}-linux-${ARCH}.tar.gz"
DOWNLOAD_URL="https://github.com/SagerNet/sing-box/releases/download/v${SINGBOX_VERSION}/${TAR_NAME}"

curl -fsSL "${DOWNLOAD_URL}" -o "${TMP_DIR}/${TAR_NAME}"
tar -xzf "${TMP_DIR}/${TAR_NAME}" -C "${TMP_DIR}"
install -m 755 "${TMP_DIR}/sing-box-${SINGBOX_VERSION}-linux-${ARCH}/sing-box" "${BIN_PATH}"
"${BIN_PATH}" version | head -n 1

echo "[2/5] Generating VLESS + Reality credentials..."
UUID="$("${BIN_PATH}" generate uuid)"
KEYPAIR="$("${BIN_PATH}" generate reality-keypair)"
PRIVATE_KEY="$(printf '%s\n' "${KEYPAIR}" | awk -F': ' '/PrivateKey/{print $2}')"
PUBLIC_KEY="$(printf '%s\n' "${KEYPAIR}" | awk -F': ' '/PublicKey/{print $2}')"
SHORT_ID="$("${BIN_PATH}" generate rand --hex 8)"

if [[ -z "${UUID}" || -z "${PRIVATE_KEY}" || -z "${PUBLIC_KEY}" || -z "${SHORT_ID}" ]]; then
  echo "error: failed to generate credentials via sing-box" >&2
  exit 1
fi

echo "[3/5] Writing ${CONFIG_PATH} and validating..."
mkdir -p "${CONFIG_DIR}"
cat > "${CONFIG_PATH}" <<EOF
{
  "log": {
    "level": "info",
    "timestamp": true
  },
  "inbounds": [
    {
      "type": "vless",
      "tag": "vless-in",
      "listen": "0.0.0.0",
      "listen_port": ${PORT},
      "users": [
        {
          "name": "${USER_NAME}",
          "uuid": "${UUID}",
          "flow": "xtls-rprx-vision"
        }
      ],
      "tls": {
        "enabled": true,
        "server_name": "${SNI}",
        "reality": {
          "enabled": true,
          "handshake": {
            "server": "${SNI}",
            "server_port": 443
          },
          "private_key": "${PRIVATE_KEY}",
          "short_id": [
            "${SHORT_ID}"
          ]
        }
      }
    }
  ],
  "outbounds": [
    { "type": "direct", "tag": "direct" },
    { "type": "block", "tag": "block" }
  ],
  "route": {
    "final": "direct"
  }
}
EOF
chmod 600 "${CONFIG_PATH}"
"${BIN_PATH}" check -c "${CONFIG_PATH}"

echo "[4/5] Configuring systemd service (no Docker required)..."
cat > "${SERVICE_PATH}" <<EOF
[Unit]
Description=sing-box proxy service (selfhosted-vpn)
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
ExecStart=${BIN_PATH} run -c ${CONFIG_PATH}
Restart=on-failure
RestartSec=3
LimitNOFILE=65535

[Install]
WantedBy=multi-user.target
EOF

systemctl daemon-reload
systemctl enable --now sing-box
systemctl is-active --quiet sing-box

echo "[5/5] Done!"
PUBLIC_IP="${PUBLIC_IP:-$(curl -fsS --max-time 5 https://api.ipify.org || echo "<YOUR_VPS_PUBLIC_IP>")}"
SHARE_URI="vless://${UUID}@${PUBLIC_IP}:${PORT}?encryption=none&flow=xtls-rprx-vision&fp=chrome&pbk=${PUBLIC_KEY}&security=reality&sid=${SHORT_ID}&sni=${SNI}&type=tcp#selfhosted-vpn-${USER_NAME}"

echo ""
echo "================================================================"
echo "sing-box is running natively via systemd (no Docker)."
echo "Remember to allow TCP/${PORT} in your cloud console & OS firewall."
echo "Check status: systemctl status sing-box"
echo "View logs:    journalctl -u sing-box -f"
echo ""
echo "Import this URI into your client:"
echo "${SHARE_URI}"
echo "================================================================"
