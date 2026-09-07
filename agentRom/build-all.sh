#!/usr/bin/env bash
# 一键打包:system.img 注入 + boot.img 注域,产出两块成品 img。
# 由 build-rom.bat 在 WSL(agov)里调用。
set -e
AR="/mnt/e/Code/autogov1/agentRom"
RB="/mnt/f/BaiduNetdiskDownload/MIUI V11.0.3.0.ODBCNXM/_agov_build"
SYSIMG="/mnt/f/BaiduNetdiskDownload/MIUI V11.0.3.0.ODBCNXM/tiffany_images_V11.0.3.0.ODBCNXM_20191118.0000.00_8.1_cn/images/system.img"
cd "$HOME"

echo "=== [1/2] inject system.img ==="
rm -f system.raw
simg2img "$SYSIMG" system.raw
sed -i 's/\r$//' "$AR/1-inject-system.sh"
bash "$AR/1-inject-system.sh" "$HOME/system.raw" "$RB" "$RB/system_agov.img"

echo "=== [2/2] patch boot.img ==="
sed -i 's/\r$//' "$AR/2-patch-boot.sh"
bash "$AR/2-patch-boot.sh"

echo "=== ALL DONE ==="
ls -la "$RB"/system_agov.img "$RB"/boot_agov.img
