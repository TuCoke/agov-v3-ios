#!/usr/bin/env bash
# make-rom.sh —— 制作定制 ROM 系统包(供 GUI「制作」tab 调,也可命令行独立跑)。
# 官方线刷包 + 我们的 payload  →  system_agov.img + boot_agov.img
#
# 用法: make-rom.sh <官方ROM目录> <payload目录> <输出目录> [server] [token]
#   · 路径可传 Windows(F:\..)或 WSL(/mnt/f/..),自动识别转换。
#   · payload目录 = 含 server/(agent.bin + *.so + models/)+ init/ 的目录(如 _agov_build)。
#   · agov.rc / agov-boot / server.txt / token.txt 由本脚本写入 payload,不用手改。
# 输出里带 >>>PHASE: / >>>OUT: / >>>ERROR: 标记,给 GUI 解析进度;其余行是明细日志。
set -euo pipefail

# Windows 路径(有 盘符: + \ 或 /)→ WSL 路径;已是 WSL 路径原样返回。
conv(){ case "$1" in [A-Za-z]:\\*|[A-Za-z]:/*) wslpath -a "$1";; *) printf '%s' "$1";; esac; }

ROMDIR="$(conv "${1:?官方ROM目录}")"
PAYLOAD="$(conv "${2:?payload目录}")"
OUTDIR="$(conv "${3:?输出目录}")"
SERVER="${4:-}"; TOKEN="${5:-}"
SELF="$(cd "$(dirname "$0")" && pwd)"   # 本脚本目录:找 1-inject / 2-patch / config

phase(){ echo ">>>PHASE:$1"; }
die(){ echo ">>>ERROR:$*" >&2; exit 1; }

[ -f "$ROMDIR/system.img" ] || die "官方包里缺 system.img: $ROMDIR"
[ -f "$ROMDIR/boot.img" ]   || die "官方包里缺 boot.img: $ROMDIR"
[ -d "$PAYLOAD/server" ]    || die "payload 缺 server/(agent.bin+库+模型): $PAYLOAD"
[ -f "$SELF/1-inject-system.sh" ] || die "找不到 1-inject-system.sh(脚本目录不完整)"
mkdir -p "$OUTDIR" "$PAYLOAD/init"

# ---- 准备 payload ----
phase prep
echo "[prep] payload=$PAYLOAD"
echo "[prep] out=$OUTDIR"
# 【总是写】server.txt / token.txt(空也写 = 清掉上次残留;token 空 = 本地匿名无需 token)。
printf '%s' "$SERVER" > "$PAYLOAD/server/server.txt"
printf '%s' "$TOKEN"  > "$PAYLOAD/server/token.txt"
echo "[prep] 服务器地址 → ${SERVER:-(空,开机脚本回落 ws://127.0.0.1:9091/agent)}"
echo "[prep] token       → ${TOKEN:-(空 = 本地匿名,不需要 token)}"
tr -d '\r' < "$SELF/config/agov.rc"   > "$PAYLOAD/init/agov.rc"
tr -d '\r' < "$SELF/config/agov-boot" > "$PAYLOAD/server/agov-boot"
echo "[prep] agov.rc / agov-boot 已同步进 payload"

# 【机型校验:防止刷错机型变砖】从官方包目录名推机型代号(小米包命名 <codename>_images_...),
# 写进 rom.json。刷入 tab 会拿它和设备 `fastboot getvar product` 比对,不一致就拒刷。
# 例:tissot 硬件插上、包是 tiffany → 直接拒,不会再出这次的 WiFi坏/bootloop。
PARENT="$(basename "$(dirname "$ROMDIR")")"
CODENAME="${PARENT%%_images*}"
[ -z "$CODENAME" ] && CODENAME="$PARENT"
printf '{ "name": "%s", "product": "%s", "android": "", "verity": false }\n' "$CODENAME" "$CODENAME" > "$OUTDIR/rom.json"
echo "[prep] rom.json 机型校验:product=$CODENAME(刷入时设备必须同代号,否则拒刷防砖)"

# ---- 抽 system.img → raw ----
RAW=/tmp/agov_system.raw
phase extract
echo "[extract] simg2img system.img → raw(几十秒~1 分)"
simg2img "$ROMDIR/system.img" "$RAW"
echo "[extract] raw 就绪"

# ---- 注入 system(payload + agov.rc + 打包)----
phase system
echo "[system] 注入 payload + init 服务 → 打包 system_agov.img"
tr -d '\r' < "$SELF/1-inject-system.sh" > /tmp/agov_1inj.sh
bash /tmp/agov_1inj.sh "$RAW" "$PAYLOAD" "$OUTDIR/system_agov.img"

# ---- 注入 boot(agov 域 + 打包)----
phase boot
echo "[boot] 注入 agov permissive 域 → 打包 boot_agov.img"
tr -d '\r' < "$SELF/2-patch-boot.sh" > /tmp/agov_2boot.sh
BOOT="$ROMDIR/boot.img" SYSIMG="$ROMDIR/system.img" OUT="$OUTDIR" DOM=agov bash /tmp/agov_2boot.sh

phase done
echo ">>>OUT:system=$OUTDIR/system_agov.img"
echo ">>>OUT:boot=$OUTDIR/boot_agov.img"
echo "[done] 制作完成 → $OUTDIR"
