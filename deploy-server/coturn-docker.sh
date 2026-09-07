#!/usr/bin/env bash
# coturn(TURN/STUN)Docker 一键部署 —— 给 WebRTC 投屏兜底。
#
# 【它解决什么】直连 UDP(方案一)在"封 UDP 的公司/校园网、对称 NAT"下连不上。
# TURN 中继能走 TCP(甚至 TLS/443,伪装成 HTTPS),几乎哪的网都能穿 —— WebRTC 的 ICE
# 会自动"能直连就直连,不行才走 TURN"。所以这台 coturn 是【兜底】,不替代方案一。
#
# 用法(在 VPS 上,root):
#   sudo bash coturn-docker.sh                      # 自动探公网 IP + 随机密码
#   sudo PUBLIC_IP=1.2.3.4 TURN_PASS=xxx bash coturn-docker.sh
#
# 跑完会打印【要填进 App iceServers 的一段】—— 拿那个去接客户端(见脚本末尾)。
set -euo pipefail

# ---------------- 配置(都可用环境变量覆盖)----------------
PUBLIC_IP="${PUBLIC_IP:-$(curl -s --max-time 6 https://api.ipify.org 2>/dev/null || curl -s --max-time 6 https://ifconfig.me 2>/dev/null || true)}"
REALM="${REALM:-autogov}"
TURN_USER="${TURN_USER:-autogov}"
# 没给密码就随机生成一串(纯字母数字,免得进 URL/配置要转义)。
TURN_PASS="${TURN_PASS:-$(head -c 24 /dev/urandom | base64 | tr -dc 'A-Za-z0-9' | head -c 20)}"
LISTEN_PORT="${LISTEN_PORT:-3478}"     # STUN/TURN 标准端口(UDP+TCP 都听)
TLS_PORT="${TLS_PORT:-5349}"           # TURN over TLS(要证书才真正启用;没证书忽略即可)
# 中继端口范围:开得小防火墙好配,但并发上限低。50000-50200(200 路)够中小规模。
MIN_PORT="${MIN_PORT:-50000}"
MAX_PORT="${MAX_PORT:-50200}"
CONF_DIR="/etc/coturn"

if [ -z "$PUBLIC_IP" ]; then
  echo "[X] 探不到公网 IP。请指定:  sudo PUBLIC_IP=你的VPS公网IP bash $0"
  exit 1
fi
if ! command -v docker >/dev/null 2>&1; then
  echo "[X] 没装 docker。先装:  curl -fsSL https://get.docker.com | sh"
  exit 1
fi

echo "== coturn 部署 =="
echo "  公网 IP : $PUBLIC_IP"
echo "  账号    : $TURN_USER / $TURN_PASS"
echo "  端口    : $LISTEN_PORT(UDP+TCP) / $TLS_PORT(TLS) / 中继 $MIN_PORT-$MAX_PORT(UDP)"
echo

# ---------------- 生成配置 ----------------
mkdir -p "$CONF_DIR"
cat > "$CONF_DIR/turnserver.conf" <<EOF
# ---- 监听 ----
listening-port=${LISTEN_PORT}
tls-listening-port=${TLS_PORT}
# 【关键】对外广播这个公网 IP。VPS 若是"公网IP映射到内网网卡"(云常见),这行让候选写成公网 IP。
external-ip=${PUBLIC_IP}
realm=${REALM}
# 中继端口范围(和防火墙放行范围一致)。
min-port=${MIN_PORT}
max-port=${MAX_PORT}

# ---- 鉴权:静态长期凭证(最简单;生产可换 use-auth-secret 时限凭证)----
lt-cred-mech
user=${TURN_USER}:${TURN_PASS}

# ---- 安全:别被人当开放中继滥用 / 别中继到内网(防内网扫描 SSRF)----
no-multicast-peers
denied-peer-ip=0.0.0.0-0.255.255.255
denied-peer-ip=10.0.0.0-10.255.255.255
denied-peer-ip=100.64.0.0-100.127.255.255
denied-peer-ip=127.0.0.0-127.255.255.255
denied-peer-ip=169.254.0.0-169.254.255.255
denied-peer-ip=172.16.0.0-172.31.255.255
denied-peer-ip=192.168.0.0-192.168.255.255
denied-peer-ip=::1
denied-peer-ip=fc00::-fdff:ffff:ffff:ffff:ffff:ffff:ffff:ffff
fingerprint
stale-nonce=600
# 不需要 CLI 管理端口,关掉少个攻击面。
no-cli

log-file=stdout
# TLS 要证书才生效(有 nginx 证书的话把下面两行取消注释指过去,443 更能穿):
# cert=/etc/coturn/cert.pem
# pkey=/etc/coturn/privkey.pem
EOF
echo "[ok] 配置已写 $CONF_DIR/turnserver.conf"

# ---------------- 跑容器 ----------------
# host 网络:coturn 要用一大段中继端口,host 网络比逐个 -p 映射省事可靠。
docker rm -f coturn >/dev/null 2>&1 || true
docker run -d --name coturn --restart always --network host \
  -v "$CONF_DIR/turnserver.conf:/etc/coturn/turnserver.conf:ro" \
  coturn/coturn -c /etc/coturn/turnserver.conf
echo "[ok] coturn 容器已起(docker logs coturn 看日志)"

# ---------------- 防火墙 ----------------
if command -v ufw >/dev/null 2>&1 && ufw status 2>/dev/null | grep -q "Status: active"; then
  ufw allow ${LISTEN_PORT}/udp || true
  ufw allow ${LISTEN_PORT}/tcp || true
  ufw allow ${TLS_PORT}/tcp || true
  ufw allow ${MIN_PORT}:${MAX_PORT}/udp || true
  echo "[fw] ufw 已放行 ${LISTEN_PORT}/udp+tcp、${TLS_PORT}/tcp、中继 ${MIN_PORT}-${MAX_PORT}/udp"
else
  echo "[fw] 未检测到启用的 ufw,请手动放行:${LISTEN_PORT}/udp+tcp、${TLS_PORT}/tcp、${MIN_PORT}-${MAX_PORT}/udp"
fi
echo "[fw] [必看] 云厂商【安全组】也要放行这些端口(UDP+TCP),否则本机开了云平台还拦。"

# ---------------- 自检 ----------------
sleep 2
if docker ps --format '{{.Names}}' | grep -q '^coturn$'; then
  echo "[ok] coturn 运行中"
else
  echo "[X] coturn 没起来,看:  docker logs coturn"
fi

# ---------------- 输出要接进 App 的配置 ----------------
cat <<EOF

================= 接入信息(拿去配客户端 iceServers)=================
把下面这段作为 WebRTC 的 iceServers(浏览器 useWebRTC + agent publisher 都要):

  [
    { "urls": "stun:${PUBLIC_IP}:${LISTEN_PORT}" },
    { "urls": "turn:${PUBLIC_IP}:${LISTEN_PORT}?transport=udp", "username": "${TURN_USER}", "credential": "${TURN_PASS}" },
    { "urls": "turn:${PUBLIC_IP}:${LISTEN_PORT}?transport=tcp", "username": "${TURN_USER}", "credential": "${TURN_PASS}" }
  ]

也可以让 server 通过 env 下发(推荐,免改前端):
  AUTOGO_TURN_URL=turn:${PUBLIC_IP}:${LISTEN_PORT}
  AUTOGO_TURN_USER=${TURN_USER}
  AUTOGO_TURN_PASS=${TURN_PASS}
(需要 server/前端支持读这几个并塞进 iceServers —— 这块要我改代码就说一声。)

验证 TURN 通不通:  https://webrtc.github.io/samples/src/content/peerconnection/trickle-ice/
  填 turn:${PUBLIC_IP}:${LISTEN_PORT}?transport=udp + 上面账号,能出 "relay" 候选就是通了。
====================================================================
EOF
