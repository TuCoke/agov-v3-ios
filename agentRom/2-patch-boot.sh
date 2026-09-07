#!/usr/bin/env bash
BOOT="/mnt/f/BaiduNetdiskDownload/MIUI V11.0.3.0.ODBCNXM/tiffany_images_V11.0.3.0.ODBCNXM_20191118.0000.00_8.1_cn/images/boot.img"
SYSIMG="/mnt/f/BaiduNetdiskDownload/MIUI V11.0.3.0.ODBCNXM/tiffany_images_V11.0.3.0.ODBCNXM_20191118.0000.00_8.1_cn/images/system.img"
OUT="/mnt/f/BaiduNetdiskDownload/MIUI V11.0.3.0.ODBCNXM/_agov_build"
DOM="magisk"; cd "$HOME" || exit 1
echo "== tools =="
apt-get install -y curl unzip abootimg cpio gzip file qemu-user-static e2fsprogs android-sdk-libsparse-utils >/dev/null 2>&1
if [ ! -f mp ]; then
  U=$(curl -sIL -o /dev/null -w "%{url_effective}" https://github.com/topjohnwu/Magisk/releases/latest); TAG=${U##*/}
  echo "== fetch magiskpolicy (tool only) $TAG =="
  curl -sL -o M.apk "https://github.com/topjohnwu/Magisk/releases/download/${TAG}/Magisk-${TAG}.apk"
  rm -rf mgk; mkdir mgk; unzip -o M.apk "lib/arm64-v8a/*" -d mgk >/dev/null
  for c in libmagiskpolicy.so libmagisk64.so libmagisk.so; do [ -f mgk/lib/arm64-v8a/$c ] && cp mgk/lib/arm64-v8a/$c mp && chmod +x mp && break; done
else echo "== magiskpolicy cached =="; fi
if [ ! -f sysroot/system/bin/linker64 ]; then
  echo "== extract arm64 runtime from system.img =="
  [ -f system.raw ] || simg2img "$SYSIMG" system.raw
  rm -rf sysroot; mkdir -p sysroot/system/bin
  debugfs -R "rdump /lib64 sysroot/system" system.raw >/dev/null 2>&1
  debugfs -R "dump /bin/linker64 sysroot/system/bin/linker64" system.raw >/dev/null 2>&1
fi
[ -f sysroot/system/bin/linker64 ] && echo "== runtime ready ==" || { echo "NO linker64"; exit 2; }
QEMU=$(command -v qemu-aarch64-static || echo /usr/bin/qemu-aarch64-static)
MP(){ QEMU_LD_PREFIX="$HOME/sysroot" "$QEMU" "$HOME/mp" "$@" 2>/tmp/e || QEMU_LD_PREFIX="$HOME/sysroot" "$QEMU" "$HOME/mp" magiskpolicy "$@" 2>/tmp/e; }
rm -rf bw; mkdir bw; cd bw; cp "$BOOT" boot.img; abootimg -x boot.img >/dev/null 2>&1
mkdir rd; cd rd; gzip -dc ../initrd.img 2>/dev/null | cpio -idm 2>/dev/null
[ -f sepolicy ] || { echo "NO sepolicy in ramdisk"; exit 4; }
if ! MP --load sepolicy --save sepolicy --magisk "permissive $DOM" "allow init $DOM process { transition dyntransition rlimitinh siginh noatsecure }" "allow $DOM * * *"; then echo "== magiskpolicy FAILED =="; cat /tmp/e; exit 3; fi
echo "== sepolicy patched =="
find . | cpio -o -H newc 2>/dev/null | gzip -9 > ../initrd.new; cd ..
abootimg --create boot_agov.img -f bootimg.cfg -k zImage -r initrd.new >/dev/null 2>&1 || { cp boot.img boot_agov.img; abootimg -u boot_agov.img -r initrd.new >/dev/null 2>&1; }
cp boot_agov.img "$OUT/boot_agov.img" && echo "OK => $OUT/boot_agov.img"
