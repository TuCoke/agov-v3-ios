#!/usr/bin/env bash
# ============================================================
# install-server.sh  一键在 Ubuntu x86_64 VPS 上装我们的 Go 云控 server。
#
# 用法(server 二进制 + web/ + 本脚本放同一目录,scp 到 VPS 后):
#     sudo bash install-server.sh [--strict]
#   多租户:token 由服务端自己的库签发(首次启动自动生成一个并打印,见脚本末尾)。
#   --strict = 必须带有效 token 才能连(公网【强烈建议】开)。
#   不加   = 允许不带 token(落到首个租户),仅供先跑通;公网等于完全开放。
#
# 干的事:装到 /opt/autogo-server、systemd 常驻 :9091、开系统防火墙、打印验证信息。
# 注意:云厂商安全组(腾讯云/阿里云控制台)要另外放行 9091,脚本管不到。
# ============================================================
set -euo pipefail

INSTALL_DIR=/opt/autogo-server
# 运行时数据(脚本模板 / 设备档案 / 素材+图片+发布记录)独立于程序目录。
# 更新部署只覆盖 INSTALL_DIR 里的二进制和 web/,DATA_DIR 一个字节都不动 ——
# 素材图和发布记录是一天天攒出来的,和程序混在一起早晚会被某次 rm -rf 带走。
# 备份/迁移也只针对这一个目录,还能单独挂盘。
DATA_DIR=/var/lib/autogo-server
PORT=9091

[ "$(id -u)" = "0" ] || { echo "请用 root 运行:sudo bash $0"; exit 1; }

SRC="$(cd "$(dirname "$0")" && pwd)"
[ -f "$SRC/autogov-server" ] || { echo "缺 autogov-server 二进制(要和本脚本、web/ 一起 scp 上来)"; exit 1; }
[ -d "$SRC/web" ]            || { echo "缺 web/ 目录(控制台静态文件)"; exit 1; }

# 从包内 webrtc.env 读 TURN/WebRTC 配置(gitignored,不进 git;打包时随包带上)。
# set -a 让 . 进来的变量自动 export,后面的 AUTOGO_TURN_* / AUTOGO_WEBRTC_IP 逻辑就能读到。
# webrtc.env 里是直接赋值,【以文件为准】(会覆盖命令行同名 env);要临时改就编辑这个文件。
if [ -f "$SRC/webrtc.env" ]; then
  set -a; . "$SRC/webrtc.env"; set +a
  echo "[env] 已加载 $SRC/webrtc.env(TURN/WebRTC 配置)"
fi

mkdir -p "$INSTALL_DIR" "$DATA_DIR"

# 老版本把数据写在程序目录下(WorkingDirectory 的 ./data)。首次升级时搬过去,
# 否则脚本模板、设备备注、素材会"凭空消失"—— 其实还在旧目录里,但服务已经不看那儿了。
if [ -d "$INSTALL_DIR/data" ] && [ -z "$(ls -A "$DATA_DIR" 2>/dev/null)" ]; then
  echo "[data] 发现旧数据 $INSTALL_DIR/data,迁移到 $DATA_DIR"
  cp -r "$INSTALL_DIR/data/." "$DATA_DIR/" && mv "$INSTALL_DIR/data" "$INSTALL_DIR/data.migrated.bak"
  echo "[data] 迁移完成,旧目录留作 data.migrated.bak(确认无误后可删)"
fi

install -m 0755 "$SRC/autogov-server" "$INSTALL_DIR/autogov-server"
# token 管理命令:多租户之后 token 是【本机库里的一行记录】,不是全局密钥 ——
# 服务器上必须能自己发/吊销/查看,否则只能从启动日志翻那唯一一次打印,
# 日志一轮转就彻底没辙(本机生成的 token 在这台机器上无效)。
[ -f "$SRC/token" ] && install -m 0755 "$SRC/token" "$INSTALL_DIR/token"
[ -f "$SRC/import-legacy" ] && install -m 0755 "$SRC/import-legacy" "$INSTALL_DIR/import-legacy"
# 【web/dl 要保下来】那是官网下载中心的产物(便携包 zip、apk,几百 MB),
# 因为体积和发版节奏都和服务端不同,部署包【故意不带】它(见 build-package.ps1),
# 是单独 scp 上来的。而这里是 rm -rf 整个 web/ 再覆盖 —— 不先挪走的话,
# 每次部署都会把下载文件删掉,官网上所有下载链接当场变 404,而部署本身一切正常。
DL_KEEP=""
if [ -d "$INSTALL_DIR/web/dl" ]; then
  DL_KEEP="$(mktemp -d)"
  mv "$INSTALL_DIR/web/dl" "$DL_KEEP/dl"
  echo "[web] 已暂存 web/dl(下载产物),覆盖后放回"
fi
rm -rf "$INSTALL_DIR/web"; cp -r "$SRC/web" "$INSTALL_DIR/web"
if [ -n "$DL_KEEP" ] && [ -d "$DL_KEEP/dl" ]; then
  mv "$DL_KEEP/dl" "$INSTALL_DIR/web/dl"
  rmdir "$DL_KEEP" 2>/dev/null || true
  echo "[web] web/dl 已放回($(du -sh "$INSTALL_DIR/web/dl" | cut -f1))"
fi
# 可选:llm.env(MCP 视觉 / brain 用),存在才拷
[ -f "$SRC/llm.env" ] && cp "$SRC/llm.env" "$INSTALL_DIR/llm.env" && echo "[env] 已带上 llm.env" || echo "[env] 无 llm.env(brain/MCP视觉不可用,不影响投屏/操控;以后可补)"

# --strict:关掉"不带 token 也放行"的后门。
# 公网必开 —— 不开的话任何人知道域名就能连上、看画面、下发命令,
# 多租户隔离形同虚设(所有匿名连接都落进首个租户)。
STRICT=""
case "${1:-}" in
  --strict) STRICT=1 ;;
  "")       ;;
  *)
    # 多租户改造【之前】这个位置收的是 token 明文,老命令是 `bash install-server.sh <token>`。
    # 静默忽略它就会以宽松模式装到公网 —— 谁知道域名谁就能连、看画面、下发命令,
    # 而部署的人以为自己传了 token,是安全的。这种"以为做了其实没做"必须当场停下。
    echo "不认识的参数: $1"
    echo
    echo "token 不再是启动参数了。它是本机库里的一行记录,由服务端自己签发:"
    echo "  首次安装:脚本末尾会打印 bootstrap token"
    echo "  之后新发:${INSTALL_DIR}/token -db ${DATA_DIR}/autogov.db -new -tenant t_default"
    echo
    echo "用法: sudo bash $0 [--strict]"
    exit 1 ;;
esac

# 数据库连接串(MySQL)。租户/账号/卡/设备档案都在库里,DATA_DIR 只放素材和脚本。
#
# 从环境变量拿,而不是做成脚本参数:参数会留在 shell history 和 ps 输出里,
# 而它带着数据库密码。装的时候这样跑:
#   AUTOGO_MYSQL_DSN='user:pass@tcp(host:3306)/autogov' sudo -E bash install-server.sh --strict
#                                                             ↑ -E 保留环境变量,漏了它就传不进来
ENV_FILE=/etc/autogo-server.env
# 连接串按这个优先级找,目的是【正常情况下一个字都不用输】:
#
#   1. 环境变量        —— 想临时换库时用
#   2. 包里的 db.env   —— 打包时写进去的,解压即带,这是常规路径
#   3. /etc 里的旧配置 —— 升级已有部署,上次装的时候存过了
#
# 密码只存在 2 和 3 里,【仓库里的这个脚本一个密码都不含】——
# 它是要提交进 git 的,写死密码等于把库钥匙发布出去。
if [ -z "${AUTOGO_MYSQL_DSN:-}" ] && [ -f "$SRC/db.env" ]; then
  # 用 cut -f2- 而不是 -f2:DSN 里的密码可能含 '=',只切第一个等号。
  AUTOGO_MYSQL_DSN="$(grep -m1 '^AUTOGO_MYSQL_DSN=' "$SRC/db.env" | cut -d= -f2- || true)"
  [ -n "$AUTOGO_MYSQL_DSN" ] && echo "[db] 用安装包自带的连接串(db.env)"
fi
if [ -z "${AUTOGO_MYSQL_DSN:-}" ] && [ -f "$ENV_FILE" ]; then
  AUTOGO_MYSQL_DSN="$(grep -m1 '^AUTOGO_MYSQL_DSN=' "$ENV_FILE" | cut -d= -f2- || true)"
  [ -n "$AUTOGO_MYSQL_DSN" ] && echo "[db] 沿用上次安装的连接串($ENV_FILE)"
fi
if [ -z "${AUTOGO_MYSQL_DSN:-}" ]; then
  echo "[X] 缺少数据库连接串。三种给法任选:"
  echo
  echo "  a) 打包时带上(推荐,之后部署免输入):"
  echo "     打包机上先设 AUTOGO_MYSQL_DSN 再跑 build-package.ps1,连接串会写进包里的 db.env"
  echo
  echo "  b) 装的时候传:"
  echo "     AUTOGO_MYSQL_DSN='user:pass@tcp(127.0.0.1:3306)/autogov' sudo -E bash $0 ${1:-}"
  echo "                                                              ↑ -E 别漏,否则传不进 sudo"
  echo
  echo "  c) 直接写 $ENV_FILE(一行):  AUTOGO_MYSQL_DSN=..."
  echo
  echo "  库还没建过的话先跑一次(不需要库先存在):"
  echo "     ./dbinit -dsn 'user:pass@tcp(127.0.0.1:3306)/' -db autogov"
  echo
  echo "  MySQL 装在本机 Docker 里的话,主机填 127.0.0.1 —— 容器把 3306 映射到宿主机了,"
  echo "  不要用 172.x 那个容器内网 IP:容器重建时它会变。"
  exit 1
fi

# 卡密加密密钥。和 DSN 一样的取法:环境变量 > 包里的 token.key > 上次装的。
#
# 【多台服务端连同一个库时必须用同一把】。不管这件事的话,这台会自己生成一把,
# 于是"本地发的卡,公网上点显示报错" —— 而两边日志都正常,极难往钥匙上想。
# 沿用上次安装的那把是关键:升级时忘了传也不会把已发的卡锁死。
# 【只从环境变量或上次装的 ENV_FILE 取,不从安装包里读】。
# 密钥跟着包走的话,包一泄露就是"库地址+库密码+解密钥匙"一锅端,加密白做。
if [ -z "${AUTOGO_TOKEN_KEY:-}" ] && [ -f "$ENV_FILE" ]; then
  AUTOGO_TOKEN_KEY="$(grep -m1 '^AUTOGO_TOKEN_KEY=' "$ENV_FILE" | cut -d= -f2- || true)"
  [ -n "$AUTOGO_TOKEN_KEY" ] && echo "[key] 沿用上次安装的卡密密钥"
fi
if [ -z "${AUTOGO_TOKEN_KEY:-}" ]; then
  echo "[key] 没给卡密密钥 —— 这台会自己生成一把(见启动日志)。"
  echo "      【和别的服务端连同一个库的话,必须用同一把】,否则那边发的卡这里显示不出来:"
  echo "      AUTOGO_TOKEN_KEY=<64位十六进制> sudo -E bash $0 ${1:-}"
fi

# 数据库密码和卡密密钥单独存一个文件,不写进 service ——
# service 文件是 644,`systemctl cat` 也会把内容原样打出来;
# 这个文件 600、只有 root 读得到,而 systemd 用 EnvironmentFile 加载它。
# 顺带解决另一个坑:Environment= 里的值遇到空格会被 systemd 截断。
umask 077
{
  echo "AUTOGO_MYSQL_DSN=${AUTOGO_MYSQL_DSN}"
  [ -n "${AUTOGO_TOKEN_KEY:-}" ] && echo "AUTOGO_TOKEN_KEY=${AUTOGO_TOKEN_KEY}"
} > "$ENV_FILE"
chmod 600 "$ENV_FILE"
umask 022
echo "[db] 连接串已存到 $ENV_FILE (600,只有 root 可读)"

# ---- WebRTC 投屏:公网 IP + UDP 端口 ----
#
# 【为什么必须配这个】WebRTC 的视频走 UDP。它要在 SDP 里告诉观看端"来这个 IP:端口找我"。
# 不设 AUTOGO_WEBRTC_IP,server 只会广播本机内网 IP,公网观看端连不上 → 黑屏(踩过)。
# 设了它 server 用 SetNAT1To1IPs 把候选改写成这个公网 IP,观看端和手机就能直连过来(免 TURN)。
#
# IP 优先取环境变量;否则外部服务查真公网 IP(VPS 有公网 IP 时这就是对的那个)。
if [ -z "${AUTOGO_WEBRTC_IP:-}" ]; then
  AUTOGO_WEBRTC_IP="$(curl -s --max-time 6 https://api.ipify.org 2>/dev/null || curl -s --max-time 6 https://ifconfig.me 2>/dev/null || true)"
fi
AUTOGO_WEBRTC_UDP="${AUTOGO_WEBRTC_UDP:-10000}"
if [ -n "${AUTOGO_WEBRTC_IP:-}" ]; then
  echo "[webrtc] 公网 IP=${AUTOGO_WEBRTC_IP}  UDP 端口=${AUTOGO_WEBRTC_UDP}"
else
  echo "[webrtc] [注意] 没探到公网 IP,WebRTC 投屏在公网会黑屏。"
  echo "         手动重装并指定:  AUTOGO_WEBRTC_IP=<你的VPS公网IP> sudo -E bash $0 ${1:-}"
fi

# ---- WebRTC TURN 中继(封 UDP 的网络靠它兜底) ----
#
# 【为什么要它】WebRTC 媒体走 UDP。直连(客户端 → server 的公网 IP:UDP)通就够了;但手机在
# 4G/公司网/封 UDP 的环境下直连不了,必须靠 TURN 中继兜底。三端(浏览器 /api/rtcconfig、
# agent video_start、server SFU)都从这组 env 拿 TURN —— 缺了这组,封 UDP 的客户端一律连不上。
# 从环境变量读(装机时传:AUTOGO_TURN_URL=... AUTOGO_TURN_USER=... AUTOGO_TURN_PASS=... sudo -E bash $0)。
AUTOGO_TURN_URL="${AUTOGO_TURN_URL:-}"
AUTOGO_TURN_USER="${AUTOGO_TURN_USER:-}"
AUTOGO_TURN_PASS="${AUTOGO_TURN_PASS:-}"
if [ -n "${AUTOGO_TURN_URL}" ] && [ -n "${AUTOGO_TURN_USER}" ] && [ -n "${AUTOGO_TURN_PASS}" ]; then
  echo "[turn] ✅ 中继已配置: ${AUTOGO_TURN_URL}  (user=${AUTOGO_TURN_USER})"
  echo "       → 三端(浏览器 / agent / SFU)都会用它;封 UDP 的网络靠它兜底"
else
  echo "[turn] ⚠️  未配置 TURN 中继! 只有能【UDP 直达 server】的客户端才有画面。"
  echo "       手机 4G / 封 UDP 的网络会连不上(发布连接 failed / 观看黑屏)。要配就重装并带上:"
  echo "       AUTOGO_TURN_URL=turn:<公网IP>:3478 AUTOGO_TURN_USER=<用户> AUTOGO_TURN_PASS=<密码> sudo -E bash $0 ${1:-}"
fi

cat > /etc/systemd/system/autogo-server.service <<EOF
[Unit]
Description=autogo cloud-control server
After=network-online.target
Wants=network-online.target
[Service]
Type=simple
WorkingDirectory=${INSTALL_DIR}
Environment=AUTOGO_STRICT=${STRICT}
Environment=AUTOGO_DATA_DIR=${DATA_DIR}
Environment=AUTOGO_WEBRTC_IP=${AUTOGO_WEBRTC_IP}
Environment=AUTOGO_WEBRTC_UDP=${AUTOGO_WEBRTC_UDP}
Environment=AUTOGO_TURN_URL=${AUTOGO_TURN_URL}
Environment=AUTOGO_TURN_USER=${AUTOGO_TURN_USER}
Environment=AUTOGO_TURN_PASS=${AUTOGO_TURN_PASS}
EnvironmentFile=${ENV_FILE}
ExecStart=${INSTALL_DIR}/autogov-server -addr :${PORT} -web ${INSTALL_DIR}/web
Restart=always
RestartSec=3
LimitNOFILE=1048576
[Install]
WantedBy=multi-user.target
EOF

systemctl daemon-reload
systemctl enable autogo-server
# 必须 restart,不能用 enable --now:后者对【已在运行】的服务什么都不做。
# 而 Linux 上替换正在运行的可执行文件不影响已启动的进程(旧 inode 还在内存里),
# 于是重复安装时二进制换了、跑的还是旧进程 —— 现象是"明明部署了,功能却没更新"。
# 线上踩过:服务从 7-26 一直没重启,新版装了三次都没生效。
systemctl restart autogo-server

if command -v ufw >/dev/null 2>&1 && ufw status 2>/dev/null | grep -q "Status: active"; then
  ufw allow ${PORT}/tcp || true
  ufw allow ${AUTOGO_WEBRTC_UDP}/udp || true
  echo "[fw] ufw 已放行 ${PORT}/tcp(网页/WS)+ ${AUTOGO_WEBRTC_UDP}/udp(WebRTC 视频)"
else
  echo "[fw] 未检测到启用的 ufw;若有别的防火墙,请放行 ${PORT}/tcp 和 ${AUTOGO_WEBRTC_UDP}/udp"
fi
# 【最容易漏的一层】WebRTC 的 UDP 必须【直达 server】,不能只在 openresty/frp 上放行 ——
# 那两个只反代 TCP(HTTP/WS),UDP 它们根本不转。云厂商的【安全组/网络ACL】也要单独放行
# ${AUTOGO_WEBRTC_UDP}/udp 入站,否则本机 ufw 开了、云平台那层还是拦着 → 公网照黑。
echo "[fw] [必看] 云厂商安全组也要放行 ${AUTOGO_WEBRTC_UDP}/udp 入站;openresty/frp 不转 UDP,别只在那配。"

sleep 1

# ---- 【回头验一次:跑的到底是不是刚装的这一版】 ----
#
# "装完没报错"证明不了新代码在跑。真实踩过两种:
#   1. 漏了 restart —— 二进制换了,进程还是旧的(Linux 上替换运行中的文件不影响已启动进程)
#   2. 传上来的包本身就是旧的 —— 本地只打包没上传,装的还是上次那份
# 两种的现象一模一样:"部署了,但功能没更新",然后回头怀疑代码没改对。
#
# 探一个【只有新版才有】的接口。401/404 都算"存在"(它要鉴权),
# 只有 404 才说明这台跑的还是旧代码。
CHECK_URL="http://127.0.0.1:${PORT}/api/tokens/reveal?id=probe000000"
CODE="$(curl -s -o /dev/null -w '%{http_code}' --max-time 5 "$CHECK_URL" 2>/dev/null || echo 000)"
case "$CODE" in
  404)
    echo
    echo "  [X] 跑起来了,但【还是旧版】—— /api/tokens/reveal 不存在。"
    echo "      多半是这两种之一:"
    echo "        a) 上传的包是旧的(本地只跑了打包,没把 $INSTALL_DIR 的文件换掉)"
    echo "        b) 服务没真的重启"
    echo "      对一下时间戳:"
    echo "        ls -l $INSTALL_DIR/autogov-server"
    echo "        systemctl show autogo-server -p ActiveEnterTimestamp"
    echo
    ;;
  000)
    echo "  [!] 装完了但探不到 127.0.0.1:${PORT} —— 服务可能没起来,看下面的 status"
    ;;
  *)
    echo "  [OK] 版本核对通过(新接口在,HTTP $CODE)"
    ;;
esac

PUBIP="$(curl -s --max-time 5 ifconfig.me 2>/dev/null || echo '<VPS_IP>')"
echo
echo "==================== server 装好了 ===================="
systemctl --no-pager -l status autogo-server | head -5
echo "------------------------------------------------------"
echo " 控制台 : http://${PUBIP}:${PORT}/"
echo " Agent  : ws://${PUBIP}:${PORT}/agent"
echo " MCP    : http://${PUBIP}:${PORT}/mcp"
if [ -n "$STRICT" ]; then
  echo " 鉴权   : 严格(必须带有效 token)"
else
  echo " 鉴权   : 宽松(不带 token 也放行,落到首个租户)"
  echo "          [!] 公网请改用: sudo bash install-server.sh --strict"
fi
echo "------------------------------------------------------"
# token 是【这台机器的库】签发的,别处生成的在这里无效。
# 首次启动会 bootstrap 一个并打印到 journal,只此一次 —— 这里主动捞出来给用户,
# 否则日志一轮转就再也找不回,只能重新发一个。
# 取【最后一条】而不是第一条:journalctl 跨重装保留日志,库被删过重建的机器上
# 会有好几条"初始 token",最早那条对应的库早没了 —— 打给用户是张废卡。
BOOT_TOKEN="$(journalctl -u autogo-server --no-pager -o cat 2>/dev/null | grep '初始 token' | tail -1 || true)"
if [ -n "$BOOT_TOKEN" ]; then
  echo " ★ ${BOOT_TOKEN#*初始 token: }"
  echo "   ↑ 这是本机签发的 token。控制台【设置→Token】填它;手机 agent 用 -token 传它。"
else
  echo " token  : 库里已有租户(非首次安装)。查看/新发:"
  echo "          ${INSTALL_DIR}/token -db ${DATA_DIR}/autogov.db -list"
  echo "          ${INSTALL_DIR}/token -db ${DATA_DIR}/autogov.db -new -tenant t_default -label 手机"
fi
echo " 数据   : ${DATA_DIR}(脚本/设备档案/素材;更新部署不会动它)"
echo "          备份就备份这一个目录: tar czf autogo-data.tgz -C ${DATA_DIR} ."
echo "------------------------------------------------------"
echo " [!] 云厂商安全组也要放行 ${PORT}"
echo " 手机刷机: 本机 deploy.bat 里  set FRPC=ws://${PUBIP}:${PORT}/agent"
echo " 验证: 浏览器开 http://${PUBIP}:${PORT}/ 能看到控制台 = server 通了"
echo "======================================================"
