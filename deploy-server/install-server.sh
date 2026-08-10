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

mkdir -p "$INSTALL_DIR" "$DATA_DIR"

# 老版本把数据写在程序目录下(WorkingDirectory 的 ./data)。首次升级时搬过去,
# 否则脚本模板、设备备注、素材会"凭空消失"—— 其实还在旧目录里,但服务已经不看那儿了。
if [ -d "$INSTALL_DIR/data" ] && [ -z "$(ls -A "$DATA_DIR" 2>/dev/null)" ]; then
  echo "[data] 发现旧数据 $INSTALL_DIR/data,迁移到 $DATA_DIR"
  cp -r "$INSTALL_DIR/data/." "$DATA_DIR/" && mv "$INSTALL_DIR/data" "$INSTALL_DIR/data.migrated.bak"
  echo "[data] 迁移完成,旧目录留作 data.migrated.bak(确认无误后可删)"
fi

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
Environment=AUTOGO_DATA_DIR=${DATA_DIR}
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
echo " 数据   : ${DATA_DIR}(脚本/设备档案/素材;更新部署不会动它)"
echo "          备份就备份这一个目录: tar czf autogo-data.tgz -C ${DATA_DIR} ."
echo "------------------------------------------------------"
echo " [!] 云厂商安全组也要放行 ${PORT}"
echo " 手机刷机: 本机 deploy.bat 里  set FRPC=ws://${PUBIP}:${PORT}/agent"
echo " 验证: 浏览器开 http://${PUBIP}:${PORT}/ 能看到控制台 = server 通了"
echo "======================================================"
