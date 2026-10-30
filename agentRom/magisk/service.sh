#!/system/bin/sh
# Magisk/KernelSU late_start 服务:开机以 root 拉起云控 agent(systemless,不动 /system)。
# service.sh 本身就是 root + 宽松上下文,agent 继承 → 注入/截屏/控件树全放行。
# payload 随模块带,拷到 /data/local/tmp 跑(复用热更新/心跳/看护那套)。
#
# 【可配置 token/url,改了不用重启手机】:
#   server/token 放持久目录 /data/adb/gomaton,首次从 payload 播种,之后以它为准。
#   看护循环每轮重读配置 → 改完只需 `pkill agent.bin`,守护会用新配置拉起。
#   便捷改法:sh /data/adb/gomaton/set.sh -t <token> -s <url>
MODDIR=${0%/*}

# 等开机完成再动手(太早跑 svc/输入子系统没起来)
while [ "$(getprop sys.boot_completed)" != "1" ]; do sleep 2; done
sleep 5

SRC="$MODDIR/payload"
DIR=/data/local/tmp
CFG=/data/adb/gomaton
mkdir -p "$CFG"

# 首次播种:CFG 里没有才从 payload 拷(之后改 CFG 不会被覆盖)
[ -f "$CFG/server.txt" ] || cp -f "$SRC/server.txt" "$CFG/server.txt" 2>/dev/null
[ -f "$CFG/token.txt"  ] || cp -f "$SRC/token.txt"  "$CFG/token.txt"  2>/dev/null

# 便捷配置脚本(改 token/url 后自动重启 agent,不重启手机)
cat > "$CFG/set.sh" <<'EOF'
#!/system/bin/sh
# 用法: sh /data/adb/gomaton/set.sh [-t <token>] [-s <server-url>]
CFG=/data/adb/gomaton
while [ $# -gt 0 ]; do
  case "$1" in
    -t) printf %s "$2" > "$CFG/token.txt";  shift 2 ;;
    -s) printf %s "$2" > "$CFG/server.txt"; shift 2 ;;
    *)  shift ;;
  esac
done
pkill agent.bin 2>/dev/null
echo "updated & restarting agent"
echo "server=$(cat "$CFG/server.txt" 2>/dev/null)"
echo "token =$(cat "$CFG/token.txt" 2>/dev/null)"
EOF
chmod 755 "$CFG/set.sh"

# 【开机不要盲覆盖内核】payload 里的 agent.bin 是模块打包时的版本,
# 而设备上的内核可能已经被热更新推得更新 —— 无条件 cp 会把更新打回旧版,
# 表现就是"热更新成功、重启一次又变回去"(v1 时代踩过,APK 壳用 kernel.apkver 解决过同样问题)。
# 规则与热更新一致:只有"没装过"或"payload 比已装的新"才覆盖;
# 版本号来自 payload/version.txt 与设备上的 agent.bin.ver(热更新会写它)。
PV="$(cat "$SRC/version.txt" 2>/dev/null | tr -d '\r\n ')"
IV="$(cat "$DIR/agent.bin.ver" 2>/dev/null | tr -d '\r\n ')"
if [ ! -f "$DIR/agent.bin" ] || [ -z "$IV" ] || { [ -n "$PV" ] && [ "$PV" \> "$IV" ]; }; then
  cp -f "$SRC/agent.bin" "$DIR/agent.bin"
  [ -n "$PV" ] && printf %s "$PV" > "$DIR/agent.bin.ver"
  echo "module: kernel installed $(cat "$DIR/agent.bin.ver" 2>/dev/null)" >>"$DIR/agent.log"
else
  echo "module: keep existing kernel $IV (payload $PV)" >>"$DIR/agent.log"
fi
# 库和模型是稳定资产:缺了才补,不覆盖(避免把正在跑的东西换掉)
for so in "$SRC"/*.so; do [ -f "$DIR/$(basename "$so")" ] || cp -f "$so" "$DIR/" 2>/dev/null; done
for m in "$SRC"/models/*; do [ -f "$DIR/$(basename "$m")" ] || cp -f "$m" "$DIR/" 2>/dev/null; done
chmod 755 "$DIR/agent.bin"

svc power stayon true 2>/dev/null   # 常亮,避免灭屏采屏 INVALID_LAYER_STACK

ID="mgk-$(getprop ro.serialno)"

# 看护循环:每轮重读 CFG 配置;agent 退出 2s 重启;rc=3=单例锁被占,5min 后再试
cd "$DIR"
(
  while true; do
    SERVER="$(cat "$CFG/server.txt" 2>/dev/null | tr -d '\r\n ')"; [ -z "$SERVER" ] && SERVER="ws://127.0.0.1:9091/agent"
    TOKEN="$(cat "$CFG/token.txt"  2>/dev/null | tr -d '\r\n ')"
    [ -f "$CFG/id.txt" ] && ID="$(cat "$CFG/id.txt" 2>/dev/null | tr -d '\r\n ')"
    LD_LIBRARY_PATH="$DIR" ./agent.bin -server "$SERVER" -token "$TOKEN" -id "$ID" >>"$DIR/agent.log" 2>&1
    rc=$?
    [ "$rc" = 3 ] && { echo "watchdog: lock held, retry in 5min" >>"$DIR/agent.log"; sleep 300; continue; }
    echo "watchdog: agent exited rc=$rc, restart in 2s" >>"$DIR/agent.log"; sleep 2
  done
) &
