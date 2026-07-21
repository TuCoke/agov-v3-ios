#!/usr/bin/env bash
# ============================================================
# install-frps.sh  一键在 Ubuntu x86_64 VPS 上装好 frp 服务端(frps)。
#
# 用法(在 VPS 上,frps 二进制和本脚本放同一目录):
#     sudo bash install-frps.sh [FRP_TOKEN]
#   FRP_TOKEN 不传则自动生成;结尾会打印,本机 frpc 要用同一个。
#
# 干的事:放二进制到 /opt/autogo-frp、生成配置(带 token)、开系统防火墙、
#         装 systemd 常驻、打印 token/面板/验证信息。
# 注意:云厂商安全组(腾讯云/阿里云控制台)要另外放行端口,脚本管不到。
# ============================================================
set -euo pipefail

INSTALL_DIR=/opt/autogo-frp
BIND_PORT=7000      # frpc 建隧道的控制口
BIZ_PORT=9091       # 手机/浏览器访问的业务口(映射本机 9091)
PANEL_PORT=7500     # frps 网页面板
FRP_VER=0.70.0

[ "$(id -u)" = "0" ] || { echo "请用 root 运行:sudo bash $0"; exit 1; }

SRC="$(cd "$(dirname "$0")" && pwd)"
mkdir -p "$INSTALL_DIR"

# --- 取 frps:优先用同目录已上传的,没有再从 GitHub 下 ---
if [ -f "$SRC/frps" ]; then
  echo "[frps] 用本地二进制:$SRC/frps"
  install -m 0755 "$SRC/frps" "$INSTALL_DIR/frps"
else
  echo "[frps] 本地无 frps,尝试从 GitHub 下载 v$FRP_VER(国内 VPS 可能慢/失败)..."
  TMP=$(mktemp -d)
  if ! curl -fL --connect-timeout 20 -o "$TMP/frp.tgz" \
        "https://github.com/fatedier/frp/releases/download/v${FRP_VER}/frp_${FRP_VER}_linux_amd64.tar.gz"; then
    echo "下载失败。请在本机把 frp/frps 和本脚本一起 scp 上来,再跑一次。"; exit 1
  fi
  tar -xzf "$TMP/frp.tgz" -C "$TMP" --strip-components=1
  install -m 0755 "$TMP/frps" "$INSTALL_DIR/frps"
  rm -rf "$TMP"
fi

# --- token / 面板密码 ---
gen() { openssl rand -hex 16 2>/dev/null || tr -dc 'a-f0-9' </dev/urandom | head -c 32; }
FRP_TOKEN="${1:-${FRP_TOKEN:-$(gen)}}"
PANEL_PW="$(gen)"

# --- 写配置 ---
cat > "$INSTALL_DIR/frps.toml" <<EOF
bindPort = ${BIND_PORT}
auth.method = "token"
auth.token = "${FRP_TOKEN}"
allowPorts = [
  { start = ${BIZ_PORT}, end = ${BIZ_PORT} },
]
webServer.addr = "0.0.0.0"
webServer.port = ${PANEL_PORT}
webServer.user = "admin"
webServer.password = "${PANEL_PW}"
log.level = "info"
EOF

# --- systemd 常驻 ---
cat > /etc/systemd/system/autogo-frps.service <<EOF
[Unit]
Description=autogo frp server (frps)
After=network-online.target
Wants=network-online.target
[Service]
Type=simple
ExecStart=${INSTALL_DIR}/frps -c ${INSTALL_DIR}/frps.toml
Restart=always
RestartSec=3
LimitNOFILE=1048576
[Install]
WantedBy=multi-user.target
EOF

systemctl daemon-reload
systemctl enable --now autogo-frps

# --- 系统防火墙(云安全组要另外在控制台放行)---
if command -v ufw >/dev/null 2>&1 && ufw status 2>/dev/null | grep -q "Status: active"; then
  for p in $BIND_PORT $BIZ_PORT $PANEL_PORT; do ufw allow ${p}/tcp || true; done
  echo "[fw] ufw 已放行 ${BIND_PORT}/${BIZ_PORT}/${PANEL_PORT}"
else
  echo "[fw] 未检测到启用的 ufw;若装了别的防火墙请自行放行 ${BIND_PORT} ${BIZ_PORT} ${PANEL_PORT}"
fi

sleep 1
PUBIP="$(curl -s --max-time 5 ifconfig.me 2>/dev/null || echo '<VPS_IP>')"
echo
echo "==================== frps 装好了 ===================="
systemctl --no-pager -l status autogo-frps | head -5
echo "-----------------------------------------------------"
echo " frp token  : ${FRP_TOKEN}"
echo "              ^^ 记好!本机 frpc 要用同一个"
echo " 面板       : http://${PUBIP}:${PANEL_PORT}   (admin / ${PANEL_PW})"
echo " 业务口     : ${BIZ_PORT}   手机连 ws://${PUBIP}:${BIZ_PORT}/agent"
echo " 隧道口     : ${BIND_PORT}"
echo "-----------------------------------------------------"
echo " [!] 云厂商安全组(腾讯云/阿里云控制台)也要放行 ${BIND_PORT} ${BIZ_PORT} ${PANEL_PORT}"
echo " 验证:浏览器开 http://${PUBIP}:${PANEL_PORT} 能进面板 = frps 通了"
echo "     (此刻没隧道是正常的,等本机 frpc 连上才有)"
echo "====================================================="
