#!/usr/bin/env bash
set -euo pipefail

# Minimal VPS deployment helper for selfhosted-vpn (sing-box + Docker Compose).
# Usage: ./deploy/install.sh <path-to-sing-box-server.json>

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
SERVER_CFG="${1:-${SCRIPT_DIR}/sing-box-server.json}"

if [[ ! -f "${SERVER_CFG}" ]]; then
  echo "error: server config not found at ${SERVER_CFG}" >&2
  echo "hint: run 'vpnctl render-server -config config.local.json -out deploy/sing-box-server.json' first" >&2
  exit 1
fi

if ! command -v docker >/dev/null 2>&1; then
  echo "error: docker is required. Install Docker first: https://docs.docker.com/engine/install/" >&2
  exit 1
fi

if [[ "${SERVER_CFG}" != "${SCRIPT_DIR}/sing-box-server.json" ]]; then
  cp "${SERVER_CFG}" "${SCRIPT_DIR}/sing-box-server.json"
  chmod 600 "${SCRIPT_DIR}/sing-box-server.json"
fi

docker compose -f "${SCRIPT_DIR}/docker-compose.yml" up -d
docker compose -f "${SCRIPT_DIR}/docker-compose.yml" ps
echo "selfhosted-vpn sing-box container started."
