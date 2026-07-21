#!/system/bin/sh
# Magisk late_start service —— 开机以 root 拉起 agent(cgo + OpenCV,守护崩溃自动重启)。
MODDIR=${0%/*}

# 等系统完全起来
until [ "$(getprop sys.boot_completed)" = "1" ]; do sleep 2; done
sleep 10

# 唤醒并常亮(svc power 免 INJECT_EVENTS;避免灭屏 screenrecord INVALID_LAYER_STACK)
svc power stayon true

chmod 0755 "$MODDIR/agent" 2>/dev/null

# YOLO 模型拷到 agent 期望的位置(vision 包硬编码 /data/local/tmp/yolov8n.*)
cp "$MODDIR/yolov8n.param" "$MODDIR/yolov8n.bin" /data/local/tmp/ 2>/dev/null

# 读取服务端地址(农场/云部署改 server.txt:局域网 IP 或 wss://域名)
SERVER="$(cat "$MODDIR/server.txt" 2>/dev/null | tr -d '\r\n ')"
[ -z "$SERVER" ] && SERVER="ws://127.0.0.1:9091/agent"

# 守护循环:agent 退出后 5s 重启。LD_LIBRARY_PATH 指向模块目录,
# 让 agent 找到随包的 libopencv_java4.so / libc++_shared.so。
(
  while true; do
    LD_LIBRARY_PATH="$MODDIR" "$MODDIR/agent" -server "$SERVER" >>"$MODDIR/agent.log" 2>&1
    sleep 5
  done
) &
