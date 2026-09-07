#!/system/bin/sh
# Magisk service.d 开机脚本(late_start,以 root 执行)。
# = 灰产 ROM 里 init 服务(seclabel u:r:su:s0)的【免刷机等价物】:
#   已 root 的手机不用刷 ROM,放这个脚本就能开机 root 自启,随时可删,零砖机风险。

while [ "$(getprop sys.boot_completed)" != "1" ]; do sleep 1; done
sleep 3

DIR=/data/adb/agov
chmod 755 "$DIR/agent.bin"
cd "$DIR"
LD_LIBRARY_PATH="$DIR" nohup ./agent.bin -id "rom-$(getprop ro.serialno)" >"$DIR/agent.log" 2>&1 &
