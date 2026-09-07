#!/usr/bin/env bash
# 只做 system.img 注入(payload + init/agov.rc),不碰 sepolicy(那步在 boot.img)。
# 在 WSL 里跑。用法: bash inject-system.sh <system.raw> <rombuild目录> <out sparse img>
set -euo pipefail
RAW="${1:?raw}"; RB_IN="${2:?rombuild}"; OUT="${3:?out.img}"

# debugfs 的 -R "write src dst" 按空格切分参数,源路径不能含空格。
# 官方 ROM 目录名带空格,故先把 payload 拷到无空格暂存目录。
RB="/tmp/agov_rb"
rm -rf "$RB"; mkdir -p "$RB"
cp -rf "$RB_IN"/server "$RB_IN"/init "$RB/"
echo "[0] staged payload -> $RB (无空格)"

echo "[1] free before:"; dumpe2fs -h "$RAW" 2>/dev/null | grep -E 'Free blocks'

put() { # put <local> <dest-in-system> <octal mode e.g. 100755>
  debugfs -w -R "rm $2" "$RAW" 2>/dev/null || true
  debugfs -w -R "write $1 $2" "$RAW"
  debugfs -w -R "sif $2 mode 0$3" "$RAW"   # 前导 0 = 八进制;不加会被当十进制(>65535)报错,权限落成默认
}
# 注:tiffany 官方 system.img 根即 /system,/etc 是真目录,故 /etc/server 可用。
# 若目标机 /etc 是符号链接(→/system/etc,如 LDPlayer),debugfs mkdir 不跟链接,须改用 /system/etc 真路径。

echo "[2] mkdir /etc/server /etc/server/models"
debugfs -w -R "mkdir /etc/server"        "$RAW" 2>/dev/null || true
debugfs -w -R "mkdir /etc/server/models" "$RAW" 2>/dev/null || true

echo "[3] inject payload"
put "$RB/server/agent.bin" /etc/server/agent.bin 100755
for so in "$RB"/server/*.so; do put "$so" "/etc/server/$(basename "$so")" 100644; done
put "$RB/server/server.txt" /etc/server/server.txt 100644
put "$RB/server/token.txt"  /etc/server/token.txt  100644
put "$RB/server/agov-boot"  /etc/server/agov-boot  100755
for m in "$RB"/server/models/*; do put "$m" "/etc/server/models/$(basename "$m")" 100644; done

echo "[4] inject init service /etc/init/agov.rc"
put "$RB/init/agov.rc" /etc/init/agov.rc 100644

echo "[5] verify"
debugfs -R "ls -l /etc/server" "$RAW" 2>/dev/null
debugfs -R "ls -l /etc/init" "$RAW" 2>/dev/null | grep -i agov || true
echo "[5b] free after:"; dumpe2fs -h "$RAW" 2>/dev/null | grep -E 'Free blocks'

echo "[6] img2simg -> $OUT"
img2simg "$RAW" "$OUT"
ls -la "$OUT"
echo "[OK] system 注入完成: $OUT"
