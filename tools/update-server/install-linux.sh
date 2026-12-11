#!/usr/bin/env bash
set -euo pipefail

# One-click systemd installer for agov-update-server (Linux amd64)
PORT="${AGOV_OTA_PORT:-8090}"
INSTALL_DIR="${AGOV_OTA_DIR:-/opt/agov-update-server}"
SERVICE_NAME="agov-update-server"

if [ "$(id -u)" -ne 0 ]; then
  echo "Please run as root (sudo bash install-linux.sh)" >&2
  exit 1
fi

mkdir -p "$INSTALL_DIR/releases"
if [ -f "./agov-update-server" ]; then
  install -m 0755 ./agov-update-server "$INSTALL_DIR/agov-update-server"
fi

cat > "/etc/systemd/system/${SERVICE_NAME}.service" <<EOF
[Unit]
Description=AutoAgent (agov) OTA Update Server
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
WorkingDirectory=${INSTALL_DIR}
ExecStart=${INSTALL_DIR}/agov-update-server -listen :${PORT} -dir ${INSTALL_DIR}/releases
Restart=on-failure
RestartSec=3

[Install]
WantedBy=multi-user.target
EOF

systemctl daemon-reload
systemctl enable --now "${SERVICE_NAME}"

# Open firewall port if firewalld / ufw / nft is active
if command -v firewall-cmd >/dev/null 2>&1 && firewall-cmd --state >/dev/null 2>&1; then
  firewall-cmd --permanent --add-port="${PORT}/tcp" || true
  firewall-cmd --reload || true
elif command -v ufw >/dev/null 2>&1 && ufw status | grep -q "Status: active"; then
  ufw allow "${PORT}/tcp" || true
fi

echo "Installed and started ${SERVICE_NAME} on port ${PORT}"
