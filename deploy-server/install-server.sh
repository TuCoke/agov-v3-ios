#!/usr/bin/env bash
# ============================================================
# install-server.sh  一键在 Ubuntu x86_64 VPS 上装我们的 Go 云控 server。
#
# 用法(server 二进制 + web/ + 本脚本放同一目录,scp 到 VPS 后):
#     sudo bash install-server.sh [AUTOGO_TOKEN]
#   传 token = 开鉴权(手机/控制台都要带同一个);不传 = 无鉴权(先跑通)。
#
# 干的事:装到 /opt/autogo-server、systemd 常驻 :9091、开系统防火墙、打印验证信息。
# 注意:云厂商安全组(腾讯云/阿里云控制台)要另外放行 9091,脚本管不到。
# ============================================================
set -euo pipefail

INSTALL_DIR=/opt/autogo-server
PORT=9091

[ "$(id -u)" = "0" ] || { echo "请用 root 运行:sudo bash $0"; exit 1; }

SRC="$(cd "$(dirname "$0")" && pwd)"
[ -f "$SRC/autogov-server" ] || { echo "缺 autogov-server 二进制(要和本脚本、web/ 一起 scp 上来)"; exit 1; }
[ -d "$SRC/web" ]            || { echo "缺 web/ 目录(控制台静态文件)"; exit 1; }

mkdir -p "$INSTALL_DIR"
install -m 0755 "$SRC/autogov-server" "$INSTALL_DIR/autogov-server"
rm -rf "$INSTALL_DIR/web"; cp -r "$SRC/web" "$INSTALL_DIR/web"
# 可选:llm.env(MCP 视觉 / brain 用),存在才拷
[ -f "$SRC/llm.env" ] && cp "$SRC/llm.env" "$INSTALL_DIR/llm.env" && echo "[env] 已带上 llm.env" || echo "[env] 无 llm.env(brain/MCP视觉不可用,不影响投屏/操控;以后可补)"

TOKEN="${1:-}"

cat > /etc/systemd/system/autogo-server.service <<EOF
[Unit]
Description=autogo cloud-control server
After=network-online.target
Wants=network-online.target
[Service]
Type=simple
WorkingDirectory=${INSTALL_DIR}
Environment=AUTOGO_TOKEN=${TOKEN}
ExecStart=${INSTALL_DIR}/autogov-server -addr :${PORT} -web ${INSTALL_DIR}/web
Restart=always
RestartSec=3
LimitNOFILE=1048576
[Install]
WantedBy=multi-user.target
EOF

systemctl daemon-reload
systemctl enable --now autogo-server

if command -v ufw >/dev/null 2>&1 && ufw status 2>/dev/null | grep -q "Status: active"; then
  ufw allow ${PORT}/tcp || true
  echo "[fw] ufw 已放行 ${PORT}"
else
  echo "[fw] 未检测到启用的 ufw;若有别的防火墙请放行 ${PORT}"
fi

sleep 1
PUBIP="$(curl -s --max-time 5 ifconfig.me 2>/dev/null || echo '<VPS_IP>')"
echo
echo "==================== server 装好了 ===================="
systemctl --no-pager -l status autogo-server | head -5
echo "------------------------------------------------------"
echo " 控制台 : http://${PUBIP}:${PORT}/"
echo " Agent  : ws://${PUBIP}:${PORT}/agent"
echo " MCP    : http://${PUBIP}:${PORT}/mcp"
if [ -n "$TOKEN" ]; then
  echo " 鉴权   : 开(AUTOGO_TOKEN=${TOKEN});手机 deploy.bat 要 set TOKEN=${TOKEN},控制台 ⚙ 里也填它"
else
  echo " 鉴权   : 关(先跑通);要开就 sudo bash install-server.sh <你的token> 重跑"
fi
echo "------------------------------------------------------"
echo " [!] 云厂商安全组也要放行 ${PORT}"
echo " 手机刷机: 本机 deploy.bat 里  set FRPC=ws://${PUBIP}:${PORT}/agent"
echo " 验证: 浏览器开 http://${PUBIP}:${PORT}/ 能看到控制台 = server 通了"
echo "======================================================"
