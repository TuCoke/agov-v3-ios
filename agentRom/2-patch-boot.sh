#!/usr/bin/env bash
# 路径可用环境变量覆盖(make-rom.sh / GUI 传;独立跑时用下面的默认值)。
BOOT="${BOOT:-/mnt/f/BaiduNetdiskDownload/MIUI V11.0.3.0.ODBCNXM/tiffany_images_V11.0.3.0.ODBCNXM_20191118.0000.00_8.1_cn/images/boot.img}"
SYSIMG="${SYSIMG:-/mnt/f/BaiduNetdiskDownload/MIUI V11.0.3.0.ODBCNXM/tiffany_images_V11.0.3.0.ODBCNXM_20191118.0000.00_8.1_cn/images/system.img}"
OUT="${OUT:-/mnt/f/BaiduNetdiskDownload/MIUI V11.0.3.0.ODBCNXM/_agov_build}"
DOM="${DOM:-agov}"; cd "$HOME" || exit 1   # 中性域名,和 Magisk 运行时无关(magiskpolicy 只是拿来改 sepolicy 的工具)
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
# 【不用 --magisk】那个 flag 会造出名叫 magisk 的域,看着像依赖面具 —— 其实我们只借 magiskpolicy 这个【工具】改 sepolicy。
# 改为手注一个中性 permissive 域 $DOM(=agov),和 Magisk 运行时无关:
#   type + typeattribute domain : 让它是个正经域(init 才能 setexeccon 转进来;role r 靠 domain 属性自动带上,不用单独 roletype)
#   typeattribute mlstrustedsubject : permissive【不豁免】MLS 约束,漏这条会被 mlsconstrain 拦下(magisk 域本来就带这个)
#   allow init->$DOM transition : 让 agov.rc 的 seclabel u:r:$DOM:s0 真正生效
#   permissive + allow $DOM * * * : 放行一切(agent 要 root 级)
# 注:改二进制 sepolicy 不重跑 neverallow 检查(和 --magisk 同理),故加 permissive 域不会被拒。
if ! MP --load sepolicy --save sepolicy \
    "type $DOM" \
    "typeattribute $DOM domain" \
    "typeattribute $DOM mlstrustedsubject" \
    "permissive $DOM" \
    "allow init $DOM process { transition dyntransition rlimitinh siginh noatsecure }" \
    "allow $DOM * * *"; then echo "== sepolicy inject FAILED =="; cat /tmp/e; exit 3; fi
echo "== sepolicy patched =="
find . | cpio -o -H newc 2>/dev/null | gzip -9 > ../initrd.new; cd ..
abootimg --create boot_agov.img -f bootimg.cfg -k zImage -r initrd.new >/dev/null 2>&1 || { cp boot.img boot_agov.img; abootimg -u boot_agov.img -r initrd.new >/dev/null 2>&1; }
cp boot_agov.img "$OUT/boot_agov.img" && echo "OK => $OUT/boot_agov.img"
