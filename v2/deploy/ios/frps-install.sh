#!/usr/bin/env bash
# frps 一键部署（给 AgovHost iOS 端做反向隧道）
#
# 版本必须和客户端一致：我们的 frpc-ios 是 frp v0.67.0（Go 1.25.5 构建）
# 所以这里默认 FRP_VERSION=0.67.0 —— 版本不一致会出现 "auth/token" 或握手失败。
#
# 用法（在 Linux 服务器上，root 执行）：
#   bash frps-install.sh                       # 全部默认：7000 端口、自动生成 token
#   TOKEN=你的固定口令 bash frps-install.sh     # 指定 token
#   BIND_PORT=7000 DASHBOARD_PORT=7500 bash frps-install.sh
#   FRP_VERSION=0.67.0 bash frps-install.sh
#
# 部署完会打印：
#   · 服务器地址 / 端口 / token
#   · 手机端 tunnel.start 需要的 JSON（直接复制到 App 配置里）
#   · 面板地址（若启用了 dashboard）

set -euo pipefail

FRP_VERSION="${FRP_VERSION:-0.67.0}"
BIND_PORT="${BIND_PORT:-7000}"
DASHBOARD_PORT="${DASHBOARD_PORT:-7500}"
DASHBOARD_USER="${DASHBOARD_USER:-agov}"
DASHBOARD_PASS="${DASHBOARD_PASS:-}"
TOKEN="${TOKEN:-}"
# 允许手机端映射出去的远程端口（逗号分隔）；只用于防火墙放行
ALLOW_PORTS="${ALLOW_PORTS:-18989,18990}"

CONF_DIR="/etc/frp"
CONF_FILE="${CONF_DIR}/frps.toml"
BIN="/usr/local/bin/frps"
SERVICE="/etc/systemd/system/frps.service"

log()  { printf '\033[32m[+]\033[0m %s\n' "$*"; }
warn() { printf '\033[33m[!]\033[0m %s\n' "$*"; }
die()  { printf '\033[31m[x]\033[0m %s\n' "$*" >&2; exit 1; }

[ "$(id -u)" -eq 0 ] || die "请用 root 执行（sudo bash $0）"

case "$(uname -m)" in
  x86_64|amd64) ARCH=amd64 ;;
  aarch64|arm64) ARCH=arm64 ;;
  armv7l) ARCH=arm ;;
  *) die "不支持的架构: $(uname -m)" ;;
esac

log "目标版本 frp v${FRP_VERSION}（与客户端一致） / 架构 ${ARCH}"

# ---------- 1. 依赖 ----------
if ! command -v curl >/dev/null 2>&1 && ! command -v wget >/dev/null 2>&1; then
  log "安装 curl"
  (apt-get update -qq && apt-get install -y -qq curl) >/dev/null 2>&1 || \
  (yum install -y -q curl) >/dev/null 2>&1 || die "装不上 curl，请手动安装"
fi
command -v tar >/dev/null 2>&1 || die "缺 tar"

# ---------- 2. 安装 frps（优先用本地压缩包，服务器连不上 GitHub 也能装）----------
TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT
PKG="frp_${FRP_VERSION}_linux_${ARCH}.tar.gz"
URL="https://github.com/fatedier/frp/releases/download/v${FRP_VERSION}/${PKG}"

# 本地包来源优先级：
#   ① 第一个命令行参数：bash frps-install.sh /root/frp_0.67.0_linux_amd64.tar.gz
#   ② 环境变量 LOCAL_PKG
#   ③ 和脚本同目录的同名压缩包（一起 scp 上来即可）
LOCAL_PKG="${1:-${LOCAL_PKG:-}}"
if [ -z "$LOCAL_PKG" ]; then
  HERE="$(cd "$(dirname "$0")" && pwd)"
  [ -f "${HERE}/${PKG}" ] && LOCAL_PKG="${HERE}/${PKG}"
fi

if [ -n "$LOCAL_PKG" ]; then
  [ -f "$LOCAL_PKG" ] || die "本地包不存在: $LOCAL_PKG"
  log "使用本地包: $LOCAL_PKG"
  case "$(basename "$LOCAL_PKG")" in
    *_linux_${ARCH}.tar.gz) : ;;
    *_linux_*) warn "本地包名字与当前架构(${ARCH})不一致，继续尝试解包" ;;
  esac
  cp -f "$LOCAL_PKG" "${TMP}/${PKG}"
else
  log "下载 ${URL}"
  if command -v curl >/dev/null 2>&1; then
    curl -fL --retry 3 --connect-timeout 15 -o "${TMP}/${PKG}" "$URL" || die "下载失败（服务器无法访问 GitHub，可先把包 scp 上来再用本地模式）"
  else
    wget -q -O "${TMP}/${PKG}" "$URL" || die "下载失败（服务器无法访问 GitHub，可先把包 scp 上来再用本地模式）"
  fi
fi

tar -xzf "${TMP}/${PKG}" -C "$TMP"
# 不假设目录名：从解包结果里找 frps，避免版本/架构命名不一致导致失败
SRC_DIR="$(find "$TMP" -maxdepth 2 -type d -name 'frp_*' | head -n 1)"
[ -n "$SRC_DIR" ] || SRC_DIR="$TMP"
[ -x "${SRC_DIR}/frps" ] || die "压缩包里没找到 frps（期望 ${SRC_DIR}/frps）"

install -m 0755 "${SRC_DIR}/frps" "$BIN"
log "已安装: $BIN ($($BIN --version 2>/dev/null || echo '版本未知'))"

# ---------- 3. token ----------
if [ -z "$TOKEN" ]; then
  TOKEN="$(head -c 32 /dev/urandom | base64 | tr -dc 'A-Za-z0-9' | head -c 32)"
  warn "未指定 TOKEN，已随机生成（下面会打印，请保存）"
fi

# ---------- 4. 配置 ----------
mkdir -p "$CONF_DIR"
log "写配置: $CONF_FILE"
cat > "$CONF_FILE" <<EOF
# 由 frps-install.sh 生成；改完执行 systemctl restart frps
bindPort = ${BIND_PORT}

auth.method = "token"
auth.token = "${TOKEN}"

# 只允许 TCP（我们的 tunnel.start 默认 type=tcp）
transport.maxPoolCount = 20
transport.tcpMux = true

# 客户端连上来后允许它申请的远程端口范围（按需放宽）
allowPorts = [
  { start = 18989, end = 18995 }
]

log.to = "console"
log.level = "info"
log.maxDays = 7
EOF

if [ -n "$DASHBOARD_PASS" ]; then
  cat >> "$CONF_FILE" <<EOF

webServer.addr = "0.0.0.0"
webServer.port = ${DASHBOARD_PORT}
webServer.user = "${DASHBOARD_USER}"
webServer.password = "${DASHBOARD_PASS}"
EOF
  warn "已启用面板：http://<服务器IP>:${DASHBOARD_PORT}/  （用户 ${DASHBOARD_USER}）"
fi

# ---------- 5. systemd ----------
log "写服务: $SERVICE"
cat > "$SERVICE" <<EOF
[Unit]
Description=frps (AgovHost tunnel server)
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
ExecStart=${BIN} -c ${CONF_FILE}
Restart=always
RestartSec=3
LimitNOFILE=1048576

[Install]
WantedBy=multi-user.target
EOF

systemctl daemon-reload
systemctl enable frps >/dev/null 2>&1 || true
systemctl restart frps
sleep 1
systemctl is-active --quiet frps && log "frps 已启动" || { journalctl -u frps -n 30 --no-pager || true; die "frps 启动失败"; }

# ---------- 6. 防火墙 ----------
if command -v ufw >/dev/null 2>&1 && ufw status 2>/dev/null | grep -q "Status: active"; then
  log "放行 ufw 端口"
  ufw allow "${BIND_PORT}"/tcp >/dev/null
  IFS=',' read -ra PORTS <<< "$ALLOW_PORTS"
  for p in "${PORTS[@]}"; do ufw allow "${p}"/tcp >/dev/null; done
  [ -n "$DASHBOARD_PASS" ] && ufw allow "${DASHBOARD_PORT}"/tcp >/dev/null
elif command -v firewall-cmd >/dev/null 2>&1 && firewall-cmd --state >/dev/null 2>&1; then
  log "放行 firewalld 端口"
  firewall-cmd --permanent --add-port="${BIND_PORT}"/tcp >/dev/null
  IFS=',' read -ra PORTS <<< "$ALLOW_PORTS"
  for p in "${PORTS[@]}"; do firewall-cmd --permanent --add-port="${p}"/tcp >/dev/null; done
  [ -n "$DASHBOARD_PASS" ] && firewall-cmd --permanent --add-port="${DASHBOARD_PORT}"/tcp >/dev/null
  firewall-cmd --reload >/dev/null
else
  warn "没检测到启用的 ufw/firewalld；如果云厂商有安全组，请手动放行 ${BIND_PORT}/tcp 和 ${ALLOW_PORTS}"
fi

# ---------- 7. 输出 ----------
PUBLIC_IP="$(curl -fsS --connect-timeout 8 https://api.ipify.org 2>/dev/null || true)"
[ -z "$PUBLIC_IP" ] && PUBLIC_IP="$(curl -fsS --connect-timeout 8 https://ifconfig.me 2>/dev/null || true)"
[ -z "$PUBLIC_IP" ] && PUBLIC_IP="<你的服务器公网IP>"

echo
echo "=================== 部署完成 ==================="
echo "frps 版本 : v${FRP_VERSION}"
echo "监听端口  : ${BIND_PORT} (TCP)"
echo "鉴权 token: ${TOKEN}"
echo "公网地址  : ${PUBLIC_IP}"
[ -n "$DASHBOARD_PASS" ] && echo "面板      : http://${PUBLIC_IP}:${DASHBOARD_PORT}/ (${DASHBOARD_USER}/${DASHBOARD_PASS})"
echo
echo "本机端口监听确认："
ss -lntp 2>/dev/null | grep -E ":(${BIND_PORT}|${DASHBOARD_PORT})\b" || true
echo
echo "--- 手机端 App 用的参数（tunnel.start 的 payload）---"
cat <<EOF
{
  "server": "${PUBLIC_IP}",
  "serverPort": ${BIND_PORT},
  "token": "${TOKEN}",
  "localPort": 18989,
  "remotePort": 18989,
  "name": "agov-iphone"
}
EOF
echo
echo "映射成功后，从任意电脑访问："
echo "  http://${PUBLIC_IP}:18989/status"
echo "本地调试口（如需暴露 18990 也一样，改 localPort/remotePort 即可）"
echo "==============================================="
